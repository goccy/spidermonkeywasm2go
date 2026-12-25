//go:build !arm64 && !amd64

package p127

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p126"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn29(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, f, e, l, n, o, p, g, c, q, r, s, t, d, h int32
	var i int32
	var u int64
	_, _ = l, q
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch j {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	case 5:
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	h = d
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(h) {
		goto g
	}
h:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = s + 4
	goto a
d:
	p = m.G0
	g = 16
	c = p - g
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	q = Fn33(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + g
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = r + base.I32_wrap_i64(u)
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = o + 8
	goto a
b:
	k = m.G0
	f = 16
	e = k - f
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	l = Fn33(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + f
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = n
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto h
}
func Fn48(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, i, q, F, G, H, I, r, s, t int64
	var J, c, u, v, w, x, f, K, j, L, N, k, l, O, P, y int32
	var g, Q, d, R, S, T, U, V, W, h, z, A, X, Y, n, B int32
	var e, o, C, D, E int32
	_, _ = H, Q
	p = 0
	J = m.G0
	c = J - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	u = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	v = l0
	w = u
	i = p
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(v) {
		goto b
	}
	x = 16
	f = c + x
	K = m.G0
	j = K - x
	m.G0 = j
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(N) <= uint32(L) {
		l = 0
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn33(m, f, j+8)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		l = k
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(j)+8))
	F = int64(uint64(q) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(F)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_wrap_i64(q) & 7
	l = k
c:
	m.G0 = j + 16
	if l == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O == 1 {
		goto e
	}
	d = c + 16
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch R {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	case 5:
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = W
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	z = h
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(A) < uint32(z) {
		goto k
	}
l:
	r = i
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = Y
	w = X
	i = r
	goto d
n:
	if base.B2i32(i == 0) == 0 {
		goto o
	}
p:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	e = c + 4
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if C == B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	s = base.I64_extend_i32_u(C) | base.I64_extend_i32_u(o)<<32
r:
	t = s
s:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E != 0 {
		goto t
	}
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return t
b:
	goto n
e:
	P = m.G0
	y = 16
	g = P - y
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	Q = Fn33(m, f, g+8)
	a = m.M
	b = m.StepsLeft
	G = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + y
	r = G
	goto m
i:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	h = V + 4
	goto a
h:
	m.StepsLeft = b - 1
	I = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	h = U + base.I32_wrap_i64(I)
	goto a
g:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	h = T + 8
	goto a
f:
	m.StepsLeft = b - 1
	H = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	z = S
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	goto l
o:
	m.StepsLeft = b - 1
	Fn627(m, 25936996)
	a = m.M
	b = m.StepsLeft
	n = base.I32_wrap_i64(i)
	if n != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn628(m, 25936996)
	a = m.M
	b = m.StepsLeft
	goto p
v:
	m.StepsLeft = b - 1
	Fn6005(m, n)
	a = m.M
	b = m.StepsLeft
	goto w
q:
	if o == 0 {
		s = 0
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	D = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	t = 0
	goto s
t:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto u
}
func Fn82(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, v, E, N, o, O, j, P, p, Q, d, e, R, w, x, S int32
	var T, U, y, V, k, W, q, X, f, g, Y, z, A, Z, aa, ab int32
	var c, F, l, ac, ad, ae, af, ag, r, ah, G, ai, H, aj, ak, I int32
	var s, al, am, an, ao, t, ap, J, aq, K, ar, as, B, at, n, au int32
	var u, av, h, i, aw, C, D, ax, ay, az int32
	_, _, _, _, _, _, _, _, _, _, _, _ = P, W, ac, ad, ae, af, ah, al, am, an, ap, au
	L = m.G0
	v = L - 16
	m.G0 = v
	E = 8573402
	m.StepsLeft = b - 1
	N = Fn1018(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, l0, E, N)
	a = m.M
	b = m.StepsLeft
	if l1 != 0 {
		o = 8500503
	} else {
		o = 8505038
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	P = base.B2i32(j < 0)
	if j < 0 {
		p = O&2147483647 - 1
	} else {
		p = 10
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j < 0 {
		d = Q
	} else {
		d = j
	}
	m.StepsLeft = b - 1
	e = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	if uint32(p-d) < uint32(e) {
		m.StepsLeft = b - 1
		Fn613(m, l0, p, e+d-p, d, d, e, o)
		a = m.M
		b = m.StepsLeft
	} else {
		if e != 0 {
			R = *(*int32)(unsafe.Add(a, uint32(l0)))
			if j < 0 {
				w = R
			} else {
				w = l0
			}
			if e != 0 {
				base.MemoryCopy(m, w+d, o, e)
			} else {
			}
			x = e + d
			S = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
			if S < 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
			} else {
				T = x & 127
				*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(T)
			}
			U = 0
			*(*uint8)(unsafe.Add(a, uint32(x+w))) = uint8(U)
		} else {
		}
	}
	y = 8582551
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	W = base.B2i32(k < 0)
	if k < 0 {
		q = V&2147483647 - 1
	} else {
		q = 10
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k < 0 {
		f = X
	} else {
		f = k
	}
	m.StepsLeft = b - 1
	g = Fn1018(m, y)
	a = m.M
	b = m.StepsLeft
	if uint32(q-f) < uint32(g) {
		m.StepsLeft = b - 1
		Fn613(m, l0, q, g+f-q, f, f, g, y)
		a = m.M
		b = m.StepsLeft
	} else {
		if g != 0 {
			Y = *(*int32)(unsafe.Add(a, uint32(l0)))
			if k < 0 {
				z = Y
			} else {
				z = l0
			}
			if g != 0 {
				base.MemoryCopy(m, z+f, y, g)
			} else {
			}
			A = g + f
			Z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
			if Z < 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
			} else {
				aa = A & 127
				*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(aa)
			}
			ab = 0
			*(*uint8)(unsafe.Add(a, uint32(A+z))) = uint8(ab)
		} else {
		}
	}
	c = v + 4
	F = 8628041
	m.StepsLeft = b - 1
	l = Fn40(m, c, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ac = Fn612(m, l, 8415160)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ad = Fn612(m, l, 8627970)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn96(m, l2, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ae = Fn612(m, l, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	af = Fn612(m, l, 8582551)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	ah = base.B2i32(r < 0)
	if r < 0 {
		G = ag
	} else {
		G = c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r < 0 {
		H = ai
	} else {
		H = r
	}
	m.StepsLeft = b - 1
	Fn614(m, l0, G, H)
	a = m.M
	b = m.StepsLeft
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if aj < 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(c)))
		m.StepsLeft = b - 1
		Fn1062(m, ak)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	I = 8628041
	m.StepsLeft = b - 1
	s = Fn40(m, c, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	al = Fn612(m, s, 8455847)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn612(m, s, 8627970)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn96(m, l3, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	an = Fn612(m, s, I)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	ap = base.B2i32(t < 0)
	if t < 0 {
		J = ao
	} else {
		J = c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t < 0 {
		K = aq
	} else {
		K = t
	}
	m.StepsLeft = b - 1
	Fn614(m, l0, J, K)
	a = m.M
	b = m.StepsLeft
	ar = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if ar < 0 {
		as = *(*int32)(unsafe.Add(a, uint32(c)))
		m.StepsLeft = b - 1
		Fn1062(m, as)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	B = 8393935
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	au = base.B2i32(n < 0)
	if n < 0 {
		u = at&2147483647 - 1
	} else {
		u = 10
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		h = av
	} else {
		h = n
	}
	m.StepsLeft = b - 1
	i = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	if uint32(u-h) < uint32(i) {
		m.StepsLeft = b - 1
		Fn613(m, l0, u, i+h-u, h, h, i, B)
		a = m.M
		b = m.StepsLeft
	} else {
		if i != 0 {
			aw = *(*int32)(unsafe.Add(a, uint32(l0)))
			if n < 0 {
				C = aw
			} else {
				C = l0
			}
			if i != 0 {
				base.MemoryCopy(m, C+h, B, i)
			} else {
			}
			D = i + h
			ax = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
			if ax < 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
			} else {
				ay = D & 127
				*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ay)
			}
			az = 0
			*(*uint8)(unsafe.Add(a, uint32(D+C))) = uint8(az)
		} else {
		}
	}
	m.G0 = v + 16
	m.StepsLeft = b
	return
}
func Fn102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, x, n, o, y, g, e, z, p, q, d, A, h, i, j, k int32
	var r, s, t, l, u, f, v, w int32
	m.StepsLeft = a - 1
	c = Fn1018(m, l1)
	b = m.M
	a = m.StepsLeft
	x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = int32(*(*int8)(unsafe.Add(b, uint32(l0)+11)))
	if n < 0 {
		goto b
	}
	o = n
c:
	if c == o {
		goto d
	}
	w = 1
e:
	m.StepsLeft = a
	return base.B2i32(w == 0)
b:
	o = x
	goto c
d:
	if c != -1 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn169(m, 8493326)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g < 0 {
		goto i
	}
	p = l0
j:
	q = -1
	if e == q {
		goto k
	}
	d = e
l:
	A = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto m
	}
	h = d
n:
	i = 0
	if h == i {
		f = i
		goto a
	}
	j = p
	k = l1
	r = h
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if s == t {
		goto p
	}
	f = s - t
a:
	if f != 0 {
		goto q
	}
	v = A - base.B2i32(uint32(d) < uint32(c))
r:
	w = v
	goto e
f:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = int32(*(*int8)(unsafe.Add(b, uint32(l0)+11)))
	if g < 0 {
		goto s
	}
	e = g
t:
	if 0 <= uint32(e) {
		goto h
	}
	goto g
s:
	e = y
	goto t
i:
	p = z
	goto j
k:
	d = q
	goto l
m:
	h = c
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	f = i
	goto a
q:
	v = f
	goto r
}
func Fn111(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, d, h, i, j, e, k, f, l, n int32
	var o int64
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	o = int64(*(*uint32)(unsafe.Add(a, uint32(d+60))))
	if o<<32 == -523986010112 {
		i = *(*int32)(unsafe.Add(a, uint32(d+48)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		e = base.B2i32(1 < uint32(j))
	} else {
		e = 1
	}
	if e == 0 {
		m.StepsLeft = c - 1
		k = Fn6957(m, l0, b+12)
		a = m.M
		c = m.StepsLeft
		f = k
	} else {
		f = 1
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	m.G0 = b + 16
	m.StepsLeft = c
	return f
}
func Fn123(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, o, p, E, e, q, F, r, G, f, H, g, s, t, u int32
	var I, J, k, v, K, d, L, w, x, y, h, l, z, A, n, N int32
	var O, P, i, j, Q, B, R, S, T, C int32
	_, _, _ = G, Q, T
	D = m.G0
	c = D - 16
	m.G0 = c
	o = l0 - -64
	m.StepsLeft = b - 1
	p = Fn1044(m, o)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	m.StepsLeft = b - 1
	G = Fn1046(m, o)
	a = m.M
	b = m.StepsLeft
	f = q
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == r {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	v = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	m.StepsLeft = b - 1
	Fn1036(m, 1, d+12)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == v {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if x != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn1036(m, O, 0)
	a = m.M
	b = m.StepsLeft
i:
	P = m.G0
	i = P - 16
	m.G0 = i
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	Q = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(i)+12)), base.Ui32(j), base.Ui32(j)))
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if B == j {
		goto a
	}
	R = 25952368
	m.StepsLeft = b - 1
	Fn1032(m, 25948576, R, B)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if S == 0 {
		goto a
	}
	T = base.AtomicNotify(m, int32(0), int32(25948576), int32(1))
a:
	m.G0 = i + 16
	C = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if C == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	f = f + 4
	goto d
c:
	E = m.G0
	e = E - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8530321
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b - 1
	Fn624(m, 8627643, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = m.G0
	g = H - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c + 4
	s = g + 12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		goto j
	}
k:
	m.G0 = g + 16
	m.G0 = c + 16
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto k
f:
	w = 0
	m.StepsLeft = b - 1
	Fn1036(m, w, w)
	a = m.M
	b = m.StepsLeft
	goto g
l:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	y = k + 28
	h = v
	l = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(h == 28)|base.B2i32(h == 73) == 0 {
		goto n
	}
	n = h
o:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn1036(m, N, 0)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(n == 28)|base.B2i32(n == 73) != 0 {
		goto b
	}
	goto i
n:
	if 3 <= l {
		goto l
	}
	m.StepsLeft = b - 1
	z = Fn1037(m, y, l, 25349932, 0)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if A != 0 {
		h = z
		l = A
		goto m
	}
	n = z
	goto o
}
func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, b, g, h, i, j, k, l, n, o int32
	var e, p int64
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g+48)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+36))
	e = *(*int64)(unsafe.Add(a, uint32(i+d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if e&-4294967296 != -489626271744 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		p = int64(*(*uint32)(unsafe.Add(a, uint32(k)+uint32(_consts[2]))))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = p | -489626271744
	} else {
	}
	m.StepsLeft = c - 1
	l = Fn5491(m, l0, l2, 8479027, b+8)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	m.G0 = b + 16
	m.StepsLeft = c
	return l
}
func Fn193(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, i, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[3]))))
	e = c + 8
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	i = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if d != 0 {
		f = d
	} else {
		f = 71
	}
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, h, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10872(m)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn257(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, n, o, f, g, p, h, q, d, i, j, k, l, c int32
	e = int32(uint32(l1) >> 24)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) <= uint32(e) {
		c = l1
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o+e))))
	g = 0
	if base.B2i32(f == g)&base.B2i32(2 <= uint32(l1)) == g {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) <= uint32(l1) {
		c = l1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		c = l1
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = q
	i = h << 2
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(j) <= uint32(l1|65535) {
		goto d
	}
	c = j<<24 + l1
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return l1&16777215 | f<<24
d:
	k = 4
	l = i - k
	if l != 0 {
		d = d + k
		i = l
		goto c
	}
	c = l1
	goto a
}
func Fn265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, i, H, o, c, d, f, I, p, J, q, r, g, s, t, h int32
	var K, u, j, v, w, x, y, L, z, k, A, B, l, N, O, C int32
	var b, D, P, E, Q, R, S, T, F, G int32
	n = l2 & 65535
	if 56319 < uint32(n) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == H {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if o&64512 != 56320 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 2
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = n<<10 + o - 56613888
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(d) < uint32(p) {
		goto d
	}
	b = f - 2
a:
	if uint32(b) < uint32(f) {
		goto e
	}
	D = c
f:
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	F = d
	G = P
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	m.StepsLeft = e
	return
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(E)+4))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2046)))
	S = *(*int32)(unsafe.Add(a, uint32(E)+16))
	T = *(*int32)(unsafe.Add(a, uint32(R<<2+S+244)))
	F = 65533
	G = T
	goto g
c:
	b = C + d&15
	goto a
h:
	m.StepsLeft = e - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	e = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if J != 0 {
		goto i
	}
	q = 1020
j:
	r = q + int32(uint32(d)>>14)
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(g) <= uint32(r) {
		b = f - 1
		goto a
	}
	s = 1
	t = f - s
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h+r<<(uint(s)%32)))))
	u = K + int32(uint32(d)>>9)&31
	if uint32(g) <= uint32(u) {
		b = t
		goto a
	}
	j = int32(uint32(d) >> 4)
	v = j & 31
	w = int32(*(*int16)(unsafe.Add(a, uint32(h+u<<1))))
	x = w & 65535
	if 0 <= w {
		goto k
	}
	z = f - 1
	k = x&32767 + (j&24 | int32(uint32(v)>>3))
	if uint32(g) <= uint32(k) {
		b = z
		goto a
	}
	A = j & 7
	B = A + k + 1
	if uint32(g) <= uint32(B) {
		b = z
		goto a
	}
	l = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(h+B<<(uint(l)%32)))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(h+k<<(uint(l)%32)))))
	C = N | O<<(uint(A<<(uint(l)%32)+2)%32)&196608
	goto c
i:
	if uint32(p) < 4097 {
		goto h
	}
	q = 64
	goto j
k:
	y = x + v
	if uint32(g) <= uint32(y) {
		b = t
		goto a
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(h+y<<1))))
	C = L
	goto c
e:
	D = I + b<<2
	goto f
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var l, n, I, o, p, c, d, f, J, q, K, r, s, g, t, u int32
	var h, L, v, i, w, x, y, z, N, A, j, B, C, k, O, P int32
	var D, b, E, Q, F, R, S, T, U, G, H int32
	l = l2 & 65535
	if uint32(l) < 56320 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == I {
		goto b
	}
	o = n - 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if p&64512 != 55296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = p<<10 + l - 56613888
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(d) < uint32(q) {
		goto d
	}
	b = f - 2
a:
	if uint32(b) < uint32(f) {
		goto e
	}
	E = c
f:
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	G = d
	H = Q
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	m.StepsLeft = e
	return
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(F)+4))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R)+2046)))
	T = *(*int32)(unsafe.Add(a, uint32(F)+16))
	U = *(*int32)(unsafe.Add(a, uint32(S<<2+T+244)))
	G = 65533
	H = U
	goto g
c:
	b = D + d&15
	goto a
h:
	m.StepsLeft = e - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	e = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if K != 0 {
		goto i
	}
	r = 1020
j:
	s = r + int32(uint32(d)>>14)
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(g) <= uint32(s) {
		b = f - 1
		goto a
	}
	t = 1
	u = f - t
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(h+s<<(uint(t)%32)))))
	v = L + int32(uint32(d)>>9)&31
	if uint32(g) <= uint32(v) {
		b = u
		goto a
	}
	i = int32(uint32(d) >> 4)
	w = i & 31
	x = int32(*(*int16)(unsafe.Add(a, uint32(h+v<<1))))
	y = x & 65535
	if 0 <= x {
		goto k
	}
	A = f - 1
	j = y&32767 + (i&24 | int32(uint32(w)>>3))
	if uint32(g) <= uint32(j) {
		b = A
		goto a
	}
	B = i & 7
	C = B + j + 1
	if uint32(g) <= uint32(C) {
		b = A
		goto a
	}
	k = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(h+C<<(uint(k)%32)))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h+j<<(uint(k)%32)))))
	D = O | P<<(uint(B<<(uint(k)%32)+2)%32)&196608
	goto c
i:
	if uint32(q) < 4097 {
		goto h
	}
	r = 64
	goto j
k:
	z = y + w
	if uint32(g) <= uint32(z) {
		b = u
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(h+z<<1))))
	D = N
	goto c
e:
	E = J + b<<2
	goto f
}
func Fn279(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, k, l, n, o, p, q, c, r, e, s, t int32
	var u, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		if g != 0 {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			m.StepsLeft = b - 1
			Fn1062(m, h)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if i != 0 {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			m.StepsLeft = b - 1
			Fn1062(m, j)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			m.StepsLeft = b - 1
			Fn1062(m, l)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if n != 0 {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			m.StepsLeft = b - 1
			Fn1062(m, o)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if p != 0 {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			m.StepsLeft = b - 1
			Fn1062(m, q)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if d == 25338986 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = 25338986
			c = d - 8
			r = *(*int32)(unsafe.Add(a, uint32(c)))
			e = r - 1
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			if e != 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)+12))
				if s != 0 {
					t = *(*int32)(unsafe.Add(a, uint32(c)+8))
					m.StepsLeft = b - 1
					Fn1062(m, t)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if c == -1 {
				} else {
					u = *(*int32)(unsafe.Add(a, uint32(c)+4))
					f = u - 1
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
func Fn305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, g, d, h, f, l, n, i, o, p, j, q, r, s, e int32
	k = m.G0
	c = k - 16
	m.G0 = c
	g = 1
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(h)+16))
	m.StepsLeft = a - 1
	l = m.T0[f].(func(*base.Module, int32, int32) int32)(m, d, 39)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		e = g
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn300(m, c, n, 257)
	b = m.M
	a = m.StepsLeft
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+13)))
	if 129 <= uint32(i) {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	q = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, d, c+j, i-j)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto b
	}
	e = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	s = m.T0[f].(func(*base.Module, int32, int32) int32)(m, d, 39)
	b = m.M
	a = m.StepsLeft
	e = s
	goto a
c:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	p = m.T0[f].(func(*base.Module, int32, int32) int32)(m, d, o)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto b
	}
	e = g
	goto a
}
func Fn313(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var J, f, j, g, b, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, c, d, ab, E, F, G, h, ac int32
	var H, I, i int32
	J = m.G0
	f = J - 16
	m.G0 = f
	j = l1 & 2147483632
	if j != 0 {
		goto c
	}
d:
	F = l1 & 15
	if F == 0 {
		i = l1
		goto b
	}
	G = F
	h = j
e:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l0+h))))
	if ac < 0 {
		goto f
	}
	H = 1
	I = G - H
	if I != 0 {
		G = I
		h = h + H
		goto e
	}
	i = l1
b:
	m.G0 = f + 16
	m.StepsLeft = e
	return i
c:
	g = 0
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	b = l0 + g
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if base.B2i32(0 <= base.I32_extend8_s(K|(L|(N|(O|(P|(Q|(R|(S|(T|(U|(V|(W|(X|(Y|(Z|aa)))))))))))))))) == 0 {
		goto h
	}
	E = g + 16
	if j != E {
		g = E
		goto g
	}
	goto d
h:
	k = f + 8
	l = 0
	n = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if n < l {
		c = n
		d = l
		goto a
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if o < 0 {
		c = o
		d = 1
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if p < 0 {
		c = p
		d = 2
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if q < 0 {
		c = q
		d = 3
		goto a
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if r < 0 {
		c = r
		d = 4
		goto a
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	if s < 0 {
		c = s
		d = 5
		goto a
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	if t < 0 {
		c = t
		d = 6
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	if u < 0 {
		c = u
		d = 7
		goto a
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
	if v < 0 {
		c = v
		d = 8
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(b)+9)))
	if w < 0 {
		c = w
		d = 9
		goto a
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(b)+10)))
	if x < 0 {
		c = x
		d = 10
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	if y < 0 {
		c = y
		d = 11
		goto a
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+12)))
	if z < 0 {
		c = z
		d = 12
		goto a
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(b)+13)))
	if A < 0 {
		c = A
		d = 13
		goto a
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(b)+14)))
	if B < 0 {
		c = B
		d = 14
		goto a
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+15)))
	D = C >> 31
	c = D & C
	d = D & 15
a:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c)
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = ab + g
	goto b
f:
	i = h
	goto b
}
func Fn352(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, e, d, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[4])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))))
	m.StepsLeft = b - 1
	c = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
		e = 0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(i)
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(h)
		*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
		m.StepsLeft = b - 1
		d = Fn1061(m, 4)
		a = m.M
		b = m.StepsLeft
		if d == e {
			f = 4
			m.StepsLeft = b - 1
			Fn193(m, f, f)
			a = m.M
			b = m.StepsLeft
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = c
			m.StepsLeft = b
			return d
		}
	} else {
		m.StepsLeft = b - 1
		Fn193(m, 4, 28)
		a = m.M
		b = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn364(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, s, t, i, u, v, w, c, j, x, k, f, l, y, d int32
	var e, n, o, z, A, p, B, C, D, q, E, F, G, H, r int32
	var I int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h != s {
		goto a
	}
	switch h - 1 {
	case 0, 2:
		goto b
	case 1, 3:
		goto c
	default:
	case 5:
		goto d
	case 7:
		goto e
	}
f:
	m.StepsLeft = b
	return 12
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if G<<3&8|int32(uint32(H)>>5) != 0 {
		goto g
	}
	r = 12
h:
	m.StepsLeft = b
	return r
a:
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 21525133
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 21525252
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	x = m.G0
	k = 16
	f = x - k
	m.G0 = f
	l = c + 20
	I = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = I
	y = m.G0
	d = y - k
	m.G0 = d
	e = f + 4
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o&j != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	m.StepsLeft = b - 1
	Fn535(m, d, 25335264, D, E, F)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if u != v {
		goto a
	}
	goto f
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 6 < uint32(t) {
		goto j
	}
	i = 12
k:
	m.StepsLeft = b
	return i
c:
	m.StepsLeft = b
	return 13
j:
	i = 13
	goto k
i:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(o) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	m.StepsLeft = b - 1
	Fn535(m, d, 25335236, A, B, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = 13
	goto h
}
func Fn370(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, d, c, p, e, q, r, s, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		m.StepsLeft = b - 1
		Fn1062(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.StepsLeft = b - 1
		Fn1062(m, l)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.StepsLeft = b - 1
		Fn1062(m, o)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 25338986 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 25338986
		c = d - 8
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		e = p - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		if e != 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if q != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(c)+8))
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if c == -1 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				f = s - 1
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
	m.StepsLeft = b
	return
}
func Fn376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, e, g, h, s, t, i, j, k, l, u, c, A, n, v int32
	var B, C, f, o, w, p, q, r, D, x, E, F int32
	var y int64
	z = m.G0
	d = z - 16
	m.G0 = d
	e = d + 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = l1 + l2
	t = g << 1
	if uint32(t) < uint32(s) {
		goto d
	}
	i = t
e:
	if l4 == 1 {
		goto f
	}
	j = 4
g:
	if uint32(j) < uint32(i) {
		goto h
	}
	k = j
i:
	l = 1
	u = 4
	y = base.I64_extend_i32_u(l4) * base.I64_extend_i32_u(k)
	if base.B2i32(int64(uint64(y)>>32) == 0) == 0 {
		goto j
	}
	c = base.I32_wrap_i64(y)
	if uint32(-2147483648-l3) < uint32(c) {
		goto k
	}
	if g != 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	if uint32(l3) <= uint32(c) {
		goto n
	}
	m.StepsLeft = b - 1
	C = Fn10868(m, l3, c)
	a = m.M
	b = m.StepsLeft
	f = C
b:
	if f != 0 {
		o = f
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	w = l
p:
	p = c
	q = 8
	r = w
c:
	*(*int32)(unsafe.Add(a, uint32(e+q))) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D == 1 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	i = s
	goto e
f:
	j = 8
	goto g
h:
	k = i
	goto i
j:
	p = 0
	q = u
	r = l
	goto c
k:
	p = 0
	q = u
	r = l
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	w = 0
	goto p
l:
	if uint32(l3) <= uint32(c) {
		goto r
	}
	m.StepsLeft = b - 1
	n = Fn10868(m, l3, c)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto o
	}
	v = g * l4
	if v != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	o = n
	goto a
r:
	m.StepsLeft = b - 1
	A = Fn1064(m, h, c)
	a = m.M
	b = m.StepsLeft
	f = A
	goto b
s:
	base.MemoryCopy(m, n, h, v)
	goto t
m:
	o = l3
	goto a
n:
	m.StepsLeft = b - 1
	B = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	f = B
	goto b
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn193(m, x, E)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn393(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, h, e, f, g, k, c, l int32
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 2 < uint32(h) {
		goto b
	}
	e = h
c:
	if e == -1 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 0
e:
	if f == -1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11165(m, d+8, l0, f+1, 22688760)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if g != -2147483647 {
		goto f
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return
g:
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn193(m, g, l)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 17
	*(*int32)(unsafe.Add(b, uint32(c))) = 25335952
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_extend_i32_u(c) | 163208757248
	m.StepsLeft = a - 1
	Fn197(m, 8389316, c+8, 25336032)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = j
	goto c
d:
	f = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	goto e
f:
	if g != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn197(m, 25335952, 35, 25336016)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn399(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, d, J, t, u, v, w, K, x, L, g, p, c, e, h int32
	var j, k, y, q, f, z, A, B, C, D, E, F, l, G, n, N int32
	var O, o, H, i, I int32
	_ = J
	r = 4
	s = l0 + r
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = base.B2i32(10 < uint32(d))
	if 10 < uint32(d) {
		goto h
	}
	t = 80
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	if 10 < uint32(d) {
		goto j
	}
	v = 10
k:
	if u != v {
		goto l
	}
	L = m.G0
	g = L - 16
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 10 < uint32(c) {
		goto m
	}
	e = c
n:
	if e == -1 {
		goto e
	}
	if e != 0 {
		goto o
	}
	h = 0
p:
	if h == -1 {
		goto e
	}
	j = h + 1
	if uint32(j) < uint32(e) {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 10
	if uint32(c) <= uint32(y) {
		goto r
	}
	q = c
s:
	if 10 <= uint32(h) {
		goto t
	}
	if 11 <= uint32(c) {
		goto u
	}
c:
	m.G0 = g + 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = N
	H = s
	i = O
v:
	if o == 0 {
		goto f
	}
	I = o << 3
	if I == 0 {
		goto f
	}
	base.MemoryCopy(m, i+8, i, I)
f:
	*(*int32)(unsafe.Add(a, uint32(H))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	m.StepsLeft = b
	return
h:
	t = r
	goto i
j:
	v = d
	goto k
l:
	if 10 < uint32(d) {
		goto w
	}
	w = l0 + 80
x:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 10 < uint32(d) {
		goto y
	}
	x = l0
z:
	o = u
	H = w
	i = x
	goto v
w:
	w = s
	goto x
y:
	x = K
	goto z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto c
g:
	G = c << 3
	if G == 0 {
		n = l
		goto a
	}
	base.MemoryCopy(m, l, l0, G)
	n = l
	goto a
u:
	E = p << 3
	if E != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = p
	F = q << 3
	if base.B2i32(536870911 < uint32(c))|base.B2i32(2147483645 <= uint32(F)) == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, g+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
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
m:
	e = p
	goto n
o:
	h = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	goto p
r:
	q = y
	goto s
t:
	if c == j {
		goto c
	}
	if 536870910 < uint32(h) {
		goto d
	}
	f = j << 3
	if 2147483644 < uint32(f) {
		goto d
	}
	if uint32(c) < 11 {
		goto D
	}
	if 536870911 < uint32(c) {
		goto d
	}
	if uint32(q<<3) < 2147483645 {
		goto E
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
	Fn193(m, 4, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	D = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		l = D
		goto g
	}
	goto b
E:
	if f == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	C = Fn1064(m, k, f)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto b
	}
	n = C
	goto a
D:
	if f == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	z = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto b
	}
	l = z
	goto g
G:
	A = 0
	m.StepsLeft = b - 1
	B = Fn10868(m, 4, A)
	a = m.M
	b = m.StepsLeft
	if B == A {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	n = B
	goto a
A:
	base.MemoryCopy(m, l0, k, E)
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, d, i, j, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if 65536 <= uint32(l2) {
		goto a
	}
	d = l2
b:
	m.StepsLeft = a - 1
	Fn412(m, b, l1, d)
	c = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(c, uint32(b)+4))
	j = *(*int32)(unsafe.Add(c, uint32(b)))
	e = j
	f = i
c:
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(c, uint32(l0))) = e
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn412(m, b+8, l1, int32(uint32(l2)>>10)-10304)
	c = m.M
	a = m.StepsLeft
	h = *(*int32)(unsafe.Add(c, uint32(b)+8))
	switch h - 1 {
	case 0, 2:
	default:
		e = 0
		f = 0
		goto c
	}
	d = l2&1023 | -9216
	goto b
}
func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, h, i, c, H, I, e, J, o, K, p, q, f, r, s int32
	var g, L, t, j, u, v, w, x, N, y, k, z, A, l, O, P int32
	var B, d, C, Q, n, D, E int32
	if l0 != l1 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 4278190080 <= uint32(i) {
		goto f
	}
g:
	E = h + 4
	if E != l1 {
		h = E
		goto e
	}
	goto d
f:
	c = i & 16777215
	if uint32(c) <= 65535 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if uint32(c) < uint32(o) {
		goto i
	}
	d = e - 2
a:
	if uint32(d) < uint32(e) {
		goto j
	}
	C = l2
k:
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	n = Q
l:
	if n&1073741312 == 55296 {
		goto m
	}
	D = 0
n:
	*(*int32)(unsafe.Add(a, uint32(h))) = D | c
	goto g
h:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G+int32(uint32(c)>>5)&524286))))
	I = *(*int32)(unsafe.Add(a, uint32(F+(H+i&63)<<2)))
	n = I
	goto l
b:
	d = B + c&15
	goto a
o:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+44)))
	if K != 0 {
		goto p
	}
	p = 1020
q:
	q = p + int32(uint32(c)>>14)
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(f) <= uint32(q) {
		d = e - 1
		goto a
	}
	r = 1
	s = e - r
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(g+q<<(uint(r)%32)))))
	t = L + int32(uint32(c)>>9)&31
	if uint32(f) <= uint32(t) {
		d = s
		goto a
	}
	j = int32(uint32(c) >> 4)
	u = j & 31
	v = int32(*(*int16)(unsafe.Add(a, uint32(g+t<<1))))
	w = v & 65535
	if 0 <= v {
		goto r
	}
	y = e - 1
	k = w&32767 + (j&24 | int32(uint32(u)>>3))
	if uint32(f) <= uint32(k) {
		d = y
		goto a
	}
	z = j & 7
	A = z + k + 1
	if uint32(f) <= uint32(A) {
		d = y
		goto a
	}
	l = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g+A<<(uint(l)%32)))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g+k<<(uint(l)%32)))))
	B = O | P<<(uint(z<<(uint(l)%32)+2)%32)&196608
	goto b
p:
	if uint32(o) < 4097 {
		goto o
	}
	p = 64
	goto q
r:
	x = w + u
	if uint32(f) <= uint32(x) {
		d = s
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(g+x<<1))))
	B = N
	goto b
j:
	C = J + d<<2
	goto k
m:
	D = n << 24
	goto n
}
func Fn420(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var c, e, f, g, h, i, k, l, r, d, j, n, s, o, p, q int32
	var t, u int64
	e = l0
	g = l0 + 8
	i = 0
	c = e
	f = g
	h = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	l = int32(uint32(k) >> 24)
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if uint32(l) < uint32(r) {
		goto b
	}
c:
	p = 8
	q = f + p
	if q != l0+l1<<3 {
		e = f
		g = q
		i = h + p
		c = e
		f = g
		h = i
		goto a
	}
	m.StepsLeft = a
	return
b:
	t = int64(*(*uint32)(unsafe.Add(b, uint32(c)+12)))
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + d
	u = *(*int64)(unsafe.Add(b, uint32(j)))
	*(*int64)(unsafe.Add(b, uint32(j+8))) = u
	if d == 0 {
		o = l0
		goto e
	}
	n = d - 8
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j-5))))
	if uint32(l) < uint32(s) {
		d = n
		goto d
	}
	o = l0 + n + 8
e:
	*(*int64)(unsafe.Add(b, uint32(o))) = base.I64_extend_i32_u(k) | t<<32
	goto c
}
func Fn426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, g, o, h, d, p, q, ak, al, am, r, s, t, an, u int32
	var L, ao, N, O, ap, P, Q, R, i, j, e, v, w, aq, ar, as int32
	var x, y, z, at, A, S, au, T, U, av, V, W, X, k, l, f int32
	var B, C, aw, ax, ay, D, E, F, az, G, Y, aA, Z, aa, aB, ab int32
	var ac, ad, H, I, J, aC, K, ae, aD, af, ag, aE, ah, ai, aj int32
	if 8 <= uint32(l3) {
		c = int32(uint32(l3) >> 3)
		n = c << 5
		g = l0 + n
		o = c * 56
		h = l0 + o
		if 8 <= uint32(c) {
			d = int32(uint32(c) >> 3)
			p = d << 5
			q = d * 56
			m.StepsLeft = a - 1
			ak = Fn426(m, l0, l0+p, l0+q, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			al = Fn426(m, g, g+p, g+q, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			am = Fn426(m, h, h+p, h+q, d)
			b = m.M
			a = m.StepsLeft
			r = ak
			s = al
			t = am
		} else {
			r = l0
			s = g
			t = h
		}
		an = *(*int32)(unsafe.Add(b, uint32(r)))
		u = 24
		L = int32(uint32(an) >> (uint(u) % 32))
		ao = *(*int32)(unsafe.Add(b, uint32(s)))
		N = int32(uint32(ao) >> (uint(u) % 32))
		O = base.B2i32(uint32(L) < uint32(N))
		ap = *(*int32)(unsafe.Add(b, uint32(t)))
		P = int32(uint32(ap) >> (uint(u) % 32))
		if O^base.B2i32(uint32(N) < uint32(P)) != 0 {
			Q = t
		} else {
			Q = s
		}
		if O^base.B2i32(uint32(L) < uint32(P)) != 0 {
			R = r
		} else {
			R = Q
		}
		i = l1 + n
		j = l1 + o
		if 8 <= uint32(c) {
			e = int32(uint32(c) >> 3)
			v = e << 5
			w = e * 56
			m.StepsLeft = a - 1
			aq = Fn426(m, l1, l1+v, l1+w, e)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			ar = Fn426(m, i, i+v, i+w, e)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			as = Fn426(m, j, j+v, j+w, e)
			b = m.M
			a = m.StepsLeft
			x = aq
			y = ar
			z = as
		} else {
			x = l1
			y = i
			z = j
		}
		at = *(*int32)(unsafe.Add(b, uint32(x)))
		A = 24
		S = int32(uint32(at) >> (uint(A) % 32))
		au = *(*int32)(unsafe.Add(b, uint32(y)))
		T = int32(uint32(au) >> (uint(A) % 32))
		U = base.B2i32(uint32(S) < uint32(T))
		av = *(*int32)(unsafe.Add(b, uint32(z)))
		V = int32(uint32(av) >> (uint(A) % 32))
		if U^base.B2i32(uint32(T) < uint32(V)) != 0 {
			W = z
		} else {
			W = y
		}
		if U^base.B2i32(uint32(S) < uint32(V)) != 0 {
			X = x
		} else {
			X = W
		}
		k = l2 + n
		l = l2 + o
		if 8 <= uint32(c) {
			f = int32(uint32(c) >> 3)
			B = f << 5
			C = f * 56
			m.StepsLeft = a - 1
			aw = Fn426(m, l2, l2+B, l2+C, f)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			ax = Fn426(m, k, k+B, k+C, f)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			ay = Fn426(m, l, l+B, l+C, f)
			b = m.M
			a = m.StepsLeft
			D = aw
			E = ax
			F = ay
		} else {
			D = l2
			E = k
			F = l
		}
		az = *(*int32)(unsafe.Add(b, uint32(D)))
		G = 24
		Y = int32(uint32(az) >> (uint(G) % 32))
		aA = *(*int32)(unsafe.Add(b, uint32(E)))
		Z = int32(uint32(aA) >> (uint(G) % 32))
		aa = base.B2i32(uint32(Y) < uint32(Z))
		aB = *(*int32)(unsafe.Add(b, uint32(F)))
		ab = int32(uint32(aB) >> (uint(G) % 32))
		if aa^base.B2i32(uint32(Z) < uint32(ab)) != 0 {
			ac = F
		} else {
			ac = E
		}
		if aa^base.B2i32(uint32(Y) < uint32(ab)) != 0 {
			ad = D
		} else {
			ad = ac
		}
		H = R
		I = X
		J = ad
	} else {
		H = l0
		I = l1
		J = l2
	}
	aC = *(*int32)(unsafe.Add(b, uint32(H)))
	K = 24
	ae = int32(uint32(aC) >> (uint(K) % 32))
	aD = *(*int32)(unsafe.Add(b, uint32(I)))
	af = int32(uint32(aD) >> (uint(K) % 32))
	ag = base.B2i32(uint32(ae) < uint32(af))
	aE = *(*int32)(unsafe.Add(b, uint32(J)))
	ah = int32(uint32(aE) >> (uint(K) % 32))
	if ag^base.B2i32(uint32(af) < uint32(ah)) != 0 {
		ai = J
	} else {
		ai = I
	}
	if ag^base.B2i32(uint32(ae) < uint32(ah)) != 0 {
		aj = H
	} else {
		aj = ai
	}
	m.StepsLeft = a
	return aj
}
func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, g, o, h, d, p, q, ak, al, am, r, s, t, an, u int32
	var L, ao, N, O, ap, P, Q, R, i, j, e, v, w, aq, ar, as int32
	var x, y, z, at, A, S, au, T, U, av, V, W, X, k, l, f int32
	var B, C, aw, ax, ay, D, E, F, az, G, Y, aA, Z, aa, aB, ab int32
	var ac, ad, H, I, J, aC, K, ae, aD, af, ag, aE, ah, ai, aj int32
	if 8 <= uint32(l3) {
		c = int32(uint32(l3) >> 3)
		n = c << 4
		g = l0 + n
		o = c * 28
		h = l0 + o
		if 8 <= uint32(c) {
			d = int32(uint32(c) >> 3)
			p = d << 4
			q = d * 28
			m.StepsLeft = a - 1
			ak = Fn438(m, l0, l0+p, l0+q, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			al = Fn438(m, g, g+p, g+q, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			am = Fn438(m, h, h+p, h+q, d)
			b = m.M
			a = m.StepsLeft
			r = ak
			s = al
			t = am
		} else {
			r = l0
			s = g
			t = h
		}
		an = *(*int32)(unsafe.Add(b, uint32(r)))
		u = 24
		L = int32(uint32(an) >> (uint(u) % 32))
		ao = *(*int32)(unsafe.Add(b, uint32(s)))
		N = int32(uint32(ao) >> (uint(u) % 32))
		O = base.B2i32(uint32(L) < uint32(N))
		ap = *(*int32)(unsafe.Add(b, uint32(t)))
		P = int32(uint32(ap) >> (uint(u) % 32))
		if O^base.B2i32(uint32(N) < uint32(P)) != 0 {
			Q = t
		} else {
			Q = s
		}
		if O^base.B2i32(uint32(L) < uint32(P)) != 0 {
			R = r
		} else {
			R = Q
		}
		i = l1 + n
		j = l1 + o
		if 8 <= uint32(c) {
			e = int32(uint32(c) >> 3)
			v = e << 4
			w = e * 28
			m.StepsLeft = a - 1
			aq = Fn438(m, l1, l1+v, l1+w, e)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			ar = Fn438(m, i, i+v, i+w, e)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			as = Fn438(m, j, j+v, j+w, e)
			b = m.M
			a = m.StepsLeft
			x = aq
			y = ar
			z = as
		} else {
			x = l1
			y = i
			z = j
		}
		at = *(*int32)(unsafe.Add(b, uint32(x)))
		A = 24
		S = int32(uint32(at) >> (uint(A) % 32))
		au = *(*int32)(unsafe.Add(b, uint32(y)))
		T = int32(uint32(au) >> (uint(A) % 32))
		U = base.B2i32(uint32(S) < uint32(T))
		av = *(*int32)(unsafe.Add(b, uint32(z)))
		V = int32(uint32(av) >> (uint(A) % 32))
		if U^base.B2i32(uint32(T) < uint32(V)) != 0 {
			W = z
		} else {
			W = y
		}
		if U^base.B2i32(uint32(S) < uint32(V)) != 0 {
			X = x
		} else {
			X = W
		}
		k = l2 + n
		l = l2 + o
		if 8 <= uint32(c) {
			f = int32(uint32(c) >> 3)
			B = f << 4
			C = f * 28
			m.StepsLeft = a - 1
			aw = Fn438(m, l2, l2+B, l2+C, f)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			ax = Fn438(m, k, k+B, k+C, f)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			ay = Fn438(m, l, l+B, l+C, f)
			b = m.M
			a = m.StepsLeft
			D = aw
			E = ax
			F = ay
		} else {
			D = l2
			E = k
			F = l
		}
		az = *(*int32)(unsafe.Add(b, uint32(D)))
		G = 24
		Y = int32(uint32(az) >> (uint(G) % 32))
		aA = *(*int32)(unsafe.Add(b, uint32(E)))
		Z = int32(uint32(aA) >> (uint(G) % 32))
		aa = base.B2i32(uint32(Y) < uint32(Z))
		aB = *(*int32)(unsafe.Add(b, uint32(F)))
		ab = int32(uint32(aB) >> (uint(G) % 32))
		if aa^base.B2i32(uint32(Z) < uint32(ab)) != 0 {
			ac = F
		} else {
			ac = E
		}
		if aa^base.B2i32(uint32(Y) < uint32(ab)) != 0 {
			ad = D
		} else {
			ad = ac
		}
		H = R
		I = X
		J = ad
	} else {
		H = l0
		I = l1
		J = l2
	}
	aC = *(*int32)(unsafe.Add(b, uint32(H)))
	K = 24
	ae = int32(uint32(aC) >> (uint(K) % 32))
	aD = *(*int32)(unsafe.Add(b, uint32(I)))
	af = int32(uint32(aD) >> (uint(K) % 32))
	ag = base.B2i32(uint32(ae) < uint32(af))
	aE = *(*int32)(unsafe.Add(b, uint32(J)))
	ah = int32(uint32(aE) >> (uint(K) % 32))
	if ag^base.B2i32(uint32(af) < uint32(ah)) != 0 {
		ai = J
	} else {
		ai = I
	}
	if ag^base.B2i32(uint32(ae) < uint32(ah)) != 0 {
		aj = H
	} else {
		aj = ai
	}
	m.StepsLeft = a
	return aj
}
func Fn464(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, i, I, z, j, e, d, A, s, f, n, o, p, B, J, K int32
	var t, L, u, C, D, N, q, E, v, F, O, w, P, x, Q, y int32
	var k, r, R, G, l, S, T, h int32
	var g, b, U int64
	H = m.G0
	i = H - 32
	m.G0 = i
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = i + 12
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto d
	}
	A = d - 7
	if uint32(A) <= uint32(d) {
		goto h
	}
	s = 0
i:
	f = 0
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	o = base.I32_extend8_s(n)
	if 0 <= o {
		goto k
	}
	g = 1103806595072
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[7]))))
	switch L - 2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		b = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = b | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if S == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = i + 32
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto o
h:
	s = A
	goto i
b:
	if uint32(l) < uint32(d) {
		f = l
		goto j
	}
	goto d
e:
	if uint32(d) <= uint32(k) {
		l = k
		goto b
	}
	r = k
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(e+r))))
	if R < 0 {
		l = r
		goto b
	}
	G = r + 1
	if d != G {
		r = G
		goto q
	}
	goto d
r:
	l = f + 1
	goto b
k:
	if ((e+3)&-4-e-f)&3 != 0 {
		goto r
	}
	if uint32(s) <= uint32(f) {
		k = f
		goto e
	}
	p = f
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = e + p
	J = *(*int32)(unsafe.Add(a, uint32(B+4)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if (J|K)&-2139062144 != 0 {
		k = p
		goto e
	}
	t = p + 8
	if uint32(t) < uint32(s) {
		p = t
		goto s
	}
	k = t
	goto e
f:
	l = y + 1
	goto b
c:
	x = f + 2
	if uint32(d) <= uint32(x) {
		b = 0
		goto a
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e+x))))
	if Q <= -65 {
		y = x
		goto f
	}
	b = 2203318222848
	goto a
t:
	v = int32(*(*int8)(unsafe.Add(a, uint32(e+D))))
	switch n - 240 {
	case 0:
		goto u
	default:
	case 4:
		goto v
	}
	if 2 < uint32((o+15)&255) {
		b = g
		goto a
	}
	if v < -64 {
		goto g
	}
	b = g
	goto a
w:
	q = int32(*(*int8)(unsafe.Add(a, uint32(e+C))))
	E = n - 224
	if E != 0 {
		goto x
	}
	if q&-32 == -96 {
		goto c
	}
	b = g
	goto a
y:
	N = int32(*(*int8)(unsafe.Add(a, uint32(e+u))))
	if -65 < N {
		b = g
		goto a
	}
	y = u
	goto f
n:
	D = f + 1
	if uint32(D) < uint32(d) {
		goto t
	}
	b = 0
	goto a
m:
	C = f + 1
	if uint32(C) < uint32(d) {
		goto w
	}
	b = 0
	goto a
l:
	u = f + 1
	if uint32(u) < uint32(d) {
		goto y
	}
	b = 0
	goto a
z:
	if 12 <= uint32((o+31)&255) {
		goto A
	}
	if q < -64 {
		goto c
	}
	b = g
	goto a
B:
	if -97 < q {
		b = g
		goto a
	}
	goto c
x:
	if E == 13 {
		goto B
	}
	goto z
A:
	if o&-2 != -18 {
		b = g
		goto a
	}
	if q < -64 {
		goto c
	}
	b = g
	goto a
g:
	F = f + 2
	if uint32(d) <= uint32(F) {
		goto C
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(e+F))))
	if -65 < O {
		goto D
	}
	w = f + 3
	if uint32(d) <= uint32(w) {
		b = 0
		goto a
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(e+w))))
	if P < -64 {
		y = w
		goto f
	}
	b = 3302829850624
	goto a
v:
	if -113 < v {
		b = g
		goto a
	}
	goto g
u:
	if uint32((v+112)&255) < 48 {
		goto g
	}
	b = g
	goto a
C:
	b = 0
	goto a
D:
	b = 2203318222848
	goto a
p:
	U = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	T = m.G0
	h = T - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 22761284
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(h+8) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(h) | 163208757248
	m.StepsLeft = c - 1
	Fn197(m, 8389312, h+16, 22761300)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, r, e, g, h, s, t, i, j, k, u, c, A, l, v int32
	var B, C, f, n, w, o, p, q, D, x, E, F int32
	var y int64
	z = m.G0
	d = z - 16
	m.G0 = d
	r = 4
	e = d + r
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = l1 + l2
	t = g << 1
	if uint32(t) < uint32(s) {
		goto d
	}
	i = t
e:
	if uint32(i) <= 4 {
		goto f
	}
	j = i
g:
	k = 1
	u = 4
	y = base.I64_extend_i32_u(l4) * base.I64_extend_i32_u(j)
	if base.B2i32(int64(uint64(y)>>32) == 0) == 0 {
		goto h
	}
	c = base.I32_wrap_i64(y)
	if uint32(-2147483648-l3) < uint32(c) {
		goto i
	}
	if g != 0 {
		goto j
	}
	if c == 0 {
		goto k
	}
	if uint32(l3) <= uint32(c) {
		goto l
	}
	m.StepsLeft = b - 1
	C = Fn10868(m, l3, c)
	a = m.M
	b = m.StepsLeft
	f = C
b:
	if f != 0 {
		n = f
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	w = k
n:
	o = c
	p = 8
	q = w
c:
	*(*int32)(unsafe.Add(a, uint32(e+p))) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D == 1 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	i = s
	goto e
f:
	j = r
	goto g
h:
	o = 0
	p = u
	q = k
	goto c
i:
	o = 0
	p = u
	q = k
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	w = 0
	goto n
j:
	if uint32(l3) <= uint32(c) {
		goto p
	}
	m.StepsLeft = b - 1
	l = Fn10868(m, 4, 3)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto m
	}
	v = g * l4
	if v != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	n = l
	goto a
p:
	m.StepsLeft = b - 1
	A = Fn1064(m, h, c)
	a = m.M
	b = m.StepsLeft
	f = A
	goto b
q:
	base.MemoryCopy(m, l, h, v)
	goto r
k:
	n = l3
	goto a
l:
	m.StepsLeft = b - 1
	B = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	f = B
	goto b
o:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn193(m, x, E)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn492(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, h, e, f, g, k, c, l int32
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 2 < uint32(h) {
		goto b
	}
	e = h
c:
	if e == -1 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 0
e:
	if f == -1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11165(m, d+8, l0, f+1, 22689136)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if g != -2147483647 {
		goto f
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return
g:
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn193(m, g, l)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 17
	*(*int32)(unsafe.Add(b, uint32(c))) = 25335952
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_extend_i32_u(c) | 163208757248
	m.StepsLeft = a - 1
	Fn197(m, 8389316, c+8, 25336032)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = j
	goto c
d:
	f = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	goto e
f:
	if g != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn197(m, 25335952, 35, 25336016)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, d, f, k, g, h, i, l, j, r, n, c, o, p, s int32
	var e int32
	q = m.G0
	b = q - 16
	m.G0 = b
	d = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + k<<(uint(d)%32)
	if k == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + 2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 63487 < uint32((g - -8192)&65535) {
		goto c
	}
	o = g
d:
	if l1 != o {
		e = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32(s-p) >> 1)
	e = 0
a:
	m.G0 = b + 16
	return e
c:
	h = b + 8
	i = 1114112
	l = g & 65535
	if 56319 < uint32(l) {
		c = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if j == r {
		c = i
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if n&64512 != 56320 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j + 2
	c = l<<10 + n - 56613888
b:
	if c == 1114112 {
		e = d
		goto a
	}
	o = c
	goto d
}
func Fn526(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, i, H, B, l, q, C, d, I, j, r, c, J, s, k, t int32
	var e, n, D, u, E, v, F, o, p, w, x, y, z, f, g, A int32
	var K, h, L int32
	_ = J
	G = m.G0
	i = G - 16
	m.G0 = i
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 32 < uint32(B) {
		goto e
	}
	l = B
f:
	if l == -1 {
		goto d
	}
	if l != 0 {
		goto g
	}
	q = 0
h:
	if q == -1 {
		goto d
	}
	C = i + 8
	d = q + 1
	I = m.G0
	j = I - 16
	m.G0 = j
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = base.B2i32(32 < uint32(c))
	if 32 < uint32(c) {
		goto i
	}
	s = c
j:
	if uint32(s) <= uint32(d) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Fn193(m, A, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G0
	h = K - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(h))) = 25335952
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(h) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389316, h+8, 25336032)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = H
	goto f
g:
	q = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(l)) % 32))
	goto h
m:
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if A != -2147483647 {
		goto n
	}
	m.G0 = i + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	m.G0 = j + 16
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	f = y
	g = -2147483647
	goto a
i:
	s = r
	goto j
k:
	if 32 < uint32(c) {
		goto o
	}
	k = 32
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 33 <= uint32(d) {
		goto q
	}
	D = -2147483647
	if uint32(c) < 33 {
		w = c
		x = D
		goto c
	}
	u = r << 1
	if u != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	E = k << 1
	if base.B2i32(uint32(E) < 2147483647)&base.B2i32(0 <= k) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, j+8, 25311832, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	k = c
	goto p
c:
	f = w
	g = x
	goto a
t:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	w = u
	x = D
	goto c
u:
	if 2147483646 < uint32(e) {
		goto v
	}
	if 33 <= uint32(c) {
		goto w
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto x
	}
y:
	f = e
	g = 2
	goto a
q:
	if d == c {
		w = c
		x = -2147483647
		goto c
	}
	e = d << 1
	n = 0
	if n <= d {
		goto u
	}
	f = e
	g = n
	goto a
r:
	base.MemoryCopy(m, l0, t, u)
	goto s
v:
	f = e
	g = n
	goto a
x:
	p = c << 1
	if p == 0 {
		y = p
		z = o
		goto b
	}
	base.MemoryCopy(m, o, l0, p)
	y = p
	z = o
	goto b
w:
	v = k << 1
	if base.B2i32(k < 0)|base.B2i32(2147483647 <= uint32(v)) != 0 {
		f = v
		g = n
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn1064(m, t, e)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto y
	}
	y = v
	z = F
	goto b
n:
	if A != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn529(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, h, e, f, g, k, c, l int32
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 2 < uint32(h) {
		goto b
	}
	e = h
c:
	if e == -1 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 0
e:
	if f == -1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11165(m, d+8, l0, f+1, 25311832)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if g != -2147483647 {
		goto f
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return
g:
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn193(m, g, l)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 17
	*(*int32)(unsafe.Add(b, uint32(c))) = 25335952
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_extend_i32_u(c) | 163208757248
	m.StepsLeft = a - 1
	Fn197(m, 8389316, c+8, 25336032)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = j
	goto c
d:
	f = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	goto e
f:
	if g != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn197(m, 25335952, 35, 25336016)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, f, e, i, t, j, g, d, k, u, v, h, l, n, o int32
	var p, q, w, r, x, y int32
	s = m.G0
	c = s - 16
	m.G0 = c
	f = l1 + l2
	if uint32(f) < uint32(l2) {
		m.StepsLeft = b - 1
		Fn195(m)
		a = m.M
		b = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = c + 4
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		j = i << 1
		if uint32(j) < uint32(f) {
			g = f
		} else {
			g = j
		}
		if uint32(g) <= 8 {
			d = 8
		} else {
			d = g
		}
		k = 0
		if d < k {
			o = 1
			p = k
			q = 4
		} else {
			if i != 0 {
				m.StepsLeft = b - 1
				u = Fn1064(m, t, d)
				a = m.M
				b = m.StepsLeft
				h = u
			} else {
				m.StepsLeft = b - 1
				v = Fn1061(m, d)
				a = m.M
				b = m.StepsLeft
				h = v
			}
			if h == 0 {
				l = 1
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
				n = l
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
				n = 0
			}
			o = n
			p = d
			q = 8
		}
		*(*int32)(unsafe.Add(a, uint32(q+e))) = p
		*(*int32)(unsafe.Add(a, uint32(e))) = o
		w = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if w == 1 {
			r = *(*int32)(unsafe.Add(a, uint32(c)+8))
			x = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if r != 0 {
				m.StepsLeft = b - 1
				Fn193(m, r, x)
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
			y = *(*int32)(unsafe.Add(a, uint32(c)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
			m.G0 = c + 16
			m.StepsLeft = b
			return
		}
	}
}
func Fn562(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, d, j, k, l, e int32
	var f int64
	_ = l
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == -2147483648 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
		d = *(*int32)(unsafe.Add(a, uint32(i)))
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(d)+4))
		m.StepsLeft = c - 1
		l = Fn201(m, b+20, 25335132, j, k)
		a = m.M
		c = m.StepsLeft
		e = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		f = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(l1))) = f
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25335876
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, ac, ad, ae, af, ag, j, ah, d, C, ai, D, E, e, aj, F int32
	var G, H, I, k, l, n, ak, o, al, p, J, am, an, ao, ap, q int32
	var f, K, aq, L, N, g, ar, O, P, Q, R, r, s, t, as, u int32
	var at, v, S, au, av, aw, w, h, T, ax, U, V, i, ay, W, X int32
	var Y, Z, x, y, z, az, A, aA, B, aa, aB int32
	_, _, _, _, _, _, _, _, _ = ab, ad, ah, am, ao, au, av, aw, aB
	m.StepsLeft = b - 1
	ab = Fn1044(m, 25945320)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 1 {
		goto g
	}
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		goto l
	}
	aw = 25945320
	w = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	T = h & 128
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	U = h & 15
	if U == w {
		y = w
		z = w
		goto a
	}
	V = m.G1
	i = V + 52
	ay = *(*int32)(unsafe.Add(a, uint32(i)+20))
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	if ay != W&1073741823 {
		goto b
	}
	if h&3 != 1 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	if X == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = X - 1
m:
	m.StepsLeft = b
	return
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ad = Fn1039(m, 25945344, 25945320, 0)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == 1 {
		goto g
	}
	goto k
l:
	ag = 1
	j = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(ag))
	ah = 25945320
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	C = d & 128
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	D = d & 15
	if D == j {
		l = j
		n = j
		goto c
	}
	E = m.G1
	e = E + 52
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	if aj != F&1073741823 {
		goto d
	}
	if d&3 != 1 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	if G == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = G - 1
n:
	m.StepsLeft = b - 1
	m.T0[l2].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	an = 25945320
	m.StepsLeft = b - 1
	ao = Fn1044(m, an)
	a = m.M
	b = m.StepsLeft
	ap = -1
	q = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(ap))
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	K = f & 128
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	L = f & 15
	if L == q {
		s = q
		t = q
		goto e
	}
	N = m.G1
	g = N + 52
	ar = *(*int32)(unsafe.Add(a, uint32(g)+20))
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	if ar != O&1073741823 {
		goto f
	}
	if f&3 != 1 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	if P == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = P - 1
o:
	m.StepsLeft = b - 1
	av = Fn11036(m, 25945344, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	goto n
c:
	ak = 25945324
p:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	al = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[10])), base.Ui32(o), base.Ui32(l)))
	if o != al {
		goto p
	}
	p = 0
	if base.B2i32(D == p)|base.B2i32(C == p) == p {
		goto q
	}
r:
	J = 0
	if base.B2i32(ai == J)&base.B2i32(J <= o) != 0 {
		goto d
	}
	am = base.AtomicNotify(m, ak, int32(0), int32(1))
	goto d
i:
	if C != 0 {
		goto s
	}
t:
	H = F << 1 & (d << 29) >> 31 & 2147483647
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	if k == E+124 {
		l = H
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k-4))) = I
	l = H
	n = e
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 25945336
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = 0
	goto r
f:
	goto o
e:
	as = 25945324
u:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	at = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[10])), base.Ui32(u), base.Ui32(s)))
	if u != at {
		goto u
	}
	v = 0
	if base.B2i32(L == v)|base.B2i32(K == v) == v {
		goto v
	}
w:
	S = 0
	if base.B2i32(aq == S)&base.B2i32(S <= u) != 0 {
		goto f
	}
	au = base.AtomicNotify(m, as, int32(0), int32(1))
	goto f
j:
	if K != 0 {
		goto x
	}
y:
	Q = O << 1 & (f << 29) >> 31 & 2147483647
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	if r == N+124 {
		s = Q
		t = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r-4))) = R
	s = Q
	t = g
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 25945336
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = 0
	goto w
b:
	goto m
a:
	az = 25945324
z:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	aA = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[10])), base.Ui32(A), base.Ui32(y)))
	if A != aA {
		goto z
	}
	B = 0
	if base.B2i32(U == B)|base.B2i32(T == B) == B {
		goto A
	}
B:
	aa = 0
	if base.B2i32(ax == aa)&base.B2i32(aa <= A) != 0 {
		goto b
	}
	aB = base.AtomicNotify(m, az, int32(0), int32(1))
	goto b
h:
	if T != 0 {
		goto C
	}
D:
	Y = W << 1 & (h << 29) >> 31 & 2147483647
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(Z))) = x
	if x == V+124 {
		y = Y
		z = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x-4))) = Z
	y = Y
	z = i
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = 25945336
	goto D
A:
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = 0
	goto B
}
func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, e, f, g, d, h int32
	a = l2
	if uint32(a) < 2147483639 {
		if uint32(a) <= 10 {
			*(*uint8)(unsafe.Add(c, uint32(l0)+11)) = uint8(a)
			d = l0
		} else {
			e = 2147483640
			f = a & e
			m.StepsLeft = b - 1
			g = Fn909(m, f+8)
			c = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(c, uint32(l0)+8)) = f - e
			*(*int32)(unsafe.Add(c, uint32(l0)+4)) = a
			*(*int32)(unsafe.Add(c, uint32(l0))) = g
			d = g
		}
		if a != 0 {
			base.MemoryCopy(m, d, l1, a)
		} else {
		}
		h = 0
		*(*uint8)(unsafe.Add(c, uint32(d+a))) = uint8(h)
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	c = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, g, k, l, n, c, p, q, r, o, h, i, j int32
	f = 0
	if l2 <= f {
		j = f
		goto a
	}
	d = l1
	e = f
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(g) < uint32(k) {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+40))
	m.StepsLeft = a - 1
	o = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	if o == -1 {
		j = e
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(o)
	h = 1
d:
	i = h + e
	if i < l2 {
		d = d + h
		e = i
		goto b
	}
	j = i
a:
	m.StepsLeft = a
	return j
c:
	l = l2 - e
	n = k - g
	if l < n {
		goto e
	}
	c = n
f:
	if c != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = p + c
	h = c
	goto d
e:
	c = l
	goto f
g:
	base.MemoryCopy(m, d, g, c)
	goto h
}
func Fn646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, e, h, j, p, q, r, s, k, l, n, c, t, f, o int32
	var i int32
	g = 0
	if l2 <= g {
		i = g
		goto a
	}
	d = l1
	e = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j) <= uint32(h) {
		goto c
	}
	l = l2 - e
	n = j - h
	if l < n {
		goto d
	}
	c = n
e:
	if c != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = t + c
	f = c + e
	o = d + c
h:
	if f < l2 {
		d = o
		e = f
		goto b
	}
	i = f
a:
	m.StepsLeft = a
	return i
c:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+52))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, p)
	b = m.M
	a = m.StepsLeft
	if s == -1 {
		i = e
		goto a
	}
	k = 1
	f = e + k
	o = d + k
	goto h
d:
	c = l
	goto e
f:
	base.MemoryCopy(m, h, d, c)
	goto g
}
func Fn651(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, p, f, q, r, s, t, u, d int32
	var v, w, g, x, y, e int32
	_ = l
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i-12)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)+24))
	if k != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	l = Fn656(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o-12)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+p)+24))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if s != -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t-12)))
	d = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g = v | 1 | base.B2i32(w == 0)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x&g != 0 {
		goto d
	}
a:
	m.StepsLeft = b - 1
	Fn657(m, c+8)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	y = m.G0
	e = y - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464649
	m.StepsLeft = b - 1
	Fn624(m, 8627506, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn657(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, l, d, n, o, p, g, q, r, h, s, t, u, i, v int32
	var w, c, x, y, j, z, A, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k-12)))
	d = f + l
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if p&32 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(q-12)))
	h = *(*int32)(unsafe.Add(a, uint32(g+r)+24))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	if u != -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(v-12)))
	c = i + w
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = x | 1 | base.B2i32(y == 0)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z&j != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
b:
	A = m.G0
	e = A - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464649
	m.StepsLeft = b - 1
	Fn624(m, 8627506, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, k, l, n, h, e, r, s, t, o, p, q, i int32
	var j int32
	f = 0
	if l2 <= f {
		j = f
		goto a
	}
	c = l1
	d = f
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(g) < uint32(k) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+40))
	m.StepsLeft = a - 1
	o = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	if o == -1 {
		j = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	p = 1
	q = c + 4
d:
	i = p + d
	if i < l2 {
		c = q
		d = i
		goto b
	}
	j = i
a:
	m.StepsLeft = a
	return j
c:
	l = l2 - d
	n = (k - g) >> 2
	if l < n {
		goto e
	}
	h = n
f:
	e = h << 2
	if e != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = r + e
	p = h
	q = c + e
	goto d
e:
	h = l
	goto f
g:
	base.MemoryCopy(m, c, g, e)
	goto h
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, k, p, q, r, s, l, n, i, e, t, f, o int32
	var j int32
	g = 0
	if l2 <= g {
		j = g
		goto a
	}
	c = l1
	d = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(k) <= uint32(h) {
		goto c
	}
	l = l2 - d
	n = (k - h) >> 2
	if l < n {
		goto d
	}
	i = n
e:
	e = i << 2
	if e != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = t + e
	f = d + i
	o = c + e
h:
	if f < l2 {
		c = o
		d = f
		goto b
	}
	j = f
a:
	m.StepsLeft = a
	return j
c:
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+52))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, p)
	b = m.M
	a = m.StepsLeft
	if s == -1 {
		j = d
		goto a
	}
	f = d + 1
	o = c + 4
	goto h
d:
	i = l
	goto e
f:
	base.MemoryCopy(m, h, c, e)
	goto g
}
func Fn665(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, f, p, q, r, s, t, d, u int32
	var v, g, w, x, e int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i-12)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)+24))
	if k != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn666(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l != 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n-12)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+o)+24))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if r != -1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s-12)))
	d = l0 + t
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g = u | 1 | base.B2i32(v == 0)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if w&g != 0 {
		goto d
	}
a:
	m.StepsLeft = b - 1
	Fn657(m, c+8)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	x = m.G0
	e = x - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464649
	m.StepsLeft = b - 1
	Fn624(m, 8627506, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn677(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, f, c, g, n, d, o, p, h, i, q, j, r, s, t, u int32
	var k, e int32
	l = m.G0
	f = 16
	c = l - f
	m.G0 = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	d = c + 8
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+20))
	m.StepsLeft = a - 1
	h = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, n, d, c+f, c+4)
	b = m.M
	a = m.StepsLeft
	i = -1
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = q - d
	r = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	s = Fn985(m, d, 1, j, r)
	b = m.M
	a = m.StepsLeft
	if s != j {
		e = i
		goto a
	}
	if h == 1 {
		goto b
	}
	if h == 2 {
		e = i
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	u = Fn965(m, t)
	b = m.M
	a = m.StepsLeft
	if u != 0 {
		goto c
	}
	k = 0
d:
	e = k
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	k = -1
	goto d
}
func Fn690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, e, f, g, d, h int32
	a = l3 - l2
	if uint32(a) < 2147483639 {
		if uint32(a) <= 10 {
			*(*uint8)(unsafe.Add(c, uint32(l0)+11)) = uint8(a)
			d = l0
		} else {
			e = 2147483640
			f = a & e
			m.StepsLeft = b - 1
			g = Fn909(m, f+8)
			c = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(c, uint32(l0)+8)) = f - e
			*(*int32)(unsafe.Add(c, uint32(l0)+4)) = a
			*(*int32)(unsafe.Add(c, uint32(l0))) = g
			d = g
		}
		if a != 0 {
			base.MemoryCopy(m, d, l2, a)
		} else {
		}
		h = 0
		*(*uint8)(unsafe.Add(c, uint32(d+a))) = uint8(h)
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	c = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, e int32
	d = l3 - l2
	c = d >> 2
	if uint32(c) < 1073741815 {
		if uint32(c) <= 1 {
			*(*uint8)(unsafe.Add(b, uint32(l0)+11)) = uint8(c)
			e = l0
		} else {
			f = c & 1073741822
			m.StepsLeft = a - 1
			g = Fn909(m, f<<2+8)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f - 2147483646
			*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
			*(*int32)(unsafe.Add(b, uint32(l0))) = g
			e = g
		}
		if d != 0 {
			base.MemoryCopy(m, e, l2, d)
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(e+d))) = 0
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
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, i, q, j, r, s, e, t, d, u, v, f, k, w, x, g int32
	var h, y, z, l, A, B, n, C, c, D, E, F, G, H, I, J int32
	var K int32
	var o int64
	_, _ = x, K
	p = m.G0
	i = p - 32
	m.G0 = i
	if l1 == l2 {
		*(*int32)(unsafe.Add(b, uint32(l3))) = 4
		o = 0
		*(*int64)(unsafe.Add(b, uint32(l0))) = o
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
		m.G0 = i + 32
		m.StepsLeft = a
		return
	}
	q = m.G1
	j = 0
	*(*int32)(unsafe.Add(b, uint32(q+40))) = j
	r = base.AtomicLoad32_8u(m, int32(25946740), j)
	if r&1 != 0 {
		goto a
	}
	s = 25946740
	e = 0
	t = m.G0
	d = t - 32
	m.G0 = d
	u = base.AtomicLoad32_8u(m, s, e)
	if u == e {
		goto c
	}
	l = e
d:
	m.G0 = d + 32
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[15])) = A
	B = 25946740
	n = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	D = 1
	base.AtomicStore32_8(m, B, n, D)
	m.StepsLeft = a - 1
	E = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if E == n {
		goto e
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
	J = m.G0
	m.G0 = J - 16
	m.StepsLeft = a - 1
	K = Fn977(m, 8635263, 25925896)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10872(m)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, d)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	v = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if v != 0 {
		goto g
	}
	f = int32(*(*uint8)(unsafe.Add(b, _consts[14])))
	if f&2 != 0 {
		goto h
	}
	h = f
i:
	if h != 1 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	z = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		goto f
	}
	l = base.B2i32(h != 1)
	goto d
h:
	k = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = k | 4
	*(*uint8)(unsafe.Add(b, _consts[14])) = uint8(w)
	m.StepsLeft = a - 1
	x = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(b, _consts[14])))
	if g&2 != 0 {
		k = g
		goto l
	}
	h = g
	goto i
j:
	y = 2
	*(*uint8)(unsafe.Add(b, _consts[14])) = uint8(y)
	goto k
m:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, c)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, c+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = int32(*(*uint8)(unsafe.Add(b, _consts[14])))
	G = 1
	*(*uint8)(unsafe.Add(b, _consts[14])) = uint8(G)
	m.StepsLeft = a - 1
	H = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if H != 0 {
		goto n
	}
	if F&4 != 0 {
		goto o
	}
b:
	m.G0 = c + 48
	goto a
o:
	m.StepsLeft = a - 1
	I = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if I != 0 {
		goto m
	}
	goto b
	goto b
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var y, g, z, p, q, r, e, i, A, f, s, B, b, t, j, u int32
	var v, h, k, C, D, c, l, n, w, E, o, F, x int32
	y = m.G0
	g = y - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	z = m.G1
	p = z + 52
	q = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if l1 != 0 {
		if l1 == -1 {
			r = 25948868
		} else {
			r = l1
		}
		*(*int32)(unsafe.Add(a, uint32(p)+92)) = r
	} else {
	}
	if q == 25948868 {
		e = -1
	} else {
		e = q
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = m.G0
	f = A - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	s = -1
	B = m.G0
	b = B - 144
	m.G0 = b
	t = b + 142
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	base.MemoryFill(m, b, j, int32(128))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(j)
	u = -1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 467
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 143
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 132
	m.StepsLeft = d - 1
	v = Fn1052(m, b, l2, i)
	a = m.M
	d = m.StepsLeft
	m.G0 = b + 144
	if v < 0 {
		o = s
	} else {
		h = v + 1
		m.StepsLeft = d - 1
		k = Fn1061(m, h)
		a = m.M
		d = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		if k == 0 {
			o = s
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(f)+12))
			D = m.G0
			c = D - 144
			m.G0 = c
			if h != 0 {
				l = k
			} else {
				l = c + 142
			}
			*(*int32)(unsafe.Add(a, uint32(c)+132)) = l
			n = 0
			*(*int32)(unsafe.Add(a, uint32(c)+136)) = h - base.B2i32(h != n)
			base.MemoryFill(m, c, n, int32(128))
			*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(n)
			w = -1
			*(*int32)(unsafe.Add(a, uint32(c)+68)) = w
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = 467
			*(*int32)(unsafe.Add(a, uint32(c)+72)) = w
			*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 143
			*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 132
			m.StepsLeft = d - 1
			E = Fn1052(m, c, l2, C)
			a = m.M
			d = m.StepsLeft
			m.G0 = c + 144
			o = E
		}
	}
	m.G0 = f + 16
	if e != 0 {
		F = m.G1
		if e != 0 {
			if e == -1 {
				x = 25948868
			} else {
				x = e
			}
			*(*int32)(unsafe.Add(a, uint32(F+52)+92)) = x
		} else {
		}
	} else {
	}
	m.G0 = g + 16
	m.StepsLeft = d
	return o
}
func Fn807(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, d, i, j, e, k, f, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	i = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if i != -1 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = j - 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) < uint32((k-f)>>2) {
		goto d
	}
a:
	m.StepsLeft = c - 1
	Fn624(m, 8518371, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 12
	m.StepsLeft = c - 1
	Fn605(m, l1, b+8, 186)
	a = m.M
	c = m.StepsLeft
	goto c
e:
	m.G0 = b + 16
	m.StepsLeft = c
	return g
d:
	g = *(*int32)(unsafe.Add(a, uint32(f+e<<2)))
	if g != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, l, n, R, x, y, z, e, g, o, f, p, A, B int32
	var S, T, U, C, D, E, q, r, F, G, H, I, h, J, s, K int32
	var t, L, N, V, u, O, d, W, P, v, w, Q, i int32
	j = 0
	if base.B2i32(l4 == j)|base.B2i32(l2 == l3) != 0 {
		i = j
		goto b
	}
	c = l2
	k = 1
	l = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = m.G1
	x = R + 52
	y = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if n != 0 {
		goto g
	}
h:
	if y == 25948868 {
		goto i
	}
	e = y
j:
	g = l3 - c
	if l1 != 0 {
		goto k
	}
	o = 25950256
l:
	if o != 0 {
		goto m
	}
	f = 25950260
n:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto o
	}
	if g == 0 {
		u = -2
		goto d
	}
	if p != 0 {
		goto p
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = base.I32_extend8_s(A)
	if 0 <= B {
		goto q
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S+52)+92))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 0 {
		goto r
	}
	C = A - 194
	if 50 < uint32(C) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[16])))
	E = g - 1
	if E == 0 {
		O = D
		goto e
	}
	q = c + 1
	r = D
	F = E
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	H = int32(uint32(G) >> 3)
	if 7 < uint32(H-16|(r>>26+H)) {
		goto c
	}
	I = 1
	h = F - I
	J = r
	s = q + I
	K = G
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = K&255 - 128 | J<<6
	if 0 <= t {
		goto u
	}
	if h == 0 {
		O = t
		goto e
	}
	L = 1
	N = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if N < -64 {
		h = h - L
		J = t
		s = s + L
		K = N
		goto t
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V+40))) = 25
	u = -1
d:
	d = u
a:
	if e != 0 {
		goto v
	}
w:
	switch d + 2 {
	case 0, 1:
		i = l
		goto b
	case 2:
		v = 1
		goto x
	default:
	}
	v = d
x:
	w = v + l
	if uint32(l4) <= uint32(k) {
		i = w
		goto b
	}
	Q = c + v
	if Q != l3 {
		c = Q
		k = k + 1
		l = w
		goto f
	}
	i = w
b:
	m.StepsLeft = b
	return i
g:
	if n == -1 {
		goto y
	}
	z = n
z:
	*(*int32)(unsafe.Add(a, uint32(x)+92)) = z
	goto h
y:
	z = 25948868
	goto z
i:
	e = -1
	goto j
k:
	o = l1
	goto l
m:
	f = o
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	d = -2
	goto a
o:
	if p != 0 {
		goto c
	}
	d = 0
	goto a
p:
	q = c
	r = p
	F = g
	goto s
q:
	d = base.B2i32(B != 0)
	goto a
r:
	u = 1
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	d = g - h
	goto a
v:
	W = m.G1
	if e != 0 {
		goto A
	}
B:
	goto w
A:
	if e == -1 {
		goto C
	}
	P = e
D:
	*(*int32)(unsafe.Add(a, uint32(W+52)+92)) = P
	goto B
C:
	P = 25948868
	goto D
}
func Fn871(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, o, Y, g, Z, aa, p, D, ab, ac, q, r, ad, ae, E int32
	var af, ag, s, ah, h, ai, aj, t, F, ak, al, u, v, am, an, G int32
	var H, I, J, K, k, ao, ap, L, w, N, aq, O, ar, c, as, at int32
	var au, av, aw, ax, P, x, e, ay, Q, i, az, l, aA, y, R, aB int32
	var aC, aD, z, S, A, f, aE, T, j, aF, n, aG, B, U, aH, aI int32
	var aJ, C, aK, V, aL, d, aM, aN, aO, aP, aQ, aR, aS int32
	_, _, _, _, _ = ac, al, ao, az, aF
	W = base.AtomicLoad32_8u(m, int32(25947044), int32(0))
	if W&1 != 0 {
		goto a
	}
	X = 25947044
	o = 0
	Y = m.G0
	g = Y - 32
	m.G0 = g
	Z = base.AtomicLoad32_8u(m, X, o)
	if Z == o {
		goto d
	}
	E = o
e:
	m.G0 = g + 32
	if E == 0 {
		goto a
	}
	af = base.AtomicLoad32_8u(m, int32(25948168), int32(0))
	if af&1 != 0 {
		goto b
	}
	ag = 25948168
	s = 0
	ah = m.G0
	h = ah - 32
	m.G0 = h
	ai = base.AtomicLoad32_8u(m, ag, s)
	if ai == s {
		goto f
	}
	G = s
g:
	m.G0 = h + 32
	if G == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, _consts[19]))
	if H == 0 {
		goto h
	}
	J = H
i:
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	if K == 32 {
		goto j
	}
	L = J
	w = K
k:
	*(*int32)(unsafe.Add(a, _consts[20])) = w + 1
	N = L + w<<2
	*(*int32)(unsafe.Add(a, uint32(N+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(N+4))) = 194
l:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	aq = 25948168
	O = 0
	ar = m.G0
	c = ar - 48
	m.G0 = c
	as = 1
	base.AtomicStore32_8(m, aq, O, as)
	m.StepsLeft = b - 1
	at = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if at == O {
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
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b
	return aS
n:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, g+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	aa = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto o
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if p&2 != 0 {
		goto p
	}
	r = p
q:
	if r != 1 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	ae = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto n
	}
	E = base.B2i32(r != 1)
	goto e
p:
	D = p
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = D | 4
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(ab)
	m.StepsLeft = b - 1
	ac = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if q&2 != 0 {
		D = q
		goto t
	}
	r = q
	goto q
r:
	ad = 2
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(ad)
	goto s
b:
	P = 25948144
	x = 25349560
	m.StepsLeft = b - 1
	e = Fn1025(m, x)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = 1
	i = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	az = base.B2i32(i < 0)
	if i < 0 {
		goto u
	}
	l = Q
v:
	if uint32(e) <= uint32(l) {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, _consts[23]))
	if i < 0 {
		goto x
	}
	z = i
y:
	m.StepsLeft = b - 1
	Fn620(m, P, l, e-l, z, 0, z, e, x)
	a = m.M
	b = m.StepsLeft
z:
	S = 25948156
	A = 25349572
	m.StepsLeft = b - 1
	f = Fn1025(m, A)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, _consts[24]))
	T = 1
	j = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	aF = base.B2i32(j < 0)
	if j < 0 {
		goto A
	}
	n = T
B:
	if uint32(f) <= uint32(n) {
		goto C
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[26]))
	if j < 0 {
		goto D
	}
	C = j
E:
	m.StepsLeft = b - 1
	Fn620(m, S, n, f-n, C, 0, C, f, A)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, _consts[17])) = 25948144
	aK = 25947044
	V = 0
	aL = m.G0
	d = aL - 48
	m.G0 = d
	aM = 1
	base.AtomicStore32_8(m, aK, V, aM)
	m.StepsLeft = b - 1
	aN = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aN == V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, h+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	aj = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto I
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if t&2 != 0 {
		goto J
	}
	v = t
K:
	if v != 1 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	an = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto H
	}
	G = base.B2i32(v != 1)
	goto g
J:
	F = t
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = F | 4
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(ak)
	m.StepsLeft = b - 1
	al = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if u&2 != 0 {
		F = u
		goto N
	}
	v = u
	goto K
L:
	am = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(am)
	goto M
h:
	I = 25948596
	*(*int32)(unsafe.Add(a, _consts[19])) = I
	J = I
	goto i
j:
	m.StepsLeft = b - 1
	k = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto l
	}
	ao = 25948588
	ap = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	*(*int32)(unsafe.Add(a, _consts[19])) = k
	L = k
	w = 0
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, c+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	av = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(av)
	m.StepsLeft = b - 1
	aw = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto P
	}
	if au&4 != 0 {
		goto Q
	}
R:
	m.G0 = c + 48
	goto b
Q:
	m.StepsLeft = b - 1
	ax = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto O
	}
	goto R
u:
	l = ay&2147483647 - Q
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, _consts[28]))
	if i < 0 {
		goto S
	}
	y = P
T:
	R = e << 2
	if R != 0 {
		goto U
	}
V:
	aB = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	if aB < 0 {
		goto W
	}
	aC = e & 127
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(aC)
X:
	*(*int32)(unsafe.Add(a, uint32(y+e<<2))) = 0
	goto z
S:
	y = aA
	goto T
U:
	base.MemoryCopy(m, y, x, R)
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[23])) = e
	goto X
x:
	z = aD
	goto y
A:
	n = aE&2147483647 - T
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	if j < 0 {
		goto Y
	}
	B = S
Z:
	U = f << 2
	if U != 0 {
		goto aa
	}
ab:
	aH = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	if aH < 0 {
		goto ac
	}
	aI = f & 127
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(aI)
ad:
	*(*int32)(unsafe.Add(a, uint32(B+f<<2))) = 0
	goto F
Y:
	B = aG
	goto Z
aa:
	base.MemoryCopy(m, B, A, U)
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[26])) = f
	goto ad
D:
	C = aJ
	goto E
ae:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	aP = 1
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(aP)
	m.StepsLeft = b - 1
	aQ = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto af
	}
	if aO&4 != 0 {
		goto ag
	}
c:
	m.G0 = d + 48
	goto a
ag:
	m.StepsLeft = b - 1
	aR = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto ae
	}
	goto c
	goto c
}
func Fn895(m *base.Module, l0 int32) {
	var G uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, H, c, I, J, K, L, N, g, d, s, O, t, u, e, P int32
	var v, w, x, y, h, i, j, Q, k, R, l, f, S, n, z, T int32
	var A, U, B, o, V, W, C, D, X, E, p, Y, Z, aa, F, q int32
	var ab, ac int32
	_, _, _, _, _, _, _, _ = N, S, V, W, Y, Z, ab, ac
	r = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	I = 1
	base.AtomicStore32_8(m, l0, r, I)
	m.StepsLeft = b - 1
	J = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if J == r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8505338
	A = c + 32
	U = m.G0
	B = U - 16
	m.G0 = B
	o = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	V = Fn985(m, 8628985, 11, 1, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	m.StepsLeft = b - 1
	W = Fn1052(m, o, 8399959, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8505338
	aa = m.G0
	F = aa - 16
	m.G0 = F
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	ab = Fn985(m, 8628985, 11, 1, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	m.StepsLeft = b - 1
	ac = Fn1052(m, q, 8408540, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8505338
	C = 16
	D = c + C
	X = m.G0
	E = X - C
	m.G0 = E
	p = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Y = Fn985(m, 8628985, 11, 1, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	m.StepsLeft = b - 1
	Z = Fn1052(m, p, 8399932, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(L)
	N = 25948476
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	s = d & 128
	O = *(*int32)(unsafe.Add(a, _consts[31]))
	t = d & 15
	if t == g {
		i = g
		j = g
		goto a
	}
	u = m.G1
	e = u + 52
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = *(*int32)(unsafe.Add(a, _consts[32]))
	if P != v&1073741823 {
		n = 63
		goto b
	}
	if d&3 != 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = w - 1
	z = 0
h:
	if z != 0 {
		goto g
	}
	if K&4 != 0 {
		goto i
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	z = n
	goto h
a:
	Q = 25948480
j:
	G++
	if G&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	R = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[32])), base.Ui32(k), base.Ui32(i)))
	if k != R {
		goto j
	}
	l = 0
	if base.B2i32(t == l)|base.B2i32(s == l) == l {
		goto k
	}
l:
	f = 0
	if base.B2i32(O == f)&base.B2i32(f <= k) != 0 {
		n = f
		goto b
	}
	S = base.AtomicNotify(m, Q, int32(0), int32(1))
	n = f
	goto b
c:
	if s != 0 {
		goto m
	}
n:
	x = v << 1 & (d << 29) >> 31 & 2147483647
	y = *(*int32)(unsafe.Add(a, _consts[35]))
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	if h == u+124 {
		i = x
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = y
	i = x
	j = e
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 25948492
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
	goto l
i:
	m.StepsLeft = b - 1
	T = Fn11036(m, 25948500, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto f
	}
	goto d
	goto d
}
func Fn900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, i, j, k, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d != f {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if h != i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j != l2 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k == 2 {
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g
	return
b:
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = b + c
	goto a
}
func Fn930(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, b, g, h, i int32
	var c, j, k, l, n int64
	d = 0
	f = m.G0
	e = 48
	b = f - e
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	k = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	h = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	m.G0 = b + e
	return d
}
func Fn944(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	if uint32(l0) <= 250 {
		goto a
	}
b:
	d = m.G1
	*(*int32)(unsafe.Add(c, uint32(d+40))) = 28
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
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[39]))))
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
func Fn964(m *base.Module, l0 int32) {
	var g uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, x, h, y, d, l, z, n, o, p, c, q, A, r, B, s int32
	var t, u, v, C, D, E, i, j, F, G, H, I, J, e, k, K int32
	var L, N, f, O, P, Q int32
	_, _, _, _, _ = C, E, H, J, P
	w = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if w < 0 {
		goto c
	}
	x = m.G1
	h = *(*int32)(unsafe.Add(b, uint32(x+52)+20))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if h == y&-1073741825 {
		goto d
	}
	d = l0 + 68
	l = 0
	z = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(l), base.Ui32(h)))
	if z == l {
		goto a
	}
	n = 0
	o = h | 1073741824
	p = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(n), base.Ui32(o)))
	if p == n {
		goto a
	}
	c = p
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c&1073741824 == 0 {
		goto f
	}
	r = c
g:
	m.StepsLeft = a - 1
	Fn1032(m, d, 0, r)
	b = m.M
	a = m.StepsLeft
h:
	B = 0
	s = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(B), base.Ui32(o)))
	if s != 0 {
		c = s
		goto e
	}
a:
	t = 1
i:
	u = t
j:
	v = 0
	m.StepsLeft = a - 1
	C = Fn965(m, l0)
	b = m.M
	a = m.StepsLeft
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(u == v) == v {
		goto k
	}
l:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if I&1 == 0 {
		goto m
	}
n:
	m.StepsLeft = a
	return
c:
	u = 0
	goto j
d:
	t = 0
	goto i
f:
	q = c | 1073741824
	A = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(c), base.Ui32(q)))
	if c != A {
		goto h
	}
	r = q
	goto g
k:
	i = l0 + 68
o:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	F = 0
	G = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(i))), base.Ui32(j), base.Ui32(F)))
	if j != G {
		goto o
	}
	if j&1073741824 != 0 {
		goto p
	}
q:
	goto l
p:
	H = base.AtomicNotify(m, i, int32(0), int32(1))
	goto q
m:
	m.StepsLeft = a - 1
	Fn1029(m, 25950272)
	b = m.M
	a = m.StepsLeft
	J = 25950276
	e = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if k != 0 {
		goto r
	}
s:
	if e != 0 {
		goto t
	}
u:
	K = *(*int32)(unsafe.Add(b, _consts[40]))
	if l0 == K {
		goto v
	}
w:
	L = 25950272
	N = *(*int32)(unsafe.Add(b, _consts[41]))
	if 0 <= N {
		goto b
	}
x:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, _consts[41]))
	O = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[41])), base.Ui32(f), base.Ui32(f+2147483647)))
	if f != O {
		goto x
	}
	if f == -2147483647 {
		goto b
	}
	P = base.AtomicNotify(m, L, int32(0), int32(1))
b:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	Fn1062(m, Q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	goto n
r:
	*(*int32)(unsafe.Add(b, uint32(k)+52)) = e
	goto s
t:
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = k
	goto u
v:
	*(*int32)(unsafe.Add(b, _consts[40])) = e
	goto w
}
func Fn980(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, e, i, j, c, k, l, f int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d - 1 | d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != h {
		e = 0
		i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		m.StepsLeft = b - 1
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&4 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = c | 32
		m.StepsLeft = b
		return -1
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = k + l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return c << 27 >> 31
}
func Fn994(m *base.Module, l0 int32, l1 int32) int32 {
	var e uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, C, D, h, E, d, r, F, s, t, u, c, v, G, w int32
	var H, x, y, i, j, I, z, J, A, k, K, l, n, L, N, O int32
	var B, P, o, p, Q, R, S, q int32
	_, _, _ = J, O, S
	f = l0
	g = -1
	if f == g {
		q = g
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	if C < 0 {
		goto c
	}
	D = m.G1
	h = *(*int32)(unsafe.Add(b, uint32(D+52)+20))
	E = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	if h == E&-1073741825 {
		goto d
	}
	d = l1 + 68
	r = 0
	F = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(r), base.Ui32(h)))
	if F == r {
		goto b
	}
	s = 0
	t = h | 1073741824
	u = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(s), base.Ui32(t)))
	if u == s {
		goto b
	}
	c = u
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c&1073741824 == 0 {
		goto f
	}
	w = c
g:
	m.StepsLeft = a - 1
	Fn1032(m, d, 0, w)
	b = m.M
	a = m.StepsLeft
h:
	H = 0
	x = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(H), base.Ui32(t)))
	if x != 0 {
		c = x
		goto e
	}
b:
	y = 1
i:
	i = y
j:
	j = 0
	I = base.B2i32(i == j)
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if z == j {
		goto k
	}
	k = z
l:
	K = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if uint32(K-8) < uint32(k) {
		goto m
	}
n:
	if i == j {
		q = g
		goto a
	}
	l = l1 + 68
o:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	L = 0
	N = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(l))), base.Ui32(n), base.Ui32(L)))
	if n != N {
		goto o
	}
	if n&1073741824 != 0 {
		goto p
	}
q:
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return q
c:
	i = 0
	goto j
d:
	y = 0
	goto i
f:
	v = c | 1073741824
	G = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(c), base.Ui32(v)))
	if c != G {
		goto h
	}
	w = v
	goto g
m:
	B = k - 1
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = B
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(f)
	P = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = P & -17
	if I == 0 {
		goto r
	}
s:
	q = f & 255
	goto a
k:
	m.StepsLeft = a - 1
	J = Fn980(m, l1)
	b = m.M
	a = m.StepsLeft
	A = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if A == 0 {
		goto n
	}
	k = A
	goto l
p:
	O = base.AtomicNotify(m, l, int32(0), int32(1))
	goto q
r:
	o = l1 + 68
t:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	Q = 0
	R = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(o))), base.Ui32(p), base.Ui32(Q)))
	if p != R {
		goto t
	}
	if p&1073741824 != 0 {
		goto u
	}
v:
	goto s
u:
	S = base.AtomicNotify(m, o, int32(0), int32(1))
	goto v
}
func Fn996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, d, e, f, h int32
	g = m.G0
	a = g - 144
	m.G0 = a
	if l1 != 0 {
		d = l0
	} else {
		d = a + 142
	}
	*(*int32)(unsafe.Add(b, uint32(a)+132)) = d
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+136)) = l1 - base.B2i32(l1 != e)
	base.MemoryFill(m, a, e, int32(128))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	f = -1
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 467
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 143
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 132
	m.StepsLeft = c - 1
	h = Fn1052(m, a, l2, l3)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + 144
	m.StepsLeft = c
	return h
}
func Fn1019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, d, b, e, f, j, k, g, l, n, o, p, q, r, s int32
	if l2 == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if h == 0 {
		goto b
	}
	i = 1
	d = l0 + i
	b = l1
	e = l2 - i
	f = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	k = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if base.B2i32(e == j)|(base.B2i32(f != k)|base.B2i32(k == j)) != 0 {
		o = b
		p = f
		goto d
	}
	g = 1
	l = b + g
	n = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if n != 0 {
		d = d + g
		b = l
		e = e - g
		f = n
		goto c
	}
	o = l
	p = 0
d:
	q = o
	r = p
e:
	s = int32(*(*uint8)(unsafe.Add(c, uint32(q))))
	m.StepsLeft = a
	return r - s
a:
	m.StepsLeft = a
	return 0
b:
	q = l1
	r = 0
	goto e
}
func Fn1027(m *base.Module, l0 int32) int32 {
	var s uint32
	a := m.StepsLeft
	b := m.M
	var t, g, u, c, j, v, k, l, n, d, o, w, e, x, f, p int32
	var y, h, z, A, i, B, q, C, D, E, F, r int32
	_, _, _ = z, B, D
	t = m.G1
	g = *(*int32)(unsafe.Add(b, uint32(t+52)+20))
	u = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if g == u&-1073741825 {
		goto d
	}
	c = l0 + 68
	j = 0
	v = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(j), base.Ui32(g)))
	if v == j {
		goto b
	}
	k = 0
	l = g | 1073741824
	n = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(k), base.Ui32(l)))
	if n == k {
		goto b
	}
	d = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d&1073741824 == 0 {
		goto f
	}
	e = d
g:
	x = m.G0
	f = x - 16
	m.G0 = f
	p = -100
h:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)))
	if y != e {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = h
	z = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(f)+12)), base.Ui32(h), base.Ui32(h)))
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	if A != e {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = i
	B = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(f)+12)), base.Ui32(i), base.Ui32(i)))
	q = p + 2
	if q != 0 {
		p = q
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == C {
		goto c
	}
a:
	m.G0 = f + 16
i:
	F = 0
	r = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(F), base.Ui32(l)))
	if r != 0 {
		d = r
		goto e
	}
b:
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a
	return 0
f:
	o = d | 1073741824
	w = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(d), base.Ui32(o)))
	if d != w {
		goto i
	}
	e = o
	goto g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c&3 == 0 {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	if E == e {
		goto c
	}
	goto a
j:
	D = base.AtomicWait32(m, c, int32(0), e, int64(-1))
	goto k
}
func Fn1034(m *base.Module, l0 int32) int32 {
	var f uint32
	a := m.StepsLeft
	b := m.M
	var s, t, c, g, u, h, i, v, l, n, w, o, d, x, e, p int32
	var y, j, z, A, k, B, q, C, D, E, r int32
	_, _, _, _ = w, z, B, D
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if t == 0 {
		goto a
	}
	c = l0 + 12
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	u = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(g), base.Ui32(g|-2147483648)))
	if g != u {
		goto d
	}
	h = l0 + 8
e:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	v = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(h))), base.Ui32(i), base.Ui32(i+1)))
	if i != v {
		goto e
	}
	l = 2147483647
	n = 0
	w = base.AtomicNotify(m, h, n, l)
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o&l == n {
		goto a
	}
	d = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = m.G0
	e = x - 16
	m.G0 = e
	p = -100
g:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)))
	if y != d {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = j
	z = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(e)+12)), base.Ui32(j), base.Ui32(j)))
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	if A != d {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = k
	B = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(e)+12)), base.Ui32(k), base.Ui32(k)))
	q = p + 2
	if q != 0 {
		p = q
		goto g
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == C {
		goto c
	}
b:
	m.G0 = e + 16
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	if r&2147483647 != 0 {
		d = r
		goto f
	}
a:
	m.StepsLeft = a
	return 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c&3 == 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	if E == d {
		goto c
	}
	goto b
h:
	D = base.AtomicWait32(m, c, int32(0), d, int64(-1))
	goto i
}
func Fn1051(m *base.Module, l0 float64, l1 int32) float64 {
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
		p = Fn1051(m, base.F64_mul(c, float64(1.8446744073709552e+19)), l1)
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
func Fn1055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var j, b, c, e, k, f, h, l, n, g, i, o, p int32
	_, _ = n, p
	j = m.G0
	b = j - 256
	m.G0 = b
	if l4&73728|base.B2i32(l2 <= l3) != 0 {
	} else {
		c = l2 - l3
		e = 256
		k = base.B2i32(uint32(c) < uint32(e))
		if uint32(c) < uint32(e) {
			f = c
		} else {
			f = e
		}
		if f != 0 {
			base.MemoryFill(m, b, l1, f)
		} else {
		}
		if k == 0 {
			h = c
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
				if l&32 == 0 {
					m.StepsLeft = a - 1
					n = Fn984(m, b, 256, l0)
					d = m.M
					a = m.StepsLeft
				} else {
				}
				g = h - 256
				if 255 < uint32(g) {
					h = g
					continue
				}
				break
				break
			}
			i = g
		} else {
			i = c
		}
		o = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
		if o&32 != 0 {
		} else {
			m.StepsLeft = a - 1
			p = Fn984(m, b, i, l0)
			d = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = b + 256
	m.StepsLeft = a
	return
}
func Fn1067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, a, d, e, f int32
	g = m.G0
	a = g - 144
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+32)) = l2
	d = a + 96
	m.StepsLeft = b - 1
	Fn11037(m, d, a+32, 39, 8406691, 40)
	c = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = l3
	e = a + 48
	m.StepsLeft = b - 1
	Fn11037(m, e, a+16, 39, 8406691, 40)
	c = m.M
	b = m.StepsLeft
	if l2 == 1 {
		f = 8637602
	} else {
		f = 8452466
	}
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(c, uint32(a))) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = d
	m.StepsLeft = b - 1
	Fn11038(m, l0, 2, a, 1)
	c = m.M
	b = m.StepsLeft
	m.G0 = a + 144
	m.StepsLeft = b
	return
}
func Fn1098(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, x, y, z, e, k, A, l, B, C, D, E, F, G, b, h int32
	var H, n, I, o, p, J, K, q, r, L, N, f, d, i, O, P int32
	var Q, s, t, u, v, w, j int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 25380976 {
		goto d
	}
	e = g
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if A&48 != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if B != 25437567 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+672))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if D == F {
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if G != 0 {
		f = 0
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if b == 0 {
		f = b
		goto a
	}
	h = b & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H != 0 {
		f = b
		goto a
	}
	n = h - -64
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(b)>>6)&16380-256)))))
	o = int32(uint32(b) >> 3)
	if int32(uint32(I)>>(uint(o)%32))&1 != 0 {
		f = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+32))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if J != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if K == 1 {
		f = b
		goto a
	}
	q = 1
	r = o&131071 + q
	L = 0
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(r)>>3)&32764-256)))))
	if int32(uint32(N)>>(uint(r)%32))&q == L {
		f = b
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, b)
	a = m.M
	c = m.StepsLeft
	f = b
a:
	d = f
b:
	if d != 0 {
		goto j
	}
k:
	i = 0
	if d == i {
		j = i
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 25380976 {
		j = i
		goto c
	}
	s = d
l:
	t = *(*int32)(unsafe.Add(a, uint32(s+16)))
	u = 1
	v = 2
	if t&v != 0 {
		goto m
	}
	w = v
n:
	j = (0 - t&u) & w
c:
	m.StepsLeft = c
	return j
d:
	s = g
	goto l
f:
	d = e
	goto b
g:
	d = e
	goto b
h:
	d = e
	goto b
i:
	m.StepsLeft = c - 1
	Fn3537(m, b)
	a = m.M
	c = m.StepsLeft
	d = b
	goto b
j:
	if d != e {
		e = d
		goto e
	}
	goto k
m:
	w = u
	goto n
}
func Fn1114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, g, e, Q, R, d, S, k, s, l, y, T, U, z, A, B int32
	var n, V, C, D, f, W, h, i, c, t, o, E, X, Y, Z, F int32
	var G, u, v, H, I, p, J, w, K, x, q, aa, r, j, L, N int32
	var ab, O int32
	P = m.G0
	g = P - 16
	m.G0 = g
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn1018(m, e)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e + d
	S = m.G0
	k = S - 16
	m.G0 = k
	s = d & 2147483632
	if s != 0 {
		goto e
	}
f:
	A = d & 15
	if A == 0 {
		f = d
		goto b
	}
	B = A
	n = s
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*int8)(unsafe.Add(b, uint32(e+n))))
	if V < 0 {
		goto h
	}
	C = 1
	D = B - C
	if D != 0 {
		B = D
		n = n + C
		goto g
	}
	f = d
b:
	m.G0 = k + 16
	if f != d {
		goto i
	}
	N = 0
j:
	m.StepsLeft = a - 1
	ab = Fn5985(m, l1, g+8, N)
	b = m.M
	a = m.StepsLeft
	O = ab
k:
	m.G0 = g + 16
	m.StepsLeft = a
	return O
l:
	*(*int32)(unsafe.Add(b, _consts[42])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = *(*int32)(unsafe.Add(b, uint32(l1)+112))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+uint32(_consts[2])))
	O = R
	goto k
e:
	l = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = e + l
	m.StepsLeft = a - 1
	T = Fn311(m, y)
	b = m.M
	a = m.StepsLeft
	if T == 0 {
		goto n
	}
	z = l + 16
	if s != z {
		l = z
		goto m
	}
	goto f
n:
	m.StepsLeft = a - 1
	Fn312(m, k+8, y)
	b = m.M
	a = m.StepsLeft
	U = *(*int32)(unsafe.Add(b, uint32(k)+12))
	f = U + l
	goto b
h:
	f = n
	goto b
i:
	if uint32(d) < uint32(f) {
		goto l
	}
	W = m.G0
	h = W - 16
	m.G0 = h
	i = e + f
	c = d - f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = c & -16
	if t != 0 {
		goto p
	}
q:
	G = c & 15
	if G != 0 {
		goto r
	}
	j = 1
a:
	m.G0 = h + 16
	if j != 0 {
		goto s
	}
	L = 2
t:
	N = L
	goto j
u:
	m.StepsLeft = a - 1
	Fn237(m, q, c, 21522108)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = a - 1
	Fn226(m, r, c, c, 21522124)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = 0
	if K&254 != 194 {
		j = x
		goto a
	}
	q = w + 1
	if q == c {
		j = x
		goto a
	}
	if uint32(c) <= uint32(q) {
		goto u
	}
	aa = int32(*(*int8)(unsafe.Add(b, uint32(i+q))))
	if -64 <= aa {
		j = x
		goto a
	}
	r = w + 2
	if uint32(r) <= uint32(c) {
		goto w
	}
	goto v
p:
	o = 0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = i + o
	m.StepsLeft = a - 1
	X = Fn311(m, E)
	b = m.M
	a = m.StepsLeft
	if X == 0 {
		goto y
	}
	F = o + 16
	if t != F {
		o = F
		goto x
	}
	goto q
y:
	m.StepsLeft = a - 1
	Fn312(m, h+8, E)
	b = m.M
	a = m.StepsLeft
	Y = *(*int32)(unsafe.Add(b, uint32(h)+12))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	w = Y + o
	K = Z
	goto c
r:
	u = i + c&2147483632
	v = t
	H = G
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(u))))
	if I < 0 {
		w = v
		K = I
		goto c
	}
	p = 1
	J = H - p
	if J != 0 {
		u = u + p
		v = v + p
		H = J
		goto z
	}
	j = p
	goto a
w:
	i = i + r
	c = c - r
	goto o
s:
	L = 1
	goto t
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, g, k, l, n, d, o, h, e, f int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 25358736 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if n&48 != 0 {
		goto d
	}
	d = 0
	m.StepsLeft = b - 1
	o = Fn5065(m, l0, l1, c+12)
	a = m.M
	b = m.StepsLeft
	if o == d {
		f = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 2 {
		e = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 469, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(e == 0))
	f = 1
	goto b
c:
	e = 0
	goto a
d:
	e = 1
	goto a
}
func Fn1151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, o, f, p, q, g, r, h, e, i, j, k, l, s, n int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(c) < uint32(l1) {
		goto a
	}
	n = l1
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = n
	m.StepsLeft = a
	return 1
a:
	d = l1 - c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(o-c) < uint32(d) {
		goto c
	}
	g = c
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = 2
	e = r + g<<(uint(h)%32)
	i = e + d<<(uint(h)%32)
	j = e + 4
	if uint32(j) < uint32(i) {
		goto e
	}
	k = j
f:
	l = (k+(e^-1))&-4 + 4
	if l != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = s + d
	goto b
c:
	f = 3
	m.StepsLeft = a - 1
	p = Fn11042(m, l0, d, 2, f, f, 268435455, 4, 1)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		g = q
		goto d
	}
	m.StepsLeft = a
	return 0
e:
	k = i
	goto f
g:
	base.MemoryFill(m, e, int32(0), l)
	goto h
}
func Fn1213(m *base.Module, l0 int32) {
	var L uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, s, t, d, e, u, O, v, w, f, P, x, y, z, A int32
	var h, i, j, k, l, Q, n, g, R, o, p, S, T, U, V, B int32
	var C, W, X, D, Y, Z, E, aa, ab, ac, ad, q, ae, af, F, ag int32
	var ah, G, H, ai, aj, I, ak, al, J, am, an, ao, ap, r, aq, ar int32
	var K, as int32
	_, _, _, _, _, _ = R, U, ae, ag, aq, as
	N = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[43]))))
	m.StepsLeft = b - 1
	s = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if s == N {
		goto d
	}
	V = m.G1
	B = 40
	*(*int32)(unsafe.Add(a, uint32(V+B))) = s
	C = 8530256
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+B)))
	m.StepsLeft = b - 1
	D = Fn927(m, X)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	if Y < 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Z = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	E = Z
f:
	aa = *(*int32)(unsafe.Add(a, _consts[45]))
	ab = *(*int32)(unsafe.Add(a, _consts[46]))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if ac == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ad = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	q = 25925896
	m.StepsLeft = b - 1
	ae = Fn985(m, C, ad, 1, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, q)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	af = Fn1018(m, D)
	a = m.M
	b = m.StepsLeft
	F = 25925896
	m.StepsLeft = b - 1
	ag = Fn985(m, D, af, 1, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = ab
	*(*int32)(unsafe.Add(a, _consts[45])) = aa
	if base.B2i32(E == 0) == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ah = m.G1
	G = 40
	*(*int32)(unsafe.Add(a, uint32(ah+G))) = p
	H = 8530192
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai+G)))
	m.StepsLeft = b - 1
	I = Fn927(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, _consts[44]))
	if ak < 0 {
		goto k
	}
	m.StepsLeft = b - 1
	al = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	J = al
l:
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	an = *(*int32)(unsafe.Add(a, _consts[46]))
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if ao == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	ap = Fn1018(m, H)
	a = m.M
	b = m.StepsLeft
	r = 25925896
	m.StepsLeft = b - 1
	aq = Fn985(m, H, ap, 1, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, r)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	ar = Fn1018(m, I)
	a = m.M
	b = m.StepsLeft
	K = 25925896
	m.StepsLeft = b - 1
	as = Fn985(m, I, ar, 1, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = an
	*(*int32)(unsafe.Add(a, _consts[45])) = am
	if base.B2i32(J == 0) == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto p
	}
q:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	u = e & 128
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = e & 15
	if v == d {
		i = d
		j = d
		goto a
	}
	w = m.G1
	f = w + 52
	P = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != x&1073741823 {
		o = 63
		goto b
	}
	if e&3 != 1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y - 1
	p = 0
r:
	if p != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	goto q
b:
	p = o
	goto r
a:
	k = c + 4
s:
	L++
	if L&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(l), base.Ui32(i)))
	if l != Q {
		goto s
	}
	n = 0
	if base.B2i32(v == n)|base.B2i32(u == n) == n {
		goto t
	}
u:
	g = 0
	if base.B2i32(O == g)&base.B2i32(g <= l) != 0 {
		o = g
		goto b
	}
	R = base.AtomicNotify(m, k, int32(0), int32(1))
	o = g
	goto b
c:
	if u != 0 {
		goto v
	}
w:
	z = x << 1 & (e << 29) >> 31 & 2147483647
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	if h == w+124 {
		i = z
		j = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = A
	i = z
	j = f
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = c + 16
	goto w
t:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
	goto u
e:
	E = 0
	goto f
h:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto i
k:
	J = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn1233(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h int64
	var e, i, x, y, z, n, A, d, o, B, C, D, E, F, G, c int32
	var j, H, p, I, q, k, J, K, r, s, L, N, t, O, u, v int32
	var P, Q, w, R, f, S, l, T, U, V, W int32
	g = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = g & -4294967296
	if h != -493921239040 {
		goto d
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g))+4))
	m.StepsLeft = b
	return base.B2i32(W != 0)
f:
	e = base.I32_wrap_i64(g)
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if x&48 != 0 {
		l = i
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z != 25437567 {
		l = i
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if A&48 != 0 {
		f = e
		goto b
	}
	d = e
	o = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != 25437567 {
		f = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+672))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if E == G {
		f = d
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if c == 0 {
		goto a
	}
	j = c & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H != 0 {
		goto a
	}
	p = j - -64
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(c)>>6)&16380-256)))))
	q = int32(uint32(c) >> 3)
	if int32(uint32(I)>>(uint(q)%32))&1 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if J != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O == 1 {
		goto a
	}
	u = 1
	v = q&131071 + u
	P = 0
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(Q)>>(uint(v)%32))&u == P {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
a:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if R&48 == 0 {
		d = c
		o = w
		goto g
	}
	f = c
b:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	l = S
c:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	m.StepsLeft = b
	return base.B2i32(V&64 == 0)
d:
	if h == -489626271744 {
		goto e
	}
	if h == -498216206336 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	r = 7
	s = c & r
	if s == r {
		goto i
	}
	t = s
j:
	m.StepsLeft = b - 1
	Fn3508(m, K, c&-8, t)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[49])))
	t = N
	goto j
}
func Fn1236(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l, n int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1237(m, l0, b+d, l1, b+3)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = int64(*(*int8)(unsafe.Add(a, uint32(b)+3)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = n&4294967295 | -541165879296
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1241(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l, n int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1237(m, l0, b+d, l1, b+3)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = n | -541165879296
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1243(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l, n int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1244(m, l0, b+d, l1, b+2)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = int64(*(*int16)(unsafe.Add(a, uint32(b)+2)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = n&4294967295 | -541165879296
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1246(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l, n int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1244(m, l0, b+d, l1, b+2)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = int64(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = n | -541165879296
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1248(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l, n int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1249(m, l0, b+d, l1, b)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = n | -541165879296
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1251(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, j, f, k, d, l, n int32
	var o, g int64
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int64)(unsafe.Add(a, uint32(i-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(o)
	e = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	m.StepsLeft = c - 1
	f = Fn1249(m, l0, b+e, l1, b)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if d < 0 {
			g = base.I64_reinterpret_f64(base.F64_convert_i32_u(d))
		} else {
			g = base.I64_extend_i32_u(d) | -541165879296
		}
		*(*int64)(unsafe.Add(a, uint32(k-16))) = g
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	m.G0 = b + 16
	m.StepsLeft = c
	return f
}
func Fn1256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, E, c, F, p, G, H, k, g, I, l, h, J, n, q, r int32
	var K, s, t, L, N, O, d, u, P, v, w, e, x, Q, R, y int32
	var S, T, z, A, B, C, D, i, U, o, V, W int32
	var X, f int64
	_ = P
	j = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = 8
	X = *(*int64)(unsafe.Add(a, uint32(F-p)))
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(X)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	m.StepsLeft = b - 1
	H = Fn1254(m, l0, c+28, l1, c+p)
	a = m.M
	b = m.StepsLeft
	if H == j {
		o = j
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = 0
	if f == 0 {
		goto d
	}
	P = base.B2i32(uint64(f) < 4294967296)
	if uint64(f) < 4294967296 {
		goto e
	}
	v = 2
f:
	w = 0
	m.StepsLeft = b - 1
	e = Fn5350(m, l0, v, w, k)
	a = m.M
	b = m.StepsLeft
	if e == w {
		D = k
		goto g
	}
	x = e + 8
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(R) < 3 {
		goto h
	}
	y = Q
i:
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(f)
	if uint64(f) < 4294967296 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(T) < 3 {
		goto k
	}
	z = S
l:
	A = z
	B = base.I32_wrap_i64(int64(uint64(f) >> 32))
	C = e
m:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = B
	D = C
g:
	i = D
c:
	if i == 0 {
		o = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(U-16))) = base.I64_extend_i32_u(i) | -493921239040
	o = 1
b:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1313)))
	if uint32(k) < uint32(I) {
		goto n
	}
	m.StepsLeft = b - 1
	O = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = O
a:
	if d == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(u))
	A = d
	B = u
	C = d
	goto m
n:
	l = g + 1424
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	q = n + 24
	if !(uint32(q) <= uint32(J)) {
		m.StepsLeft = b - 1
		N = Fn3395(m, l0, 1, 42, 16, l)
		a = m.M
		b = m.StepsLeft
		d = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = l | r
	K = *(*int32)(unsafe.Add(a, uint32(g)+1440))
	s = K + r
	*(*int32)(unsafe.Add(a, uint32(g)+1440)) = s
	t = n + 8
	if s != 200 {
		d = t
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+1432)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = l
	d = t
	goto a
o:
	i = 0
	goto c
e:
	v = 1
	goto f
h:
	y = x
	goto i
j:
	i = e
	goto c
k:
	z = x
	goto l
}
func Fn1260(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, j, f, k, l, n int32
	var o int64
	var d float32
	var g float64
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int64)(unsafe.Add(a, uint32(i-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(o)
	e = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	m.StepsLeft = c - 1
	f = Fn1249(m, l0, b+e, l1, b)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*float32)(unsafe.Add(a, uint32(b)))
		if base.F32_eq(d, d) != 0 {
			g = base.F64_promote_f32(d)
		} else {
			g = math.Float64frombits(uint64(0x7ff8000000000000))
		}
		*(*float64)(unsafe.Add(a, uint32(k-16))) = g
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	m.G0 = b + 16
	m.StepsLeft = c
	return f
}
func Fn1262(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, j, f, k, l, n int32
	var o int64
	var d, g float64
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 8
	o = *(*int64)(unsafe.Add(a, uint32(i-e)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(o)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	m.StepsLeft = c - 1
	f = Fn1254(m, l0, b+28, l1, b+e)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*float64)(unsafe.Add(a, uint32(b)+8))
		if base.F64_ne(d, d) != 0 {
			g = math.Float64frombits(uint64(0x7ff8000000000000))
		} else {
			g = d
		}
		*(*float64)(unsafe.Add(a, uint32(k-16))) = g
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	m.G0 = b + 32
	m.StepsLeft = c
	return f
}
func Fn1264(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1265(m, l0, b+d, l1)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = -523986010112
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1268(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1269(m, l0, b+d, l1)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = -523986010112
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1272(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1273(m, l0, b+d, l1)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = -523986010112
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1276(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1277(m, l0, b+d, l1)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = -523986010112
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1280(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1281(m, l0, b+d, l1)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = -523986010112
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1283(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1284(m, l0, b+d, l1)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = -523986010112
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1286(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, e, i, j, k int32
	var l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	e = Fn1287(m, l0, b+d, l1)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = -523986010112
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1297(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, f, h, i, c, d, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25455728
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if g == 1 {
		goto d
	}
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if i != 0 {
		goto a
	}
	c = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == c {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
a:
	m.StepsLeft = b
	return l0
b:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5417(m, l0, f+88)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn1298(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, e, g, h, c, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25455728
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if f == 1 {
		goto d
	}
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == l0+12 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
a:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5417(m, l0, e+88)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn1302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, g, d, e, k, l, h, f, i, j int32
	c = l1 + l2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = g - 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(c) {
		if uint32(e) < uint32(l1) {
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = k | 128
			l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			h = l
		} else {
			h = g
		}
		f = h + e<<3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			*(*int64)(unsafe.Add(a, uint32(f))) = -506806140927
			i = f + 8
			j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if i != j+c<<3 {
				f = i
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(j-12))) = c
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn1406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, h, i, j, k, l, e, f, n, o, p int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(a, uint32(i)+72))
	k = *(*int32)(unsafe.Add(a, uint32(j+56)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+836))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	if l1 != 0 {
		e = l2 + d
	} else {
		e = 8637704
	}
	f = 0
	m.StepsLeft = c - 1
	n = Fn1407(m, l0, e, 1, f, b+12, f, l2)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	m.G0 = b + 16
	m.StepsLeft = c
	return n
}
func Fn1433(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, d, l, g, e, f, h, n, o, i int32
	_ = o
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25361596
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(j))) = k
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c)+16))
		if d != 0 {
			l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
			g = int32(1) << (uint(32-l) % 32)
			e = d + g<<2
			f = d
			h = g
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				n = *(*int32)(unsafe.Add(b, uint32(f)))
				if 2 <= uint32(n) {
					m.StepsLeft = a - 1
					o = Fn1414(m, e)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				i = h - 1
				if i != 0 {
					e = e + 32
					f = f + 4
					h = i
					continue
				}
				break
				break
			}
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
	return l0
}
func Fn1561(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, d, l, g, e, f, h, n, o, i int32
	_ = o
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25361596
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(j))) = k
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c)+16))
		if d != 0 {
			l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
			g = int32(1) << (uint(32-l) % 32)
			e = d + g<<2
			f = d
			h = g
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				n = *(*int32)(unsafe.Add(b, uint32(f)))
				if 2 <= uint32(n) {
					m.StepsLeft = a - 1
					o = Fn1414(m, e)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				i = h - 1
				if i != 0 {
					e = e + 32
					f = f + 4
					h = i
					continue
				}
				break
				break
			}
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
func Fn1571(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn1573(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b float64
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 == 0 {
		return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), float64(-0.16666666666666632))), l0)
	}
	return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, float64(0.16666666666666632))))
}
func Fn1583(m *base.Module, l0 float64) float64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	w := m.M
	var Z, g, l, x, y, aa, z, ab, A, B, C, ac, D, E int32
	var n, F, d, o, h, G, a, H, j, I, J, K, L, N, p, q float64
	var O, c, r, i, P, b, s, e, Q, R, S, T, U, t, V, W float64
	var X, k float64
	var u, v, Y int64
	Z = m.G0
	g = Z - 16
	m.G0 = g
	l = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(l) <= 1072243195 {
		if uint32(l) < 1044381696 {
			k = l0
		} else {
			n = float64(0)
			x = 0
			u = base.I64_reinterpret_f64(l0)
			y = base.B2i32(uint64(u&9223372002495037440) < 4604249089280835585)
			if y == x {
				aa = base.B2i32(0 <= u)
				if 0 <= u {
					F = n
				} else {
					F = base.F64_neg(n)
				}
				d = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), F))
				o = float64(0)
				z = aa
			} else {
				d = l0
				o = n
				z = x
			}
			h = base.F64_mul(d, d)
			G = base.F64_mul(d, h)
			a = base.F64_mul(h, h)
			H = base.F64_add(base.F64_mul(G, float64(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), o)), o))
			j = base.F64_add(d, H)
			if y == 0 {
				I = base.F64_convert_i32_s(int32(1))
				J = base.F64_add(d, base.F64_sub(H, base.F64_div(base.F64_mul(j, j), base.F64_add(j, I))))
				K = base.F64_sub(I, base.F64_add(J, J))
				if z != 0 {
					L = K
				} else {
					L = base.F64_neg(K)
				}
				N = L
			} else {
				N = j
			}
			k = N
		}
	} else {
		if 2146435072 <= uint32(l) {
			k = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = f - 1
			ab = Fn1572(m, l0, g)
			w = m.M
			f = m.StepsLeft
			p = *(*float64)(unsafe.Add(w, uint32(g)))
			q = *(*float64)(unsafe.Add(w, uint32(g)+8))
			A = ab & 1
			B = 0
			v = base.I64_reinterpret_f64(p)
			C = base.B2i32(uint64(v&9223372002495037440) < 4604249089280835585)
			if C == B {
				ac = base.B2i32(0 <= v)
				if 0 <= v {
					O = q
				} else {
					O = base.F64_neg(q)
				}
				c = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(p)), base.F64_sub(float64(3.061616997868383e-17), O))
				r = float64(0)
				D = ac
			} else {
				c = p
				r = q
				D = B
			}
			i = base.F64_mul(c, c)
			P = base.F64_mul(c, i)
			b = base.F64_mul(i, i)
			s = base.F64_add(base.F64_mul(P, float64(0.3333333333333341)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), r)), r))
			e = base.F64_add(c, s)
			if C == 0 {
				E = 1
				Q = base.F64_convert_i32_s(E - A<<(uint(E)%32))
				R = base.F64_add(c, base.F64_sub(s, base.F64_div(base.F64_mul(e, e), base.F64_add(e, Q))))
				S = base.F64_sub(Q, base.F64_add(R, R))
				if D != 0 {
					T = S
				} else {
					T = base.F64_neg(S)
				}
				X = T
			} else {
				if A != 0 {
					U = base.F64_div(float64(-1), e)
					Y = -4294967296
					t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(U) & Y)
					V = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & Y)
					W = base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(t, base.F64_sub(s, base.F64_sub(V, c))), base.F64_add(base.F64_mul(t, V), float64(1)))), t)
				} else {
					W = e
				}
				X = W
			}
			k = X
		}
	}
	m.G0 = g + 16
	m.StepsLeft = f
	return k
}
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, h, k, c, i, l, j, f int32
	var n int64
	d = 0
	m.StepsLeft = a - 1
	e = Fn1659(m, l0, 8637760)
	b = m.M
	a = m.StepsLeft
	if e == d {
		f = d
		goto a
	}
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	h = *(*int32)(unsafe.Add(b, uint32(g+32)))
	if h != 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(b, uint32(l2))) = base.I64_extend_i32_u(e) | -498216206336
	f = 1
a:
	m.StepsLeft = a
	return f
c:
	*(*int32)(unsafe.Add(b, _consts[42])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(b, uint32(g+24)))
	c = k
	i = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int64)(unsafe.Add(b, uint32(c)))
	if n != -506806140922 {
		goto g
	}
b:
	j = i - 1
	if j != 0 {
		c = c + 16
		i = j
		goto f
	}
	goto e
g:
	m.StepsLeft = a - 1
	l = Fn1647(m, e, l0, c)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		f = d
		goto a
	}
	goto b
	goto b
}
func Fn1733(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int64
	var g, h, i, j, k, l, d, e, f, n int32
	b = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	if b&-4294967296 == -523986010112 {
		return 8601320
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b))+36))
	c = *(*int64)(unsafe.Add(a, uint32(g+24)))
	if c&-4294967296 == -523986010112 {
		h = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
		i = *(*int32)(unsafe.Add(a, uint32(h+16)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+12))
		k = *(*int32)(unsafe.Add(a, uint32(j)+288))
		l = *(*int32)(unsafe.Add(a, uint32(k)+4))
		d = *(*int32)(unsafe.Add(a, uint32(l)+8))
		if d != 0 {
			e = d
		} else {
			e = 8592562
		}
		return e
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c))+60))
	if f == 0 {
		return 0
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	return n
}
func Fn1789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, am, c, b, q, r, s, an, ao, ap, t, h, aq, ar, as, u int32
	var at, au, i, av, v, w, x, y, aw, ax, j, ay, z, A, B, C int32
	var az, aA, k, aB, D, E, F, l, aC, G, H, I, J, aD, aE, f int32
	var aF, K, L, N, aG, O, P, Q, R, aH, aI, n, aJ, S, T, U int32
	var g, aK, V, W, X, aL, Y, Z, aa, ab, aM, aN, e, aO, ac, ad int32
	var ae, aP, af, ag, ah, aQ, ai, aj, ak, al, aR, aS, d, o, aT int32
	p = l0 + 11
	if 0 <= l1 {
		goto b
	}
	am = 45
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(am)
	c = 0 - l1
	b = l0 + 1
c:
	q = p - b
	if q <= 9 {
		goto d
	}
e:
	if uint32(c) <= 999999 {
		goto f
	}
	if uint32(c) <= 99999999 {
		goto g
	}
	n = base.I32_div_u_s(c, int32(100000000))
	if uint32(c) <= 999999999 {
		goto h
	}
	e = 1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(n<<(uint(e)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aO)
	ac = c - n*100000000
	ad = 1000000
	ae = base.I32_div_u_s(ac, ad)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<(uint(e)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aP)
	af = ac - ae*ad
	ag = 10000
	ah = base.I32_div_u_s(af, ag)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<(uint(e)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aQ)
	ai = af - ah*ag
	aj = 65535
	ak = 100
	al = base.I32_div_u_s(ai&aj, ak)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(e)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aR)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32((ai-al*ak)&aj<<(uint(e)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(aS)
	d = b + 10
a:
	o = d
i:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aT)
	if l2 != 0 {
		goto j
	}
k:
	return l0
b:
	c = l1
	b = l0
	goto c
d:
	r = 1
	s = int32(uint32((32-base.I32_clz(c|r))*1233) >> 12)
	an = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[50])))
	if q < s-base.B2i32(uint32(c) < uint32(an))+r {
		o = p
		goto i
	}
	goto e
f:
	if uint32(c) <= 9999 {
		goto l
	}
	i = base.I32_div_u_s(c, int32(10000))
	if uint32(c) <= 99999 {
		goto m
	}
	j = 1
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(i<<(uint(j)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ay)
	z = c - i*10000
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(j)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(az)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32((z-C*B)&A<<(uint(j)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aA)
	d = b + 6
	goto a
l:
	if uint32(c) <= 99 {
		goto n
	}
	t = c & 65535
	h = base.I32_div_u_s(t, int32(100))
	if uint32(c) <= 999 {
		goto o
	}
	u = 1
	at = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(u)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(at)
	au = int32(*(*uint16)(unsafe.Add(a, uint32((c-h*100)&65535<<(uint(u)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(au)
	d = b + 4
	goto a
n:
	if !(uint32(c) <= 9) {
		ap = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[51]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ap)
		d = b + 2
		goto a
	}
	ao = c | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ao)
	d = b + 1
	goto a
o:
	aq = h | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	ar = base.I32_rem_u_s(t, int32(100))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(as)
	d = b + 3
	goto a
m:
	av = i | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(av)
	v = base.I32_rem_u_s(c, int32(10000))
	w = 100
	x = base.I32_div_u_s(v, w)
	y = 1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(y)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aw)
	ax = int32(*(*uint16)(unsafe.Add(a, uint32((v-x*w)&65535<<(uint(y)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(ax)
	d = b + 5
	goto a
g:
	k = base.I32_div_u_s(c, int32(1000000))
	if !(uint32(c) <= 9999999) {
		f = 1
		aF = int32(*(*uint16)(unsafe.Add(a, uint32(k<<(uint(f)%32))+uint32(_consts[51]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aF)
		K = c - k*1000000
		L = 10000
		N = base.I32_div_u_s(K, L)
		aG = int32(*(*uint16)(unsafe.Add(a, uint32(N<<(uint(f)%32))+uint32(_consts[51]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aG)
		O = K - N*L
		P = 65535
		Q = 100
		R = base.I32_div_u_s(O&P, Q)
		aH = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(f)%32))+uint32(_consts[51]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aH)
		aI = int32(*(*uint16)(unsafe.Add(a, uint32((O-R*Q)&P<<(uint(f)%32))+uint32(_consts[51]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aI)
		d = b + 8
		goto a
	}
	aB = k + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aB)
	D = base.I32_rem_u_s(c, int32(1000000))
	E = 10000
	F = base.I32_div_u_s(D, E)
	l = 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(F<<(uint(l)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aC)
	G = D - F*E
	H = 65535
	I = 100
	J = base.I32_div_u_s(G&H, I)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(J<<(uint(l)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32((G-J*I)&H<<(uint(l)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aE)
	d = b + 7
	goto a
h:
	aJ = n | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aJ)
	S = base.I32_rem_u_s(c, int32(100000000))
	T = 1000000
	U = base.I32_div_u_s(S, T)
	g = 1
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(g)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aK)
	V = S - U*T
	W = 10000
	X = base.I32_div_u_s(V, W)
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(g)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aL)
	Y = V - X*W
	Z = 65535
	aa = 100
	ab = base.I32_div_u_s(Y&Z, aa)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<(uint(g)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32((Y-ab*aa)&Z<<(uint(g)%32))+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(aN)
	d = b + 9
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o - l0
	goto k
}
func Fn1817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, j, k, l, g, n, o, p, h, q, r, s, i int32
	d = l1
	e = l0 + 4
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if j == 1 {
		goto a
	}
	if c == f {
		goto b
	}
	h = c
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = d & 255
	*(*uint16)(unsafe.Add(a, uint32(q+h<<1))) = uint16(r)
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + i
	m.StepsLeft = b
	return i
a:
	if c == f {
		goto e
	}
	g = c
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(g+n))) = uint8(d)
	goto d
e:
	m.StepsLeft = b - 1
	k = Fn1105(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = l
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	o = Fn1106(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = p
		goto c
	}
	m.StepsLeft = b
	return 0
}
func Fn1831(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, J, c, u, K, g, v, l, w, x, n, y, z, o, e int32
	var p, L, N, q, h, A, O, i, B, j, C, k, r, D, P, Q int32
	var s, R, E, S, F, G, t, H, T, I int32
	var U, V int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(f) < uint32(l1) {
		goto d
	}
	I = l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	m.StepsLeft = b
	return 1
d:
	d = l1 - f
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(J-f) < uint32(d) {
		goto f
	}
	E = f
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = 3
	G = S + E<<(uint(F)%32)
	t = G
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = -523986010112
	H = t + 8
	if uint32(H) < uint32(G+d<<(uint(F)%32)) {
		t = H
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = T + d
	goto e
f:
	c = l0 + 16
	u = l0 + 40
	if d == 1 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = 1
	if d == v {
		goto k
	}
	n = d + g
	if base.B2i32(uint32(n) < uint32(d))|base.B2i32(134217727 < uint32(n)) != 0 {
		o = 0
		goto a
	}
	y = 1
	z = 3
	o = int32(uint32(y<<(uint(0-base.I32_clz(n<<(uint(z)%32)-y))%32)) >> (uint(z) % 32))
a:
	e = o
b:
	if e == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N != u {
		goto m
	}
	q = e
n:
	m.StepsLeft = b - 1
	h = Fn163(m, c, q)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto o
	}
p:
	s = base.B2i32(h != 0)
c:
	if s == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = R
	goto g
m:
	m.StepsLeft = b - 1
	j = Fn163(m, c, e)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto r
	}
s:
	s = base.B2i32(j != 0)
	goto c
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K == u {
		q = 16
		goto n
	}
	goto j
k:
	if g == 0 {
		o = v
		goto a
	}
	if 134217727 < uint32(g) {
		e = 0
		goto b
	}
	l = 1
	w = g << (uint(l) % 32)
	x = w << 3
	e = base.B2i32(7 < uint32(l<<(uint(0-base.I32_clz(x-l))%32)-x)) | w
	goto b
l:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&1 != 0 {
		goto t
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+74)) = uint8(L)
u:
	s = 0
	goto c
t:
	m.StepsLeft = b - 1
	Fn6732(m, p&-2)
	a = m.M
	b = m.StepsLeft
	goto u
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = i + A
	if !(uint32(B) < uint32(A+O<<3)) {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
		goto p
	}
	U = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(i+h))) = U
	i = i + 8
	goto v
r:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = 0
	r = C
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = k + C
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(uint32(D) < uint32(r+P<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, r)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
		goto s
	}
	V = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(k+j))) = V
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = k + 8
	r = Q
	goto w
q:
	m.StepsLeft = b
	return 0
}
func Fn1838(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f int64
	var c, d, g, e, h, i, j, k, l, n, o, p, q, r int32
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	c = base.I32_wrap_i64(f)
	d = c & -1048576
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+32))
	h = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	if h == 0 {
		goto a
	}
	i = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(i)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if j == 1 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	Fn3508(m, p, c, r)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+68))
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if l != o {
		goto a
	}
	goto b
	goto b
}
func Fn1842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	e := m.M
	var B, h, o, p, C, q, i, r int32
	var j, l int64
	var s, D, c, t, u, E, F, d, v, b, w, G, x, y, a, n float64
	var k, z, A, f float64
	B = m.G0
	h = B - 16
	m.G0 = h
	if l1 == 0 {
		goto b
	}
	o = l2 + 16
	j = *(*int64)(unsafe.Add(e, uint32(o)))
	if uint64(j) <= 18446743536838639615 {
		goto c
	}
	p = 0
	m.StepsLeft = g - 1
	C = Fn1672(m, l0, o, h+8)
	e = m.M
	g = m.StepsLeft
	if C == p {
		r = p
		goto d
	}
	D = *(*float64)(unsafe.Add(e, uint32(h)+8))
	c = D
e:
	l = base.I64_reinterpret_f64(c)
	q = base.I32_wrap_i64(int64(uint64(l) >> 32))
	i = q & 2147483647
	if 1072693248 <= uint32(i) {
		goto f
	}
	if uint32(i) <= 1071644671 {
		goto g
	}
	if l < 0 {
		goto h
	}
	y = float64(1)
	a = base.F64_mul(base.F64_sub(y, c), float64(0.5))
	n = base.F64_sqrt(a)
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(n) & -4294967296)
	z = base.F64_add(base.F64_add(base.F64_div(base.F64_sub(a, base.F64_mul(k, k)), base.F64_add(n, k)), base.F64_mul(n, base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), y)))), k)
	A = base.F64_add(z, z)
i:
	f = A
a:
	*(*float64)(unsafe.Add(e, uint32(l2))) = f
j:
	r = 1
d:
	m.G0 = h + 16
	m.StepsLeft = g
	return r
b:
	*(*int64)(unsafe.Add(e, uint32(l2))) = 9221120237041090560
	goto j
c:
	if uint64(j) < 18446743528248705024 {
		goto k
	}
	s = base.F64_convert_i32_s(base.I32_wrap_i64(j))
l:
	c = s
	goto e
k:
	s = base.F64_reinterpret_i64(j)
	goto l
f:
	if base.I32_wrap_i64(l)|(i-1072693248) != 0 {
		u = base.F64_sub(c, c)
		f = base.F64_div(u, u)
		goto a
	}
	if 0 < q {
		A = float64(0)
		goto i
	}
	t = *(*float64)(unsafe.Add(e, _consts[52]))
	f = base.F64_add(base.F64_add(t, t), float64(3.141592653589793))
	goto a
g:
	if !(uint32(i) <= 1012924416) {
		F = *(*float64)(unsafe.Add(e, _consts[52]))
		d = base.F64_mul(c, c)
		f = base.F64_add(base.F64_sub(base.F64_sub(F, base.F64_mul(c, base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), c), float64(1.5707963267948966))
		goto a
	}
	E = *(*float64)(unsafe.Add(e, _consts[52]))
	f = base.F64_add(E, float64(1.5707963267948966))
	goto a
h:
	v = float64(1)
	b = base.F64_mul(base.F64_add(c, v), float64(0.5))
	w = base.F64_sqrt(b)
	G = *(*float64)(unsafe.Add(e, _consts[52]))
	x = base.F64_add(w, base.F64_sub(base.F64_mul(w, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), v))), G))
	f = base.F64_sub(float64(3.141592653589793), base.F64_add(x, x))
	goto a
}
func Fn1843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	h := m.M
	var C, i, n, o, D, p, f, q int32
	var j, r int64
	var s, E, a, t, c, u, b, v, w, d, x, y, g, z, l, A float64
	var B, k float64
	C = m.G0
	i = C - 16
	m.G0 = i
	if l1 == 0 {
		goto b
	}
	n = l2 + 16
	j = *(*int64)(unsafe.Add(h, uint32(n)))
	if uint64(j) <= 18446743536838639615 {
		goto c
	}
	o = 0
	m.StepsLeft = e - 1
	D = Fn1672(m, l0, n, i+8)
	h = m.M
	e = m.StepsLeft
	if D == o {
		q = o
		goto d
	}
	E = *(*float64)(unsafe.Add(h, uint32(i)+8))
	a = E
e:
	r = base.I64_reinterpret_f64(a)
	p = base.I32_wrap_i64(int64(uint64(r) >> 32))
	f = p & 2147483647
	if 1072693248 <= uint32(f) {
		goto f
	}
	if uint32(f) <= 1071644671 {
		goto g
	}
	u = float64(1)
	b = base.F64_mul(base.F64_sub(u, base.F64_abs(a)), float64(0.5))
	v = base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), u)
	w = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666)))
	d = base.F64_sqrt(b)
	if 1072640819 <= uint32(f) {
		goto h
	}
	y = float64(0.7853981633974483)
	g = base.F64_reinterpret_i64(base.I64_reinterpret_f64(d) & -4294967296)
	z = base.F64_div(base.F64_sub(b, base.F64_mul(g, g)), base.F64_add(d, g))
	l = base.F64_add(base.F64_add(base.F64_sub(y, base.F64_add(g, g)), base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_add(z, z)), base.F64_mul(base.F64_add(d, d), base.F64_div(w, v)))), y)
i:
	if 0 < p {
		goto j
	}
	A = base.F64_neg(l)
k:
	B = A
l:
	k = B
a:
	*(*float64)(unsafe.Add(h, uint32(l2))) = k
m:
	q = 1
d:
	m.G0 = i + 16
	m.StepsLeft = e
	return q
b:
	*(*int64)(unsafe.Add(h, uint32(l2))) = 9221120237041090560
	goto m
c:
	if uint64(j) < 18446743528248705024 {
		goto n
	}
	s = base.F64_convert_i32_s(base.I32_wrap_i64(j))
o:
	a = s
	goto e
n:
	s = base.F64_reinterpret_i64(j)
	goto o
f:
	if base.I32_wrap_i64(r)|(f-1072693248) != 0 {
		t = base.F64_sub(a, a)
		k = base.F64_div(t, t)
		goto a
	}
	k = base.F64_add(base.F64_mul(a, float64(1.5707963267948966)), base.F64_mul(a, float64(6.123233995736766e-17)))
	goto a
g:
	if base.B2i32(uint32(f) < 1045430272)&base.F64_gt(base.F64_add(a, float64(1e+300)), float64(1)) != 0 {
		B = a
		goto l
	}
	c = base.F64_mul(a, a)
	k = base.F64_add(a, base.F64_mul(a, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))))
	goto a
h:
	x = base.F64_add(d, base.F64_mul(d, base.F64_div(w, v)))
	l = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(x, x), float64(-6.123233995736766e-17)))
	goto i
j:
	A = l
	goto k
}
func Fn1844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	f := m.M
	var C, j, o, p, D, q, c, r, s, h, t, u int32
	var k, l int64
	var v, E, d, w, e, a, n, b, x, y, F, G, z, A, B, i float64
	C = m.G0
	j = C - 16
	m.G0 = j
	if l1 == 0 {
		goto c
	}
	o = l2 + 16
	k = *(*int64)(unsafe.Add(f, uint32(o)))
	if uint64(k) <= 18446743536838639615 {
		goto d
	}
	p = 0
	m.StepsLeft = g - 1
	D = Fn1672(m, l0, o, j+8)
	f = m.M
	g = m.StepsLeft
	if D == p {
		u = p
		goto e
	}
	E = *(*float64)(unsafe.Add(f, uint32(j)+8))
	d = E
f:
	l = base.I64_reinterpret_f64(d)
	q = base.I32_wrap_i64(int64(uint64(l) >> 32))
	c = q & 2147483647
	if 1141899264 <= uint32(c) {
		goto g
	}
	if uint32(c) <= 1071382527 {
		goto h
	}
	e = base.F64_abs(d)
	if uint32(c) <= 1072889855 {
		goto i
	}
	if uint32(c) <= 1073971199 {
		goto j
	}
	a = base.F64_div(float64(-1), e)
	h = 3
a:
	n = base.F64_mul(a, a)
	b = base.F64_mul(n, n)
	x = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	y = base.F64_mul(n, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(c) <= 1071382527 {
		goto k
	}
	t = h << 3
	F = *(*float64)(unsafe.Add(f, uint32(t)+uint32(_consts[54])))
	G = *(*float64)(unsafe.Add(f, uint32(t)+uint32(_consts[55])))
	z = base.F64_sub(F, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(x, y)), G), a))
	if l < 0 {
		goto l
	}
	A = z
m:
	B = A
n:
	i = B
b:
	*(*float64)(unsafe.Add(f, uint32(l2))) = i
o:
	u = 1
e:
	m.G0 = j + 16
	m.StepsLeft = g
	return u
c:
	*(*int64)(unsafe.Add(f, uint32(l2))) = 9221120237041090560
	goto o
d:
	if uint64(k) < 18446743528248705024 {
		goto p
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(k))
q:
	d = v
	goto f
p:
	v = base.F64_reinterpret_i64(k)
	goto q
g:
	r = 0
	s = 2146435072
	if (base.B2i32(base.I32_wrap_i64(l) == r)|base.B2i32(c != s))&base.B2i32(uint32(c) <= uint32(s)) == r {
		goto r
	}
	w = *(*float64)(unsafe.Add(f, _consts[53]))
	if 0 < q {
		goto s
	}
	i = base.F64_sub(float64(-1.5707963267948966), w)
	goto b
r:
	i = base.F64_add(d, d)
	goto b
s:
	i = base.F64_add(w, float64(1.5707963267948966))
	goto b
h:
	if base.B2i32(base.F64_gt(base.F64_add(d, float64(1e+300)), float64(1)) == 0)|base.B2i32(1044381696 <= uint32(c)) != 0 {
		a = d
		h = -1
		goto a
	}
	B = d
	goto n
i:
	if !(uint32(c) <= 1072037887) {
		a = base.F64_div(base.F64_add(e, float64(-1)), base.F64_add(e, float64(1)))
		h = 1
		goto a
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), float64(-1)), base.F64_add(e, float64(2)))
	h = 0
	goto a
j:
	a = base.F64_div(base.F64_add(e, float64(-1.5)), base.F64_add(base.F64_mul(e, float64(1.5)), float64(1)))
	h = 2
	goto a
k:
	i = base.F64_sub(a, base.F64_mul(a, base.F64_add(x, y)))
	goto b
l:
	A = base.F64_neg(z)
	goto m
}
func Fn1848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, f, k, g int32
	var d int64
	var h, l, i, n float64
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	e = l2 + 16
	d = *(*int64)(unsafe.Add(b, uint32(e)))
	if uint64(d) <= 18446743536838639615 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn1672(m, l0, e, c+8)
	b = m.M
	a = m.StepsLeft
	if k == f {
		g = f
		goto c
	}
	l = *(*float64)(unsafe.Add(b, uint32(c)+8))
	i = l
d:
	m.StepsLeft = a - 1
	n = Fn10840(m, i)
	b = m.M
	a = m.StepsLeft
	*(*float64)(unsafe.Add(b, uint32(l2))) = n
e:
	g = 1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	*(*int64)(unsafe.Add(b, uint32(l2))) = 9221120237041090560
	goto e
b:
	if uint64(d) < 18446743528248705024 {
		goto f
	}
	h = base.F64_convert_i32_s(base.I32_wrap_i64(d))
g:
	i = h
	goto d
f:
	h = base.F64_reinterpret_i64(d)
	goto g
}
func Fn1849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var K, i, q, r, L, j, s, g, N, O, t, u, v, d, w, x int32
	var k, l int64
	var y, P, b, z, A, B, Q, R, S, T, U, V, W, C, o, D float64
	var E, X, e, F, G, h, p, H, I, n, Y, J, c float64
	_, _ = N, O
	K = m.G0
	i = K - 16
	m.G0 = i
	if l1 == 0 {
		goto c
	}
	q = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(k) <= 18446743536838639615 {
		goto d
	}
	r = 0
	m.StepsLeft = f - 1
	L = Fn1672(m, l0, q, i+8)
	a = m.M
	f = m.StepsLeft
	if L == r {
		x = r
		goto e
	}
	P = *(*float64)(unsafe.Add(a, uint32(i)+8))
	b = P
f:
	z = float64(0)
	l = base.I64_reinterpret_f64(b)
	j = base.I32_wrap_i64(int64(uint64(l) >> 63))
	s = base.I32_wrap_i64(int64(uint64(l) >> 32))
	g = s & 2147483647
	if 1082535490 <= uint32(g) {
		goto g
	}
	if uint32(g) < 1071001155 {
		goto h
	}
	if 1072734897 < uint32(g) {
		goto b
	}
	if base.F64_eq(b, float64(1)) != 0 {
		J = float64(2.718281828459045)
		goto i
	}
	t = j << 3
	U = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	V = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[60])))
	v = base.B2i32(j == 0) - j
	o = U
	D = V
j:
	E = base.F64_sub(b, D)
	e = base.F64_sub(E, o)
	d = v
	F = o
	G = E
k:
	h = base.F64_mul(e, e)
	p = base.F64_sub(e, base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	H = base.F64_mul(e, p)
	if d == 0 {
		goto l
	}
	if -1022 < d {
		goto m
	}
	w = 2121269248
n:
	I = base.F64_reinterpret_i64(base.I64_extend_i32_u(d<<20+w) << 32)
	n = base.F64_add(base.F64_sub(G, base.F64_sub(F, base.F64_div(H, base.F64_sub(float64(2), p)))), float64(1))
	if -1021 <= d {
		goto o
	}
	Y = *(*float64)(unsafe.Add(a, _consts[58]))
	J = base.F64_mul(base.F64_mul(n, I), Y)
i:
	c = J
a:
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
p:
	x = 1
e:
	m.G0 = i + 16
	m.StepsLeft = f
	return x
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto p
d:
	if uint64(k) < 18446743528248705024 {
		goto q
	}
	y = base.F64_convert_i32_s(base.I32_wrap_i64(k))
r:
	b = y
	goto f
q:
	y = base.F64_reinterpret_i64(k)
	goto r
s:
	c = base.F64_add(b, float64(1))
	goto a
h:
	if uint32(g) <= 1043333119 {
		goto t
	}
u:
	e = b
	d = 0
	F = z
	G = z
	goto k
b:
	W = *(*float64)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[57])))
	u = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), W))
	C = base.F64_convert_i32_s(u)
	v = u
	o = base.F64_mul(C, float64(1.9082149292705877e-10))
	D = base.F64_mul(C, float64(0.6931471803691238))
	goto j
g:
	if 2146435072 <= uint32(g) {
		goto v
	}
	if base.F64_gt(b, float64(709.782712893384)) != 0 {
		goto w
	}
	if base.F64_lt(b, float64(-745.1332191019411)) == 0 {
		goto b
	}
	O = 25936968
	S = *(*float64)(unsafe.Add(a, _consts[58]))
	T = *(*float64)(unsafe.Add(a, _consts[58]))
	c = base.F64_mul(S, T)
	goto a
v:
	if 0 <= l {
		goto x
	}
	A = float64(0)
y:
	if base.I32_wrap_i64(l)|s&1048575 != 0 {
		goto z
	}
	B = A
A:
	c = B
	goto a
x:
	A = b
	goto y
z:
	B = base.F64_add(b, b)
	goto A
w:
	N = 25936960
	Q = *(*float64)(unsafe.Add(a, _consts[56]))
	R = *(*float64)(unsafe.Add(a, _consts[56]))
	c = base.F64_mul(Q, R)
	goto a
t:
	X = *(*float64)(unsafe.Add(a, _consts[56]))
	if base.F64_gt(base.F64_add(b, X), float64(1)) != 0 {
		goto s
	}
	goto u
l:
	c = base.F64_add(base.F64_sub(e, base.F64_div(H, base.F64_add(p, float64(-2)))), float64(1))
	goto a
m:
	w = 1072693248
	goto n
o:
	if d != 1024 {
		c = base.F64_mul(n, I)
		goto a
	}
	c = base.F64_mul(base.F64_add(n, n), float64(8.98846567431158e+307))
	goto a
}
func Fn1852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, f, k, g int32
	var d int64
	var h, l, i float64
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	e = l2 + 16
	d = *(*int64)(unsafe.Add(b, uint32(e)))
	if uint64(d) <= 18446743536838639615 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn1672(m, l0, e, c+8)
	b = m.M
	a = m.StepsLeft
	if k == f {
		g = f
		goto c
	}
	l = *(*float64)(unsafe.Add(b, uint32(c)+8))
	i = l
d:
	*(*float64)(unsafe.Add(b, uint32(l2))) = base.F64_promote_f32(base.F32_demote_f64(i))
e:
	g = 1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	*(*int64)(unsafe.Add(b, uint32(l2))) = 9221120237041090560
	goto e
b:
	if uint64(d) < 18446743528248705024 {
		goto f
	}
	h = base.F64_convert_i32_s(base.I32_wrap_i64(d))
g:
	i = h
	goto d
f:
	h = base.F64_reinterpret_i64(d)
	goto g
}
func Fn1853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g := m.M
	var E, h, l, n, F, e, a, f, o, p, q, k, r, s, t, u int32
	var b, v, c, w, x, y, z, A, B int32
	var i, j int64
	var C, G, D float64
	E = m.G0
	h = E - 16
	m.G0 = h
	if l1 == 0 {
		goto b
	}
	l = l2 + 16
	i = *(*int64)(unsafe.Add(g, uint32(l)))
	if uint64(i) <= 18446743536838639615 {
		goto c
	}
	n = 0
	m.StepsLeft = d - 1
	F = Fn1672(m, l0, l, h+8)
	g = m.M
	d = m.StepsLeft
	if F == n {
		B = n
		goto d
	}
	G = *(*float64)(unsafe.Add(g, uint32(h)+8))
	D = G
e:
	j = base.I64_reinterpret_f64(D)
	e = base.I32_wrap_i64(int64(uint64(j)>>48)) & 32768
	a = base.I32_wrap_i64(int64(uint64(j) >> 32))
	f = a & 2147483647
	if 2146435072 <= uint32(f) {
		goto f
	}
	if 1089470464 <= uint32(f) {
		goto g
	}
	p = base.I32_wrap_i64(j)
	if 1058013184 <= uint32(f) {
		goto h
	}
	if uint32(f) < 1046478848 {
		b = e
		goto a
	}
	k = a&1048575 | 1048576
	r = int32(uint32(f) >> 20)
	s = 1018 - r
	t = int32(uint32(k) >> (uint(1019-r) % 32))
	u = -1
	b = int32(uint32(k)>>(uint(s)%32))&(t|base.B2i32(k&int32(int64(u<<(uint(s)%32))^int64(u))|p != 0))&1 + (e | t)
a:
	v = b << 16 & -2147483648
	c = b & 32767
	if c != 0 {
		goto i
	}
	A = v
j:
	*(*float64)(unsafe.Add(g, uint32(l2))) = base.F64_reinterpret_i64(base.I64_extend_i32_u(A) << 32)
k:
	B = 1
d:
	m.G0 = h + 16
	m.StepsLeft = d
	return B
b:
	*(*int64)(unsafe.Add(g, uint32(l2))) = 9221120237041090560
	goto k
c:
	if uint64(i) < 18446743528248705024 {
		goto l
	}
	C = base.F64_convert_i32_s(base.I32_wrap_i64(i))
m:
	D = C
	goto e
l:
	C = base.F64_reinterpret_i64(i)
	goto m
f:
	if j&4503599627370495 == 0 {
		goto n
	}
	o = int32(uint32(a)>>10)&511 | 512
o:
	b = e | o | 31744
	goto a
n:
	o = 0
	goto o
g:
	b = e | 31744
	goto a
h:
	q = int32(uint32(a) >> 10)
	b = (q|base.B2i32(a&511|p != 0))&int32(uint32(a)>>9)&1 + (q&2097151 - 1032192 | e)
	goto a
i:
	w = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(c)))%32)) | int64(v))
	if uint32(c) <= 1023 {
		goto p
	}
	y = c
	z = w
q:
	A = z + y<<10
	goto j
p:
	x = base.I32_clz(c) - 21
	y = c << (uint(x) % 32)
	z = w - x<<20
	goto q
}
func Fn1854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	h := m.M
	var I, j, u, v, J, r, w, i, x, y, k, z, c, A, B int32
	var l, s int64
	var C, K, d, L, D, n, a, E, F, G, e, t, f, o, p, q float64
	var H, b float64
	I = m.G0
	j = I - 16
	m.G0 = j
	if l1 == 0 {
		goto b
	}
	u = l2 + 16
	l = *(*int64)(unsafe.Add(h, uint32(u)))
	if uint64(l) <= 18446743536838639615 {
		goto c
	}
	v = 0
	m.StepsLeft = g - 1
	J = Fn1672(m, l0, u, j+8)
	h = m.M
	g = m.StepsLeft
	if J == v {
		B = v
		goto d
	}
	K = *(*float64)(unsafe.Add(h, uint32(j)+8))
	d = K
e:
	s = base.I64_reinterpret_f64(d)
	r = base.I32_wrap_i64(int64(uint64(s) >> 32))
	if r <= 1048575 {
		goto f
	}
	n = d
	w = 0
	i = r
g:
	if 2146435072 <= i {
		goto h
	}
	x = 20
	y = 1048575
	k = i & y
	z = k + 614244
	c = i>>(uint(x)%32) + w + int32(uint32(z)>>(uint(x)%32)) - 1023
	a = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(n)&4294967295|base.I64_extend_i32_u(z&1048576|k^1072693248)<<32), float64(-1))
	A = 2
	if uint32((i+A)&y) <= uint32(A) {
		goto i
	}
	e = base.F64_div(a, base.F64_add(a, float64(2)))
	t = base.F64_mul(e, e)
	f = base.F64_mul(t, t)
	o = base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(t, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))
	p = base.F64_convert_i32_s(c)
	if 0 < k-398458|(440401-k) {
		goto j
	}
	if c == 0 {
		goto k
	}
	H = base.F64_sub(base.F64_mul(p, float64(0.6931471803691238)), base.F64_sub(base.F64_add(base.F64_mul(e, base.F64_sub(a, o)), base.F64_mul(p, float64(-1.9082149292705877e-10))), a))
l:
	b = H
a:
	*(*float64)(unsafe.Add(h, uint32(l2))) = b
m:
	B = 1
d:
	m.G0 = j + 16
	m.StepsLeft = g
	return B
b:
	*(*int64)(unsafe.Add(h, uint32(l2))) = 9221120237041090560
	goto m
c:
	if uint64(l) < 18446743528248705024 {
		goto n
	}
	C = base.F64_convert_i32_s(base.I32_wrap_i64(l))
o:
	d = C
	goto e
n:
	C = base.F64_reinterpret_i64(l)
	goto o
f:
	if base.I32_wrap_i64(s)|r&2147483647 == 0 {
		goto p
	}
	if s < 0 {
		goto q
	}
	D = base.F64_mul(d, float64(1.8014398509481984e+16))
	n = D
	w = -54
	i = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(D)) >> 32))
	goto g
p:
	L = *(*float64)(unsafe.Add(h, _consts[61]))
	b = base.F64_div(float64(-1.8014398509481984e+16), L)
	goto a
q:
	b = base.F64_div(base.F64_sub(d, d), float64(0))
	goto a
h:
	b = base.F64_add(n, n)
	goto a
i:
	if base.F64_eq(a, float64(0)) != 0 {
		goto r
	}
	F = base.F64_mul(base.F64_mul(a, a), base.F64_add(base.F64_mul(a, float64(-0.3333333333333333)), float64(0.5)))
	if c == 0 {
		goto s
	}
	G = base.F64_convert_i32_s(c)
	b = base.F64_sub(base.F64_mul(G, float64(0.6931471803691238)), base.F64_sub(base.F64_add(F, base.F64_mul(G, float64(-1.9082149292705877e-10))), a))
	goto a
r:
	if c == 0 {
		H = float64(0)
		goto l
	}
	E = base.F64_convert_i32_s(c)
	b = base.F64_add(base.F64_mul(E, float64(0.6931471803691238)), base.F64_mul(E, float64(1.9082149292705877e-10)))
	goto a
s:
	b = base.F64_sub(a, F)
	goto a
j:
	q = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	if c != 0 {
		b = base.F64_sub(base.F64_mul(p, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(q, base.F64_add(base.F64_mul(p, float64(1.9082149292705877e-10)), base.F64_mul(e, base.F64_add(q, o)))), a))
		goto a
	}
	b = base.F64_add(a, base.F64_sub(base.F64_mul(e, base.F64_add(q, o)), q))
	goto a
k:
	b = base.F64_sub(a, base.F64_mul(e, base.F64_sub(a, o)))
	goto a
}
func Fn1858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, f, k, g int32
	var d int64
	var h, l, i, n float64
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	e = l2 + 16
	d = *(*int64)(unsafe.Add(b, uint32(e)))
	if uint64(d) <= 18446743536838639615 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn1672(m, l0, e, c+8)
	b = m.M
	a = m.StepsLeft
	if k == f {
		g = f
		goto c
	}
	l = *(*float64)(unsafe.Add(b, uint32(c)+8))
	i = l
d:
	m.StepsLeft = a - 1
	n = Fn10844(m, i)
	b = m.M
	a = m.StepsLeft
	*(*float64)(unsafe.Add(b, uint32(l2))) = n
e:
	g = 1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	*(*int64)(unsafe.Add(b, uint32(l2))) = 9221120237041090560
	goto e
b:
	if uint64(d) < 18446743528248705024 {
		goto f
	}
	h = base.F64_convert_i32_s(base.I32_wrap_i64(d))
g:
	i = h
	goto d
f:
	h = base.F64_reinterpret_i64(d)
	goto g
}
func Fn1859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, f, k, g int32
	var d int64
	var h, l, i float64
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	e = l2 + 16
	d = *(*int64)(unsafe.Add(b, uint32(e)))
	if uint64(d) <= 18446743536838639615 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn1672(m, l0, e, c+8)
	b = m.M
	a = m.StepsLeft
	if k == f {
		g = f
		goto c
	}
	l = *(*float64)(unsafe.Add(b, uint32(c)+8))
	i = l
d:
	*(*float64)(unsafe.Add(b, uint32(l2))) = base.F64_sqrt(i)
e:
	g = 1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	*(*int64)(unsafe.Add(b, uint32(l2))) = 9221120237041090560
	goto e
b:
	if uint64(d) < 18446743528248705024 {
		goto f
	}
	h = base.F64_convert_i32_s(base.I32_wrap_i64(d))
g:
	i = h
	goto d
f:
	h = base.F64_reinterpret_i64(d)
	goto g
}
func Fn1860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, f, k, g int32
	var d int64
	var h, l, i, n float64
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	e = l2 + 16
	d = *(*int64)(unsafe.Add(b, uint32(e)))
	if uint64(d) <= 18446743536838639615 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn1672(m, l0, e, c+8)
	b = m.M
	a = m.StepsLeft
	if k == f {
		g = f
		goto c
	}
	l = *(*float64)(unsafe.Add(b, uint32(c)+8))
	i = l
d:
	m.StepsLeft = a - 1
	n = Fn10845(m, i)
	b = m.M
	a = m.StepsLeft
	*(*float64)(unsafe.Add(b, uint32(l2))) = n
e:
	g = 1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	*(*int64)(unsafe.Add(b, uint32(l2))) = 9221120237041090560
	goto e
b:
	if uint64(d) < 18446743528248705024 {
		goto f
	}
	h = base.F64_convert_i32_s(base.I32_wrap_i64(d))
g:
	i = h
	goto d
f:
	h = base.F64_reinterpret_i64(d)
	goto g
}
func Fn1861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e := m.M
	var I, g, r, s, J, t, k, f, u, v, w, x, y int32
	var h, l int64
	var z, K, a, L, A, i, B, C, b, n, o, D, E, F, p, q float64
	var c, G, H, j float64
	I = m.G0
	g = I - 16
	m.G0 = g
	if l1 == 0 {
		goto c
	}
	r = l2 + 16
	h = *(*int64)(unsafe.Add(e, uint32(r)))
	if uint64(h) <= 18446743536838639615 {
		goto d
	}
	s = 0
	m.StepsLeft = d - 1
	J = Fn1672(m, l0, r, g+8)
	e = m.M
	d = m.StepsLeft
	if J == s {
		y = s
		goto e
	}
	K = *(*float64)(unsafe.Add(e, uint32(g)+8))
	a = K
f:
	l = base.I64_reinterpret_f64(a)
	t = base.I32_wrap_i64(l)
	k = base.I32_wrap_i64(int64(uint64(l) >> 32))
	if k <= 1048575 {
		goto g
	}
	i = a
	f = k
	u = 0
h:
	if 2146435072 <= f {
		goto i
	}
	if t == 0 {
		goto j
	}
b:
	v = 20
	w = f & 1048575
	x = w + 614244
	B = base.F64_convert_i32_s(f>>(uint(v)%32) + u + int32(uint32(x)>>(uint(v)%32)) - 1023)
	C = base.F64_mul(B, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(i)&4294967295|base.I64_extend_i32_u(x&1048576|w^1072693248)<<32), float64(-1))
	n = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, n)) & -4294967296)
	D = float64(0.4342944818781689)
	E = base.F64_mul(o, D)
	F = base.F64_add(C, E)
	p = base.F64_div(b, base.F64_add(b, float64(2)))
	q = base.F64_mul(p, p)
	c = base.F64_mul(q, q)
	G = base.F64_add(base.F64_sub(base.F64_sub(b, o), n), base.F64_mul(p, base.F64_add(n, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(q, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	H = base.F64_add(F, base.F64_add(base.F64_add(E, base.F64_sub(C, F)), base.F64_add(base.F64_mul(G, D), base.F64_add(base.F64_mul(B, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(G, o), float64(2.5082946711645275e-11))))))
k:
	j = H
a:
	*(*float64)(unsafe.Add(e, uint32(l2))) = j
l:
	y = 1
e:
	m.G0 = g + 16
	m.StepsLeft = d
	return y
c:
	*(*int64)(unsafe.Add(e, uint32(l2))) = 9221120237041090560
	goto l
d:
	if uint64(h) < 18446743528248705024 {
		goto m
	}
	z = base.F64_convert_i32_s(base.I32_wrap_i64(h))
n:
	a = z
	goto f
m:
	z = base.F64_reinterpret_i64(h)
	goto n
g:
	if k&2147483647|t == 0 {
		goto o
	}
	if l < 0 {
		goto p
	}
	A = base.F64_mul(a, float64(1.8014398509481984e+16))
	i = A
	f = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(A)) >> 32))
	u = -54
	goto h
o:
	L = *(*float64)(unsafe.Add(e, _consts[62]))
	j = base.F64_div(float64(-1.8014398509481984e+16), L)
	goto a
p:
	j = base.F64_div(base.F64_sub(a, a), float64(0))
	goto a
i:
	j = base.F64_add(i, i)
	goto a
j:
	if f == 1072693248 {
		H = float64(0)
		goto k
	}
	goto b
	goto b
}
func Fn1862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e := m.M
	var H, g, r, s, I, t, k, f, u, v, w, x, y int32
	var h, l int64
	var z, J, a, K, A, i, b, n, o, B, C, D, E, p, q, c float64
	var F, G, j float64
	H = m.G0
	g = H - 16
	m.G0 = g
	if l1 == 0 {
		goto c
	}
	r = l2 + 16
	h = *(*int64)(unsafe.Add(e, uint32(r)))
	if uint64(h) <= 18446743536838639615 {
		goto d
	}
	s = 0
	m.StepsLeft = d - 1
	I = Fn1672(m, l0, r, g+8)
	e = m.M
	d = m.StepsLeft
	if I == s {
		y = s
		goto e
	}
	J = *(*float64)(unsafe.Add(e, uint32(g)+8))
	a = J
f:
	l = base.I64_reinterpret_f64(a)
	t = base.I32_wrap_i64(l)
	k = base.I32_wrap_i64(int64(uint64(l) >> 32))
	if k <= 1048575 {
		goto g
	}
	i = a
	f = k
	u = 0
h:
	if 2146435072 <= f {
		goto i
	}
	if t == 0 {
		goto j
	}
b:
	v = f & 1048575
	w = v + 614244
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(i)&4294967295|base.I64_extend_i32_u(w&1048576|v^1072693248)<<32), float64(-1))
	n = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, n)) & -4294967296)
	B = float64(1.4426950407214463)
	C = base.F64_mul(o, B)
	x = 20
	D = base.F64_convert_i32_s(f>>(uint(x)%32) + u + int32(uint32(w)>>(uint(x)%32)) - 1023)
	E = base.F64_add(C, D)
	p = base.F64_div(b, base.F64_add(b, float64(2)))
	q = base.F64_mul(p, p)
	c = base.F64_mul(q, q)
	F = base.F64_add(base.F64_sub(base.F64_sub(b, o), n), base.F64_mul(p, base.F64_add(n, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(q, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	G = base.F64_add(E, base.F64_add(base.F64_add(C, base.F64_sub(D, E)), base.F64_add(base.F64_mul(F, B), base.F64_mul(base.F64_add(F, o), float64(1.6751713164886512e-10)))))
k:
	j = G
a:
	*(*float64)(unsafe.Add(e, uint32(l2))) = j
l:
	y = 1
e:
	m.G0 = g + 16
	m.StepsLeft = d
	return y
c:
	*(*int64)(unsafe.Add(e, uint32(l2))) = 9221120237041090560
	goto l
d:
	if uint64(h) < 18446743528248705024 {
		goto m
	}
	z = base.F64_convert_i32_s(base.I32_wrap_i64(h))
n:
	a = z
	goto f
m:
	z = base.F64_reinterpret_i64(h)
	goto n
g:
	if k&2147483647|t == 0 {
		goto o
	}
	if l < 0 {
		goto p
	}
	A = base.F64_mul(a, float64(1.8014398509481984e+16))
	i = A
	f = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(A)) >> 32))
	u = -54
	goto h
o:
	K = *(*float64)(unsafe.Add(e, _consts[63]))
	j = base.F64_div(float64(-1.8014398509481984e+16), K)
	goto a
p:
	j = base.F64_div(base.F64_sub(a, a), float64(0))
	goto a
i:
	j = base.F64_add(i, i)
	goto a
j:
	if f == 1072693248 {
		G = float64(0)
		goto k
	}
	goto b
	goto b
}
func Fn1863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	g := m.M
	var T, l, x, y, U, h, s, z, A, t, B, i, C, D, e, u int32
	var E int32
	var n, o, v, F int64
	var G, V, a, w, W, H, I, p, J, q, c, K, L, N, O, j float64
	var k, P, r, d, Q, R, S, b float64
	T = m.G0
	l = T - 16
	m.G0 = l
	if l1 == 0 {
		goto f
	}
	x = l2 + 16
	n = *(*int64)(unsafe.Add(g, uint32(x)))
	if uint64(n) <= 18446743536838639615 {
		goto g
	}
	y = 0
	m.StepsLeft = f - 1
	U = Fn1672(m, l0, x, l+8)
	g = m.M
	f = m.StepsLeft
	if U == y {
		E = y
		goto h
	}
	V = *(*float64)(unsafe.Add(g, uint32(l)+8))
	a = V
i:
	w = float64(0)
	o = base.I64_reinterpret_f64(a)
	h = base.I32_wrap_i64(int64(uint64(o) >> 32))
	if h <= 1071284857 {
		goto j
	}
	if uint64(o) < 9218868437227405312 {
		goto k
	}
	b = base.F64_add(a, a)
a:
	*(*float64)(unsafe.Add(g, uint32(l2))) = b
l:
	E = 1
h:
	m.G0 = l + 16
	m.StepsLeft = f
	return E
f:
	*(*int64)(unsafe.Add(g, uint32(l2))) = 9221120237041090560
	goto l
g:
	if uint64(n) < 18446743528248705024 {
		goto m
	}
	G = base.F64_convert_i32_s(base.I32_wrap_i64(n))
n:
	a = G
	goto i
m:
	G = base.F64_reinterpret_i64(n)
	goto n
b:
	b = S
	goto a
c:
	r = base.F64_div(j, base.F64_add(j, float64(2)))
	d = base.F64_mul(r, r)
	Q = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.15313837699209373))), float64(0.1818357216161805))), float64(0.22222198432149784))), float64(0.2857142874366239))), float64(0.3999999999940942))), float64(0.6666666666666735)))
	if u == 0 {
		goto o
	}
	R = base.F64_convert_i32_s(u)
	S = base.F64_sub(base.F64_mul(R, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(k, base.F64_add(base.F64_add(P, base.F64_mul(R, float64(1.9082149292705877e-10))), base.F64_mul(r, base.F64_add(k, Q)))), j))
	goto b
d:
	i = B & 1048575
	if uint32(i) <= 434333 {
		goto p
	}
	C = int32(uint32(1048576-i) >> 2)
	D = i | 1071644672
	e = t - 1022
q:
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(D)<<32|F&4294967295), float64(-1))
	K = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	if C != 0 {
		j = c
		u = e
		k = K
		P = q
		goto c
	}
	if base.F64_eq(c, float64(0)) != 0 {
		goto r
	}
	N = base.F64_mul(K, base.F64_add(base.F64_mul(c, float64(-0.6666666666666666)), float64(1)))
	if e == 0 {
		goto s
	}
	O = base.F64_convert_i32_s(e)
	b = base.F64_sub(base.F64_mul(O, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(N, base.F64_add(q, base.F64_mul(O, float64(1.9082149292705877e-10)))), c))
	goto a
t:
	t = int32(uint32(h) >> 20)
	B = h
	q = w
	F = o
	goto d
e:
	I = float64(1)
	p = base.F64_add(a, I)
	v = base.I64_reinterpret_f64(p)
	A = base.I32_wrap_i64(v >> 52)
	if 1023 < A {
		goto u
	}
	J = base.F64_sub(a, base.F64_add(p, float64(-1)))
v:
	t = A
	B = base.I32_wrap_i64(int64(uint64(v) >> 32))
	q = base.F64_div(J, p)
	F = v
	goto d
k:
	if 4845873199050653695 < uint64(o) {
		goto t
	}
	goto e
w:
	if 3218259651 < uint32(h-1) {
		goto e
	}
	j = a
	u = 0
	k = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	P = w
	goto c
j:
	s = h & 2147483647
	if 1072693248 <= uint32(s) {
		goto x
	}
	if 1042284543 < uint32(s) {
		goto w
	}
	z = 0
	if base.B2i32(base.F64_gt(base.F64_add(a, float64(1.8014398509481984e+16)), float64(0)) == z)|base.B2i32(1016070144 <= uint32(s)) == z {
		goto y
	}
	b = base.F64_add(a, base.F64_mul(base.F64_mul(a, a), float64(-0.5)))
	goto a
x:
	if base.F64_eq(a, float64(-1)) == 0 {
		H = base.F64_sub(a, a)
		b = base.F64_div(H, H)
		goto a
	}
	W = *(*float64)(unsafe.Add(g, _consts[64]))
	b = base.F64_div(float64(-1.8014398509481984e+16), W)
	goto a
y:
	b = a
	goto a
u:
	J = base.F64_add(base.F64_sub(a, p), I)
	goto v
p:
	C = i
	D = i | 1072693248
	e = t - 1023
	goto q
r:
	if e == 0 {
		S = w
		goto b
	}
	L = base.F64_convert_i32_s(e)
	b = base.F64_add(base.F64_mul(L, float64(0.6931471803691238)), base.F64_add(q, base.F64_mul(L, float64(1.9082149292705877e-10))))
	goto a
s:
	b = base.F64_sub(c, N)
	goto a
o:
	b = base.F64_sub(j, base.F64_sub(k, base.F64_mul(r, base.F64_add(k, Q))))
	goto a
}
func Fn1864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	f := m.M
	var R, j, t, u, S, p, k, g, T, v, q, d, w, x int32
	var l, y int64
	var z, U, a, A, B, V, W, X, C, D, E, n, o, F, b, r float64
	var G, e, H, I, J, h, K, L, s, N, O, P, Q, c float64
	_ = T
	R = m.G0
	j = R - 16
	m.G0 = j
	if l1 == 0 {
		goto f
	}
	t = l2 + 16
	l = *(*int64)(unsafe.Add(f, uint32(t)))
	if uint64(l) <= 18446743536838639615 {
		goto g
	}
	u = 0
	m.StepsLeft = i - 1
	S = Fn1672(m, l0, t, j+8)
	f = m.M
	i = m.StepsLeft
	if S == u {
		x = u
		goto h
	}
	U = *(*float64)(unsafe.Add(f, uint32(j)+8))
	a = U
i:
	y = base.I64_reinterpret_f64(a)
	p = base.I32_wrap_i64(int64(uint64(y) >> 32))
	k = p & -2147483648
	g = p & 2147483647
	if 1078159482 <= uint32(g) {
		goto j
	}
	if 1071001155 <= uint32(g) {
		goto k
	}
	if 1016070143 < uint32(g) {
		goto l
	}
	X = *(*float64)(unsafe.Add(f, _consts[65]))
	C = base.F64_add(a, X)
	c = base.F64_sub(a, base.F64_sub(C, C))
a:
	*(*float64)(unsafe.Add(f, uint32(l2))) = c
m:
	x = 1
h:
	m.G0 = j + 16
	m.StepsLeft = i
	return x
f:
	*(*int64)(unsafe.Add(f, uint32(l2))) = 9221120237041090560
	goto m
g:
	if uint64(l) < 18446743528248705024 {
		goto n
	}
	z = base.F64_convert_i32_s(base.I32_wrap_i64(l))
o:
	a = z
	goto i
n:
	z = base.F64_reinterpret_i64(l)
	goto o
d:
	c = Q
	goto a
e:
	G = base.F64_mul(b, float64(0.5))
	e = base.F64_mul(b, G)
	H = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	I = base.F64_sub(float64(3), base.F64_mul(G, H))
	J = base.F64_mul(e, base.F64_div(base.F64_sub(H, I), base.F64_sub(float64(6), base.F64_mul(b, I))))
	if d == 0 {
		goto p
	}
	h = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(J, r)), r), e)
	switch d + 1 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	w = d << 20
	L = base.F64_reinterpret_i64(base.I64_extend_i32_u(w+1072693248) << 32)
	if uint32(d-57) <= 4294967237 {
		goto s
	}
	if uint32(d) <= 19 {
		goto t
	}
	O = base.F64_add(h, base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-w)<<32))
	P = float64(1)
u:
	Q = base.F64_mul(base.F64_add(base.F64_sub(b, O), P), L)
	goto d
b:
	F = base.F64_sub(o, n)
	b = F
	r = base.F64_sub(base.F64_sub(o, F), n)
	d = q
	goto e
c:
	if k != 0 {
		goto v
	}
	D = float64(0.5)
w:
	v = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), D))
	E = base.F64_convert_i32_s(v)
	n = base.F64_mul(E, float64(1.9082149292705877e-10))
	q = v
	o = base.F64_add(a, base.F64_mul(E, float64(-0.6931471803691238)))
	goto b
j:
	if uint32(g) < 1082535490 {
		goto x
	}
	if 2146435072 <= uint32(g) {
		goto y
	}
	if base.F64_gt(a, float64(709.782712893384)) != 0 {
		T = 25936976
		V = *(*float64)(unsafe.Add(f, _consts[65]))
		W = *(*float64)(unsafe.Add(f, _consts[65]))
		c = base.F64_mul(V, W)
		goto a
	}
x:
	if base.F64_lt(base.F64_add(a, float64(1e-300)), float64(0)) == 0 {
		goto c
	}
	if k != 0 {
		Q = float64(-1)
		goto d
	}
	goto c
y:
	if k != 0 {
		goto z
	}
	A = a
A:
	if base.I32_wrap_i64(y)|p&1048575 != 0 {
		goto B
	}
	B = A
C:
	c = B
	goto a
z:
	A = float64(-1)
	goto A
B:
	B = base.F64_add(a, a)
	goto C
k:
	if 1072734897 < uint32(g) {
		goto c
	}
	if k != 0 {
		n = float64(-1.9082149292705877e-10)
		q = -1
		o = base.F64_add(a, float64(0.6931471803691238))
		goto b
	}
	n = float64(1.9082149292705877e-10)
	q = 1
	o = base.F64_add(a, float64(-0.6931471803691238))
	goto b
l:
	b = a
	r = float64(0)
	d = 0
	goto e
v:
	D = float64(-0.5)
	goto w
p:
	c = base.F64_sub(b, base.F64_sub(base.F64_mul(b, J), e))
	goto a
r:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto D
	}
	K = base.F64_sub(b, h)
	c = base.F64_add(base.F64_add(K, K), float64(1))
	goto a
q:
	c = base.F64_add(base.F64_mul(base.F64_sub(b, h), float64(0.5)), float64(-0.5))
	goto a
D:
	c = base.F64_mul(base.F64_sub(h, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
s:
	s = base.F64_add(base.F64_sub(b, h), float64(1))
	if d == 1024 {
		goto E
	}
	N = base.F64_mul(s, L)
F:
	c = base.F64_add(N, float64(-1))
	goto a
E:
	N = base.F64_mul(base.F64_add(s, s), float64(8.98846567431158e+307))
	goto F
t:
	O = h
	P = base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-int32(base.Ui32(int32(2097152))>>(uint(d)%32))) << 32)
	goto u
}
func Fn1865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, f, k, l, t, d, n int32
	var g, o int64
	var p, u, c, h, i, q, r, v, w, j, e float64
	s = m.G0
	f = s - 16
	m.G0 = f
	if l1 == 0 {
		goto c
	}
	k = l2 + 16
	g = *(*int64)(unsafe.Add(b, uint32(k)))
	if uint64(g) <= 18446743536838639615 {
		goto d
	}
	l = 0
	m.StepsLeft = a - 1
	t = Fn1672(m, l0, k, f+8)
	b = m.M
	a = m.StepsLeft
	if t == l {
		n = l
		goto e
	}
	u = *(*float64)(unsafe.Add(b, uint32(f)+8))
	c = u
f:
	d = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 2146435072 <= uint32(d) {
		goto g
	}
	if uint32(d) <= 1071001154 {
		goto h
	}
	if uint32(d) <= 1077280767 {
		goto i
	}
	if uint32(d) <= 1082535489 {
		goto j
	}
	if 1082536910 < uint32(d) {
		j = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn10832(m, base.F64_add(base.F64_abs(c), float64(-1246.9717778273416)))
	b = m.M
	a = m.StepsLeft
	o = base.I64_reinterpret_f64(w)
	j = base.F64_mul(base.F64_reinterpret_i64(o&4503599627370495|9214364837600034816), base.F64_reinterpret_i64(o&-4503599627370496+3490289711212134400))
b:
	e = j
a:
	*(*float64)(unsafe.Add(b, uint32(l2))) = e
k:
	n = 1
e:
	m.G0 = f + 16
	m.StepsLeft = a
	return n
c:
	*(*int64)(unsafe.Add(b, uint32(l2))) = 9221120237041090560
	goto k
d:
	if uint64(g) < 18446743528248705024 {
		goto l
	}
	p = base.F64_convert_i32_s(base.I32_wrap_i64(g))
m:
	c = p
	goto f
l:
	p = base.F64_reinterpret_i64(g)
	goto m
g:
	e = base.F64_mul(c, c)
	goto a
h:
	m.StepsLeft = a - 1
	h = Fn10842(m, base.F64_abs(c))
	b = m.M
	a = m.StepsLeft
	i = base.F64_add(h, float64(1))
	if uint32(d) < 1015021568 {
		j = i
		goto b
	}
	e = base.F64_add(base.F64_div(base.F64_mul(h, h), base.F64_add(i, i)), float64(1))
	goto a
i:
	m.StepsLeft = a - 1
	q = Fn10832(m, base.F64_abs(c))
	b = m.M
	a = m.StepsLeft
	r = float64(0.5)
	e = base.F64_add(base.F64_mul(q, r), base.F64_div(r, q))
	goto a
j:
	m.StepsLeft = a - 1
	v = Fn10832(m, base.F64_abs(c))
	b = m.M
	a = m.StepsLeft
	e = base.F64_mul(v, float64(0.5))
	goto a
}
func Fn1866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var q, h, j, k, r, e, l int32
	var i, n int64
	var o, s, b, g, c, t, u, p, f float64
	q = m.G0
	h = q - 16
	m.G0 = h
	if l1 == 0 {
		goto b
	}
	j = l2 + 16
	i = *(*int64)(unsafe.Add(d, uint32(j)))
	if uint64(i) <= 18446743536838639615 {
		goto c
	}
	k = 0
	m.StepsLeft = a - 1
	r = Fn1672(m, l0, j, h+8)
	d = m.M
	a = m.StepsLeft
	if r == k {
		l = k
		goto d
	}
	s = *(*float64)(unsafe.Add(d, uint32(h)+8))
	b = s
e:
	e = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 2146435072 <= uint32(e) {
		goto f
	}
	g = base.F64_copysign(float64(0.5), b)
	if uint32(e) <= 1077280767 {
		goto g
	}
	if uint32(e) <= 1082535489 {
		goto h
	}
	if uint32(e) <= 1082536910 {
		goto i
	}
	p = base.F64_mul(b, float64(1e+307))
j:
	f = p
a:
	*(*float64)(unsafe.Add(d, uint32(l2))) = f
k:
	l = 1
d:
	m.G0 = h + 16
	m.StepsLeft = a
	return l
b:
	*(*int64)(unsafe.Add(d, uint32(l2))) = 9221120237041090560
	goto k
c:
	if uint64(i) < 18446743528248705024 {
		goto l
	}
	o = base.F64_convert_i32_s(base.I32_wrap_i64(i))
m:
	b = o
	goto e
l:
	o = base.F64_reinterpret_i64(i)
	goto m
f:
	f = base.F64_add(b, b)
	goto a
g:
	if base.B2i32(uint32(e) < 1043333120)&base.F64_gt(base.F64_add(b, float64(1e+307)), float64(1)) != 0 {
		p = b
		goto j
	}
	m.StepsLeft = a - 1
	c = Fn10842(m, base.F64_abs(b))
	d = m.M
	a = m.StepsLeft
	if !(uint32(e) <= 1072693247) {
		f = base.F64_mul(g, base.F64_add(c, base.F64_div(c, base.F64_add(c, float64(1)))))
		goto a
	}
	f = base.F64_mul(g, base.F64_sub(base.F64_add(c, c), base.F64_div(base.F64_mul(c, c), base.F64_add(c, float64(1)))))
	goto a
h:
	m.StepsLeft = a - 1
	t = Fn10832(m, base.F64_abs(b))
	d = m.M
	a = m.StepsLeft
	f = base.F64_mul(g, t)
	goto a
i:
	m.StepsLeft = a - 1
	u = Fn10832(m, base.F64_add(base.F64_abs(b), float64(-1246.9717778273416)))
	d = m.M
	a = m.StepsLeft
	n = base.I64_reinterpret_f64(u)
	f = base.F64_mul(base.F64_add(g, g), base.F64_mul(base.F64_reinterpret_i64(n&4503599627370495|9214364837600034816), base.F64_reinterpret_i64(n&-4503599627370496+3490289711212134400)))
	goto a
}
func Fn1869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var u, d, i, j, v, k, e, l int32
	var f int64
	var n, w, a, x, h, o, y, p, q, z, g, r, s, t float64
	u = m.G0
	d = u - 16
	m.G0 = d
	if l1 == 0 {
		goto b
	}
	i = l2 + 16
	f = *(*int64)(unsafe.Add(c, uint32(i)))
	if uint64(f) <= 18446743536838639615 {
		goto c
	}
	j = 0
	m.StepsLeft = b - 1
	v = Fn1672(m, l0, i, d+8)
	c = m.M
	b = m.StepsLeft
	if v == j {
		l = j
		goto d
	}
	w = *(*float64)(unsafe.Add(c, uint32(d)+8))
	a = w
e:
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a)) >> 32))
	e = k & 2147483647
	if 2146435072 <= uint32(e) {
		goto f
	}
	if base.B2i32(uint32(e) < 1043333120)&base.F64_gt(base.F64_add(a, float64(1e+300)), float64(1)) != 0 {
		goto g
	}
	if 1102053377 <= uint32(e) {
		goto h
	}
	if 1073741825 <= uint32(e) {
		goto i
	}
	p = base.F64_mul(a, a)
	q = float64(1)
	m.StepsLeft = b - 1
	z = Fn10843(m, base.F64_add(base.F64_abs(a), base.F64_div(p, base.F64_add(base.F64_sqrt(base.F64_add(p, q)), q))))
	c = m.M
	b = m.StepsLeft
	g = z
a:
	if 0 < k {
		goto j
	}
	r = base.F64_neg(g)
k:
	s = r
l:
	t = s
m:
	*(*float64)(unsafe.Add(c, uint32(l2))) = t
n:
	l = 1
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
b:
	*(*int64)(unsafe.Add(c, uint32(l2))) = 9221120237041090560
	goto n
c:
	if uint64(f) < 18446743528248705024 {
		goto o
	}
	n = base.F64_convert_i32_s(base.I32_wrap_i64(f))
p:
	a = n
	goto e
o:
	n = base.F64_reinterpret_i64(f)
	goto p
f:
	t = base.F64_add(a, a)
	goto m
g:
	s = a
	goto l
h:
	m.StepsLeft = b - 1
	x = Fn10834(m, base.F64_abs(a))
	c = m.M
	b = m.StepsLeft
	g = base.F64_add(x, float64(0.6931471805599453))
	goto a
i:
	h = base.F64_abs(a)
	o = float64(1)
	m.StepsLeft = b - 1
	y = Fn10834(m, base.F64_add(base.F64_add(h, h), base.F64_div(o, base.F64_add(h, base.F64_sqrt(base.F64_add(base.F64_mul(a, a), o))))))
	c = m.M
	b = m.StepsLeft
	g = y
	goto a
j:
	r = g
	goto k
}
func Fn1878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, e, f, g int32
	var h, i, d int64
	j = m.G0
	c = j - 16
	m.G0 = c
	h = -523986010112
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i&-4294967296 != -498216206336 {
		d = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 25520392 {
		d = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	e = 0
	m.StepsLeft = b - 1
	f = Fn6707(m, l0, 8512684, 18, c+8)
	a = m.M
	b = m.StepsLeft
	if f == e {
		g = e
		goto b
	}
	d = base.I64_extend_i32_u(f) | -489626271744
a:
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
	g = 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
}
func Fn1919(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, d, h, i, j, f, k, l, n, o, p, q, e int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1304)))
	if h != 0 {
		e = l1
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
		if i == 4 {
			e = l1
		} else {
			j = 1
			*(*uint8)(unsafe.Add(a, uint32(d)+1304)) = uint8(j)
			f = 12
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
			l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			m.StepsLeft = c - 1
			Fn5501(m, l, l0, b+f)
			a = m.M
			c = m.StepsLeft
			n = *(*int32)(unsafe.Add(a, uint32(b)+12))
			o = *(*int32)(unsafe.Add(a, uint32(b)+4))
			p = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(o))) = p
			q = 0
			*(*uint8)(unsafe.Add(a, uint32(d)+1304)) = uint8(q)
			e = n
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, g, h, i, j, k, l, n, o, p, q, r, s, f int32
	_, _, _, _ = i, l, p, s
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
			h = *(*int32)(unsafe.Add(b, uint32(g)+24))
			m.StepsLeft = a - 1
			i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 8538819)
			b = m.M
			a = m.StepsLeft
			j = *(*int32)(unsafe.Add(b, uint32(l1)))
			k = *(*int32)(unsafe.Add(b, uint32(j)+12))
			m.StepsLeft = a - 1
			l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, 8537701)
			b = m.M
			a = m.StepsLeft
			n = *(*int32)(unsafe.Add(b, uint32(l1)))
			o = *(*int32)(unsafe.Add(b, uint32(n)+24))
			m.StepsLeft = a - 1
			p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, 8538873)
			b = m.M
			a = m.StepsLeft
			q = *(*int32)(unsafe.Add(b, uint32(l1)))
			r = *(*int32)(unsafe.Add(b, uint32(q)+24))
			m.StepsLeft = a - 1
			s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8538923)
			b = m.M
			a = m.StepsLeft
			f = c + 28
			if f != e+d*28 {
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
func Fn1956(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f int64
	var d, g, k, e, l, h, n, o, p, i, j, q, c int32
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	if f&-4294967296 != -498216206336 {
		c = 0
		goto a
	}
	d = base.I32_wrap_i64(f)
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(e == 25515568)|base.B2i32(e == 25515592) != 0 {
		c = 1
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if l&48 == 0 {
		goto b
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j == i {
		c = i
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c = base.B2i32(q != 0)
a:
	m.StepsLeft = b
	return c
b:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+132))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, h, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return p
}
func Fn1968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, y, z, i, l, N, o, O, P, Q, R, S, T, U, V int32
	var W, X, c, A, f, B, Y, Z, C, p, q, r, D, aa, ab, ac int32
	var ad, ae, j, E, F, k, n, af, s, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, d, G, g, H, aq, ar, I, t, u, v, J, as, at int32
	var au, av, aw int32
	var ax, ay, K, w, L, x int64
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(e+52))))
	if ax<<32 == -523986010112 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 674, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
j:
	h = 4
	if l1 != 0 {
		goto k
	}
	y = 8637704
l:
	z = e + 48
	K = *(*int64)(unsafe.Add(a, uint32(z)))
	if uint64(K) < 18446743571198377984 {
		goto c
	}
	i = base.I32_wrap_i64(K)
	l = i & -1048576
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)+32))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if O == 0 {
		goto c
	}
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(P)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if Q == 1 {
		goto m
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	Fn3508(m, V, i, X)
	a = m.M
	b = m.StepsLeft
c:
	w = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(z))) = w
	if uint64(w) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if c == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if A != e {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(h) < uint32(f) {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+196))
	C = Z + f
	if uint32(C) < uint32(h) {
		goto e
	}
	p = 5
	q = C
p:
	if uint32(h) < uint32(f) {
		goto q
	}
	r = f
r:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = r
	if uint32(p) < uint32(q) {
		goto s
	}
	D = p
t:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = D - r
u:
	j = 5
	if uint32(l1) <= 1 {
		goto v
	}
	E = l2 + 24
w:
	F = e + 56
	L = *(*int64)(unsafe.Add(a, uint32(F)))
	if uint64(L) < 18446743571198377984 {
		goto d
	}
	k = base.I32_wrap_i64(L)
	n = k & -1048576
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if af != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if ag == 0 {
		goto d
	}
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(ah)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ai == 1 {
		goto x
	}
y:
	an = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	Fn3508(m, an, k, ap)
	a = m.M
	b = m.StepsLeft
d:
	x = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(F))) = x
	if uint64(x) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&-1048576)))
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if G != e {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(j) < uint32(g) {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+196))
	I = ar + g
	if uint32(I) < uint32(j) {
		goto f
	}
	t = 6
	u = I
A:
	if uint32(j) < uint32(g) {
		goto B
	}
	v = g
C:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = v
	if uint32(t) < uint32(u) {
		goto D
	}
	J = t
E:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = J - v
F:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	m.StepsLeft = b
	return 1
h:
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(e+60))))
	if ay<<32 == -523986010112 {
		goto j
	}
	goto i
k:
	y = l2 + 16
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T+172)))
	if S != U {
		goto c
	}
	goto n
G:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto u
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aa != 1 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if ab != 0 {
		goto a
	}
	if A != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(ad) < uint32(ae) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	B = 5
	if uint32(B) < uint32(f) {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+196))
	p = B
	q = Y + f
	goto p
q:
	r = h
	goto r
s:
	D = q
	goto t
H:
	m.StepsLeft = b - 1
	ac = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto G
	}
	goto I
v:
	E = 8637704
	goto w
x:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+68))
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al+172)))
	if ak != am {
		goto d
	}
	goto y
J:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto F
f:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if as != 1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if at != 0 {
		goto b
	}
	if G != 0 {
		goto K
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = e
	av = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(av) < uint32(aw) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto b
z:
	H = 6
	if uint32(H) < uint32(g) {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+196))
	t = H
	u = aq + g
	goto A
B:
	v = j
	goto C
D:
	J = u
	goto E
K:
	m.StepsLeft = b - 1
	au = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto J
	}
	goto g
	goto g
}
func Fn1980(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var J, e, K, L, N, b, l, O, x, y, P, Q, z, R, S, T int32
	var U, V, W, X, Y, h, n, Z, f, aa, ab, g, ac, o, A, ad int32
	var p, ae, q, B, af, r, C, D, ag, ah, s, ai, aj, ak, c, t int32
	var u, al, E, F, am, an, G, ao, ap, aq, ar, as, at, au, i, H int32
	var av, aw, I int32
	var j, ax, v, ay, k, az, w, aA int64
	_, _ = O, R
	J = m.G0
	e = J - 16
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if K <= 1 {
		L = 8637704
		N = m.G0
		b = N - 96
		m.G0 = b
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = *(*int64)(unsafe.Add(a, uint32(l+16)))
		if base.I32_wrap_i64(j)&1 != 0 {
		} else {
			if base.B2i32(j&8 == 0) == 0 {
				if j&16 != 0 {
				} else {
					*(*int64)(unsafe.Add(a, uint32(l+16))) = j&4294967278 | -541165879280
					m.StepsLeft = d - 1
					O = Fn1950(m, l0, l1, L, 2, 25355320)
					a = m.M
					d = m.StepsLeft
				}
			} else {
				x = 32
				ax = *(*int64)(unsafe.Add(a, uint32(l+x)))
				y = l0 + 52
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
				P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
				v = -523986010112
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
				*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
				Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
				*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
				*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
				*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362028
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
				z = 0
				*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(z)
				*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
				*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
				ay = *(*int64)(unsafe.Add(a, _consts[66]))
				*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
				m.StepsLeft = d - 1
				R = Fn5157(m, l0, b+x, 8637704, b+40, b+16, z)
				a = m.M
				d = m.StepsLeft
				S = *(*int32)(unsafe.Add(a, uint32(b)+60))
				T = *(*int32)(unsafe.Add(a, uint32(b)+64))
				*(*int32)(unsafe.Add(a, uint32(S))) = T
				U = *(*int32)(unsafe.Add(a, uint32(b)+8))
				V = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(U))) = V
				W = *(*int32)(unsafe.Add(a, uint32(b)+24))
				X = *(*int32)(unsafe.Add(a, uint32(b)+28))
				*(*int32)(unsafe.Add(a, uint32(W))) = X
			}
		}
		m.G0 = b + 96
		I = 0
	} else {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = -523986010112
		*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
		h = 0
		n = e + 8
		Z = m.G0
		f = Z - 16
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
		m.StepsLeft = d - 1
		ab = Fn6741(m, l0, n)
		a = m.M
		d = m.StepsLeft
		if ab == h {
			s = h
		} else {
			g = l0 + 1128
			ac = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
			if g == ac {
				*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
				o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = o + 3816
				A = *(*int32)(unsafe.Add(a, uint32(o)+3820))
				*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = A
				*(*int32)(unsafe.Add(a, uint32(A))) = g
				*(*int32)(unsafe.Add(a, uint32(o)+3820)) = g
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
			ad = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
			p = l0 + 1104
			ae = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
			if p == ae {
				*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
				q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = q + 3936
				B = *(*int32)(unsafe.Add(a, uint32(q)+3940))
				*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = B
				*(*int32)(unsafe.Add(a, uint32(B))) = p
				*(*int32)(unsafe.Add(a, uint32(q)+3940)) = p
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
			af = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
			if g == af {
				*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
				r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = r + 3816
				C = *(*int32)(unsafe.Add(a, uint32(r)+3820))
				*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = C
				*(*int32)(unsafe.Add(a, uint32(C))) = g
				*(*int32)(unsafe.Add(a, uint32(r)+3820)) = g
			} else {
			}
			D = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = D
			ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
			if ag == D {
				s = 1
			} else {
				m.StepsLeft = d - 1
				ah = Fn5615(m, l0)
				a = m.M
				d = m.StepsLeft
				s = ah
			}
		}
		ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
		aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(ai))) = aj
		m.G0 = f + 16
		if s != 0 {
			ak = m.G0
			c = ak - 96
			m.G0 = c
			t = 1
			u = *(*int32)(unsafe.Add(a, uint32(l1)))
			k = *(*int64)(unsafe.Add(a, uint32(u+16)))
			if base.I32_wrap_i64(k)&t != 0 {
				i = t
			} else {
				if base.B2i32(k&8 == 0) == 0 {
					if k&16 != 0 {
						i = t
					} else {
						*(*int64)(unsafe.Add(a, uint32(u+16))) = k&4294967278 | -541165879280
						m.StepsLeft = d - 1
						al = Fn1950(m, l0, l1, n, 2, 25355320)
						a = m.M
						d = m.StepsLeft
						i = al
					}
				} else {
					E = 32
					az = *(*int64)(unsafe.Add(a, uint32(u+E)))
					F = l0 + 52
					*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
					*(*int64)(unsafe.Add(a, uint32(c)+32)) = az
					am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
					*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
					w = -523986010112
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
					*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
					an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
					*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 60
					*(*int64)(unsafe.Add(a, uint32(c)+80)) = w
					*(*int64)(unsafe.Add(a, uint32(c)+72)) = w
					*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25362028
					*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0 + 56
					G = 0
					*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(G)
					*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
					*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 88
					*(*int32)(unsafe.Add(a, uint32(c)+64)) = an
					aA = *(*int64)(unsafe.Add(a, uint32(n)))
					*(*int64)(unsafe.Add(a, uint32(c)+88)) = aA
					m.StepsLeft = d - 1
					ao = Fn5157(m, l0, c+E, 8637704, c+40, c+16, G)
					a = m.M
					d = m.StepsLeft
					ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
					aq = *(*int32)(unsafe.Add(a, uint32(c)+64))
					*(*int32)(unsafe.Add(a, uint32(ap))) = aq
					ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
					as = *(*int32)(unsafe.Add(a, uint32(c)+12))
					*(*int32)(unsafe.Add(a, uint32(ar))) = as
					at = *(*int32)(unsafe.Add(a, uint32(c)+24))
					au = *(*int32)(unsafe.Add(a, uint32(c)+28))
					*(*int32)(unsafe.Add(a, uint32(at))) = au
					i = ao
				}
			}
			m.G0 = c + 96
			H = i
		} else {
			H = h
		}
		av = *(*int32)(unsafe.Add(a, uint32(e)))
		aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(av))) = aw
		I = H
	}
	m.G0 = e + 16
	m.StepsLeft = d
	return I
}
func Fn2052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, f, g, h, i, j int32
	var k, e, l int64
	_ = h
	d = m.G0
	b = d + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = c - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	k = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if j == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == l {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
		}
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, e, l, n, f, g, o, p, d, h, q, r, i, j, s int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e&16384 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = 31
	m.StepsLeft = b - 1
	o = Fn5878(m, l0, l1, e|16384, n, int32(uint32(f)>>6)&(f<<27>>(uint(g)%32))&g)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h&16384 == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+8))
		i = *(*int32)(unsafe.Add(a, uint32(d)+4))
		j = 31
		m.StepsLeft = b - 1
		s = Fn5878(m, l0, l2, h|16384, r, int32(uint32(i)>>6)&(i<<27>>(uint(j)%32))&j)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return s
	}
	m.StepsLeft = b
	return 1
}
func Fn2118(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, b, u, v, w, x, y, h, z, f, A, d, g, B, C, D int32
	var E, F, i, e, j, G, H, k, l, n, I, o, J, K, L, p int32
	var q, r, s, N, O int32
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	x = *(*int32)(unsafe.Add(a, uint32(w+56)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	f = b + 4
	A = m.G0
	d = A - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if g == h {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	D = *(*int32)(unsafe.Add(a, uint32(C+56)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if g != E {
		goto a
	}
	m.StepsLeft = c - 1
	F = Fn5435(m, l0, f)
	a = m.M
	c = m.StepsLeft
	s = F
b:
	m.G0 = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	m.G0 = b + 32
	m.StepsLeft = c
	return s
c:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 45 {
		goto d
	}
	e = i
e:
	if base.B2i32(28 <= uint32(e))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(e)%32))&1 == 0) != 0 {
		goto c
	}
	j = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[67])))
	m.StepsLeft = c - 1
	k = Fn5881(m, l0, 25377512, G, g, H, j)
	a = m.M
	c = m.StepsLeft
	l = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	if k != 0 {
		goto f
	}
	p = j
	q = n
	r = l
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	s = p
	goto b
d:
	e = 2
	goto e
f:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	m.StepsLeft = c - 1
	J = Fn1633(m, l0, e, base.B2i32(I != o), d+12, o)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = J
	q = L
	r = K
	goto g
}
func Fn2191(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, k, o, p, l, e, n, q, d, r int32
	var s int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = l1 - f
	h = 9
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(g+h) < uint32(i*h) {
		c = f + g
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			s = *(*int64)(unsafe.Add(a, uint32(c+10)))
			*(*int64)(unsafe.Add(a, uint32(c+1))) = s
			j = 9
			k = c + j
			o = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(o)
			p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			if uint32(c+18) < uint32(p+l*j) {
				c = k
				continue
			}
			break
			break
		}
		e = l
	} else {
		e = i
	}
	if e == 0 {
		n = 0
		q = m.G0
		d = q - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(d))) = n
		m.StepsLeft = b - 1
		r = Fn10873(m, 8584077, d)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[42])) = r
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e - 1
		m.StepsLeft = b
		return
	}
}
func Fn2236(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, z, j, k, e, p, f, A, g, B, d, C, q, h, r, s int32
	var l, n, t, u, i, o, D, E, F, G, H, v, I, J, w, x int32
	var K, L, y int32
	_ = A
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	if j < 0 {
		goto a
	}
	k = j
b:
	if uint32(k) < uint32(l1) {
		goto c
	}
	if j < 0 {
		goto d
	}
	H = l1 & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(H)
	v = b
e:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(v+l1))) = uint8(I)
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	if w < 0 {
		goto g
	}
	x = w
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	if L < 0 {
		goto i
	}
	y = b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	m.StepsLeft = c
	return 1
a:
	k = z
	goto b
c:
	e = l1 - k
	if e != 0 {
		goto k
	}
l:
	goto f
m:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	A = base.B2i32(f < 0)
	if f < 0 {
		goto n
	}
	g = 10
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f < 0 {
		goto p
	}
	d = f
q:
	if uint32(e) <= uint32(g-d) {
		goto r
	}
	h = e + d
	if 2147483639 <= uint32(h) {
		goto m
	}
	r = g << 1
	if uint32(r) < uint32(h) {
		goto s
	}
	s = r
t:
	if 1073741811 < uint32(g) {
		goto u
	}
	l = s&2147483640 + 8
v:
	m.StepsLeft = c - 1
	n = Fn909(m, l)
	a = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto w
	}
x:
	if f < 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l | -2147483648
	i = h
	o = n
A:
	if e != 0 {
		goto B
	}
C:
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	if D < 0 {
		goto D
	}
	E = i & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(E)
E:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(i+o))) = uint8(F)
	goto l
n:
	g = p&2147483647 - 1
	goto o
p:
	d = B
	goto q
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < 0 {
		goto F
	}
	q = b
G:
	i = e + d
	o = q
	goto A
F:
	q = C
	goto G
s:
	s = h
	goto t
u:
	l = 2147483640
	goto v
w:
	if f < 0 {
		goto H
	}
	u = b
I:
	base.MemoryCopy(m, n, u, d)
	goto x
H:
	u = t
	goto I
y:
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
	goto z
B:
	base.MemoryFill(m, d+o, int32(0), e)
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	goto E
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	v = G
	goto e
g:
	x = J
	goto h
i:
	y = K
	goto j
}
func Fn2274(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, d, i, j, k, e, f, l, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != 0 {
		goto a
	}
b:
	j = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	k = Fn9347(m, d, b+8, b+12)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < e {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	g = 0
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(g)
	goto c
a:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 1178881536 {
		goto d
	}
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if e == 7 {
		goto g
	}
	f = 4
h:
	g = f
	goto f
g:
	f = 2
	goto h
}
func Fn2338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, c, f, H, g, I, h, J, j, K, k, w, l, q, x int32
	var y, n, r, L, s, o, t, u, i, z, N, O, v, A, B, C int32
	var D, P, Q, E, F, G, R, p, S int32
	_ = L
	e = l0 + 176
	d = *(*int32)(unsafe.Add(a, uint32(e)+532))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d) < uint32(c) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10874(m, d, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if uint32(i) < uint32(z) {
		goto d
	}
	R = m.G0
	p = R - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	m.StepsLeft = b - 1
	S = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = S
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn10874(m, n, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn10874(m, j, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	Fn10874(m, h, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn10874(m, g, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(f+d<<2)))
	if uint32(H) <= uint32(l1) {
		goto i
	}
	k = 0
j:
	w = c - 2
	if uint32(w) <= uint32(k) {
		goto k
	}
	l = k
	q = w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = int32(uint32(q-l)>>(uint(x)%32)) + l
	n = y + x
	if uint32(c) <= uint32(n) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+n<<2)))
	L = base.B2i32(uint32(l1) < uint32(r))
	if uint32(l1) < uint32(r) {
		goto m
	}
	s = q
n:
	if uint32(l1) < uint32(r) {
		goto o
	}
	o = n
p:
	if uint32(o) < uint32(s) {
		l = o
		q = s
		goto l
	}
	t = o
q:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = t
	u = t
b:
	i = u
	goto a
i:
	g = d + 1
	if uint32(c) <= uint32(g) {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+g<<2)))
	if uint32(l1) < uint32(I) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = g
	h = d + 2
	if uint32(c) <= uint32(h) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(f+h<<2)))
	if uint32(l1) < uint32(J) {
		u = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = h
	j = d + 3
	if uint32(c) <= uint32(j) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(f+j<<2)))
	if uint32(l1) < uint32(K) {
		u = h
		goto b
	}
	k = j
	goto j
r:
	i = d
	goto a
k:
	t = k
	goto q
m:
	s = y
	goto n
o:
	o = l
	goto p
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	O = *(*int32)(unsafe.Add(a, uint32(N+i<<2)))
	v = l1 - O
	if i != 0 {
		goto s
	}
	if 3221225472 <= uint32(v-1073741823) {
		goto t
	}
	G = 1073741823
u:
	m.StepsLeft = b
	return G
s:
	A = 1073741823
	B = v + 1
	if uint32(A) <= uint32(B) {
		goto v
	}
	C = B
w:
	m.StepsLeft = b
	return C
v:
	C = A
	goto w
t:
	D = 1073741823
	P = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+52))
	E = Q + v
	if uint32(D) <= uint32(E) {
		goto x
	}
	F = E
y:
	G = F
	goto u
x:
	F = D
	goto y
}
func Fn2346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, i, j, k, g, d, l int32
	var e, n, h int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(f-8)))
	if e&-4294967296 != -485331304448 {
		n = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)+16)))
		h = n
	} else {
		h = e
	}
	c = base.I32_wrap_i64(h)
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if k == 1 {
		g = c
	} else {
		g = i
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d != 0 {
		m.StepsLeft = b - 1
		Fn3402(m, l0, d)
		a = m.M
		b = m.StepsLeft
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l-16))) = base.I64_extend_i32_u(d) | -489626271744
		m.StepsLeft = b
		return 1
	}
	*(*int64)(unsafe.Add(a, uint32(f-16))) = -523986010112
	m.StepsLeft = b
	return 1
}
func Fn2355(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, v, b, w, i, x, y, z, A, B, j, f, C, d, g, D int32
	var E, F, G, H, k, e, l, I, J, n, o, p, K, q, L, N int32
	var O, r, s, t, u, P, Q int32
	h = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(w)+72))
	z = *(*int32)(unsafe.Add(a, uint32(y+56)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	B = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	j = 16
	f = b + j
	C = m.G0
	d = C - j
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(b+i)))
	if g == h {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = *(*int32)(unsafe.Add(a, uint32(D)+72))
	F = *(*int32)(unsafe.Add(a, uint32(E+56)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if g != G {
		goto a
	}
	m.StepsLeft = c - 1
	H = Fn5435(m, l0, f)
	a = m.M
	c = m.StepsLeft
	u = H
b:
	m.G0 = d + 16
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	m.G0 = b + 32
	m.StepsLeft = c
	return u
c:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k == 45 {
		goto d
	}
	e = k
e:
	if base.B2i32(28 <= uint32(e))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(e)%32))&1 == 0) != 0 {
		goto c
	}
	l = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	J = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[67])))
	m.StepsLeft = c - 1
	n = Fn5881(m, l0, 25377512, I, g, J, l)
	a = m.M
	c = m.StepsLeft
	o = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	if n != 0 {
		goto f
	}
	r = l
	s = p
	t = o
g:
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	u = r
	goto b
d:
	e = 2
	goto e
f:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 0
	m.StepsLeft = c - 1
	L = Fn1633(m, l0, e, base.B2i32(K != q), d+12, q)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = L
	s = O
	t = N
	goto g
}
func Fn2374(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, e, d, f, g, h, i, n, o, p int32
	var q int64
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(k-8)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(q)
	e = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		g = d
	} else {
		g = 8637704
	}
	if uint32(f) <= 1 {
		h = 8637704
	} else {
		h = d + 8
	}
	i = 16
	m.StepsLeft = c - 1
	n = Fn2373(m, l0, b+e, g, h, d-i)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	m.G0 = b + i
	m.StepsLeft = c
	return n
}
func Fn2384(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, n, o, p int64
	var i, j, q, c, f, x, k, y, z, A, B, C, D, E, F, G int32
	var H, r, d, g, I, l, J, K, L, N, O, P, Q, R, S, T int32
	var s, t, u, U, V, W, v, w, X int32
	e = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if e&-4294967296 != -523986010112 {
		goto d
	}
e:
	p = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	if p&-4294967296 != -523986010112 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	h = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	i = base.I32_wrap_i64(e)
	if i&1 == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(i&-2)+8)) = h
i:
	j = base.I32_wrap_i64(h)
	if j&1 == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(j&-2))) = e
k:
	q = l1 + 16
	n = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(n) < 18446743571198377984 {
		goto a
	}
	c = base.I32_wrap_i64(n)
	f = c & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+32))
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if y == 0 {
		goto a
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(z)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if A == 1 {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	Fn3508(m, F, c, H)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(q))) = -523986010112
	r = l1 + 24
	o = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(o) < 18446743571198377984 {
		goto b
	}
	d = base.I32_wrap_i64(o)
	g = d & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+32))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if J == 0 {
		goto b
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(K)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if L == 1 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	Fn3508(m, R, d, T)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(r))) = -523986010112
	goto e
h:
	m.StepsLeft = b - 1
	Fn3449(m, i, h)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	m.StepsLeft = b - 1
	Fn3448(m, j, e)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+68))
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if C != E {
		goto a
	}
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+68))
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if O != Q {
		goto b
	}
	goto o
f:
	s = 0
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	u = *(*int32)(unsafe.Add(a, uint32(t&-1048576)+32))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if base.B2i32(base.I32_wrap_i64(p) == s)|base.B2i32(U == s) != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	v = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if w == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32, int32))(m, X, l1)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = -523986010112
	goto g
}
func Fn2391(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, d, k, l, e, f, g, n, o int32
	var p, q int64
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(i-8)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(p)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != 0 {
		e = k
	} else {
		e = 8637704
	}
	m.StepsLeft = c - 1
	f = Fn2389(m, l0, b+d, e)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = *(*int64)(unsafe.Add(a, uint32(g-8)))
		*(*int64)(unsafe.Add(a, uint32(g-16))) = q
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	m.G0 = b + 16
	m.StepsLeft = c
	return f
}
func Fn2646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, e, f, l, g, h, n, o, i, j, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if e != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn3324(m, l0+948, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	i = o
d:
	if l1 == i {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, l2, j, 1)
	a = m.M
	b = m.StepsLeft
	d = j
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = e - f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g = (l + f) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(h)
	i = h
	goto d
c:
	d = 0
	goto a
e:
	d = 1
	goto a
}
func Fn2658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, b, e, f, l, g, h, n, i, o, p, j, q int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = l0 - 948
	e = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if e != 0 {
		goto b
	}
	h = d + 15
	m.StepsLeft = c - 1
	n = Fn3324(m, l0, h, l2)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		goto a
	}
	i = h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o == l1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+756))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = p + j
	q = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = (q - j) & 3
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return
b:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = e - f
	l = *(*int32)(unsafe.Add(a, uint32(b)+752))
	g = (l + f) & 3
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = g
	i = b + g<<5 + 624
	goto c
}
func Fn2705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, i, j, k, d, l, n, e, f, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if h != 0 {
		*(*int32)(unsafe.Add(a, _consts[42])) = 8619937
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		c = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(l0))) = c + 20
		i = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
		j = *(*int32)(unsafe.Add(a, uint32(b)+4))
		k = *(*int32)(unsafe.Add(a, uint32(j)+80))
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		n = *(*int32)(unsafe.Add(a, uint32(l)+80))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
		e = *(*int32)(unsafe.Add(a, uint32(b)+20))
		f = *(*int32)(unsafe.Add(a, uint32(e)+36))
		g = 1
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = f + g
		*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		return
	}
}
func Fn2708(m *base.Module, l0 int32) {
	a := m.M
	var f, d, b, g, h, i, e, c, j, k, l, n, o, p int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if f != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if d != 0 {
			b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			g = *(*int32)(unsafe.Add(a, uint32(b)+700))
			h = *(*int32)(unsafe.Add(a, uint32(b)+704))
			*(*int32)(unsafe.Add(a, uint32(g+h<<2))) = d
			i = *(*int32)(unsafe.Add(a, uint32(b)+704))
			*(*int32)(unsafe.Add(a, uint32(b)+704)) = i + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
		} else {
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if e != 0 {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			j = *(*int32)(unsafe.Add(a, uint32(c)+140))
			k = *(*int32)(unsafe.Add(a, uint32(c)+144))
			*(*int32)(unsafe.Add(a, uint32(j+k<<2))) = e
			l = *(*int32)(unsafe.Add(a, uint32(c)+144))
			*(*int32)(unsafe.Add(a, uint32(c)+144)) = l + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		} else {
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(n))) = o
		p = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(p)
	} else {
	}
	return
}
func Fn2721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, g, k, l, n, o, c, p, q, h, r, s, d, t int32
	var u, v, f int32
	i = m.G0
	e = i - 32
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if k&1 == 0 {
		goto c
	}
d:
	if l1 != 536871040 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8482065
	h = 16
	r = 0
	s = m.G0
	d = s - h
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e + h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(r)
	m.StepsLeft = b - 1
	t = Fn2739(m, l0, d+4, 171, d+12)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if 3 <= uint32(u) {
		goto f
	}
	m.G0 = d + 16
	f = t
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b - 1
	v = Fn2679(m, l0, l1, l2, l3, 126)
	a = m.M
	b = m.StepsLeft
	f = v
	goto a
c:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g)+33)))
	if l&64 == 0 {
		goto b
	}
	goto d
e:
	if l1 != 536870925 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8432773
	n = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	m.StepsLeft = b - 1
	p = Fn2739(m, l0, c+4, 171, c+12)
	a = m.M
	b = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if !(3 <= uint32(q)) {
		m.G0 = c + 16
		f = p
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2736(m *base.Module, l0 int32) {
	a := m.M
	var d, b, f, g, h, e, c, i, j, k, l, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(a, uint32(b)+700))
		g = *(*int32)(unsafe.Add(a, uint32(b)+704))
		*(*int32)(unsafe.Add(a, uint32(f+g<<2))) = d
		h = *(*int32)(unsafe.Add(a, uint32(b)+704))
		*(*int32)(unsafe.Add(a, uint32(b)+704)) = h + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		i = *(*int32)(unsafe.Add(a, uint32(c)+140))
		j = *(*int32)(unsafe.Add(a, uint32(c)+144))
		*(*int32)(unsafe.Add(a, uint32(i+j<<2))) = e
		k = *(*int32)(unsafe.Add(a, uint32(c)+144))
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = k + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	return
}
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, e, k, l, n, o, p, q, f, g int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	d = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(c)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
		e = c + 4
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+12))
		m.StepsLeft = b - 1
		n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, l1)
		a = m.M
		b = m.StepsLeft
		if n != 0 {
			o = *(*int32)(unsafe.Add(a, uint32(l0)))
			p = *(*int32)(unsafe.Add(a, uint32(o)+8))
			m.StepsLeft = b - 1
			q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn6544(m, q, e, 0, l2, l3)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)+16))
		g = 0
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
		if f == g {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return d ^ 1
}
func Fn2766(m *base.Module, l0 int32) int32 {
	var b, d, c, e, a int32
	b = 1
	d = 28
	c = 255
	if base.B2i32(uint32((l0-d)&c) < uint32(d))|base.B2i32(uint32((l0-73)&c) < 6)|(base.B2i32(l0 == 17)|base.B2i32(uint32((l0-56)&c) < 16)) != 0 {
		a = b
		goto a
	}
	e = l0 - 72
	if 35 <= uint32(e&255) {
		goto c
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(e))%64)))&1|base.B2i32(uint32((l0-25)&255) < 3) != 0 {
		a = b
		goto a
	}
b:
	if 22 <= uint32(l0) {
		a = 0
		goto a
	}
	return int32(base.Ui32(int32(3934208))>>(uint(l0)%32)) & 1
a:
	return a
c:
	if uint32((l0-25)&255) < 3 {
		a = b
		goto a
	}
	goto b
	goto b
}
func Fn2778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, e, f, l, g, h, n, o, i, j, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if e != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn3341(m, l0+936, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	i = o
d:
	if l1 == i {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, l2, j, 1)
	a = m.M
	b = m.StepsLeft
	d = j
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = e - f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g = (l + f) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(h)
	i = h
	goto d
c:
	d = 0
	goto a
e:
	d = 1
	goto a
}
func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, b, e, f, l, g, h, n, i, o, p, j, q int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = l0 - 936
	e = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if e != 0 {
		goto b
	}
	h = d + 15
	m.StepsLeft = c - 1
	n = Fn3341(m, l0, h, l2)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		goto a
	}
	i = h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o == l1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+756))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = p + j
	q = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = (q - j) & 3
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return
b:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = e - f
	l = *(*int32)(unsafe.Add(a, uint32(b)+752))
	g = (l + f) & 3
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = g
	i = b + g<<5 + 624
	goto c
}
func Fn2832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, l, e int32
	var n int64
	f = m.G0
	c = f - 16
	m.G0 = c
	d = l0 + 948
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if g == 1 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn11142(m, d, l1, l2, 948, 924)
	a = m.M
	b = m.StepsLeft
	e = l
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n = *(*int64)(unsafe.Add(a, uint32(l0+i<<5+628)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(n)
	m.StepsLeft = b - 1
	j = Fn11142(m, d, l1, c+8, 948, 924)
	a = m.M
	b = m.StepsLeft
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if uint32(k) < 3 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, e, f, l, g, h, n, o, i, j, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if e != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn3351(m, l0+948, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	i = o
d:
	if l1 == i {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, l2, j, 1)
	a = m.M
	b = m.StepsLeft
	d = j
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = e - f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g = (l + f) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(h)
	i = h
	goto d
c:
	d = 0
	goto a
e:
	d = 1
	goto a
}
func Fn2846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, b, e, f, l, g, h, n, i, o, p, j, q int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = l0 - 948
	e = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if e != 0 {
		goto b
	}
	h = d + 15
	m.StepsLeft = c - 1
	n = Fn3351(m, l0, h, l2)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		goto a
	}
	i = h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o == l1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+756))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = p + j
	q = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = (q - j) & 3
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return
b:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = e - f
	l = *(*int32)(unsafe.Add(a, uint32(b)+752))
	g = (l + f) & 3
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = g
	i = b + g<<5 + 624
	goto c
}
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, l, e int32
	var n int64
	f = m.G0
	c = f - 16
	m.G0 = c
	d = l0 + 936
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if g == 1 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn11142(m, d, l1, l2, 936, 912)
	a = m.M
	b = m.StepsLeft
	e = l
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n = *(*int64)(unsafe.Add(a, uint32(l0+i<<5+628)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(n)
	m.StepsLeft = b - 1
	j = Fn11142(m, d, l1, c+8, 936, 912)
	a = m.M
	b = m.StepsLeft
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if uint32(k) < 3 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, e, f, l, g, h, n, o, i, j, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if e != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn3359(m, l0+936, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	i = o
d:
	if l1 == i {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, l2, j, 1)
	a = m.M
	b = m.StepsLeft
	d = j
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = e - f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g = (l + f) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(h)
	i = h
	goto d
c:
	d = 0
	goto a
e:
	d = 1
	goto a
}
func Fn2913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, b, e, f, l, g, h, n, i, o, p, j, q int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = l0 - 936
	e = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if e != 0 {
		goto b
	}
	h = d + 15
	m.StepsLeft = c - 1
	n = Fn3359(m, l0, h, l2)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		goto a
	}
	i = h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o == l1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+756))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = p + j
	q = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = (q - j) & 3
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return
b:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = e - f
	l = *(*int32)(unsafe.Add(a, uint32(b)+752))
	g = (l + f) & 3
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = g
	i = b + g<<5 + 624
	goto c
}
func Fn3009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, k, l, n, e, o, f, p, g, q int32
	h = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = c + 2
	if d < 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(k-c) <= 1 {
		goto b
	}
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = o + c
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(h)
	p = 102
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(q) < uint32(g) {
		goto d
	}
e:
	m.StepsLeft = b
	return 1
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+74)) = uint8(j)
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	l = Fn11124(m, l0+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		e = n + 2
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = g
	goto e
}
func Fn3019(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, d, g, e, f, T, U, h, s, t, i, u, k, l, v int32
	var w, x, y, V, z, A, B, C, n, o, p, D, W, E, F, G int32
	var j, H, X, I, J, K, L, N, q, O, Y, P, Z, Q, aa, ab int32
	var r, ac int32
	var ad, ae, af, ag, R int64
	S = m.G0
	c = S - 48
	m.G0 = c
	d = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+392)))
	if T != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if G == 0 {
		goto a
	}
	j = f + 8
	H = G << 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if X == e {
		N = j
		q = 0
		goto b
	}
	I = 16
	J = H - I
	if J != 0 {
		j = j + I
		H = J
		goto f
	}
a:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	Q = 0
	if base.B2i32(Z == Q)|base.B2i32(e == 536871015) == Q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ab != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+8, g, l0, e)
	a = m.M
	b = m.StepsLeft
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	R = ag
i:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = R
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	m.StepsLeft = b - 1
	ac = Fn3141(m, c+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 48
	m.StepsLeft = b
	return ac
b:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(O)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(O)
	if q != 0 {
		goto j
	}
	P = N
k:
	ad = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ad
	goto c
d:
	if uint32(K) < 2 {
		goto a
	}
	N = 0
	q = L
	goto b
e:
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if U == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = -2
	t = e * -1640531527
	if uint32(t) <= 1 {
		goto l
	}
	i = t & s
m:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = int32(uint32(i) >> (uint(u) % 32))
	l = *(*int32)(unsafe.Add(a, uint32(h+k<<2)))
	if l == 0 {
		goto a
	}
	v = 32 - u
	if h != 0 {
		goto n
	}
	w = 0
o:
	x = h + w<<2
	if i == l&-2 {
		goto p
	}
q:
	z = -1
	A = int32(int64(z<<(uint(v)%32)) ^ int64(z))
	B = A & (k + 1)
	C = *(*int32)(unsafe.Add(a, uint32(h+B<<2)))
	if C == 0 {
		goto a
	}
	n = 2
	o = B
	p = C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == p&-2 {
		goto s
	}
t:
	E = (n + o) & A
	F = *(*int32)(unsafe.Add(a, uint32(h+E<<2)))
	if F != 0 {
		n = n + 1
		o = E
		p = F
		goto r
	}
	goto a
l:
	i = s
	goto m
n:
	w = int32(1) << (uint(v) % 32)
	goto o
p:
	y = x + k<<4
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if e == V {
		K = l
		L = y
		goto d
	}
	goto q
s:
	D = x + o<<4
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if e == W {
		K = p
		L = D
		goto d
	}
	goto t
j:
	P = q
	goto k
g:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	ae = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ae
	goto c
h:
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	R = af
	goto i
}
func Fn3092(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, d, L, N, t, f, O, P, Q, R, S, T, g, u int32
	var U, h, v, w, V, i, x, y, q, j, z, A, k, B, r, l int32
	var C, D, W, n, E, F, s, o, G, H, e, X, Y, I, p, Z int32
	var aa, ab, ac, ad, ae int32
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if J != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = l0 + 4
	K = m.G0
	d = K - 16
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L != 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if N == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if t != 0 {
		goto g
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(T)
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == -1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	m.StepsLeft = b - 1
	U = Fn2991(m, u, d+8)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = h - g
	w = 0
	if base.B2i32(v < h)^base.B2i32(w < g) == w {
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return e
k:
	if e == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if X == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if Y != 0 {
		goto l
	}
m:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ae)
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, uint32(f)+140))
	P = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(O+P<<2))) = t
	Q = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto h
b:
	m.G0 = d + 16
	goto k
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == -1 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	m.StepsLeft = b - 1
	r = Fn2991(m, B, d+12)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		e = r
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = l - k
	D = 0
	if base.B2i32(C < l)^base.B2i32(D < k) == D {
		goto o
	}
p:
	goto a
i:
	e = 0
	goto b
j:
	V = *(*int32)(unsafe.Add(a, uint32(u)+16))
	i = g
	x = v
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = i + (V + 1)
	q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if q == 0 {
		goto e
	}
	j = i + q
	if base.B2i32(q < 0) != base.B2i32(j < i) {
		goto a
	}
	z = h - j
	A = 0
	if base.B2i32(z < h)^base.B2i32(A < j) == A {
		i = j
		x = z
		goto q
	}
	goto a
n:
	e = 1
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(B)+16))
	n = k
	E = C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = n + (W + 1)
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if s == 0 {
		e = r
		goto b
	}
	o = n + s
	if base.B2i32(s < 0) != base.B2i32(o < n) {
		goto a
	}
	G = l - o
	H = 0
	if base.B2i32(G < l)^base.B2i32(H < o) == H {
		n = o
		E = G
		goto r
	}
	goto p
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if I != 0 {
		goto s
	}
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	goto m
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+140))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+144))
	*(*int32)(unsafe.Add(a, uint32(Z+aa<<2))) = I
	ab = *(*int32)(unsafe.Add(a, uint32(p)+144))
	*(*int32)(unsafe.Add(a, uint32(p)+144)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto t
}
func Fn3115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, h, c, i, j, k, e, r, d, f, s, g, l, n, o, p int32
	q = m.G0
	h = 16
	c = q - h
	m.G0 = c
	i = l0 + h
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if j != 0 {
		goto a
	}
	o = i
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = o
	p = 1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return p
d:
	p = 0
	goto c
a:
	k = j
	e = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	m.StepsLeft = a - 1
	r = Fn3105(m, l1, c+12)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if d == f {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(b, uint32(e))) = d
	g = d
g:
	l = g + 12
	n = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if n != 0 {
		k = n
		e = l
		goto e
	}
	o = l
	goto b
f:
	g = f
	goto g
}
func Fn3166(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, d, e, f, g, l, n, h, o, p, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(j) < uint32(l1) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = (0-e)&7 + e
	g = f + l1
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(uint32(l) < uint32(g))|base.B2i32(uint32(g) < uint32(e)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	if f != 0 {
		i = f
		goto b
	}
a:
	m.StepsLeft = b - 1
	n = Fn2611(m, c, l1)
	a = m.M
	b = m.StepsLeft
	h = n
d:
	if h != 0 {
		i = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+73)) = uint8(p)
	i = 0
b:
	m.StepsLeft = b
	return i
c:
	m.StepsLeft = b - 1
	k = Fn2612(m, c, l1)
	a = m.M
	b = m.StepsLeft
	h = k
	goto d
}
func Fn3199(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, n, o, d, g, h, i, j, b, p, q, r, k, l, e int32
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != o {
		e = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != 0 {
		goto b
	}
	l = d
c:
	e = base.B2i32(uint32(g) <= uint32(l))
a:
	m.StepsLeft = c
	return e
b:
	i = g - d
	if uint32(i) <= uint32(g) {
		goto d
	}
	j = 0
e:
	b = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b == j {
		e = f
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*int8)(unsafe.Add(a, uint32(q+b))))
	if p != r {
		e = f
		goto a
	}
	k = b + 1
	if h != k {
		b = k
		goto f
	}
	l = d + h
	goto c
d:
	j = i
	goto e
}
func Fn3201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, l, n, f, i, g, h, c, o, p, q, j, k, d int32
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != n {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != 0 {
		goto b
	}
	k = f
c:
	d = base.B2i32(uint32(i) <= uint32(k))
a:
	m.StepsLeft = b
	return d
b:
	h = 0
	c = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(c) {
		d = e
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*int8)(unsafe.Add(a, uint32(p+h))))
	if o != q&65535 {
		d = e
		goto a
	}
	j = h + 1
	if g != j {
		h = j
		c = c + 2
		goto d
	}
	k = f + g<<1
	goto c
}
func Fn3255(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, h, i, j, e, c, k int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+528)))
	if f != 0 {
		goto b
	}
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+548)))
	if h != 1 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	e = 1
	c = i - j + e
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = c
	if base.B2i32(uint32(c) <= 65535)&base.B2i32(uint32(c) <= uint32(l1<<(uint(e)%32))) != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+548)) = uint8(k)
a:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != l0+16 {
		goto e
	}
f:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+528)) = uint8(g)
	goto c
e:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+540)) = -4294967296
	m.StepsLeft = b
	return
}
func Fn3274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d) <= uint32(b) {
		goto b
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if c&64512 != 55296 {
		goto a
	}
	e = b + 2
	if uint32(d) <= uint32(e) {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if f&64512 == 56320 {
		goto c
	}
a:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
c:
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c<<10 + f - 56613888
	return
}
func Fn3297(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, h, d, e, j, k, i, l, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	if c != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(c)))
		h = *(*int32)(unsafe.Add(b, uint32(c)+4))
		if h != 0 {
			d = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				e = *(*int32)(unsafe.Add(b, uint32(d)))
				*(*int32)(unsafe.Add(b, uint32(d))) = 0
				if e != 0 {
					j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+28)))
					if j&1 != 0 {
						k = *(*int32)(unsafe.Add(b, uint32(e)))
						m.StepsLeft = a - 1
						Fn1062(m, k)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					m.StepsLeft = a - 1
					Fn1062(m, e)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				i = d + 4
				if uint32(i) < uint32(f+h<<2) {
					d = i
					continue
				}
				break
				break
			}
			l = *(*int32)(unsafe.Add(b, uint32(c)))
			g = l
		} else {
			g = f
		}
		if c+12 != g {
			m.StepsLeft = a - 1
			Fn1062(m, g)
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
func Fn3312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, d int32
	*(*int32)(unsafe.Add(a, uint32(l2))) = l1
	if l1&64512 != 55296 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(f) <= uint32(c) {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if g&64512 != 56320 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = c + 2
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	d = h + l1<<10 - 56613888
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
a:
	m.StepsLeft = b
	return 1
b:
	if l1&65534 != 8232 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn11134(m, l0, 952)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		d = 10
		goto c
	}
	m.StepsLeft = b
	return 0
}
func Fn3313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, d int32
	*(*int32)(unsafe.Add(a, uint32(l2))) = l1
	if l1&64512 != 55296 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(f) <= uint32(c) {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if g&64512 != 56320 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = c + 2
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	d = h + l1<<10 - 56613888
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
a:
	m.StepsLeft = b
	return 1
b:
	if l1&65534 != 8232 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn11134(m, l0, 940)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		d = 10
		goto c
	}
	m.StepsLeft = b
	return 0
}
func Fn3320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, j, k, l, n, o, c, f, g, p, q, r, s, d int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch h {
	case 0:
		goto b
	default:
	case 2:
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = l + (n - o)
d:
	f = 1
	g = l0 + 4
	m.StepsLeft = b - 1
	p = Fn11131(m, g, l1, c, 952, 928)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		d = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0-188)))
	if q != r {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn3264(m, g, l1, c)
	a = m.M
	b = m.StepsLeft
	d = s
a:
	m.StepsLeft = b
	return d
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = k
	goto d
c:
	e = l0 - 948
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+784)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	m.StepsLeft = b
	return 1
}
func Fn3337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, j, k, l, n, o, c, f, g, p, q, r, s, d int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch h {
	case 0:
		goto b
	default:
	case 2:
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = l + (n - o)
d:
	f = 1
	g = l0 + 4
	m.StepsLeft = b - 1
	p = Fn11131(m, g, l1, c, 940, 916)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		d = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0-176)))
	if q != r {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn3264(m, g, l1, c)
	a = m.M
	b = m.StepsLeft
	d = s
a:
	m.StepsLeft = b
	return d
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = k
	goto d
c:
	e = l0 - 936
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+784)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	m.StepsLeft = b
	return 1
}
func Fn3398(m *base.Module, l0 int32) {
	var l uint32
	b := m.StepsLeft
	a := m.M
	var d, n, o, c, e, h, f, i, p, q, r, j, k, g int32
	_ = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&65535 != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[68]))))
		c = d
		e = d
		for {
			l++
			if l&8191 == 0 {
				base.SpinRelax()
			}
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = c & 65535
			f = h + l0
			i = f&-1048576 | int32(uint32(f)>>6)&16380 - 192
			p = 0
			q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
			r = int32(int64(q) | int64(int32(1)<<(uint(int32(uint32(c)>>3))%32)))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(r))
			if int32(uint32(e)>>16) == h {
				j = *(*int32)(unsafe.Add(a, uint32(f)))
				k = j
				g = j
			} else {
				k = e
				g = c + o
			}
			if g&65535 != 0 {
				c = g
				e = k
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
func Fn3521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, f, g int32
	var h, e, i int64
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if g == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		i = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == i {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l1))) = e
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn3528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, l, g, n, h, i, c, d, j, k, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == e {
		c = l1
		d = 1
	} else {
		f = 0
		if 1073741823 < uint32(l1) {
			c = e
			d = f
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.StepsLeft = b - 1
			g = Fn1064(m, l, l1<<2)
			a = m.M
			b = m.StepsLeft
			if g == 0 {
				n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				c = n
				d = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
				*(*int32)(unsafe.Add(a, uint32(l0))) = g
				h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				if uint32(l1) < uint32(h) {
					i = h
				} else {
					i = l1
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
				c = l1
				d = 1
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = c - j
	if k != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		base.MemoryFill(m, o+j<<2, int32(159), k)
	} else {
	}
	m.StepsLeft = b
	return d
}
func Fn3596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, f, e, g, h, i, j, k, l, n, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto c
	}
d:
	m.StepsLeft = c
	return base.B2i32(b == 0)
c:
	d = b & -1048576
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+32))
	g = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	if g == 0 {
		goto a
	}
	h = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(b)>>6)&16380-192)))))
	if int32(uint32(h)>>(uint(int32(uint32(b)>>3))%32))&1 != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if i == 1 {
		goto e
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b&-4096)+4)))
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[49])))
	m.StepsLeft = c - 1
	Fn3508(m, o, b, q)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+68))
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l+172)))
	if k != n {
		goto a
	}
	goto b
	goto b
}
func Fn3597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, o, h, i, j, p, k, l, n, q, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto c
	}
	d = b & -1048576
	e = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 4 {
		goto d
	}
b:
	i = 1
	j = d - -64
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(b)>>6)&16380-256)))))
	k = int32(uint32(b) >> 3)
	if int32(uint32(p)>>(uint(k)%32))&i != 0 {
		c = i
		goto a
	}
	l = 1
	n = k&131071 + l
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(n)>>3)&32764-256)))))
	c = int32(uint32(q)>>(uint(n)%32)) & l
a:
	return c
c:
	return 1
d:
	g = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if o != g {
		c = g
		goto a
	}
	h = 1
	if h<<(uint(f)%32)&12 == 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn3598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, n, f, g, h, o, i, p, j, k, l, q, b int32
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		b = c
		goto a
	}
	e = d & -1048576
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+32))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 4 {
		goto c
	}
b:
	i = e - -64
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(d)>>6)&16380-256)))))
	j = int32(uint32(d) >> 3)
	if int32(uint32(p)>>(uint(j)%32))&1 != 0 {
		b = c
		goto a
	}
	k = 1
	l = j&131071 + k
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(l)>>3)&32764-256)))))
	b = int32(uint32(q)>>(uint(l)%32)) & k
a:
	return b
c:
	h = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if base.B2i32(h<<(uint(g)%32)&12 == 0)|base.B2i32(o != h) != 0 {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn3639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if e != 2 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if g == 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if int32(1)<<(uint(h)%32)&140 == 0 {
		goto a
	}
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn3534(m, l0, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
a:
	m.StepsLeft = b
	return 1
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 3 {
		goto b
	}
	goto a
d:
	m.StepsLeft = b - 1
	Fn3534(m, l0, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, y, z, j, A, k, l, B, C, d, n, o, D, E int32
	var p, q, r, e, F, G, H, I, s, t, f, J, u, K, L, N int32
	var O, g, v, P, Q, w, R, x, S, T, U, V, W, X int32
	_, _ = G, K
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == h {
		goto a
	}
	i = b & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+32))
	j = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if A == 2 {
		goto c
	}
	k = base.B2i32(j == 3)
d:
	if k != 1 {
		goto a
	}
	l = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if B == l {
		goto e
	}
	d = l
	n = h
f:
	o = b & -1048576
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D != 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	p = int32(uint32(b) >> 3)
	q = int32(1) << (uint(p) % 32)
	r = o - -64
	e = r + int32(uint32(b)>>6)&16380 - 256
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if q&F != 0 {
		goto b
	}
	if E == 2 {
		goto g
	}
	s = 1
	t = p&131071 + s
	f = r + int32(uint32(t)>>3)&32764 - 256
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	u = s << (uint(t) % 32)
	if J&u != 0 {
		goto b
	}
	K = 0
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	N = int32(int64(L) | int64(u))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(N))
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(O) < uint32(g+1) {
		goto i
	}
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(R+w<<2))) = b | x
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = S + x
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+85)) = uint8(X)
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = n
a:
	m.StepsLeft = c
	return 1
c:
	k = base.B2i32(int32(1)<<(uint(j)%32)&140 != 0)
	goto d
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	d = l0
	n = C
	goto f
b:
	goto k
g:
	G = 0
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	I = int32(int64(H) | int64(q))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(I))
	goto h
l:
	m.StepsLeft = c - 1
	Fn3529(m, l0, b)
	a = m.M
	c = m.StepsLeft
	goto b
i:
	v = 0
	m.StepsLeft = c - 1
	P = Fn3528(m, l0+36, int32(1)<<(uint(v-base.I32_clz(g))%32))
	a = m.M
	c = m.StepsLeft
	if P == v {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = Q
	goto j
}
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if e != 2 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if g == 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if int32(1)<<(uint(h)%32)&140 == 0 {
		goto a
	}
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn3546(m, l0, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
a:
	m.StepsLeft = b
	return 1
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 3 {
		goto b
	}
	goto a
d:
	m.StepsLeft = b - 1
	Fn3546(m, l0, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, f, I, J, g, K, h, L, i, N, O, j, k, l, n int32
	var P, Q, o, p, q, R, r, S, T, d, s, U, V, t, W, u int32
	var X, Y, v, Z, aa, w, x, y, z, ab, ac, A, B, C, ad, D int32
	var ae, af, e, E, ag, ah, F, ai, G, aj int32
	_, _, _, _ = Q, S, ac, ae
	H = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if c == H {
		goto c
	}
	f = c & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+32))
	g = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if K == 2 {
		goto d
	}
	h = base.B2i32(g == 3)
e:
	if h != 1 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	v = c & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	w = int32(uint32(c) >> 3)
	x = int32(1) << (uint(w) % 32)
	y = v - -64
	z = y + int32(uint32(c)>>6)&16380 - 256
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if x&ab != 0 {
		goto a
	}
	if aa == 2 {
		goto g
	}
	A = 1
	B = w&131071 + A
	C = y + int32(uint32(B)>>3)&32764 - 256
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	D = A << (uint(B) % 32)
	if ad&D != 0 {
		goto a
	}
	ae = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(D)))
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(af) < uint32(e+1) {
		goto i
	}
	F = e
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(ai+F<<2))) = c | G
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aj + G
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Y
c:
	m.StepsLeft = b
	return 1
d:
	h = base.B2i32(int32(1)<<(uint(g)%32)&140 != 0)
	goto e
f:
	i = c & -1048576
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N != 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	j = int32(uint32(c) >> 3)
	k = int32(1) << (uint(j) % 32)
	l = i - -64
	n = l + int32(uint32(c)>>6)&16380 - 256
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if k&P != 0 {
		goto b
	}
	if O == 2 {
		goto l
	}
	o = 1
	p = j&131071 + o
	q = l + int32(uint32(p)>>3)&32764 - 256
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	r = o << (uint(p) % 32)
	if R&r != 0 {
		goto b
	}
	S = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(r)))
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(T) < uint32(d+1) {
		goto n
	}
	t = d
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(W+t<<2))) = c | u
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = X + u
p:
	m.StepsLeft = b
	return 1
b:
	goto p
l:
	Q = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(k)))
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
	U = Fn3528(m, l0+36, int32(1)<<(uint(s-base.I32_clz(d))%32))
	a = m.M
	b = m.StepsLeft
	if U == s {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = V
	goto o
a:
	goto k
g:
	ac = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(x)))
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
	ag = Fn3528(m, l0+36, int32(1)<<(uint(E-base.I32_clz(e))%32))
	a = m.M
	b = m.StepsLeft
	if ag == E {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = ah
	goto j
}
func Fn3665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, f, g, h, i, j, k int32
	e = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if c == e {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if f != 2 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if h == 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if int32(1)<<(uint(i)%32)&140 == 0 {
		goto a
	}
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if j != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn3546(m, l0, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = k
a:
	m.StepsLeft = b
	return 1
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 3 {
		goto b
	}
	goto a
d:
	m.StepsLeft = b - 1
	Fn3546(m, l0, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, J, K, L, N, O, e, P, Q, n, o, R, S, p, q int32
	var r, f, T, U, V, W, s, t, g, X, u, Y, Z, aa, ab, h int32
	var v, ac, ad, w, ae, x, af, ag, i, ah, ai, y, z, aj, ak, A int32
	var B, C, j, al, am, an, ao, D, E, k, ap, F, aq, ar, as, at int32
	var l, G, au, av, H, aw, I, ax int32
	_, _, _, _ = U, Y, am, aq
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if J != 2 {
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if L == 1 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if int32(1)<<(uint(N)%32)&140 == 0 {
		goto c
	}
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if O != 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	i = c & -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ah != ai {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if y != 1 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if aj != 1 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if int32(1)<<(uint(ak)%32)&140 == 0 {
		goto a
	}
e:
	A = int32(uint32(c) >> 3)
	B = int32(1) << (uint(A) % 32)
	C = i - -64
	j = C + int32(uint32(c)>>6)&16380 - 256
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if B&al != 0 {
		goto a
	}
	if y == 2 {
		goto i
	}
	D = 1
	E = A&131071 + D
	k = C + int32(uint32(E)>>3)&32764 - 256
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	F = D << (uint(E) % 32)
	if ap&F != 0 {
		goto a
	}
	aq = 0
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	as = int32(int64(ar) | int64(F))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(as))
j:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(at) < uint32(l+1) {
		goto k
	}
	H = l
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	I = 2
	*(*int32)(unsafe.Add(a, uint32(aw+H<<(uint(I)%32)))) = c | I
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ax + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ag
c:
	m.StepsLeft = b
	return 1
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K == 3 {
		goto d
	}
	goto c
h:
	e = c & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P != Q {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if n != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+32))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if R != 1 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if int32(1)<<(uint(S)%32)&140 == 0 {
		goto b
	}
f:
	p = int32(uint32(c) >> 3)
	q = int32(1) << (uint(p) % 32)
	r = e - -64
	f = r + int32(uint32(c)>>6)&16380 - 256
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if q&T != 0 {
		goto b
	}
	if n == 2 {
		goto n
	}
	s = 1
	t = p&131071 + s
	g = r + int32(uint32(t)>>3)&32764 - 256
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	u = s << (uint(t) % 32)
	if X&u != 0 {
		goto b
	}
	Y = 0
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	aa = int32(int64(Z) | int64(u))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aa))
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ab) < uint32(h+1) {
		goto p
	}
	w = h
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = 2
	*(*int32)(unsafe.Add(a, uint32(ae+w<<(uint(x)%32)))) = c | x
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = af + 1
r:
	m.StepsLeft = b
	return 1
b:
	goto r
n:
	U = 0
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	W = int32(int64(V) | int64(q))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(W))
	goto o
s:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	v = 0
	m.StepsLeft = b - 1
	ac = Fn3528(m, l0+36, int32(1)<<(uint(v-base.I32_clz(h))%32))
	a = m.M
	b = m.StepsLeft
	if ac == v {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = ad
	goto q
a:
	goto m
i:
	am = 0
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	ao = int32(int64(an) | int64(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(ao))
	goto j
t:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	G = 0
	m.StepsLeft = b - 1
	au = Fn3528(m, l0+36, int32(1)<<(uint(G-base.I32_clz(l))%32))
	a = m.M
	b = m.StepsLeft
	if au == G {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	H = av
	goto l
}
func Fn3683(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, B, C, D, E, F, k, t, G, H, I, l, J, K, n, u int32
	var v, c, L, w, o, p, g, N, d, q, O, h, e, x, r, P int32
	var Q, y, f, i, z, R, A, S, T, U, j, V int32
	_ = J
	s = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+968))
	if C == 3 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if D != 99 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = F - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(t) <= uint32(k) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G+k<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = H - -1048576
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	l = *(*int32)(unsafe.Add(a, uint32(I)+68))
	J = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(l)+1260)), base.Ui32(int32(1))))
	K = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+1276)), uint32(K))
	n = *(*int32)(unsafe.Add(a, uint32(l)+112))
	u = n + 24168
	m.StepsLeft = b - 1
	v = Fn1044(m, u)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto e
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S+40))) = v
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G0
	j = U - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.StepsLeft = b - 1
	V = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = V
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
f:
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(T+40))) = A
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[70]))))
	if c != 0 {
		goto g
	}
	w = 0
h:
	o = w << 2
	p = c + o
	g = p + o
	if c == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < uint32(N) {
		h = c
		e = p
		goto b
	}
	d = c + 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = d + o
	if uint32(g) <= uint32(q) {
		h = d
		e = q
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(O) < 2 {
		d = d + 4
		goto j
	}
	h = d
	e = q
b:
	if e != g {
		goto k
	}
c:
	m.StepsLeft = b - 1
	A = Fn1046(m, u)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto f
	}
	goto a
g:
	w = int32(1) << (uint(32-L) % 32)
	goto h
i:
	h = 0
	e = p
	goto b
k:
	x = h
	r = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+28)), uint32(Q))
	y = 4
	f = r + y
	i = x + y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(f) {
		goto n
	}
	z = 4
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(R) < 2 {
		f = f + z
		i = i + z
		goto m
	}
n:
	if f != g {
		x = i
		r = f
		goto l
	}
	goto c
	goto c
}
func Fn3715(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, d, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25401212
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != l0+84 {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25400100
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if g != 0 {
	} else {
		c = l0 + 4
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if d == c {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(h))) = d
			i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn3767(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, f, b, j, d, k, e, l, n, g, o, p, q int32
	h = 0
	i = m.G0
	f = 32
	b = i - f
	m.G0 = b
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j+160)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25400140
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(h)
	l = 259
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(e)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, g, b+e, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	m.G0 = b + f
	m.StepsLeft = c
	return q
}
func Fn3778(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, i, h, b, j, e, k, f, d, l, n, o, p, q, r, s int32
	var t int32
	_ = t
	g = 0
	i = m.G0
	h = 32
	b = i - h
	m.G0 = b
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j+160)))
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25400140
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(g)
	l = 259
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(f)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, b+f, 1)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = c - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	m.G0 = b + h
	m.StepsLeft = c
	return q
}
func Fn3782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, e, i, f, g, j, k, l, n, o, p, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(c&-1048576)+8)))
		if h != 4 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)))
			if e&1 != 0 {
				i = 0
				f = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
				g = f & -8
				j = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
				if j == i {
					d = g
				} else {
					k = 1
					*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(k)
					d = g
				}
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(e)))
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				if n == 25377512 {
					m.StepsLeft = b - 1
					o = Fn3783(m, l0, c)
					a = m.M
					b = m.StepsLeft
					d = o
				} else {
					m.StepsLeft = b - 1
					p = Fn3784(m, l0, c)
					a = m.M
					b = m.StepsLeft
					d = p
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l1))) = d
		}
	}
	m.StepsLeft = b
	return 1
}
func Fn3821(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, e, f, g, h, i int32
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+15)))
	switch j - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1062(m, i)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if e != 4 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if f != l0+60 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != l0+40 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if h == 16 {
		goto a
	}
	i = h
	goto b
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	if c != l0+176 {
		goto k
	}
l:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != l0+32 {
		i = d
		goto b
	}
	goto a
k:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto l
e:
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	goto f
g:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn1062(m, g)
	b = m.M
	a = m.StepsLeft
	goto j
}
func Fn3870(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, e, i, t, f, u, v, w, j, x, y, k, c, l, n, z int32
	var g, o, A, h, B, C, D, p, E, F, q, d, r, G int32
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if s != 0 {
		e = 32
		i = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			f = t + e
			u = *(*int32)(unsafe.Add(b, uint32(f-24)))
			m.StepsLeft = a - 1
			Fn1062(m, u)
			b = m.M
			a = m.StepsLeft
			v = *(*int32)(unsafe.Add(b, uint32(f-16)))
			m.StepsLeft = a - 1
			Fn1062(m, v)
			b = m.M
			a = m.StepsLeft
			w = *(*int32)(unsafe.Add(b, uint32(f)))
			m.StepsLeft = a - 1
			Fn1062(m, w)
			b = m.M
			a = m.StepsLeft
			j = i + 1
			x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			if uint32(j) < uint32(x) {
				e = e + 40
				i = j
				continue
			}
			break
			break
		}
	} else {
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn1062(m, y)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		c = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			l = *(*int32)(unsafe.Add(b, uint32(c)))
			n = 0
			*(*int32)(unsafe.Add(b, uint32(c))) = n
			z = *(*int32)(unsafe.Add(b, uint32(c)+4))
			if z != 0 {
				g = 32
				o = n
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					A = *(*int32)(unsafe.Add(b, uint32(c)+8))
					h = A + g
					B = *(*int32)(unsafe.Add(b, uint32(h-24)))
					m.StepsLeft = a - 1
					Fn1062(m, B)
					b = m.M
					a = m.StepsLeft
					C = *(*int32)(unsafe.Add(b, uint32(h-16)))
					m.StepsLeft = a - 1
					Fn1062(m, C)
					b = m.M
					a = m.StepsLeft
					D = *(*int32)(unsafe.Add(b, uint32(h)))
					m.StepsLeft = a - 1
					Fn1062(m, D)
					b = m.M
					a = m.StepsLeft
					p = o + 1
					E = *(*int32)(unsafe.Add(b, uint32(c)+4))
					if uint32(p) < uint32(E) {
						g = g + 40
						o = p
						continue
					}
					break
					break
				}
			} else {
			}
			F = *(*int32)(unsafe.Add(b, uint32(c)+8))
			m.StepsLeft = a - 1
			Fn1062(m, F)
			b = m.M
			a = m.StepsLeft
			q = *(*int32)(unsafe.Add(b, uint32(c)))
			if q != 0 {
				d = q
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					r = *(*int32)(unsafe.Add(b, uint32(d)))
					*(*int32)(unsafe.Add(b, uint32(d))) = 0
					m.StepsLeft = a - 1
					G = Fn3870(m, d)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn1062(m, G)
					b = m.M
					a = m.StepsLeft
					if r != 0 {
						d = r
						continue
					}
					break
					break
				}
			} else {
			}
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
			if l != 0 {
				c = l
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn3888(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, g, e, h, i, k, l, f, n, o int32
	_, _ = l, o
	j = m.G0
	c = j - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d <= 65535 {
		g = d & 65535
		*(*int32)(unsafe.Add(b, uint32(c))) = g
		e = c + 35
		if uint32(g) < 256 {
			h = 8401508
		} else {
			h = 8401501
		}
		if uint32((d-33)&65535) < 94 {
			i = 8534825
		} else {
			i = h
		}
		m.StepsLeft = a - 1
		Fn11121(m, e, i, c, 9, 10)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		k = Fn1018(m, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		l = Fn3887(m, l0, e, k)
		b = m.M
		a = m.StepsLeft
	} else {
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
		f = c + 35
		m.StepsLeft = a - 1
		Fn11121(m, f, 8389327, c+16, 12, 13)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		n = Fn1018(m, f)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		o = Fn3887(m, l0, f, n)
		b = m.M
		a = m.StepsLeft
	}
	m.G0 = c + 48
	m.StepsLeft = a
	return
}
func Fn3903(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, f, j, e, k, I, r, s, J, t, u, v, w, x, c, y int32
	var z, A, l, g, K, h, L, N, i, n, o, p, O, P, q, d int32
	var Q, R, S, B, T, C, U, V, D, E, F, W, G int32
	H = m.G0
	f = H - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(uint32(j+2) < 3)|j&1 == 0 {
		goto d
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = W<<(uint(G)%32) | G
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	e = l0 + 56
	k = int32(uint32(j) >> 1)
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = I + k
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	t = f + 8
	u = f + 4
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	c = v
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x < y {
		goto h
	}
	if x <= y {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != 0 {
		c = A
		goto a
	}
	l = c
	g = c + 4
b:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(L) <= 23 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = (0-n)&7 + n
	p = o + 24
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(O) < uint32(p))|base.B2i32(uint32(p) < uint32(n)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	if o != 0 {
		d = o
		goto k
	}
c:
	m.StepsLeft = b - 1
	P = Fn2611(m, h, 24)
	a = m.M
	b = m.StepsLeft
	q = P
l:
	if q == 0 {
		goto m
	}
	d = q
k:
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(S)))
	if B != 0 {
		goto n
	}
	C = d
o:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, U, C)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V + D
	E = d
	F = D
p:
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	if s != 0 {
		k = s
		goto f
	}
	goto e
m:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = l0 + 60
	l = w
	g = w
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != 0 {
		c = z
		goto a
	}
	l = c
	g = c
	goto b
i:
	E = c
	F = 0
	goto p
j:
	m.StepsLeft = b - 1
	N = Fn2612(m, h, 24)
	a = m.M
	b = m.StepsLeft
	q = N
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	C = T
	goto o
}
func Fn3919(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, j, B, o, b, p, c, C, k, g, l, h, e, q, r, s int32
	var t, u, i, v, D, n, w, x, y, E, F, z, A, G, H int32
	var I int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = f + 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(B-o) < uint32(j) {
		goto c
	}
	z = f
	A = o
d:
	G = 14
	*(*uint8)(unsafe.Add(a, uint32(A+z))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = H + 4
	m.StepsLeft = d
	return 0
c:
	b = l0 + 32
	p = 1024
	if uint32(j) < uint32(p) {
		c = p
		goto b
	}
	if uint32(j) <= 1048576 {
		c = int32(1) << (uint(0-base.I32_clz(f+3)) % 32)
		goto b
	}
	c = (f + 1048579) & -1048576
b:
	C = m.G0
	k = C - 32
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = g - l
	if uint32(h) < uint32(c) {
		goto e
	}
	if uint32(h) <= uint32(c) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + l
a:
	m.G0 = k + 32
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = E
	A = F
	goto d
f:
	m.StepsLeft = d - 1
	Fn160(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = c - h
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) <= uint32(q-g) {
		goto g
	}
	if c < 0 {
		goto f
	}
	r = q - l
	s = r << 1
	if uint32(c) < uint32(s) {
		goto h
	}
	t = c
i:
	if 1073741823 <= uint32(r) {
		goto j
	}
	u = t
k:
	m.StepsLeft = d - 1
	i = Fn3894(m, k+12, u, h, l0+48)
	a = m.M
	d = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v + e
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = D + (n - w)
	y = w - n
	if y != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	I = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	goto a
g:
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g + e
	goto a
p:
	base.MemoryFill(m, g, int32(0), e)
	goto q
h:
	t = s
	goto i
j:
	u = 2147483647
	goto k
l:
	base.MemoryFill(m, v, int32(0), e)
	goto m
n:
	base.MemoryCopy(m, x, n, y)
	goto o
}
func Fn3952(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, f, d, j, k, l, n, e, o, p int32
	var g, q int64
	_, _ = l, p
	h = m.G0
	c = h - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = 2
	m.StepsLeft = a - 1
	j = Fn3887(m, f, 8629139, d)
	b = m.M
	a = m.StepsLeft
	g = *(*int64)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	k = Fn3887(m, j, base.I32_wrap_i64(g), base.I32_wrap_i64(int64(uint64(g)>>32)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn3887(m, k, 8629114, d)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(i)))
	q = int64(*(*uint16)(unsafe.Add(b, uint32(n)+2)))
	*(*int32)(unsafe.Add(b, uint32(c))) = 8637602
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = q
	e = c + 16
	m.StepsLeft = a - 1
	Fn11037(m, e, c, 18, 8399834, 19)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn1018(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = Fn3887(m, f, e, o)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 48
	m.StepsLeft = a
	return
}
func Fn3954(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, f, d, j, k, l, n, e, o, p int32
	var g, q int64
	_, _ = l, p
	h = m.G0
	c = h - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = 2
	m.StepsLeft = a - 1
	j = Fn3887(m, f, 8629139, d)
	b = m.M
	a = m.StepsLeft
	g = *(*int64)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	k = Fn3887(m, j, base.I32_wrap_i64(g), base.I32_wrap_i64(int64(uint64(g)>>32)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn3887(m, k, 8629114, d)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(i)))
	q = int64(*(*uint32)(unsafe.Add(b, uint32(n)+4)))
	*(*int32)(unsafe.Add(b, uint32(c))) = 8637602
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = q
	e = c + 16
	m.StepsLeft = a - 1
	Fn11037(m, e, c, 18, 8399834, 19)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn1018(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = Fn3887(m, f, e, o)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 48
	m.StepsLeft = a
	return
}
func Fn3978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, o, x, p, d, q, r, c, e, y, z, f, h, i, j, A int32
	var B, k, l, s, t, C, u, D, v, n, E, F int32
	var w int64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < o {
		goto d
	}
	d = l1 + 4
	q = 1
	r = o<<(uint(q)%32) | q
	w = base.I64_extend_i32_u(r) * 12
	if base.I32_wrap_i64(int64(uint64(w)>>32)) != 0 {
		goto a
	}
	c = base.I32_wrap_i64(w)
	if c < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(y) < uint32(c) {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = (0-h)&7 + h
	j = i + c
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(A) < uint32(j))|base.B2i32(uint32(j) < uint32(h)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	if i != 0 {
		l = i
		goto f
	}
b:
	m.StepsLeft = b - 1
	B = Fn2611(m, e, c)
	a = m.M
	b = m.StepsLeft
	k = B
g:
	if k == 0 {
		goto h
	}
	l = k
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s <= 0 {
		goto c
	}
	t = s * 12
	if t == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, l, C, t)
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u + 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = D + u*12
	*(*int32)(unsafe.Add(a, uint32(v))) = -1
	n = v
i:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = E + F
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g + 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = x + g*12
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
	n = p
	goto i
h:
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
e:
	m.StepsLeft = b - 1
	z = Fn2612(m, e, c)
	a = m.M
	b = m.StepsLeft
	k = z
	goto g
}
func Fn3980(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, o, y, p, d, q, r, c, e, z, A, f, h, i, j, B int32
	var C, k, l, s, t, D, u, E, v, n, w, F int32
	var x int64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < o {
		goto d
	}
	d = l1 + 4
	q = 1
	r = o<<(uint(q)%32) | q
	x = base.I64_extend_i32_u(r) * 12
	if base.I32_wrap_i64(int64(uint64(x)>>32)) != 0 {
		goto a
	}
	c = base.I32_wrap_i64(x)
	if c < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(z) < uint32(c) {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = (0-h)&7 + h
	j = i + c
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(B) < uint32(j))|base.B2i32(uint32(j) < uint32(h)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	if i != 0 {
		l = i
		goto f
	}
b:
	m.StepsLeft = b - 1
	C = Fn2611(m, e, c)
	a = m.M
	b = m.StepsLeft
	k = C
g:
	if k == 0 {
		goto h
	}
	l = k
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s <= 0 {
		goto c
	}
	t = s * 12
	if t == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, l, D, t)
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u + 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = E + u*12
	*(*int32)(unsafe.Add(a, uint32(v))) = -1
	n = v
i:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l0
	w = 1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = F + w
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = y + g*12
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
	n = p
	goto i
h:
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
e:
	m.StepsLeft = b - 1
	A = Fn2612(m, e, c)
	a = m.M
	b = m.StepsLeft
	k = A
	goto g
}
func Fn3996(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, g, f, h, d, e, i, j, k, l, n, o, t, p, q, r int32
	var s int32
	a = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+52)) = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a < g {
		if l1 != 0 {
			f = 255
		} else {
			f = 65535
		}
		if l1 != 0 {
			h = 8
		} else {
			h = 16
		}
		d = l0 + 4
		e = a
		i = g
		j = a
		k = a
		l = a
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			n = *(*int32)(unsafe.Add(b, uint32(d)))
			o = int32(int64(n&f<<(uint(e)%32)) | int64(k))
			*(*int32)(unsafe.Add(b, uint32(l0)+52)) = o
			t = *(*int32)(unsafe.Add(b, uint32(d+4)))
			p = int32(int64(t&f<<(uint(e)%32)) | int64(l))
			*(*int32)(unsafe.Add(b, uint32(l0)+56)) = p
			q = base.B2i32(n&255 != 0) | j
			r = i - 1
			if r != 0 {
				d = d + 12
				e = e + h
				i = r
				j = q
				k = o
				l = p
				continue
			}
			break
			break
		}
		s = q
	} else {
		s = a
	}
	m.StepsLeft = c
	return s & 1
}
func Fn4051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	a := m.M
	var h, e, d, i, j, b, k, f, l, n int32
	var g int64
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l2 < h {
		e = l2
		d = l2 << 2
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			i = *(*int32)(unsafe.Add(a, uint32(l4)+12))
			j = *(*int32)(unsafe.Add(a, uint32(i)))
			b = *(*int32)(unsafe.Add(a, uint32(j+d)))
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3
			k = *(*int32)(unsafe.Add(a, uint32(b)+16))
			if k != 128 {
				g = -1
				*(*int64)(unsafe.Add(a, uint32(b))) = g
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
			} else {
			}
			f = e + 1
			l = *(*int32)(unsafe.Add(a, uint32(l4)))
			if f < l {
				e = f
				d = d + 4
				continue
			}
			break
			break
		}
	} else {
	}
	if l2 != 0 {
	} else {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
		if n != 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0+l5<<2)+28)) = l4
		}
	}
	m.StepsLeft = c
	return
}
func Fn4142(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, b, k, u, v, w, x, l, n, c, e, f, g, h, y, z int32
	var o, p, A, q, B, i, C, j, D, r, s, E, F int32
	_ = y
	t = m.G0
	b = t - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k <= 0 {
		goto d
	}
	r = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r - 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	m.StepsLeft = d - 1
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, l0, s, b+8)
	a = m.M
	d = m.StepsLeft
f:
	m.G0 = b + 16
	m.StepsLeft = d
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967298
	goto f
d:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u+172)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+128))
	x = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	l = b + 12
	n = m.G0
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f = e + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+108))
	y = base.B2i32(uint32(h) <= uint32(f))
	if uint32(h) <= uint32(f) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(n) <= uint32(z) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	j = 0
b:
	if j != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = D
	goto e
a:
	o = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if o != 0 {
		goto h
	}
i:
	i = 1
c:
	if uint32(h) <= uint32(f) {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+92+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	j = base.B2i32(uint32(n) <= uint32(C))
	goto b
h:
	p = 2
	A = *(*int32)(unsafe.Add(a, uint32(g)+112))
	q = *(*int32)(unsafe.Add(a, uint32(A)+568))
	if q == 0 {
		i = p
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+296))
	if B != q {
		i = p
		goto c
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	j = 1
	goto b
}
func Fn4148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, d, h, i, j, c, k, l, n, o, p, q int32
	if l1 < 0 {
		goto a
	}
	e = 1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(f)+8))
	d = g<<2 - 4
	h = g + e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h - 1
	if i <= 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	c = *(*int32)(unsafe.Add(b, uint32(j+d)))
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+24))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1-e)
	b = m.M
	a = m.StepsLeft
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+32))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	if q <= 0 {
		d = d - 4
		h = i
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
}
func Fn4165(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, n, e, o, p, d, j, k, l, q, f, r, s int32
	var t int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	if c != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(c)+60))
		if g != 0 {
			*(*int32)(unsafe.Add(b, uint32(c)+64)) = g
			m.StepsLeft = a - 1
			Fn1062(m, g)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		h = *(*int32)(unsafe.Add(b, uint32(c)+48))
		if h != 0 {
			*(*int32)(unsafe.Add(b, uint32(c)+52)) = h
			m.StepsLeft = a - 1
			Fn1062(m, h)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		i = *(*int32)(unsafe.Add(b, uint32(c)+36))
		if i != 0 {
			*(*int32)(unsafe.Add(b, uint32(c)+40)) = i
			m.StepsLeft = a - 1
			Fn1062(m, i)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		n = *(*int32)(unsafe.Add(b, uint32(c)+24))
		if n != 0 {
			e = n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				o = *(*int32)(unsafe.Add(b, uint32(e)))
				p = e + 12
				d = *(*int32)(unsafe.Add(b, uint32(p)))
				*(*int32)(unsafe.Add(b, uint32(p))) = 0
				if d != 0 {
					j = *(*int32)(unsafe.Add(b, uint32(d)+60))
					if j != 0 {
						*(*int32)(unsafe.Add(b, uint32(d)+64)) = j
						m.StepsLeft = a - 1
						Fn1062(m, j)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					k = *(*int32)(unsafe.Add(b, uint32(d)+48))
					if k != 0 {
						*(*int32)(unsafe.Add(b, uint32(d)+52)) = k
						m.StepsLeft = a - 1
						Fn1062(m, k)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					l = *(*int32)(unsafe.Add(b, uint32(d)+36))
					if l != 0 {
						*(*int32)(unsafe.Add(b, uint32(d)+40)) = l
						m.StepsLeft = a - 1
						Fn1062(m, l)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					q = *(*int32)(unsafe.Add(b, uint32(d)+24))
					if q != 0 {
						f = q
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							r = *(*int32)(unsafe.Add(b, uint32(f)))
							m.StepsLeft = a - 1
							Fn4165(m, f+12, 0)
							b = m.M
							a = m.StepsLeft
							m.StepsLeft = a - 1
							Fn1062(m, f)
							b = m.M
							a = m.StepsLeft
							if r != 0 {
								f = r
								continue
							}
							break
							break
						}
					} else {
					}
					s = *(*int32)(unsafe.Add(b, uint32(d)+16))
					*(*int32)(unsafe.Add(b, uint32(d)+16)) = 0
					if s != 0 {
						m.StepsLeft = a - 1
						Fn1062(m, s)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					m.StepsLeft = a - 1
					Fn1062(m, d)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				m.StepsLeft = a - 1
				Fn1062(m, e)
				b = m.M
				a = m.StepsLeft
				if o != 0 {
					e = o
					continue
				}
				break
				break
			}
		} else {
		}
		t = *(*int32)(unsafe.Add(b, uint32(c)+16))
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
		if t != 0 {
			m.StepsLeft = a - 1
			Fn1062(m, t)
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
func Fn4191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, e, k, f, d, l, g, h, i, n, o int32
	_ = l
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l3 != 0 {
		e = 8637602
	} else {
		e = 8606278
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = m.G0
	f = 16
	d = k - f
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	m.StepsLeft = c - 1
	l = Fn1052(m, 25926168, 8634165, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = d + f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 < 0 {
		h = l1
	} else {
		h = l1 + l4 - 1
	}
	if l5 == -2147483648 {
		i = h
	} else {
		i = l5
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+204))
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, g, l1, l2, l3, l4, i)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn4192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, f, b, k, g, l, h, e, n, i, o, p int32
	_ = n
	d = l1
	j = m.G0
	f = 32
	b = j - f
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(d)
	if uint32((d-f)&65535) <= 94 {
		k = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(k)
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(d)
		g = 40
	} else {
		g = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	l = m.G0
	h = 16
	e = l - h
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	m.StepsLeft = c - 1
	n = Fn1052(m, 25926168, 8633494, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+44))
	m.StepsLeft = c - 1
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, i, d, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn4193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, f, b, k, g, l, h, e, n, i, o, p int32
	_ = n
	d = l1
	j = m.G0
	f = 32
	b = j - f
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(d)
	if uint32((d-f)&65535) <= 94 {
		k = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(k)
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(d)
		g = 40
	} else {
		g = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	l = m.G0
	h = 16
	e = l - h
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	m.StepsLeft = c - 1
	n = Fn1052(m, 25926168, 8633539, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+40))
	m.StepsLeft = c - 1
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, i, d, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn4194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, f, b, k, g, l, h, e, n, i, o, p int32
	_ = n
	d = l1
	j = m.G0
	f = 32
	b = j - f
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(d)
	if uint32((d-f)&65535) <= 94 {
		k = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(k)
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(d)
		g = 40
	} else {
		g = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	l = m.G0
	h = 16
	e = l - h
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	m.StepsLeft = c - 1
	n = Fn1052(m, 25926168, 8633451, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = c - 1
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, i, d, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn4197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, f, b, k, g, l, h, e, n, i, o, p int32
	_ = n
	d = l1
	j = m.G0
	f = 32
	b = j - f
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(d)
	if uint32((d-f)&65535) <= 94 {
		k = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(k)
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(d)
		g = 40
	} else {
		g = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	l = m.G0
	h = 16
	e = l - h
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	m.StepsLeft = c - 1
	n = Fn1052(m, 25926168, 8633405, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+68))
	m.StepsLeft = c - 1
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, i, d, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn4198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, f, b, k, g, l, h, e, n, i, o, p int32
	_ = n
	d = l1
	j = m.G0
	f = 32
	b = j - f
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(d)
	if uint32((d-f)&65535) <= 94 {
		k = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(k)
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(d)
		g = 40
	} else {
		g = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	l = m.G0
	h = 16
	e = l - h
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	m.StepsLeft = c - 1
	n = Fn1052(m, 25926168, 8633275, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+36))
	m.StepsLeft = c - 1
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, i, d, l2, l3)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn4199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, f, b, k, g, l, h, e, n, i, o, p int32
	_ = n
	d = l1
	j = m.G0
	f = 32
	b = j - f
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(d)
	if uint32((d-f)&65535) <= 94 {
		k = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(k)
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(d)
		g = 40
	} else {
		g = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	l = m.G0
	h = 16
	e = l - h
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	m.StepsLeft = c - 1
	n = Fn1052(m, 25926168, 8633208, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+72))
	m.StepsLeft = c - 1
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, i, d, l2, l3)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn4256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, f, q, r, g, h, i, j, s, t, k, o, u, c, l int32
	var v, w, d, n, x int32
	e = l1 << 1
	if 0 <= e|l1 {
		goto b
	}
	u = m.G0
	c = u - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8398187
	l = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, l, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	v = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn973(m, v, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = l
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = m.G0
	d = w - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8398187
	n = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, n, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	x = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn973(m, x, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = n
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(q) < uint32(e) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = (0-h)&7 + h
	j = i + e
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(s) < uint32(j))|base.B2i32(uint32(j) < uint32(h)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	if i != 0 {
		o = i
		goto e
	}
a:
	m.StepsLeft = b - 1
	t = Fn2611(m, f, e)
	a = m.M
	b = m.StepsLeft
	k = t
f:
	if k == 0 {
		goto c
	}
	o = k
e:
	m.StepsLeft = b
	return o
d:
	m.StepsLeft = b - 1
	r = Fn2612(m, f, e)
	a = m.M
	b = m.StepsLeft
	k = r
	goto f
}
func Fn4281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, g, i, j, k, D, E, l, F, e, n, G, d, H int32
	var c, h, I, t, J, u, v, o, p, w, K, L, q, N, x, r int32
	var y, O, z, s, P, A int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(B) <= 15 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = (0-i)&7 + i
	k = j + 16
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(D) < uint32(k))|base.B2i32(uint32(k) < uint32(i)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	if j != 0 {
		d = j
		goto b
	}
a:
	m.StepsLeft = b - 1
	E = Fn2611(m, f, 16)
	a = m.M
	b = m.StepsLeft
	l = E
f:
	if l != 0 {
		d = l
		goto b
	}
	F = m.G0
	e = F - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8402548
	n = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, n, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn973(m, G, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = n
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 25409020
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I == h {
		goto g
	}
	r = h
h:
	if r&21 != 4 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < y {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r | 16
c:
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b - 1
	C = Fn2612(m, f, 16)
	a = m.M
	b = m.StepsLeft
	l = C
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < t {
		goto j
	}
	u = 1
	v = t<<(uint(u)%32) | u
	m.StepsLeft = b - 1
	o = Fn4037(m, H, v)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < p {
		goto k
	}
	q = p
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + 1
	*(*int64)(unsafe.Add(a, uint32(o+q<<3))) = 4785070309113856
m:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = N ^ 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	r = x
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(J))) = 4785070309113856
	goto m
k:
	w = p << 3
	if w != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = L
	goto l
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, o, K, w)
	goto o
i:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y
	s = O
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(P) < 65536 {
		goto c
	}
	A = z - 1
	if A != 0 {
		z = A
		s = s + 8
		goto p
	}
	goto d
	goto d
}
func Fn4354(m *base.Module, l0 int32) int32 {
	a := m.M
	var c int64
	var d, e, b int32
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	switch int32(uint32(base.I32_wrap_i64(c))>>1)&255 - 100 {
	case 0:
		goto b
	default:
	case 5, 16:
		goto c
	case 6, 7, 8, 9, 10, 13:
		goto d
	case 11, 14:
		goto e
	case 12, 15:
		b = 0
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
e:
	b = 1
	goto a
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(c)>>9)))+15)))
	e = 2
	if uint32(d-e) < uint32(e) {
		b = 3
		goto a
	}
	switch d {
	case 0:
		goto g
	case 1:
		goto h
	default:
		goto f
	}
d:
	return 3
c:
	return 2
g:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
h:
	return 0
}
func Fn4357(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, c, h, i, j, e int32
	_ = h
	*(*int32)(unsafe.Add(a, _consts[73])) = 25412844
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	if d != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if f != 0 {
	} else {
		g = 25953516
		c = *(*int32)(unsafe.Add(a, _consts[76]))
		if c == g {
		} else {
			h = 25953520
			i = *(*int32)(unsafe.Add(a, _consts[77]))
			*(*int32)(unsafe.Add(a, uint32(i))) = c
			j = *(*int32)(unsafe.Add(a, _consts[77]))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
			e = 25953516
			*(*int32)(unsafe.Add(a, _consts[77])) = e
			*(*int32)(unsafe.Add(a, _consts[76])) = e
		}
	}
	m.StepsLeft = b
	return
}
func Fn4360(m *base.Module, l0 int32) {
	var K uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, f, r, s, N, O, P, g, c, t, Q, u, v, d, R, w int32
	var x, y, z, h, i, j, S, k, T, l, e, U, n, o, V, A int32
	var B, W, X, C, Y, Z, D, aa, ab, ac, ad, p, ae, af, E, ag int32
	var ah, F, G, ai, aj, H, ak, al, I, am, an, ao, ap, q, aq, ar int32
	var J, as int32
	_, _, _, _, _, _ = P, U, ae, ag, aq, as
	L = m.G0
	f = L - 16
	m.G0 = f
	m.StepsLeft = b - 1
	r = Fn1044(m, 25953488)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto d
	}
	V = m.G1
	A = 40
	*(*int32)(unsafe.Add(a, uint32(V+A))) = r
	B = 8530256
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+A)))
	m.StepsLeft = b - 1
	C = Fn927(m, X)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	if Y < 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Z = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	D = Z
f:
	aa = *(*int32)(unsafe.Add(a, _consts[45]))
	ab = *(*int32)(unsafe.Add(a, _consts[46]))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if ac == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ad = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	p = 25925896
	m.StepsLeft = b - 1
	ae = Fn985(m, B, ad, 1, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, p)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	af = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	E = 25925896
	m.StepsLeft = b - 1
	ag = Fn985(m, C, af, 1, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = ab
	*(*int32)(unsafe.Add(a, _consts[45])) = aa
	if base.B2i32(D == 0) == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ah = m.G1
	F = 40
	*(*int32)(unsafe.Add(a, uint32(ah+F))) = o
	G = 8530192
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai+F)))
	m.StepsLeft = b - 1
	H = Fn927(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, _consts[44]))
	if ak < 0 {
		goto k
	}
	m.StepsLeft = b - 1
	al = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	I = al
l:
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	an = *(*int32)(unsafe.Add(a, _consts[46]))
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if ao == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	ap = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	q = 25925896
	m.StepsLeft = b - 1
	aq = Fn985(m, G, ap, 1, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, q)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	ar = Fn1018(m, H)
	a = m.M
	b = m.StepsLeft
	J = 25925896
	m.StepsLeft = b - 1
	as = Fn985(m, H, ar, 1, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = an
	*(*int32)(unsafe.Add(a, _consts[45])) = am
	if base.B2i32(I == 0) == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = 15
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, l0, f+s)
	a = m.M
	b = m.StepsLeft
	P = 25953488
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[78]))
	t = c & 128
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	u = c & s
	if u == g {
		i = g
		j = g
		goto a
	}
	v = m.G1
	d = v + 52
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, _consts[80]))
	if R != w&1073741823 {
		n = 63
		goto b
	}
	if c&3 != 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[81]))
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = x - 1
	o = 0
p:
	if o != 0 {
		goto j
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return
b:
	o = n
	goto p
a:
	S = 25953492
q:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	T = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[80])), base.Ui32(k), base.Ui32(i)))
	if k != T {
		goto q
	}
	l = 0
	if base.B2i32(u == l)|base.B2i32(t == l) == l {
		goto r
	}
s:
	e = 0
	if base.B2i32(Q == e)&base.B2i32(e <= k) != 0 {
		n = e
		goto b
	}
	U = base.AtomicNotify(m, S, int32(0), int32(1))
	n = e
	goto b
c:
	if t != 0 {
		goto t
	}
u:
	y = w << 1 & (c << 29) >> 31 & 2147483647
	z = *(*int32)(unsafe.Add(a, _consts[82]))
	h = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	if h == v+124 {
		i = y
		j = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = z
	i = y
	j = d
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25953504
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
	goto s
e:
	D = 0
	goto f
h:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto i
k:
	I = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn4410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, t, u, p, v, k, w, q, r, x, f, y, c, g, i int32
	var z, l, A, B, C, D, E, F, G, H, I, J, n, K, h, L int32
	var N, O, j, P int32
	var Q, d, o int64
	s = m.G0
	e = s - 32
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(t) < uint32(u) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G0
	j = O - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.StepsLeft = b - 1
	P = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = P
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = e + 20
	m.StepsLeft = b - 1
	Fn4698(m, p, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn4943(m, l2, p, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	v = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	k = v - 1
	w = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	q = *(*int32)(unsafe.Add(a, uint32(w)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(r) <= uint32(k) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	f = x + k<<3
	y = m.G0
	c = y - 16
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(d) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(d)
	i = g & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+32))
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if A == 0 {
		goto b
	}
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(B)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if C == 1 {
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	Fn3508(m, H, g, J)
	a = m.M
	b = m.StepsLeft
b:
	o = *(*int64)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(f))) = o
	if uint64(o) < 18446743571198377984 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if n == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(d) {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, n, n, c+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 16
	m.G0 = e + 32
	m.StepsLeft = b
	return 1
f:
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+68))
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if E != G {
		goto b
	}
	goto g
c:
	if uint64(d) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if L != 1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == N {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, c+12)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d)&-1048576)))
	if K != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, k, v, w, l, x, q, r, y, f, z, d, g int32
	var i, A, n, B, C, D, E, F, G, H, I, J, K, o, L, h int32
	var N, O, P, j, Q int32
	var R, e, p int64
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(t) < uint32(u) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G0
	j = P - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	m.StepsLeft = b - 1
	Q = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = Q
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = c + 16
	m.StepsLeft = b - 1
	Fn4698(m, k, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn4943(m, l2, k, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	m.StepsLeft = b - 1
	v = Fn5161(m, c+8)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v) | -541165879296
	w = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	l = w - 1
	x = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	q = *(*int32)(unsafe.Add(a, uint32(x)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(r) <= uint32(l) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	f = y + l<<3
	z = m.G0
	d = z - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if B == 0 {
		goto b
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(C)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D == 1 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	Fn3508(m, I, g, K)
	a = m.M
	b = m.StepsLeft
b:
	p = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f))) = p
	if uint64(p) < 18446743571198377984 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&-1048576)))
	if o == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, o, o, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
f:
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if F != H {
		goto b
	}
	goto g
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if N != 1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == O {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if L != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, k, v, p, q, w, f, x, d, g, i, y int32
	var l, z, A, B, C, D, E, F, G, H, I, n, J, h, K, L int32
	var N, j, O int32
	var P, e, o int64
	_ = P
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(s) < uint32(t) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G0
	j = N - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.StepsLeft = b - 1
	O = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = O
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c))) = -523986010112
	u = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	k = u - 1
	v = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(q) <= uint32(k) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	f = w + k<<3
	x = m.G0
	d = x - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+32))
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if z == 0 {
		goto b
	}
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(A)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if B == 1 {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	Fn3508(m, G, g, I)
	a = m.M
	b = m.StepsLeft
b:
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = o
	if uint64(o) < 18446743571198377984 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if n == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, n, n, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
f:
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+68))
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if D != F {
		goto b
	}
	goto g
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if K != 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == L {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	J = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if J != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4693(m *base.Module, l0 int32) {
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
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4713(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, h, i, f, c, j, k, d, g, a int32
	e = 0
	if l0&7 != 0 {
		a = e
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if h == 0 {
			a = e
		} else {
			i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			f = *(*int32)(unsafe.Add(b, uint32(l0)))
			if f&64 != 0 {
				c = l0 + 8
			} else {
				c = i
			}
			if f&1024 != 0 {
				j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
				d = j
			} else {
				k = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
				d = k
			}
			if uint32((d-48)&65535) < 10 {
				a = 1
			} else {
				g = d - 45
				if 33 < uint32(g&65535) {
					a = 0
				} else {
					a = base.I32_wrap_i64(int64(base.Ui64(int64(8858370049)) >> (uint(base.I64_extend_i32_u(g)) % 64)))
				}
			}
		}
	}
	return a & 1
}
func Fn4769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, g, t, u, v, d, e, w, x, y, h, z, i, j int32
	var A, B, C, k, D, E, F, l, G, H, f, I, J, K, n, L int32
	var N, O, P, Q, o, c, R, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, l3, q, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	if l1 != l2 {
		goto b
	}
	p = l3
c:
	m.StepsLeft = b
	return p
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if g == l2 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u&64 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn11177(m, l0, l3, 0, 103)
	a = m.M
	b = m.StepsLeft
	d = g
	e = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, e, w, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	z = Fn11177(m, l0, e, 0, 103)
	a = m.M
	b = m.StepsLeft
	if h != l2 {
		d = h
		e = z
		goto d
	}
a:
	i = l0 + 16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == A {
		goto e
	}
	k = j
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 101
	*(*uint8)(unsafe.Add(a, uint32(k+D))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = F + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	f = l
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == f {
		goto h
	}
	n = f
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(n+L))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O + 1
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Q + o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c + o
	m.StepsLeft = b - 1
	Fn4706(m, l0, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), 5)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, c, R, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	p = c
	goto c
k:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = H
	goto g
e:
	m.StepsLeft = b - 1
	B = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = C
	goto f
l:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(P)
	goto j
h:
	m.StepsLeft = b - 1
	J = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = K
	goto i
}
func Fn4796(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var a, d int64
	var e, f, c int32
	var b float64
	a = *(*int64)(unsafe.Add(g, uint32(l0)))
	if a&-4294967296 == -541165879296 {
		goto b
	}
	e = 0
	if 18446743528248705023 < uint64(a) {
		c = e
		goto a
	}
	b = base.F64_reinterpret_i64(a)
	f = 0
	if base.B2i32(base.F64_ge(b, float64(-9.223372036854776e+18)) == f)|base.B2i32(9218868437227405311 < uint64(a&9223372036854775807))|(base.B2i32(base.F64_le(b, float64(9.223372036854775e+18)) == f)|base.F64_ne(b, base.F64_trunc(b))) != 0 {
		c = e
		goto a
	}
	d = base.I64_trunc_sat_f64_s(b)
c:
	*(*int64)(unsafe.Add(g, uint32(l1))) = d
	c = 1
a:
	return c
b:
	d = base.I64_extend32_s(a)
	goto c
}
func Fn4820(m *base.Module, l0 int32, l1 int64) int32 {
	d := m.M
	var a, b int32
	var c int64
	if 14 < uint32(l0) {
		goto a
	}
	a = int32(1) << (uint(l0) % 32)
	if a&27135 == 0 {
		goto b
	}
	if base.B2i32(l1&-17179869184 == -532575944704)|base.B2i32(uint64(l1) < 18446743536838639616) != 0 {
		goto c
	}
	c = l1 & -4294967296
	b = base.B2i32(c == -515396075520) | base.B2i32(c == -489626271744)
d:
	return b
a:
	*(*int32)(unsafe.Add(d, _consts[42])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if a&1536 == 0 {
		goto a
	}
	return base.B2i32(l1&-4294967296 == -493921239040)
c:
	b = 1
	goto d
}
func Fn4868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, c, i, v, e, j, d, k, w, x, y, l, z, A, B int32
	var n, C, D, h, E, F, G, o, H, I, J, K, L, f, p, N int32
	var O, P, q, Q, R, S, T, r, U, V, W, s, X, Y, Z int32
	var t int64
	g = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	if l2 != 121 {
		e = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	if i&224|base.B2i32(i&7 == 6) != 0 {
		e = g
		goto a
	}
	t = int64(*(*uint32)(unsafe.Add(a, uint32(l3+32))))
	if t == 0 {
		e = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t))+8))
	e = base.B2i32(v&15 == 6)
a:
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	d = l0 + 16
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == w {
		goto b
	}
	l = k
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = 252
	*(*uint8)(unsafe.Add(a, uint32(l+z))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	h = n
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == h {
		goto e
	}
	o = h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(o+H))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J + 1
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == N {
		goto h
	}
	q = p
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = int32(uint32(f)>>17)&32640 | (int32(uint32(f)>>10)&4194240 | (int32(uint32(f)>>3)&536870880 | f))
	*(*uint8)(unsafe.Add(a, uint32(q+Q))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + 1
j:
	m.StepsLeft = b - 1
	Fn4709(m, d, l5)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == U {
		goto k
	}
	s = r
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(s+X))) = uint8(e)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y + 1
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = D
	goto d
b:
	m.StepsLeft = b - 1
	x = Fn1773(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = y
	goto c
o:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(K)
	goto g
e:
	m.StepsLeft = b - 1
	F = Fn1773(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = G
	goto f
p:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(T)
	goto j
h:
	m.StepsLeft = b - 1
	O = Fn1773(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = P
	goto i
q:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto m
k:
	m.StepsLeft = b - 1
	V = Fn1773(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = W
	goto l
}
func Fn4925(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, H, n, p, I, c, J, g, K, h, q, r, s, L, t, N int32
	var O, P, Q, i, j, u, v, w, R, x, S, T, U, V, k, l int32
	var y, z, A, W, B, X, Y, Z, d, C, e, D, f, E, F, G int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l0)))
		n = H
		p = o << 2
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			I = *(*int32)(unsafe.Add(a, uint32(n)))
			m.StepsLeft = b - 1
			c = Fn4915(m, I)
			a = m.M
			b = m.StepsLeft
			if c != 0 {
				J = m.G0
				g = J - 16
				m.G0 = g
				*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
				K = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if K != 0 {
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						h = *(*int32)(unsafe.Add(a, uint32(c)))
						q = 0
						*(*int32)(unsafe.Add(a, uint32(c))) = q
						r = *(*int32)(unsafe.Add(a, uint32(h)))
						*(*int32)(unsafe.Add(a, uint32(h))) = q
						s = *(*int32)(unsafe.Add(a, uint32(c)))
						*(*int32)(unsafe.Add(a, uint32(c))) = r
						if s != 0 {
							m.StepsLeft = b - 1
							Fn2133(m, s)
							a = m.M
							b = m.StepsLeft
							L = *(*int32)(unsafe.Add(a, uint32(c)))
							t = L
						} else {
							t = r
						}
						if t == 0 {
							*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
						} else {
						}
						N = *(*int32)(unsafe.Add(a, uint32(c)+36))
						O = *(*int32)(unsafe.Add(a, uint32(h)+8))
						*(*int32)(unsafe.Add(a, uint32(c)+36)) = N + (h - O)
						*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
						m.StepsLeft = b - 1
						Fn2133(m, h)
						a = m.M
						b = m.StepsLeft
						P = *(*int32)(unsafe.Add(a, uint32(c)+4))
						if P != 0 {
							continue
						}
						break
						break
					}
				} else {
				}
				Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
				if Q != 0 {
					i = c + 8
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						j = *(*int32)(unsafe.Add(a, uint32(i)))
						u = 0
						*(*int32)(unsafe.Add(a, uint32(i))) = u
						v = *(*int32)(unsafe.Add(a, uint32(j)))
						*(*int32)(unsafe.Add(a, uint32(j))) = u
						w = *(*int32)(unsafe.Add(a, uint32(i)))
						*(*int32)(unsafe.Add(a, uint32(i))) = v
						if w != 0 {
							m.StepsLeft = b - 1
							Fn2133(m, w)
							a = m.M
							b = m.StepsLeft
							R = *(*int32)(unsafe.Add(a, uint32(i)))
							x = R
						} else {
							x = v
						}
						if x == 0 {
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
						} else {
						}
						S = *(*int32)(unsafe.Add(a, uint32(c)+36))
						T = *(*int32)(unsafe.Add(a, uint32(j)+8))
						*(*int32)(unsafe.Add(a, uint32(c)+36)) = S + (j - T)
						*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
						m.StepsLeft = b - 1
						Fn2133(m, j)
						a = m.M
						b = m.StepsLeft
						U = *(*int32)(unsafe.Add(a, uint32(c)+12))
						if U != 0 {
							continue
						}
						break
						break
					}
				} else {
				}
				V = *(*int32)(unsafe.Add(a, uint32(c)+20))
				if V != 0 {
					k = c + 16
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						l = *(*int32)(unsafe.Add(a, uint32(k)))
						y = 0
						*(*int32)(unsafe.Add(a, uint32(k))) = y
						z = *(*int32)(unsafe.Add(a, uint32(l)))
						*(*int32)(unsafe.Add(a, uint32(l))) = y
						A = *(*int32)(unsafe.Add(a, uint32(k)))
						*(*int32)(unsafe.Add(a, uint32(k))) = z
						if A != 0 {
							m.StepsLeft = b - 1
							Fn2133(m, A)
							a = m.M
							b = m.StepsLeft
							W = *(*int32)(unsafe.Add(a, uint32(k)))
							B = W
						} else {
							B = z
						}
						if B == 0 {
							*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
						} else {
						}
						X = *(*int32)(unsafe.Add(a, uint32(c)+36))
						Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
						*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + (l - Y)
						*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
						m.StepsLeft = b - 1
						Fn2133(m, l)
						a = m.M
						b = m.StepsLeft
						Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
						if Z != 0 {
							continue
						}
						break
						break
					}
				} else {
				}
				m.G0 = g + 16
				d = *(*int32)(unsafe.Add(a, uint32(c)+16))
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
				if d != 0 {
					if d != 0 {
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
						C = *(*int32)(unsafe.Add(a, uint32(d)))
						*(*int32)(unsafe.Add(a, uint32(d))) = 0
						if C != 0 {
							m.StepsLeft = b - 1
							Fn2133(m, C)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						m.StepsLeft = b - 1
						Fn1062(m, d)
						a = m.M
						b = m.StepsLeft
					} else {
					}
				} else {
				}
				e = *(*int32)(unsafe.Add(a, uint32(c)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
				if e != 0 {
					if e != 0 {
						*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
						D = *(*int32)(unsafe.Add(a, uint32(e)))
						*(*int32)(unsafe.Add(a, uint32(e))) = 0
						if D != 0 {
							m.StepsLeft = b - 1
							Fn2133(m, D)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						m.StepsLeft = b - 1
						Fn1062(m, e)
						a = m.M
						b = m.StepsLeft
					} else {
					}
				} else {
				}
				f = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
				if f != 0 {
					if f != 0 {
						*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
						E = *(*int32)(unsafe.Add(a, uint32(f)))
						*(*int32)(unsafe.Add(a, uint32(f))) = 0
						if E != 0 {
							m.StepsLeft = b - 1
							Fn2133(m, E)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						m.StepsLeft = b - 1
						Fn1062(m, f)
						a = m.M
						b = m.StepsLeft
					} else {
					}
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			F = 4
			G = p - F
			if G != 0 {
				n = n + F
				p = G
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
func Fn4931(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, h, i, j, d, k, l, b, n, o, f, p, g int32
	e = l0 & 3
	if 2 <= uint32(e) {
		goto a
	}
	d = l0 & -4
	k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if k&1 != 0 {
		goto b
	}
	b = d
c:
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	if n&1 != 0 {
		goto d
	}
	f = b
e:
	p = *(*int32)(unsafe.Add(a, uint32(f+32)))
	g = p
f:
	return g
g:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if e == 3 {
		goto g
	}
	c = l0 & -4
	h = 0
	i = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	if i&1 == h {
		g = c
		goto f
	}
	j = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	return j & -8
b:
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	b = l & -8
	goto c
d:
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	f = o & -8
	goto e
}
func Fn4937(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, aJ, i, aK, aL, aM, aN, T, aO, aP, q, U, r, aQ, aR, aS int32
	var s, aT, aU, j, aV, aW, V, aX, t, aY, W, aZ, f, X, a0, k int32
	var a1, a2, a3, a4, Y, a5, a6, u, Z, v, a7, a8, a9, w, ba, bb int32
	var l, bc, bd, aa, be, x, bf, ab, bg, h, y, ac, z, bh, d, bi int32
	var ad, ae, g, af, A, B, ag, C, ah, ai, aj, D, ak, bj, E, al int32
	var am, bk, F, G, an, b, n, bl, ao, ap, bm, aq, bn, ar, bo, H int32
	var o, as, I, e, at, au, J, av, K, aw, bp, ax, bq, br, ay, az int32
	var aA, L, N, aB, O, aC, aD, aE, aF, bs, bt, p, bu, bv, bw, P int32
	var aG, aH, bx, by, bz, Q, bA, bB, R, bC, bD int32
	var aI int64
	_, _ = bz, bD
	S = m.G0
	m.G0 = S + -64
	aJ = m.G0
	i = aJ - 16
	m.G0 = i
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aK == 7 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	T = i + 12
	m.StepsLeft = c - 1
	aO = Fn4930(m, l0, T)
	a = m.M
	c = m.StepsLeft
	if aO != 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	U = q & 3
	if 2 <= uint32(U) {
		goto k
	}
	s = q & -4
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if aT&1 != 0 {
		goto l
	}
	j = s
m:
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if aV&1 != 0 {
		goto n
	}
	V = j
o:
	aX = *(*int32)(unsafe.Add(a, uint32(V+32)))
	t = aX
b:
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	W = aY&-4 + 28
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	f = aZ
q:
	m.G0 = i + 16
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X == 0 {
		goto r
	}
	an = X
s:
	b = S + -56
	n = 0
	bl = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ap = ao + f
	bm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + (bm - ao)
	aq = bl + ap
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	bn = *(*int32)(unsafe.Add(a, uint32(f)+72))
	ar = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(bn)>>(uint(ar)%32)) + 1
	bo = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(bo) >> (uint(ar) % 32))
	H = n
	o = aq + 4
	as = n
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o - 3
	I = 1
	e = o + I
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	au = int32(int64(int32(uint32(at)>>(uint(I)%32))<<(uint(H)%32)) | int64(as))
	if at&I != 0 {
		H = H + 7
		o = e
		as = au
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	J = e - 3
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(av)
	if av == 0 {
		goto u
	}
	aw = e - 2
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ax = e - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = e
	az = br
v:
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(az)
	aA = 0
	L = ay
	N = aA
	aB = aA
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = 1
	aC = L + O
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aE = int32(int64(int32(uint32(aD)>>(uint(O)%32))<<(uint(N)%32)) | int64(aB))
	if aD&O != 0 {
		L = aC
		N = N + 7
		aB = aE
		goto w
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bs)
	bt = m.G0
	p = bt - 16
	m.G0 = p
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bu == 7 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	m.StepsLeft = c - 1
	bv = Fn4930(m, l0, p+12)
	a = m.M
	c = m.StepsLeft
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aG = P & 3
	if 2 <= uint32(aG) {
		goto y
	}
	Q = P & -4
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if bA&1 != 0 {
		goto z
	}
	R = Q
A:
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if bC&1 != 0 {
		goto B
	}
a:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, _consts[42])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+120))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	f = aN
	goto q
j:
	W = T
	goto p
k:
	if U == 3 {
		goto C
	}
	r = q & -4
	aQ = 0
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if aR&1 == aQ {
		t = r
		goto b
	}
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	t = aS & -8
	goto b
l:
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	j = aU & -8
	goto m
n:
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	V = aW & -8
	goto o
c:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8613057
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a1 == 7 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	Y = k + 12
	m.StepsLeft = c - 1
	a5 = Fn4930(m, l0, Y)
	a = m.M
	c = m.StepsLeft
	if a5 != 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Z = u & 3
	if 2 <= uint32(Z) {
		goto F
	}
	w = u & -4
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if ba&1 != 0 {
		goto G
	}
	l = w
H:
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if bc&1 != 0 {
		goto I
	}
	aa = l
J:
	be = *(*int32)(unsafe.Add(a, uint32(aa+32)))
	x = be
d:
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = bf&-4 + 28
K:
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	h = bg
L:
	m.G0 = k + 16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+44))
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(y) < uint32(z) {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if uint32(z+bh) < uint32(y) {
		goto c
	}
	d = y - z
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = bi - ad
	if 7 < uint32(ae) {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8609697
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+120))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	h = a4
	goto L
E:
	ab = Y
	goto K
F:
	if Z == 3 {
		goto N
	}
	v = u & -4
	a7 = 0
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if a8&1 == a7 {
		x = v
		goto d
	}
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	x = a9 & -8
	goto d
G:
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	l = bb & -8
	goto H
I:
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	aa = bd & -8
	goto J
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	an = G
	goto s
f:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8611635
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8583952
	base.Wasm_trap_unreachable()
	for {
	}
M:
	g = h + ad
	af = int32(uint32(ae) >> 3)
	if af == 1 {
		goto O
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(d) < uint32(A) {
		goto g
	}
	B = af - 1
	ag = *(*int32)(unsafe.Add(a, uint32(g+B<<3)))
	if uint32(ag) < uint32(d) {
		goto g
	}
	C = base.I32_div_u_s((d-A)*B, ag-A)
	ah = g + C<<3
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == d {
		F = ah
		goto h
	}
	if uint32(ai) <= uint32(d) {
		goto P
	}
	E = C
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if E == 0 {
		goto f
	}
	al = E - 1
	am = g + al<<3
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	if bk != d {
		E = al
		goto Q
	}
	F = am
h:
	G = F
	goto e
O:
	G = g
	goto e
P:
	aj = C
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = aj + 1
	if uint32(B) < uint32(D) {
		goto f
	}
	ak = g + D<<3
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bj != d {
		aj = D
		goto R
	}
	F = ak
	goto h
u:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(K)
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(K)
	ay = J
	az = K
	goto v
S:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto a
y:
	if aG == 3 {
		goto S
	}
	aH = P & -4
	bx = 0
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	if by&1 == bx {
		goto a
	}
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	goto a
z:
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	R = bB & -8
	goto A
B:
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	goto a
}
func Fn4963(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, c, D, i, E, j, k, l, f, F, n, o, p, G, q int32
	var r, s, g, H, t, u, v, w, I, x, y, z, h, J, A, B int32
	var N, O, P, Q, R, K, C, S, e int32
	_ = S
	L = m.G0
	d = L - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn926(m, l0)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto g
	}
b:
	e = l1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
g:
	D = 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if base.B2i32(i == 0)|base.B2i32(i != E) != 0 {
		n = i
		o = E
		goto c
	}
	j = c + 1
	k = 8500504
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f == 0 {
		n = f
		o = l
		goto c
	}
	F = 1
	if f == l {
		j = j + F
		k = k + F
		goto h
	}
	n = f
	o = l
c:
	if n-o == 0 {
		e = D
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if base.B2i32(p == 0)|base.B2i32(p != G) != 0 {
		t = p
		u = G
		goto d
	}
	q = c + 1
	r = 8444137
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if g == 0 {
		t = g
		u = s
		goto d
	}
	H = 1
	if g == s {
		q = q + H
		r = r + H
		goto i
	}
	t = g
	u = s
d:
	if t-u == 0 {
		e = D
		goto a
	}
	v = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if base.B2i32(w == v)|base.B2i32(w != I) != 0 {
		A = w
		B = I
		goto e
	}
	x = c + 1
	y = 8505039
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if h == 0 {
		A = h
		B = z
		goto e
	}
	J = 1
	if h == z {
		x = x + J
		y = y + J
		goto j
	}
	A = h
	B = z
e:
	if A-B == 0 {
		e = v
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N != 110 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if O != 111 {
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if P == 0 {
		e = v
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	Q = *(*int32)(unsafe.Add(a, _consts[33]))
	R = m.G0
	K = 16
	C = R - K
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	m.StepsLeft = b - 1
	S = Fn1052(m, Q, 8637328, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + K
	goto b
	goto b
}
func Fn4971(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, F, g, G, h, p, q, r, H, s, I, J, K, L, i int32
	var j, t, u, v, N, w, O, P, Q, R, k, l, x, y, z, S int32
	var A, T, U, V, d, B, e, C, f, D, n, E int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, o)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = l0 + 8
	F = m.G0
	g = F - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			p = 0
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			q = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = p
			r = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = q
			if r != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, r)
				a = m.M
				b = m.StepsLeft
				H = *(*int32)(unsafe.Add(a, uint32(c)))
				s = H
			} else {
				s = q
			}
			if s == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
			} else {
			}
			I = *(*int32)(unsafe.Add(a, uint32(c)+36))
			J = *(*int32)(unsafe.Add(a, uint32(h)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = I + (h - J)
			*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, h)
			a = m.M
			b = m.StepsLeft
			K = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if K != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 0 {
		i = l0 + 16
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
				N = *(*int32)(unsafe.Add(a, uint32(i)))
				w = N
			} else {
				w = u
			}
			if w == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
			} else {
			}
			O = *(*int32)(unsafe.Add(a, uint32(c)+36))
			P = *(*int32)(unsafe.Add(a, uint32(j)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = O + (j - P)
			*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, j)
			a = m.M
			b = m.StepsLeft
			Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if Q != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R != 0 {
		k = l0 + 24
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			x = 0
			*(*int32)(unsafe.Add(a, uint32(k))) = x
			y = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l))) = x
			z = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = y
			if z != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, z)
				a = m.M
				b = m.StepsLeft
				S = *(*int32)(unsafe.Add(a, uint32(k)))
				A = S
			} else {
				A = y
			}
			if A == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
			} else {
			}
			T = *(*int32)(unsafe.Add(a, uint32(c)+36))
			U = *(*int32)(unsafe.Add(a, uint32(l)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = T + (l - U)
			*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, l)
			a = m.M
			b = m.StepsLeft
			V = *(*int32)(unsafe.Add(a, uint32(c)+20))
			if V != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = g + 16
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	if d != 0 {
		if d != 0 {
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
			B = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = 0
			if B != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, B)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if e != 0 {
		if e != 0 {
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
			C = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			if C != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, C)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if f != 0 {
		if f != 0 {
			*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
			D = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = 0
			if D != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, D)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	if n != 0 {
		E = *(*int32)(unsafe.Add(a, uint32(n)+4))
		if E != 8 {
			m.StepsLeft = b - 1
			Fn1062(m, E)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		Fn1062(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn4985(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, n, o, c, p, f, q, g, h, r, s, i, t, u, j int32
	var v, w, x, y, d, z, A, k, B int32
	_, _, _ = p, z, B
	l = int32(*(*uint8)(unsafe.Add(b, _consts[87])))
	if l == 1 {
		m.StepsLeft = a - 1
		Fn4913(m, 25954120)
		b = m.M
		a = m.StepsLeft
		e = *(*int32)(unsafe.Add(b, _consts[88]))
		if e != 0 {
			n = int32(*(*uint8)(unsafe.Add(b, _consts[89])))
			if n == 1 {
				m.StepsLeft = a - 1
				Fn964(m, e)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(b, _consts[88])) = 0
		} else {
		}
		o = 0
		*(*uint8)(unsafe.Add(b, _consts[87])) = uint8(o)
	} else {
	}
	c = *(*int32)(unsafe.Add(b, _consts[90]))
	p = base.B2i32(128 < c)
	if 128 < c {
		f = 28
	} else {
		f = 0
	}
	if 128 < c {
		q = m.G1
		g = 40
		*(*int32)(unsafe.Add(b, uint32(q+g))) = f
		h = 8529987
		r = m.G1
		s = *(*int32)(unsafe.Add(b, uint32(r+g)))
		m.StepsLeft = a - 1
		i = Fn927(m, s)
		b = m.M
		a = m.StepsLeft
		t = *(*int32)(unsafe.Add(b, _consts[44]))
		if t < 0 {
			j = 0
		} else {
			m.StepsLeft = a - 1
			u = Fn1027(m, 25925896)
			b = m.M
			a = m.StepsLeft
			j = u
		}
		v = *(*int32)(unsafe.Add(b, _consts[45]))
		w = *(*int32)(unsafe.Add(b, _consts[46]))
		x = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
		if x == 0 {
		} else {
			m.StepsLeft = a - 1
			y = Fn1018(m, h)
			b = m.M
			a = m.StepsLeft
			d = 25925896
			m.StepsLeft = a - 1
			z = Fn985(m, h, y, 1, d)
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
		A = Fn1018(m, i)
		b = m.M
		a = m.StepsLeft
		k = 25925896
		m.StepsLeft = a - 1
		B = Fn985(m, i, A, 1, k)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn976(m, 10, k)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, _consts[46])) = w
		*(*int32)(unsafe.Add(b, _consts[45])) = v
		if base.B2i32(j == 0) == 0 {
			m.StepsLeft = a - 1
			Fn1028(m, 25925896)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[42])) = 8605839
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.StepsLeft = a
		return
	}
}
func Fn5003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, e, j, k, l int32
	var d int64
	f = m.G0
	b = f - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b | 4
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = c - 1
	e = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, b+16)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
		*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(base.B2i32(j != 0))
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	m.G0 = b + 48
	m.StepsLeft = c
	return e
}
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, j, e, k, g, l, n, o, h, i, p, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(e == 25515568)|base.B2i32(e == 25515592) != 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if k&48 == 0 {
		goto c
	}
	h = 8429958
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i == 0 {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if p == 0 {
		c = h
		goto a
	}
b:
	c = 8471581
a:
	m.StepsLeft = b
	return c
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+132))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto b
	}
	c = 8429958
	goto a
}
func Fn5094(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, o, p, q, e, j, r, f, g, s, k, l, t int32
	var n int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(o) < uint32(i+d) {
		goto a
	}
	e = i
b:
	if d != 0 {
		goto c
	}
	n = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + d
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b - 1
	p = Fn1084(m, c, d)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(c)+8))
		e = q
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	j = 2
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = r + e<<(uint(j)%32)
	g = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	k = 4
	l = g + k
	if uint32(l) < uint32(h+d<<(uint(j)%32)) {
		f = f + k
		g = l
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = t
	goto d
}
func Fn5095(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, j, f, g, k, l, c, n int32
	_ = n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h&1 != 0 {
		e = 1
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i + e
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = 1
	g = j - f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l != 0 {
		c = f << (uint(32-k) % 32)
	} else {
		c = 0
	}
	if base.B2i32(uint32(c) < 5)|base.B2i32(uint32(int32(uint32(c)>>2)) < uint32(g)) == 0 {
		m.StepsLeft = b - 1
		n = Fn1442(m, l0+16, int32(uint32(c)>>1), 0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn5117(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, h, d, i, j, k, f, l, n, o, g, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(d != 25515568)&base.B2i32(d != 25515592) == 0 {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
		m.StepsLeft = b
		return i & 1
	}
	if d == 25455664 {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
		m.StepsLeft = b
		return j & 1
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if k&48 == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c)+8))
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+136))
		m.StepsLeft = b - 1
		o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, c)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return o
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		m.StepsLeft = b
		return 0
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b
	return base.B2i32(p != 0)
}
func Fn5136(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, j, k, c, l, f, n, g, o, p, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if d == e {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = *(*int32)(unsafe.Add(a, uint32(h)+112))
		j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
		k = *(*int32)(unsafe.Add(a, uint32(j)+448))
		m.StepsLeft = b
		return k
	}
	if 1073741823 <= uint32(d-e) {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(c)+160))
		f = 1
		*(*int32)(unsafe.Add(a, uint32(c)+160)) = l + f
		m.StepsLeft = b - 1
		Fn11038(m, c, 129, 0, f)
		a = m.M
		b = m.StepsLeft
		n = *(*int32)(unsafe.Add(a, uint32(c)+160))
		*(*int32)(unsafe.Add(a, uint32(c)+160)) = n - 1
		m.StepsLeft = b
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if o == 1 {
		m.StepsLeft = b - 1
		p = Fn5137(m, l0, g, 0)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return p
	}
	m.StepsLeft = b - 1
	q = Fn5138(m, l0, g, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return q
}
func Fn5145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, e, g, h, i, j, d, k, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f - e
	if uint32(c-g) <= uint32(l2) {
		goto a
	}
	l = f
b:
	if l2 != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n + l2
	m.StepsLeft = b
	return 1
a:
	h = 32
	if uint32(l2) <= uint32(h) {
		goto e
	}
	i = l2
f:
	j = c + i
	m.StepsLeft = b - 1
	d = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	k = d + g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	l = k
	goto b
e:
	i = h
	goto f
g:
	m.StepsLeft = b
	return 0
h:
	base.MemoryCopy(m, d, e, c)
	goto i
c:
	base.MemoryCopy(m, l, l1, l2)
	goto d
}
func Fn5298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, l, n, o, h, p, w, x, y, q, z, c, A, r, s int32
	var f, B, i, e, j, C, D, t, u, E, F, G, H, I, J, k int32
	var g int32
	v = m.G0
	d = v - 16
	m.G0 = d
	if l1 < 0 {
		l = 0
		m.StepsLeft = b - 1
		Fn11038(m, l0, 33, l, 1)
		a = m.M
		b = m.StepsLeft
		g = l
	} else {
		if l2 < 0 {
			n = 0
			m.StepsLeft = b - 1
			Fn11038(m, l0, 33, n, 1)
			a = m.M
			b = m.StepsLeft
			g = n
		} else {
			if uint32(l2) < uint32(l1) {
				o = 0
				m.StepsLeft = b - 1
				Fn11038(m, l0, 625, o, 1)
				a = m.M
				b = m.StepsLeft
				g = o
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
				h = d + 12
				m.StepsLeft = b - 1
				Fn5299(m, d+4, l0, l1, l2, l3)
				a = m.M
				b = m.StepsLeft
				p = *(*int32)(unsafe.Add(a, uint32(d)+4))
				w = *(*int32)(unsafe.Add(a, uint32(d)+12))
				x = *(*int32)(unsafe.Add(a, uint32(w)+88))
				y = *(*int32)(unsafe.Add(a, uint32(x)+796))
				if y == 0 {
					g = p
				} else {
					q = 0
					z = m.G0
					c = z - 16
					m.G0 = c
					A = *(*int32)(unsafe.Add(a, uint32(h)))
					r = *(*int32)(unsafe.Add(a, uint32(A)+88))
					s = *(*int32)(unsafe.Add(a, uint32(r)+248))
					*(*int32)(unsafe.Add(a, uint32(r)+248)) = q
					if s == q {
					} else {
						f = *(*int32)(unsafe.Add(a, uint32(h)))
						B = *(*int32)(unsafe.Add(a, uint32(f)+1100))
						if 1 < B {
						} else {
							i = *(*int32)(unsafe.Add(a, uint32(f)+160))
							*(*int32)(unsafe.Add(a, uint32(f)+160)) = i + 1
							e = *(*int32)(unsafe.Add(a, uint32(h)))
							j = *(*int32)(unsafe.Add(a, uint32(e)+84))
							C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1304)))
							if C != 0 {
								k = i
							} else {
								D = *(*int32)(unsafe.Add(a, uint32(e)+1100))
								if D == 4 {
									k = i
								} else {
									t = 1
									*(*uint8)(unsafe.Add(a, uint32(j)+1304)) = uint8(t)
									u = 12
									*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + u
									*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
									E = *(*int32)(unsafe.Add(a, uint32(e)+12))
									*(*int32)(unsafe.Add(a, uint32(e)+12)) = c + 4
									*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
									F = *(*int32)(unsafe.Add(a, uint32(e)+88))
									m.StepsLeft = b - 1
									Fn5501(m, F, e, c+u)
									a = m.M
									b = m.StepsLeft
									G = *(*int32)(unsafe.Add(a, uint32(c)+4))
									H = *(*int32)(unsafe.Add(a, uint32(c)+8))
									*(*int32)(unsafe.Add(a, uint32(G))) = H
									I = 0
									*(*uint8)(unsafe.Add(a, uint32(j)+1304)) = uint8(I)
									J = *(*int32)(unsafe.Add(a, uint32(f)+160))
									k = J - t
								}
							}
							*(*int32)(unsafe.Add(a, uint32(f)+160)) = k
						}
					}
					m.G0 = c + 16
					g = p
				}
			}
		}
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return g
}
func Fn5315(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, t, g, d, j, u, k, v, w, x, y, z, A, b, h, B int32
	var l, C, n, o, D, E, p, q, F, G, f, e, H, I, i, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(g == 25454080)|base.B2i32(g == 25454032)|base.B2i32(g == 25454056) != 0 {
		goto c
	}
	d = l0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if u&48 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if v != 25437567 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+672))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if x == z {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if A != 0 {
		f = 0
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if b == 0 {
		f = b
		goto a
	}
	h = b & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != 0 {
		f = b
		goto a
	}
	l = h - -64
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(b)>>6)&16380-256)))))
	n = int32(uint32(b) >> 3)
	if int32(uint32(C)>>(uint(n)%32))&1 != 0 {
		f = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+32))
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if D != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if E == 1 {
		f = b
		goto a
	}
	p = 1
	q = n&131071 + p
	F = 0
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(q)>>3)&32764-256)))))
	if int32(uint32(G)>>(uint(q)%32))&p == F {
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
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	r = base.B2i32(i == 25454080) | (base.B2i32(i == 25454032) | base.B2i32(i == 25454056))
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
func Fn5317(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, i, a, d, e, f, c, j, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	a = *(*int32)(unsafe.Add(b, uint32(i)))
	if base.B2i32(uint32(a) < 25493792)|base.B2i32(25494656 <= uint32(a)) != 0 {
		goto a
	}
	d = 25494368
	if uint32(a) < uint32(d) {
		goto b
	}
	e = d
c:
	if uint32(a) < 25494080 {
		goto d
	}
	f = e
e:
	c = base.I32_div_s(a-f, int32(24))
	if base.B2i32(14 < uint32(c))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(c)%32))&1 == 0) != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[93])))
	g = j
g:
	return g
f:
	*(*int32)(unsafe.Add(b, _consts[42])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = 1
	goto g
b:
	e = 25494080
	goto c
d:
	f = 25493792
	goto e
}
func Fn5319(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, g, h, d, i, j, k, l, a int32
	var e, f int64
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g-16))))
	if h&8 != 0 {
		a = c
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(l0+16)))
	if e&-4294967296 == -515396075520 {
		a = c
		goto a
	}
	d = base.I32_wrap_i64(e)
	if d == 0 {
		a = c
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(d+40)))
	if base.B2i32(f&8 == 0) == 0 {
		goto b
	}
	if f&16 == 0 {
		a = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	if i != 0 {
		a = c
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0+32)))
	if j != 0 {
		a = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0+56)))
	if k != 0 {
		a = 1
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0 - -64)))
	a = base.B2i32(l != 0)
a:
	return a
b:
	return 1
}
func Fn5327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, h, i, e, f, j, k, l int32
	var n int64
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(h+48)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	e = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 != 0 {
		f = l2 + d
	} else {
		f = 8637704
	}
	m.StepsLeft = c - 1
	j = Fn6975(m, l0, b+e, f)
	a = m.M
	c = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	m.G0 = b + 16
	m.StepsLeft = c
	return j
}
func Fn5335(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, t, b, u, v, w, x, y, z, f, A, d, g, B, C, D int32
	var E, F, i, e, j, G, H, k, l, n, I, o, J, K, L, p int32
	var q, r, s, N, O int32
	h = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(u)+72))
	x = *(*int32)(unsafe.Add(a, uint32(w+56)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	f = b + 4
	A = m.G0
	d = A - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if g == h {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	D = *(*int32)(unsafe.Add(a, uint32(C+56)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if g != E {
		goto a
	}
	m.StepsLeft = c - 1
	F = Fn5435(m, l0, f)
	a = m.M
	c = m.StepsLeft
	s = F
b:
	m.G0 = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	m.G0 = b + 32
	m.StepsLeft = c
	return s
c:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 45 {
		goto d
	}
	e = i
e:
	if base.B2i32(28 <= uint32(e))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(e)%32))&1 == 0) != 0 {
		goto c
	}
	j = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[67])))
	m.StepsLeft = c - 1
	k = Fn5881(m, l0, 25377512, G, g, H, j)
	a = m.M
	c = m.StepsLeft
	l = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	if k != 0 {
		goto f
	}
	p = j
	q = n
	r = l
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	s = p
	goto b
d:
	e = 2
	goto e
f:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	m.StepsLeft = c - 1
	J = Fn1633(m, l0, e, base.B2i32(I != o), d+12, o)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = J
	q = L
	r = K
	goto g
}
func Fn5416(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, g, h, c, d, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25455728
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if f == 1 {
		goto b
	}
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if h != 0 {
		goto a
	}
	c = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == c {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
a:
	m.StepsLeft = b
	return l0
d:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5417(m, l0, e+88)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn5442(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, d, h, k, l, n, i, o, p, q, f, j, r, s int32
	var t int32
	e = 0
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == e {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != 1 {
		goto b
	}
	j = e
c:
	r = int32(*(*uint16)(unsafe.Add(b, uint32(g+j<<1))))
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+20))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, l0, r)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
b:
	d = g
	h = e
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+20))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, k)
	b = m.M
	a = m.StepsLeft
	i = 2
	o = int32(*(*uint16)(unsafe.Add(b, uint32(d+i))))
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+20))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, o)
	b = m.M
	a = m.StepsLeft
	f = h + i
	if c&-2 != f {
		d = d + 4
		h = f
		goto d
	}
	if c&1 == 0 {
		goto a
	}
	j = f
	goto c
}
func Fn5472(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, h, e int64
	var c, n, f, i, j, o, p, q, r, k, g, s, t, u int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[68]))))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&160 == 128 {
		if f&8 != 0 {
			i = 52
		} else {
			i = 76
		}
		j = *(*int32)(unsafe.Add(a, uint32(c+i)))
		m.StepsLeft = b - 1
		o = m.T0[l1].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		b = m.StepsLeft
		p = *(*int32)(unsafe.Add(a, uint32(j)+8))
		m.StepsLeft = b - 1
		q = m.T0[l1].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		b = m.StepsLeft
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		h = base.I64_extend_i32_u(o + q)
		k = r
	} else {
		h = d
		k = f
	}
	if k&64 == 0 {
		e = d
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)+40))
		if g == 0 {
			e = d
		} else {
			m.StepsLeft = b - 1
			s = m.T0[l1].(func(*base.Module, int32) int32)(m, g)
			a = m.M
			b = m.StepsLeft
			t = *(*int32)(unsafe.Add(a, uint32(g)+24))
			m.StepsLeft = b - 1
			u = m.T0[l1].(func(*base.Module, int32) int32)(m, t)
			a = m.M
			b = m.StepsLeft
			e = base.I64_extend_i32_u(s + u)
		}
	}
	m.StepsLeft = b
	return l + h + e
}
func Fn5500(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, k, f, g, h, l, c, n, o, p int32
	var q int64
	_, _ = k, p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if e != 0 {
			i = *(*int32)(unsafe.Add(a, uint32(l0)))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
			k = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(int32(8)<<(uint(32-j)%32))))
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q&-256 + 286
		m.StepsLeft = b
		return
	}
	g = d << 2
	if 12 <= uint32(g) {
		h = 1
		l = base.I32_div_u_s(g|2, int32(3))
		c = h << (uint(0-base.I32_clz(l-h)) % 32)
	} else {
		c = 4
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
	} else {
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
		if int32(uint32(c)>>(uint(32-o)%32)) != 0 {
		} else {
			m.StepsLeft = b - 1
			p = Fn5600(m, l0, c, 0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn5508(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, i, F, j, e, G, d, k, H, c, l, I, f, n int32
	var g, o, h, J, K, L, N, O, p, P, Q, R, q, S, r, T int32
	var s, t, u, v, w, x, y, U, z, V, W int32
	var A, B int64
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2056
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = 2056
	i = *(*int32)(unsafe.Add(a, uint32(l2)+204))
	if i == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	j = i * 48
	e = F
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2+8 == G {
		goto d
	}
e:
	x = 48
	y = j - x
	if y != 0 {
		j = y
		e = e + x
		goto c
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	z = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if z != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	d = e + 20
	k = 8503668
	H = m.G0
	c = H - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	f = I
	n = l * 12
i:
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
	J = *(*int32)(unsafe.Add(a, uint32(f+4)))
	A = *(*int64)(unsafe.Add(a, uint32(h)+88))
	if J != base.I32_wrap_i64(A) {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if K != base.I32_wrap_i64(int64(uint64(A)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, c+16)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[95]))
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[96]))
	if O == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[97]))
	if p == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[98]))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if Q < 4 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = *(*int64)(unsafe.Add(a, uint32(R+24)))
	if B&-4294967296 == -523986010112 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(B))+60))
	if q != 0 {
		goto k
	}
	r = 0
l:
	T = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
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
		goto i
	}
h:
	u = 1
	m.StepsLeft = b - 1
	Fn4917(m, l1, d, u, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = e + 32
	if v != w {
		goto m
	}
n:
	m.G0 = c + 32
	goto e
o:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto o
k:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	r = S
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	goto n
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	W = *(*int32)(unsafe.Add(a, uint32(V)+72))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, W, 3)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn5510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, i, F, j, e, G, d, k, H, c, l, I, f, n int32
	var g, o, h, J, K, L, N, O, p, P, Q, R, q, S, r, T int32
	var s, t, u, v, w, x, y, U, z, V, W int32
	var A, B int64
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = 2056
	i = *(*int32)(unsafe.Add(a, uint32(l2)+204))
	if i == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	j = i * 48
	e = F
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2+8 == G {
		goto d
	}
e:
	x = 48
	y = j - x
	if y != 0 {
		j = y
		e = e + x
		goto c
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	z = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if z != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	d = e + 20
	k = 8503668
	H = m.G0
	c = H - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	f = I
	n = l * 12
i:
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
	J = *(*int32)(unsafe.Add(a, uint32(f+4)))
	A = *(*int64)(unsafe.Add(a, uint32(h)+88))
	if J != base.I32_wrap_i64(A) {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if K != base.I32_wrap_i64(int64(uint64(A)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, c+16)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[95]))
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[96]))
	if O == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[97]))
	if p == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[98]))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if Q < 4 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = *(*int64)(unsafe.Add(a, uint32(R+24)))
	if B&-4294967296 == -523986010112 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(B))+60))
	if q != 0 {
		goto k
	}
	r = 0
l:
	T = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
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
		goto i
	}
h:
	u = 1
	m.StepsLeft = b - 1
	Fn4917(m, l1, d, u, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = e + 32
	if v != w {
		goto m
	}
n:
	m.G0 = c + 32
	goto e
o:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto o
k:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	r = S
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	goto n
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	W = *(*int32)(unsafe.Add(a, uint32(V)+72))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, W, 3)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn5522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, d, f, h, i, e, j, k, l, n, o, p int32
	g = m.G0
	b = g - 16
	c = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	h = *(*int32)(unsafe.Add(a, uint32(f)+72))
	i = *(*int32)(unsafe.Add(a, uint32(h+56)))
	e = *(*int32)(unsafe.Add(a, uint32(i)+660))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 4
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		return 1
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+72))
	k = *(*int32)(unsafe.Add(a, uint32(j+56)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	return base.B2i32(l == p)
}
func Fn5524(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, i, D, e, j, E, d, k, F, c, l, G, f, n, g, o int32
	var h, H, I, J, K, L, p, N, O, P, q, Q, r, R, s, t int32
	var u, v, w, x, y, S, z, T, U int32
	var A, B int64
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2056
	i = *(*int32)(unsafe.Add(a, uint32(l2)+204))
	if i == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	e = D
	j = i * 48
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 == E {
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
	S = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	z = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if z != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	d = e + 20
	k = 8503668
	F = m.G0
	c = F - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	f = G
	n = l * 12
i:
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
	H = *(*int32)(unsafe.Add(a, uint32(f+4)))
	A = *(*int64)(unsafe.Add(a, uint32(h)+88))
	if H != base.I32_wrap_i64(A) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if I != base.I32_wrap_i64(int64(uint64(A)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, c+16)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, _consts[94]))
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[95]))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[96]))
	if L == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[97]))
	if p == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[98]))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if O < 4 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = *(*int64)(unsafe.Add(a, uint32(P+24)))
	if B&-4294967296 == -523986010112 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(B))+60))
	if q != 0 {
		goto k
	}
	r = 0
l:
	R = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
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
		goto i
	}
h:
	u = 1
	m.StepsLeft = b - 1
	Fn4917(m, l1, d, u, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = e + 32
	if v != w {
		goto m
	}
n:
	m.G0 = c + 32
	goto e
o:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto o
k:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Q
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	goto n
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, U, 9)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn5550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, g, d, e, f int32
	if l1 != 0 {
		goto b
	}
a:
	f = 0
c:
	m.StepsLeft = a
	return f
b:
	b = l0
	c = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	switch g - 36 {
	case 0, 4, 5, 6, 7, 10, 27, 55, 56, 57, 58, 87, 88, 89:
		f = 1
		goto c
	default:
	}
	d = 1
	e = c - d
	if e != 0 {
		b = b + d
		c = e
		goto d
	}
	goto a
	goto a
}
func Fn5551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var b, c, f, d, e int32
	if l1 != 0 {
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
b:
	b = l0
	c = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint16)(unsafe.Add(g, uint32(b))))
	switch f - 36 {
	case 0, 4, 5, 6, 7, 10, 27, 55, 56, 57, 58, 87, 88, 89:
		e = 1
		goto c
	default:
	}
	d = c - 1
	if d != 0 {
		b = b + 2
		c = d
		goto d
	}
	goto a
	goto a
}
func Fn5557(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, r, d, g, s, h, i, t, j, k, u, e, l, n, v int32
	var w, x, o, p, y, q int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f != 0 {
		m.StepsLeft = a - 1
		r = m.T0[l1].(func(*base.Module, int32) int32)(m, f)
		b = m.M
		a = m.StepsLeft
		d = r
	} else {
		d = 0
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if g != 0 {
		m.StepsLeft = a - 1
		s = m.T0[l1].(func(*base.Module, int32) int32)(m, g)
		b = m.M
		a = m.StepsLeft
		h = s + d
	} else {
		h = d
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if i == 4 {
		j = 0
	} else {
		m.StepsLeft = a - 1
		t = m.T0[l1].(func(*base.Module, int32) int32)(m, i)
		b = m.M
		a = m.StepsLeft
		j = t
	}
	k = h + j
	u = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if u != 0 {
		e = 0
		l = k
		n = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			v = *(*int32)(unsafe.Add(b, uint32(c)+100))
			w = *(*int32)(unsafe.Add(b, uint32(v+e)))
			m.StepsLeft = a - 1
			x = m.T0[l1].(func(*base.Module, int32) int32)(m, w)
			b = m.M
			a = m.StepsLeft
			o = x + l
			p = n + 1
			y = *(*int32)(unsafe.Add(b, uint32(c)+104))
			if uint32(p) < uint32(y) {
				e = e + 4
				l = o
				n = p
				continue
			}
			break
			break
		}
		q = o
	} else {
		q = k
	}
	m.StepsLeft = a
	return base.I64_extend_i32_u(q + 112)
}
func Fn5617(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, k, e, l, d, f, g, n int32
	_, _ = i, j
	h = m.G0
	b = h - 16
	m.G0 = b
	i = 1260
	j = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(l0)+1260)), base.Ui32(int32(-33))))
	k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if k == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1276)), uint32(e))
		*(*int32)(unsafe.Add(a, uint32(l0)+1280)) = e
	} else {
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1308)) = uint8(l)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1304))
	if d != 0 {
		f = 4096
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(b))) = 25456160
		g = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(g)
		base.MemoryFill(m, d, g, f)
		m.StepsLeft = c - 1
		Fn6876(m, l0, b)
		a = m.M
		c = m.StepsLeft
		n = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+1308)) = uint8(n)
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn5657(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, e, d, i, j, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25487744
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(g))) = h
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto a
	}
	d = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d+44))))
	if i != 0 {
		goto c
	}
d:
	f = d + 56
	if uint32(f) < uint32(c+e*56) {
		d = f
		goto b
	}
a:
	if l0+28 != c {
		goto e
	}
f:
	m.StepsLeft = a
	return l0
g:
	*(*int32)(unsafe.Add(b, _consts[42])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto g
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d+40))))
	if 4 <= uint32(j) {
		goto h
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto f
}
func Fn5684(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, c, e, n, o, p, q, r, f, s, g, h, t int32
	var u, i int32
	_, _, _, _, _, _ = o, p, q, r, s, t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25488004
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return l0
d:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if 3 <= uint32(l) {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c == 0 {
		goto a
	}
	e = 1
	n = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(e)))
	if n != e {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn5928(m, c+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn5928(m, c+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q = Fn5928(m, c+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r = Fn5928(m, c+60)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if f != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	g = Fn932(m, c+20)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto g
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(u+40))) = g
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 4 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	if uint32(f) <= 2 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto f
k:
	m.StepsLeft = b - 1
	s = Fn5928(m, c+48)
	a = m.M
	b = m.StepsLeft
	goto l
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if 8 <= uint32(h) {
		goto m
	}
	m.StepsLeft = b - 1
	t = Fn5928(m, c+8)
	a = m.M
	b = m.StepsLeft
n:
	goto j
m:
	if uint32(h) < 11 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn5691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, l, n, e, f, g, h, b int32
	var i, j, k int64
	c = 0
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	if i&-4294967296 != -498216206336 {
		b = c
	} else {
		d = base.I32_wrap_i64(i)
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		e = *(*int32)(unsafe.Add(a, uint32(n)))
		if base.B2i32(e != 25515568)&base.B2i32(e != 25515592) != 0 {
			b = c
		} else {
			j = *(*int64)(unsafe.Add(a, uint32(d+16)))
			if j&8 == 0 {
				b = c
			} else {
				f = base.I32_wrap_i64(j)
				g = 0
				if base.B2i32(f&16 == g)|base.B2i32(f&96 == g) != 0 {
					b = c
				} else {
					k = *(*int64)(unsafe.Add(a, uint32(d+48)))
					if k&-4294967296 == -489626271744 {
						h = base.I32_wrap_i64(k)
					} else {
						h = 0
					}
					b = base.B2i32(h == l1)
				}
			}
		}
	}
	return b
}
func Fn5709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	_, _, _, _, _ = e, i, n, q, t
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+12, l2)
	a = m.M
	b = m.StepsLeft
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, 8519829)
	a = m.M
	b = m.StepsLeft
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, l2)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+40, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn5806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b int64
	var f, g, h, i int32
	if l1 != 0 {
		c = -515396075520
		d = *(*int64)(unsafe.Add(a, uint32(l2)+16))
		if d&-4294967296 != -498216206336 {
			b = c
		} else {
			f = base.I32_wrap_i64(d)
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			i = *(*int32)(unsafe.Add(a, uint32(h)))
			if i != 25513120 {
				b = c
			} else {
				e = *(*int64)(unsafe.Add(a, uint32(f+48)))
				b = base.I64_extend_i32_u(base.B2i32(e&-4294967296 == -541165879296)&base.B2i32(base.I32_wrap_i64(e) != 2147483647)) | -515396075520
			}
		}
		*(*int64)(unsafe.Add(a, uint32(l2))) = b
		return 1
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f int64
	var d, b, g, e int32
	if 1 < uint32(l1) {
		c = *(*int64)(unsafe.Add(a, uint32(l2)+24))
		if c&-4294967296 != -541165879296 {
			*(*int32)(unsafe.Add(a, _consts[42])) = 8622566
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
			b = base.I32_wrap_i64(c)
			if uint32(b) <= 15 {
				e = d + b<<3 + 16
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(d)+8))
				e = g + b<<3 - 128
			}
			f = *(*int64)(unsafe.Add(a, uint32(e)))
			*(*int64)(unsafe.Add(a, uint32(l2))) = f
			return 1
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[42])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn5868(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, e, d, i, j, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25487744
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(g))) = h
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto a
	}
	d = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d+44))))
	if i != 0 {
		goto c
	}
d:
	f = d + 56
	if uint32(f) < uint32(c+e*56) {
		d = f
		goto b
	}
a:
	if l0+28 != c {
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
	*(*int32)(unsafe.Add(b, _consts[42])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto g
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d+40))))
	if 4 <= uint32(j) {
		goto h
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto f
}
func Fn5869(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, g, h, i, j, k, l, n, o, p, q, r, s, f int32
	_, _, _, _ = i, l, p, s
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = *(*int32)(unsafe.Add(b, uint32(l1)))
			h = *(*int32)(unsafe.Add(b, uint32(g)+24))
			m.StepsLeft = a - 1
			i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 8519802)
			b = m.M
			a = m.StepsLeft
			j = *(*int32)(unsafe.Add(b, uint32(l1)))
			k = *(*int32)(unsafe.Add(b, uint32(j)+24))
			m.StepsLeft = a - 1
			l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+16, 8511748)
			b = m.M
			a = m.StepsLeft
			n = *(*int32)(unsafe.Add(b, uint32(l1)))
			o = *(*int32)(unsafe.Add(b, uint32(n)+24))
			m.StepsLeft = a - 1
			p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+20, 8503773)
			b = m.M
			a = m.StepsLeft
			q = *(*int32)(unsafe.Add(b, uint32(l1)))
			r = *(*int32)(unsafe.Add(b, uint32(q)+12))
			m.StepsLeft = a - 1
			s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+24, 8412112)
			b = m.M
			a = m.StepsLeft
			f = c + 56
			if f != e+d*56 {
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
func Fn5876(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, c, e, n, o, p, q, r, f, s, g, h, t int32
	var u, i int32
	_, _, _, _, _, _ = o, p, q, r, s, t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25488004
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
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
d:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if 3 <= uint32(l) {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c == 0 {
		goto a
	}
	e = 1
	n = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(e)))
	if n != e {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn5928(m, c+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn5928(m, c+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q = Fn5928(m, c+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r = Fn5928(m, c+60)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if f != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	g = Fn932(m, c+20)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto g
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(u+40))) = g
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 4 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	if uint32(f) <= 2 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto f
k:
	m.StepsLeft = b - 1
	s = Fn5928(m, c+48)
	a = m.M
	b = m.StepsLeft
	goto l
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if 8 <= uint32(h) {
		goto m
	}
	m.StepsLeft = b - 1
	t = Fn5928(m, c+8)
	a = m.M
	b = m.StepsLeft
n:
	goto j
m:
	if uint32(h) < 11 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn5964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var v, c, w, l, d, e, f, n, o, p, g, q, h, x, r, i int32
	var j, k, s, t, u int32
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if v != l2 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c&1024 != 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c&64 != 0 {
		goto e
	}
	r = x
f:
	i = r
	j = l1
	k = l2 - 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if s != t {
		goto h
	}
	u = 1
	if k != 0 {
		i = i + 2
		j = j + u
		k = k - u
		goto g
	}
h:
	m.StepsLeft = a
	return base.B2i32(s == t)
b:
	m.StepsLeft = a
	return 0
c:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c&64 != 0 {
		goto i
	}
	l = w
j:
	d = 0
	if l2 == d {
		h = d
		goto a
	}
	e = l1
	f = l
	n = l2
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if o == p {
		goto l
	}
	h = o - p
a:
	m.StepsLeft = a
	return base.B2i32(h == 0)
i:
	l = l0 + 8
	goto j
l:
	g = 1
	q = n - g
	if q != 0 {
		e = e + g
		f = f + g
		n = q
		goto k
	}
	h = d
	goto a
d:
	m.StepsLeft = a
	return 1
e:
	r = l0 + 8
	goto f
}
func Fn6045(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, f, g, h int32
	var i, e, j int64
	c = m.G0
	b = c + -64
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
		i = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
		g = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if h == 0 {
		} else {
			e = *(*int64)(unsafe.Add(a, uint32(b)+24))
			j = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if e == j {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
			}
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn6120(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, d, i, e, j, f, k, l, n int32
	var o, p int64
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int64)(unsafe.Add(a, uint32(h-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(o)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	m.StepsLeft = c - 1
	e = Fn6050(m, l0, b+d)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = 16
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		p = *(*int64)(unsafe.Add(a, uint32(k+f)))
		*(*int64)(unsafe.Add(a, uint32(j-f))) = p
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn6231(m *base.Module, l0 int32, l1 int32) {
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
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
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
	i = au
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25488036
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	m.G0 = c + 16
	m.StepsLeft = b
	return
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
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[49])))
	Y = ao
	goto s
}
func Fn6371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, c, d, k, e, f, l, g, h, n, i int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if uint32(b) <= 255 {
		j = int32(*(*int8)(unsafe.Add(a, uint32(l0+b))))
		c = j << 18
	} else {
		c = -262144
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if uint32(d) <= 255 {
		k = int32(*(*int8)(unsafe.Add(a, uint32(l0+d))))
		e = k << 12
	} else {
		e = -4096
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(f) <= 255 {
		l = int32(*(*int8)(unsafe.Add(a, uint32(l0+f))))
		g = l << 6
	} else {
		g = -64
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	if uint32(h) <= 255 {
		n = int32(*(*int8)(unsafe.Add(a, uint32(l0+h))))
		i = n
	} else {
		i = -1
	}
	return i | (e | c | g)
}
func Fn6407(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, j, k, l, e, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d = *(*int32)(unsafe.Add(a, uint32(h+56)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != l1 {
		goto c
	}
	e = c + 1140
a:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, e, l0, c+964)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b
	return
e:
	e = c + 1148
	goto a
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if j != 0 {
		goto f
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if l1 != l {
		goto d
	}
	e = c + 1156
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l1 == k {
		goto e
	}
	goto b
	goto b
}
func Fn6420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, e, f, o, g, p, d, q, h, r, s, t int32
	var u, i, v, w int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j+20)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if c != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(c)+8))
		e = n + 33
	} else {
		e = 0
	}
	f = *(*int32)(unsafe.Add(a, uint32(k+(l1-e)<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = 3
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = o + l2<<(uint(g)%32) + p&(l2>>31)<<(uint(g)%32)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if q != 0 {
		h = 20
		r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		s = *(*int32)(unsafe.Add(a, uint32(r)))
		m.StepsLeft = b - 1
		m.T0[s].(func(*base.Module, int32, int32, int32))(m, l0+h, 8597786, h)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return 1
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(c)+8))
		i = u + 33
	} else {
		i = 0
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	m.StepsLeft = b - 1
	w = Fn6417(m, l0, i+t, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return w
}
func Fn6435(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, k, f, g, h, l, c, n, o, p int32
	var q int64
	_, _ = k, p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if e != 0 {
			i = *(*int32)(unsafe.Add(a, uint32(l0)))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
			k = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(int32(12)<<(uint(32-j)%32))))
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q&-256 + 286
		m.StepsLeft = b
		return
	}
	g = d << 2
	if 12 <= uint32(g) {
		h = 1
		l = base.I32_div_u_s(g|2, int32(3))
		c = h << (uint(0-base.I32_clz(l-h)) % 32)
	} else {
		c = 4
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
	} else {
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
		if int32(uint32(c)>>(uint(32-o)%32)) != 0 {
		} else {
			m.StepsLeft = b - 1
			p = Fn1130(m, l0, c, 0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn6448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var K uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, g, d, s, L, t, u, e, N, v, w, x, y, h, i int32
	var j, z, k, O, l, f, P, n, o, Q, A, B, R, S, C, T int32
	var U, D, V, W, X, Y, p, Z, aa, E, ab, ac, F, G, ad, ae int32
	var H, af, ag, I, ah, ai, aj, ak, q, al, am, J, an int32
	_, _, _, _, _ = P, Z, ab, al, an
	if l2 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	r = Fn1044(m, c+5328)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto e
	}
	Q = m.G1
	A = 40
	*(*int32)(unsafe.Add(a, uint32(Q+A))) = r
	B = 8530256
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R+A)))
	m.StepsLeft = b - 1
	C = Fn927(m, S)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	if T < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	U = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	D = U
g:
	V = *(*int32)(unsafe.Add(a, _consts[45]))
	W = *(*int32)(unsafe.Add(a, _consts[46]))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if X == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Y = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	p = 25925896
	m.StepsLeft = b - 1
	Z = Fn985(m, B, Y, 1, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, p)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	aa = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	E = 25925896
	m.StepsLeft = b - 1
	ab = Fn985(m, C, aa, 1, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = W
	*(*int32)(unsafe.Add(a, _consts[45])) = V
	if base.B2i32(D == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn6449(m, l0+16, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
k:
	ac = m.G1
	F = 40
	*(*int32)(unsafe.Add(a, uint32(ac+F))) = o
	G = 8530192
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+F)))
	m.StepsLeft = b - 1
	H = Fn927(m, ae)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, _consts[44]))
	if af < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ag = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	I = ag
m:
	ah = *(*int32)(unsafe.Add(a, _consts[45]))
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aj == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ak = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	q = 25925896
	m.StepsLeft = b - 1
	al = Fn985(m, G, ak, 1, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, q)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	am = Fn1018(m, H)
	a = m.M
	b = m.StepsLeft
	J = 25925896
	m.StepsLeft = b - 1
	an = Fn985(m, H, am, 1, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = ai
	*(*int32)(unsafe.Add(a, _consts[45])) = ah
	if base.B2i32(I == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn6449(m, l0+16, l1)
	a = m.M
	b = m.StepsLeft
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	s = d & 128
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	t = d & 15
	if t == g {
		i = g
		j = g
		goto a
	}
	u = m.G1
	e = u + 52
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if N != v&1073741823 {
		n = 63
		goto b
	}
	if d&3 != 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = w - 1
	o = 0
q:
	if o != 0 {
		goto k
	}
	m.StepsLeft = b
	return 0
b:
	o = n
	goto q
a:
	z = c + 5332
r:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	O = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(k), base.Ui32(i)))
	if k != O {
		goto r
	}
	l = 0
	if base.B2i32(t == l)|base.B2i32(s == l) == l {
		goto s
	}
t:
	f = 0
	if base.B2i32(L == f)&base.B2i32(f <= k) != 0 {
		n = f
		goto b
	}
	P = base.AtomicNotify(m, z, int32(0), int32(1))
	n = f
	goto b
c:
	if s != 0 {
		goto u
	}
v:
	x = v << 1 & (d << 29) >> 31 & 2147483647
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	if h == u+124 {
		i = x
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = y
	i = x
	j = e
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = c + 5344
	goto v
s:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
	goto t
f:
	D = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	I = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn6510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, h, i, j, k, c, e, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = d & -4
	switch d & 3 {
	case 0:
		return a + l1<<3 - -64
	case 1:
		return a + (l1^-1)<<3
	default:
		h = *(*int32)(unsafe.Add(b, uint32(a)+24))
		i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+40)))
		if i&4 != 0 {
			j = *(*int32)(unsafe.Add(b, uint32(a)+32))
			k = int32(*(*uint16)(unsafe.Add(b, uint32(j+18))))
			c = k
		} else {
			c = 0
		}
		e = *(*int32)(unsafe.Add(b, uint32(a)+20))
		if uint32(e) < uint32(c) {
			f = c
		} else {
			f = e
		}
		g = 3
		return a + f<<(uint(g)%32) + l1<<(uint(g)%32) + 56
	}
}
func Fn6553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, d, k, l, e, f, n, o, p, g, h, q, r, i, s int32
	var t int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	f = b + d
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	q = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	i = q
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	m.G0 = b + 16
	m.StepsLeft = c
	return i
a:
	m.StepsLeft = c - 1
	r = Fn7000(m, l0, f, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	i = r
	goto b
}
func Fn6557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, d, k, l, e, f, n, o, p, g, h, q, r, i, s int32
	var t int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	f = b + d
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	q = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, l2, l3)
	a = m.M
	c = m.StepsLeft
	i = q
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	m.G0 = b + 16
	m.StepsLeft = c
	return i
a:
	m.StepsLeft = c - 1
	r = Fn7007(m, l0, f, l2, l3)
	a = m.M
	c = m.StepsLeft
	i = r
	goto b
}
func Fn6558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, j, F, G, k, d, H, I, J, l, n, K, h, L, e int32
	var N, g, o, O, P, Q, p, R, q, S, r, T, s, t, u, v int32
	var U, V, w, x, y, i, W, X, Y, z, Z, A, aa, ab, ac, ad int32
	var ae, B, af, ag, ah, f, C, ai, aj int32
	var D int64
	E = m.G0
	c = E - 16
	m.G0 = c
	j = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + j
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(G+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	d = c + j
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	l = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	K = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	C = K
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	m.G0 = c + 16
	m.StepsLeft = b
	return C
b:
	h = 0
	L = m.G0
	e = L - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(h)
	m.StepsLeft = b - 1
	N = Fn6997(m, l0, d, l2, e+8)
	a = m.M
	b = m.StepsLeft
	if N == h {
		f = h
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if o == 0 {
		goto e
	}
	r = 1
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	switch base.I32_wrap_i64(int64(uint64(D)>>32))&255 - 3 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	i = base.I32_wrap_i64(D)
c:
	if i&1 == 0 {
		goto h
	}
	if o == 4 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if z != 0 {
		goto j
	}
	A = 0
k:
	m.StepsLeft = b - 1
	aa = Fn7018(m, l0, A, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		f = 0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab != 0 {
		f = 1
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ac == 3 {
		goto l
	}
	B = 0
	m.StepsLeft = b - 1
	af = Fn5900(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	if af == B {
		f = B
		goto a
	}
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	ah = Fn6704(m, l0, d, ag)
	a = m.M
	b = m.StepsLeft
	f = ah
a:
	m.G0 = e + 16
	C = f
	goto d
e:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	p = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if p != 0 {
		goto n
	}
	q = 0
o:
	m.StepsLeft = b - 1
	S = Fn7018(m, l0, q, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	f = S
	goto a
n:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = R
	goto o
g:
	v = 7
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(w) < 25494368 {
		goto p
	}
	x = v
q:
	if uint32(w) < 25494080 {
		goto r
	}
	y = x
s:
	i = y
	goto c
f:
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = *(*int32)(unsafe.Add(a, uint32(T-16)))
	if s&32 != 0 {
		goto t
	}
	t = 7
u:
	if s&64 != 0 {
		goto v
	}
	u = t
w:
	i = u
	goto c
t:
	t = 6
	goto u
v:
	u = 2
	goto w
p:
	x = 2
	goto q
r:
	y = v
	goto s
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 10
	f = r
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 10
	f = r
	goto a
j:
	Z = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = Z
	goto k
l:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn1165(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	goto m
}
func Fn6623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, f, g, h, i, j int32
	var k, e, l int64
	_ = j
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if g == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == l {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = c - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+24, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn6628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var K uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, g, d, s, L, t, u, e, N, v, w, x, y, h, i int32
	var j, z, k, O, l, f, P, n, o, Q, A, B, R, S, C, T int32
	var U, D, V, W, X, Y, p, Z, aa, E, ab, ac, F, G, ad, ae int32
	var H, af, ag, I, ah, ai, aj, ak, q, al, am, J, an int32
	_, _, _, _, _ = P, Z, ab, al, an
	if l2 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	r = Fn1044(m, c+5328)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto e
	}
	Q = m.G1
	A = 40
	*(*int32)(unsafe.Add(a, uint32(Q+A))) = r
	B = 8530256
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R+A)))
	m.StepsLeft = b - 1
	C = Fn927(m, S)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	if T < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	U = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	D = U
g:
	V = *(*int32)(unsafe.Add(a, _consts[45]))
	W = *(*int32)(unsafe.Add(a, _consts[46]))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if X == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Y = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	p = 25925896
	m.StepsLeft = b - 1
	Z = Fn985(m, B, Y, 1, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, p)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	aa = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	E = 25925896
	m.StepsLeft = b - 1
	ab = Fn985(m, C, aa, 1, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = W
	*(*int32)(unsafe.Add(a, _consts[45])) = V
	if base.B2i32(D == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn6629(m, l0+16, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
k:
	ac = m.G1
	F = 40
	*(*int32)(unsafe.Add(a, uint32(ac+F))) = o
	G = 8530192
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+F)))
	m.StepsLeft = b - 1
	H = Fn927(m, ae)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, _consts[44]))
	if af < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ag = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	I = ag
m:
	ah = *(*int32)(unsafe.Add(a, _consts[45]))
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aj == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ak = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	q = 25925896
	m.StepsLeft = b - 1
	al = Fn985(m, G, ak, 1, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, q)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	am = Fn1018(m, H)
	a = m.M
	b = m.StepsLeft
	J = 25925896
	m.StepsLeft = b - 1
	an = Fn985(m, H, am, 1, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = ai
	*(*int32)(unsafe.Add(a, _consts[45])) = ah
	if base.B2i32(I == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn6629(m, l0+16, l1)
	a = m.M
	b = m.StepsLeft
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	s = d & 128
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	t = d & 15
	if t == g {
		i = g
		j = g
		goto a
	}
	u = m.G1
	e = u + 52
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if N != v&1073741823 {
		n = 63
		goto b
	}
	if d&3 != 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = w - 1
	o = 0
q:
	if o != 0 {
		goto k
	}
	m.StepsLeft = b
	return 0
b:
	o = n
	goto q
a:
	z = c + 5332
r:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	O = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(k), base.Ui32(i)))
	if k != O {
		goto r
	}
	l = 0
	if base.B2i32(t == l)|base.B2i32(s == l) == l {
		goto s
	}
t:
	f = 0
	if base.B2i32(L == f)&base.B2i32(f <= k) != 0 {
		n = f
		goto b
	}
	P = base.AtomicNotify(m, z, int32(0), int32(1))
	n = f
	goto b
c:
	if s != 0 {
		goto u
	}
v:
	x = v << 1 & (d << 29) >> 31 & 2147483647
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	if h == u+124 {
		i = x
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = y
	i = x
	j = e
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = c + 5344
	goto v
s:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
	goto t
f:
	D = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	I = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn6693(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var c, f, g, h, k, d, i, l, j, n, o, p int32
	_, _ = o, p
	e = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if e&-4294967296 == -523986010112 {
	} else {
		c = base.I32_wrap_i64(e)
		if c == 0 {
		} else {
			f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
			if f&1 != 0 {
				g = 20
			} else {
				g = 24
			}
			h = *(*int32)(unsafe.Add(a, uint32(c+g)))
			k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
			d = (h+k+f<<26>>31&h)<<2 + 40
			if d == 0 {
			} else {
				i = l1 & -1048576
				l = *(*int32)(unsafe.Add(a, uint32(i)))
				if l != 0 {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(i)+32))
					n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					if n == 5 {
						o = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j)+56)), base.Ui32(d)))
					} else {
					}
					p = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(d)))
				}
			}
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn6708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, e, b, g, h, i, j, d, k, l, n int32
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 48
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 4
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3725
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3726
	m.StepsLeft = c - 1
	k = Fn5489(m, l0, l2, b+12, b+24, b+16, d)
	a = m.M
	c = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	m.G0 = b + e
	m.StepsLeft = c
	return k
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, h, i, j, k, e, f, l, n int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 48
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 4
	if l1 != 0 {
		e = l2 + d
	} else {
		e = 8637704
	}
	m.StepsLeft = c - 1
	f = Fn6711(m, l0, l2+8, b+12, e)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	m.G0 = b + 16
	m.StepsLeft = c
	return f
}
func Fn6781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d, b, i, j, k, l, e, f, g, n, o int32
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 48
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+36))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l | e
	if l1 != 0 {
		f = l2 + d
	} else {
		f = 8637704
	}
	m.StepsLeft = c - 1
	g = Fn6711(m, l0, l2+8, b+12, f)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	m.G0 = b + 16
	m.StepsLeft = c
	return g
}
func Fn6791(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, s, d, t, u, v, w, x, g, y, z, A, b, B, j, C int32
	var D, E, k, F, G, H, I, J, h, l, e, n, i, K, L, N int32
	var O int32
	var o, p, q, r int64
	f = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	v = *(*int32)(unsafe.Add(a, uint32(u+56)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	g = 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	j = *(*int32)(unsafe.Add(a, uint32(d+g)))
	if j == f {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = c - 1
	J = Fn5881(m, l0, 25515568, G, j, I, H)
	a = m.M
	c = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h != 0 {
		goto a
	}
	i = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	m.G0 = b + 32
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	m.G0 = d + 16
	m.StepsLeft = c
	return i
a:
	l = 0
	m.StepsLeft = c - 1
	e = Fn3237(m, l0, f, 1, b+20)
	a = m.M
	c = m.StepsLeft
	if e == l {
		i = l
		goto b
	}
	o = base.I64_extend_i32_u(int32(65792))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = o | -541165879296
	if base.B2i32(o&96 == 0) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(3729))
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, b+24)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(z+2152)))
	if n != 0 {
		goto g
	}
h:
	i = e
	goto b
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	D = *(*int32)(unsafe.Add(a, uint32(C)+72))
	E = *(*int32)(unsafe.Add(a, uint32(D+56)))
	k = *(*int32)(unsafe.Add(a, uint32(E+904)))
	if k == 0 {
		m.StepsLeft = c - 1
		F = Fn6768(m, l0, 0)
		a = m.M
		c = m.StepsLeft
		h = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	goto a
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e+32))) = p
	q = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if q == p {
		goto i
	}
	r = q | -498216206336
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, b+24)
	a = m.M
	c = m.StepsLeft
	goto f
i:
	r = -532575944704
	goto j
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n) | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, e, 3, b+24)
	a = m.M
	c = m.StepsLeft
	goto h
}
func Fn6792(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, t, d, u, v, w, x, y, g, z, A, B, b, C, j, D int32
	var E, F, k, G, H, I, J, K, h, l, e, n, o, i, L, N int32
	var O, P int32
	var p, q, r, s int64
	f = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int32)(unsafe.Add(a, uint32(u)+72))
	w = *(*int32)(unsafe.Add(a, uint32(v+56)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	g = 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	B = m.G0
	b = B - 32
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	j = *(*int32)(unsafe.Add(a, uint32(d+g)))
	if j == f {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = c - 1
	K = Fn5881(m, l0, 25515568, H, j, J, I)
	a = m.M
	c = m.StepsLeft
	h = K
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h != 0 {
		goto a
	}
	i = 0
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	m.G0 = b + 32
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	m.G0 = d + 16
	m.StepsLeft = c
	return i
a:
	l = 0
	m.StepsLeft = c - 1
	e = Fn3237(m, l0, f, 1, b+20)
	a = m.M
	c = m.StepsLeft
	if e == l {
		i = l
		goto b
	}
	n = 0
	p = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(e+16))) = p | -541165879296
	if base.B2i32(p&96 == 0) == n {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(3730))
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, b+24)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(A+448)))
	if o != 0 {
		goto g
	}
h:
	i = e
	goto b
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = *(*int32)(unsafe.Add(a, uint32(D)+72))
	F = *(*int32)(unsafe.Add(a, uint32(E+56)))
	k = *(*int32)(unsafe.Add(a, uint32(F+904)))
	if k == 0 {
		m.StepsLeft = c - 1
		G = Fn6768(m, l0, 0)
		a = m.M
		c = m.StepsLeft
		h = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	goto a
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(e+32))) = q
	r = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if r == q {
		goto i
	}
	s = r | -498216206336
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, b+24)
	a = m.M
	c = m.StepsLeft
	goto f
i:
	s = -532575944704
	goto j
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(o) | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, e, 3, b+24)
	a = m.M
	c = m.StepsLeft
	goto h
}
func Fn6800(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, u, i, b, v, c, w, x, f, l, n, y, z, A, B, o int32
	var p, C, q, r, D, E, F, G, s, H, j, k, e, I, J, K int32
	var g, t int64
	h = 0
	u = m.G0
	i = 16
	b = u - i
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(v-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	x = m.G0
	f = x - i
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(c+i)))
	if g&7 != 0 {
		e = h
		goto a
	}
	l = base.I32_wrap_i64(g)
	if base.B2i32(l&96 == 0)|l&16 != 0 {
		e = h
		goto a
	}
	if base.B2i32(g&32 == 0) == 0 {
		goto d
	}
	if g&64 == 0 {
		goto e
	}
	if g&8 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+48)))
	if t&-4294967296 == -489626271744 {
		goto g
	}
	p = 0
h:
	m.StepsLeft = d - 1
	Fn5688(m, f+4, o, p)
	a = m.M
	d = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if C == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(o)+376))
	D = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if uint32(D) <= uint32(q) {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+88))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+q*36)+1)))
	if F&128 != 0 {
		e = 0
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	s = base.B2i32(G&32 == 0)
k:
	H = *(*int32)(unsafe.Add(a, uint32(c+32)))
	j = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if s != 0 {
		k = j
		goto b
	}
	if j&16384 != 0 {
		e = 0
		goto a
	}
	k = j
b:
	e = base.B2i32(k&256 == 0)
a:
	m.G0 = f + 16
	if e == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(I-16))) = -523986010112
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	m.G0 = b + 16
	m.StepsLeft = d
	return e
j:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = 0
	y = *(*int32)(unsafe.Add(a, uint32(c+32)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+41)))
	if z&128 == n {
		s = n
		goto k
	}
	e = h
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(c+32)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	k = B
	goto b
g:
	p = base.I32_wrap_i64(t)
	goto h
l:
	m.StepsLeft = d - 1
	Fn11038(m, l0, 68, 0, 1)
	a = m.M
	d = m.StepsLeft
	goto c
	goto c
}
func Fn6812(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, d, j, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25515388
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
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
func Fn6813(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, c, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25515388
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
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
func Fn6819(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, h, q, W, i, r, s, X, t, u, v, w, j, x, y, Y int32
	var e, z, Z, k, A, B, C, l, D, E, aa, f, F, ab, n, G int32
	var H, I, J, c, o, K, L, N, d, ac, ad, O, g, P, Q, ae int32
	var R, p, S, T, U int32
	var af int64
	V = *(*int32)(unsafe.Add(b, uint32(l0)+196))
	if V != 0 {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+192))
	if t != l0+204 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	if u != l0+128 {
		goto g
	}
h:
	v = 0
	w = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if w != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if B != 0 {
		goto k
	}
l:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if H != l0+92 {
		goto m
	}
n:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if I != l0+56 {
		goto o
	}
p:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if J == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(J)+112))
	o = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[108])))
	if o == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[109])))
	L = o << 3
	N = L
	d = K
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)))
	if ac != 669 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if ad != l0+28 {
		goto b
	}
	O = d + 8
	if uint32(O) < uint32(K+L) {
		goto r
	}
	p = o
s:
	if p == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[108]))) = p - 1
u:
	m.StepsLeft = a
	return
c:
	h = 4
	q = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+192))
	i = *(*int32)(unsafe.Add(b, uint32(W+h)))
	r = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if r != i+24 {
		goto w
	}
x:
	m.StepsLeft = a - 1
	Fn1062(m, i)
	b = m.M
	a = m.StepsLeft
	s = q + 1
	X = *(*int32)(unsafe.Add(b, uint32(l0)+196))
	if uint32(s) < uint32(X) {
		h = h + 8
		q = s
		goto v
	}
	goto d
w:
	m.StepsLeft = a - 1
	Fn1062(m, r)
	b = m.M
	a = m.StepsLeft
	goto x
e:
	m.StepsLeft = a - 1
	Fn1062(m, t)
	b = m.M
	a = m.StepsLeft
	goto f
g:
	m.StepsLeft = a - 1
	Fn1062(m, u)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	j = v
	x = w
	y = v
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	e = *(*int32)(unsafe.Add(b, uint32(Y+j)))
	if e != 0 {
		goto z
	}
	k = x
A:
	A = y + 1
	if uint32(A) < uint32(k) {
		j = j + 4
		x = k
		y = A
		goto y
	}
	goto j
z:
	z = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if z != e+24 {
		goto B
	}
C:
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	k = Z
	goto A
B:
	m.StepsLeft = a - 1
	Fn1062(m, z)
	b = m.M
	a = m.StepsLeft
	goto C
k:
	C = 0
	l = C
	D = B
	E = C
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	f = *(*int32)(unsafe.Add(b, uint32(aa+l)))
	if f != 0 {
		goto E
	}
	n = D
F:
	G = E + 1
	if uint32(G) < uint32(n) {
		l = l + 4
		D = n
		E = G
		goto D
	}
	goto l
E:
	F = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if F != f+24 {
		goto G
	}
H:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	n = ab
	goto F
G:
	m.StepsLeft = a - 1
	Fn1062(m, F)
	b = m.M
	a = m.StepsLeft
	goto H
m:
	m.StepsLeft = a - 1
	Fn1062(m, H)
	b = m.M
	a = m.StepsLeft
	goto n
o:
	m.StepsLeft = a - 1
	Fn1062(m, I)
	b = m.M
	a = m.StepsLeft
	goto p
t:
	U = 0
	m.StepsLeft = a - 1
	Fn10874(m, U, U)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto u
b:
	S = 8
	T = N - S
	if T != 0 {
		N = T
		d = d + S
		goto q
	}
	goto a
r:
	g = O
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 8
	af = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(g-P))) = af
	Q = g + P
	ae = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[109])))
	R = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[108])))
	if uint32(Q) < uint32(ae+R<<3) {
		g = Q
		goto I
	}
	p = R
	goto s
}
func Fn6843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, e, g, k, f, l, h, n, o, p, i, q, d int32
	c = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	if l1 == c {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(f == 25515568)|base.B2i32(f == 25515592) != 0 {
		d = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if l&48 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if q != 0 {
		d = c
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	m.StepsLeft = b - 1
	Fn11038(m, l0, 67, e, 1)
	a = m.M
	b = m.StepsLeft
	d = 3
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+132))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, h, l1)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto b
	}
	d = c
	goto a
}
func Fn6946(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, j, h, d, k, t, e, l, u, n, o, c, f, v, w int32
	var p, x, y, z, q, A, B, C, D, E, F, G, H, r, I, i int32
	var J, K int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25515828
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto d
	}
e:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if I != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == l0+4 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
b:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(1) << (uint(32-s) % 32)
	h = g
	d = g + j<<2
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(t) {
		goto g
	}
h:
	r = k - 1
	if r != 0 {
		h = h + 4
		d = d + 8
		k = r
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	if e != 0 {
		goto i
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto a
	}
	f = c & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c-8)))
	p = w & -4
l:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if y == 0 {
		goto a
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(z)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+32))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if A == 1 {
		goto m
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	Fn3508(m, F, c, H)
	a = m.M
	b = m.StepsLeft
a:
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l != 0 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n != 16 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 16 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto j
n:
	m.StepsLeft = b - 1
	u = Fn3870(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto s
k:
	p = f + 32
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+68))
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if C != E {
		goto a
	}
	goto c
	goto c
}
func Fn6947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var K uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, g, d, s, L, t, u, e, N, v, w, x, y, h, i int32
	var j, z, k, O, l, f, P, n, o, Q, A, B, R, S, C, T int32
	var U, D, V, W, X, Y, p, Z, aa, E, ab, ac, F, G, ad, ae int32
	var H, af, ag, I, ah, ai, aj, ak, q, al, am, J, an int32
	_, _, _, _, _ = P, Z, ab, al, an
	if l2 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	r = Fn1044(m, c+5328)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto e
	}
	Q = m.G1
	A = 40
	*(*int32)(unsafe.Add(a, uint32(Q+A))) = r
	B = 8530256
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R+A)))
	m.StepsLeft = b - 1
	C = Fn927(m, S)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	if T < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	U = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	D = U
g:
	V = *(*int32)(unsafe.Add(a, _consts[45]))
	W = *(*int32)(unsafe.Add(a, _consts[46]))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if X == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Y = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	p = 25925896
	m.StepsLeft = b - 1
	Z = Fn985(m, B, Y, 1, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, p)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	aa = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	E = 25925896
	m.StepsLeft = b - 1
	ab = Fn985(m, C, aa, 1, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = W
	*(*int32)(unsafe.Add(a, _consts[45])) = V
	if base.B2i32(D == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn6948(m, l0+16, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
k:
	ac = m.G1
	F = 40
	*(*int32)(unsafe.Add(a, uint32(ac+F))) = o
	G = 8530192
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+F)))
	m.StepsLeft = b - 1
	H = Fn927(m, ae)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, _consts[44]))
	if af < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ag = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	I = ag
m:
	ah = *(*int32)(unsafe.Add(a, _consts[45]))
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aj == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ak = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	q = 25925896
	m.StepsLeft = b - 1
	al = Fn985(m, G, ak, 1, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, q)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	am = Fn1018(m, H)
	a = m.M
	b = m.StepsLeft
	J = 25925896
	m.StepsLeft = b - 1
	an = Fn985(m, H, am, 1, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = ai
	*(*int32)(unsafe.Add(a, _consts[45])) = ah
	if base.B2i32(I == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn6948(m, l0+16, l1)
	a = m.M
	b = m.StepsLeft
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	s = d & 128
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	t = d & 15
	if t == g {
		i = g
		j = g
		goto a
	}
	u = m.G1
	e = u + 52
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if N != v&1073741823 {
		n = 63
		goto b
	}
	if d&3 != 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = w - 1
	o = 0
q:
	if o != 0 {
		goto k
	}
	m.StepsLeft = b
	return 0
b:
	o = n
	goto q
a:
	z = c + 5332
r:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	O = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(k), base.Ui32(i)))
	if k != O {
		goto r
	}
	l = 0
	if base.B2i32(t == l)|base.B2i32(s == l) == l {
		goto s
	}
t:
	f = 0
	if base.B2i32(L == f)&base.B2i32(f <= k) != 0 {
		n = f
		goto b
	}
	P = base.AtomicNotify(m, z, int32(0), int32(1))
	n = f
	goto b
c:
	if s != 0 {
		goto u
	}
v:
	x = v << 1 & (d << 29) >> 31 & 2147483647
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	if h == u+124 {
		i = x
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = y
	i = x
	j = e
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = c + 5344
	goto v
s:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
	goto t
f:
	D = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	I = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn6994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, f, i, j, c, k, d, l, n, o, p, e, q, r int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if i&64 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d = *(*int32)(unsafe.Add(a, uint32(k+56)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != l0 {
		goto d
	}
	e = c + 1140
b:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6407(m, l1, l0)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	r = Fn6989(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return r
e:
	e = c + 1148
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if n != 0 {
		goto f
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if l0 != p {
		goto a
	}
	e = c + 1156
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l0 == o {
		goto e
	}
	goto c
	goto c
}
func Fn7044(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, o, k, c, p, y, z, g, d, h, A, q, i, l, r int32
	var B, s, t, u, v, e, C, D, w, E, j, n, F, G int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
		o = int32(1) << (uint(32-x) % 32)
		k = f
		c = f + o<<2
		p = o
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			y = *(*int32)(unsafe.Add(a, uint32(k)))
			if 2 <= uint32(y) {
				z = m.G0
				g = z - 16
				m.G0 = g
				d = *(*int32)(unsafe.Add(a, uint32(c)+4))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
				if d != 0 {
					h = *(*int32)(unsafe.Add(a, uint32(d)+24))
					if h != 0 {
						A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
						q = int32(1) << (uint(32-A) % 32)
						i = q<<2 + h + 16
						l = h
						r = q
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							B = *(*int32)(unsafe.Add(a, uint32(l)))
							if uint32(B) < 2 {
							} else {
								s = *(*int32)(unsafe.Add(a, uint32(i-12)))
								if i == s {
								} else {
									m.StepsLeft = b - 1
									Fn1062(m, s)
									a = m.M
									b = m.StepsLeft
								}
							}
							t = r - 1
							if t != 0 {
								i = i + 32
								l = l + 4
								r = t
								continue
							}
							break
							break
						}
						m.StepsLeft = b - 1
						Fn1062(m, h)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					u = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d))) = 0
					if u != 0 {
						m.StepsLeft = b - 1
						Fn1062(m, u)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					m.StepsLeft = b - 1
					Fn1062(m, d)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				if v == 0 {
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
					if e == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
						C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
						if C != 1 {
						} else {
							D = *(*int32)(unsafe.Add(a, uint32(e)+156))
							if c == D {
								*(*int32)(unsafe.Add(a, uint32(e)+156)) = 0
							} else {
								m.StepsLeft = b - 1
								Fn1413(m, e+128, g+12)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
				}
				m.G0 = g + 16
			} else {
			}
			w = p - 1
			if w != 0 {
				k = k + 4
				c = c + 8
				p = w
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if E != 0 {
	} else {
		j = l0 + 4
		n = *(*int32)(unsafe.Add(a, uint32(j)))
		if n == j {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(F))) = n
			G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn7045(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, n, j, c, o, x, y, g, d, h, z, p, i, k, q int32
	var A, r, s, t, u, e, B, C, v, D, l, E, F int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
		n = int32(1) << (uint(32-w) % 32)
		j = f
		c = f + n<<2
		o = n
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			x = *(*int32)(unsafe.Add(a, uint32(j)))
			if 2 <= uint32(x) {
				y = m.G0
				g = y - 16
				m.G0 = g
				d = *(*int32)(unsafe.Add(a, uint32(c)+4))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
				if d != 0 {
					h = *(*int32)(unsafe.Add(a, uint32(d)+24))
					if h != 0 {
						z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
						p = int32(1) << (uint(32-z) % 32)
						i = p<<2 + h + 16
						k = h
						q = p
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							A = *(*int32)(unsafe.Add(a, uint32(k)))
							if uint32(A) < 2 {
							} else {
								r = *(*int32)(unsafe.Add(a, uint32(i-12)))
								if i == r {
								} else {
									m.StepsLeft = b - 1
									Fn1062(m, r)
									a = m.M
									b = m.StepsLeft
								}
							}
							s = q - 1
							if s != 0 {
								i = i + 32
								k = k + 4
								q = s
								continue
							}
							break
							break
						}
						m.StepsLeft = b - 1
						Fn1062(m, h)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					t = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d))) = 0
					if t != 0 {
						m.StepsLeft = b - 1
						Fn1062(m, t)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					m.StepsLeft = b - 1
					Fn1062(m, d)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				if u == 0 {
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(u&-1048576)))
					if e == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
						B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
						if B != 1 {
						} else {
							C = *(*int32)(unsafe.Add(a, uint32(e)+156))
							if c == C {
								*(*int32)(unsafe.Add(a, uint32(e)+156)) = 0
							} else {
								m.StepsLeft = b - 1
								Fn1413(m, e+128, g+12)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
				}
				m.G0 = g + 16
			} else {
			}
			v = o - 1
			if v != 0 {
				j = j + 4
				c = c + 8
				o = v
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if D != 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if l == l0+4 {
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(E))) = l
			F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
		}
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn7052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, d, y, c, z, e, g, n, o, p, h, q, r, j, A int32
	var B, k, f, C, D, E, F, s, l, t, u, v int32
	var w int64
	i = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	y = m.G0
	c = y - 32
	m.G0 = c
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25437588
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	m.StepsLeft = b - 1
	z = Fn10906(m, c+12, l1, l2)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z == i {
		k = e
		f = i
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = n - e
	if uint32(g-o) <= 1 {
		goto c
	}
	r = n
d:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(j)
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B + 1
	k = j
	f = A
a:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	if f != 0 {
		goto e
	}
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return 0
c:
	p = g + 32
	m.StepsLeft = b - 1
	h = Fn1061(m, p)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		k = e
		f = i
		goto a
	}
	if g != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	q = h + o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	r = q
	goto d
g:
	base.MemoryCopy(m, h, e, g)
	goto h
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = D + E - C
	F = m.G0
	s = 16
	l = F - s
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	m.StepsLeft = b - 1
	t = Fn5133(m, 8452102, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + s
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if v == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn7053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, i, w, j, x, b, y, e, g, n, o, p, h, q, r, k int32
	var z, A, l, f, d, s, B, C, D, t, E, F int32
	var u int64
	v = m.G0
	i = v - 16
	m.G0 = i
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25437588
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	m.StepsLeft = c - 1
	y = Fn10906(m, b+12, l1, l2)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == j {
		l = e
		f = j
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = n - e
	if uint32(g-o) <= 1 {
		goto c
	}
	r = n
d:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(k)
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	l = k
	f = z
b:
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	if f == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == B {
		goto e
	}
	t = s
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(E+t<<2))) = f
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F + 1
a:
	m.G0 = i + 16
	m.StepsLeft = c
	return
c:
	p = g + 32
	m.StepsLeft = c - 1
	h = Fn1061(m, p)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		l = e
		f = j
		goto b
	}
	if g != 0 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	Fn1062(m, e)
	a = m.M
	c = m.StepsLeft
	q = h + o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	r = q
	goto d
g:
	base.MemoryCopy(m, h, e, g)
	goto h
i:
	m.StepsLeft = c - 1
	Fn1062(m, f)
	a = m.M
	c = m.StepsLeft
	goto a
e:
	m.StepsLeft = c - 1
	C = Fn7054(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = D
	goto f
}
func Fn7075(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, d, e, f, g, h int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25517232
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(i))) = j
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c != 24 {
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if d != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if e != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if g != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, g)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if h != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, h)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn7096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[42])) = 8607507
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch f - 1 {
	case 0:
		goto f
	case 1:
		b = e
		goto a
	default:
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 1 {
		b = c
		goto a
	}
	if d != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8591462
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+308))))
	if g == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	b = h
	goto a
}
func Fn7112(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, e, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25517656
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c == 0 {
	} else {
		d = 1
		h = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(d)))
		if h != d {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
			if e != 0 {
				m.StepsLeft = b - 1
				Fn1062(m, e)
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
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	if f != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if g != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn7113(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, e, f, g int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25517656
	c = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if c == 0 {
	} else {
		d = 1
		h = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(d)))
		if h != d {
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
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	if f != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	if g != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, g)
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
func Fn7194(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, i, j, k, l, d, h, n, o int32
	_ = l
	if l0 != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
		if e != 0 {
			m.StepsLeft = a - 1
			Fn1062(m, e)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
		if f != 0 {
			m.StepsLeft = a - 1
			Fn1062(m, f)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if c == 0 {
		} else {
			g = 1
			i = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(c)+4)), base.Ui32(g)))
			if i != g {
			} else {
				j = *(*int32)(unsafe.Add(b, uint32(c)))
				k = *(*int32)(unsafe.Add(b, uint32(j)))
				m.StepsLeft = a - 1
				l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn1062(m, c)
				b = m.M
				a = m.StepsLeft
			}
		}
		d = *(*int32)(unsafe.Add(b, uint32(l0)))
		if d == 0 {
		} else {
			h = 1
			n = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(h)))
			if n != h {
			} else {
				m.StepsLeft = a - 1
				o = Fn7094(m, d)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn1062(m, o)
				b = m.M
				a = m.StepsLeft
			}
		}
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, k, f, g, l, h int32
	var d, i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = *(*int32)(unsafe.Add(b, uint32(e-8)))
	f = *(*int32)(unsafe.Add(b, uint32(k+24)))
	d = *(*int64)(unsafe.Add(b, uint32(f)))
	i = d & 510
	if base.B2i32(i != 232)&base.B2i32(i != 210) == 0 {
		g = 0
		m.StepsLeft = a - 1
		Fn11038(m, l0, 402, g, 3)
		b = m.M
		a = m.StepsLeft
		h = g
	} else {
		*(*int64)(unsafe.Add(b, uint32(c))) = d
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
		m.StepsLeft = a - 1
		l = Fn7433(m, l0, f+8, c, e-16)
		b = m.M
		a = m.StepsLeft
		h = l
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return h
}
func Fn7254(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h int64
	var i, j, e, k, t, l, u, v, w, x, d, y, n, z, o, f int32
	var A, c, p, B, C, D, q, E, g, r, s, F int32
	_, _ = v, w
	h = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	if h&-4294967296 != -523986010112 {
		i = *(*int32)(unsafe.Add(a, uint32(l1+24)))
		j = base.I32_wrap_i64(h)
		if j != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(i)+28))
			if e == 0 {
			} else {
				k = l1 & -1048576
				t = *(*int32)(unsafe.Add(a, uint32(k)))
				if t != 0 {
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(k)+32))
					u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					if u == 5 {
						v = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l)+56)), base.Ui32(e)))
					} else {
					}
					w = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32(e)))
				}
			}
			m.StepsLeft = b - 1
			Fn1062(m, j)
			a = m.M
			b = m.StepsLeft
			x = *(*int32)(unsafe.Add(a, uint32(l1+24)))
			d = x
		} else {
			d = i
		}
		y = 0
		n = 1
		z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(n)))
		if z == n {
			o = *(*int32)(unsafe.Add(a, uint32(d)+8))
			if o != d+20 {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			f = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if f == 0 {
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(f)))
				c = f - A
				p = 1
				B = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(p)))
				if B != p {
				} else {
					C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
					if C == 1 {
						D = 0
						*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(D)
						m.StepsLeft = b - 1
						Fn3820(m, c)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					q = *(*int32)(unsafe.Add(a, uint32(c)+12))
					if q != 0 {
						m.StepsLeft = b - 1
						Fn1062(m, q)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
					} else {
					}
					E = *(*int32)(unsafe.Add(a, uint32(c)+8))
					if E != 0 {
						g = c + 16
						r = y
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							m.StepsLeft = b - 1
							Fn3821(m, g)
							a = m.M
							b = m.StepsLeft
							s = r + 1
							F = *(*int32)(unsafe.Add(a, uint32(c)+8))
							if uint32(s) < uint32(F) {
								g = g + 312
								r = s
								continue
							}
							break
							break
						}
					} else {
					}
					m.StepsLeft = b - 1
					Fn1062(m, c)
					a = m.M
					b = m.StepsLeft
				}
			}
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn7297(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, d, D, E, g, j, F, e, G, H, f, I, k, t, J, l int32
	var K, n, u, L, o, v, w, N, O, p, P, Q, R, b, q, r int32
	var S, x, y, T, U, z, V, W, X, Y, Z, aa, ab, h, A, ac int32
	var ad, B int32
	var i, ae, s, af int64
	C = m.G0
	d = C - 16
	m.G0 = d
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= D {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = -523986010112
		*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
		E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
		g = 0
		j = d + 8
		F = m.G0
		e = F - 16
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 12
		G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
		m.StepsLeft = c - 1
		H = Fn6741(m, l0, j)
		a = m.M
		c = m.StepsLeft
		if H == g {
			p = g
		} else {
			f = l0 + 1128
			I = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
			if f == I {
				*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
				k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = k + 3816
				t = *(*int32)(unsafe.Add(a, uint32(k)+3820))
				*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = t
				*(*int32)(unsafe.Add(a, uint32(t))) = f
				*(*int32)(unsafe.Add(a, uint32(k)+3820)) = f
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
			J = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
			l = l0 + 1104
			K = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
			if l == K {
				*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
				n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = n + 3936
				u = *(*int32)(unsafe.Add(a, uint32(n)+3940))
				*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = u
				*(*int32)(unsafe.Add(a, uint32(u))) = l
				*(*int32)(unsafe.Add(a, uint32(n)+3940)) = l
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
			L = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
			if f == L {
				*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
				o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = o + 3816
				v = *(*int32)(unsafe.Add(a, uint32(o)+3820))
				*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = v
				*(*int32)(unsafe.Add(a, uint32(v))) = f
				*(*int32)(unsafe.Add(a, uint32(o)+3820)) = f
			} else {
			}
			w = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = w
			N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
			if N == w {
				p = 1
			} else {
				m.StepsLeft = c - 1
				O = Fn5615(m, l0)
				a = m.M
				c = m.StepsLeft
				p = O
			}
		}
		P = *(*int32)(unsafe.Add(a, uint32(e)+4))
		Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(P))) = Q
		m.G0 = e + 16
		if p != 0 {
			R = m.G0
			b = R - 96
			m.G0 = b
			q = 1
			r = *(*int32)(unsafe.Add(a, uint32(l1)))
			i = *(*int64)(unsafe.Add(a, uint32(r+16)))
			if base.I32_wrap_i64(i)&q != 0 {
				h = q
			} else {
				if base.B2i32(i&8 == 0) == 0 {
					if i&16 != 0 {
						h = q
					} else {
						*(*int64)(unsafe.Add(a, uint32(r+16))) = i&4294967278 | -541165879280
						m.StepsLeft = c - 1
						S = Fn1950(m, l0, l1, j, 2, 25355320)
						a = m.M
						c = m.StepsLeft
						h = S
					}
				} else {
					x = 32
					ae = *(*int64)(unsafe.Add(a, uint32(r+x)))
					y = l0 + 52
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
					*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
					T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
					s = -523986010112
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
					*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
					U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
					*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
					*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
					*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
					*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362028
					*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
					z = 0
					*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(z)
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
					*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
					*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
					af = *(*int64)(unsafe.Add(a, uint32(j)))
					*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
					m.StepsLeft = c - 1
					V = Fn5157(m, l0, b+x, 8637704, b+40, b+16, z)
					a = m.M
					c = m.StepsLeft
					W = *(*int32)(unsafe.Add(a, uint32(b)+60))
					X = *(*int32)(unsafe.Add(a, uint32(b)+64))
					*(*int32)(unsafe.Add(a, uint32(W))) = X
					Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
					Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
					*(*int32)(unsafe.Add(a, uint32(Y))) = Z
					aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
					ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
					*(*int32)(unsafe.Add(a, uint32(aa))) = ab
					h = V
				}
			}
			m.G0 = b + 96
			A = h
		} else {
			A = g
		}
		ac = *(*int32)(unsafe.Add(a, uint32(d)))
		ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(ac))) = ad
		B = A
	} else {
		B = 0
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return B
}
func Fn7328(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, f, g, i, j, k, l, n, o, c, d, p, q int32
	_, _ = l, n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		f = int32(12) << (uint(32-h) % 32)
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		i = m.G1
		j = *(*int32)(unsafe.Add(a, uint32(i+160)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+16))
		if k == 5 {
			l = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+56)), base.Ui32(f)))
		} else {
		}
		n = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(f)))
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if o != 0 {
	} else {
		c = l0 + 4
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if d == c {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(p))) = d
			q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn7329(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, e, f, h, i, j, k, l, n, c, o, p int32
	_, _ = k, l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		e = int32(12) << (uint(32-g) % 32)
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h+160)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+16))
		if j == 5 {
			k = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+56)), base.Ui32(e)))
		} else {
		}
		l = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32(e)))
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if n != 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == l0+4 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(o))) = c
			p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		}
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn7338(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, d, t, u, v, w, x, y, z, i, A, b, B, e, g, l int32
	var n, o, h, p, q, j, C, D, k, f, E int32
	var r int64
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, _consts[110]))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[111]))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[112]))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[113]))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if y < 3 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if z == 3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	i = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25437588
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	m.StepsLeft = c - 1
	B = Fn10906(m, b+12, l1, l2)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == i {
		k = e
		f = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = l - e
	if uint32(g-n) <= 1 {
		goto c
	}
	q = l
d:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(j)
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D + 1
	k = j
	f = C
b:
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	E = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = c - 1
	Fn2034(m, 25936656, E, 3, 8452465, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, f)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return
c:
	o = g + 32
	m.StepsLeft = c - 1
	h = Fn1061(m, o)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		k = e
		f = i
		goto b
	}
	if g != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	Fn1062(m, e)
	a = m.M
	c = m.StepsLeft
	p = h + n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	q = p
	goto d
e:
	base.MemoryCopy(m, h, e, g)
	goto f
}
func Fn7341(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, d, e, f, n, o, p, g, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	d = Fn6724(m, l1, k, l)
	a = m.M
	c = m.StepsLeft
	e = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if d == 0 {
		g = 0
		h = f
		i = e
	} else {
		m.StepsLeft = c - 1
		n = Fn5450(m, l1, d, 0)
		a = m.M
		c = m.StepsLeft
		o = *(*int32)(unsafe.Add(a, uint32(b)+4))
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = n
		h = p
		i = o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	m.G0 = b + 16
	m.StepsLeft = c
	return g
}
func Fn7398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, l, d, i, y, c, n, f, z, o, A, B, C, D, E, F int32
	var p, q, G, H, g, r, I, J, K, s, L, e, t, N, j, O int32
	var u, P, h, Q int32
	var v, R, k, w, S int64
	x = m.G0
	l = 32
	d = x - l
	m.G0 = d
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 510
	i = d + 24
	y = m.G0
	c = y - l
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if n != 0 {
		goto d
	}
c:
	t = 0
	m.StepsLeft = b - 1
	Fn10874(m, t, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = 0
	P = m.G0
	h = P - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	m.StepsLeft = b - 1
	Q = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = Q
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e != 0 {
		goto g
	}
h:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
a:
	m.G0 = c + 32
	goto f
b:
	k = *(*int64)(unsafe.Add(a, uint32(i)))
	if k&510 == 256 {
		e = 1
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(d+8)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if r == 0 {
		goto i
	}
	s = r
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	L = Fn7388(m, g, H, s, c+8, c)
	a = m.M
	b = m.StepsLeft
	e = L
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	o = z + n<<4
	A = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if f == A {
		goto k
	}
	if f == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int64)(unsafe.Add(a, uint32(F+f<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p - 1
	goto b
l:
	if f != 0 {
		goto m
	}
	q = 8485692
n:
	m.StepsLeft = b - 1
	G = Fn7124(m, l0, q)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto b
	}
	e = 0
	goto a
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	if B != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 256
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(D+1) <= uint32(C) {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto b
	}
	e = 0
	goto a
m:
	q = 8484990
	goto n
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	s = I + J - K
	goto j
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = N + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	if j == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(O+j<<3-8))) = S
	goto h
}
func Fn7407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, l, c, i, z, d, n, f, A, o, B, C, D, E, F, G int32
	var p, q, H, I, g, r, J, K, L, s, N, e, t, O, j, P int32
	var u, Q, h, R int32
	var v, S, k, w, x, T int64
	y = m.G0
	l = 32
	c = y - l
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 510
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	i = c + 24
	z = m.G0
	d = z - l
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if n != 0 {
		goto d
	}
c:
	t = 0
	m.StepsLeft = b - 1
	Fn10874(m, t, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = 0
	Q = m.G0
	h = Q - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	m.StepsLeft = b - 1
	R = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = R
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e != 0 {
		goto g
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
a:
	m.G0 = d + 32
	goto f
b:
	k = *(*int64)(unsafe.Add(a, uint32(i)))
	if k&510 == 256 {
		e = 1
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(c+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if r == 0 {
		goto i
	}
	s = r
j:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = w
	m.StepsLeft = b - 1
	N = Fn7388(m, g, I, s, d+8, d)
	a = m.M
	b = m.StepsLeft
	e = N
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	o = A + n<<4
	B = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if f == B {
		goto k
	}
	if f == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int64)(unsafe.Add(a, uint32(G+f<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(i))) = S
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p - 1
	goto b
l:
	if f != 0 {
		goto m
	}
	q = 8485692
n:
	m.StepsLeft = b - 1
	H = Fn7124(m, l0, q)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto b
	}
	e = 0
	goto a
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	if C != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 256
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(E+1) <= uint32(D) {
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto b
	}
	e = 0
	goto a
m:
	q = 8484990
	goto n
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	s = J + K - L
	goto j
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = O + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	if j == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int64)(unsafe.Add(a, uint32(c)+24))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(P+j<<3-8))) = base.I64_extend_i32_u(base.B2i32(x&510 != 256)&base.I32_wrap_i64(x)) | T&-2
	goto h
}
func Fn7432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, v, k, b, w, x, e, l, n, o, p, q, r, y, i, f int32
	var j, z, A, B int32
	var c, s, t, u int64
	var g float64
	h = 0
	v = m.G0
	k = 16
	b = v - k
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 25517672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	x = m.G0
	e = x - k
	m.G0 = e
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = base.I64_rotl(c&-4294967296+541165879296, int64(31))
	if 6 < uint64(s) {
		goto c
	}
	switch base.I32_wrap_i64(s) - 1 {
	case 0:
		f = h
		goto a
	case 1, 2, 3:
		goto c
	case 4:
		goto e
	case 5:
		goto f
	default:
	}
	l = base.I32_wrap_i64(c)
	if 0 <= l-1073741824 {
		goto b
	}
	n = 1
	f = l<<(uint(n)%32) | n
a:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	j = 1
g:
	m.G0 = e + 16
	if j == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	if l3 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	m.G0 = b + 16
	m.StepsLeft = d
	return j
b:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	y = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d - 1
	i = Fn6850(m, l0, 25517152, 8637760, e)
	a = m.M
	d = m.StepsLeft
	if i == r {
		j = h
		goto g
	}
	m.StepsLeft = d - 1
	Fn1206(m, i, 0, l1)
	a = m.M
	d = m.StepsLeft
	f = i
	goto a
c:
	if 18446743528248705023 < uint64(c) {
		goto b
	}
	g = base.F64_reinterpret_i64(c)
	o = 0
	t = c & 9223372036854775807
	u = 9218868437227405312
	if base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == o)|(base.B2i32(c == int64(-9223372036854775807-1))|base.B2i32(t == u)|base.B2i32(uint64(u) < uint64(t)))|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == o)|base.F64_ne(g, base.F64_trunc(g))) != 0 {
		goto b
	}
	p = base.I32_trunc_sat_f64_s(g)
	if 0 <= p-1073741824 {
		goto b
	}
	q = 1
	f = p<<(uint(q)%32) | q
	goto a
e:
	f = base.I32_wrap_i64(c)
	goto a
f:
	f = base.I32_wrap_i64(c) | 2
	goto a
}
func Fn7577(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var c, f, h, g, i, j, k, d, l, n int32
	_, _ = j, k
	e = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	if e&-4294967296 == -523986010112 {
	} else {
		c = base.I32_wrap_i64(e)
		if c == 0 {
		} else {
			f = l1 & -1048576
			h = *(*int32)(unsafe.Add(a, uint32(f)))
			if h == 0 {
				g = *(*int32)(unsafe.Add(a, uint32(f)+32))
				i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if i == 5 {
					j = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+56)), base.Ui32(int32(24))))
				} else {
				}
				k = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(int32(24))))
			} else {
			}
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if d != 0 {
				l = *(*int32)(unsafe.Add(a, uint32(d)))
				n = *(*int32)(unsafe.Add(a, uint32(l)+4))
				m.StepsLeft = b - 1
				m.T0[n].(func(*base.Module, int32))(m, d)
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
	m.StepsLeft = b
	return
}
func Fn7665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, i, j, k, B, l, e, d, n, o, f, p, q, r, s int32
	var t, C, u, v, D, w, E, g, h, F, x, y, z int32
	A = m.G0
	c = A - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i-8)))
	k = *(*int32)(unsafe.Add(a, uint32(j+24)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 4 <= uint32(B) {
		goto c
	}
	x = k
	y = i
d:
	*(*int64)(unsafe.Add(a, uint32(y-16))) = base.I64_extend_i32_u(x) | -489626271744
	z = 1
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return z
c:
	m.StepsLeft = b - 1
	Fn7643(m, c+7, j)
	a = m.M
	b = m.StepsLeft
	l = 0
	e = c + 8
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if uint32(d) <= 2 {
		goto f
	}
	if uint32(d) < 1073741823 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = C + u
	v = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, v)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = D - u
	h = v
g:
	if h == 0 {
		z = l
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = h
	y = F
	goto d
b:
	h = g
	goto g
a:
	m.StepsLeft = b - 1
	E = Fn5977(m, l0, e, d, l)
	a = m.M
	b = m.StepsLeft
	g = E
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	if w != 0 {
		g = w
		goto b
	}
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d == 1 {
		goto i
	}
	if base.I32_extend8_s(f) < 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[116]))))
	if p == 255 {
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if q < 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[116]))))
	if r == 255 {
		goto a
	}
	s = o + p<<8 + r<<2
j:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto a
	}
	g = t
	goto b
i:
	s = o + f<<2 + 16384
	goto j
}
func Fn7667(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, d, w, x, c, y, e, j, k, f, l, n, o, p, q int32
	var z, r, s, A, t, B, g, h, C, u int32
	i = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w-8)))
	m.StepsLeft = b - 1
	Fn7644(m, d+11, x)
	a = m.M
	b = m.StepsLeft
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if c == i {
		goto c
	}
	e = d + 12
	if uint32(c) <= 2 {
		goto d
	}
	if uint32(c) < 1073741823 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = z + r
	s = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, s)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = A - r
	h = s
e:
	if h == 0 {
		u = i
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(C-16))) = base.I64_extend_i32_u(h) | -489626271744
g:
	u = 1
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return u
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(y-16))) = -523986010112
	goto g
b:
	h = g
	goto e
a:
	m.StepsLeft = b - 1
	B = Fn5977(m, l0, e, c, 0)
	a = m.M
	b = m.StepsLeft
	g = B
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c == 1 {
		goto i
	}
	if base.I32_extend8_s(f) < 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[116]))))
	if l == 255 {
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if n < 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[116]))))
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
}
func Fn7669(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, d, w, x, c, y, e, j, k, f, l, n, o, p, q int32
	var z, r, s, A, t, B, g, h, C, u int32
	i = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w-8)))
	m.StepsLeft = b - 1
	Fn7642(m, d+12, x)
	a = m.M
	b = m.StepsLeft
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if c == i {
		goto c
	}
	e = d + 13
	if uint32(c) <= 2 {
		goto d
	}
	if uint32(c) < 1073741823 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = z + r
	s = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, s)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = A - r
	h = s
e:
	if h == 0 {
		u = i
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(C-16))) = base.I64_extend_i32_u(h) | -489626271744
g:
	u = 1
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return u
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(y-16))) = -523986010112
	goto g
b:
	h = g
	goto e
a:
	m.StepsLeft = b - 1
	B = Fn5977(m, l0, e, c, 0)
	a = m.M
	b = m.StepsLeft
	g = B
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c == 1 {
		goto i
	}
	if base.I32_extend8_s(f) < 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[116]))))
	if l == 255 {
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if n < 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[116]))))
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
}
func Fn7672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, U, c, e, E, f, n, F, g, o, h, p, V, q, W, i int32
	var G, X, H, Y, j, r, I, s, t, J, K, u, Z, k, L, aa int32
	var N, ab, v, w, ac, x, y, O, P, Q, ad, R, z, A, d, ae int32
	var S, B, af, ag, C, ah, ai, T, aj, l, ak int32
	var al, am int64
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D == U {
		goto f
	}
	S = D
g:
	B = S + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	if B != 0 {
		goto h
	}
	T = 0
	aj = m.G0
	l = aj - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	m.StepsLeft = b - 1
	ak = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = ak
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = l0 + 28
	if e == E {
		g = 16
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		g = 1
		goto d
	}
	if 134217727 < uint32(f) {
		goto i
	}
	n = 1
	F = f << 4
	g = f<<(uint(n)%32) | base.B2i32(7 < uint32(n<<(uint(0-base.I32_clz(F-n))%32)-F))
d:
	o = g << 3
	m.StepsLeft = b - 1
	h = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if e != E {
		goto j
	}
	if h != 0 {
		j = h
		r = e
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&1 != 0 {
		goto k
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(V)
	d = 0
a:
	if d == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = ae
	goto g
b:
	d = A
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	A = 1
	goto b
j:
	if h == 0 {
		goto m
	}
	v = h
	w = e
n:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac == 0 {
		goto o
	}
	x = w
	y = v
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(y))) = am
	O = 8
	P = x + O
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(P) < uint32(Q+ad<<3) {
		x = P
		y = y + O
		goto p
	}
	R = Q
q:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	z = v
	goto c
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I == 0 {
		z = j
		goto c
	}
	s = r
	t = j
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(t))) = al
	J = 8
	K = s + J
	if uint32(K) < uint32(r+I<<3) {
		s = K
		t = t + J
		goto r
	}
	z = j
	goto c
k:
	i = 0
	G = p & -2
	X = *(*int32)(unsafe.Add(a, uint32(G)+112))
	m.StepsLeft = b - 1
	H = Fn5610(m, X, i, o, i, G)
	a = m.M
	b = m.StepsLeft
	if H == i {
		A = i
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = H
	r = Y
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&1 == 0 {
		W = 1
		*(*uint8)(unsafe.Add(a, uint32(q)+74)) = uint8(W)
		d = 0
		goto a
	}
	m.StepsLeft = b - 1
	Fn6732(m, q&-2)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&1 == 0 {
		goto s
	}
	k = 0
	L = u & -2
	aa = *(*int32)(unsafe.Add(a, uint32(L)+112))
	m.StepsLeft = b - 1
	N = Fn5610(m, aa, k, o, k, L)
	a = m.M
	b = m.StepsLeft
	if N == k {
		A = k
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = N
	w = ab
	goto n
s:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+73)) = uint8(Z)
	d = 0
	goto a
o:
	R = w
	goto q
l:
	m.StepsLeft = b
	return 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = ag + B<<3
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(C-8))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(C-4))) = af
	*(*uint8)(unsafe.Add(a, uint32(C-7))) = uint8(ai)
	m.StepsLeft = b
	return 1
}
func Fn7673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, U, c, e, E, f, n, F, g, o, h, p, V, q, W, i int32
	var G, X, H, Y, j, r, I, s, t, J, K, u, Z, k, L, aa int32
	var N, ab, v, w, ac, x, y, O, P, Q, ad, R, z, A, d, ae int32
	var S, B, af, ag, C, ah, ai, T, aj, l, ak int32
	var al, am int64
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D == U {
		goto f
	}
	S = D
g:
	B = S + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	if B != 0 {
		goto h
	}
	T = 0
	aj = m.G0
	l = aj - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	m.StepsLeft = b - 1
	ak = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = ak
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = l0 + 28
	if e == E {
		g = 16
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		g = 1
		goto d
	}
	if 134217727 < uint32(f) {
		goto i
	}
	n = 1
	F = f << 4
	g = f<<(uint(n)%32) | base.B2i32(7 < uint32(n<<(uint(0-base.I32_clz(F-n))%32)-F))
d:
	o = g << 3
	m.StepsLeft = b - 1
	h = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if e != E {
		goto j
	}
	if h != 0 {
		j = h
		r = e
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&1 != 0 {
		goto k
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(V)
	d = 0
a:
	if d == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = ae
	goto g
b:
	d = A
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	A = 1
	goto b
j:
	if h == 0 {
		goto m
	}
	v = h
	w = e
n:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac == 0 {
		goto o
	}
	x = w
	y = v
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(y))) = am
	O = 8
	P = x + O
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(P) < uint32(Q+ad<<3) {
		x = P
		y = y + O
		goto p
	}
	R = Q
q:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	z = v
	goto c
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I == 0 {
		z = j
		goto c
	}
	s = r
	t = j
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(t))) = al
	J = 8
	K = s + J
	if uint32(K) < uint32(r+I<<3) {
		s = K
		t = t + J
		goto r
	}
	z = j
	goto c
k:
	i = 0
	G = p & -2
	X = *(*int32)(unsafe.Add(a, uint32(G)+112))
	m.StepsLeft = b - 1
	H = Fn5610(m, X, i, o, i, G)
	a = m.M
	b = m.StepsLeft
	if H == i {
		A = i
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = H
	r = Y
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&1 == 0 {
		W = 1
		*(*uint8)(unsafe.Add(a, uint32(q)+74)) = uint8(W)
		d = 0
		goto a
	}
	m.StepsLeft = b - 1
	Fn6732(m, q&-2)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&1 == 0 {
		goto s
	}
	k = 0
	L = u & -2
	aa = *(*int32)(unsafe.Add(a, uint32(L)+112))
	m.StepsLeft = b - 1
	N = Fn5610(m, aa, k, o, k, L)
	a = m.M
	b = m.StepsLeft
	if N == k {
		A = k
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = N
	w = ab
	goto n
s:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+73)) = uint8(Z)
	d = 0
	goto a
o:
	R = w
	goto q
l:
	m.StepsLeft = b
	return 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = ag + B<<3
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(C-8))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(C-4))) = af
	*(*uint8)(unsafe.Add(a, uint32(C-7))) = uint8(ai)
	m.StepsLeft = b
	return 1
}
func Fn7862(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, f, g int32
	var h, e, i int64
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8500635
	h = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if g == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		i = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == i {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn7938(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, d, b, e, f, j, g, h, k, l int32
	var n, o int64
	var p float64
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	n = *(*int64)(unsafe.Add(a, uint32(f+24)))
	p = *(*float64)(unsafe.Add(a, uint32(f+d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != 0 {
		g = e
	} else {
		g = 8637704
	}
	m.StepsLeft = c - 1
	h = Fn7920(m, l0, g, b)
	a = m.M
	c = m.StepsLeft
	if h != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		o = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(k-16))) = base.I64_extend_i32_u(base.B2i32(l == base.I32_wrap_i64(n))&base.B2i32(o == base.I64_trunc_sat_f64_s(p))) | -515396075520
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return h
}
func Fn7985(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, y, l, d, z, i, g, A, n, B, b, C, j, k, o, p int32
	var D, E, q, r, F, G, H, I, f, J, s, t, K, u, L, N int32
	var O, e, P, v, w, x, Q, R, S int32
	var T, U int64
	h = 0
	y = m.G0
	l = 16
	d = y - l
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 8
	T = *(*int64)(unsafe.Add(a, uint32(z-i)))
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(T)
	g = 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	n = d + g
	B = m.G0
	b = B - 144
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	j = *(*int32)(unsafe.Add(a, uint32(C+l)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j & 255
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = int32(uint32(j)>>(uint(i)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25954168
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(i)
	k = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 55834574849
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 | o
	p = b + g
	m.StepsLeft = c - 1
	Fn8295(m, p, b+132)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int64)(unsafe.Add(a, uint32(D+24)))
	m.StepsLeft = c - 1
	E = Fn8299(m, p, U, h)
	a = m.M
	c = m.StepsLeft
	if E == h {
		e = h
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if q == r {
		goto d
	}
	if 1073741823 <= uint32(q-r) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 1 {
		goto f
	}
	m.StepsLeft = c - 1
	O = Fn5138(m, b+12, u, 0)
	a = m.M
	c = m.StepsLeft
	e = O
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch P - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
b:
	m.G0 = b + 144
	if e != 0 {
		goto i
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	m.G0 = d + 16
	m.StepsLeft = c
	return base.B2i32(e != 0)
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[92])))
	I = *(*int32)(unsafe.Add(a, uint32(H)+448))
	e = I
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+160))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = J + s
	t = 0
	m.StepsLeft = c - 1
	Fn1069(m, f, 129, t)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = K - s
	e = t
	goto a
f:
	m.StepsLeft = c - 1
	N = Fn5137(m, b+12, u, 0)
	a = m.M
	c = m.StepsLeft
	e = N
	goto a
c:
	m.StepsLeft = c - 1
	Fn1062(m, x)
	a = m.M
	c = m.StepsLeft
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w == k {
		goto b
	}
	x = w
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v != k {
		x = v
		goto c
	}
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(Q-16))) = base.I64_extend_i32_u(e) | -489626271744
	goto j
}
func Fn8069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, f, g int32
	var h, e, i int64
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8500635
	h = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if g == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		i = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == i {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn8102(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, d, e, j int32
	var k int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	k = *(*int64)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = c - 1
	d = Fn6851(m, l0, 25540560, 8637760, b)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		e = 16
		*(*int64)(unsafe.Add(a, uint32(d+e))) = k & 140737488355327
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(j-e))) = base.I64_extend_i32_u(d) | -498216206336
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return base.B2i32(d != 0)
}
func Fn8157(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, e, h, d, i, j, k int32
	var l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	e = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	d = Fn8303(m, l0, b+e, 0)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = base.I64_extend_i32_u(d) | -489626271744
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return base.B2i32(d != 0)
}
func Fn8226(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, e, h, d, i, j, k int32
	var l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	e = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	d = Fn8304(m, l0, b+e, 0)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(i-16))) = base.I64_extend_i32_u(d) | -489626271744
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return base.B2i32(d != 0)
}
func Fn8240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, g, t, u, j, v, p, w, d, x, e, c, h, y, k int32
	var z, A, B, C, D, E, F, G, H, I, l, n, J, f, K, L int32
	var q, r, o int32
	i = 0
	s = m.G0
	g = s - 16
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	j = *(*int32)(unsafe.Add(a, uint32(u+56)))
	m.StepsLeft = b - 1
	v = Fn7458(m, j+936, l0)
	a = m.M
	b = m.StepsLeft
	if v == i {
		o = i
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+960))
	if p == 0 {
		goto e
	}
	r = p
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(r) | -489626271744
	o = 1
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return o
e:
	m.StepsLeft = b - 1
	w = Fn8280(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	d = j + 960
	x = m.G0
	e = x - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto b
	}
	h = c & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+32))
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if z == 0 {
		goto b
	}
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(A)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B == 1 {
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	Fn3508(m, G, c, I)
	a = m.M
	b = m.StepsLeft
b:
	l = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if n == 0 {
		goto d
	}
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	m.StepsLeft = b - 1
	Fn1422(m, n, n+32, e+8, 28)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 0 {
		o = i
		goto c
	}
	r = q
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+68))
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if D != F {
		goto b
	}
	goto h
d:
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if K != 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if d == L {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1413(m, f+32, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	J = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if J != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = 0
	goto a
}
func Fn8268(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[42])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(e) <= uint32(c) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(i+c<<1))))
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
func Fn8293(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var c, f, h, g, i, j, k, d, l, n int32
	_, _ = j, k
	e = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if e&-4294967296 == -523986010112 {
	} else {
		c = base.I32_wrap_i64(e)
		if c == 0 {
		} else {
			f = l1 & -1048576
			h = *(*int32)(unsafe.Add(a, uint32(f)))
			if h == 0 {
				g = *(*int32)(unsafe.Add(a, uint32(f)+32))
				i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if i == 5 {
					j = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+56)), base.Ui32(int32(6840))))
				} else {
				}
				k = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(int32(6840))))
			} else {
			}
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = 0
			if d != 0 {
				l = *(*int32)(unsafe.Add(a, uint32(d)))
				n = *(*int32)(unsafe.Add(a, uint32(l)+4))
				m.StepsLeft = b - 1
				m.T0[n].(func(*base.Module, int32))(m, d)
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
	m.StepsLeft = b
	return
}
func Fn8307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, e, r, d, g, b, l, f, n, s, t, o, h, i, j, p int32
	var u, v, w, x, y, z int32
	var A, B, C, k int64
	q = m.G0
	e = q - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	r = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = c - 1
	d = Fn6851(m, l0, 25542440, 8637760, e)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto d
	}
e:
	m.G0 = e + 16
	m.StepsLeft = c
	return d
d:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(d+16))) = base.F64_convert_i64_s(A)
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	*(*int64)(unsafe.Add(a, uint32(d+24))) = B | -541165879296
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(e))) = C | -498216206336
	g = 2
	k = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d+32))) = k
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if l != d {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(g) < uint32(f) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+196))
	o = t + f
	if uint32(o) < uint32(g) {
		goto b
	}
	h = 3
	i = o
g:
	if uint32(g) < uint32(f) {
		goto h
	}
	j = f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	if uint32(h) < uint32(i) {
		goto j
	}
	p = h
k:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = p - j
l:
	z = int32(*(*int8)(unsafe.Add(a, uint32(l3))))
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(z) | -539018395648
	goto e
m:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto l
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if u != 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if v != 0 {
		goto a
	}
	if l != 0 {
		goto n
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	x = *(*int32)(unsafe.Add(a, uint32(b)+172))
	y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(x) < uint32(y) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, b, 21)
	a = m.M
	c = m.StepsLeft
	goto a
f:
	n = 3
	if uint32(n) < uint32(f) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+196))
	h = n
	i = s + f
	goto g
h:
	j = g
	goto i
j:
	p = i
	goto k
n:
	m.StepsLeft = c - 1
	w = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if w == 0 {
		goto m
	}
	goto c
	goto c
}
func Fn8455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, f, d, l, n, o, p, c, g, i, h, j int32
	e = 0
	k = m.G0
	f = k - 48
	m.G0 = f
	m.StepsLeft = a - 1
	d = Fn8485(m, f+12, l1, e, e, e)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+24))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = 25543456
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if p != 2 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(d)+28))
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(c)+8))
			i = 0
			if base.B2i32(g == i)|base.B2i32(g == 25542640) == i {
				m.StepsLeft = a - 1
				Fn1062(m, g)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			h = *(*int32)(unsafe.Add(b, uint32(c)+4))
			j = 0
			if base.B2i32(h == j)|base.B2i32(h == 25542640) == j {
				m.StepsLeft = a - 1
				Fn1062(m, h)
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
	m.G0 = f + 48
	m.StepsLeft = a
	return o
}
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, C, D, h, k, E, F, l, G, H, I, J, n, o, K, L int32
	var N, p, q, au, O, r, av, s, t, P, aw, Q, u, i, ax, v int32
	var w, ay, d, az, aA, aB, R, S, x, aC, aD, aE, T, aF, aG, U int32
	var V, W, aH, aI, aJ, X, aK, Y, aL, Z, aM, aN, f, aO, y, aP int32
	var c, aQ, aR, aS, aa, ab, z, aT, aU, ac, ad, aV, aW, ae, af, ag int32
	var aX, j, ah, aY, aZ, a0, ai, a1, aj, a2, ak, A, a3, e, a4, a5 int32
	var a6, al, am, B, a7, a8, a9, an, ba, bb, ao, ap, aq, bc, bd, be int32
	var ar, bf, as, bg, at, bh int32
	_, _, _, _ = aH, aX, aY, bc
	g = *(*int32)(unsafe.Add(a, _consts[117]))
	if g == 0 {
		goto a
	}
	C = 2
	D = g + C
	h = *(*int32)(unsafe.Add(a, uint32(g<<(uint(C)%32))+uint32(_consts[118])))
	if h <= 15 {
		goto l
	}
	n = D
	o = g<<2 + 25544888
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 < K {
		goto a
	}
	if l1 == K {
		goto n
	}
	L = n + 1
	if L < g+h-14 {
		n = L
		o = o + 4
		goto m
	}
a:
	i = 0
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if ax == 513 {
		goto p
	}
q:
	f = l0 + 44
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if aO == 768 {
		goto r
	}
	A = 0
	a3 = m.G0
	e = a3 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch a5 {
	case 0:
		B = 8637602
		goto c
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = u
	goto o
i:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[119])))
	if base.B2i32(q == p)|0 != 0 {
		u = p
		goto d
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[120]))))
	if au <= 1 {
		u = p
		goto d
	}
	O = 2
	r = q + 25567233
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	av = Fn1018(m, r)
	a = m.M
	b = m.StepsLeft
	s = 1
	t = av + r + s
	P = O - s
	if uint32(s) < uint32(P) {
		O = P
		r = t
		goto u
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aw != 0 {
		goto v
	}
	Q = 0
w:
	u = Q
	goto d
l:
	if h <= 0 {
		goto a
	}
	k = D
	E = h + 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = k << 2
	l = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
	if l1 < l {
		goto a
	}
	G = k + 2
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[118])))
	if l1 < H {
		N = G + l1 - l
		goto i
	}
	I = 1
	J = E - I
	if I < J {
		k = G - l + H
		E = J
		goto x
	}
	goto a
n:
	N = n + h - 16
	goto i
v:
	Q = t
	goto w
j:
	m.StepsLeft = b
	return l2
p:
	v = l0 + 44
	w = 0
	ay = m.G0
	d = ay - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	switch aA {
	case 0:
		x = 8637602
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
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aN&1 == 0 {
		goto j
	}
	goto q
e:
	m.StepsLeft = b - 1
	aC = Fn8533(m, az, x, 8408917, w, i, d+8, d+12)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aD <= 0 {
		goto B
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aI&4 == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	X = aJ - 4
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aK - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Z = aL - 4
	if Z == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
f:
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aM)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
C:
	m.G0 = d + 16
	goto A
y:
	x = l0 + 67
	goto e
z:
	aB = *(*int32)(unsafe.Add(a, uint32(v)+32))
	R = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if R != 0 {
		goto D
	}
	S = 8637602
E:
	x = S
	goto e
D:
	S = R
	goto E
B:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if T&1 != 0 {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	U = base.I32_extend16_s(T)
	if U < 0 {
		goto G
	}
	V = U >> 5
H:
	W = V
I:
	m.StepsLeft = b - 1
	aH = Fn8759(m, l2, 0, W, aC, 0, aE)
	a = m.M
	b = m.StepsLeft
	goto C
F:
	aF = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aF)
	W = 0
	goto I
G:
	V = aG
	goto H
r:
	y = 0
	aP = m.G0
	c = aP - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = y
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch aR {
	case 0:
		z = 8637602
		goto g
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b
	return l2
g:
	m.StepsLeft = b - 1
	aT = Fn8533(m, aQ, z, 8432203, y, i, c+72, c+76)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < aU {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ac <= 0 {
		goto k
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if ad&1 != 0 {
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ae = base.I32_extend16_s(ad)
	if ae < 0 {
		goto N
	}
	af = ae >> 5
O:
	ag = af
P:
	m.StepsLeft = b - 1
	aX = Fn8759(m, l2, 0, ag, aT, 0, ac)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 80
	goto L
J:
	z = l0 + 67
	goto g
K:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aa != 0 {
		goto Q
	}
	ab = 8637602
R:
	z = ab
	goto g
Q:
	ab = aa
	goto R
k:
	m.StepsLeft = b - 1
	j = Fn8756(m, c+8, i, -1)
	a = m.M
	b = m.StepsLeft
	ah = 0
	m.StepsLeft = b - 1
	aY = Fn8750(m, l2, j, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aZ&4 == ah {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ai = a0 - 4
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ak = a2 - 4
	if ak == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto b
M:
	aV = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aV)
	ag = 0
	goto P
N:
	af = aW
	goto O
c:
	m.StepsLeft = b - 1
	a7 = Fn8533(m, a4, B, 8432203, A, i, e+8, e+12)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a8 <= 0 {
		goto S
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bd&4 == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ar = be - 4
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bf - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	at = bg - 4
	if at == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
h:
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bh)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
T:
	m.G0 = e + 16
	goto j
s:
	B = l0 + 67
	goto c
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	al = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if al != 0 {
		goto U
	}
	am = 8637602
V:
	B = am
	goto c
U:
	am = al
	goto V
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if an&1 != 0 {
		goto W
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = base.I32_extend16_s(an)
	if ao < 0 {
		goto X
	}
	ap = ao >> 5
Y:
	aq = ap
Z:
	m.StepsLeft = b - 1
	bc = Fn8759(m, l2, 0, aq, a7, 0, a9)
	a = m.M
	b = m.StepsLeft
	goto T
W:
	ba = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ba)
	aq = 0
	goto Z
X:
	ap = bb
	goto Y
}
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, i, j, c, d, k, b, l, h, n, e, f int32
	if 0 < l2 {
		goto c
	}
d:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(g^2147483647) < uint32(l2) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2 + g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = j - c
	if l2 <= d {
		b = l2
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(k)
	if 0 < d {
		b = d
		goto a
	}
	e = d
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + f
	goto d
e:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2147483647
	return
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = l + c
	if l1 == h {
		e = b
		f = c
		goto b
	}
	if b != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = b
	f = n
	goto b
f:
	base.MemoryCopy(m, h, l1, b)
	goto g
}
func Fn8484(m *base.Module, l0 int32) {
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
func Fn8487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, u, v, n, o, c, w, x, p, q, d, f, r, s, g, h int32
	var i, e, t, j, k int32
	l = 8637602
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch u {
	case 0:
		c = l
		goto a
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
f:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(f == 0)|base.B2i32(f != r) != 0 {
		j = f
		k = r
		goto c
	}
	s = 1
	g = c + s
	h = d + s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	t = 1
	if e == i {
		g = g + t
		h = h + t
		goto g
	}
	j = e
	k = i
c:
	m.StepsLeft = b
	return base.B2i32(j-k == 0)
h:
	d = l0 + 19
	goto b
a:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch w {
	case 0:
		d = l
		goto b
	case 1:
		goto h
	case 2:
		goto i
	default:
		goto f
	}
d:
	c = l1 + 19
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	n = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if n != 0 {
		goto j
	}
	o = 8637602
k:
	c = o
	goto a
j:
	o = n
	goto k
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if p != 0 {
		goto l
	}
	q = 8637602
m:
	d = q
	goto b
l:
	q = p
	goto m
}
func Fn8491(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, j, k, e, l, f, n, g int32
	var o int64
	_ = k
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 != 0 {
		d = 0
		m.StepsLeft = a - 1
		i = Fn8485(m, l0, 8637602, d, d, d)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
		m.StepsLeft = a - 1
		j = Fn1018(m, l1)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
		o = *(*int64)(unsafe.Add(b, uint32(c)+8))
		*(*int64)(unsafe.Add(b, uint32(c))) = o
		m.StepsLeft = a - 1
		k = Fn8479(m, i, c, d)
		b = m.M
		a = m.StepsLeft
	} else {
		e = *(*int32)(unsafe.Add(b, _consts[121]))
		if e == 0 {
			*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
			m.StepsLeft = a - 1
			l = Fn8475(m, c+8)
			b = m.M
			a = m.StepsLeft
			f = l
		} else {
			f = e
		}
		n = 0
		*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(n)
		*(*int32)(unsafe.Add(b, uint32(l0))) = 25543456
		g = 4
		m.StepsLeft = a - 1
		Fn8478(m, l0+g, f+g)
		b = m.M
		a = m.StepsLeft
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn8498(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, c, g, h, i, j, d, q, k, l, n, o, e int32
	f = 8637602
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch p {
	case 0:
		e = f
		goto a
	case 1:
		goto b
	case 2:
		goto c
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
	m.StepsLeft = b
	return e
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if n != 0 {
		goto d
	}
	o = 8637602
e:
	e = o
	goto a
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto f
	}
	i = 8637602
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto g
	}
	d = i
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q == 64 {
		goto i
	}
	k = d
j:
	l = k
k:
	m.StepsLeft = b
	return l + g
f:
	l = h
	goto k
g:
	d = j
	goto h
i:
	k = i
	goto j
d:
	o = l0 + n + 19
	goto e
}
func Fn8506(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, g, f, h, i, j, k, l int32
	e = 0
	*(*uint8)(unsafe.Add(b, _consts[122])) = uint8(e)
	c = *(*int32)(unsafe.Add(b, _consts[123]))
	if c == e {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(c)+24))
		if d == 0 {
		} else {
			g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
			if g == 0 {
			} else {
				f = *(*int32)(unsafe.Add(b, uint32(d)))
				if f == 25542640 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, f)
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
		h = *(*int32)(unsafe.Add(b, uint32(c)+20))
		m.StepsLeft = a - 1
		Fn8591(m, h)
		b = m.M
		a = m.StepsLeft
		i = *(*int32)(unsafe.Add(b, uint32(c)+16))
		m.StepsLeft = a - 1
		Fn8591(m, i)
		b = m.M
		a = m.StepsLeft
		j = *(*int32)(unsafe.Add(b, uint32(c)+12))
		m.StepsLeft = a - 1
		Fn8591(m, j)
		b = m.M
		a = m.StepsLeft
		k = *(*int32)(unsafe.Add(b, uint32(c)+8))
		m.StepsLeft = a - 1
		Fn8591(m, k)
		b = m.M
		a = m.StepsLeft
		l = *(*int32)(unsafe.Add(b, uint32(c)+4))
		m.StepsLeft = a - 1
		Fn8591(m, l)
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
	m.StepsLeft = a
	return 1
}
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	if f <= 0 {
		goto e
	}
	if l1 == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 25542640 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
b:
	if l1 == 25542640 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1062(m, l1)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 25542640 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
d:
	if c == 25542640 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	if l1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = a
	return
}
func Fn8529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, c, d, h int32
	if l1 <= 80 {
		return l1 - 16
	}
	if uint32(l1) <= 107 {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return e | l1<<8 - 20736
	}
	if uint32(l1) <= 125 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return f | (l1<<16 | g<<8) - 7077888
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 == 126 {
		return c<<8 | d<<16 | b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	return h | (c<<16 | d<<24 | b<<8)
}
func Fn8534(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, d, e, f, j, g, h, k, i, l, a int32
	b = 0
	d = int32(*(*int8)(unsafe.Add(c, uint32(l0))))
	if uint32((d-48)&255) <= 9 {
		goto b
	}
	h = d - 65
	if 25 < uint32(h) {
		a = b
		goto a
	}
	k = int32(*(*int8)(unsafe.Add(c, uint32(l0)+1)))
	i = k - 65
	if 25 < uint32(i) {
		a = b
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if l != 0 {
		a = b
		goto a
	}
	a = h*26 + i + 1001
a:
	return a
b:
	e = int32(*(*int8)(unsafe.Add(c, uint32(l0)+1)))
	if uint32((e-58)&255) < 246 {
		a = b
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(c, uint32(l0)+2)))
	if uint32((f-58)&255) < 246 {
		a = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if j != 0 {
		a = b
		goto a
	}
	g = 10
	return (d*g+e)*g + f - 5327
}
func Fn8536(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, i, j, k, l, e, n, f, g int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(c == d)|base.B2i32(c == 25542640) == d {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if e != 0 {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = f
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
		g = 8637602
		*(*int32)(unsafe.Add(a, uint32(l1))) = g
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn8572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, o, e, p, q, f, g, h, i, j, k, l, n int32
	_ = o
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	o = base.B2i32(c < d)
	if c < d {
		goto c
	}
	e = d
d:
	if e <= 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = q
	g = p
	h = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	j = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if uint32(i) < uint32(j) {
		n = -1
		goto b
	}
	if uint32(i) <= uint32(j) {
		goto f
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return n
a:
	if c < d {
		goto g
	}
	n = base.B2i32(d < c)
	goto b
c:
	e = c
	goto d
f:
	k = 2
	l = h - 1
	if l == 0 {
		goto a
	}
	f = f + k
	g = g + k
	h = l
	goto e
g:
	m.StepsLeft = a
	return -1
}
func Fn8576(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	c := m.M
	var i, a, b, e, j, k, l, n, f, g, h int32
	i = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	a = *(*int32)(unsafe.Add(c, uint32(i)))
	if a != 2147483647 {
		b = -2464
		e = 0
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			j = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[124])))
			k = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[125])))
			l = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[126])))
			n = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[127])))
			f = e + base.B2i32(j&a == a) + base.B2i32(k&a == a) + base.B2i32(l&a == a) + base.B2i32(n&a == a)
			g = b + 32
			if g != 0 {
				b = g
				e = f
				continue
			}
			break
			break
		}
		h = f
	} else {
		h = 308
	}
	m.StepsLeft = d
	return h
}
func Fn8577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, e, c, i, f, d, j, g, k, l int32
	h = 308
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(c) <= uint32(h) {
		goto a
	}
	i = c
b:
	f = c
	d = c<<3 + 25796464
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == i {
		goto d
	}
	j = f + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g != 2147483647 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b
	return l
a:
	i = h
	goto b
d:
	if l1 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if k&g != g {
		f = j
		d = d + 8
		goto c
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto j
}
func Fn8582(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, i, e, f, j, g, h, k, l int32
	var d int64
	_ = l
	m.StepsLeft = c - 1
	b = Fn1061(m, 152)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(i)
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25808120
		*(*int32)(unsafe.Add(a, uint32(b))) = 25808064
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
		e = *(*int32)(unsafe.Add(a, _consts[128]))
		if e != 0 {
			f = e
		} else {
			f = 25955128
		}
		m.StepsLeft = c - 1
		j = Fn8688(m, b, f)
		a = m.M
		c = m.StepsLeft
		g = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[129])))
		if g != 0 {
			h = g
		} else {
			h = 25955128
		}
		m.StepsLeft = c - 1
		k = Fn8688(m, j, h)
		a = m.M
		c = m.StepsLeft
		m.StepsLeft = c - 1
		l = Fn8705(m, k)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.StepsLeft = c
	return b
}
func Fn8597(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, c, f, n, g, h, i, o, j, d, p, k, l int32
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	if b == 0 {
		m.StepsLeft = a
		return 0
	}
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = c + 2
		n = int32(*(*uint16)(unsafe.Add(e, uint32(c+b))))
		if n != 0 {
			c = f
			continue
		}
		break
		break
	}
	g = f - 2
	h = g >> 1
	i = 32
	o = base.I32_div_s(h-i, i)
	if h <= 0 {
		m.StepsLeft = a
		return 0
	}
	j = 0
	d = b
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		p = int32(*(*uint16)(unsafe.Add(e, uint32(d))))
		k = p + j*37
		l = d + (o<<1 + 2)
		if uint32(l) < uint32(g+b) {
			j = k
			d = l
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return k
}
func Fn8600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, c, d, k, l, f, e, g, r, n, o, p, h, i, s, q int32
	j = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == d {
		goto b
	}
	k = 0
	if base.B2i32(c == k)|base.B2i32(d == k) != 0 {
		goto c
	}
	l = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if l == 0 {
		h = d
		i = j
		goto a
	}
	f = l
	e = d
	g = c + 2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if r != f&65535 {
		goto e
	}
	n = 2
	o = e + n
	p = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if p != 0 {
		f = p
		e = o
		g = g + n
		goto d
	}
	h = o
	i = j
a:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	q = base.B2i32(s == i&65535)
f:
	m.StepsLeft = a
	return q
b:
	m.StepsLeft = a
	return 1
c:
	q = 0
	goto f
e:
	h = e
	i = f
	goto a
}
func Fn8601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, c, d, k, l, f, e, g, r, n, o, p, h, i, s, q int32
	j = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == d {
		goto b
	}
	k = 0
	if base.B2i32(c == k)|base.B2i32(d == k) != 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l == 0 {
		h = d
		i = j
		goto a
	}
	f = l
	e = d
	g = c + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r != f&255 {
		goto e
	}
	n = 1
	o = e + n
	p = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if p != 0 {
		f = p
		e = o
		g = g + n
		goto d
	}
	h = o
	i = j
a:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = base.B2i32(s == i&255)
f:
	m.StepsLeft = a
	return q
b:
	m.StepsLeft = a
	return 1
c:
	q = 0
	goto f
e:
	h = e
	i = f
	goto a
}
func Fn8605(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, g, f int32
	var e int64
	b = *(*int32)(unsafe.Add(a, _consts[130]))
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if d != 0 {
			if d != 25542640 {
				m.StepsLeft = c - 1
				Fn1062(m, d)
				a = m.M
				c = m.StepsLeft
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		} else {
		}
		g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		if g != 0 {
			if b == 25542640 {
			} else {
				m.StepsLeft = c - 1
				Fn1062(m, b)
				a = m.M
				c = m.StepsLeft
			}
		} else {
			e = 0
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
			*(*int64)(unsafe.Add(a, uint32(b))) = e
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
		}
		*(*int32)(unsafe.Add(a, _consts[130])) = 0
	} else {
	}
	f = 0
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(f)
	base.MemoryFill(m, int32(25955404), f, int32(72))
	m.StepsLeft = c
	return 1
}
func Fn8613(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, f int32
	var e int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if d != 0 {
			if d != 25542640 {
				m.StepsLeft = b - 1
				Fn1062(m, d)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
		} else {
		}
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		if g != 0 {
			if c == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		} else {
			e = 0
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
			*(*int64)(unsafe.Add(a, uint32(c))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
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
func Fn8623(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, h, g int32
	if l0 == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if d == 0 {
		} else {
			e = *(*int32)(unsafe.Add(b, uint32(d)+4))
			if e != 0 {
				c = e
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					f = *(*int32)(unsafe.Add(b, uint32(c)+4))
					h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
					if h == 0 {
					} else {
						g = *(*int32)(unsafe.Add(b, uint32(c)))
						if g == 25542640 {
						} else {
							m.StepsLeft = a - 1
							Fn1062(m, g)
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
					if f != 0 {
						c = f
						continue
					}
					break
					break
				}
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
func Fn8632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, g, b, h, d int32
	var f int64
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= e {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25543276
		f = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
		d = 0
		m.StepsLeft = c - 1
		Fn8631(m, b+8, d, b+16, d, d, d, l2)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn8633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, g, b, h, d int32
	var f int64
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= e {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25543276
		f = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
		d = 0
		m.StepsLeft = c - 1
		Fn8631(m, b+8, d, d, b+16, d, d, l2)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn8634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, g, b, h, d int32
	var f int64
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= e {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25543276
		f = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
		d = 0
		m.StepsLeft = c - 1
		Fn8631(m, b+8, d, d, d, b+16, d, l2)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn8697(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, c, d, q, i, e, j, r, k, s, t, f, l, n int32
	var g int32
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o|p != 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if d == 0 {
			} else {
				if d <= 0 {
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(c)+16))
					if q == 0 {
					} else {
						i = d
						e = h
						j = h
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							r = *(*int32)(unsafe.Add(a, uint32(c)+12))
							k = *(*int32)(unsafe.Add(a, uint32(r+e)))
							if k != 0 {
								s = *(*int32)(unsafe.Add(a, uint32(c)+16))
								m.StepsLeft = b - 1
								m.T0[s].(func(*base.Module, int32))(m, k)
								a = m.M
								b = m.StepsLeft
								t = *(*int32)(unsafe.Add(a, uint32(c)+4))
								f = t
							} else {
								f = i
							}
							l = j + 1
							if l < f {
								i = f
								e = e + 4
								j = l
								continue
							}
							break
							break
						}
					}
				}
				n = 0
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
				g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
				if g == n {
				} else {
					if g != 25542640 {
						m.StepsLeft = b - 1
						Fn1062(m, g)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn8720(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j int32
	c = -564
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[132])))
		if e == 0 {
		} else {
			m.StepsLeft = a - 1
			f = Fn8674(m, e)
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
		*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[132]))) = 0
		g = c + 12
		if g != 0 {
			c = g
			continue
		}
		break
		break
	}
	d = -304
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		h = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[133])))
		if h == 0 {
		} else {
			m.StepsLeft = a - 1
			i = Fn8674(m, h)
			b = m.M
			a = m.StepsLeft
			if i == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, i)
				b = m.M
				a = m.StepsLeft
			}
		}
		*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[133]))) = 0
		j = d + 4
		if j != 0 {
			d = j
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return 1
}
func Fn8753(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, f, d, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if l1 <= 29 {
		goto c
	}
	if 2147483637 < uint32(l1) {
		goto a
	}
	e = (l1<<1 + 21) & -16
	m.StepsLeft = b - 1
	c = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	d = 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(e-d) >> (uint(f) % 32))
b:
	m.StepsLeft = b
	return l0
c:
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	goto b
a:
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto b
}
func Fn8771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var o, e, f, p, g, a, h, b, i, j, k, l, c, n int32
	o = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	e = int32(*(*uint16)(unsafe.Add(d, uint32(l0)+4)))
	if e&2 != 0 {
		f = l0 + 6
	} else {
		f = o
	}
	p = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	g = base.I32_extend16_s(e)
	if g < 0 {
		a = p
	} else {
		a = g >> 5
	}
	h = 0
	if a <= h {
		b = a
	} else {
		b = h
	}
	i = f + b<<1
	if l2 == i {
	} else {
		j = a - b
		if l1 < j {
			k = l1
		} else {
			k = j
		}
		l = 0
		if l <= l1 {
			c = k
		} else {
			c = l
		}
		if c <= 0 {
		} else {
			n = c << 1
			if n == 0 {
			} else {
				base.MemoryCopy(m, l2, i, n)
			}
		}
	}
	return
}
func Fn8782(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, e, i, f, j, g, k, l, n int32
	_ = n
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if d&17 != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto b
	}
	if c < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	n = Fn8749(m, l0, l, 0, c)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
c:
	if d&4 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = h - 4
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = j - 4
	if g == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
a:
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
}
func Fn8786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, h, a, i, j, e, k, f, l, n, g int32
	d = l1
	h = m.G0
	a = h - 16
	m.G0 = a
	if uint32(d) <= 65535 {
		goto a
	}
	if 1114111 < uint32(d) {
		g = 0
		goto b
	}
	i = d&1023 | 56320
	*(*uint16)(unsafe.Add(c, uint32(a)+14)) = uint16(i)
	j = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(c, uint32(a)+12)) = uint16(j)
	e = 2
c:
	k = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	f = 0
	m.StepsLeft = b - 1
	l = Fn8749(m, k, a+12, f, e)
	c = m.M
	b = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l)+4)))
	g = base.B2i32(n&17 == f)
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return g
a:
	*(*uint16)(unsafe.Add(c, uint32(a)+12)) = uint16(d)
	e = 1
	goto c
}
func Fn8790(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, b, s, i, d, t, j, e, k, u, l, f, n, v, g, o int32
	var p, q, r int32
	h = 0
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b == h {
		m.StepsLeft = a
		return 0
	}
	s = *(*int32)(unsafe.Add(c, uint32(b)+16))
	i = int32(*(*uint16)(unsafe.Add(c, uint32(b)+4)))
	if i&2 != 0 {
		d = b + 6
	} else {
		d = s
	}
	if d == 0 {
		m.StepsLeft = a
		return 1
	}
	t = *(*int32)(unsafe.Add(c, uint32(b)+8))
	j = base.I32_extend16_s(i)
	if j < 0 {
		e = t
	} else {
		e = j >> 5
	}
	k = 32
	u = base.I32_div_s(e-k, k)
	if 0 < e {
		l = 1
		f = d
		n = h
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			v = int32(*(*uint16)(unsafe.Add(c, uint32(f))))
			g = v + n*37
			o = f + (u<<(uint(l)%32) + 2)
			if uint32(o) < uint32(d+e<<(uint(l)%32)) {
				f = o
				n = g
				continue
			}
			break
			break
		}
		p = 1
		if uint32(g) <= uint32(p) {
			q = p
		} else {
			q = g
		}
		r = q
	} else {
		r = 1
	}
	m.StepsLeft = a
	return r
}
func Fn8897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, e, i, f, g int32
	var d int64
	h = m.G0
	b = h - 32
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	m.StepsLeft = c - 1
	e = Fn8898(m, l0, l1, l2, l3, l4, b+4, l5, l6, l7)
	a = m.M
	c = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < i {
		goto a
	}
	if e <= l3 {
		goto b
	}
	g = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l7))) = g
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	if l6 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	if f <= 0 {
		goto a
	}
	g = f
	goto c
}
func Fn8904(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, i, e, j, f, k, g int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25857144
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if base.B2i32(c == 25542640)|base.B2i32(c == d)|base.B2i32(c == l0+68) == d {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h&4 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		e = i - 4
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		f = j - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			g = k - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn8928(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, f, g, d, h, n, i, o, p, e, j, k int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25857440
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l == c {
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
				n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
				i = *(*int32)(unsafe.Add(b, uint32(n+d)))
				if i != 0 {
					o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
					m.StepsLeft = a - 1
					m.T0[o].(func(*base.Module, int32))(m, i)
					b = m.M
					a = m.StepsLeft
					p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
					e = p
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
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if k != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, k)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	m.StepsLeft = a
	return l0
}
func Fn8930(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, f, g, d, h, n, i, o, p, e, j, k int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25857440
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l == c {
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
				n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
				i = *(*int32)(unsafe.Add(b, uint32(n+d)))
				if i != 0 {
					o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
					m.StepsLeft = a - 1
					m.T0[o].(func(*base.Module, int32))(m, i)
					b = m.M
					a = m.StepsLeft
					p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
					e = p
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
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if k != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, k)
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
func Fn8969(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, f, l, g, n, o, p, q, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < h {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if c&1 == 0 {
		goto b
	}
	g = c
c:
	if g&2 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+128))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < p {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	r = q | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(r)
a:
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+124))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < k {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if d&20 == 4 {
		goto d
	}
	e = -12
e:
	f = e&d | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(f)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < l {
		goto a
	}
	g = f
	goto c
d:
	e = -10
	goto e
}
func Fn8970(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bo, d, bp, bq, br, F, bs, G, bt, b, e, bu, H, I, J, f int32
	var K, L, N, O, g, P, Q, R, S, h, T, U, V, W, i, X int32
	var Y, Z, aa, j, ab, ac, ad, ae, k, af, ag, ah, ai, l, aj, ak int32
	var al, am, n, an, ao, ap, aq, o, ar, as, at, au, p, av, aw, ax int32
	var ay, q, az, aA, aB, aC, r, aD, aE, aF, aG, s, aH, aI, aJ, aK int32
	var t, aL, aM, aN, aO, u, aP, aQ, aR, aS, v, aT, aU, aV, aW, w int32
	var aX, aY, aZ, a0, x, a1, a2, a3, a4, y, a5, a6, a7, a8, z, a9 int32
	var ba, bb, bc, A, bd, be, bf, bg, B, bh, C, bv, bi, bj, bk, D int32
	var bl, bm, bn, bw, bx, by, E, bz, bA, bB int32
	bo = m.G0
	d = bo - 16
	m.G0 = d
	if uint32(l1) <= 23 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = c
	return
b:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bp&8 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4)) = l2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if F == 127 {
		goto f
	}
	E = F
g:
	bz = E + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+100)) = uint8(E)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bB = bA & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bB)
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+128))
	m.StepsLeft = c - 1
	m.T0[br].(func(*base.Module, int32, int32))(m, l0, d+12)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bs)
	G = 24
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	b = base.I32_extend8_s(bt)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	bu = base.B2i32(base.I32_extend8_s(e) <= b)
	H = 127
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	J = base.I32_extend8_s(I)
	if base.I32_extend8_s(e) <= b {
		goto i
	}
	f = e
j:
	K = base.B2i32(b < J) & base.B2i32(J < base.I32_extend8_s(f))
	if K != 0 {
		goto k
	}
	L = 0 - (bu | base.B2i32(e == H))
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	O = base.I32_extend8_s(N)
	if K != 0 {
		goto m
	}
	g = f
n:
	P = base.B2i32(b < O) & base.B2i32(O < base.I32_extend8_s(g))
	if P != 0 {
		goto o
	}
	Q = L
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	S = base.I32_extend8_s(R)
	if P != 0 {
		goto q
	}
	h = g
r:
	T = base.B2i32(b < S) & base.B2i32(S < base.I32_extend8_s(h))
	if T != 0 {
		goto s
	}
	U = Q
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	W = base.I32_extend8_s(V)
	if T != 0 {
		goto u
	}
	i = h
v:
	X = base.B2i32(b < W) & base.B2i32(W < base.I32_extend8_s(i))
	if X != 0 {
		goto w
	}
	Y = U
x:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	aa = base.I32_extend8_s(Z)
	if X != 0 {
		goto y
	}
	j = i
z:
	ab = base.B2i32(b < aa) & base.B2i32(aa < base.I32_extend8_s(j))
	if ab != 0 {
		goto A
	}
	ac = Y
B:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	ae = base.I32_extend8_s(ad)
	if ab != 0 {
		goto C
	}
	k = j
D:
	af = base.B2i32(b < ae) & base.B2i32(ae < base.I32_extend8_s(k))
	if af != 0 {
		goto E
	}
	ag = ac
F:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	ai = base.I32_extend8_s(ah)
	if af != 0 {
		goto G
	}
	l = k
H:
	aj = base.B2i32(b < ai) & base.B2i32(ai < base.I32_extend8_s(l))
	if aj != 0 {
		goto I
	}
	ak = ag
J:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	am = base.I32_extend8_s(al)
	if aj != 0 {
		goto K
	}
	n = l
L:
	an = base.B2i32(b < am) & base.B2i32(am < base.I32_extend8_s(n))
	if an != 0 {
		goto M
	}
	ao = ak
N:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	aq = base.I32_extend8_s(ap)
	if an != 0 {
		goto O
	}
	o = n
P:
	ar = base.B2i32(b < aq) & base.B2i32(aq < base.I32_extend8_s(o))
	if ar != 0 {
		goto Q
	}
	as = ao
R:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	au = base.I32_extend8_s(at)
	if ar != 0 {
		goto S
	}
	p = o
T:
	av = base.B2i32(b < au) & base.B2i32(au < base.I32_extend8_s(p))
	if av != 0 {
		goto U
	}
	aw = as
V:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	ay = base.I32_extend8_s(ax)
	if av != 0 {
		goto W
	}
	q = p
X:
	az = base.B2i32(b < ay) & base.B2i32(ay < base.I32_extend8_s(q))
	if az != 0 {
		goto Y
	}
	aA = aw
Z:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	aC = base.I32_extend8_s(aB)
	if az != 0 {
		goto aa
	}
	r = q
ab:
	aD = base.B2i32(b < aC) & base.B2i32(aC < base.I32_extend8_s(r))
	if aD != 0 {
		goto ac
	}
	aE = aA
ad:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	aG = base.I32_extend8_s(aF)
	if aD != 0 {
		goto ae
	}
	s = r
af:
	aH = base.B2i32(b < aG) & base.B2i32(aG < base.I32_extend8_s(s))
	if aH != 0 {
		goto ag
	}
	aI = aE
ah:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	aK = base.I32_extend8_s(aJ)
	if aH != 0 {
		goto ai
	}
	t = s
aj:
	aL = base.B2i32(b < aK) & base.B2i32(aK < base.I32_extend8_s(t))
	if aL != 0 {
		goto ak
	}
	aM = aI
al:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	aO = base.I32_extend8_s(aN)
	if aL != 0 {
		goto am
	}
	u = t
an:
	aP = base.B2i32(b < aO) & base.B2i32(aO < base.I32_extend8_s(u))
	if aP != 0 {
		goto ao
	}
	aQ = aM
ap:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	aS = base.I32_extend8_s(aR)
	if aP != 0 {
		goto aq
	}
	v = u
ar:
	aT = base.B2i32(b < aS) & base.B2i32(aS < base.I32_extend8_s(v))
	if aT != 0 {
		goto as
	}
	aU = aQ
at:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	aW = base.I32_extend8_s(aV)
	if aT != 0 {
		goto au
	}
	w = v
av:
	aX = base.B2i32(b < aW) & base.B2i32(aW < base.I32_extend8_s(w))
	if aX != 0 {
		goto aw
	}
	aY = aU
ax:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	a0 = base.I32_extend8_s(aZ)
	if aX != 0 {
		goto ay
	}
	x = w
az:
	a1 = base.B2i32(b < a0) & base.B2i32(a0 < base.I32_extend8_s(x))
	if a1 != 0 {
		goto aA
	}
	a2 = aY
aB:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	a4 = base.I32_extend8_s(a3)
	if a1 != 0 {
		goto aC
	}
	y = x
aD:
	a5 = base.B2i32(b < a4) & base.B2i32(a4 < base.I32_extend8_s(y))
	if a5 != 0 {
		goto aE
	}
	a6 = a2
aF:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	a8 = base.I32_extend8_s(a7)
	if a5 != 0 {
		goto aG
	}
	z = y
aH:
	a9 = base.B2i32(b < a8) & base.B2i32(a8 < base.I32_extend8_s(z))
	if a9 != 0 {
		goto aI
	}
	ba = a6
aJ:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	bc = base.I32_extend8_s(bb)
	if a9 != 0 {
		goto aK
	}
	A = z
aL:
	bd = base.B2i32(b < bc) & base.B2i32(bc < base.I32_extend8_s(A))
	if bd != 0 {
		goto aM
	}
	be = ba
aN:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	bg = base.I32_extend8_s(bf)
	if bd != 0 {
		goto aO
	}
	B = A
aP:
	bh = base.B2i32(b < bg) & base.B2i32(bg < base.I32_extend8_s(B))
	if bh != 0 {
		goto aQ
	}
	C = be
aR:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	bi = base.I32_extend8_s(bv)
	if bh != 0 {
		goto aS
	}
	bj = B
aT:
	if bi < base.I32_extend8_s(bj) {
		goto aU
	}
	bk = C
aV:
	if b < bi {
		goto aW
	}
	D = C
aX:
	if 0 <= D {
		goto aY
	}
a:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bx = bw + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	E = by
	goto g
i:
	f = H
	goto j
k:
	L = 1
	goto l
m:
	g = I
	goto n
o:
	Q = 2
	goto p
q:
	h = N
	goto r
s:
	U = 3
	goto t
u:
	i = R
	goto v
w:
	Y = 4
	goto x
y:
	j = V
	goto z
A:
	ac = 5
	goto B
C:
	k = Z
	goto D
E:
	ag = 6
	goto F
G:
	l = ad
	goto H
I:
	ak = 7
	goto J
K:
	n = ah
	goto L
M:
	ao = 8
	goto N
O:
	o = al
	goto P
Q:
	as = 9
	goto R
S:
	p = ap
	goto T
U:
	aw = 10
	goto V
W:
	q = at
	goto X
Y:
	aA = 11
	goto Z
aa:
	r = ax
	goto ab
ac:
	aE = 12
	goto ad
ae:
	s = aB
	goto af
ag:
	aI = 13
	goto ah
ai:
	t = aF
	goto aj
ak:
	aM = 14
	goto al
am:
	u = aJ
	goto an
ao:
	aQ = 15
	goto ap
aq:
	v = aN
	goto ar
as:
	aU = 16
	goto at
au:
	w = aR
	goto av
aw:
	aY = 17
	goto ax
ay:
	x = aV
	goto az
aA:
	a2 = 18
	goto aB
aC:
	y = aZ
	goto aD
aE:
	a6 = 19
	goto aF
aG:
	z = a3
	goto aH
aI:
	ba = 20
	goto aJ
aK:
	A = a7
	goto aL
aM:
	be = 21
	goto aN
aO:
	B = bb
	goto aP
aQ:
	C = 22
	goto aR
aS:
	bj = bf
	goto aT
aU:
	bk = 23
	goto aV
aW:
	D = bk
	goto aX
aY:
	bl = 1
	bm = b + bl
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(D+(l0+100)))) = uint8(bm)
	bn = G - bl
	if bn != 0 {
		G = bn
		goto h
	}
	goto a
	goto a
}
func Fn8974(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, e, f, k, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	if uint32(l1) <= 23 {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
		if h&8 != 0 {
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(l0)))
			j = *(*int32)(unsafe.Add(a, uint32(i)+128))
			m.StepsLeft = b - 1
			m.T0[j].(func(*base.Module, int32, int32))(m, l0, c+12)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4)) = d
		*(*uint8)(unsafe.Add(a, uint32(l0+l1)+100)) = uint8(d)
		if l1 != 23 {
			if l1 != 2 {
			} else {
				e = 0
				*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(e)
				*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
			}
		} else {
			f = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(f)
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
		}
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
		l = k & 240
		*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(l)
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn8977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, e, h, i, b, j, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g <= 0 {
		c = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(c)
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(c)
		d = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(d)
		*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(c)
		*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(d)
		e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+156)))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
		h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+157)))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
		i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+158)))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
		b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
		j = base.B2i32(0 < b)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		if 0 < b {
			f = b
		} else {
			f = c - b
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	} else {
	}
	return
}
func Fn8992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d, o int32
	if 22 < uint32(l1) {
		goto a
	}
	if int32(1)<<(uint(l1)%32)&7732864 != 0 {
		goto c
	}
	if l1 != 4 {
		goto a
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		d = l2
		goto b
	default:
	}
	if l2 == 2 {
		goto e
	}
	c = 13
f:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+143)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+152))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l2)
	b = m.M
	a = m.StepsLeft
	j = base.I32_div_s(c-f+i, int32(7))
	m.StepsLeft = a
	return j
c:
	o = *(*int32)(unsafe.Add(b, uint32(l1<<4+l2<<2)+uint32(_consts[134])))
	m.StepsLeft = a
	return o
b:
	m.StepsLeft = a
	return d
a:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+152))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	d = n
	goto b
d:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+143)))
	m.StepsLeft = a
	return base.B2i32(e == 1)
e:
	c = 7
	goto f
}
func Fn9034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, n, x, o, y, c, d, z, e, p, A, q, B, r, s, f int32
	var g, h, t, u, v, i, w, j, k int32
	l = 0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if n&1 != 0 {
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if o&1 != 0 {
		k = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_extend16_s(n)
	if c < 0 {
		goto d
	}
	d = c >> 5
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = base.I32_extend16_s(o)
	if e < 0 {
		goto f
	}
	p = e >> 5
g:
	if d != p {
		k = l
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c&2 != 0 {
		goto h
	}
	q = A
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e&2 != 0 {
		goto j
	}
	r = B
k:
	s = d << 1
	f = 0
	if s == f {
		j = f
		goto b
	}
	g = q
	h = r
	t = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u == v {
		goto m
	}
	j = u - v
b:
	k = base.B2i32(j == 0)
a:
	m.StepsLeft = b
	return k
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b
	return x & 1
d:
	d = y
	goto e
f:
	p = z
	goto g
h:
	q = l1 + 6
	goto i
j:
	r = l0 + 10
	goto k
m:
	i = 1
	w = t - i
	if w != 0 {
		g = g + i
		h = h + i
		t = w
		goto l
	}
	j = f
	goto b
}
func Fn9037(m *base.Module, l0 int32) {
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
func Fn9039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j int32
	_ = i
	e = m.G0
	c = e - 32
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if f != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		m.StepsLeft = b - 1
		d = Fn1061(m, 64)
		a = m.M
		b = m.StepsLeft
		if d != 0 {
			h = 2
			*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(h)
			*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
			m.StepsLeft = b - 1
			i = Fn8750(m, d, l0+8, 0)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
		m.StepsLeft = b - 1
		Fn8594(m, c+28, g, c+16, c+12, 3, l2)
		a = m.M
		b = m.StepsLeft
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		m.StepsLeft = b - 1
		Fn8595(m, c+28, j, l0+8)
		a = m.M
		b = m.StepsLeft
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn9040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h int32
	_ = h
	e = m.G0
	c = e - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn1061(m, 64)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		g = 2
		*(*uint16)(unsafe.Add(b, uint32(d)+4)) = uint16(g)
		*(*int32)(unsafe.Add(b, uint32(d))) = 25837860
		m.StepsLeft = a - 1
		h = Fn8750(m, d, l1, 0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l2
	m.StepsLeft = a - 1
	Fn8594(m, c+28, f, c+16, c+12, 3, l3)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return
}
func Fn9046(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, i, j, k, l, e, n, f, o, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = h - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if c != 0 {
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			j = *(*int32)(unsafe.Add(a, uint32(i)+4))
			m.StepsLeft = b - 1
			m.T0[j].(func(*base.Module, int32))(m, c)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
		if k&4 == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			e = l - 4
			n = *(*int32)(unsafe.Add(a, uint32(e)))
			f = n - 1
			*(*int32)(unsafe.Add(a, uint32(e))) = f
			if f != 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				g = o - 4
				if g == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, g)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		if l0 == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn9079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, e, z, h, k, A, B, l, C, n, D, o, E, F int32
	var p, q, r, d, G, g, f, H, s, t, u, I, J, v, K, w int32
	var L, x, N, y, O, P, Q, R, S int32
	_ = I
	m.StepsLeft = b - 1
	c = Fn1061(m, 144)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l4
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(i)
	j = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l3
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 25863468
	e = c + 76
	z = m.G0
	h = z + -64
	m.G0 = h
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if k == 0 {
		goto g
	}
	switch k - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return Q
a:
	m.G0 = h - -64
	goto j
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&4 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = B - 4
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	n = C - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = D - 4
	if o == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
b:
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(E)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto a
c:
	m.StepsLeft = b - 1
	d = Fn8756(m, h, r, -1)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if g < 0 {
		goto k
	}
	f = g >> 5
l:
	if f != 0 {
		goto m
	}
	v = g
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if v&4 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = K - 4
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	x = L - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = N - 4
	if y == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	r = l2 + 19
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	p = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if p != 0 {
		goto o
	}
	q = 8637602
p:
	r = q
	goto c
o:
	q = p
	goto p
k:
	f = G
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g&2 != 0 {
		goto q
	}
	s = H
r:
	t = 0
	if t < f {
		goto s
	}
	u = t
t:
	m.StepsLeft = b - 1
	I = Fn8749(m, e, s, f>>31&f, u)
	a = m.M
	b = m.StepsLeft
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	v = J
	goto n
q:
	s = d + 6
	goto r
s:
	u = f
	goto t
e:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn9133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, c, i, j, k, l, f, n, o, g, p, d int32
	var q int64
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+232))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, c+4, l0, l3)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l3)))
	if e < l {
		d = e
	} else {
		m.StepsLeft = a - 1
		q = Fn9134(m, l0, l1, l2, base.B2i32(i == 1), l3)
		b = m.M
		a = m.StepsLeft
		f = 0
		n = *(*int32)(unsafe.Add(b, uint32(l3)))
		if f < n {
			d = f
		} else {
			o = *(*int32)(unsafe.Add(b, uint32(c)+4))
			g = base.I32_wrap_i64(q)
			m.StepsLeft = a - 1
			p = Fn9135(m, o, base.F64_convert_i32_s(g-2440562), 1, l3)
			b = m.M
			a = m.StepsLeft
			d = p - g + 2440587
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return d
}
func Fn9179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, i, j, l, n, o int32
	var k, b int64
	if 0 <= l2 {
		d = 13
		e = base.I32_div_u_s(l2, d)
		j = l2 - e*d
		k = base.I64_extend_i32_u(e)
	} else {
		f = -1
		g = l2 ^ f
		h = 13
		i = base.I32_div_u_s(g, h)
		j = i*h - g + 12
		k = base.I64_extend_i32_s(i ^ f)
	}
	b = k + base.I64_extend_i32_s(l1)
	l = *(*int32)(unsafe.Add(c, uint32(l0)))
	n = *(*int32)(unsafe.Add(c, uint32(l)+228))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.I64_extend_i32_u(j*30) + b*365 + base.I64_extend_i32_s(o) + (int64(uint64(b)>>2)&1073741823 | b>>63&-1073741824) - 1
}
func Fn9188(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, i, e, j, f, k, g int32
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 25857492
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872768
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h&4 == d {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		e = i - 4
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		f = j - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			g = k - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9189(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, i, e, j, f, k, g int32
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 25857492
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872768
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h&4 == d {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		e = i - 4
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		f = j - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			g = k - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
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
func Fn9201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, n, x, o, y, d, e, z, f, p, A, q, B, r, s, g int32
	var h, i, t, u, v, j, w, k, c int32
	l = 0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if n&1 != 0 {
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if o&1 != 0 {
		c = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = base.I32_extend16_s(n)
	if d < 0 {
		goto d
	}
	e = d >> 5
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_extend16_s(o)
	if f < 0 {
		goto f
	}
	p = f >> 5
g:
	if e != p {
		c = l
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d&2 != 0 {
		goto h
	}
	q = A
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto j
	}
	r = B
k:
	s = e << 1
	g = 0
	if s == g {
		k = g
		goto b
	}
	h = q
	i = r
	t = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u == v {
		goto m
	}
	k = u - v
b:
	c = base.B2i32(k == 0)
a:
	m.StepsLeft = b
	return base.B2i32(c == 0)
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	c = x & 1
	goto a
d:
	e = y
	goto e
f:
	p = z
	goto g
h:
	q = l0 + 6
	goto i
j:
	r = l1 + 6
	goto k
m:
	j = 1
	w = t - j
	if w != 0 {
		h = h + j
		i = i + j
		t = w
		goto l
	}
	k = g
	goto b
}
func Fn9209(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, e, f, k, c, l, n, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+88))
		m.StepsLeft = b - 1
		i = m.T0[h].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return i
	}
	j = *(*int32)(unsafe.Add(a, _consts[135]))
	if j == 0 {
		*(*int32)(unsafe.Add(a, _consts[136])) = 1363
		*(*int32)(unsafe.Add(a, _consts[135])) = 1
		*(*int32)(unsafe.Add(a, _consts[137])) = 1364
		e = *(*int32)(unsafe.Add(a, _consts[138]))
		if e != 0 {
			c = e
		} else {
			m.StepsLeft = b - 1
			f = Fn10587(m)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, _consts[138])) = f
			c = f
		}
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[138]))
		c = k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+48))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return o
}
func Fn9210(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, e, j, k, f, l, n, g, o, p, c, q, r, s int32
	var t, u, v int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		i = *(*int32)(unsafe.Add(a, uint32(h)+68))
		m.StepsLeft = b - 1
		m.T0[i].(func(*base.Module, int32, int32))(m, d, l1)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+4))
		m.StepsLeft = b - 1
		m.T0[k].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+4))
		m.StepsLeft = b - 1
		m.T0[n].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+64))
	m.StepsLeft = b - 1
	c = m.T0[p].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+12))
		m.StepsLeft = b - 1
		s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = s
		t = *(*int32)(unsafe.Add(a, uint32(c)))
		u = *(*int32)(unsafe.Add(a, uint32(t)+12))
		m.StepsLeft = b - 1
		v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = v
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, g, i, j, k, l, n, e, o, p, q, r, f, s, t int32
	var u, v, w, x, c int32
	d = 0
	if l0 == l1 {
		m.StepsLeft = b
		return 1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	i = *(*int32)(unsafe.Add(a, uint32(h-g)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k-g)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j != n {
		c = d
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		if e == 0 {
			c = d
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l1)+76))
			p = *(*int32)(unsafe.Add(a, uint32(e)))
			q = *(*int32)(unsafe.Add(a, uint32(p)+20))
			m.StepsLeft = b - 1
			r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, e, o)
			a = m.M
			b = m.StepsLeft
			if r == 0 {
				c = d
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
				if f == 0 {
					c = d
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(l1)+80))
					t = *(*int32)(unsafe.Add(a, uint32(f)))
					u = *(*int32)(unsafe.Add(a, uint32(t)+12))
					m.StepsLeft = b - 1
					v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, s)
					a = m.M
					b = m.StepsLeft
					if v == 0 {
						c = d
					} else {
						w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
						x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
						c = base.B2i32(w == x)
					}
				}
			}
		}
	}
	m.StepsLeft = b
	return c
}
func Fn9232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, c, i, j, g, n, o, p, e, k, h, q, r, s, d int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	i = Fn1061(m, 360)
	b = m.M
	a = m.StepsLeft
	if i == f {
		d = f
	} else {
		j = c + 12
		m.StepsLeft = a - 1
		g = Fn10467(m, i, l0, -1, l1, j)
		b = m.M
		a = m.StepsLeft
		n = *(*int32)(unsafe.Add(b, uint32(c)+12))
		if n <= 0 {
			d = g
		} else {
			o = *(*int32)(unsafe.Add(b, uint32(g)))
			p = *(*int32)(unsafe.Add(b, uint32(o)+4))
			m.StepsLeft = a - 1
			m.T0[p].(func(*base.Module, int32))(m, g)
			b = m.M
			a = m.StepsLeft
			e = 0
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
			m.StepsLeft = a - 1
			k = Fn1061(m, 360)
			b = m.M
			a = m.StepsLeft
			if k == e {
				d = e
			} else {
				m.StepsLeft = a - 1
				h = Fn10468(m, k, l1, j)
				b = m.M
				a = m.StepsLeft
				q = *(*int32)(unsafe.Add(b, uint32(c)+12))
				if q <= 0 {
					d = h
				} else {
					r = *(*int32)(unsafe.Add(b, uint32(h)))
					s = *(*int32)(unsafe.Add(b, uint32(r)+4))
					m.StepsLeft = a - 1
					m.T0[s].(func(*base.Module, int32))(m, h)
					b = m.M
					a = m.StepsLeft
					d = e
				}
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return d
}
func Fn9246(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, f, j, g, d, h, k, l, n, o, p, q, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
c:
	d = 0
	h = c + 12
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+112))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, h)
	a = m.M
	b = m.StepsLeft
	if n == d {
		e = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, h)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(q != 0)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if j&16 != 0 {
		goto c
	}
	e = g
	goto a
}
func Fn9296(m *base.Module, l0 int32) {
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
func Fn9320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, c, e, j, k, l, n, f, g, o, h, b int32
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < i {
		b = d
		goto a
	}
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if c <= e {
		goto b
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if 0 < k {
		goto c
	}
d:
	if c <= 0 {
		b = 1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return n
a:
	return b
b:
	if e <= 0 {
		b = 1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	return j
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = f - 5500
	o = base.B2i32(c <= 0)
	if c <= 0 {
		goto f
	}
	h = g
g:
	if base.B2i32(g < f)|o != 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = 0
	goto a
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 1 {
		goto e
	}
	goto d
f:
	h = -5499
	goto g
}
func Fn9367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var e, j, f, k, c, a, b, g, h, l, n, o, i, p int32
	if 12 <= uint32(l2) {
		goto a
	}
	a = l1
	b = l2
b:
	g = a & 3
	h = *(*int32)(unsafe.Add(d, uint32(l0)+244))
	if g|base.B2i32(a < h) == 0 {
		goto c
	}
	if g|base.B2i32(h <= a) != 0 {
		i = b + 25873508
		goto d
	}
e:
	i = b + 25873496
d:
	p = int32(*(*int8)(unsafe.Add(d, uint32(i))))
	return p
a:
	e = 12
	j = base.I32_div_u_s(l2, e)
	f = -1
	k = base.I32_div_u_s(l2^f, e)
	if 0 <= l2 {
		goto f
	}
	c = k ^ f
g:
	a = c + l1
	b = c*-12 + l2
	goto b
f:
	c = j
	goto g
c:
	l = base.I32_rem_s(a, int32(400))
	n = base.I32_rem_s(a, int32(100))
	if base.B2i32(l == 0)|n != 0 {
		goto e
	}
	o = int32(*(*int8)(unsafe.Add(d, uint32(b)+uint32(_consts[139]))))
	return o
}
func Fn9386(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var P, l, Q, b, c, w, R, d, x, S, y, T, n, e, U, z int32
	var V, f, g, W, A, X, o, h, Y, B, Z, i, C, D, E, p int32
	var aa, q, F, G, ab, r, H, ac, I, j, ad, J, K, s, t, u int32
	var v, L, N, ae, af, ag int32
	var O, k float64
	P = m.G0
	l = P - 16
	m.G0 = l
	Q = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < Q {
		goto a
	}
	O = float64(8.64e+07)
	k = base.F64_floor(base.F64_div(l0, O))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(l0), base.F64_mul(k, O)))
	if base.F64_lt(k, float64(-2.147483648e+09))|base.F64_gt(k, float64(2.147483647e+09)) != 0 {
		goto d
	}
	b = base.I32_trunc_sat_f64_s(k)
	c = l + 14
	w = 0
	R = *(*int32)(unsafe.Add(a, uint32(l6)))
	if w < R {
		p = w
		goto b
	}
	d = b + 719162
	if d < b {
		goto e
	}
	x = 146097
	S = base.I32_div_u_s(d, x)
	y = -1
	T = base.I32_div_u_s(d^y, x)
	if 0 <= d {
		goto f
	}
	n = T ^ y
g:
	e = n*-146097 + d
	if 0 <= e {
		goto h
	}
	z = -1
	V = base.I32_div_u_s(e^z, int32(36524))
	f = V ^ z
i:
	g = f*-36524 + e
	if 0 <= g {
		goto j
	}
	A = -1
	X = base.I32_div_u_s(g^A, int32(1461))
	o = X ^ A
k:
	h = o*-1461 + g
	if 0 <= h {
		goto l
	}
	B = -1
	Z = base.I32_div_u_s(h^B, int32(365))
	i = Z ^ B
m:
	C = 4
	D = base.B2i32(f != C) & base.B2i32(i != C)
	if D != 0 {
		goto n
	}
	E = 366
o:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(E)
	p = f*100 + n*400 + o<<2 + i + D
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aa <= 0 {
		goto p
	}
a:
	m.G0 = l + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	p = 0
	goto b
f:
	n = S
	goto g
h:
	U = base.I32_div_u_s(e, int32(36524))
	f = U
	goto i
j:
	W = base.I32_div_u_s(g, int32(1461))
	o = W
	goto k
l:
	Y = base.I32_div_u_s(h, int32(365))
	i = Y
	goto m
n:
	E = i*65171 + h + 1
	goto o
p:
	if b+719162 < b {
		goto q
	}
	q = 0
	F = base.I32_rem_s(b+719163, int32(7))
	if F < q {
		goto r
	}
	G = 1
s:
	ab = G + F
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ab)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r&3 != 0 {
		goto t
	}
	ac = base.I32_rem_s(r, int32(100))
	if ac != 0 {
		goto u
	}
	j = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	ad = base.I32_rem_s(r, int32(400))
	if ad != 0 {
		goto v
	}
	J = j
	K = base.B2i32(60 < j)
w:
	s = J
	t = K
	u = 12
	v = 1
c:
	if t != 0 {
		goto x
	}
	L = 0
y:
	N = base.I32_div_s((L+s)*12-6, int32(367))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(N)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u<<1+N<<24>>23)+uint32(_consts[140]))))
	ag = ae - af
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ag)
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
r:
	G = 8
	goto s
t:
	H = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	s = H
	t = base.B2i32(59 < H)
	u = q
	v = 2
	goto c
u:
	I = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	J = I
	K = base.B2i32(60 < I)
	goto w
v:
	s = j
	t = base.B2i32(59 < j)
	u = q
	v = 2
	goto c
x:
	L = v
	goto y
}
func Fn9406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, bH, at, au, C, D, bI, bJ, av, E, F, aw, ax, c, q, G int32
	var H, g, bK, ay, az, I, aA, J, K, L, aB, r, N, O, aC, aD int32
	var aE, d, P, aF, aG, aH, aI, aJ, Q, R, aK, aL, h, aM, S, T int32
	var U, bL, aN, aO, aP, aQ, V, W, aR, aS, s, X, aT, aU, i, t int32
	var aV, aW, j, aX, aY, aZ, a0, a1, u, a2, k, bM, bN, bO, bP, a3 int32
	var a4, a5, Y, Z, bQ, bR, a6, aa, ab, a7, a8, e, v, ac, ad, l int32
	var bS, a9, ba, ae, bb, af, ag, ah, bc, w, ai, aj, bd, be, bf, f int32
	var ak, bg, bh, bi, bj, bk, al, am, bl, bm, n, bn, an, ao, ap, bT int32
	var bo, bp, bq, br, aq, ar, bs, bt, x, as, bu, bv, o, y, bw, bx int32
	var p, by, bz, bA, bB, bC, z, bD, bU, bV, A int32
	var bE, bF, bG int64
	B = 0
	bH = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B < bH {
		A = B
		goto a
	}
	at = 25861632
	au = 0
	C = *(*int32)(unsafe.Add(b, _consts[141]))
	if C == -1 {
		goto h
	}
	D = l0 + 100
	bI = int32(*(*int8)(unsafe.Add(b, uint32(l0)+104)))
	bJ = int32(*(*int8)(unsafe.Add(b, uint32(l0)+105)))
	if bJ <= bI {
		goto i
	}
	aJ = C
	Q = au
	R = 25861636
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = at + Q*384
	aL = 0
	h = aJ
	aM = 24
	S = R
	T = aL
	U = aL
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = base.B2i32(31 < h)
	aN = bL << 2
	aO = *(*int32)(unsafe.Add(b, uint32(aN+(aK+T<<5))))
	if aO == -1 {
		goto l
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(aO+D))))
	if aP == 0 {
		goto m
	}
	V = 0
	W = aN + S
	aR = aP
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = base.I32_extend8_s(aR)
	if aS < V {
		goto o
	}
	s = aS
p:
	X = *(*int32)(unsafe.Add(b, uint32(W)))
	aT = base.B2i32(X == -1)
	if X == -1 {
		i = s
		t = aT
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(X+D))))
	if aU != 0 {
		V = s
		W = W + 4
		aR = aU
		goto n
	}
	i = s
	t = aT
b:
	if 31 < h {
		goto q
	}
	aV = h
r:
	aW = t & base.B2i32(U < i)
	if aW != 0 {
		goto s
	}
	j = aM
t:
	if aW != 0 {
		goto u
	}
	aX = U
v:
	aY = T + 1
	aZ = *(*int32)(unsafe.Add(b, uint32(aK+aY<<5)))
	if aZ != -1 {
		h = aZ
		aM = j
		S = S + 32
		T = aY
		U = aX
		goto k
	}
	a0 = Q + 1
	a1 = *(*int32)(unsafe.Add(b, uint32(a0*384)+uint32(_consts[141])))
	if a1 == -1 {
		u = j
		goto c
	}
	if j == 24 {
		aJ = a1
		Q = a0
		R = R + 384
		goto j
	}
	u = j
c:
	a2 = u
w:
	if a2 == 23 {
		goto x
	}
y:
	a4 = 25861632
	a5 = 0
	Y = *(*int32)(unsafe.Add(b, _consts[141]))
	if Y == -1 {
		goto z
	}
	Z = l0 + 100
	bQ = int32(*(*int8)(unsafe.Add(b, uint32(l0)+104)))
	bR = int32(*(*int8)(unsafe.Add(b, uint32(l0)+105)))
	if bR <= bQ {
		goto A
	}
	bk = Y
	al = a5
	am = 25861636
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = a4 + al*384
	bm = 0
	n = bk
	bn = 24
	an = am
	ao = bm
	ap = bm
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = base.B2i32(31 < n)
	bo = bT << 2
	bp = *(*int32)(unsafe.Add(b, uint32(bo+(bl+ao<<5))))
	if bp == -1 {
		goto D
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(bp+Z))))
	if bq == 0 {
		goto E
	}
	aq = 0
	ar = bo + an
	bs = bq
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = base.I32_extend8_s(bs)
	if bt < aq {
		goto G
	}
	x = bt
H:
	as = *(*int32)(unsafe.Add(b, uint32(ar)))
	bu = base.B2i32(as == -1)
	if as == -1 {
		o = x
		y = bu
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(as+Z))))
	if bv != 0 {
		aq = x
		ar = ar + 4
		bs = bv
		goto F
	}
	o = x
	y = bu
d:
	if 31 < n {
		goto I
	}
	bw = n
J:
	bx = y & base.B2i32(ap < o)
	if bx != 0 {
		goto K
	}
	p = bn
L:
	if bx != 0 {
		goto M
	}
	by = ap
N:
	bz = ao + 1
	bA = *(*int32)(unsafe.Add(b, uint32(bl+bz<<5)))
	if bA != -1 {
		n = bA
		bn = p
		an = an + 32
		ao = bz
		ap = by
		goto C
	}
	bB = al + 1
	bC = *(*int32)(unsafe.Add(b, uint32(bB*384)+uint32(_consts[141])))
	if bC == -1 {
		z = p
		goto e
	}
	if p == 24 {
		bk = bC
		al = bB
		am = am + 384
		goto B
	}
	z = p
e:
	bD = z
O:
	if bD == 23 {
		goto P
	}
	bV = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	A = bV
a:
	m.StepsLeft = a
	return A
h:
	a2 = 24
	goto w
i:
	av = C
	E = 25861636
	F = au
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = at + F*384
	ax = 0
	c = av
	q = 24
	G = E
	H = ax
	g = ax
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = base.B2i32(31 < c)
	ay = bK << 2
	az = *(*int32)(unsafe.Add(b, uint32(ay+(aw+H<<5))))
	if az == -1 {
		goto S
	}
	I = 0
	aA = az
	J = ay + G
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(aA+D))))
	if K == 0 {
		d = q
		P = g
		goto f
	}
	if K < I {
		goto U
	}
	L = K
V:
	aB = *(*int32)(unsafe.Add(b, uint32(J)))
	if aB != -1 {
		I = L
		aA = aB
		J = J + 4
		goto T
	}
	r = L
W:
	if r <= g {
		d = q
		P = g
		goto f
	}
	N = c & 31
	if N == 5 {
		goto X
	}
	O = N
Y:
	if 31 < c {
		goto Z
	}
	aC = c
aa:
	if O != N {
		goto ab
	}
	aD = r
ac:
	if 31 < c {
		goto ad
	}
	aE = r
ae:
	d = aC
	P = aE
f:
	aF = H + 1
	aG = *(*int32)(unsafe.Add(b, uint32(aw+aF<<5)))
	if aG != -1 {
		c = aG
		q = d
		G = G + 32
		H = aF
		g = P
		goto R
	}
	aH = F + 1
	aI = *(*int32)(unsafe.Add(b, uint32(aH*384)+uint32(_consts[141])))
	if aI == -1 {
		u = d
		goto c
	}
	if d == 24 {
		av = aI
		E = E + 384
		F = aH
		goto Q
	}
	u = d
	goto c
S:
	r = 0
	goto W
U:
	L = I
	goto V
X:
	O = q
	goto Y
Z:
	aC = O
	goto aa
ab:
	aD = g
	goto ac
ad:
	aE = aD
	goto ae
l:
	i = 0
	t = 1
	goto b
m:
	aQ = 0
	i = aQ
	t = aQ
	goto b
o:
	s = V
	goto p
q:
	aV = h & 31
	goto r
s:
	j = aV
	goto t
u:
	aX = i
	goto v
x:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	bM = *(*int32)(unsafe.Add(b, uint32(l0)))
	bN = *(*int32)(unsafe.Add(b, uint32(bM)+172))
	m.StepsLeft = a - 1
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bP = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < bP {
		A = B
		goto a
	}
	bE = 12
	bF = base.I64_rem_s(base.I64_extend_i32_s(bO)*bE+17, int64(19))
	if bF < 0 {
		goto af
	}
	bG = bE
ag:
	if bG <= bF {
		goto ah
	}
	if k < 6 {
		goto ai
	}
	a3 = k + 1
	if k <= a3 {
		A = a3
		goto a
	}
	goto y
af:
	bG = -7
	goto ag
ah:
	m.StepsLeft = a
	return k
ai:
	m.StepsLeft = a
	return k
z:
	bD = 24
	goto O
A:
	a6 = Y
	aa = 25861636
	ab = a5
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = a4 + ab*384
	a8 = 0
	e = a6
	v = 24
	ac = aa
	ad = a8
	l = a8
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bS = base.B2i32(31 < e)
	a9 = bS << 2
	ba = *(*int32)(unsafe.Add(b, uint32(a9+(a7+ad<<5))))
	if ba == -1 {
		goto al
	}
	ae = 0
	bb = ba
	af = a9 + ac
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*int8)(unsafe.Add(b, uint32(bb+Z))))
	if ag == 0 {
		f = v
		ak = l
		goto g
	}
	if ag < ae {
		goto an
	}
	ah = ag
ao:
	bc = *(*int32)(unsafe.Add(b, uint32(af)))
	if bc != -1 {
		ae = ah
		bb = bc
		af = af + 4
		goto am
	}
	w = ah
ap:
	if w <= l {
		f = v
		ak = l
		goto g
	}
	ai = e & 31
	if ai == 5 {
		goto aq
	}
	aj = ai
ar:
	if 31 < e {
		goto as
	}
	bd = e
at:
	if aj != ai {
		goto au
	}
	be = w
av:
	if 31 < e {
		goto aw
	}
	bf = w
ax:
	f = bd
	ak = bf
g:
	bg = ad + 1
	bh = *(*int32)(unsafe.Add(b, uint32(a7+bg<<5)))
	if bh != -1 {
		e = bh
		v = f
		ac = ac + 32
		ad = bg
		l = ak
		goto ak
	}
	bi = ab + 1
	bj = *(*int32)(unsafe.Add(b, uint32(bi*384)+uint32(_consts[141])))
	if bj == -1 {
		z = f
		goto e
	}
	if f == 24 {
		a6 = bj
		aa = aa + 384
		ab = bi
		goto aj
	}
	z = f
	goto e
al:
	w = 0
	goto ap
an:
	ah = ae
	goto ao
aq:
	aj = v
	goto ar
as:
	bd = aj
	goto at
au:
	be = l
	goto av
aw:
	bf = be
	goto ax
D:
	o = 0
	y = 1
	goto d
E:
	br = 0
	o = br
	y = br
	goto d
G:
	x = aq
	goto H
I:
	bw = n & 31
	goto J
K:
	p = bw
	goto L
M:
	by = o
	goto N
P:
	bU = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a
	return bU
}
func Fn9451(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	h := m.M
	var a, b, c, d, e, f, g int64
	if uint32(l1-1601) <= 4294966994 {
		a = base.I64_extend_i32_s(l1)
		b = a * 11
		c = 354
		d = a*c - c
		if 0 <= l1 {
			e = base.I64_div_u_s(b+3, int64(30))
			return d + e
		}
		f = base.I64_div_u_s(-4-b, int64(30))
		return d + (f ^ -1)
	}
	g = int64(*(*int8)(unsafe.Add(h, uint32(l1)+uint32(_consts[142]))))
	return g + base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(l1-1300), float64(354.3672)), float64(460322.05)), float64(0.5)))
}
func Fn9483(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, f, d, i, j, k, g int32
	var e int64
	m.StepsLeft = c - 1
	b = Fn1061(m, 112)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25872580
		*(*int32)(unsafe.Add(a, uint32(b))) = 25879608
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
		e = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
		h = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(h)
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
		if l0 == b {
		} else {
			f = 8
			m.StepsLeft = c - 1
			Fn9333(m, b+f, l0+f)
			a = m.M
			c = m.StepsLeft
			d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			if d != 0 {
				i = *(*int32)(unsafe.Add(a, uint32(d)))
				j = *(*int32)(unsafe.Add(a, uint32(i)+12))
				m.StepsLeft = c - 1
				k = m.T0[j].(func(*base.Module, int32) int32)(m, d)
				a = m.M
				c = m.StepsLeft
				g = k
			} else {
				g = 0
			}
			*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
		}
	}
	m.StepsLeft = c
	return b
}
func Fn9484(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, d, k, e, l, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879608
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, l0+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 25837860
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i&4 == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		d = j - 4
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		e = k - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		if e != 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
func Fn9485(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, d, k, e, l, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879608
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, l0+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 25837860
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i&4 == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		d = j - 4
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		e = k - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		if e != 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
func Fn9492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, c, i, d, j, b, k, e int32
	f = m.G0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if h != 0 {
		c = g
	} else {
		c = l1 + 8
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	d = c + i<<1
	if c == 0 {
		j = 2
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+132))
		if b < 0 {
			k = 1
			*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
			*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
		} else {
			if uint32(b) <= 1023 {
				e = b<<5 | 8
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
				e = 65512
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
			*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
		}
	}
	*(*int32)(unsafe.Add(a, uint32(f-16)+12)) = d
	return
}
func Fn9534(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, c, j, d, e, g, h, k int32
	var l int64
	f = l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 1 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		if 0 < c {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			h = j
		} else {
			m.StepsLeft = b - 1
			d = Fn1061(m, 2)
			a = m.M
			b = m.StepsLeft
			e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			if c != 0 {
				base.MemoryCopy(m, d, e, c)
			} else {
			}
			g = 1 - c
			if g != 0 {
				base.MemoryFill(m, d+c, int32(0), g)
			} else {
			}
			if e != 25542640 {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
			h = d
		}
		k = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(k)
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
		m.StepsLeft = b
		return
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_extend_i32_s(f) | l&-16
	m.StepsLeft = b
	return
}
func Fn9566(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, n, c, o, j, p, f, k, q, l int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d < g {
		h = g
		e = d
		i = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = *(*int32)(unsafe.Add(b, uint32(n+e)))
			if c != 0 {
				o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
				if o == 0 {
				} else {
					j = *(*int32)(unsafe.Add(b, uint32(c)))
					if j == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, j)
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
				p = *(*int32)(unsafe.Add(b, uint32(l0)))
				f = p
			} else {
				f = h
			}
			k = i + 1
			if k < f {
				h = f
				e = e + 4
				i = k
				continue
			}
			break
			break
		}
	} else {
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if q == 0 {
	} else {
		l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if l == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, l)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn9586(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, d, f, g, i int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25883420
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
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = 0
	if base.B2i32(d == f)|base.B2i32(d == 25542640) == f {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if g != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, g)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25883640
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8591(m, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a
	return l0
}
func Fn9595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, o, p, j, q, c, d, e, k, r, l, f, g, h, n, s int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	j = p + l3 + 1
	q = *(*int32)(unsafe.Add(b, uint32(i+l1<<3)))
	c = q
	d = l1
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = c >> 31
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j+(c^k-k)))))
	l = d
	f = i + 8 + d<<3
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l + 1
	if l2 <= g {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	n = h >> 31
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j+(h^n-n)))))
	if r == s {
		l = g
		f = f + 8
		goto c
	}
	c = h
	d = g
	e = e + 1
	goto b
a:
	m.StepsLeft = a
	return e + 1
	goto a
}
func Fn9596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, p, q, j, r, c, d, e, k, s, l, f, g, h, n, t int32
	var o int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	j = q + l2 + 1
	r = *(*int32)(unsafe.Add(b, uint32(i+l1<<3)))
	c = r
	d = l1
	e = l3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		k = c >> 31
		s = int32(*(*uint8)(unsafe.Add(b, uint32(j+(c^k-k)))))
		l = d
		f = i + 8 + d<<3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = *(*int32)(unsafe.Add(b, uint32(f)))
			h = l + 1
			n = g >> 31
			t = int32(*(*uint8)(unsafe.Add(b, uint32(j+(g^n-n)))))
			if s == t {
				l = h
				f = f + 8
				continue
			}
			break
			break
		}
		o = 1
		if o < e {
			c = g
			d = h
			e = e - o
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return h
}
func Fn9598(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, r, k, s, t, u, v, w, x, y, l, z, A, B, e, C int32
	var D, E, F, G, f, g, h, n, o, p, i, q, j, b int32
	c = 0
	if l0 == l1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 4
	s = *(*int32)(unsafe.Add(a, uint32(r-k)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u-k)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if t != w {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x != y {
		b = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if l != z {
		b = c
		goto a
	}
	if l != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e != C {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D != E {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = 0
	if e == f {
		j = f
		goto b
	}
	g = F
	h = G
	n = e
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o == p {
		goto g
	}
	j = o - p
b:
	b = base.B2i32(j == 0)
a:
	m.StepsLeft = d
	return b
c:
	m.StepsLeft = d
	return 1
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if A != B {
		b = c
		goto a
	}
	goto e
g:
	i = 1
	q = n - i
	if q != 0 {
		g = g + i
		h = h + i
		n = q
		goto f
	}
	j = f
	goto b
}
func Fn9624(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, c, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	_ = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 <= f {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g <= f {
		goto c
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = k
a:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+76))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	b = m.StepsLeft
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+60))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f <= h {
		c = d
		goto a
	}
	goto b
	goto b
}
func Fn9625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var t, u, b int32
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
	if r != s {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b = base.B2i32(t == u)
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
func Fn9626(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_ = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if f <= i {
		j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		o = *(*int32)(unsafe.Add(a, uint32(n)+72))
		m.StepsLeft = b - 1
		p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, j, k, l-1)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
		m.StepsLeft = b
		return
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+60))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l1, q-1)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, u, v, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	m.StepsLeft = b
	return
}
func Fn9721(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, p, z, q, A, e, f, B, g, r, C, s, D, t int32
	var u, h, i, j, v, w, x, k, y, l, n int32
	o = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if p&1 != 0 {
		goto c
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if q&1 != 0 {
		n = o
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = base.I32_extend16_s(p)
	if e < 0 {
		goto d
	}
	f = e >> 5
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = base.I32_extend16_s(q)
	if g < 0 {
		goto f
	}
	r = g >> 5
g:
	if f != r {
		n = o
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e&2 != 0 {
		goto h
	}
	s = C
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&2 != 0 {
		goto j
	}
	t = D
k:
	u = f << 1
	h = 0
	if u == h {
		l = h
		goto b
	}
	i = s
	j = t
	v = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w == x {
		goto m
	}
	l = w - x
b:
	n = base.B2i32(l == 0)
a:
	m.StepsLeft = b
	return n
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b
	return z & 1
d:
	f = A
	goto e
f:
	r = B
	goto g
h:
	s = d + 6
	goto i
j:
	t = c + 6
	goto k
m:
	k = 1
	y = v - k
	if y != 0 {
		i = i + k
		j = j + k
		v = y
		goto l
	}
	l = h
	goto b
}
func Fn9740(m *base.Module, l0 int32) {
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
func Fn9761(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25886936
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if g != 1 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
		if c != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		d = *(*int32)(unsafe.Add(b, uint32(l0)+220))
		if d == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if h != 1 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if e != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, e)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		f = *(*int32)(unsafe.Add(b, uint32(l0)+88))
		if f == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, f)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return l0
}
func Fn9762(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25886936
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if g != 1 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
		if c != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		d = *(*int32)(unsafe.Add(b, uint32(l0)+220))
		if d == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if h != 1 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if e != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, e)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		f = *(*int32)(unsafe.Add(b, uint32(l0)+88))
		if f == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, f)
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
func Fn9793(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, e, q, r, c, f, s, k, t, u, v, i, g, l, n int32
	var w, x, y, d, h, z, o, A, B, C, D int32
	j = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch r {
	case 0, 3:
		goto g
	case 1, 4:
		goto h
	case 2:
		k = j
		goto e
	case 5, 6:
		goto i
	case 7, 8:
		goto j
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
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	i = 0
	g = l0 + 264
	m.StepsLeft = b - 1
	Fn9831(m, q, 1, k, t, u, v, i, g)
	a = m.M
	b = m.StepsLeft
	l = l0 + 8
	n = e + 12
	m.StepsLeft = b - 1
	w = Fn9734(m, g, l, n)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch y {
	case 0, 3:
		goto l
	case 1, 4:
		goto m
	case 2:
		o = i
		goto f
	case 5, 6:
		goto n
	case 7, 8:
		goto o
	default:
	}
b:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto k
c:
	s = *(*int32)(unsafe.Add(a, uint32(f+c<<2)))
	k = s
	goto e
j:
	if 4 <= uint32(c) {
		goto a
	}
	f = 25888364
	goto c
i:
	if 4 <= uint32(c) {
		goto a
	}
	f = 25888348
	goto c
h:
	if 4 <= uint32(c) {
		goto a
	}
	f = 25888332
	goto c
g:
	if 4 <= uint32(c) {
		goto a
	}
	f = 25888316
	goto c
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	m.StepsLeft = b - 1
	Fn9831(m, x, i, o, A, B, C, 0, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	D = Fn9734(m, g, l, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 16
	m.StepsLeft = b
	return D + w
f:
	goto p
d:
	z = *(*int32)(unsafe.Add(a, uint32(h+d<<2)))
	o = z
	goto f
o:
	if 4 <= uint32(d) {
		goto b
	}
	h = 25888364
	goto d
n:
	if 4 <= uint32(d) {
		goto b
	}
	h = 25888348
	goto d
m:
	if 4 <= uint32(d) {
		goto b
	}
	h = 25888332
	goto d
l:
	if 4 <= uint32(d) {
		goto b
	}
	h = 25888316
	goto d
}
func Fn9794(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, e, q, r, c, f, s, k, t, u, v, i, g, l, n int32
	var w, x, y, d, h, z, o, A, B, C, D int32
	j = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	switch r {
	case 0, 3:
		goto g
	case 1, 4:
		goto h
	case 2:
		k = j
		goto e
	case 5, 6:
		goto i
	case 7, 8:
		goto j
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
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = 0
	g = l0 + 260
	m.StepsLeft = b - 1
	Fn9831(m, q, 1, k, t, u, v, i, g)
	a = m.M
	b = m.StepsLeft
	l = l0 + 4
	n = e + 12
	m.StepsLeft = b - 1
	w = Fn9734(m, g, l, n)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	switch y {
	case 0, 3:
		goto l
	case 1, 4:
		goto m
	case 2:
		o = i
		goto f
	case 5, 6:
		goto n
	case 7, 8:
		goto o
	default:
	}
b:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto k
c:
	s = *(*int32)(unsafe.Add(a, uint32(f+c<<2)))
	k = s
	goto e
j:
	if 4 <= uint32(c) {
		goto a
	}
	f = 25888364
	goto c
i:
	if 4 <= uint32(c) {
		goto a
	}
	f = 25888348
	goto c
h:
	if 4 <= uint32(c) {
		goto a
	}
	f = 25888332
	goto c
g:
	if 4 <= uint32(c) {
		goto a
	}
	f = 25888316
	goto c
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	m.StepsLeft = b - 1
	Fn9831(m, x, i, o, A, B, C, 0, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	D = Fn9734(m, g, l, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 16
	m.StepsLeft = b
	return D + w
f:
	goto p
d:
	z = *(*int32)(unsafe.Add(a, uint32(h+d<<2)))
	o = z
	goto f
o:
	if 4 <= uint32(d) {
		goto b
	}
	h = 25888364
	goto d
n:
	if 4 <= uint32(d) {
		goto b
	}
	h = 25888348
	goto d
m:
	if 4 <= uint32(d) {
		goto b
	}
	h = 25888332
	goto d
l:
	if 4 <= uint32(d) {
		goto b
	}
	h = 25888316
	goto d
}
func Fn9836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, n, x, o, y, c, d, z, e, p, A, q, B, r, s, f int32
	var g, h, t, u, v, i, w, j, k int32
	l = 0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if n&1 != 0 {
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if o&1 != 0 {
		k = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = base.I32_extend16_s(n)
	if c < 0 {
		goto d
	}
	d = c >> 5
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_extend16_s(o)
	if e < 0 {
		goto f
	}
	p = e >> 5
g:
	if d != p {
		k = l
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto h
	}
	q = A
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto j
	}
	r = B
k:
	s = d << 1
	f = 0
	if s == f {
		j = f
		goto b
	}
	g = q
	h = r
	t = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u == v {
		goto m
	}
	j = u - v
b:
	k = base.B2i32(j == 0)
a:
	m.StepsLeft = b
	return k
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	m.StepsLeft = b
	return x & 1
d:
	d = y
	goto e
f:
	p = z
	goto g
h:
	q = l0 + 6
	goto i
j:
	r = l1 + 6
	goto k
m:
	i = 1
	w = t - i
	if w != 0 {
		g = g + i
		h = h + i
		t = w
		goto l
	}
	j = f
	goto b
}
func Fn9868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, d, e, o, f, g, h, p, c, i, q, j, r, k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if d&2 != 0 {
		e = l0 + 14
	} else {
		e = n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = base.I32_extend16_s(d)
	if f < 0 {
		g = o
	} else {
		g = f >> 5
	}
	h = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = p + l1<<3
	i = l1 - h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		j = l2 + h + q
		if uint32(j) < uint32(g) {
			r = int32(*(*uint16)(unsafe.Add(a, uint32(e+j<<1))))
			k = r
		} else {
			k = 65535
		}
		l = i + 1
		if l3 == k&65535 {
			c = c + 8
			i = l
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return l
}
func Fn9875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, e, z, A, B, n, o, p, h, C, c, f, i, j, k int32
	var g, q, l, r, s, t, u, v, D, E, w, x int32
	d = l1
	y = m.G0
	e = y - 16
	m.G0 = e
	if uint32(d) <= 16383 {
		goto c
	}
	n = int32(uint32(d) >> 16)
	if 1073676288 <= uint32(d) {
		goto d
	}
	o = d
	p = n | 16384
	h = 2
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(o)
	C = p | l2<<15
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(C)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	i = f + h
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if i <= j {
		goto f
	}
	k = j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = k << 1
	if g <= i {
		k = g
		goto g
	}
	if k == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	q = Fn1061(m, k<<2)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto i
	}
	l = q
j:
	if f <= 0 {
		goto b
	}
	r = f << 1
	if r == 0 {
		goto b
	}
	s = 1
	base.MemoryCopy(m, l+(g-f)<<(uint(s)%32), c+(j-f)<<(uint(s)%32), r)
b:
	if c != 25542640 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l
	t = l
	u = g
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = i
	if h <= 0 {
		goto a
	}
	v = h << 1
	if v == 0 {
		goto a
	}
	base.MemoryCopy(m, t+(u-i)<<1, e+10, v)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	w = D
n:
	x = w
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+60))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l2<<15|d)
	a = m.M
	b = m.StepsLeft
	x = B
	goto o
d:
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(d)
	o = n
	p = 32767
	h = 3
	goto e
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	w = E
	goto n
i:
	if c != 25542640 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto a
f:
	t = c
	u = j
	goto m
h:
	l = 25542640
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto l
p:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn9876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, e, x, y, z, n, f, A, c, g, i, j, k, h, o int32
	var l, p, q, r, s, t, B, C, u, v int32
	d = l2
	w = m.G0
	e = w - 16
	m.G0 = e
	if l1 == 0 {
		goto d
	}
	if 16646144 <= uint32(d) {
		goto e
	}
	if uint32(d) <= 255 {
		goto f
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(d)
	n = int32(uint32(d)>>10)&16320 + 16448
	f = 2
b:
	A = n | l3
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(A)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	i = g + f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if i <= j {
		goto g
	}
	k = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = k << 1
	if h <= i {
		k = h
		goto h
	}
	if k == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, k<<2)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto j
	}
	l = o
k:
	if g <= 0 {
		goto c
	}
	p = g << 1
	if p == 0 {
		goto c
	}
	q = 1
	base.MemoryCopy(m, l+(h-g)<<(uint(q)%32), c+(j-g)<<(uint(q)%32), p)
c:
	if c != 25542640 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l
	r = l
	s = h
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = i
	if f <= 0 {
		goto a
	}
	t = f << 1
	if t == 0 {
		goto a
	}
	base.MemoryCopy(m, r+(s-i)<<1, e+10, t)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	u = B
o:
	v = u
p:
	m.G0 = e + 16
	m.StepsLeft = b
	return v
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+60))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	v = z
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_rotr(d, int32(16))
	n = 32704
	f = 3
	goto b
f:
	n = d<<6 - -64
	f = 1
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	u = C
	goto o
j:
	if c != 25542640 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto a
g:
	r = c
	s = j
	goto n
i:
	l = 25542640
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto m
q:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn9877(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, e, A, B, C, n, o, h, p, d, f, i, j, k int32
	var g, q, l, r, s, t, u, v, D, E, w, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e = z - l1
	if e <= 64511 {
		goto c
	}
	n = int32(uint32(e) >> 16)
	if uint32(e) <= 67043327 {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(n)
	o = c + 14
	h = 3
	p = 65535
e:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(p)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	i = f + h
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if i <= j {
		goto f
	}
	k = j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = k << 1
	if g <= i {
		k = g
		goto g
	}
	if k == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	q = Fn1061(m, k<<2)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto i
	}
	l = q
j:
	if f <= 0 {
		goto b
	}
	r = f << 1
	if r == 0 {
		goto b
	}
	s = 1
	base.MemoryCopy(m, l+(g-f)<<(uint(s)%32), d+(j-f)<<(uint(s)%32), r)
b:
	if d != 25542640 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l
	t = l
	u = g
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = i
	if h <= 0 {
		goto a
	}
	v = h << 1
	if v == 0 {
		goto a
	}
	base.MemoryCopy(m, t+(u-i)<<1, c+10, v)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	w = D
n:
	x = w
o:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+60))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	b = m.StepsLeft
	x = C
	goto o
d:
	o = c + 12
	h = 2
	p = n | -1024
	goto e
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	w = E
	goto n
i:
	if d != 25542640 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto a
f:
	t = d
	u = j
	goto m
h:
	l = 25542640
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto l
p:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn9921(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, d, k, e, l, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25891840
	m.StepsLeft = b - 1
	Fn9922(m, l0)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25906288
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i&4 == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		d = j - 4
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		e = k - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		if e != 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
func Fn9923(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, d, k, e, l, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25891840
	m.StepsLeft = b - 1
	Fn9922(m, l0)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25906288
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i&4 == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		d = j - 4
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		e = k - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		if e != 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
func Fn10021(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, e, n, d, o, p, q, r, s, t, u, v, f int32
	var g, h, i, w, j, x, y int64
	var k float64
	_ = o
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = b + 32
	n = m.G0
	d = n - 16
	m.G0 = d
	if e != 0 {
		goto c
	}
d:
	m.G0 = d + 16
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	j = 1000
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	y = base.I64_div_s(x, j)
	k = base.F64_convert_i64_s(w*j + y)
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	m.StepsLeft = c - 1
	m.T0[r].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, k, 0, b+24, b+20, b+28)
	a = m.M
	c = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s != 0 {
		f = 1
		goto a
	}
	m.StepsLeft = c - 1
	t = Fn10022(m, l0, k, 0, e, b+16, b+12)
	a = m.M
	c = m.StepsLeft
	if t != 0 {
		goto e
	}
b:
	f = 0
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return f
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = c - 1
	o = Fn918(m, 0, 1000, d+8)
	a = m.M
	c = m.StepsLeft
	g = *(*int64)(unsafe.Add(a, uint32(d)+8))
	h = 1000000000
	i = base.I64_div_u_s(g, h)
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	p = base.I32_div_u_s(base.I32_wrap_i64(g-i*h), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(p)
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+72))
	if v != 0 {
		f = 1
		goto a
	}
	goto b
	goto b
}
func Fn10033(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, d, j, k, l, n, e, o, f, p, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25894224
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		i = *(*int32)(unsafe.Add(a, uint32(h)+4))
		m.StepsLeft = b - 1
		m.T0[i].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+4))
		m.StepsLeft = b - 1
		m.T0[k].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if l&4 == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		e = n - 4
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		f = o - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			g = p - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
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
func Fn10034(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, d, j, k, l, n, e, o, f, p, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25894224
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		i = *(*int32)(unsafe.Add(a, uint32(h)+4))
		m.StepsLeft = b - 1
		m.T0[i].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+4))
		m.StepsLeft = b - 1
		m.T0[k].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if l&4 == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		e = n - 4
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		f = o - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			g = p - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10068(m *base.Module, l0 int32) {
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
	if l0 != 25542640 {
		goto p
	}
q:
	m.StepsLeft = b
	return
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
p:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn10088(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, f, g, j, h, d, k, l int32
	i = m.G0
	c = i - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if e == 0 {
	} else {
		m.StepsLeft = a - 1
		f = Fn1061(m, 2436)
		b = m.M
		a = m.StepsLeft
		if f == 0 {
			m.StepsLeft = a - 1
			g = Fn10058(m, e)
			b = m.M
			a = m.StepsLeft
			if g != 25542640 {
				m.StepsLeft = a - 1
				Fn1062(m, g)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(b, uint32(l0)+112)) = 0
		} else {
			m.StepsLeft = a - 1
			j = Fn9313(m, f, l1)
			b = m.M
			a = m.StepsLeft
			h = *(*int32)(unsafe.Add(b, uint32(l0)+112))
			d = *(*int32)(unsafe.Add(b, uint32(h)+744))
			if d != 0 {
				k = *(*int32)(unsafe.Add(b, uint32(d)))
				l = *(*int32)(unsafe.Add(b, uint32(k)+4))
				m.StepsLeft = a - 1
				m.T0[l].(func(*base.Module, int32))(m, d)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(b, uint32(h)+744)) = j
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
func Fn10096(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, g, h, e, d, f, i, j, k, l, o int32
	n = m.G0
	c = n - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if g != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	h = 1
	if uint32(l1) <= uint32(h) {
		goto c
	}
	e = l1
d:
	d = e
	f = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 1 {
		goto f
	}
	i = 10
	j = base.I32_div_s(d, i)
	if d == j*i {
		d = j
		f = f + 1
		goto e
	}
	k = 0
	l = e
g:
	*(*int32)(unsafe.Add(b, uint32(g)+72)) = k
	o = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	*(*int32)(unsafe.Add(b, uint32(o)+108)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn10059(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	goto b
c:
	e = h
	goto d
f:
	k = f
	l = 1
	goto g
}
func Fn10100(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, g, f, e, l, h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+728)))
	if j == 0 {
		goto b
	}
c:
	g = 0
	if g < l1 {
		goto d
	}
	f = g
e:
	if 2000000000 <= f {
		goto f
	}
	e = f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e < l {
		goto h
	}
i:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+728)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	m.StepsLeft = b - 1
	Fn10059(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+732))
	if l1 == k {
		goto a
	}
	goto c
d:
	f = l1
	goto e
f:
	e = 2000000000
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	goto i
}
func Fn10103(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, e, h, i, j int32
	_ = j
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if d != 0 {
		goto b
	}
a:
	e = 25895526
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	h = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	j = Fn8750(m, l0, d+380, 0)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+384)))
	if g&1 == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn10152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, l, h, n, o, i, p, j, d, e, q, k, r, f int32
	m.StepsLeft = b - 1
	c = Fn11024(m, l0, l1, 25895896)
	a = m.M
	b = m.StepsLeft
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < l {
		f = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		n = *(*int32)(unsafe.Add(a, uint32(h)))
		o = *(*int32)(unsafe.Add(a, uint32(n)+16))
		m.StepsLeft = b - 1
		i = m.T0[o].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		b = m.StepsLeft
		p = *(*int32)(unsafe.Add(a, uint32(c)+8))
		j = p - 1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		if j == 0 {
			d = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if d != 0 {
				e = d
			} else {
				e = c
			}
			q = *(*int32)(unsafe.Add(a, uint32(e)))
			if d != 0 {
				k = 12
			} else {
				k = 4
			}
			r = *(*int32)(unsafe.Add(a, uint32(q+k)))
			m.StepsLeft = b - 1
			m.T0[r].(func(*base.Module, int32))(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if i != 0 {
			f = i
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = 7
			f = 0
		}
	}
	m.StepsLeft = b
	return f
}
func Fn10165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, t, f, g, h, u, i, j, v, k, c, l, n, d, o int32
	var p, q, r, w int32
	_ = w
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if e&1 != 0 {
		s = 2
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(s)
		h = 0
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		f = base.I32_extend16_s(e)
		if f < 0 {
			g = t
		} else {
			g = f >> 5
		}
		h = g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if i&2 != 0 {
		j = l1 + 6
	} else {
		j = u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_extend16_s(i)
	if k < 0 {
		c = v
	} else {
		c = k >> 5
	}
	if l2 < c {
		l = l2
	} else {
		l = c
	}
	n = 0
	if n <= l2 {
		d = l
	} else {
		d = n
	}
	o = c - d
	if l3 < o {
		p = l3
	} else {
		p = o
	}
	q = 0
	if q <= l3 {
		r = p
	} else {
		r = q
	}
	m.StepsLeft = b - 1
	w = Fn8759(m, l0, 0, h, j, d, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn10172(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, f, d, i, j, k, g int32
	var e int64
	m.StepsLeft = c - 1
	b = Fn1061(m, 112)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25872580
		*(*int32)(unsafe.Add(a, uint32(b))) = 25879608
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
		e = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
		h = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(h)
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
		if l0 != b {
			f = 8
			m.StepsLeft = c - 1
			Fn9333(m, b+f, l0+f)
			a = m.M
			c = m.StepsLeft
			d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			if d != 0 {
				i = *(*int32)(unsafe.Add(a, uint32(d)))
				j = *(*int32)(unsafe.Add(a, uint32(i)+12))
				m.StepsLeft = c - 1
				k = m.T0[j].(func(*base.Module, int32) int32)(m, d)
				a = m.M
				c = m.StepsLeft
				g = k
			} else {
				g = 0
			}
			*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(b))) = 25896072
	} else {
	}
	m.StepsLeft = c
	return b
}
func Fn10240(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, i, f, j, k, l, n, o, p, q, r, g, s, h, e, t int32
	var u, v, b int32
	var w, x int64
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	j = *(*int32)(unsafe.Add(a, uint32(i-f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l-f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k != o {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != q {
		b = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(r == g) == base.B2i32(s != g) {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = c - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	c = m.StepsLeft
	if v == 0 {
		b = d
		goto a
	}
c:
	w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	b = base.B2i32(w == x)
a:
	m.StepsLeft = c
	return b
b:
	if h == 0 {
		goto c
	}
	b = d
	goto a
}
func Fn10242(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, i, f, j, k, l, n, o, p, q, r, g, s, h, e, t int32
	var u, v, w, x, b int32
	var y, z int64
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	j = *(*int32)(unsafe.Add(a, uint32(i-f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l-f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k != o {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != q {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(r == g) == base.B2i32(s != g) {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = d - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	d = m.StepsLeft
	if v == 0 {
		b = c
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if y != z {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b = base.B2i32(w == x)
a:
	m.StepsLeft = d
	return b
b:
	if h == 0 {
		goto c
	}
	b = c
	goto a
}
func Fn10250(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, i, f, j, k, l, n, o, p, q, r, g, s, h, e, t int32
	var u, v, w, x, b int32
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	j = *(*int32)(unsafe.Add(a, uint32(i-f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l-f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k != o {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != q {
		b = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(r == g) == base.B2i32(s != g) {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = c - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	c = m.StepsLeft
	if v == 0 {
		b = d
		goto a
	}
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	b = base.B2i32(w == x)
a:
	m.StepsLeft = c
	return b
b:
	if h == 0 {
		goto c
	}
	b = d
	goto a
}
func Fn10255(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, i, f, j, k, l, n, o, p, q, r, g, s, h, e, t int32
	var u, v, b int32
	var w, x float64
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	j = *(*int32)(unsafe.Add(a, uint32(i-f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l-f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k != o {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != q {
		b = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(r == g) == base.B2i32(s != g) {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = c - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	c = m.StepsLeft
	if v == 0 {
		b = d
		goto a
	}
c:
	w = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	x = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	b = base.F64_eq(w, x)
a:
	m.StepsLeft = c
	return b
b:
	if h == 0 {
		goto c
	}
	b = d
	goto a
}
func Fn10260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	b := m.M
	var g, c, h, d, i, j, e int64
	var f, k int32
	if l1 == 0 {
		goto a
	}
	g = base.I64_extend_i32_u(l1)
	if l2&1 != 0 {
		goto b
	}
	c = 1
c:
	if uint32(l2) < 2 {
		goto d
	}
	f = l2
	h = c
	d = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = d * d
	if f&2 != 0 {
		goto f
	}
	j = 1
g:
	e = j * h
	k = f & 65535
	if 3 < uint32(k) {
		f = int32(uint32(k) >> 1)
		h = e
		d = i
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = e
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 9
h:
	m.StepsLeft = a
	return
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = c
	m.StepsLeft = a
	return
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto i
b:
	c = g
	goto c
f:
	j = i
	goto g
}
func Fn10262(m *base.Module, l0 int32, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, h, i, j, d, k, l, n, o, f, p, q, r int32
	var s, t int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if d != 0 {
		goto e
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(o)+88))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+136))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if r != 1 {
		goto f
	}
a:
	s = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b
	return base.F64_floor(base.F64_div(l1, base.F64_convert_i64_s(s)))
f:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b
	return base.F64_div(l1, base.F64_convert_i64_s(t))
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+56))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto a
	}
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+56))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10316(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, e, h, f int32
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[143]))) = 25901196
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25898020
	c = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[144])))
	if c == d {
	} else {
		g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
		if g == 0 {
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
	m.StepsLeft = a - 1
	Fn10317(m, l0+68)
	b = m.M
	a = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if h == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		if f == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, f)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return l0
}
func Fn10318(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, e, h, f int32
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[143]))) = 25901196
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25898020
	c = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[144])))
	if c == d {
	} else {
		g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
		if g == 0 {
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
	m.StepsLeft = a - 1
	Fn10317(m, l0+68)
	b = m.M
	a = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if h == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		if f == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, f)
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
func Fn10414(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e, l, g, n, h, o, i, p, j, k int32
	if l0 == 0 {
	} else {
		c = l0 - 4
		f = *(*int32)(unsafe.Add(b, uint32(c)))
		if f != 0 {
			d = f << 6
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				e = l0 + d
				*(*int32)(unsafe.Add(b, uint32(e+-64))) = 25837860
				l = int32(*(*uint8)(unsafe.Add(b, uint32(e-60))))
				if l&4 == 0 {
				} else {
					g = e - 48
					n = *(*int32)(unsafe.Add(b, uint32(g)))
					h = n - 4
					o = *(*int32)(unsafe.Add(b, uint32(h)))
					i = o - 1
					*(*int32)(unsafe.Add(b, uint32(h))) = i
					if i != 0 {
					} else {
						p = *(*int32)(unsafe.Add(b, uint32(g)))
						j = p - 4
						if j == 25542640 {
						} else {
							m.StepsLeft = a - 1
							Fn1062(m, j)
							b = m.M
							a = m.StepsLeft
						}
					}
				}
				k = d + -64
				if k != 0 {
					d = k
					continue
				}
				break
				break
			}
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
	m.StepsLeft = a
	return
}
func Fn10440(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, d, k, l, e, n, o, f, p, q, g, r int32
	var h int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+4))
		m.StepsLeft = b - 1
		m.T0[j].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if d != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+4))
		m.StepsLeft = b - 1
		m.T0[l].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(e)))
		o = *(*int32)(unsafe.Add(a, uint32(n)+4))
		m.StepsLeft = b - 1
		m.T0[o].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if f != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(f)))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		m.StepsLeft = b - 1
		m.T0[q].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = l0 + 120
	h = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = h
	m.StepsLeft = b
	return
}
func Fn10457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, d, e, j, k, l, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < f {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if g == 0 {
		goto d
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e == d {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j <= 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < 2 {
		c = 1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	c = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn10454(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < h {
		goto b
	}
	goto c
	goto c
}
func Fn10497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, c, S, T, g, u, k, U, i, V, v, w, W, l, x int32
	var y, n, o, X, z, d, A, B, C, D, Y, Z, E, F, p, aa int32
	var G, e, ab, H, q, ac, r, I, ad, J, ae, f, h, K, L, af int32
	var N, ag, s, O, ah, ai, P, aj, Q, ak, R int32
	_, _ = T, af
	j = 0
	t = m.G0
	c = t + -64
	m.G0 = c
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	m.StepsLeft = b - 1
	T = Fn8749(m, c, 25901312, j, 37)
	a = m.M
	b = m.StepsLeft
	g = l0 + 92
	u = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	k = u + 352
	U = m.G0
	i = U - 16
	m.G0 = i
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < V {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if v&1 != 0 {
		goto e
	}
	w = v & 30
f:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(w)
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if l < 0 {
		goto g
	}
	x = l >> 5
h:
	if x <= 0 {
		goto b
	}
	y = l
	n = 1
	o = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if y&2 != 0 {
		goto j
	}
	z = X
k:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1+z))))
	if n != 0 {
		goto l
	}
	A = d
m:
	B = base.B2i32(d == 39)
	C = base.B2i32(n == 0)
	if B|C != 0 {
		f = B & C
		h = A
		goto a
	}
	D = 1
	if 127 < uint32(d) {
		goto n
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))))
	if Y == 0 {
		f = D
		h = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	F = base.I32_extend16_s(E)
	if F < 0 {
		goto o
	}
	p = F >> 5
p:
	if p <= 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E&2 != 0 {
		goto q
	}
	G = aa
r:
	e = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e+G))))
	if d != ab {
		goto t
	}
	if e == -2 {
		goto c
	}
	q = 1
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if r < 0 {
		goto u
	}
	I = r >> 5
v:
	if uint32(I) <= uint32(e>>(uint(q)%32)) {
		f = q
		h = 65535
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if r&2 != 0 {
		goto w
	}
	J = ad
x:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(J+e))))
	f = q
	h = ae
a:
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(h)
	K = 0
	L = 1
	m.StepsLeft = b - 1
	af = Fn8749(m, l1, i+14, K, L)
	a = m.M
	b = m.StepsLeft
	N = o + L
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if s < K {
		goto y
	}
	O = s >> 5
z:
	if N < O {
		y = s
		n = f
		o = N
		goto i
	}
	if f != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
b:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&4 == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = ai - 4
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aj - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = ak - 4
	if R == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return l1
e:
	w = 2
	goto f
g:
	x = W
	goto h
j:
	z = l0 + 98
	goto k
l:
	A = 39
	goto m
n:
	f = D
	h = d
	goto a
o:
	p = Z
	goto p
q:
	G = t + -58
	goto r
t:
	H = e + 2
	if p<<1 != H {
		e = H
		goto s
	}
	goto c
u:
	I = ac
	goto v
w:
	J = u + 358
	goto x
y:
	O = ag
	goto z
}
func Fn10499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, c, u, S, T, j, k, U, h, V, v, w, W, l, x int32
	var y, n, o, X, z, d, A, B, C, D, Y, Z, E, F, p, aa int32
	var G, e, ab, H, q, ac, r, I, ad, J, ae, f, g, K, L, af int32
	var N, ag, s, O, ah, ai, P, aj, Q, ak, R int32
	_, _ = T, af
	i = 0
	t = m.G0
	c = t + -64
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	m.StepsLeft = b - 1
	T = Fn8749(m, c, 25901312, i, 37)
	a = m.M
	b = m.StepsLeft
	j = l0 + 92
	k = u + 352
	U = m.G0
	h = U - 16
	m.G0 = h
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < V {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if v&1 != 0 {
		goto e
	}
	w = v & 30
f:
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(w)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < 0 {
		goto g
	}
	x = l >> 5
h:
	if x <= 0 {
		goto b
	}
	y = l
	n = 1
	o = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y&2 != 0 {
		goto j
	}
	z = X
k:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1+z))))
	if n != 0 {
		goto l
	}
	A = d
m:
	B = base.B2i32(d == 39)
	C = base.B2i32(n == 0)
	if B|C != 0 {
		f = B & C
		g = A
		goto a
	}
	D = 1
	if 127 < uint32(d) {
		goto n
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))))
	if Y == 0 {
		f = D
		g = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	F = base.I32_extend16_s(E)
	if F < 0 {
		goto o
	}
	p = F >> 5
p:
	if p <= 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if E&2 != 0 {
		goto q
	}
	G = aa
r:
	e = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e+G))))
	if d != ab {
		goto t
	}
	if e == -2 {
		goto c
	}
	q = 1
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if r < 0 {
		goto u
	}
	I = r >> 5
v:
	if uint32(I) <= uint32(e>>(uint(q)%32)) {
		f = q
		g = 65535
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r&2 != 0 {
		goto w
	}
	J = ad
x:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(J+e))))
	f = q
	g = ae
a:
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(g)
	K = 0
	L = 1
	m.StepsLeft = b - 1
	af = Fn8749(m, j, h+14, K, L)
	a = m.M
	b = m.StepsLeft
	N = o + L
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if s < K {
		goto y
	}
	O = s >> 5
z:
	if N < O {
		y = s
		n = f
		o = N
		goto i
	}
	if f != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
b:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&4 == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = ai - 4
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aj - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = ak - 4
	if R == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	w = 2
	goto f
g:
	x = W
	goto h
j:
	z = l1 + 6
	goto k
l:
	A = 39
	goto m
n:
	f = D
	g = d
	goto a
o:
	p = Z
	goto p
q:
	G = u + 358
	goto r
t:
	H = e + 2
	if p<<1 != H {
		e = H
		goto s
	}
	goto c
u:
	I = ac
	goto v
w:
	J = t + -58
	goto x
y:
	O = ag
	goto z
}
func Fn10537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, i, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < f {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		if g != 4 {
			*(*int32)(unsafe.Add(a, uint32(l4))) = 1
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25837912
			d = 0
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
			*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
			m.StepsLeft = c - 1
			Fn10538(m, l0, d, d, i, h, b, l3, l4)
			a = m.M
			c = m.StepsLeft
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return l2
}
func Fn10555(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, f, l, g, n, t, d, h, o, i, p, u, e, j, q int32
	var k, r int32
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25905676
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+324)))
	if s != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+348))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+8))
			l = 0
			if base.B2i32(f == l)|base.B2i32(f == 25542640) == l {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			g = *(*int32)(unsafe.Add(a, uint32(c)+4))
			n = 0
			if base.B2i32(g == n)|base.B2i32(g == 25542640) == n {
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
	m.StepsLeft = b - 1
	Fn9547(m, l0+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if t != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if d == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)+8))
			o = 0
			if base.B2i32(h == o)|base.B2i32(h == 25542640) == o {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(d)+4))
			p = 0
			if base.B2i32(i == p)|base.B2i32(i == 25542640) == p {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(e)+8))
			q = 0
			if base.B2i32(j == q)|base.B2i32(j == 25542640) == q {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			k = *(*int32)(unsafe.Add(a, uint32(e)+4))
			r = 0
			if base.B2i32(k == r)|base.B2i32(k == 25542640) == r {
				m.StepsLeft = b - 1
				Fn1062(m, k)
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
	m.StepsLeft = b
	return l0
}
func Fn10556(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, f, l, g, n, t, d, h, o, i, p, u, e, j, q int32
	var k, r int32
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25905676
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+324)))
	if s != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+348))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+8))
			l = 0
			if base.B2i32(f == l)|base.B2i32(f == 25542640) == l {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			g = *(*int32)(unsafe.Add(a, uint32(c)+4))
			n = 0
			if base.B2i32(g == n)|base.B2i32(g == 25542640) == n {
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
	m.StepsLeft = b - 1
	Fn9547(m, l0+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if t != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if d == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)+8))
			o = 0
			if base.B2i32(h == o)|base.B2i32(h == 25542640) == o {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(d)+4))
			p = 0
			if base.B2i32(i == p)|base.B2i32(i == 25542640) == p {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(e)+8))
			q = 0
			if base.B2i32(j == q)|base.B2i32(j == 25542640) == q {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			k = *(*int32)(unsafe.Add(a, uint32(e)+4))
			r = 0
			if base.B2i32(k == r)|base.B2i32(k == 25542640) == r {
				m.StepsLeft = b - 1
				Fn1062(m, k)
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
func Fn10692(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, n, f, d, o, p, q, r, g, h, i, s, t, j, k, l int32
	var u, e int32
	_ = u
	b = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < n {
		e = b
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		if f == 0 {
			e = b
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			o = *(*int32)(unsafe.Add(a, uint32(l0)+108))
			if o <= d {
				e = b
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+112)) = d + 1
				if d < 0 {
					g = b
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(f)+4))
					if p <= d {
						g = b
					} else {
						q = *(*int32)(unsafe.Add(a, uint32(f)+12))
						r = *(*int32)(unsafe.Add(a, uint32(q+d<<2)))
						g = r
					}
				}
				h = l0 + 4
				i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
				if i&1 != 0 {
					s = 2
					*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(s)
					l = 0
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					j = base.I32_extend16_s(i)
					if j < 0 {
						k = t
					} else {
						k = j >> 5
					}
					l = k
				}
				m.StepsLeft = c - 1
				u = Fn8759(m, h, 0, l, g, 0, -1)
				a = m.M
				c = m.StepsLeft
				e = h
			}
		}
	}
	m.StepsLeft = c
	return e
}
func Fn10707(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, d, a, i, f, g int32
	var e int64
	h = m.G0
	d = h - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = c - 1
	a = Fn1061(m, 88)
	b = m.M
	c = m.StepsLeft
	if a != 0 {
		i = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(i)
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = 25543456
		*(*int32)(unsafe.Add(b, uint32(a))) = 25907752
		f = 8
		m.StepsLeft = c - 1
		Fn8478(m, a+f, l0+f)
		b = m.M
		c = m.StepsLeft
		e = 0
		*(*int64)(unsafe.Add(b, uint32(a)+46)) = e
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
		*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
		g = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+60)) = uint8(g)
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 25907660
		*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
		*(*int32)(unsafe.Add(b, uint32(a)+84)) = 6432
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		m.StepsLeft = c - 1
		Fn10700(m, a, l0+4, d+12)
		b = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return a
}
func Fn10725(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, i, f, j, k, l, o, g, n, p, h int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25907912
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if base.B2i32(d == c)|base.B2i32(d == 25542640) == c {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e == 0 {
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		if 0 < i {
			f = e
			j = i
			k = c
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = *(*int32)(unsafe.Add(b, uint32(f)))
				if l != 25542640 {
					m.StepsLeft = a - 1
					Fn1062(m, l)
					b = m.M
					a = m.StepsLeft
					o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
					g = o
				} else {
					g = j
				}
				n = k + 1
				if n < g {
					f = f + 4
					j = g
					k = n
					continue
				}
				break
				break
			}
			p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			h = p
		} else {
			h = e
		}
		if h == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, h)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return l0
}
func Fn10726(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, i, f, j, k, l, o, g, n, p, h int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25907912
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if base.B2i32(d == c)|base.B2i32(d == 25542640) == c {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e == 0 {
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		if 0 < i {
			f = e
			j = i
			k = c
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = *(*int32)(unsafe.Add(b, uint32(f)))
				if l != 25542640 {
					m.StepsLeft = a - 1
					Fn1062(m, l)
					b = m.M
					a = m.StepsLeft
					o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
					g = o
				} else {
					g = j
				}
				n = k + 1
				if n < g {
					f = f + 4
					j = g
					k = n
					continue
				}
				break
				break
			}
			p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			h = p
		} else {
			h = e
		}
		if h == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, h)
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
func Fn10731(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, j, c, e, h, f, i int32
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25907948
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if base.B2i32(d == g)|base.B2i32(d == 25542640) == g {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 25543456
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if j != 2 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
		if c == 0 {
		} else {
			e = *(*int32)(unsafe.Add(b, uint32(c)+8))
			h = 0
			if base.B2i32(e == h)|base.B2i32(e == 25542640) == h {
				m.StepsLeft = a - 1
				Fn1062(m, e)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			f = *(*int32)(unsafe.Add(b, uint32(c)+4))
			i = 0
			if base.B2i32(f == i)|base.B2i32(f == 25542640) == i {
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
	m.StepsLeft = a
	return l0
}
func Fn10752(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, d, k, e, l, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25908676
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25908572
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i&4 == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		d = j - 4
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		e = k - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		if e != 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
func Fn10753(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, d, k, e, l, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25908676
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25908572
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i&4 == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		d = j - 4
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		e = k - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		if e != 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
func Fn10765(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, i, e, j, f, k, g int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25908728
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if base.B2i32(c == 25542640)|base.B2i32(c == d)|base.B2i32(c == l0+88) == d {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25908572
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h&4 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		e = i - 4
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		f = j - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			g = k - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10766(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, i, e, j, f, k, g int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25908728
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if base.B2i32(c == 25542640)|base.B2i32(c == d)|base.B2i32(c == l0+88) == d {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25908572
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h&4 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		e = i - 4
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		f = j - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			g = k - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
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
func Fn10767(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, f, b, t, p, d, u, v, w, e, l, g, h, n, q, o int32
	var i, j, r, x, k int32
	var y int64
	_ = u
	s = m.G0
	f = s - 16
	m.G0 = f
	m.StepsLeft = c - 1
	b = Fn1061(m, 344)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto c
	}
d:
	m.G0 = f + 16
	m.StepsLeft = c
	return b
c:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b))) = 25908572
	p = 4
	d = 0
	m.StepsLeft = c - 1
	u = Fn8750(m, b+p, l0+p, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = 25908728
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	y = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = f + 12
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = b + 88
	if base.B2i32(g == 25542640)|base.B2i32(g == d)|base.B2i32(g == h) == d {
		goto e
	}
f:
	if 33 <= e {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	i = h
	j = e << 3
a:
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	r = 0
	m.StepsLeft = c - 1
	Fn8607(m, i, e, 8, 5165, r, 1, l)
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x <= r {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if base.B2i32(k == 25542640)|base.B2i32(k == 0)|base.B2i32(k == h) != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
j:
	goto d
e:
	m.StepsLeft = c - 1
	Fn1062(m, g)
	a = m.M
	c = m.StepsLeft
	goto f
g:
	n = e << 3
	if n == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	o = Fn1061(m, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o != 0 {
		i = o
		j = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
	goto b
k:
	q = 25542640
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	i = q
	j = 0
	goto a
h:
	base.MemoryCopy(m, i, w, j)
	goto i
}
func Fn10797(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, c, d, t, h, i, j, k, l, n, o float64
	var e, g, f, p, q int32
	r = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	s = *(*float64)(unsafe.Add(b, uint32(l0)))
	e = l0 + 28
	g = -120
	c = r
	d = s
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = *(*int32)(unsafe.Add(b, uint32(e)))
		if f != 0 {
			t = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[146])))
			p = f >> 31
			m.StepsLeft = a - 1
			h = Fn1579(m, t, base.F64_convert_i32_u(f^p-p))
			b = m.M
			a = m.StepsLeft
			if f < 0 {
				i = base.F64_mul(c, h)
				*(*float64)(unsafe.Add(b, uint32(l0)+8)) = i
				k = i
				l = d
			} else {
				j = base.F64_mul(d, h)
				*(*float64)(unsafe.Add(b, uint32(l0))) = j
				k = c
				l = j
			}
			*(*int32)(unsafe.Add(b, uint32(e))) = 0
			n = k
			o = l
		} else {
			n = c
			o = d
		}
		q = g + 8
		if q != 0 {
			e = e + 4
			g = q
			c = n
			d = o
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn10897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, e, i, j, d, f, l, k, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		g = c + 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		return base.B2i32(g == l2)
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	i = base.B2i32(l2 == e)
	j = base.B2i32(uint32(h-58) < 4294967286) | base.B2i32(57 < uint32(h))
	if i|j != 0 {
		b = i | base.B2i32(j == 0)
	} else {
		d = 0
		f = c + 2
		if l2 == f {
			b = d
		} else {
			l = int32(*(*int8)(unsafe.Add(a, uint32(e))))
			if l != l1 {
				b = d
			} else {
				k = int32(*(*int8)(unsafe.Add(a, uint32(f))))
				if base.B2i32(57 < uint32(k))|base.B2i32(9 < uint32(k-48)) != 0 {
					b = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0))) = f
					b = d
				}
			}
		}
	}
	return b
}
func Fn10903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, j, e, h, i, d, f, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		g = c + 2
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		return base.B2i32(g == l2)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	e = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	h = base.B2i32(l2 == e)
	i = (j - 58) & 65535
	if base.B2i32(uint32(i) < 65526)|h != 0 {
		b = h | base.B2i32(65525 < uint32(i))
	} else {
		d = 0
		f = c + 4
		if l2 == f {
			b = d
		} else {
			k = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
			if k != l1 {
				b = d
			} else {
				l = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
				if 9 < uint32((l-48)&65535) {
					b = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0))) = f
					b = d
				}
			}
		}
	}
	return b
}
func Fn10927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	_, _, _, _, _, _, _ = e, h, k, o, r, u, x
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+l9, l2)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+l8, l2)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+l7, l2)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+l6, l2)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+l5, l2)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+l4, l2)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+l3, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn10929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, d, e, g, h int32
	var i, j int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3 + l6
	i = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	m.StepsLeft = c - 1
	d = Fn7685(m, l0, l1, l2, b+8, 540, b+28)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if uint32(e) <= uint32(l5) {
			j = int64(*(*uint32)(unsafe.Add(a, uint32(l3+e<<2))))
			*(*int64)(unsafe.Add(a, uint32(l4))) = j | 4294967296
		} else {
			g = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
			if g == 0 {
			} else {
				h = 0
				*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(h)
			}
		}
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return d
}
func Fn10930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, f, g int32
	var h, e, i int64
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if g == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		i = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == i {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn10932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, d, e, k, f, g, l, n, o int32
	var p int64
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(i-8)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(p)
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 0 {
		f = e
	} else {
		f = 8637704
	}
	g = 16
	m.StepsLeft = c - 1
	l = Fn7472(m, l0, b+d, f, l2, e-g)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	m.G0 = b + g
	m.StepsLeft = c
	return l
}
func Fn11003(m *base.Module, l0 int32, l1 int32) {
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
func Fn11004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, f, g, c, d, h, o, i, e, p, j, k int32
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	switch l {
	case 0:
		c = 8637602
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
	m.StepsLeft = a - 1
	d = Fn1018(m, c)
	b = m.M
	a = m.StepsLeft
	h = 32
	o = base.I32_div_s(d-h, h)
	if d <= 0 {
		goto d
	}
	i = 0
	e = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	j = p + i*37
	k = e + o + 1
	if uint32(k) < uint32(d+c) {
		i = j
		e = k
		goto e
	}
	m.StepsLeft = a
	return j - l1
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	f = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if f != 0 {
		goto f
	}
	g = 8637602
g:
	c = g
	goto a
b:
	c = l0 + 31
	goto a
f:
	g = f
	goto g
d:
	m.StepsLeft = a
	return l2
}
func Fn11009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, A, r, B, f, s, C, h, i, D, d, j, t, k, u int32
	var E, F, v, G, g, w, H, l, n, I, e, o, x, p, y, J int32
	var z, K int32
	m.StepsLeft = b - 1
	c = Fn1061(m, 240)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		q = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25543456
		*(*int32)(unsafe.Add(a, uint32(c)+136)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+128)) = 0
		A = 2
		*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(c))) = 25857564
		r = c + 160
		B = m.G0
		f = B - 32
		m.G0 = f
		s = *(*int32)(unsafe.Add(a, _consts[121]))
		if s == 0 {
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
			m.StepsLeft = b - 1
			C = Fn8475(m, f+28)
			a = m.M
			b = m.StepsLeft
			h = C
		} else {
			h = s
		}
		if r == h {
		} else {
			i = c + 164
			D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
			if D != 2 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(r)+28))
				if d == 0 {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(d)+8))
					t = 0
					if base.B2i32(j == t)|base.B2i32(j == 25542640) == t {
						m.StepsLeft = b - 1
						Fn1062(m, j)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					k = *(*int32)(unsafe.Add(a, uint32(d)+4))
					u = 0
					if base.B2i32(k == u)|base.B2i32(k == 25542640) == u {
						m.StepsLeft = b - 1
						Fn1062(m, k)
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
			E = 0
			*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(E)
			m.StepsLeft = b - 1
			Fn8478(m, i, h+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = f + 32
		F = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(F)
		*(*int32)(unsafe.Add(a, uint32(c)+196)) = 25543456
		v = c + 196
		G = m.G0
		g = G - 32
		m.G0 = g
		w = *(*int32)(unsafe.Add(a, _consts[121]))
		if w == 0 {
			*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
			m.StepsLeft = b - 1
			H = Fn8475(m, g+28)
			a = m.M
			b = m.StepsLeft
			l = H
		} else {
			l = w
		}
		if v == l {
		} else {
			n = c + 200
			I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
			if I != 2 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(v)+28))
				if e == 0 {
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(e)+8))
					x = 0
					if base.B2i32(o == x)|base.B2i32(o == 25542640) == x {
						m.StepsLeft = b - 1
						Fn1062(m, o)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					p = *(*int32)(unsafe.Add(a, uint32(e)+4))
					y = 0
					if base.B2i32(p == y)|base.B2i32(p == 25542640) == y {
						m.StepsLeft = b - 1
						Fn1062(m, p)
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
			J = 0
			*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(J)
			m.StepsLeft = b - 1
			Fn8478(m, n, l+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = g + 32
		m.StepsLeft = b - 1
		z = Fn8960(m, c, l0)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(z))) = l1
		K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
		*(*uint8)(unsafe.Add(a, uint32(z)+232)) = uint8(K)
	} else {
	}
	m.StepsLeft = b
	return c
}
func Fn11011(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, z, r, A, f, s, B, h, i, C, d, j, t, k, u int32
	var D, E, v, F, g, w, G, l, n, H, e, o, x, p, y, I int32
	var J int32
	m.StepsLeft = b - 1
	c = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		q = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25543456
		*(*int32)(unsafe.Add(a, uint32(c)+136)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+128)) = 0
		z = 2
		*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(z)
		*(*int32)(unsafe.Add(a, uint32(c))) = 25857564
		r = c + 160
		A = m.G0
		f = A - 32
		m.G0 = f
		s = *(*int32)(unsafe.Add(a, _consts[121]))
		if s == 0 {
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
			m.StepsLeft = b - 1
			B = Fn8475(m, f+28)
			a = m.M
			b = m.StepsLeft
			h = B
		} else {
			h = s
		}
		if r == h {
		} else {
			i = c + 164
			C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
			if C != 2 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(r)+28))
				if d == 0 {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(d)+8))
					t = 0
					if base.B2i32(j == t)|base.B2i32(j == 25542640) == t {
						m.StepsLeft = b - 1
						Fn1062(m, j)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					k = *(*int32)(unsafe.Add(a, uint32(d)+4))
					u = 0
					if base.B2i32(k == u)|base.B2i32(k == 25542640) == u {
						m.StepsLeft = b - 1
						Fn1062(m, k)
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
			D = 0
			*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(D)
			m.StepsLeft = b - 1
			Fn8478(m, i, h+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = f + 32
		E = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(c)+196)) = 25543456
		v = c + 196
		F = m.G0
		g = F - 32
		m.G0 = g
		w = *(*int32)(unsafe.Add(a, _consts[121]))
		if w == 0 {
			*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
			m.StepsLeft = b - 1
			G = Fn8475(m, g+28)
			a = m.M
			b = m.StepsLeft
			l = G
		} else {
			l = w
		}
		if v == l {
		} else {
			n = c + 200
			H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
			if H != 2 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(v)+28))
				if e == 0 {
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(e)+8))
					x = 0
					if base.B2i32(o == x)|base.B2i32(o == 25542640) == x {
						m.StepsLeft = b - 1
						Fn1062(m, o)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					p = *(*int32)(unsafe.Add(a, uint32(e)+4))
					y = 0
					if base.B2i32(p == y)|base.B2i32(p == 25542640) == y {
						m.StepsLeft = b - 1
						Fn1062(m, p)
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
			I = 0
			*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(I)
			m.StepsLeft = b - 1
			Fn8478(m, n, l+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = g + 32
		m.StepsLeft = b - 1
		J = Fn8960(m, c, l0)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(J))) = l1
	} else {
	}
	m.StepsLeft = b
	return c
}
func Fn11025(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, j, c, e, k, l, f, n, g, o, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+4))
		m.StepsLeft = b - 1
		m.T0[j].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25857144
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e = 0
	if base.B2i32(c == 25542640)|base.B2i32(c == e)|base.B2i32(c == l0+68) == e {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k&4 == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		f = l - 4
		n = *(*int32)(unsafe.Add(a, uint32(f)))
		g = n - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			h = o - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn11028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, f, g, c, d, h, o, i, e, p, j, k int32
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	switch l {
	case 0:
		c = 8637602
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
	m.StepsLeft = a - 1
	d = Fn1018(m, c)
	b = m.M
	a = m.StepsLeft
	h = 32
	o = base.I32_div_s(d-h, h)
	if d <= 0 {
		goto d
	}
	i = 0
	e = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	j = p + i*37
	k = e + o + 1
	if uint32(k) < uint32(d+c) {
		i = j
		e = k
		goto e
	}
	m.StepsLeft = a
	return j + l1
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	f = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if f != 0 {
		goto f
	}
	g = 8637602
g:
	c = g
	goto a
b:
	c = l0 + 31
	goto a
f:
	g = f
	goto g
d:
	m.StepsLeft = a
	return l1
}
func Fn11049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, s, d, t, u, v, w, x, i, y, b, z, j, A, B, C int32
	var k, D, E, F, G, H, g, l, e, n, h, I, J, K, L int32
	var o, p, q, r int64
	_ = x
	f = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	v = *(*int32)(unsafe.Add(a, uint32(u+l1<<2)+2144))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = 8637760
	i = 12
	y = m.G0
	b = y - 32
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	j = *(*int32)(unsafe.Add(a, _consts[106]))
	if j == f {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = c - 1
	H = Fn5881(m, l0, 25515568, E, j, G, F)
	a = m.M
	c = m.StepsLeft
	g = H
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g != 0 {
		goto a
	}
	h = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	m.G0 = b + 32
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	m.G0 = d + 16
	m.StepsLeft = c
	return h
a:
	l = 0
	m.StepsLeft = c - 1
	e = Fn3237(m, l0, f, 1, b+20)
	a = m.M
	c = m.StepsLeft
	if e == l {
		h = l
		goto b
	}
	o = base.I64_extend_i32_u(256 | l2<<16)
	*(*int64)(unsafe.Add(a, uint32(e+16))) = o | -541165879296
	if base.B2i32(o&96 == 0) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(l3)
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, b+24)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(d+i)))
	if n != 0 {
		goto g
	}
h:
	h = e
	goto b
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = *(*int32)(unsafe.Add(a, uint32(C+904)))
	if k == 0 {
		m.StepsLeft = c - 1
		D = Fn6768(m, l0, 0)
		a = m.M
		c = m.StepsLeft
		g = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	goto a
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e+32))) = p
	q = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if q == p {
		goto i
	}
	r = q | -498216206336
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, b+24)
	a = m.M
	c = m.StepsLeft
	goto f
i:
	r = -532575944704
	goto j
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n) | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, e, 3, b+24)
	a = m.M
	c = m.StepsLeft
	goto h
}
func Fn11050(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var l, F, b, G, n, H, I, J, K, o, p, h, L, d, j, q int32
	var r, N, c, s, e, f, t, u, v, O, P, w, k, Q, R, S int32
	var x, y, z, A, T, B, U, V, W, i, X, Y, Z, C, D, E int32
	var aa, ab int32
	l = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + n
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(G)+72))
	J = *(*int32)(unsafe.Add(a, uint32(I+56)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	o = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	p = 16
	h = b + p
	L = m.G0
	d = L - p
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if q == o {
		goto f
	}
	c = q
g:
	switch c {
	case 0, 9, 10, 11:
		goto h
	case 1:
		goto i
	case 2, 3, 4:
		e = 0
		f = c
		goto a
	case 5, 6, 7:
		goto j
	default:
	case 13, 14, 15:
		goto k
	case 17, 18, 19:
		goto l
	case 21, 22, 23:
		goto m
	case 25, 26, 27:
		s = c
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	m.G0 = b + 32
	m.StepsLeft = g
	return E
a:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == t {
		k = t
		goto d
	}
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if O == v {
		k = v
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if P&128 != 0 {
		goto o
	}
	w = 1
p:
	k = w
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	R = *(*int32)(unsafe.Add(a, uint32(b+n)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = g - 1
	x = Fn5881(m, l0, l1, Q, R, e, S)
	a = m.M
	g = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	if x != 0 {
		goto q
	}
	C = z
	D = y
	E = l
r:
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	m.G0 = d + 16
	goto n
j:
	e = 2
	f = c
	goto a
c:
	e = 16
	f = s
	goto a
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if 16 < uint32(r) {
		s = 25
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[147]))))
	c = N
	goto g
m:
	e = 12
	f = c
	goto a
l:
	e = 8
	f = c
	goto a
i:
	e = 7
	f = c
	goto a
k:
	e = 6
	f = c
	goto a
h:
	e = 4
	f = c
	goto a
o:
	w = 2
	goto p
q:
	A = 1
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T != 0 {
		i = A
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if U == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if V&16 == 0 {
		i = A
		goto b
	}
e:
	if j == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = W & 1
b:
	m.StepsLeft = g - 1
	X = Fn1633(m, l0, (f+k)&255, i, d+12, j)
	a = m.M
	g = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = Z
	D = Y
	E = X
	goto r
s:
	i = 0
	goto b
}
func Fn11055(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, s, d, t, u, v, w, x, i, y, b, z, j, A, B, C int32
	var k, D, E, F, G, H, h, l, e, n, f, I, J, K, L int32
	var o, p, q, r int64
	_ = x
	g = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	v = *(*int32)(unsafe.Add(a, uint32(u+l1<<2)+2144))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = 8637760
	i = 12
	y = m.G0
	b = y - 32
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	j = *(*int32)(unsafe.Add(a, _consts[106]))
	if j == g {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = c - 1
	H = Fn5881(m, l0, 25515568, E, j, G, F)
	a = m.M
	c = m.StepsLeft
	h = H
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h != 0 {
		goto a
	}
	f = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	m.G0 = b + 32
	if f != 0 {
		goto e
	}
f:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	m.G0 = d + 16
	m.StepsLeft = c
	return f
a:
	l = 0
	m.StepsLeft = c - 1
	e = Fn3237(m, l0, g, 1, b+20)
	a = m.M
	c = m.StepsLeft
	if e == l {
		f = l
		goto b
	}
	o = base.I64_extend_i32_u(256 | l3<<16)
	*(*int64)(unsafe.Add(a, uint32(e+16))) = o | -541165879296
	if base.B2i32(o&96 == 0) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(l4)
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, b+24)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(d+i)))
	if n != 0 {
		goto i
	}
j:
	f = e
	goto b
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	k = *(*int32)(unsafe.Add(a, uint32(C+904)))
	if k == 0 {
		m.StepsLeft = c - 1
		D = Fn6768(m, l0, 0)
		a = m.M
		c = m.StepsLeft
		h = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	goto a
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e+32))) = p
	q = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if q == p {
		goto k
	}
	r = q | -498216206336
l:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, b+24)
	a = m.M
	c = m.StepsLeft
	goto h
k:
	r = -532575944704
	goto l
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n) | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, e, 3, b+24)
	a = m.M
	c = m.StepsLeft
	goto j
e:
	*(*int64)(unsafe.Add(a, uint32(f+32))) = l2
	goto f
}
func Fn11056(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var n, F, b, G, o, H, I, J, K, p, q, h, L, d, k, r int32
	var s, N, c, t, e, f, u, v, w, O, P, x, l, Q, R, S int32
	var y, z, A, B, T, C, U, V, W, i, X, Y, Z, D, E, j int32
	var aa, ab int32
	n = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	o = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + o
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(G)+72))
	J = *(*int32)(unsafe.Add(a, uint32(I+56)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	p = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	q = 16
	h = b + q
	L = m.G0
	d = L - q
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if r == p {
		goto f
	}
	c = r
g:
	switch c {
	case 0, 9, 10, 11:
		goto h
	case 1:
		goto i
	case 2, 3, 4:
		e = 0
		f = c
		goto a
	case 5, 6, 7:
		goto j
	default:
	case 13, 14, 15:
		goto k
	case 17, 18, 19:
		goto l
	case 21, 22, 23:
		goto m
	case 25, 26, 27:
		t = c
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if j != 0 {
		goto o
	}
p:
	m.G0 = b + 32
	m.StepsLeft = g
	return j
a:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == u {
		l = u
		goto d
	}
	w = 0
	O = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if O == w {
		l = w
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	if P&128 != 0 {
		goto q
	}
	x = 1
r:
	l = x
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	R = *(*int32)(unsafe.Add(a, uint32(b+o)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = g - 1
	y = Fn5881(m, l0, l2, Q, R, e, S)
	a = m.M
	g = m.StepsLeft
	z = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	if y != 0 {
		goto s
	}
	D = A
	E = z
	j = n
t:
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	m.G0 = d + 16
	goto n
j:
	e = 2
	f = c
	goto a
c:
	e = 16
	f = t
	goto a
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2+5))))
	if 16 < uint32(s) {
		t = 25
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[147]))))
	c = N
	goto g
m:
	e = 12
	f = c
	goto a
l:
	e = 8
	f = c
	goto a
i:
	e = 7
	f = c
	goto a
k:
	e = 6
	f = c
	goto a
h:
	e = 4
	f = c
	goto a
q:
	x = 2
	goto r
s:
	B = 1
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T != 0 {
		i = B
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if U == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	if V&16 == 0 {
		i = B
		goto b
	}
e:
	if k == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = W & 1
b:
	m.StepsLeft = g - 1
	X = Fn1633(m, l0, (f+l)&255, i, d+12, k)
	a = m.M
	g = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = Z
	E = Y
	j = X
	goto t
u:
	i = 0
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(j+16))) = l1
	goto p
}
func Fn11064(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var l, D, b, E, F, G, H, I, n, h, J, d, j, o, p, K int32
	var c, q, e, f, r, s, t, L, N, u, k, O, P, Q, v, w int32
	var x, y, R, z, S, T, U, i, V, W, X, A, B, C, Y, Z int32
	l = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	G = *(*int32)(unsafe.Add(a, uint32(F)+72))
	H = *(*int32)(unsafe.Add(a, uint32(G+56)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	n = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	h = b + 4
	J = m.G0
	d = J - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if o == n {
		goto f
	}
	c = o
g:
	switch c {
	case 0, 9, 10, 11:
		goto h
	case 1:
		goto i
	case 2, 3, 4:
		e = 0
		f = c
		goto a
	case 5, 6, 7:
		goto j
	default:
	case 13, 14, 15:
		goto k
	case 17, 18, 19:
		goto l
	case 21, 22, 23:
		goto m
	case 25, 26, 27:
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	m.G0 = b + 32
	m.StepsLeft = g
	return C
a:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == r {
		k = r
		goto d
	}
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if L == t {
		k = t
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if N&128 != 0 {
		goto o
	}
	u = 1
p:
	k = u
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = g - 1
	v = Fn5881(m, l0, l1, O, P, e, Q)
	a = m.M
	g = m.StepsLeft
	w = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	if v != 0 {
		goto q
	}
	A = x
	B = w
	C = l
r:
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	m.G0 = d + 16
	goto n
j:
	e = 2
	f = c
	goto a
c:
	e = 16
	f = q
	goto a
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if 16 < uint32(p) {
		q = 25
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[147]))))
	c = K
	goto g
m:
	e = 12
	f = c
	goto a
l:
	e = 8
	f = c
	goto a
i:
	e = 7
	f = c
	goto a
k:
	e = 6
	f = c
	goto a
h:
	e = 4
	f = c
	goto a
o:
	u = 2
	goto p
q:
	y = 1
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R != 0 {
		i = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if S == 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if T&16 == 0 {
		i = y
		goto b
	}
e:
	if j == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = U & 1
b:
	m.StepsLeft = g - 1
	V = Fn1633(m, l0, (f+k)&255, i, d+12, j)
	a = m.M
	g = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = X
	B = W
	C = V
	goto r
s:
	i = 0
	goto b
}
func Fn11074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, W, X, i, r, Y, j, s, t, Z, u, c, v, w, k, x int32
	var y, aa, f, z, ab, l, A, B, C, n, D, E, ac, g, F, ad int32
	var o, G, H, I, J, d, p, K, L, N, e, ae, af, O, h, P int32
	var Q, ag, R, q, S, T, U int32
	var ah int64
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(V))) = W
	X = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if X != 0 {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	if u != l0+164 {
		goto e
	}
f:
	c = l0 + 16
	v = 0
	w = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if w != 0 {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(b, uint32(c)+84))
	if B != 0 {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(b, uint32(c)+80))
	if H != l0+108 {
		goto k
	}
l:
	I = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if I != l0+72 {
		goto m
	}
n:
	J = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if J == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(J)+112))
	p = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[108])))
	if p == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[109])))
	L = p << 3
	N = L
	e = K
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(e)))
	if ae != 669 {
		goto b
	}
	af = *(*int32)(unsafe.Add(b, uint32(e+4)))
	if af != l0+44 {
		goto b
	}
	O = e + 8
	if uint32(O) < uint32(K+L) {
		goto p
	}
	q = p
q:
	if q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[108]))) = q - 1
s:
	m.StepsLeft = a
	return l0
c:
	i = 4
	r = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	j = *(*int32)(unsafe.Add(b, uint32(Y+i)))
	s = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if s != j+24 {
		goto u
	}
v:
	m.StepsLeft = a - 1
	Fn1062(m, j)
	b = m.M
	a = m.StepsLeft
	t = r + 1
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if uint32(t) < uint32(Z) {
		i = i + 8
		r = t
		goto t
	}
	goto d
u:
	m.StepsLeft = a - 1
	Fn1062(m, s)
	b = m.M
	a = m.StepsLeft
	goto v
e:
	m.StepsLeft = a - 1
	Fn1062(m, u)
	b = m.M
	a = m.StepsLeft
	goto f
g:
	k = v
	x = w
	y = v
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+44))
	f = *(*int32)(unsafe.Add(b, uint32(aa+k)))
	if f != 0 {
		goto x
	}
	l = x
y:
	A = y + 1
	if uint32(A) < uint32(l) {
		k = k + 4
		x = l
		y = A
		goto w
	}
	goto h
x:
	z = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if z != f+24 {
		goto z
	}
A:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	ab = *(*int32)(unsafe.Add(b, uint32(c)+48))
	l = ab
	goto y
z:
	m.StepsLeft = a - 1
	Fn1062(m, z)
	b = m.M
	a = m.StepsLeft
	goto A
i:
	C = 0
	n = C
	D = B
	E = C
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+80))
	g = *(*int32)(unsafe.Add(b, uint32(ac+n)))
	if g != 0 {
		goto C
	}
	o = D
D:
	G = E + 1
	if uint32(G) < uint32(o) {
		n = n + 4
		D = o
		E = G
		goto B
	}
	goto j
C:
	F = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if F != g+24 {
		goto E
	}
F:
	m.StepsLeft = a - 1
	Fn1062(m, g)
	b = m.M
	a = m.StepsLeft
	ad = *(*int32)(unsafe.Add(b, uint32(c)+84))
	o = ad
	goto D
E:
	m.StepsLeft = a - 1
	Fn1062(m, F)
	b = m.M
	a = m.StepsLeft
	goto F
k:
	m.StepsLeft = a - 1
	Fn1062(m, H)
	b = m.M
	a = m.StepsLeft
	goto l
m:
	m.StepsLeft = a - 1
	Fn1062(m, I)
	b = m.M
	a = m.StepsLeft
	goto n
r:
	U = 0
	m.StepsLeft = a - 1
	Fn10874(m, U, U)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto s
b:
	S = 8
	T = N - S
	if T != 0 {
		N = T
		e = e + S
		goto o
	}
	goto a
p:
	h = O
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 8
	ah = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(h-P))) = ah
	Q = h + P
	ag = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[109])))
	R = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[108])))
	if uint32(Q) < uint32(ag+R<<3) {
		h = Q
		goto G
	}
	q = R
	goto q
}
func Fn11075(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, W, X, i, r, Y, j, s, t, Z, u, c, v, w, k, x int32
	var y, aa, f, z, ab, l, A, B, C, n, D, E, ac, g, F, ad int32
	var o, G, H, I, J, d, p, K, L, N, e, ae, af, O, h, P int32
	var Q, ag, R, q, S, T, U int32
	var ah int64
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(V))) = W
	X = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if X != 0 {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	if u != l0+164 {
		goto e
	}
f:
	c = l0 + 16
	v = 0
	w = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if w != 0 {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(b, uint32(c)+84))
	if B != 0 {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(b, uint32(c)+80))
	if H != l0+108 {
		goto k
	}
l:
	I = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if I != l0+72 {
		goto m
	}
n:
	J = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if J == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(J)+112))
	p = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[108])))
	if p == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[109])))
	L = p << 3
	N = L
	e = K
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(e)))
	if ae != 669 {
		goto b
	}
	af = *(*int32)(unsafe.Add(b, uint32(e+4)))
	if af != l0+44 {
		goto b
	}
	O = e + 8
	if uint32(O) < uint32(K+L) {
		goto p
	}
	q = p
q:
	if q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[108]))) = q - 1
s:
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	i = 4
	r = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	j = *(*int32)(unsafe.Add(b, uint32(Y+i)))
	s = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if s != j+24 {
		goto u
	}
v:
	m.StepsLeft = a - 1
	Fn1062(m, j)
	b = m.M
	a = m.StepsLeft
	t = r + 1
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if uint32(t) < uint32(Z) {
		i = i + 8
		r = t
		goto t
	}
	goto d
u:
	m.StepsLeft = a - 1
	Fn1062(m, s)
	b = m.M
	a = m.StepsLeft
	goto v
e:
	m.StepsLeft = a - 1
	Fn1062(m, u)
	b = m.M
	a = m.StepsLeft
	goto f
g:
	k = v
	x = w
	y = v
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+44))
	f = *(*int32)(unsafe.Add(b, uint32(aa+k)))
	if f != 0 {
		goto x
	}
	l = x
y:
	A = y + 1
	if uint32(A) < uint32(l) {
		k = k + 4
		x = l
		y = A
		goto w
	}
	goto h
x:
	z = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if z != f+24 {
		goto z
	}
A:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	ab = *(*int32)(unsafe.Add(b, uint32(c)+48))
	l = ab
	goto y
z:
	m.StepsLeft = a - 1
	Fn1062(m, z)
	b = m.M
	a = m.StepsLeft
	goto A
i:
	C = 0
	n = C
	D = B
	E = C
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+80))
	g = *(*int32)(unsafe.Add(b, uint32(ac+n)))
	if g != 0 {
		goto C
	}
	o = D
D:
	G = E + 1
	if uint32(G) < uint32(o) {
		n = n + 4
		D = o
		E = G
		goto B
	}
	goto j
C:
	F = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if F != g+24 {
		goto E
	}
F:
	m.StepsLeft = a - 1
	Fn1062(m, g)
	b = m.M
	a = m.StepsLeft
	ad = *(*int32)(unsafe.Add(b, uint32(c)+84))
	o = ad
	goto D
E:
	m.StepsLeft = a - 1
	Fn1062(m, F)
	b = m.M
	a = m.StepsLeft
	goto F
k:
	m.StepsLeft = a - 1
	Fn1062(m, H)
	b = m.M
	a = m.StepsLeft
	goto l
m:
	m.StepsLeft = a - 1
	Fn1062(m, I)
	b = m.M
	a = m.StepsLeft
	goto n
r:
	U = 0
	m.StepsLeft = a - 1
	Fn10874(m, U, U)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto s
b:
	S = 8
	T = N - S
	if T != 0 {
		N = T
		e = e + S
		goto o
	}
	goto a
p:
	h = O
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 8
	ah = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(h-P))) = ah
	Q = h + P
	ag = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[109])))
	R = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[108])))
	if uint32(Q) < uint32(ag+R<<3) {
		h = Q
		goto G
	}
	q = R
	goto q
}
func Fn11084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, e, i, d, j, k int32
	var l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	e = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	d = Fn1586(m, l0, b+e, l2)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		*(*int64)(unsafe.Add(a, uint32(i-16))) = base.I64_extend_i32_u(d) | -498216206336
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return base.B2i32(d != 0)
}
func Fn11086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, e, i, d, j, k int32
	var l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(g-8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	e = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	d = Fn1634(m, l0, b+e, l2)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		*(*int64)(unsafe.Add(a, uint32(i-16))) = base.I64_extend_i32_u(d) | -498216206336
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return base.B2i32(d != 0)
}
func Fn11089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, e, b, f, g, j, k, l, n, h int32
	var d int64
	i = m.G0
	e = 16
	b = i - e
	m.G0 = b
	if l1 != 0 {
		f = l2 + e
	} else {
		f = 8637704
	}
	d = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
	if d&-4294967296 == -498216206336 {
		*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(d)
		g = 12
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + g
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		m.StepsLeft = c - 1
		k = Fn6844(m, l0, b+g, l3)
		a = m.M
		c = m.StepsLeft
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		h = k
	} else {
		h = 1
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return h
}
func Fn11102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, A, s, B, f, t, C, h, i, D, d, j, u, k, v int32
	var E, F, w, G, g, x, H, l, n, I, e, o, y, p, z, J int32
	var q, K int32
	m.StepsLeft = b - 1
	c = Fn1061(m, 240)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		r = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25543456
		*(*int32)(unsafe.Add(a, uint32(c)+136)) = r
		*(*int64)(unsafe.Add(a, uint32(c)+128)) = 0
		A = 2
		*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(c))) = 25857564
		s = c + 160
		B = m.G0
		f = B - 32
		m.G0 = f
		t = *(*int32)(unsafe.Add(a, _consts[121]))
		if t == 0 {
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
			m.StepsLeft = b - 1
			C = Fn8475(m, f+28)
			a = m.M
			b = m.StepsLeft
			h = C
		} else {
			h = t
		}
		if s == h {
		} else {
			i = c + 164
			D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
			if D != 2 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(s)+28))
				if d == 0 {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(d)+8))
					u = 0
					if base.B2i32(j == u)|base.B2i32(j == 25542640) == u {
						m.StepsLeft = b - 1
						Fn1062(m, j)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					k = *(*int32)(unsafe.Add(a, uint32(d)+4))
					v = 0
					if base.B2i32(k == v)|base.B2i32(k == 25542640) == v {
						m.StepsLeft = b - 1
						Fn1062(m, k)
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
			E = 0
			*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(E)
			m.StepsLeft = b - 1
			Fn8478(m, i, h+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = f + 32
		F = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(F)
		*(*int32)(unsafe.Add(a, uint32(c)+196)) = 25543456
		w = c + 196
		G = m.G0
		g = G - 32
		m.G0 = g
		x = *(*int32)(unsafe.Add(a, _consts[121]))
		if x == 0 {
			*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
			m.StepsLeft = b - 1
			H = Fn8475(m, g+28)
			a = m.M
			b = m.StepsLeft
			l = H
		} else {
			l = x
		}
		if w == l {
		} else {
			n = c + 200
			I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
			if I != 2 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(w)+28))
				if e == 0 {
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(e)+8))
					y = 0
					if base.B2i32(o == y)|base.B2i32(o == 25542640) == y {
						m.StepsLeft = b - 1
						Fn1062(m, o)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					p = *(*int32)(unsafe.Add(a, uint32(e)+4))
					z = 0
					if base.B2i32(p == z)|base.B2i32(p == 25542640) == z {
						m.StepsLeft = b - 1
						Fn1062(m, p)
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
			J = 0
			*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(J)
			m.StepsLeft = b - 1
			Fn8478(m, n, l+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = g + 32
		m.StepsLeft = b - 1
		q = Fn8960(m, c, l0)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(q)+232)) = 0
		*(*int32)(unsafe.Add(a, uint32(q))) = l1
		K = *(*int32)(unsafe.Add(a, uint32(l0)+236))
		*(*int32)(unsafe.Add(a, uint32(q)+236)) = K
	} else {
	}
	m.StepsLeft = b
	return c
}
func Fn11114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, b, d, h, i, j, k, l, n, e, o int32
	f = l3
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = b + 20
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = c - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, b+8)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+8))
		m.StepsLeft = c - 1
		n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		c = m.StepsLeft
		m.StepsLeft = c - 1
		Fn6544(m, n, d, 0, l1, b+16)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if e != 0 {
		m.StepsLeft = c - 1
		Fn1062(m, e)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if 3 <= uint32(o) {
		*(*int32)(unsafe.Add(a, _consts[42])) = 8622428
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = b + 48
		m.StepsLeft = c
		return
	}
}
func Fn11141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, c, f, I, g, J, h, K, j, L, k, x, l, q, y int32
	var z, n, r, N, s, o, t, u, i, v, A, O, P, w, B, C int32
	var D, E, Q, R, F, G, H, S, p, T int32
	_ = N
	e = l0 - l3
	d = *(*int32)(unsafe.Add(a, uint32(e)+532))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d) < uint32(c) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10874(m, d, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = l0 - l2
	A = *(*int32)(unsafe.Add(a, uint32(v)+96))
	if uint32(i) < uint32(A) {
		goto d
	}
	S = m.G0
	p = S - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	m.StepsLeft = b - 1
	T = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = T
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn10874(m, n, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn10874(m, j, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	Fn10874(m, h, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn10874(m, g, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f+d<<2)))
	if uint32(I) <= uint32(l1) {
		goto i
	}
	k = 0
j:
	x = c - 2
	if uint32(x) <= uint32(k) {
		goto k
	}
	l = k
	q = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = int32(uint32(q-l)>>(uint(y)%32)) + l
	n = z + y
	if uint32(c) <= uint32(n) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+n<<2)))
	N = base.B2i32(uint32(l1) < uint32(r))
	if uint32(l1) < uint32(r) {
		goto m
	}
	s = q
n:
	if uint32(l1) < uint32(r) {
		goto o
	}
	o = n
p:
	if uint32(o) < uint32(s) {
		l = o
		q = s
		goto l
	}
	t = o
q:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = t
	u = t
b:
	i = u
	goto a
i:
	g = d + 1
	if uint32(c) <= uint32(g) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(f+g<<2)))
	if uint32(l1) < uint32(J) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = g
	h = d + 2
	if uint32(c) <= uint32(h) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(f+h<<2)))
	if uint32(l1) < uint32(K) {
		u = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = h
	j = d + 3
	if uint32(c) <= uint32(j) {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+j<<2)))
	if uint32(l1) < uint32(L) {
		u = h
		goto b
	}
	k = j
	goto j
r:
	i = d
	goto a
k:
	t = k
	goto q
m:
	s = z
	goto n
o:
	o = l
	goto p
d:
	O = *(*int32)(unsafe.Add(a, uint32(v)+92))
	P = *(*int32)(unsafe.Add(a, uint32(O+i<<2)))
	w = l1 - P
	if i != 0 {
		goto s
	}
	if 3221225472 <= uint32(w-1073741823) {
		goto t
	}
	H = 1073741823
u:
	m.StepsLeft = b
	return H
s:
	B = 1073741823
	C = w + 1
	if uint32(B) <= uint32(C) {
		goto v
	}
	D = C
w:
	m.StepsLeft = b
	return D
v:
	D = B
	goto w
t:
	E = 1073741823
	Q = *(*int32)(unsafe.Add(a, uint32(v)+28))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	F = R + w
	if uint32(E) <= uint32(F) {
		goto x
	}
	G = F
y:
	H = G
	goto u
x:
	G = E
	goto y
}
func Fn11152(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, C, f, j, D, o, b, p, c, E, k, g, l, h, e, q int32
	var r, s, t, u, i, v, F, n, w, x, y, G, H, z, A, I int32
	var J, K int32
	var L int64
	B = l1
	C = l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = f + 4
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(D-o) < uint32(j) {
		goto c
	}
	z = f
	A = o
d:
	*(*uint8)(unsafe.Add(a, uint32(A+z))) = uint8(C)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(I+J+2))) = uint16(B)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = K + 4
	m.StepsLeft = d
	return
c:
	b = l0 + 32
	p = 1024
	if uint32(j) < uint32(p) {
		c = p
		goto b
	}
	if uint32(j) <= 1048576 {
		c = int32(1) << (uint(0-base.I32_clz(f+3)) % 32)
		goto b
	}
	c = (f + 1048579) & -1048576
b:
	E = m.G0
	k = E - 32
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = g - l
	if uint32(h) < uint32(c) {
		goto e
	}
	if uint32(h) <= uint32(c) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + l
a:
	m.G0 = k + 32
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = G
	A = H
	goto d
f:
	m.StepsLeft = d - 1
	Fn160(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = c - h
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) <= uint32(q-g) {
		goto g
	}
	if c < 0 {
		goto f
	}
	r = q - l
	s = r << 1
	if uint32(c) < uint32(s) {
		goto h
	}
	t = c
i:
	if 1073741823 <= uint32(r) {
		goto j
	}
	u = t
k:
	m.StepsLeft = d - 1
	i = Fn3894(m, k+12, u, h, l0+48)
	a = m.M
	d = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v + e
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = F + (n - w)
	y = w - n
	if y != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	L = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	goto a
g:
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g + e
	goto a
p:
	base.MemoryFill(m, g, int32(0), e)
	goto q
h:
	t = s
	goto i
j:
	u = 2147483647
	goto k
l:
	base.MemoryFill(m, v, int32(0), e)
	goto m
n:
	base.MemoryCopy(m, x, n, y)
	goto o
}
func Fn11154(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, f, j, C, o, b, p, c, D, k, g, l, h, e, q, r int32
	var s, t, u, i, v, E, n, w, x, y, F, G, z, A, H int32
	var I int64
	B = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = f + 4
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(C-o) < uint32(j) {
		goto c
	}
	z = f
	A = o
d:
	*(*uint8)(unsafe.Add(a, uint32(A+z))) = uint8(B)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = H + 4
	m.StepsLeft = d
	return
c:
	b = l0 + 32
	p = 1024
	if uint32(j) < uint32(p) {
		c = p
		goto b
	}
	if uint32(j) <= 1048576 {
		c = int32(1) << (uint(0-base.I32_clz(f+3)) % 32)
		goto b
	}
	c = (f + 1048579) & -1048576
b:
	D = m.G0
	k = D - 32
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = g - l
	if uint32(h) < uint32(c) {
		goto e
	}
	if uint32(h) <= uint32(c) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + l
a:
	m.G0 = k + 32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = F
	A = G
	goto d
f:
	m.StepsLeft = d - 1
	Fn160(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = c - h
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) <= uint32(q-g) {
		goto g
	}
	if c < 0 {
		goto f
	}
	r = q - l
	s = r << 1
	if uint32(c) < uint32(s) {
		goto h
	}
	t = c
i:
	if 1073741823 <= uint32(r) {
		goto j
	}
	u = t
k:
	m.StepsLeft = d - 1
	i = Fn3894(m, k+12, u, h, l0+48)
	a = m.M
	d = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v + e
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = E + (n - w)
	y = w - n
	if y != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	I = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	goto a
g:
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g + e
	goto a
p:
	base.MemoryFill(m, g, int32(0), e)
	goto q
h:
	t = s
	goto i
j:
	u = 2147483647
	goto k
l:
	base.MemoryFill(m, v, int32(0), e)
	goto m
n:
	base.MemoryCopy(m, x, n, y)
	goto o
}
func Fn11162(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, f, d, j, k, l, n, e, o, p int32
	var g, q int64
	_, _ = l, p
	h = m.G0
	c = h - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = 2
	m.StepsLeft = a - 1
	j = Fn3887(m, f, 8629139, d)
	b = m.M
	a = m.StepsLeft
	g = *(*int64)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	k = Fn3887(m, j, base.I32_wrap_i64(g), base.I32_wrap_i64(int64(uint64(g)>>32)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn3887(m, k, 8629114, d)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(i)))
	q = int64(*(*int16)(unsafe.Add(b, uint32(n)+2)))
	*(*int32)(unsafe.Add(b, uint32(c))) = 8637602
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = q
	e = c + 16
	m.StepsLeft = a - 1
	Fn11037(m, e, c, 18, 8399834, 19)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn1018(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = Fn3887(m, f, e, o)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 48
	m.StepsLeft = a
	return
}
func Fn11164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, p, q, g, h, i, j, r, s, k, o, t, c, l, u int32
	var v, d, n, w int32
	if uint32(l3) < uint32(l1) {
		goto a
	}
	e = l1 << (uint(l2) % 32)
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(p) < uint32(e) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = (0-h)&7 + h
	j = int32(int64(i) + int64(e))
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(r) < uint32(j))|base.B2i32(uint32(j) < uint32(h)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	if i != 0 {
		o = i
		goto d
	}
b:
	m.StepsLeft = b - 1
	s = Fn2611(m, f, e)
	a = m.M
	b = m.StepsLeft
	k = s
e:
	if k == 0 {
		goto f
	}
	o = k
d:
	m.StepsLeft = b
	return o
f:
	v = m.G0
	d = v - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8398187
	n = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, n, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn973(m, w, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = n
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G0
	c = t - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8398187
	l = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, l, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	u = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn973(m, u, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[42])) = l
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	q = Fn2612(m, f, e)
	a = m.M
	b = m.StepsLeft
	k = q
	goto e
}
func Fn11185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, e, j, k, f, d, l, n, o int32
	var p int64
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(h-8)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(p)
	e = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 0 {
		f = j
	} else {
		f = 8637704
	}
	m.StepsLeft = c - 1
	d = Fn5279(m, l0, b+e, f, l2)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l-16))) = base.I64_extend_i32_u(d) | -498216206336
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	m.G0 = b + 16
	m.StepsLeft = c
	return base.B2i32(d != 0)
}
func Fn11189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, s, d, t, u, v, w, x, g, y, z, A, b, B, j, C int32
	var D, E, k, F, G, H, I, J, h, l, e, n, i, K, L, N int32
	var O int32
	var o, p, q, r int64
	f = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	v = *(*int32)(unsafe.Add(a, uint32(u+56)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	g = 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	j = *(*int32)(unsafe.Add(a, uint32(d+g)))
	if j == f {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = c - 1
	J = Fn5881(m, l0, 25515568, G, j, I, H)
	a = m.M
	c = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h != 0 {
		goto a
	}
	i = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	m.G0 = b + 32
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	m.G0 = d + 16
	m.StepsLeft = c
	return i
a:
	l = 0
	m.StepsLeft = c - 1
	e = Fn3237(m, l0, f, 1, b+20)
	a = m.M
	c = m.StepsLeft
	if e == l {
		i = l
		goto b
	}
	o = base.I64_extend_i32_u(int32(65792))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = o | -541165879296
	if base.B2i32(o&96 == 0) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(l2)
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, b+24)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(z+l1)))
	if n != 0 {
		goto g
	}
h:
	i = e
	goto b
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	D = *(*int32)(unsafe.Add(a, uint32(C)+72))
	E = *(*int32)(unsafe.Add(a, uint32(D+56)))
	k = *(*int32)(unsafe.Add(a, uint32(E+904)))
	if k == 0 {
		m.StepsLeft = c - 1
		F = Fn6768(m, l0, 0)
		a = m.M
		c = m.StepsLeft
		h = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	goto a
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e+32))) = p
	q = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if q == p {
		goto i
	}
	r = q | -498216206336
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	m.StepsLeft = c - 1
	Fn1206(m, e, 1, b+24)
	a = m.M
	c = m.StepsLeft
	goto f
i:
	r = -532575944704
	goto j
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n) | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, e, 3, b+24)
	a = m.M
	c = m.StepsLeft
	goto h
}
