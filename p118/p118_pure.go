//go:build !arm64 && !amd64

package p118

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p117"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn126(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, e, g, z, A, l, h, d, B, C, b, D, E, i, F, G int32
	var n, o, p, f, H, I, q, j, r, s, t, J, K, L, u, k int32
	var v, N, O, P, w, Q, R, S, T int32
	var x int64
	y = m.G0
	e = y - 32
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 12
	if uint32(g) < uint32(z) {
		goto a
	}
	l = 16
	h = e + l
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = m.G0
	b = C - l
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	i = (D-E)>>2 + 1
	if 1073741824 <= uint32(i) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	n = F - G
	o = n >> 1
	if uint32(i) < uint32(o) {
		goto c
	}
	p = i
d:
	if 2147483644 <= uint32(n) {
		goto e
	}
	f = p
f:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	if f != 0 {
		goto g
	}
	j = 0
h:
	r = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + f<<(uint(r)%32)
	s = j + (H-I)>>2<<(uint(r)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t + 4
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	k = L - u
	v = K - k
	if k != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	m.StepsLeft = c - 1
	Fn161(m, d, b)
	a = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w - (w-Q)&-4
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(S))) = P
k:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	m.G0 = e + 32
	m.StepsLeft = c
	return
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g + 4
	goto k
b:
	m.StepsLeft = c - 1
	Fn160(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = o
	goto d
e:
	f = 1073741823
	goto f
g:
	if !(1073741824 <= uint32(f)) {
		m.StepsLeft = c - 1
		q = Fn10869(m, f<<2)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		j = q
		goto h
	}
	m.StepsLeft = c - 1
	Fn156(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.MemoryCopy(m, v, u, k)
	goto j
}
func Fn145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, K, n, t, b, u, L, N, o, p, v, w, e, O, h, P int32
	var f, Q, x, R, S, T, i, q, U, y, V, W, X, Y, z, j int32
	var A, Z, r, aa, g, B, ab, d, ac, ad, ae, k, C, af, l, D int32
	var E, ag, ah, F, G, H, I, ai, J int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1208))
	if s == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	n = K
g:
	if n == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if t == 0 {
		goto a
	}
	b = t + 16
	if l3 == 0 {
		goto h
	}
	Y = m.G0
	z = 16
	j = Y - z
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = A + Z<<2
	aa = m.G0
	g = aa - z
	m.G0 = g
	B = 12
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j + B
	ab = *(*int32)(unsafe.Add(a, uint32(g+B)))
	d = A
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d == r {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ac == ae {
		goto b
	}
	d = d + 4
	goto i
a:
	m.StepsLeft = c
	return
f:
	n = 0
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == L {
		goto j
	}
	y = u
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(V+y<<2))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 1
l:
	m.StepsLeft = c
	return
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != 4 {
		goto m
	}
	h = 1
n:
	if 1073741823 < uint32(h) {
		goto o
	}
	m.StepsLeft = c - 1
	P = Fn1061(m, h<<2)
	a = m.M
	c = m.StepsLeft
	f = P
p:
	if f != 0 {
		goto q
	}
r:
	q = base.B2i32(f != 0)
c:
	if q == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = U
	goto k
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < uint32(e) {
		goto t
	}
	m.StepsLeft = c - 1
	T = Fn1064(m, S, e<<2)
	a = m.M
	c = m.StepsLeft
	i = T
u:
	if i != 0 {
		goto v
	}
w:
	q = base.B2i32(i != 0)
	goto c
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o != 0 {
		goto x
	}
	e = 1
d:
	if e == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != 4 {
		goto s
	}
	h = e
	goto n
x:
	if 268435455 < uint32(o) {
		e = 0
		goto d
	}
	p = 1
	v = o << (uint(p) % 32)
	w = v << 2
	e = base.B2i32(3 < uint32(p<<(uint(0-base.I32_clz(w-p))%32)-w)) | v
	goto d
y:
	q = 0
	goto c
o:
	f = 0
	goto p
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = Q << 2
	if x != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto r
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, f, R, x)
	goto A
t:
	i = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto w
B:
	if d == r {
		G = d
		goto e
	}
	k = d
	C = d
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = C + 4
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l == r {
		G = k
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = l + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if D == ah {
		l = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	F = 4
	k = k + F
	C = E - F
	goto C
b:
	goto B
e:
	H = 16
	m.G0 = g + H
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	J = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I - (ai+I<<(uint(J)%32)-G)>>(uint(J)%32)
	m.G0 = j + H
	goto a
}
func Fn256(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, z, j, A, k, l, e, n, o, f, B, p, g, q, r, s int32
	var t, C, u, h, v, w, i, D, E, x, b, y, F int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(j) {
		goto c
	}
	b = d - 2
a:
	if uint32(b) < uint32(d) {
		goto d
	}
	y = l0
e:
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = c
	return F
b:
	b = x + l1&15
	goto a
f:
	m.StepsLeft = c - 1
	Fn197(m, 25124456, 187, 25124552)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if A != 0 {
		goto g
	}
	k = 1020
h:
	l = k + int32(uint32(l1)>>14)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(e) <= uint32(l) {
		b = d - 1
		goto a
	}
	n = 1
	o = d - n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f+l<<(uint(n)%32)))))
	p = B + int32(uint32(l1)>>9)&31
	if uint32(e) <= uint32(p) {
		b = o
		goto a
	}
	g = int32(uint32(l1) >> 4)
	q = g & 31
	r = int32(*(*int16)(unsafe.Add(a, uint32(f+p<<1))))
	s = r & 65535
	if 0 <= r {
		goto i
	}
	u = d - 1
	h = s&32767 + (g&24 | int32(uint32(q)>>3))
	if uint32(e) <= uint32(h) {
		b = u
		goto a
	}
	v = g & 7
	w = v + h + 1
	if uint32(e) <= uint32(w) {
		b = u
		goto a
	}
	i = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f+w<<(uint(i)%32)))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f+h<<(uint(i)%32)))))
	x = D | E<<(uint(v<<(uint(i)%32)+2)%32)&196608
	goto b
g:
	if uint32(j) < 4097 {
		goto f
	}
	k = 64
	goto h
i:
	t = s + q
	if uint32(e) <= uint32(t) {
		b = o
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f+t<<1))))
	x = C
	goto b
d:
	y = z + b<<2
	goto e
}
func Fn350(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, z, j, A, k, l, e, n, o, f, B, p, g, q, r, s int32
	var t, C, u, h, v, w, i, D, E, x, b, y, F int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(l1) < uint32(j) {
		goto c
	}
	b = d - 2
a:
	if uint32(b) < uint32(d) {
		goto d
	}
	y = l0 + 44
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	m.StepsLeft = c
	return F
b:
	b = x + l1&15
	goto a
f:
	m.StepsLeft = c - 1
	Fn197(m, 25124456, 187, 25124552)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if A != 0 {
		goto g
	}
	k = 1020
h:
	l = k + int32(uint32(l1)>>14)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) <= uint32(l) {
		b = d - 1
		goto a
	}
	n = 1
	o = d - n
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f+l<<(uint(n)%32)))))
	p = B + int32(uint32(l1)>>9)&31
	if uint32(e) <= uint32(p) {
		b = o
		goto a
	}
	g = int32(uint32(l1) >> 4)
	q = g & 31
	r = int32(*(*int16)(unsafe.Add(a, uint32(f+p<<1))))
	s = r & 65535
	if 0 <= r {
		goto i
	}
	u = d - 1
	h = s&32767 + (g&24 | int32(uint32(q)>>3))
	if uint32(e) <= uint32(h) {
		b = u
		goto a
	}
	v = g & 7
	w = v + h + 1
	if uint32(e) <= uint32(w) {
		b = u
		goto a
	}
	i = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f+w<<(uint(i)%32)))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f+h<<(uint(i)%32)))))
	x = D | E<<(uint(v<<(uint(i)%32)+2)%32)&196608
	goto b
g:
	if uint32(j) < 4097 {
		goto f
	}
	k = 64
	goto h
i:
	t = s + q
	if uint32(e) <= uint32(t) {
		b = o
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f+t<<1))))
	x = C
	goto b
d:
	y = z + b
	goto e
}
func Fn382(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	c := m.M
	var p, v, d, h, q, b, i, e, w, r, x, y, s, a, t, j int32
	var k, f, l, n, o, u int32
	p = 0
	v = m.G0
	d = v - 16
	if l1&2147483646 != 2 {
		f = p
		goto a
	}
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(d)+14)) = uint8(h)
	*(*uint16)(unsafe.Add(c, uint32(d)+12)) = uint16(h)
	q = l1 - 1
	b = h
	i = p
c:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	e = int32(*(*int8)(unsafe.Add(c, uint32(l0+b))))
	if e != 0 {
		goto d
	}
	w = 0
	*(*uint8)(unsafe.Add(c, uint32(d+12+b))) = uint8(w)
	if b == q {
		f = e
		goto a
	}
	r = 1
	b = b + r
	i = r
	goto c
b:
	u = 255
	m.StepsLeft = g
	return n&u | (o&u<<8 | l<<16)
a:
	l = f
	n = 128
	o = 1
	goto b
e:
	x = int32(*(*uint16)(unsafe.Add(c, uint32(d)+12)))
	y = int32(*(*uint8)(unsafe.Add(c, uint32(d)+14)))
	s = 16
	a = x | y<<(uint(s)%32)
	t = (a + 2139062143) & -2139062144
	if base.I32_clz(a)&56 == s {
		goto f
	}
	if t&(a+1179010630|(-1347440721-a)) != 0 {
		f = e
		goto a
	}
	l = int32(uint32(a) >> 16)
	n = a
	o = int32(uint32(a) >> 8)
	goto b
d:
	if base.B2i32(e < 0)|i != 0 {
		f = e
		goto a
	}
	*(*uint8)(unsafe.Add(c, uint32(d+12+b))) = uint8(e)
	if b == q {
		goto e
	}
	b = b + 1
	i = 0
	goto c
f:
	j = a | 538976288
	if t&(-522133280-j|(j+84215045)) != 0 {
		f = j
		goto a
	}
	k = (int32(uint32((a+2039583)&(16448250-a)^-1)>>2) | 14671839) & a
	l = int32(uint32(k) >> 16)
	n = k
	o = int32(uint32(k) >> 8)
	goto b
}
func Fn403(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, h, i, d, f, j, e, n, p, k, q, l, t, g, r, u int32
	var c, o int32
	s = m.G0
	h = s - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 8 < uint32(d) {
		goto e
	}
	f = d
f:
	if f == -1 {
		goto c
	}
	if f != 0 {
		goto g
	}
	j = 0
h:
	if j == -1 {
		goto c
	}
	e = j + 1
	if uint32(e) < uint32(f) {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 8
	if uint32(d) <= uint32(p) {
		goto j
	}
	k = d
k:
	if 8 <= uint32(j) {
		goto l
	}
	if 9 <= uint32(d) {
		goto m
	}
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto a
n:
	if d == 0 {
		o = l
		goto b
	}
	base.MemoryCopy(m, l, l0, d)
	o = l
	goto b
m:
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if 0 <= k {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	r = 8
	u = m.G0
	c = u - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 22688760
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+r) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, c+16, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn197(m, 25336048, 65, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = m.G0
	g = t - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(g))) = 25335952
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(g) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389316, g+8, 25336032)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = i
	goto f
g:
	j = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(f)) % 32))
	goto h
j:
	k = p
	goto k
l:
	if d == e {
		goto a
	}
	if e < 0 {
		goto d
	}
	if 9 <= uint32(d) {
		goto r
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto n
	}
s:
	m.StepsLeft = b - 1
	Fn193(m, 1, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if k < 0 {
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn1064(m, n, e)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto s
	}
	o = q
	goto b
o:
	base.MemoryCopy(m, l0, n, i)
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, p, d, q, r, s, B, e, f, t, u, v, C, g, D int32
	var E, h, i, w, F, j, x, G, H, k, l, y, I, n, z, J int32
	var o int32
	A = m.G0
	c = A - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if p&33554432 == 0 {
		if p&67108864 != 0 {
			H = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
			k = 3
			l = H
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				y = 15
				I = int32(*(*uint8)(unsafe.Add(b, uint32(l&y)+uint32(_consts[0]))))
				*(*uint8)(unsafe.Add(b, uint32(k+c+12))) = uint8(I)
				n = k - 1
				z = int32(uint32(l)>>4) & y
				if z != 0 {
					k = n
					l = z
					continue
				}
				break
				break
			}
			m.StepsLeft = a - 1
			J = Fn255(m, l1, 25338920, 2, n+c+13, 3-n)
			b = m.M
			a = m.StepsLeft
			o = J
		} else {
			d = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
			if 10 <= uint32(d) {
				q = 100
				r = base.I32_div_u_s(d, q)
				s = 1
				B = int32(*(*uint16)(unsafe.Add(b, uint32((d-r*q)&255<<(uint(s)%32))+uint32(_consts[1]))))
				*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(B)
				e = s
				f = r
			} else {
				e = 3
				f = d
			}
			if f != 0 {
				t = 0
			} else {
				t = d
			}
			if t == 0 {
				u = 1
				v = e - u
				C = int32(*(*uint8)(unsafe.Add(b, uint32(f<<(uint(u)%32))+uint32(_consts[2]))))
				*(*uint8)(unsafe.Add(b, uint32(v+(c+11)))) = uint8(C)
				g = v
			} else {
				g = e
			}
			m.StepsLeft = a - 1
			D = Fn255(m, l1, 1, 0, c+11+g, 3-g)
			b = m.M
			a = m.StepsLeft
			o = D
		}
	} else {
		E = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
		h = 3
		i = E
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			w = 15
			F = int32(*(*uint8)(unsafe.Add(b, uint32(i&w)+uint32(_consts[3]))))
			*(*uint8)(unsafe.Add(b, uint32(h+c+7))) = uint8(F)
			j = h - 1
			x = int32(uint32(i)>>4) & w
			if x != 0 {
				h = j
				i = x
				continue
			}
			break
			break
		}
		m.StepsLeft = a - 1
		G = Fn255(m, l1, 25338920, 2, j+c+8, 3-j)
		b = m.M
		a = m.StepsLeft
		o = G
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return o
}
func Fn505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, e, q, d, r, s, t, C, f, g, u, v, w, D, h int32
	var E, F, i, j, x, G, k, y, H, I, l, n, z, J, o, A int32
	var K, p int32
	B = m.G0
	c = B - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if q&33554432 == 0 {
		if q&67108864 != 0 {
			I = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
			l = 3
			n = I
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				z = 15
				J = int32(*(*uint8)(unsafe.Add(b, uint32(n&z)+uint32(_consts[0]))))
				*(*uint8)(unsafe.Add(b, uint32(l+c+12))) = uint8(J)
				o = l - 1
				A = int32(uint32(n)>>4) & z
				if A != 0 {
					l = o
					n = A
					continue
				}
				break
				break
			}
			m.StepsLeft = a - 1
			K = Fn255(m, l1, 25338920, 2, o+c+13, 3-o)
			b = m.M
			a = m.StepsLeft
			p = K
		} else {
			d = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
			if 10 <= uint32(d) {
				r = 100
				s = base.I32_div_u_s(d, r)
				t = 1
				C = int32(*(*uint16)(unsafe.Add(b, uint32((d-s*r)&255<<(uint(t)%32))+uint32(_consts[1]))))
				*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(C)
				f = t
				g = s
			} else {
				f = 3
				g = d
			}
			if g != 0 {
				u = 0
			} else {
				u = d
			}
			if u == 0 {
				v = 1
				w = f - v
				D = int32(*(*uint8)(unsafe.Add(b, uint32(g<<(uint(v)%32))+uint32(_consts[2]))))
				*(*uint8)(unsafe.Add(b, uint32(w+(c+11)))) = uint8(D)
				h = w
			} else {
				h = f
			}
			m.StepsLeft = a - 1
			E = Fn255(m, l1, 1, 0, c+11+h, 3-h)
			b = m.M
			a = m.StepsLeft
			p = E
		}
	} else {
		F = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
		i = 3
		j = F
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			x = 15
			G = int32(*(*uint8)(unsafe.Add(b, uint32(j&x)+uint32(_consts[3]))))
			*(*uint8)(unsafe.Add(b, uint32(i+c+7))) = uint8(G)
			k = i - 1
			y = int32(uint32(j)>>4) & x
			if y != 0 {
				i = k
				j = y
				continue
			}
			break
			break
		}
		m.StepsLeft = a - 1
		H = Fn255(m, l1, 25338920, 2, k+c+8, 3-k)
		b = m.M
		a = m.StepsLeft
		p = H
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return p
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, f, o, p, q, g, r, h, e, s, t, u, i, v int32
	var w, x, j, y, k, d, z, A, B, C, D, E, F, G int32
	_, _ = n, u
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = b - 1
	n = Fn805(m, c, l1+28)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	o = 25946928
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[4]))))
	if p != -1 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	g = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32((r-h)>>2) <= uint32(g) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+g<<2)))
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+32))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, 25342736, 25342764, l2)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 25946984
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if w != -1 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	j = x - 1
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32((y-k)>>2) <= uint32(j) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946928, c+8, 186)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946984, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, f, o, p, q, g, r, h, e, s, t, u, i, v int32
	var w, x, j, y, k, d, z, A, B, C, D, E, F, G int32
	_, _ = n, u
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = b - 1
	n = Fn805(m, c, l1+28)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	o = 25946920
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if p != -1 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	g = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32((r-h)>>2) <= uint32(g) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+g<<2)))
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, 25342736, 25342764, l2)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 25946992
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if w != -1 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	j = x - 1
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32((y-k)>>2) <= uint32(j) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l4))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946920, c+8, 186)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946992, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var J, d, k, K, p, q, r, e, s, L, f, N, t, u, v, i int32
	var O, j, l, w, n, x, o, P, y, z, A, B, C, c, Q, D int32
	var g, R, E, S, F, T, G, H, I, h int32
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l4))) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.G1
	p = K + 52
	q = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if k != 0 {
		if k == -1 {
			r = 25948868
		} else {
			r = k
		}
		*(*int32)(unsafe.Add(a, uint32(p)+92)) = r
	} else {
	}
	if q == 25948868 {
		e = -1
	} else {
		e = q
	}
	s = d + 12
	L = 0
	if s != 0 {
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(L)
		f = 1
	} else {
		f = 1
	}
	if e != 0 {
		N = m.G1
		if e != 0 {
			if e == -1 {
				t = 25948868
			} else {
				t = e
			}
			*(*int32)(unsafe.Add(a, uint32(N+52)+92)) = t
		} else {
		}
	} else {
	}
	u = 2
	if uint32(f+1) < uint32(u) {
		h = u
	} else {
		v = 1
		i = f - v
		O = *(*int32)(unsafe.Add(a, uint32(l4)))
		if uint32(l3-O) < uint32(i) {
			h = v
		} else {
			j = 0
			if i == j {
				h = j
			} else {
				l = i & 3
				if l == 0 {
					A = i
					B = d + 12
				} else {
					w = l
					n = d + 12
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						x = *(*int32)(unsafe.Add(a, uint32(l4)))
						o = 1
						*(*int32)(unsafe.Add(a, uint32(l4))) = x + o
						P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
						*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(P)
						y = n + o
						z = w - o
						if z != 0 {
							w = z
							n = y
							continue
						}
						break
						break
					}
					A = l ^ -1 + f
					B = y
				}
				if uint32(f-2) < 3 {
					h = j
				} else {
					C = A
					c = B
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
						D = *(*int32)(unsafe.Add(a, uint32(l4)))
						g = 1
						*(*int32)(unsafe.Add(a, uint32(l4))) = D + g
						*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(Q)
						R = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
						E = *(*int32)(unsafe.Add(a, uint32(l4)))
						*(*int32)(unsafe.Add(a, uint32(l4))) = E + g
						*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(R)
						S = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
						F = *(*int32)(unsafe.Add(a, uint32(l4)))
						*(*int32)(unsafe.Add(a, uint32(l4))) = F + g
						*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(S)
						T = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
						G = *(*int32)(unsafe.Add(a, uint32(l4)))
						*(*int32)(unsafe.Add(a, uint32(l4))) = G + g
						*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(T)
						H = 4
						I = C - H
						if I != 0 {
							C = I
							c = c + H
							continue
						}
						break
						break
					}
					h = j
				}
			}
		}
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, H, I, J, c, u, g, v, w, h, i, j, d, x, k int32
	var l, K, L, y, z, n, A, B, o, p, q, e, C, r, s, N int32
	var O, P, Q, D, E, R, S, T, U, V, F, W, X, Y, G, Z int32
	var aa int32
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
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != K {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if L == 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
	m.StepsLeft = b
	return
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32))(m, G, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if N != l2 {
		goto k
	}
l:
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
m:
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
		goto m
	}
	r = e
	s = q
f:
	if r-s != 0 {
		goto e
	}
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if t == H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if t == J {
		goto b
	}
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l3
	P = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if P == 4 {
		goto g
	}
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(Q)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = 1
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, D, l1, l2, l2, E, l4)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if T == E {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	V = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = V + F
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if W != F {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if X != 2 {
		goto a
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(Y)
	goto a
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != O {
		goto n
	}
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if U == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, f, g, h, z, A, B, n, o, p, i, j, q, r, s, t int32
	var d, u, k, v, e, w, x, C, l, y int32
	if l3 != 0 {
		goto d
	}
	c = 25950260
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == 0 {
		goto f
	}
	if l2 == 0 {
		l = -2
		goto b
	}
	if f != 0 {
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		goto h
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z+52)+92))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto i
	}
	n = g - 194
	if 50 < uint32(n) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[12])))
	p = l2 - 1
	if p == 0 {
		y = o
		goto c
	}
	i = l1 + 1
	j = o
	q = p
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(uint32(r) >> 3)
	if 7 < uint32(s-16|(j>>26+s)) {
		goto a
	}
	t = 1
	d = q - t
	u = j
	k = i + t
	v = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = v&255 - 128 | u<<6
	if 0 <= e {
		goto l
	}
	if d == 0 {
		y = e
		goto c
	}
	w = 1
	x = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if x < -64 {
		d = d - w
		u = e
		k = k + w
		v = x
		goto k
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C+40))) = 25
	l = -1
b:
	m.StepsLeft = b
	return l
d:
	c = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b
	return -2
f:
	if f != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	i = l1
	j = f
	q = l2
	goto j
h:
	if l0 != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return base.B2i32(h != 0)
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto n
i:
	if l0 == 0 {
		l = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h & 57343
	m.StepsLeft = b
	return 1
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if l0 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return l2 - d
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto p
}
func Fn970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, k, l, n, x, f, o, y, z, p, A, d, i, B int32
	var q, C, r, e, s, D, t, u, g, E, v, F, j int32
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = l2 - base.B2i32(h != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l != 0 {
		x = m.G0
		f = x - 16
		m.G0 = f
		m.StepsLeft = c - 1
		o = Fn920(m, n, b, 2, f+12)
		a = m.M
		c = m.StepsLeft
		if o != 0 {
			y = m.G1
			*(*int32)(unsafe.Add(a, uint32(y+40))) = o
			p = -1
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(f)+12))
			p = z
		}
		m.G0 = f + 16
		e = p
	} else {
		A = m.G0
		d = A - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		m.StepsLeft = c - 1
		i = Fn920(m, n, d+8, 1, d+4)
		a = m.M
		c = m.StepsLeft
		if i != 0 {
			B = m.G1
			if i == 76 {
				q = 8
			} else {
				q = i
			}
			*(*int32)(unsafe.Add(a, uint32(B+40))) = q
			r = -1
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(d)+4))
			r = C
		}
		m.G0 = d + 16
		e = r
	}
	s = 0
	if e <= s {
		D = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e != 0 {
			t = 32
		} else {
			t = 16
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = D | t
		j = s
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(e) <= uint32(u) {
			j = e
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + (e - u)
			E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if E != 0 {
				v = 1
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + v
				F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				*(*uint8)(unsafe.Add(a, uint32(l1+l2-v))) = uint8(F)
			} else {
			}
			j = l2
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return j
}
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, f, j, o, B, C, D, E, p, c, e, F, d, g, G, q int32
	var r, k, H, s, t, I, u, v, l, J, w, x, n, h, y, i int32
	var z int32
	A = m.G0
	f = A - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = j - 1
	if uint32(o) <= 14 {
		goto c
	}
	m.StepsLeft = a - 1
	E = Fn1018(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 0
	p = 0
	m.StepsLeft = a - 1
	c = Fn6707(m, l0, j, E, f+8)
	b = m.M
	a = m.StepsLeft
	if c == p {
		z = p
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e&512 == 0 {
		i = c
		goto a
	}
	if e&2048 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e&64 != 0 {
		goto f
	}
	d = F
g:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&1024 != 0 {
		goto h
	}
	I = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	u = (I + 208) & 255
	if uint32(g) < 2 {
		h = u
		goto b
	}
	v = u
	l = d + 2
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	w = v*10 + (J+208)&255
	x = l + 2
	if uint32(x) < uint32(d+g<<1) {
		v = w
		l = x
		goto i
	}
	n = w
j:
	if n < 0 {
		i = c
		goto a
	}
	h = n
b:
	y = 1
	i = h<<(uint(y)%32) | y
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	z = 1
d:
	m.G0 = f + 16
	m.StepsLeft = a
	return z
c:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	C = *(*int32)(unsafe.Add(b, uint32(B)+uint32(_consts[13])))
	D = *(*int32)(unsafe.Add(b, uint32(C+o<<2)))
	i = D | 4
	goto a
e:
	h = int32(uint32(e) >> 16)
	goto b
f:
	d = c + 8
	goto g
h:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	q = (G - 48) & 255
	if uint32(g) < 2 {
		h = q
		goto b
	}
	r = q
	k = d + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	s = r*10 + (H-48)&255
	t = k + 1
	if uint32(t) < uint32(d+g) {
		r = s
		k = t
		goto k
	}
	n = s
	goto j
}
func Fn1255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, c, l, ab, ac, n, y, z, ad, o, ae, p, j, af, q, k int32
	var ag, r, A, B, ah, C, D, ai, aj, ak, f, E, al, F, G, g int32
	var H, am, an, I, ao, ap, J, K, L, N, O, h, P, aq, ar, s int32
	var as, at, au, av, aw, Q, ax, d, ay, R, S, az, aA, T, t, U int32
	var aB, V, aC, aD, aE, aF, e, W, X, u int32
	var v, w, Y, i, Z, x int64
	_ = al
	aa = m.G0
	c = aa - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2 + 16
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(v == -506806140923))
	if v&-4294967296 != -498216206336 {
		goto d
	}
	l = base.I32_wrap_i64(v)
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	y = 0
	if base.B2i32(base.B2i32(n == 25358440)|base.B2i32(n == 25358528) == y)&base.B2i32(n != 25358416) == y {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if av&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aw = Fn5044(m, l0, 498, 505, c+12)
	a = m.M
	b = m.StepsLeft
	u = aw
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return u
d:
	Q = c + 12
	ax = m.G0
	d = ax - 32
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ay - 16
	Z = *(*int64)(unsafe.Add(a, uint32(R)))
	if Z&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	t = Fn6416(m, l0, 1, R, 25355324)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	u = 0
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	z = 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + z
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	o = 0
	m.StepsLeft = b - 1
	ae = Fn1254(m, l0, c+44, c+z, c+24)
	a = m.M
	b = m.StepsLeft
	if ae == o {
		s = o
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(c)+24))
	Y = w >> 63
	i = w ^ Y - Y
	p = 0
	if i == 0 {
		goto k
	}
	al = base.B2i32(uint64(i) < 4294967296)
	if uint64(i) < 4294967296 {
		goto l
	}
	F = 2
m:
	G = 0
	m.StepsLeft = b - 1
	g = Fn5350(m, l0, F, G, p)
	a = m.M
	b = m.StepsLeft
	if g == G {
		O = p
		goto n
	}
	H = g + 8
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(an) < 3 {
		goto o
	}
	I = am
p:
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(i)
	if uint64(i) < 4294967296 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(ap) < 3 {
		goto r
	}
	J = ao
s:
	K = J
	L = base.I32_wrap_i64(int64(uint64(i) >> 32))
	N = g
t:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = L
	O = N
n:
	h = O
g:
	P = 0
	if base.B2i32(h == P)|base.B2i32(0 <= w) == P {
		goto u
	}
	if h == 0 {
		s = o
		goto f
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h) | -493921239040
	s = 1
f:
	as = *(*int32)(unsafe.Add(a, uint32(c)+36))
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	u = s
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1313)))
	if uint32(p) < uint32(af) {
		goto w
	}
	m.StepsLeft = b - 1
	ak = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	f = ak
c:
	if f == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	E = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(E))
	K = f
	L = E
	N = f
	goto t
w:
	q = j + 1424
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	A = r + 24
	if !(uint32(A) <= uint32(ag)) {
		m.StepsLeft = b - 1
		aj = Fn3395(m, l0, 1, 42, 16, q)
		a = m.M
		b = m.StepsLeft
		f = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	B = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = q | B
	ah = *(*int32)(unsafe.Add(a, uint32(j)+1440))
	C = ah + B
	*(*int32)(unsafe.Add(a, uint32(j)+1440)) = C
	D = r + 8
	if C != 200 {
		f = D
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1432)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = q
	f = D
	goto c
x:
	h = 0
	goto g
l:
	F = 1
	goto m
o:
	I = H
	goto p
q:
	h = g
	goto g
r:
	J = H
	goto s
u:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = aq | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(ar))
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	U = Fn5683(m, l0, S, d+28)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto z
	}
A:
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	if W == X {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	S = base.I32_wrap_i64(Z)
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	T = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(T == 25515568)|base.B2i32(T == 25515592) != 0 {
		goto y
	}
	goto j
z:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = *(*int64)(unsafe.Add(a, uint32(aB-8)))
	if 18446743528248705024 <= uint64(x) {
		goto B
	}
	V = 0
C:
	switch V {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto D
	case 6:
		goto E
	case 8:
		goto F
	case 10:
		goto G
	case 12:
		goto H
	case 13:
		goto I
	case 14:
		goto J
	case 15:
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto A
F:
	e = 8477382
	goto a
G:
	e = 8534366
	goto a
H:
	aC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	e = aF
	goto a
I:
	e = 8411591
	goto a
K:
	e = 8479425
	goto a
J:
	e = 8493787
	goto a
D:
	e = 8480040
	goto a
E:
	e = 8529440
	goto a
B:
	V = base.I32_wrap_i64(int64(uint64(x)>>32)) & 15
	goto C
}
func Fn1292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, t, g, c, U, V, l, u, v, h, W, X, w, Y, Z, aa int32
	var ab, f, x, ac, ad, y, ae, af, ag, ah, ai, aj, ak, al, am, i int32
	var z, A, B, n, an, C, ao, j, ap, aq, ar, D, as, d, at, E int32
	var F, au, av, G, o, H, aw, I, ax, ay, az, aA, e, J, K, aB int32
	var aC, L, aD, N, p int32
	var q, O, P, r, Q, k, R, s, S int64
	T = m.G0
	t = 16
	g = T - t
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2 + t
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(base.B2i32(q == -506806140923))
	if q&-4294967296 != -498216206336 {
		goto f
	}
	c = base.I32_wrap_i64(q)
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	u = 0
	if base.B2i32(base.B2i32(l == 25358440)|base.B2i32(l == 25358528) == u)&base.B2i32(l != 25358416) == u {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if aq&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ar = Fn5044(m, l0, 498, 522, g+4)
	a = m.M
	b = m.StepsLeft
	p = ar
g:
	m.G0 = g + 16
	m.StepsLeft = b
	return p
h:
	p = 0
	goto g
j:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB-16))))
	if aC&8 != 0 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if S&-4294967296 == -515396075520 {
		goto c
	}
	L = base.I32_wrap_i64(S)
	if L == 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(L+40))))
	if aD&8 != 0 {
		N = 602
		goto k
	}
c:
	N = 605
k:
	m.StepsLeft = b - 1
	Fn1069(m, l0, N, 0)
	a = m.M
	b = m.StepsLeft
	goto h
f:
	D = g + 4
	as = m.G0
	d = as - 32
	m.G0 = d
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	E = at - 16
	R = *(*int64)(unsafe.Add(a, uint32(E)))
	if R&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	o = Fn6416(m, l0, 1, E, 25355324)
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
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if v == 0 {
		goto n
	}
	j = v
o:
	if j < 0 {
		goto p
	}
	Q = base.I64_extend_i32_u(j) | -541165879296
q:
	k = Q
e:
	*(*int64)(unsafe.Add(a, uint32(l2))) = k
	p = 1
	goto g
n:
	h = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W-16))))
	if X&8 != 0 {
		f = h
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if O&-4294967296 == -515396075520 {
		f = h
		goto b
	}
	w = base.I32_wrap_i64(O)
	if w == 0 {
		f = h
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(w+40)))
	if base.B2i32(P&8 == 0) == 0 {
		goto r
	}
	if P&16 == 0 {
		f = h
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if Y != 0 {
		f = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if Z != 0 {
		f = h
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aa != 0 {
		f = 1
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	f = base.B2i32(ab != 0)
b:
	x = f
s:
	if x != 0 {
		goto j
	}
	r = -541165879296
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac-16))))
	if ad&8 == 0 {
		k = r
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag != 25489056 {
		k = r
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if ah == 0 {
		k = r
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y+16)))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	ak = *(*int32)(unsafe.Add(a, uint32(c+32)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	if base.B2i32(uint32(i) < 25493792)|base.B2i32(25494656 <= uint32(i)) != 0 {
		goto t
	}
	z = 25494368
	if uint32(i) < uint32(z) {
		goto u
	}
	A = z
v:
	if uint32(i) < 25494080 {
		goto w
	}
	B = A
x:
	n = base.I32_div_s(i-B, int32(24))
	if base.B2i32(14 < uint32(n))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(n)%32))&1 == 0) != 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[15])))
	C = an
z:
	ao = base.I32_div_u_s(aj-ak, C)
	j = ao
	goto o
r:
	x = 1
	goto s
y:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
t:
	C = 1
	goto z
u:
	A = 25494080
	goto v
w:
	B = 25493792
	goto x
p:
	Q = base.I64_reinterpret_f64(base.F64_convert_i32_u(j))
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	H = Fn5683(m, l0, F, d+28)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto B
	}
C:
	J = *(*int32)(unsafe.Add(a, uint32(d)+28))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	if J == K {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto d
l:
	F = base.I32_wrap_i64(R)
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	if base.B2i32(G == 25515568)|base.B2i32(G == 25515592) != 0 {
		goto A
	}
	goto m
B:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	s = *(*int64)(unsafe.Add(a, uint32(aw-8)))
	if 18446743528248705024 <= uint64(s) {
		goto D
	}
	I = 0
E:
	switch I {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto F
	case 6:
		goto G
	case 8:
		goto H
	case 10:
		goto I
	case 12:
		goto J
	case 13:
		goto K
	case 14:
		goto L
	case 15:
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto C
H:
	e = 8477382
	goto a
I:
	e = 8534366
	goto a
J:
	ax = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	e = aA
	goto a
K:
	e = 8411591
	goto a
M:
	e = 8479425
	goto a
L:
	e = 8493787
	goto a
F:
	e = 8480040
	goto a
G:
	e = 8529440
	goto a
D:
	I = base.I32_wrap_i64(int64(uint64(s)>>32)) & 15
	goto E
}
func Fn1395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, i, r, e, j, s, f, t, k, u, v, w, l, x, n int32
	var o, g, y, z, A, B int32
	var p, d, C, h, D int64
	q = m.G0
	b = q - 32
	m.G0 = b
	p = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	i = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	d = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	if d&-4294967296 != -498216206336 {
		goto a
	}
	e = base.I32_wrap_i64(d)
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(f == 25515568)|base.B2i32(f == 25515592) != 0 {
		h = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if t&48 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if x != 0 {
		h = d
		goto b
	}
a:
	n = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 85, n, 1)
	a = m.M
	c = m.StepsLeft
	g = n
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	m.G0 = b + 32
	m.StepsLeft = c
	return g
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	D = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	m.StepsLeft = c - 1
	o = Fn1391(m, l0, b+8, b+24, l1)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(o) | -498216206336
	g = 1
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+132))
	m.StepsLeft = c - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, k, e)
	a = m.M
	c = m.StepsLeft
	if w == 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	h = C
	goto b
e:
	g = 0
	goto c
}
func Fn1400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, A, b, e, B, k, C, l, f, n, D, o, p, d, E, F int32
	var g, G, H, I, J, h, K, L, q, r, N, O, P, s, t, u int32
	var Q, R, S, T, U, V, W, X, Y int32
	var v, Z, w, aa, i, x, y, z, ab int64
	j = 0
	A = m.G0
	b = A - 112
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 12
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	v = *(*int64)(unsafe.Add(a, uint32(e+48)))
	k = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = b + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	f = 56
	Z = *(*int64)(unsafe.Add(a, uint32(e+f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	n = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 76
	w = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	o = 16
	p = b + o
	d = b + f
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(E-o))) = aa
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(F-n))) = i
	if i&-4294967296 != -498216206336 {
		goto b
	}
	g = base.I32_wrap_i64(i)
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+6)))
	if J&2 == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(p)))
	if x&-4294967296 != -498216206336 {
		goto a
	}
	h = base.I32_wrap_i64(x)
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(q != 25515568)&base.B2i32(q != 25515592) != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if y&96 != 0 {
		goto a
	}
	r = base.I32_wrap_i64(y)
	if r&128|base.B2i32(r&7 == 6) != 0 {
		goto a
	}
	z = int64(*(*uint32)(unsafe.Add(a, uint32(h+32))))
	if z == 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))+8)))
	if N&14 == 0 {
		goto b
	}
a:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(g+56)))
	s = *(*int32)(unsafe.Add(a, uint32(P)+840))
	if s != 0 {
		goto c
	}
	t = g
d:
	*(*int64)(unsafe.Add(a, uint32(O-8))) = base.I64_extend_i32_u(t) | -498216206336
b:
	m.StepsLeft = c - 1
	u = Fn5155(m, l0, d, 0, j)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto e
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	m.G0 = b + 112
	m.StepsLeft = c
	return u
c:
	t = s
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int64)(unsafe.Add(a, uint32(Q-16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ab
	goto f
}
func Fn1413(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, n, f, o, d, p, q, r, s, g, t, u, v, J, w int32
	var x, y, z, A, h, i, j, B, K, C, D, E, k, l, F, L int32
	var N, G, H, O, P, e, Q int32
	_ = Q
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = -2
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = f * -480352335
	if uint32(o) <= 1 {
		goto c
	}
	d = o & n
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = int32(uint32(d) >> (uint(p) % 32))
	r = q << 2
	s = c + r
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	if g == 0 {
		goto a
	}
	t = 32 - p
	if c != 0 {
		goto e
	}
	u = 0
f:
	v = c + u<<2
	if d == g&-2 {
		goto g
	}
h:
	w = -1
	x = int32(int64(w<<(uint(t)%32)) ^ int64(w))
	y = x & (q + 1)
	z = c + y<<2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto a
	}
	h = 2
	i = A
	j = y
	B = z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == i&-2 {
		goto j
	}
k:
	C = (h + j) & x
	D = c + C<<2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		h = h + 1
		i = E
		j = C
		B = D
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	d = n
	goto d
e:
	u = int32(1) << (uint(t) % 32)
	goto f
b:
	if uint32(k) < 2 {
		goto a
	}
	if k&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = 1
	H = N - G
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P != 0 {
		goto n
	}
	e = 0
o:
	if base.B2i32(uint32(e) < 5)|base.B2i32(uint32(int32(uint32(e)>>2)) < uint32(H)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn1135(m, l0, int32(uint32(e)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
g:
	J = *(*int32)(unsafe.Add(a, uint32(r+v)))
	if J == f {
		k = g
		l = s
		goto b
	}
	goto h
j:
	K = *(*int32)(unsafe.Add(a, uint32(v+j<<2)))
	if K == f {
		k = i
		l = B
		goto b
	}
	goto k
l:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L + F
	goto m
n:
	e = G << (uint(32-O) % 32)
	goto o
}
func Fn1436(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, e, g, i, af, n, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var d, aq, y, ar, z, j, A, as, o, B, at, C, D, E, au, p int32
	var F, av, G, H, aw, ax, ay, az, aA, c, aB, aC, aD, h, I, q int32
	var J, k, K, L, N, O, r, P, Q, R, aE, S, T, U, V, W int32
	var s, t, u, X, aF, Y, Z, aa, v, w, ab, aG, aH, ac, ad, aI int32
	var aJ, l, aK int32
	var f, x int64
	_ = aK
	ae = m.G0
	e = ae - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(f) < 18446743571198377984 {
		goto c
	}
	g = base.I32_wrap_i64(f)
	i = g & -1048576
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if ag == 0 {
		goto c
	}
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(ah)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if ai == 1 {
		goto f
	}
g:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn3508(m, an, g, ap)
	a = m.M
	b = m.StepsLeft
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	if uint64(x) < 18446743571198377984 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&-1048576)))
	if d == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(f) {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	y = e + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if ar != 1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+256))
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if A != 0 {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if E != 0 {
		goto l
	}
m:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aw != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(az) < uint32(aA) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+68))
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al+172)))
	if ak != am {
		goto c
	}
	goto g
d:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aB != 1 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l0 == aC {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aD == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = -2
	q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	J = q * -480352335
	if uint32(J) <= 1 {
		goto q
	}
	k = J & I
r:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	L = int32(uint32(k) >> (uint(K) % 32))
	N = L << 2
	O = h + N
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	if r == 0 {
		goto b
	}
	P = 32 - K
	if h != 0 {
		goto s
	}
	Q = 0
t:
	R = h + Q<<2
	if k == r&-2 {
		goto u
	}
v:
	S = -1
	T = int32(int64(S<<(uint(P)%32)) ^ int64(S))
	U = T & (L + 1)
	V = h + U<<2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		goto b
	}
	s = 2
	t = W
	u = U
	X = V
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == t&-2 {
		goto x
	}
y:
	Y = (s + u) & T
	Z = h + Y<<2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		s = s + 1
		t = aa
		u = Y
		X = Z
		goto w
	}
b:
	goto a
h:
	aq = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if aq != 0 {
		goto a
	}
	goto i
z:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	o = as
	B = A << 2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(z-at) <= 1048575 {
		goto a
	}
	C = 4
	D = B - C
	if D != 0 {
		o = o + C
		B = D
		goto A
	}
	goto k
l:
	au = *(*int32)(unsafe.Add(a, uint32(j)+80))
	p = au
	F = E << 2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(z-av) <= 1048575 {
		goto a
	}
	G = 4
	H = F - G
	if H != 0 {
		p = p + G
		F = H
		goto B
	}
	goto m
n:
	m.StepsLeft = b - 1
	ax = Fn1535(m, d, d+28)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto z
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto a
q:
	k = I
	goto r
s:
	Q = int32(1) << (uint(P) % 32)
	goto t
e:
	if uint32(v) < 2 {
		goto b
	}
	if v&1 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
D:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = 1
	ad = aH - ac
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != 0 {
		goto E
	}
	l = 0
F:
	if base.B2i32(uint32(l) < 5)|base.B2i32(uint32(int32(uint32(l)>>2)) < uint32(ad)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aK = Fn1135(m, c, int32(uint32(l)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
u:
	aE = *(*int32)(unsafe.Add(a, uint32(N+R)))
	if aE == q {
		v = r
		w = O
		goto e
	}
	goto v
x:
	aF = *(*int32)(unsafe.Add(a, uint32(R+u<<2)))
	if aF == q {
		v = t
		w = X
		goto e
	}
	goto y
C:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG + ab
	goto D
E:
	l = ac << (uint(32-aI) % 32)
	goto F
}
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, t, u, v, f, l, n, w, x, y, z, A, B, o, C int32
	var D, d, p, E, F, G, H, I, g, q, J, K, L, h, N, O int32
	var r, P, e, i, Q int32
	var j, s int64
	_, _ = D, N
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = base.I64_extend_i32_u(l1) | -498216206336
	b = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if k != l0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch t {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if w != 1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if x != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	A = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(z) < uint32(A) {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if B == 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	p = *(*int32)(unsafe.Add(a, uint32(d)+144))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+968))
	if F == 3 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if G != 99 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = I - 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(q) <= uint32(g) {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J+g<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = K - -1048576
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	h = *(*int32)(unsafe.Add(a, uint32(L)+68))
	N = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(h)+1260)), base.Ui32(int32(1))))
	O = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+1276)), uint32(O))
	m.StepsLeft = c - 1
	Fn7353(m, h)
	a = m.M
	c = m.StepsLeft
a:
	j = -541165879296
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = j
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = j
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = base.I64_extend_i32_u(l2) | j
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = s & 4294967295
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(l0)
	r = base.I32_wrap_i64(s)
	if r != 0 {
		goto k
	}
l:
	m.StepsLeft = c
	return
m:
	P = m.G0
	e = P - 1056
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
	Q = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = c - 1
	Fn973(m, Q, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = i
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
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+196))
	f = v
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+196))
	f = u + 1
	goto b
n:
	n = l
	goto o
f:
	m.StepsLeft = c - 1
	y = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto m
	}
	goto g
h:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(o)
	C = *(*int32)(unsafe.Add(a, uint32(b)+252))
	D = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+2284)), base.Ui32(o)))
	goto i
j:
	m.StepsLeft = c - 1
	Fn10874(m, g, q)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(r+48))) = base.I64_extend_i32_u(l0 + 56)
	goto l
}
func Fn1628(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, h, d, A, i, j, B, k, l, C, n, o, p, q, c int32
	var g, D, E, F, G, H int32
	var e, r, s, t, u, v, f, w, x int64
	y = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if h == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 144
	if uint32(A) < uint32(j) {
		goto b
	}
	n = i
	o = j
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	c = n
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	e = *(*int64)(unsafe.Add(a, uint32(g)+288))
	r = 26
	s = *(*int64)(unsafe.Add(a, uint32(g)+280))
	t = 23
	u = s<<(uint(t)%64) ^ s
	v = 17
	f = int64(uint64(e)>>(uint(r)%64)) ^ int64(uint64(u)>>(uint(v)%64)) ^ e ^ u
	*(*int64)(unsafe.Add(a, uint32(g)+280)) = f
	w = e ^ e<<(uint(t)%64)
	x = int64(uint64(w)>>(uint(v)%64)) ^ int64(uint64(f)>>(uint(r)%64)) ^ w ^ f
	*(*int64)(unsafe.Add(a, uint32(g)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = f + x
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = f + e
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(D+16))) = base.I64_extend_i32_u(c + 136)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(E+24))) = base.I64_extend_i32_u(c)
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(F+40))) = -541165879291
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(G+56))) = -541165879265
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(H+80))) = base.I64_extend_i32_u(c + 120)
	m.StepsLeft = b
	return 1
a:
	p = 0
	m.StepsLeft = b - 1
	q = Fn3408(m, y+996, 144, base.B2i32(h != p), p)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		c = q
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	B = Fn3680(m, d)
	a = m.M
	b = m.StepsLeft
	if B != 99 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = k + 144
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(C) < uint32(l) {
		goto a
	}
	n = k
	o = l
	goto c
}
func Fn1699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, U, v, e, w, V, W, f, o, x, y, X, d, z, i, j int32
	var A, B, C, Y, Z, D, p, aa, ab, ac, E, F, G, H, ad, I int32
	var ae, af, ag, l, ah, ai, aj, J, K, g, n, b, L, ak, al, am int32
	var q, N, O, an, ao, ap, aq, ar, as, P, at, au, h, Q, av, aw int32
	var ax, ay, az, r, R, aA, aB, aC, s, aD, aE, aF, k, t, aG int32
	var S, T int64
	_, _ = au, aD
	u = 0
	U = m.G0
	v = 16
	e = U - v
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	w = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	V = 25372728
	W = m.G0
	f = W - v
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if x == w {
		goto h
	}
	d = x
i:
	switch d {
	case 0, 9, 10, 11:
		goto j
	case 1:
		goto k
	case 2, 3, 4:
		i = 0
		j = d
		goto a
	case 5, 6, 7:
		goto l
	default:
	case 13, 14, 15:
		goto m
	case 17, 18, 19:
		goto n
	case 21, 22, 23:
		goto o
	case 25, 26, 27:
		z = d
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aF = m.G0
	k = aF - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8579281
	t = k + 32
	m.StepsLeft = c - 1
	Fn3720(m, t, 8452071, k+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = c - 1
	Fn973(m, aG, 8631474, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = t
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if g != 0 {
		goto r
	}
s:
	m.G0 = e + 16
	m.StepsLeft = c
	return g
a:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	if B == A {
		p = A
		goto e
	}
	C = 0
	Y = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if Y == C {
		p = C
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if Z&128 != 0 {
		goto t
	}
	D = 1
u:
	p = D
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = c - 1
	E = Fn5881(m, l0, V, aa, ab, i, ac)
	a = m.M
	c = m.StepsLeft
	F = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	if E != 0 {
		goto v
	}
	J = G
	K = F
	g = u
w:
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	m.G0 = f + 16
	goto q
l:
	i = 2
	j = d
	goto a
d:
	i = 16
	j = z
	goto a
h:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if 16 < uint32(y) {
		z = 25
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[23]))))
	d = X
	goto i
o:
	i = 12
	j = d
	goto a
n:
	i = 8
	j = d
	goto a
k:
	i = 7
	j = d
	goto a
m:
	i = 6
	j = d
	goto a
j:
	i = 4
	j = d
	goto a
t:
	D = 2
	goto u
v:
	H = 1
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad != 0 {
		l = H
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	if I == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ae == 0 {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if af&16 == 0 {
		l = H
		goto c
	}
f:
	if o == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = ag & 1
c:
	m.StepsLeft = c - 1
	ah = Fn1633(m, l0, (j+p)&255, l, f+12, o)
	a = m.M
	c = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = aj
	K = ai
	g = ah
	goto w
x:
	l = 0
	goto c
r:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 0 {
		goto y
	}
	S = -532575944704
z:
	*(*int64)(unsafe.Add(a, uint32(g+16))) = S
	if n == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if b == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if L != g {
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch ak {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
A:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if an != 1 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if ao != 0 {
		goto b
	}
	if L != 0 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(aq) < uint32(ar) {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if as == 0 {
		goto F
	}
G:
	h = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+144))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+968))
	if aw == 3 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if ax != 99 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+20))
	r = az - 1
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(R) <= uint32(r) {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+r<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(h))) = aB - -1048576
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = *(*int32)(unsafe.Add(a, uint32(aC)+68))
	aD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(s)+1260)), base.Ui32(int32(1))))
	aE = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+1276)), uint32(aE))
	m.StepsLeft = c - 1
	Fn7353(m, s)
	a = m.M
	c = m.StepsLeft
b:
	T = -541165879296
	*(*int64)(unsafe.Add(a, uint32(g+40))) = base.I64_extend_i32_u(l3) | T
	*(*int64)(unsafe.Add(a, uint32(g+32))) = base.I64_extend_i32_u(l2) | T
	goto s
y:
	S = base.I64_extend_i32_u(n) | -489626271744
	goto z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	N = 1
	if uint32(q) <= uint32(N) {
		goto I
	}
	O = q
J:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = O
	goto b
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+196))
	q = am
	goto g
C:
	al = *(*int32)(unsafe.Add(a, uint32(b)+196))
	q = al + 1
	goto g
I:
	O = N
	goto J
D:
	m.StepsLeft = c - 1
	ap = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if ap == 0 {
		goto p
	}
	goto E
F:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(P)
	at = *(*int32)(unsafe.Add(a, uint32(b)+252))
	au = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(at)+2284)), base.Ui32(P)))
	goto G
H:
	m.StepsLeft = c - 1
	Fn10874(m, r, R)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var b, F, G, d, o, H, I, p, q, J, g, r, f, s, h, i int32
	var t, u, v, w, K, x, y, z, A, j, k, l, B, L, C, D int32
	var E, n, N, c int32
	var O int64
	b = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if F == b {
		c = b
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if G == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = l1 & 7
	if o != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = 192
	if I&p == p {
		goto f
	}
	q = 20
g:
	J = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	g = J
b:
	r = g * -1640531527
	if uint32(r) <= 1 {
		goto h
	}
	f = r & -2
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	h = int32(uint32(f) >> (uint(s) % 32))
	i = *(*int32)(unsafe.Add(a, uint32(d+h<<2)))
	if i == 0 {
		c = b
		goto a
	}
	t = 32 - s
	if d != 0 {
		goto j
	}
	u = 0
k:
	v = d + u<<2
	if f == i&-2 {
		goto l
	}
m:
	x = -1
	y = int32(int64(x<<(uint(t)%32)) ^ int64(x))
	z = y & (h + 1)
	A = *(*int32)(unsafe.Add(a, uint32(d+z<<2)))
	if A == 0 {
		c = b
		goto a
	}
	j = 2
	k = A
	l = z
n:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if f == k&-2 {
		goto o
	}
c:
	C = (j + l) & y
	D = *(*int32)(unsafe.Add(a, uint32(d+C<<2)))
	if D != 0 {
		j = j + 1
		k = D
		l = C
		goto n
	}
	c = b
a:
	m.StepsLeft = e
	return c
e:
	if o != 4 {
		g = l1 * -1640531527
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1^4)+8))
	g = H
	goto b
f:
	q = 28
	goto g
h:
	f = -2
	goto i
j:
	u = int32(1) << (uint(t) % 32)
	goto k
d:
	if uint32(E) < 2 {
		c = b
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = int64(*(*uint32)(unsafe.Add(a, uint32(n)+8)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = O | 4294967296
	c = 1
	goto a
l:
	w = v + h*12
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if K == l1 {
		E = i
		n = w
		goto d
	}
	goto m
o:
	B = v + l*12
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if L == l1 {
		E = k
		n = B
		goto d
	}
	goto c
	goto c
}
func Fn1793(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var ax, d, i, v, ay, w, o, az, b, c, x, y, z, A, aA, aB int32
	var aC, B, p, aD, aE, aF, C, aG, aH, q, aI, D, E, F, G, aJ int32
	var aK, r, aL, H, I, J, K, aM, aN, s, aO, L, N, O, t, aP int32
	var P, Q, R, S, aQ, aR, j, aS, T, U, V, aT, W, X, Y, Z int32
	var aU, aV, u, aW, aa, ab, ac, k, aX, ad, ae, af, aY, ag, ah, ai int32
	var aj, aZ, a0, h, a1, ak, al, am, a2, an, ao, ap, a3, aq, ar, as int32
	var at, a4, a5, e, a6, a7, a8, au, f, av, a9, l int32
	var aw, ba float64
	var n int64
	ax = m.G0
	d = ax - 48
	m.G0 = d
	if 256 <= uint32(l1) {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[26])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+l1<<2)+uint32(_consts[27])))
	l = a8
b:
	m.G0 = d + 48
	m.StepsLeft = g
	return l
c:
	m.StepsLeft = g - 1
	f = Fn5978(m, l0, d, au-d)
	a = m.M
	g = m.StepsLeft
	if f == 0 {
		l = f
		goto b
	}
	if base.B2i32(l1 < 0)|base.B2i32(65535 < uint32(l1)) != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av&2048 != 0 {
		goto d
	}
	a9 = l1<<16 | av | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(a9))
d:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	*(*float64)(unsafe.Add(a, uint32(o))) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 10
	l = f
	goto b
f:
	aw = base.F64_convert_i32_s(l1)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int32)(unsafe.Add(a, uint32(i)+892))
	if v == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+888))
	if ay != 10 {
		goto e
	}
	ba = *(*float64)(unsafe.Add(a, uint32(i)+880))
	if base.F64_eq(ba, aw) != 0 {
		l = v
		goto b
	}
e:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(w)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	o = i + 880
	if l1 < w {
		goto g
	}
	b = d
	c = l1
h:
	x = d + 33
	y = x - b
	if y <= 9 {
		goto i
	}
j:
	if uint32(c) <= 999999 {
		goto k
	}
	if uint32(c) <= 99999999 {
		goto l
	}
	u = base.I32_div_u_s(c, int32(100000000))
	if uint32(c) <= 999999999 {
		goto m
	}
	h = 1
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(u<<(uint(h)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(a1)
	ak = c - u*100000000
	al = 1000000
	am = base.I32_div_u_s(ak, al)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(am<<(uint(h)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(a2)
	an = ak - am*al
	ao = 10000
	ap = base.I32_div_u_s(an, ao)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<(uint(h)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a3)
	aq = an - ap*ao
	ar = 65535
	as = 100
	at = base.I32_div_u_s(aq&ar, as)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(h)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a4)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32((aq-at*as)&ar<<(uint(h)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(a5)
	e = b + 10
a:
	au = e
	goto c
g:
	az = 45
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(az)
	b = d | 1
	c = 0 - l1
	goto h
i:
	z = 1
	A = int32(uint32((32-base.I32_clz(c|z))*1233) >> 12)
	aA = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[24])))
	if y < A-base.B2i32(uint32(c) < uint32(aA))+z {
		au = x
		goto c
	}
	goto j
k:
	if uint32(c) <= 9999 {
		goto n
	}
	q = base.I32_div_u_s(c, int32(10000))
	if uint32(c) <= 99999 {
		goto o
	}
	r = 1
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(q<<(uint(r)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aL)
	H = c - q*10000
	I = 65535
	J = 100
	K = base.I32_div_u_s(H&I, J)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(K<<(uint(r)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32((H-K*J)&I<<(uint(r)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aN)
	e = b + 6
	goto a
n:
	if uint32(c) <= 99 {
		goto p
	}
	B = c & 65535
	p = base.I32_div_u_s(B, int32(100))
	if uint32(c) <= 999 {
		goto q
	}
	C = 1
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(C)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32((c-p*100)&65535<<(uint(C)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aH)
	e = b + 4
	goto a
p:
	if !(uint32(c) <= 9) {
		aC = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aC)
		e = b + 2
		goto a
	}
	aB = c | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aB)
	e = b + 1
	goto a
q:
	aD = p | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aD)
	aE = base.I32_rem_u_s(B, int32(100))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aF)
	e = b + 3
	goto a
o:
	aI = q | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	D = base.I32_rem_u_s(c, int32(10000))
	E = 100
	F = base.I32_div_u_s(D, E)
	G = 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(F<<(uint(G)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aJ)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((D-F*E)&65535<<(uint(G)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aK)
	e = b + 5
	goto a
l:
	s = base.I32_div_u_s(c, int32(1000000))
	if !(uint32(c) <= 9999999) {
		j = 1
		aS = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(j)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aS)
		T = c - s*1000000
		U = 10000
		V = base.I32_div_u_s(T, U)
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(j)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aT)
		W = T - V*U
		X = 65535
		Y = 100
		Z = base.I32_div_u_s(W&X, Y)
		aU = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(j)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aU)
		aV = int32(*(*uint16)(unsafe.Add(a, uint32((W-Z*Y)&X<<(uint(j)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aV)
		e = b + 8
		goto a
	}
	aO = s + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aO)
	L = base.I32_rem_u_s(c, int32(1000000))
	N = 10000
	O = base.I32_div_u_s(L, N)
	t = 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(t)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aP)
	P = L - O*N
	Q = 65535
	R = 100
	S = base.I32_div_u_s(P&Q, R)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(t)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32((P-S*R)&Q<<(uint(t)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aR)
	e = b + 7
	goto a
m:
	aW = u | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aW)
	aa = base.I32_rem_u_s(c, int32(100000000))
	ab = 1000000
	ac = base.I32_div_u_s(aa, ab)
	k = 1
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(k)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aX)
	ad = aa - ac*ab
	ae = 10000
	af = base.I32_div_u_s(ad, ae)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(af<<(uint(k)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aY)
	ag = ad - af*ae
	ah = 65535
	ai = 100
	aj = base.I32_div_u_s(ag&ah, ai)
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<(uint(k)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aZ)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32((ag-aj*ai)&ah<<(uint(k)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(a0)
	e = b + 9
	goto a
}
func Fn1799(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, C, j, k, q, f, d, r, e, D, s, E, t, F, u int32
	var G, H, I, J, l, v, K, w, x, g, n, y, o, L, h, i int32
	var z, N, O, A, B, P int32
	var Q int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	C = base.B2i32(uint32(c) < uint32(c-p))
	if uint32(c) < uint32(c-p) {
		goto c
	}
	j = c
d:
	k = 31
	q = l1 >> (uint(k) % 32)
	f = l1 ^ q - q
	Q = *(*int64)(unsafe.Add(a, uint32((base.I32_clz(f|1)^k)<<3)+uint32(_consts[28])))
	d = base.I32_wrap_i64(int64(uint64(Q+base.I64_extend_i32_u(f))>>32)) + int32(uint32(l1)>>(uint(k)%32))
	r = 0
	if base.B2i32(uint32(j) <= uint32(j+d))&base.B2i32(C == r) == r {
		goto e
	}
	t = l0 + 4
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = F - c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if G == 1 {
		goto f
	}
	if uint32(d) <= uint32(u) {
		l = c
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn1106(m, t, d)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	j = 0
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+160))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = D + s
	m.StepsLeft = b - 1
	Fn1069(m, e, 129, 0)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(e)+160))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = E - s
	goto h
a:
	v = l + d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = K + v
	if 100 <= uint32(f) {
		goto i
	}
	h = w
	i = f
j:
	if 10 <= uint32(i) {
		goto k
	}
	A = -1
	B = i | 48
l:
	*(*uint8)(unsafe.Add(a, uint32(h-1))) = uint8(B)
	if l1 < 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return 1
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = J
	goto a
f:
	if uint32(d) <= uint32(u) {
		l = c
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn1105(m, t, d)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
i:
	x = w
	g = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = x - 2
	y = 100
	o = base.I32_div_u_s(g, y)
	L = int32(*(*uint16)(unsafe.Add(a, uint32((g-o*y)<<1)+uint32(_consts[29]))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(L)
	if 9999 < uint32(g) {
		x = n
		g = o
		goto o
	}
	h = n
	i = o
	goto j
k:
	z = i << 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(h-2))) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[30]))))
	A = -2
	B = O
	goto l
m:
	P = 45
	*(*uint8)(unsafe.Add(a, uint32(A+h-1))) = uint8(P)
	goto n
}
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d, b, i, p, q, r, s, t, j, u, v, k, w, x, y int32
	var z, l, n, A, B, C, D, E, f, F, G, g int32
	var o, e int64
	h = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q&16 == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	m.StepsLeft = c - 1
	r = Fn6998(m, l0, d+-56, l2, d+-8)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if s == 0 {
		goto f
	}
	j = 1
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	u = base.B2i32(uint32((base.I32_wrap_i64(int64(uint64(o)>>32))-3)&255) < 2) | int32(uint32(base.I32_wrap_i64(o&2))>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(u)
	g = j
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return g
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + -56 | 4
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	k = d + -40
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	l = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if l != 0 {
		goto g
	}
c:
	m.StepsLeft = c - 1
	A = Fn7007(m, l0, l1, l2, k)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto d
	}
	f = 0
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	g = f
	goto b
f:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(t)
	g = 1
	goto b
d:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	E = int32(uint32(C&8)>>3) & base.B2i32(D != 0)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(E)
	f = 1
	goto e
h:
	m.StepsLeft = c - 1
	B = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, k)
	a = m.M
	c = m.StepsLeft
	if B != 0 {
		goto d
	}
	f = 0
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn1868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	t := m.StepsLeft
	if t < 0 {
		t = base.StepsOut(m, t)
	}
	h := m.M
	var aX, D, af, ag, aY, ah, U, ai, u, aj, ak, E, al, i, am, V int32
	var an, v, ao, ap, F, aq, j, ar, w, W, as, at, X, au, x, av int32
	var aw, n, Y, ax int32
	var G, y, Z, aa, H, ab, ay int64
	var az, aZ, a, aA, a0, aB, I, c, aC, aD, aE, o, ac, p, J, K float64
	var L, aF, e, aG, z, a1, aH, N, d, aI, aJ, aK, q, ad, r, O float64
	var P, Q, aL, f, A, b, ae, a2, aM, aN, R, aO, S, k, aP, aQ float64
	var aR, aS, B, C, aT, T, l, aU, aV, aW, g, s float64
	aX = m.G0
	D = aX - 16
	m.G0 = D
	if l1 == 0 {
		goto i
	}
	af = l2 + 16
	G = *(*int64)(unsafe.Add(h, uint32(af)))
	if uint64(G) <= 18446743536838639615 {
		goto j
	}
	ag = 0
	m.StepsLeft = t - 1
	aY = Fn1672(m, l0, af, D+8)
	h = m.M
	t = m.StepsLeft
	if aY == ag {
		ax = ag
		goto k
	}
	aZ = *(*float64)(unsafe.Add(h, uint32(D)+8))
	a = aZ
l:
	y = base.I64_reinterpret_f64(a)
	ah = base.I32_wrap_i64(int64(uint64(y) >> 32))
	if ah <= 1072693247 {
		goto m
	}
	if 4733283208366391296 <= uint64(y) {
		goto n
	}
	if base.I32_wrap_i64(y)|(ah-1072693248) == 0 {
		s = float64(0)
		goto d
	}
	if 4611686022722355200 <= uint64(y) {
		goto o
	}
	A = base.F64_add(a, float64(-1))
	b = base.F64_add(A, base.F64_sqrt(base.F64_add(base.F64_add(A, A), base.F64_mul(A, A))))
	ae = float64(0)
	H = base.I64_reinterpret_f64(b)
	w = base.I32_wrap_i64(int64(uint64(H) >> 32))
	if w <= 1071284857 {
		goto p
	}
	if uint64(H) < 9218868437227405312 {
		goto q
	}
	g = base.F64_add(b, b)
a:
	s = g
d:
	*(*float64)(unsafe.Add(h, uint32(l2))) = s
r:
	ax = 1
k:
	m.G0 = D + 16
	m.StepsLeft = t
	return ax
i:
	*(*int64)(unsafe.Add(h, uint32(l2))) = 9221120237041090560
	goto r
j:
	if uint64(G) < 18446743528248705024 {
		goto s
	}
	az = base.F64_convert_i32_s(base.I32_wrap_i64(G))
t:
	a = az
	goto l
s:
	az = base.F64_reinterpret_i64(G)
	goto t
m:
	aA = base.F64_sub(a, a)
	s = base.F64_div(aA, aA)
	goto d
n:
	if 9218868437227405312 <= uint64(y) {
		s = base.F64_add(a, a)
		goto d
	}
	Z = base.I64_reinterpret_f64(a)
	U = base.I32_wrap_i64(int64(uint64(Z) >> 32))
	if U <= 1048575 {
		goto u
	}
	I = a
	ai = 0
	u = U
v:
	if 2146435072 <= u {
		goto w
	}
	aj = 20
	ak = 1048575
	E = u & ak
	al = E + 614244
	i = u>>(uint(aj)%32) + ai + int32(uint32(al)>>(uint(aj)%32)) - 1023
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(I)&4294967295|base.I64_extend_i32_u(al&1048576|E^1072693248)<<32), float64(-1))
	am = 2
	if uint32((u+am)&ak) <= uint32(am) {
		goto x
	}
	o = base.F64_div(c, base.F64_add(c, float64(2)))
	ac = base.F64_mul(o, o)
	p = base.F64_mul(ac, ac)
	J = base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(ac, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))
	K = base.F64_convert_i32_s(i)
	if 0 < E-398458|(440401-E) {
		goto y
	}
	if i == 0 {
		goto z
	}
	aF = base.F64_sub(base.F64_mul(K, float64(0.6931471803691238)), base.F64_sub(base.F64_add(base.F64_mul(o, base.F64_sub(c, J)), base.F64_mul(K, float64(-1.9082149292705877e-10))), c))
A:
	e = aF
b:
	s = base.F64_add(e, float64(0.6931471805599453))
	goto d
u:
	if base.I32_wrap_i64(Z)|U&2147483647 == 0 {
		goto B
	}
	if Z < 0 {
		goto C
	}
	aB = base.F64_mul(a, float64(1.8014398509481984e+16))
	I = aB
	ai = -54
	u = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aB)) >> 32))
	goto v
B:
	a0 = *(*float64)(unsafe.Add(h, _consts[31]))
	e = base.F64_div(float64(-1.8014398509481984e+16), a0)
	goto b
C:
	e = base.F64_div(base.F64_sub(a, a), float64(0))
	goto b
w:
	e = base.F64_add(I, I)
	goto b
x:
	if base.F64_eq(c, float64(0)) != 0 {
		goto D
	}
	aD = base.F64_mul(base.F64_mul(c, c), base.F64_add(base.F64_mul(c, float64(-0.3333333333333333)), float64(0.5)))
	if i == 0 {
		goto E
	}
	aE = base.F64_convert_i32_s(i)
	e = base.F64_sub(base.F64_mul(aE, float64(0.6931471803691238)), base.F64_sub(base.F64_add(aD, base.F64_mul(aE, float64(-1.9082149292705877e-10))), c))
	goto b
D:
	if i == 0 {
		aF = float64(0)
		goto A
	}
	aC = base.F64_convert_i32_s(i)
	e = base.F64_add(base.F64_mul(aC, float64(0.6931471803691238)), base.F64_mul(aC, float64(1.9082149292705877e-10)))
	goto b
E:
	e = base.F64_sub(c, aD)
	goto b
y:
	L = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	if i != 0 {
		e = base.F64_sub(base.F64_mul(K, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(L, base.F64_add(base.F64_mul(K, float64(1.9082149292705877e-10)), base.F64_mul(o, base.F64_add(L, J)))), c))
		goto b
	}
	e = base.F64_add(c, base.F64_sub(base.F64_mul(o, base.F64_add(L, J)), L))
	goto b
z:
	e = base.F64_sub(c, base.F64_mul(o, base.F64_sub(c, J)))
	goto b
o:
	aG = float64(-1)
	z = base.F64_add(base.F64_add(a, a), base.F64_div(aG, base.F64_add(a, base.F64_sqrt(base.F64_add(base.F64_mul(a, a), aG)))))
	aa = base.I64_reinterpret_f64(z)
	V = base.I32_wrap_i64(int64(uint64(aa) >> 32))
	if V <= 1048575 {
		goto F
	}
	N = z
	an = 0
	v = V
G:
	if 2146435072 <= v {
		goto H
	}
	ao = 20
	ap = 1048575
	F = v & ap
	aq = F + 614244
	j = v>>(uint(ao)%32) + an + int32(uint32(aq)>>(uint(ao)%32)) - 1023
	d = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(N)&4294967295|base.I64_extend_i32_u(aq&1048576|F^1072693248)<<32), float64(-1))
	ar = 2
	if uint32((v+ar)&ap) <= uint32(ar) {
		goto I
	}
	q = base.F64_div(d, base.F64_add(d, float64(2)))
	ad = base.F64_mul(q, q)
	r = base.F64_mul(ad, ad)
	O = base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(ad, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))
	P = base.F64_convert_i32_s(j)
	if 0 < F-398458|(440401-F) {
		goto J
	}
	if j == 0 {
		goto K
	}
	aL = base.F64_sub(base.F64_mul(P, float64(0.6931471803691238)), base.F64_sub(base.F64_add(base.F64_mul(q, base.F64_sub(d, O)), base.F64_mul(P, float64(-1.9082149292705877e-10))), d))
L:
	f = aL
c:
	s = f
	goto d
F:
	if base.I32_wrap_i64(aa)|V&2147483647 == 0 {
		goto M
	}
	if aa < 0 {
		goto N
	}
	aH = base.F64_mul(z, float64(1.8014398509481984e+16))
	N = aH
	an = -54
	v = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aH)) >> 32))
	goto G
M:
	a1 = *(*float64)(unsafe.Add(h, _consts[31]))
	f = base.F64_div(float64(-1.8014398509481984e+16), a1)
	goto c
N:
	f = base.F64_div(base.F64_sub(z, z), float64(0))
	goto c
H:
	f = base.F64_add(N, N)
	goto c
I:
	if base.F64_eq(d, float64(0)) != 0 {
		goto O
	}
	aJ = base.F64_mul(base.F64_mul(d, d), base.F64_add(base.F64_mul(d, float64(-0.3333333333333333)), float64(0.5)))
	if j == 0 {
		goto P
	}
	aK = base.F64_convert_i32_s(j)
	f = base.F64_sub(base.F64_mul(aK, float64(0.6931471803691238)), base.F64_sub(base.F64_add(aJ, base.F64_mul(aK, float64(-1.9082149292705877e-10))), d))
	goto c
O:
	if j == 0 {
		aL = float64(0)
		goto L
	}
	aI = base.F64_convert_i32_s(j)
	f = base.F64_add(base.F64_mul(aI, float64(0.6931471803691238)), base.F64_mul(aI, float64(1.9082149292705877e-10)))
	goto c
P:
	f = base.F64_sub(d, aJ)
	goto c
J:
	Q = base.F64_mul(d, base.F64_mul(d, float64(0.5)))
	if j != 0 {
		f = base.F64_sub(base.F64_mul(P, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(Q, base.F64_add(base.F64_mul(P, float64(1.9082149292705877e-10)), base.F64_mul(q, base.F64_add(Q, O)))), d))
		goto c
	}
	f = base.F64_add(d, base.F64_sub(base.F64_mul(q, base.F64_add(Q, O)), Q))
	goto c
K:
	f = base.F64_sub(d, base.F64_mul(q, base.F64_sub(d, O)))
	goto c
e:
	g = aW
	goto a
f:
	T = base.F64_div(B, base.F64_add(B, float64(2)))
	l = base.F64_mul(T, T)
	aU = base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(0.14798198605116586)), float64(0.15313837699209373))), float64(0.1818357216161805))), float64(0.22222198432149784))), float64(0.2857142874366239))), float64(0.3999999999940942))), float64(0.6666666666666735)))
	if Y == 0 {
		goto Q
	}
	aV = base.F64_convert_i32_s(Y)
	aW = base.F64_sub(base.F64_mul(aV, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(C, base.F64_add(base.F64_add(aT, base.F64_mul(aV, float64(1.9082149292705877e-10))), base.F64_mul(T, base.F64_add(C, aU)))), B))
	goto e
g:
	x = au & 1048575
	if uint32(x) <= 434333 {
		goto R
	}
	av = int32(uint32(1048576-x) >> 2)
	aw = x | 1071644672
	n = X - 1022
S:
	k = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(aw)<<32|ay&4294967295), float64(-1))
	aP = base.F64_mul(k, base.F64_mul(k, float64(0.5)))
	if av != 0 {
		B = k
		Y = n
		C = aP
		aT = S
		goto f
	}
	if base.F64_eq(k, float64(0)) != 0 {
		goto T
	}
	aR = base.F64_mul(aP, base.F64_add(base.F64_mul(k, float64(-0.6666666666666666)), float64(1)))
	if n == 0 {
		goto U
	}
	aS = base.F64_convert_i32_s(n)
	g = base.F64_sub(base.F64_mul(aS, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(aR, base.F64_add(S, base.F64_mul(aS, float64(1.9082149292705877e-10)))), k))
	goto a
V:
	X = int32(uint32(w) >> 20)
	au = w
	S = ae
	ay = H
	goto g
h:
	aN = float64(1)
	R = base.F64_add(b, aN)
	ab = base.I64_reinterpret_f64(R)
	at = base.I32_wrap_i64(ab >> 52)
	if 1023 < at {
		goto W
	}
	aO = base.F64_sub(b, base.F64_add(R, float64(-1)))
X:
	X = at
	au = base.I32_wrap_i64(int64(uint64(ab) >> 32))
	S = base.F64_div(aO, R)
	ay = ab
	goto g
q:
	if 4845873199050653695 < uint64(H) {
		goto V
	}
	goto h
Y:
	if 3218259651 < uint32(w-1) {
		goto h
	}
	B = b
	Y = 0
	C = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	aT = ae
	goto f
p:
	W = w & 2147483647
	if 1072693248 <= uint32(W) {
		goto Z
	}
	if 1042284543 < uint32(W) {
		goto Y
	}
	as = 0
	if base.B2i32(base.F64_gt(base.F64_add(b, float64(1.8014398509481984e+16)), float64(0)) == as)|base.B2i32(1016070144 <= uint32(W)) == as {
		goto aa
	}
	g = base.F64_add(b, base.F64_mul(base.F64_mul(b, b), float64(-0.5)))
	goto a
Z:
	if base.F64_eq(b, float64(-1)) == 0 {
		aM = base.F64_sub(b, b)
		g = base.F64_div(aM, aM)
		goto a
	}
	a2 = *(*float64)(unsafe.Add(h, _consts[32]))
	g = base.F64_div(float64(-1.8014398509481984e+16), a2)
	goto a
aa:
	g = b
	goto a
W:
	aO = base.F64_add(base.F64_sub(b, R), aN)
	goto X
R:
	av = x
	aw = x | 1072693248
	n = X - 1023
	goto S
T:
	if n == 0 {
		aW = ae
		goto e
	}
	aQ = base.F64_convert_i32_s(n)
	g = base.F64_add(base.F64_mul(aQ, float64(0.6931471803691238)), base.F64_add(S, base.F64_mul(aQ, float64(1.9082149292705877e-10))))
	goto a
U:
	g = base.F64_sub(k, aR)
	goto a
Q:
	g = base.F64_sub(B, base.F64_sub(C, base.F64_mul(T, base.F64_add(C, aU))))
	goto a
}
func Fn1896(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, L, b, N, i, O, d, j, P, Q, R, S, T, n, e, o int32
	var U, V, p, q, r, W, s, X, Y, Z, t, u, v, f, w, x int32
	var y, k, aa, z, A, B, C, ab, ac, ad, D, l, E, ae, af, F int32
	var G, ag, ah, H, g, ai, aj, I, J, K int32
	h = 0
	L = m.G0
	b = L - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	N = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	i = b + 4
	O = m.G0
	d = O - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	if j == h {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q+56)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if j != S {
		goto b
	}
	m.StepsLeft = c - 1
	T = Fn5435(m, l0, i)
	a = m.M
	c = m.StepsLeft
	f = T
e:
	m.G0 = d + 16
	w = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if f != 0 {
		goto f
	}
	I = h
	J = x
	K = w
g:
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	m.G0 = b + 32
	m.StepsLeft = c
	return I
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if n == 45 {
		goto i
	}
	e = n
j:
	if base.B2i32(28 <= uint32(e))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(e)%32))&1 == 0) != 0 {
		goto h
	}
	o = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	V = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[33])))
	m.StepsLeft = c - 1
	p = Fn5881(m, l0, 25377512, U, j, V, o)
	a = m.M
	c = m.StepsLeft
	q = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	if p != 0 {
		goto k
	}
	t = o
	u = r
	v = q
l:
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	f = t
	goto e
i:
	e = 2
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	s = 0
	m.StepsLeft = c - 1
	X = Fn1633(m, l0, e, base.B2i32(W != s), d+12, s)
	a = m.M
	c = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = X
	u = Z
	v = Y
	goto l
f:
	y = b + 28
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if z != 1 {
		goto m
	}
	m.StepsLeft = c - 1
	ac = Fn5031(m, l0, b+28, b+4)
	a = m.M
	c = m.StepsLeft
	if ac != 0 {
		goto c
	}
	g = 0
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = g
	J = aj
	K = ai
	goto g
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if E&16384 != 0 {
		g = D
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	G = 31
	m.StepsLeft = c - 1
	ag = Fn5878(m, l0, y, E|16384, af, int32(uint32(F)>>6)&(F<<27>>(uint(G)%32))&G)
	a = m.M
	c = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag != 0 {
		goto n
	}
	H = 0
o:
	g = H
	goto a
d:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ad)
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if A&128 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	C = 31
	m.StepsLeft = c - 1
	ab = Fn5878(m, l0, y, A|128, z, int32(uint32(B)>>6)&(B<<27>>(uint(C)%32))&C)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto d
	}
	g = 0
	goto a
n:
	H = ah
	goto o
}
func Fn1904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, f, y, z, A, n, B, C, D, i, E, F, G, H, I int32
	var g, J, K, d, o, p, q, j, L, e, r, s, t, u, k, N int32
	var h, O, P, l, Q, R, S int32
	var v, T, w int64
	_, _, _ = C, F, Q
	x = m.G0
	c = x - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	if f != 0 {
		y = 8429958
		z = 8446541
		A = c + 28
		n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
		B = *(*int32)(unsafe.Add(a, uint32(f)))
		if uint32(B) <= uint32(n) {
			m.StepsLeft = b - 1
			Fn5250(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		C = 4
		D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
		i = D + n*40
		E = 0
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(y))
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+4)), uint32(z))
		F = 8
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(A))
		G = 1376401
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+32)), uint32(G))
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+24)), uint32(E))
		H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
		I = H + 1
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(I))
	} else {
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 12
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	if l1 == g {
		K = m.G0
		d = K - 144
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
		o = d + 96
		m.StepsLeft = b - 1
		Fn1068(m, o, d+32)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
		p = d + 48
		m.StepsLeft = b - 1
		Fn1068(m, p, d+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8637602
		*(*int32)(unsafe.Add(a, uint32(d))) = 8446534
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
		m.StepsLeft = b - 1
		Fn1069(m, l0, 2, d)
		a = m.M
		b = m.StepsLeft
		m.G0 = d + 144
		h = g
	} else {
		q = l2 + 16
		v = *(*int64)(unsafe.Add(a, uint32(q)))
		if v&-4294967296 != -498216206336 {
			m.StepsLeft = b - 1
			j = Fn6416(m, l0, 1, q, 25355324)
			a = m.M
			b = m.StepsLeft
			if j == 0 {
				h = g
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8427096
				*(*int32)(unsafe.Add(a, uint32(c))) = j
				m.StepsLeft = b - 1
				Fn11038(m, l0, 53, c, 3)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
				h = g
			}
		} else {
			*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(v)
			if l1 == 1 {
				L = m.G0
				e = L - 144
				m.G0 = e
				*(*int32)(unsafe.Add(a, uint32(e)+32)) = 2
				r = e + 96
				m.StepsLeft = b - 1
				Fn1068(m, r, e+32)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
				s = e + 48
				m.StepsLeft = b - 1
				Fn1068(m, s, e+16)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8452466
				*(*int32)(unsafe.Add(a, uint32(e))) = 8446534
				*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
				m.StepsLeft = b - 1
				Fn1069(m, l0, 2, e)
				a = m.M
				b = m.StepsLeft
				m.G0 = e + 144
				h = g
			} else {
				t = 0
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(t)
				u = 24
				m.StepsLeft = b - 1
				k = Fn1828(m, l0, c+u, l2+u, c+15)
				a = m.M
				b = m.StepsLeft
				if k == t {
					h = k
				} else {
					T = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
					if N != 0 {
						w = -532575944704
					} else {
						w = T | -498216206336
					}
					*(*int64)(unsafe.Add(a, uint32(l2))) = w
					h = k
				}
			}
		}
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l != 0 {
		Q = 8
		R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
		S = R - 1
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(S))
	} else {
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return h
}
func Fn1906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, d, t, u, v, n, w, x, y, e, z, A, B, C, D int32
	var f, o, E, F, g, p, q, G, H, I, h, i, j, k, J, K int32
	var L int32
	var l, r int64
	_, _, _ = x, A, J
	s = m.G0
	b = s - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
c:
	if l1 != 0 {
		goto d
	}
	f = 8637704
e:
	l = *(*int64)(unsafe.Add(a, uint32(f)))
	r = l & -4294967296
	if r == -498216206336 {
		goto f
	}
	if l&-17179869184 == -532575944704 {
		goto g
	}
	m.StepsLeft = c - 1
	F = Fn6871(m, l0, f)
	a = m.M
	c = m.StepsLeft
	g = F
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	p = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if g == 0 {
		goto i
	}
	m.StepsLeft = c - 1
	G = Fn1832(m, l0, b+24, 120, l2)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = H
	i = G
	j = I
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k != 0 {
		goto j
	}
k:
	m.G0 = b + 32
	m.StepsLeft = c
	return i
b:
	t = 8429958
	u = 8441547
	v = b + 28
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) <= uint32(n) {
		goto l
	}
m:
	x = 4
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	e = y + n*40
	z = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(t))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(u))
	A = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(v))
	B = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(z))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	D = C + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+8)), uint32(D))
	goto c
l:
	m.StepsLeft = c - 1
	Fn5250(m, d)
	a = m.M
	c = m.StepsLeft
	goto m
d:
	f = l2 + 16
	goto e
f:
	g = base.I32_wrap_i64(l)
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if r == -532575944704 {
		goto n
	}
	o = 8529440
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	h = l0 + 12
	i = 0
	j = E
	goto a
n:
	o = 8480040
	goto o
i:
	h = p
	i = 0
	j = q
	goto a
j:
	J = 8
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	L = K - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(L))
	goto k
}
func Fn1987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, z, A, o, B, C, D, E, g, F, G, H, I, J, K int32
	var d, h, L, c, N, O, i, e, P, Q, l, R, S, p, T, q int32
	var j, U, r, s, V, n, t, W, X, Y, u, v, Z, aa, ab, k int32
	var ac, ad, ae int32
	var w, x, af, ag int64
	y = m.G0
	f = y - 16
	m.G0 = f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1292)))
	if z == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+33)))
	if B == 1 {
		goto f
	}
g:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(D)
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return 1
e:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(A)
	goto a
h:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	if w&-4294967296 != -498216206336 {
		goto i
	}
	g = base.I32_wrap_i64(w)
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 25380976 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if s&1 == 0 {
		goto k
	}
	n = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	W = *(*int32)(unsafe.Add(a, uint32(t+1080)))
	if W != 0 {
		k = n
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(X+56)))
	u = *(*int32)(unsafe.Add(a, uint32(Y)+516))
	if u == 0 {
		k = n
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if u != aa {
		k = n
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	k = base.B2i32(ab&15 == 0)
b:
	if k == 0 {
		goto l
	}
	if s&2 == 0 {
		goto m
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ae)
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if C == 0 {
		goto h
	}
	goto g
i:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(E)
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -523986010112
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	K = *(*int32)(unsafe.Add(a, uint32(J)+1772))
	d = f + 8
	h = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(h)
	m.StepsLeft = b - 1
	N = Fn6859(m, l0, g, K, c+12, c)
	a = m.M
	b = m.StepsLeft
	if N == h {
		j = h
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O == 0 {
		goto n
	}
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	i = base.I32_wrap_i64(x)
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch base.I32_wrap_i64(int64(uint64(x)>>32))&255 - 3 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if i&24 != 0 {
		j = h
		goto c
	}
	l = int32(uint32(i) >> 8)
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	p = int32(uint32(S)>>6) & 31
	if uint32(l) < uint32(p) {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = T + (l-p)<<3
r:
	ag = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ag
d:
	j = 1
c:
	m.G0 = c + 16
	if j != 0 {
		goto s
	}
	r = 0
t:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(r)
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = -523986010112
	goto d
p:
	m.StepsLeft = b - 1
	Q = Fn6155(m, e, i, d)
	a = m.M
	b = m.StepsLeft
	j = Q
	goto c
o:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int64)(unsafe.Add(a, uint32(P+i<<3)))
	*(*int64)(unsafe.Add(a, uint32(d))) = af
	goto d
q:
	q = e + l<<3 + 16
	goto r
s:
	m.StepsLeft = b - 1
	U = Fn1956(m, d)
	a = m.M
	b = m.StepsLeft
	r = U ^ 1
	goto t
k:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(V)
	goto a
l:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ac)
	goto a
m:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ad)
	goto a
}
func Fn1994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, d, t, u, v, k, w, x, y, e, z, A, B, C, D int32
	var f, l, E, n, F, o, p, q, G, H, I, g, h, i, j, J int32
	var K, L int32
	var r int64
	_, _, _ = x, A, J
	s = m.G0
	b = s - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		t = 8425329
		u = 8431020
		v = b + 28
		k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
		w = *(*int32)(unsafe.Add(a, uint32(d)))
		if uint32(w) <= uint32(k) {
			m.StepsLeft = c - 1
			Fn5250(m, d)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		x = 4
		y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
		e = y + k*40
		z = 0
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(t))
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(u))
		A = 8
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(v))
		B = 1376401
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(B))
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(z))
		C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
		D = C + 1
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+8)), uint32(D))
	} else {
	}
	if l1 != 0 {
		f = l2 + 16
	} else {
		f = 8637704
	}
	r = *(*int64)(unsafe.Add(a, uint32(f)))
	if r&-4294967296 != -498216206336 {
		l = 0
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
		m.StepsLeft = c - 1
		E = Fn6542(m, l0, f, b+16)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8431012
		*(*int32)(unsafe.Add(a, uint32(b))) = 8537657
		m.StepsLeft = c - 1
		Fn11038(m, l0, 56, b, 2)
		a = m.M
		c = m.StepsLeft
		n = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		if n != 0 {
			m.StepsLeft = c - 1
			Fn1062(m, n)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
		g = l0 + 12
		h = l
		i = F
	} else {
		o = l0 + 12
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
		p = base.I32_wrap_i64(r)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
		q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
		if p == 0 {
			g = o
			h = 0
			i = q
		} else {
			m.StepsLeft = c - 1
			G = Fn1832(m, l0, b+24, 56, l2)
			a = m.M
			c = m.StepsLeft
			H = *(*int32)(unsafe.Add(a, uint32(b)+16))
			I = *(*int32)(unsafe.Add(a, uint32(b)+20))
			g = H
			h = G
			i = I
		}
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j != 0 {
		J = 8
		K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
		L = K - 1
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(L))
	} else {
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return h
}
func Fn2004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var ao, h, n, e, d, r, s, t, ap, u, v, aq, w, x, ar, y int32
	var z, as, A, B, at, C, D, au, E, F, av, G, H, aw, I, J int32
	var ax, K, L, ay, N, O, az, P, Q, aA, R, S, aB, T, U, aC int32
	var V, W, X, Y, Z, aa, ab, i, b, c, ac, j, ad, ae, af, ag int32
	var o, aD, aE, aF, ah, ai, k, p, g, aj, q, aG, aH, aI, ak, al int32
	var am, l, an int32
	ao = m.G0
	h = ao - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		l = l2
		goto f
	}
	if l3 != l4 {
		goto i
	}
	k = l2
	p = l0 + l2<<1
j:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	if g == 223 {
		l = k
		goto f
	}
	aj = base.I32_extend8_s(g)
	if aj < 0 {
		goto k
	}
	if uint32((aj-97)&255) < 26 {
		goto l
	}
	ak = g
m:
	al = ak
n:
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(al)
	am = k + 1
	if l3 != am {
		k = am
		p = p + 2
		goto j
	}
o:
	l = l3
f:
	m.G0 = h + 16
	if uint32(l) < uint32(l3) {
		goto p
	}
	an = l3
q:
	m.StepsLeft = f
	return an
i:
	n = l2
r:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if e == 223 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = base.I32_extend8_s(e)
	if 0 <= af {
		goto t
	}
	o = 6
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(o)%32)))+uint32(_consts[35]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e&63|aD<<(uint(o)%32))+uint32(_consts[36]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE*o)+uint32(_consts[37]))))
	ah = aF + e
u:
	*(*uint16)(unsafe.Add(a, uint32(l0+ae<<1))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae + 1
v:
	ai = n + 1
	if l3 != ai {
		n = ai
		goto r
	}
	goto o
s:
	d = h + 12
	r = 83
	if e <= 1414 {
		goto w
	}
	switch e - 7830 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 187, 189, 191, 193, 194, 195, 196, 197, 198, 199, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 282, 283, 287, 290, 291, 292, 293, 295, 296, 297, 298, 299, 303, 306, 307, 308, 309, 311, 312, 313, 314, 315, 318, 319, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 335, 338, 339, 340, 341, 342, 343, 344, 345, 346, 347, 351, 354, 355, 356, 357:
		goto b
	case 186:
		goto C
	case 188:
		goto D
	case 190:
		goto E
	case 192:
		goto F
	case 234, 242:
		goto G
	case 235, 243:
		goto H
	case 236, 244:
		goto I
	case 237, 245:
		goto J
	case 238, 246:
		goto K
	case 239, 247:
		goto L
	case 240, 248:
		goto M
	case 241, 249:
		goto N
	case 250, 258:
		goto O
	case 251, 259:
		goto P
	case 252, 260:
		goto Q
	case 253, 261:
		goto R
	case 254, 262:
		goto S
	case 255, 263:
		goto T
	case 256, 264:
		goto U
	case 257, 265:
		goto V
	case 266, 274:
		goto W
	case 267, 275:
		goto X
	case 268, 276:
		goto Y
	case 269, 277:
		goto Z
	case 270, 278:
		goto aa
	case 271, 279:
		goto ab
	case 272, 280:
		goto ac
	case 273, 281:
		goto ad
	case 284:
		goto ae
	case 285, 294:
		goto af
	case 286:
		goto ag
	case 288:
		goto ah
	case 289:
		goto ai
	case 300:
		goto aj
	case 301, 310:
		goto ak
	case 302:
		goto al
	case 304:
		goto am
	case 305:
		goto an
	case 316:
		goto ao
	case 317:
		goto ap
	case 320:
		goto aq
	case 321:
		goto ar
	case 332:
		goto as
	case 333:
		goto at
	case 334:
		goto au
	case 336:
		goto av
	case 337:
		goto aw
	case 348:
		goto ax
	case 349, 358:
		goto ay
	case 350:
		goto az
	case 352:
		goto aA
	case 353:
		goto aB
	default:
	}
	switch e - 64256 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5, 6:
		goto aH
	case 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto b
	case 19:
		goto aI
	case 20:
		goto aJ
	case 21:
		goto aK
	case 22:
		goto aL
	case 23:
		goto aM
	default:
	}
	if e != 1415 {
		goto b
	}
	b = 1362
	c = 1333
a:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + j
	*(*uint16)(unsafe.Add(a, uint32(l0+ac<<(uint(j)%32)))) = uint16(c)
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + j
	*(*uint16)(unsafe.Add(a, uint32(l0+ad<<(uint(j)%32)))) = uint16(b)
b:
	goto v
c:
	b = 769
	c = 776
	goto a
e:
	b = 921
	c = 834
	goto a
g:
	b = 768
	c = 776
	goto a
h:
	b = 834
	c = 776
	goto a
d:
	b = i
	c = 1348
	goto a
aM:
	i = 1341
	goto d
aL:
	b = 1350
	c = 1358
	goto a
aK:
	i = 1339
	goto d
aJ:
	i = 1333
	goto d
aI:
	i = 1350
	goto d
aH:
	b = 84
	c = r
	goto a
aG:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + aa
	ab = 70
	*(*uint16)(unsafe.Add(a, uint32(l0+Z<<(uint(aa)%32)))) = uint16(ab)
	b = 76
	c = ab
	goto a
aF:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = W + X
	Y = 70
	*(*uint16)(unsafe.Add(a, uint32(l0+W<<(uint(X)%32)))) = uint16(Y)
	b = 73
	c = Y
	goto a
aE:
	b = 76
	c = 70
	goto a
aD:
	b = 73
	c = 70
	goto a
aC:
	V = 70
	b = V
	c = V
	goto a
aB:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T + U
	aC = 937
	*(*uint16)(unsafe.Add(a, uint32(l0+T<<(uint(U)%32)))) = uint16(aC)
	goto e
aA:
	b = 834
	c = 937
	goto a
az:
	b = 921
	c = 911
	goto a
ay:
	b = 921
	c = 937
	goto a
ax:
	b = 921
	c = 8186
	goto a
aw:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R + S
	aB = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+R<<(uint(S)%32)))) = uint16(aB)
	goto h
av:
	b = 834
	c = 933
	goto a
au:
	b = 787
	c = 929
	goto a
at:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P + Q
	aA = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+P<<(uint(Q)%32)))) = uint16(aA)
	goto c
as:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + O
	az = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+N<<(uint(O)%32)))) = uint16(az)
	goto g
ar:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K + L
	ay = 921
	*(*uint16)(unsafe.Add(a, uint32(l0+K<<(uint(L)%32)))) = uint16(ay)
	goto h
aq:
	b = 834
	c = 921
	goto a
ap:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I + J
	ax = 921
	*(*uint16)(unsafe.Add(a, uint32(l0+I<<(uint(J)%32)))) = uint16(ax)
	goto c
ao:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G + H
	aw = 921
	*(*uint16)(unsafe.Add(a, uint32(l0+G<<(uint(H)%32)))) = uint16(aw)
	goto g
an:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E + F
	av = 919
	*(*uint16)(unsafe.Add(a, uint32(l0+E<<(uint(F)%32)))) = uint16(av)
	goto e
am:
	b = 834
	c = 919
	goto a
al:
	b = 921
	c = 905
	goto a
ak:
	b = 921
	c = 919
	goto a
aj:
	b = 921
	c = 8138
	goto a
ai:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C + D
	au = 913
	*(*uint16)(unsafe.Add(a, uint32(l0+C<<(uint(D)%32)))) = uint16(au)
	goto e
ah:
	b = 834
	c = 913
	goto a
ag:
	b = 921
	c = 902
	goto a
af:
	b = 921
	c = 913
	goto a
ae:
	b = 921
	c = 8122
	goto a
ad:
	b = 921
	c = 8047
	goto a
ac:
	b = 921
	c = 8046
	goto a
ab:
	b = 921
	c = 8045
	goto a
aa:
	b = 921
	c = 8044
	goto a
Z:
	b = 921
	c = 8043
	goto a
Y:
	b = 921
	c = 8042
	goto a
X:
	b = 921
	c = 8041
	goto a
W:
	b = 921
	c = 8040
	goto a
V:
	b = 921
	c = 7983
	goto a
U:
	b = 921
	c = 7982
	goto a
T:
	b = 921
	c = 7981
	goto a
S:
	b = 921
	c = 7980
	goto a
R:
	b = 921
	c = 7979
	goto a
Q:
	b = 921
	c = 7978
	goto a
P:
	b = 921
	c = 7977
	goto a
O:
	b = 921
	c = 7976
	goto a
N:
	b = 921
	c = 7951
	goto a
M:
	b = 921
	c = 7950
	goto a
L:
	b = 921
	c = 7949
	goto a
K:
	b = 921
	c = 7948
	goto a
J:
	b = 921
	c = 7947
	goto a
I:
	b = 921
	c = 7946
	goto a
H:
	b = 921
	c = 7945
	goto a
G:
	b = 921
	c = 7944
	goto a
F:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A + B
	at = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+A<<(uint(B)%32)))) = uint16(at)
	b = 834
	c = 787
	goto a
E:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y + z
	as = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+y<<(uint(z)%32)))) = uint16(as)
	b = 769
	c = 787
	goto a
D:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w + x
	ar = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+w<<(uint(x)%32)))) = uint16(ar)
	b = 768
	c = 787
	goto a
C:
	b = 787
	c = 933
	goto a
B:
	b = 702
	c = 65
	goto a
A:
	b = 778
	c = 89
	goto a
z:
	b = 778
	c = 87
	goto a
y:
	b = 776
	c = 84
	goto a
x:
	b = 817
	c = 72
	goto a
aN:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u + v
	aq = 921
	*(*uint16)(unsafe.Add(a, uint32(l0+u<<(uint(v)%32)))) = uint16(aq)
	goto c
aO:
	b = 780
	c = 74
	goto a
w:
	if e <= 495 {
		goto aP
	}
	if e == 496 {
		goto aO
	}
	if e == 912 {
		goto aN
	}
	if e != 944 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s + t
	ap = 933
	*(*uint16)(unsafe.Add(a, uint32(l0+s<<(uint(t)%32)))) = uint16(ap)
	goto c
aP:
	if e == 223 {
		b = 83
		c = r
		goto a
	}
	if e != 329 {
		goto b
	}
	b = 78
	c = 700
	goto a
t:
	if uint32((af-97)&255) < 26 {
		goto aQ
	}
	ag = e
aR:
	ah = ag
	goto u
aQ:
	ag = e - 32
	goto aR
k:
	q = 6
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(q)%32)))+uint32(_consts[35]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g&63|aG<<(uint(q)%32))+uint32(_consts[36]))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH*q)+uint32(_consts[37]))))
	al = aI + g
	goto n
l:
	ak = g - 32
	goto m
p:
	an = l
	goto q
}
func Fn2067(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w int32
	var x, e, y, z, f, A int64
	_, _, _ = o, s, w
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if h == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		y = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == y {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	z = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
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
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		A = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == A {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+12))
		m.StepsLeft = c - 1
		o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, 8505056)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l1)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+12))
		m.StepsLeft = c - 1
		s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, 8499449)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l1)))
		v = *(*int32)(unsafe.Add(a, uint32(u)+12))
		m.StepsLeft = c - 1
		w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+40, 8425557)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn2208(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	e := m.M
	var l int64
	var b, n, d, g, h, o, p, q, r, s, t, u, c, v, w, f int32
	var i, j, x, y, z, A, k, B, C, E, D int32
	l = *(*int64)(unsafe.Add(e, uint32(l1)))
	b = base.I32_wrap_i64(l)
	if b != 0 {
		goto e
	}
f:
	E = 1
	*(*uint8)(unsafe.Add(e, uint32(l0)+2)) = uint8(E)
	m.StepsLeft = a
	return
a:
	D = 0
	*(*uint8)(unsafe.Add(e, uint32(l0)+1)) = uint8(D)
	*(*uint8)(unsafe.Add(e, uint32(l0)+2)) = uint8(D)
	m.StepsLeft = a
	return
e:
	n = base.I32_wrap_i64(int64(uint64(l) >> 32))
	d = 0
	g = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(d+n))))
	if uint32((h&223-65)&255) < 26 {
		p = 1
		goto b
	}
	if uint32((h-48)&255) < 10 {
		p = 2
		goto b
	}
	if base.B2i32(d == 0)|base.B2i32(h != 45) != 0 {
		goto a
	}
	o = d + 1
	if uint32(o) < uint32(b) {
		s = d
		t = o
		u = g
		goto c
	}
	goto a
d:
	goto f
c:
	if uint32(s-3) <= 5 {
		goto h
	}
	C = u
i:
	if C&255 != 0 {
		goto a
	}
	goto d
j:
	s = b
	t = b + 1
	u = q
	goto c
b:
	q = p | g
	r = d + 1
	if b != r {
		d = r
		g = q
		goto g
	}
	goto j
h:
	c = t
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) <= uint32(c) {
		goto d
	}
	v = b - c
	w = 0
	f = w
	i = w
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(e, uint32(f+(c+n)))))
	if uint32((j&223-65)&255) < 26 {
		goto m
	}
	if 10 <= uint32((j-48)&255) {
		goto n
	}
	x = 2
o:
	y = x | i
	z = f + 1
	if v != z {
		f = z
		i = y
		goto l
	}
	k = v
	B = y
p:
	if uint32(k-3) < 6 {
		c = k + c + 1
		goto k
	}
	C = B
	goto i
n:
	A = f + c
	if base.B2i32(j != 45)|base.B2i32(uint32(A) <= uint32(c))|base.B2i32(uint32(b) <= uint32(A+1)) != 0 {
		goto a
	}
	k = f
	B = i
	goto p
m:
	x = 1
	goto o
}
func Fn2368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, g, x, y, Y, Z, d, z, l, aa, A, h, B, C, D int32
	var n, ab, E, F, G, j, o, p, q, H, I, J, r, K, s, L int32
	var N, t, u, O, P, v, Q, w, R, e, f, ac, ad, ae, S, T int32
	var af, ag, k, ah, ai, aj int32
	var U, V, W, ak, i, al, am, an int64
	_ = ai
	X = m.G0
	c = X - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x != 0 {
		goto f
	}
	y = 8637704
g:
	U = *(*int64)(unsafe.Add(a, uint32(y)))
	V = U & -4294967296
	if V == -498216206336 {
		goto c
	}
	if V == -485331304448 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(g-16))) = -515396075520
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
j:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = *(*int32)(unsafe.Add(a, uint32(g-8)))
	W = *(*int64)(unsafe.Add(a, uint32(Z+16)))
	if W&-4294967296 == -523986010112 {
		goto b
	}
	d = base.I32_wrap_i64(W)
	if d == 0 {
		goto b
	}
	if x == 0 {
		goto j
	}
	ak = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	z = c + 8
	l = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aa == l {
		e = l
		f = l
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(c+16)))
	A = base.I32_wrap_i64(i)
	h = *(*int32)(unsafe.Add(a, uint32(d)+48))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	C = 32 - B
	if h != 0 {
		goto k
	}
	D = 0
l:
	n = h + D<<2
	if i&-4294967296 == -485331304448 {
		goto m
	}
	E = -1640531527
	F = (base.I32_wrap_i64(int64(uint64(i)>>32)) ^ base.I32_rotl(A*E, int32(5))) * E
n:
	G = F * -1640531527
	if uint32(G) <= 1 {
		goto o
	}
	j = G & -2
p:
	o = int32(uint32(j) >> (uint(B) % 32))
	p = n + o<<4
	q = h + o<<2
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H == 0 {
		e = p
		f = q
		goto a
	}
	if j == H&-2 {
		goto q
	}
r:
	I = -1
	J = int32(int64(I<<(uint(C)%32)) ^ int64(I))
	r = J & (o + 1)
	K = n + r<<4
	s = h + r<<2
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if L == 0 {
		e = K
		f = s
		goto a
	}
	N = r
	t = 2
	u = K
	O = L
	P = s
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == O&-2 {
		goto t
	}
u:
	v = (N + t) & J
	Q = n + v<<4
	w = h + v<<2
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if R != 0 {
		N = v
		t = t + 1
		u = Q
		O = R
		P = w
		goto s
	}
	e = Q
	f = w
a:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ae) < 2 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	S = 32
	T = d + S
	m.StepsLeft = b - 1
	Fn2366(m, T, c+24)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ag != 0 {
		goto v
	}
	k = 0
w:
	if uint32(k) < 5 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(int32(uint32(k)>>2)) < uint32(ah) {
		goto e
	}
	m.StepsLeft = b - 1
	ai = Fn2367(m, T, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aj-16))) = -515396075519
	goto d
f:
	y = g
	goto g
h:
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(U))+4))
	if Y != -2 {
		goto c
	}
	goto i
b:
	*(*int64)(unsafe.Add(a, uint32(g-16))) = -515396075520
	goto d
k:
	D = int32(1) << (uint(C) % 32)
	goto l
m:
	ab = *(*int32)(unsafe.Add(a, uint32(A)+8))
	F = ab
	goto n
o:
	j = -2
	goto p
q:
	al = *(*int64)(unsafe.Add(a, uint32(p)))
	if al == i {
		e = p
		f = q
		goto a
	}
	goto r
t:
	am = *(*int64)(unsafe.Add(a, uint32(u)))
	if am == i {
		e = u
		f = P
		goto a
	}
	goto u
v:
	k = int32(1) << (uint(S-af) % 32)
	goto w
}
func Fn2418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, h, q, r, s, A, f, g, i, t, c, d, e, u, j, k int32
	var v, w, x, l, n, y, z, o int32
	var B, C int64
	if l1 != 1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == l0+12 {
		c = f
		d = 16
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		c = f
		d = 1
		goto a
	}
	if 134217727 < uint32(g) {
		goto f
	}
	i = 1
	t = g << 4
	c = f
	d = g<<(uint(i)%32) | base.B2i32(7 < uint32(i<<(uint(0-base.I32_clz(t-i))%32)-t))
a:
	m.StepsLeft = a - 1
	e = Fn1061(m, d<<3)
	b = m.M
	a = m.StepsLeft
	if l0+12 == c {
		goto g
	}
	if e == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if x != 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	o = 1
d:
	m.StepsLeft = a
	return o
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = l1 + p
	if base.B2i32(uint32(h) < uint32(p))|base.B2i32(134217727 < uint32(h)) != 0 {
		o = 0
		goto d
	}
	q = 0
	r = 3
	s = (q - base.I32_clz(h<<(uint(r)%32)-1)) & 31
	if uint32(s) < uint32(r) {
		o = q
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = A
	d = int32(uint32(int32(1)<<(uint(s)%32)) >> 3)
	goto a
f:
	m.StepsLeft = a
	return 0
g:
	if e == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if u == 0 {
		goto c
	}
	j = e
	k = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int64)(unsafe.Add(b, uint32(k)))
	*(*int64)(unsafe.Add(b, uint32(j))) = B
	v = 8
	w = k + v
	if uint32(w) < uint32(c+u<<3) {
		j = j + v
		k = w
		goto k
	}
	goto c
j:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
i:
	l = e
	n = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int64)(unsafe.Add(b, uint32(n)))
	*(*int64)(unsafe.Add(b, uint32(l))) = C
	y = 8
	z = n + y
	if uint32(z) < uint32(c+x<<3) {
		l = l + y
		n = z
		goto l
	}
	goto b
	goto b
}
func Fn2456(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, c, n, g, o, e, p, h, q, i, r, s, t, u int32
	var K, v, w, x, y, z, j, k, l, A, B, L, C, D, E, F int32
	var G, H, N, O, f, P, Q int32
	_ = Q
	I = m.G0
	d = I - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if J == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = -2
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = g * -480352335
	if uint32(o) <= 1 {
		goto c
	}
	e = o & n
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	h = int32(uint32(e) >> (uint(p) % 32))
	q = c + h<<2
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == 0 {
		goto a
	}
	r = 32 - p
	if c != 0 {
		goto e
	}
	s = 0
f:
	t = c + s<<2
	if e == i&-2 {
		goto g
	}
h:
	v = -1
	w = int32(int64(v<<(uint(r)%32)) ^ int64(v))
	x = w & (h + 1)
	y = c + x<<2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto a
	}
	j = 2
	k = x
	l = z
	A = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == l&-2 {
		goto j
	}
k:
	C = (j + k) & w
	D = c + C<<2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		j = j + 1
		k = C
		l = E
		A = D
		goto i
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	e = n
	goto d
e:
	s = int32(1) << (uint(r) % 32)
	goto f
b:
	if uint32(F) < 2 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(H) | base.I64_extend_i32_u(G)<<32
	m.StepsLeft = b - 1
	Fn2547(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 0 {
		goto l
	}
	f = 0
m:
	if uint32(f) < 5 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(int32(uint32(f)>>2)) < uint32(P) {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn2503(m, l0, int32(uint32(f)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	u = t + h<<3
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K == g {
		F = i
		G = q
		H = u
		goto b
	}
	goto h
j:
	B = t + k<<3
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if L == g {
		F = l
		G = A
		H = B
		goto b
	}
	goto k
l:
	f = int32(1) << (uint(32-N) % 32)
	goto m
}
func Fn2467(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, c, n, g, o, e, p, h, q, i, r, s, t, u int32
	var K, v, w, x, y, z, j, k, l, A, B, L, C, D, E, F int32
	var G, H, N, O, f, P, Q int32
	_ = Q
	I = m.G0
	d = I - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if J == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = -2
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = g * -480352335
	if uint32(o) <= 1 {
		goto c
	}
	e = o & n
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	h = int32(uint32(e) >> (uint(p) % 32))
	q = c + h<<2
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == 0 {
		goto a
	}
	r = 32 - p
	if c != 0 {
		goto e
	}
	s = 0
f:
	t = c + s<<2
	if e == i&-2 {
		goto g
	}
h:
	v = -1
	w = int32(int64(v<<(uint(r)%32)) ^ int64(v))
	x = w & (h + 1)
	y = c + x<<2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto a
	}
	j = 2
	k = x
	l = z
	A = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == l&-2 {
		goto j
	}
k:
	C = (j + k) & w
	D = c + C<<2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		j = j + 1
		k = C
		l = E
		A = D
		goto i
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	e = n
	goto d
e:
	s = int32(1) << (uint(r) % 32)
	goto f
b:
	if uint32(F) < 2 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(H) | base.I64_extend_i32_u(G)<<32
	m.StepsLeft = b - 1
	Fn2526(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 0 {
		goto l
	}
	f = 0
m:
	if uint32(f) < 5 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(int32(uint32(f)>>2)) < uint32(P) {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn2466(m, l0, int32(uint32(f)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	u = t + h<<3
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K == g {
		F = i
		G = q
		H = u
		goto b
	}
	goto h
j:
	B = t + k<<3
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if L == g {
		F = l
		G = A
		H = B
		goto b
	}
	goto k
l:
	f = int32(1) << (uint(32-N) % 32)
	goto m
}
func Fn2468(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, c, n, g, o, e, p, h, q, i, r, s, t, u int32
	var K, v, w, x, y, z, j, k, l, A, B, L, C, D, E, F int32
	var G, H, N, O, f, P, Q int32
	_ = Q
	I = m.G0
	d = I - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if J == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = -2
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = g * -480352335
	if uint32(o) <= 1 {
		goto c
	}
	e = o & n
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	h = int32(uint32(e) >> (uint(p) % 32))
	q = c + h<<2
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == 0 {
		goto a
	}
	r = 32 - p
	if c != 0 {
		goto e
	}
	s = 0
f:
	t = c + s<<2
	if e == i&-2 {
		goto g
	}
h:
	v = -1
	w = int32(int64(v<<(uint(r)%32)) ^ int64(v))
	x = w & (h + 1)
	y = c + x<<2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto a
	}
	j = 2
	k = x
	l = z
	A = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == l&-2 {
		goto j
	}
k:
	C = (j + k) & w
	D = c + C<<2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		j = j + 1
		k = C
		l = E
		A = D
		goto i
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	e = n
	goto d
e:
	s = int32(1) << (uint(r) % 32)
	goto f
b:
	if uint32(F) < 2 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(H) | base.I64_extend_i32_u(G)<<32
	m.StepsLeft = b - 1
	Fn2560(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 0 {
		goto l
	}
	f = 0
m:
	if uint32(f) < 5 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(int32(uint32(f)>>2)) < uint32(P) {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn2497(m, l0, int32(uint32(f)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	u = t + h<<3
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K == g {
		F = i
		G = q
		H = u
		goto b
	}
	goto h
j:
	B = t + k<<3
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if L == g {
		F = l
		G = A
		H = B
		goto b
	}
	goto k
l:
	f = int32(1) << (uint(32-N) % 32)
	goto m
}
func Fn2512(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, r, c, h, i, s, t, j, k, u, v, l, d, n int32
	var o, w, x, p, y, z, q int32
	_ = z
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(e)+692))
	g = e + 692
	if f == g {
	} else {
		r = *(*int32)(unsafe.Add(b, uint32(e)+4092))
		if r != 6 {
			c = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				h = *(*int32)(unsafe.Add(b, uint32(c)+12))
				i = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(h)))))
				if i&1 != 0 {
					s = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(h)))))
					t = *(*int32)(unsafe.Add(b, uint32(s&-8)))
					j = t
				} else {
					j = i
				}
				k = *(*int32)(unsafe.Add(b, uint32(j&-1048576)+32))
				u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(k)+8))))
				v = *(*int32)(unsafe.Add(b, uint32(k)+12))
				if u|v == 0 {
					m.StepsLeft = a - 1
					Fn2513(m, c+232, l0)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn2514(m, c+496, l0)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn11110(m, c+584, l0, 8411987)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn2516(m, c+320, l0)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn11110(m, c+408, l0, 8412072)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn2518(m, c+672, l0)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn11110(m, c+760, l0, 8412072)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				l = *(*int32)(unsafe.Add(b, uint32(c)))
				if l != g {
					c = l
					continue
				}
				break
				break
			}
		} else {
			d = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				n = *(*int32)(unsafe.Add(b, uint32(d)+12))
				o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(n)))))
				if o&1 != 0 {
					w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(n)))))
					x = *(*int32)(unsafe.Add(b, uint32(w&-8)))
					p = x
				} else {
					p = o
				}
				y = *(*int32)(unsafe.Add(b, uint32(p&-1048576)+32))
				z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(y)+8))))
				m.StepsLeft = a - 1
				Fn2513(m, d+232, l0)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn2514(m, d+496, l0)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn11110(m, d+584, l0, 8411987)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn2516(m, d+320, l0)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn11110(m, d+408, l0, 8412072)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn2518(m, d+672, l0)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn11110(m, d+760, l0, 8412072)
				b = m.M
				a = m.StepsLeft
				q = *(*int32)(unsafe.Add(b, uint32(d)))
				if q != g {
					d = q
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
func Fn2544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, c, q, J, K, r, s, f, t, L, u, e, g, v, h int32
	var i, w, x, y, j, z, A, k, B, l, n, o, N, C, D, p int32
	var O, E, F, P, G int32
	var H int64
	I = m.G0
	d = I - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	q = base.I32_wrap_i64(H)
	J = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn2547(m, c, d+8)
	a = m.M
	b = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	s = 32 - r
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = -2
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = L * -480352335
	if uint32(u) <= 1 {
		e = t
	} else {
		e = u & t
	}
	g = int32(uint32(e) >> (uint(r) % 32))
	v = 2
	h = f + g<<(uint(v)%32)
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(i) < uint32(v) {
		if f != 0 {
			w = int32(1) << (uint(s) % 32)
		} else {
			w = 0
		}
		C = h
		D = i
		p = f + w<<2 + g<<3
	} else {
		x = -1
		y = g
		j = 1
		z = h
		A = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = 1
			*(*int32)(unsafe.Add(a, uint32(z))) = A | k
			B = *(*int32)(unsafe.Add(a, uint32(c)+16))
			l = (y + j) & int32(int64(x<<(uint(s)%32))^int64(x))
			n = B + l<<2
			o = *(*int32)(unsafe.Add(a, uint32(n)))
			if uint32(k) < uint32(o) {
				y = l
				j = j + k
				z = n
				A = o
				continue
			}
			break
			break
		}
		N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		C = n
		D = o
		p = B + int32(1)<<(uint(32-N)%32)<<2 + l<<3
	}
	if D == 1 {
		O = *(*int32)(unsafe.Add(a, uint32(c)+24))
		E = 1
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = O - E
		F = e | E
	} else {
		F = e
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P + G
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(G)
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn2556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, c, q, J, K, r, s, f, t, L, u, e, g, v, h int32
	var i, w, x, y, j, z, A, k, B, l, n, o, N, C, D, p int32
	var O, E, F, P, G int32
	var H int64
	I = m.G0
	d = I - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	q = base.I32_wrap_i64(H)
	J = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn2560(m, c, d+8)
	a = m.M
	b = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	s = 32 - r
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = -2
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = L * -480352335
	if uint32(u) <= 1 {
		e = t
	} else {
		e = u & t
	}
	g = int32(uint32(e) >> (uint(r) % 32))
	v = 2
	h = f + g<<(uint(v)%32)
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(i) < uint32(v) {
		if f != 0 {
			w = int32(1) << (uint(s) % 32)
		} else {
			w = 0
		}
		C = h
		D = i
		p = f + w<<2 + g<<3
	} else {
		x = -1
		y = g
		j = 1
		z = h
		A = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = 1
			*(*int32)(unsafe.Add(a, uint32(z))) = A | k
			B = *(*int32)(unsafe.Add(a, uint32(c)+16))
			l = (y + j) & int32(int64(x<<(uint(s)%32))^int64(x))
			n = B + l<<2
			o = *(*int32)(unsafe.Add(a, uint32(n)))
			if uint32(k) < uint32(o) {
				y = l
				j = j + k
				z = n
				A = o
				continue
			}
			break
			break
		}
		N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		C = n
		D = o
		p = B + int32(1)<<(uint(32-N)%32)<<2 + l<<3
	}
	if D == 1 {
		O = *(*int32)(unsafe.Add(a, uint32(c)+24))
		E = 1
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = O - E
		F = e | E
	} else {
		F = e
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P + G
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(G)
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn2791(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, J, j, c, K, i, L, N, k, l, n, O, o, p, P, Q int32
	var q, R, d, r, s, t, S, u, v, T, U, w, f, x, y, z int32
	var V, A, B, W, X, C, h, D, E, Y, F, G, Z, H, aa, ab int32
	var I, ac, g, ad, ae int32
	e = 0
	J = m.G0
	j = 16
	c = J - j
	m.G0 = c
	K = 12
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(K)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + j
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	m.StepsLeft = b - 1
	N = Fn2793(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if N == e {
		g = e
		goto a
	}
	k = l0 + 936
	l = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	P = Fn3341(m, k, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		g = e
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	q = Q
d:
	if q != 35 {
		goto e
	}
	R = m.G0
	d = R - 16
	m.G0 = d
	r = l0 + 936
	s = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if s != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	T = Fn3341(m, r, d+14, 2)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	w = U
h:
	if w&255 == 15 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
g:
	h = 0
b:
	m.G0 = d + 16
	if h == 0 {
		g = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if D != 0 {
		goto j
	}
	G = c + 15
	m.StepsLeft = b - 1
	Z = Fn3341(m, k, G, 1)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		g = e
		goto a
	}
	H = G
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aa != 2 {
		goto l
	}
m:
	g = 1
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	m.G0 = c + 16
	m.StepsLeft = b
	return g
c:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = l - n
	O = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	o = (O + n) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(p)
	q = p
	goto d
e:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 309, 0, 1)
	a = m.M
	b = m.StepsLeft
	g = e
	goto a
i:
	f = 0
	m.StepsLeft = b - 1
	x = Fn2780(m, l0, f, l1, 1, f)
	a = m.M
	b = m.StepsLeft
	if x == f {
		h = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	W = Fn3341(m, r, d+15, 2)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		h = f
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	C = X
o:
	if C != 16 {
		goto p
	}
	h = x
	goto b
f:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = s - t
	S = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	u = (S + t) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+u<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(v)
	w = v
	goto h
n:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = y - z
	V = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	A = (V + z) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+A<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(B)
	C = B
	goto o
p:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	h = f
	goto b
j:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = D - E
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	F = (Y + E) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = F
	H = l0 + F<<5 + 624
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ab + I
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ac - I) & 3
	goto m
}
func Fn2917(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, J, j, c, K, i, L, N, k, l, n, O, o, p, P, Q int32
	var q, R, d, r, s, t, S, u, v, T, U, w, f, x, y, z int32
	var V, A, B, W, X, C, h, D, E, Y, F, G, Z, H, aa, ab int32
	var I, ac, g, ad, ae int32
	e = 0
	J = m.G0
	j = 16
	c = J - j
	m.G0 = c
	K = 12
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(K)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + j
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	m.StepsLeft = b - 1
	N = Fn2919(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if N == e {
		g = e
		goto a
	}
	k = l0 + 936
	l = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	P = Fn3359(m, k, c+14, 2)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		g = e
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	q = Q
d:
	if q != 35 {
		goto e
	}
	R = m.G0
	d = R - 16
	m.G0 = d
	r = l0 + 936
	s = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if s != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	T = Fn3359(m, r, d+14, 2)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	w = U
h:
	if w&255 == 15 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
g:
	h = 0
b:
	m.G0 = d + 16
	if h == 0 {
		g = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if D != 0 {
		goto j
	}
	G = c + 15
	m.StepsLeft = b - 1
	Z = Fn3359(m, k, G, 1)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		g = e
		goto a
	}
	H = G
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aa != 2 {
		goto l
	}
m:
	g = 1
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	m.G0 = c + 16
	m.StepsLeft = b
	return g
c:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = l - n
	O = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	o = (O + n) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(p)
	q = p
	goto d
e:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 309, 0, 1)
	a = m.M
	b = m.StepsLeft
	g = e
	goto a
i:
	f = 0
	m.StepsLeft = b - 1
	x = Fn2906(m, l0, f, l1, 1, f)
	a = m.M
	b = m.StepsLeft
	if x == f {
		h = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	W = Fn3359(m, r, d+15, 2)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		h = f
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	C = X
o:
	if C != 16 {
		goto p
	}
	h = x
	goto b
f:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = s - t
	S = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	u = (S + t) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+u<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(v)
	w = v
	goto h
n:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = y - z
	V = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	A = (V + z) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+A<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(B)
	C = B
	goto o
p:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	h = f
	goto b
j:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = D - E
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	F = (Y + E) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = F
	H = l0 + F<<5 + 624
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ab + I
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ac - I) & 3
	goto m
}
func Fn2980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, c, n, w, x, o, h, y, e, i, z, A, B, C, j int32
	var D, E, F, k, G, p, H, d, l, I, J, q, r, s, K, L int32
	var N, O, g, t int32
	var P, Q, R, u int64
	f = 0
	v = m.G0
	c = v - 304
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+96))))
	if w != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+444)))
	if y == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(h)+4)))
	R = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+284)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+220)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+216)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	u = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = R | u
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = Q | u
	i = c + 8
	m.StepsLeft = b - 1
	z = Fn3122(m, i)
	a = m.M
	b = m.StepsLeft
	if z == e {
		g = f
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn3042(m, l0, h)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		g = f
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn3123(m, i)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		g = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j = 0
	m.StepsLeft = b - 1
	D = Fn3021(m, l0, C-12, j, j)
	a = m.M
	b = m.StepsLeft
	if D == j {
		g = f
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn3124(m, i)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		g = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+64))
	if F == 0 {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+64))
	m.StepsLeft = b - 1
	O = Fn3041(m, K, N)
	a = m.M
	b = m.StepsLeft
	g = O
a:
	m.StepsLeft = b - 1
	Fn3043(m, c+8)
	a = m.M
	b = m.StepsLeft
	t = g
i:
	m.G0 = c + 304
	m.StepsLeft = b
	return t
d:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+76)) = uint8(x)
	t = f
	goto i
e:
	P = int64(*(*uint32)(unsafe.Add(a, uint32(h)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+440)) = P | 4294967296
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	p = 0
	H = m.G0
	d = H - 544
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G + 240
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*uint8)(unsafe.Add(a, uint32(d)+540)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(d)+532)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+444)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(d)+436)) = 25954156
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = k
	l = d + 452
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = l
	m.StepsLeft = b - 1
	I = Fn3133(m, d+8, l1)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(d)+532))
	switch J - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
b:
	m.G0 = d + 544
	if I == 0 {
		g = f
		goto a
	}
	goto h
c:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)+440))
	if r == l {
		goto b
	}
	s = r
	goto c
j:
	q = *(*int32)(unsafe.Add(a, uint32(d)+440))
	if q != l {
		s = q
		goto c
	}
	goto b
	goto b
}
func Fn3018(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, p, b, j, g, q, r, h, k, s, t, u, v, w, x, l int32
	var f, y, z, n, A, B, i, C, e, o int32
	d = 0
	p = m.G0
	b = p - 608
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64
	j = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	base.MemoryFill(m, b+96, d, int32(512))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4831838307
	*(*int32)(unsafe.Add(a, uint32(b)+17)) = 536871406
	g = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(g)
	q = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+81)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+22)) = 536871011
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	m.StepsLeft = c - 1
	r = Fn3017(m, l0, b+g, b)
	a = m.M
	c = m.StepsLeft
	if r == d {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = h + 5
	if k < 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(v-h) <= 4 {
		goto c
	}
	l = k
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	f = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = y + f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = z + h
	*(*int32)(unsafe.Add(a, uint32(n)+1)) = u
	A = 59
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	i = B + f
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = i
	C = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(i) <= uint32(C) {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = i
	e = f
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != o {
		goto e
	}
f:
	m.G0 = b + 608
	m.StepsLeft = c
	return e
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+74)) = uint8(t)
	e = d
	goto a
c:
	m.StepsLeft = c - 1
	w = Fn11124(m, l0+12, 5, 128)
	a = m.M
	c = m.StepsLeft
	if w == 0 {
		e = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = x + 5
	goto d
e:
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	goto f
}
func Fn3219(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, h, i, z, A, B, j, q, C, D, k, r, E, l, F, b int32
	var G, n, H, s, I, o, p, d, t, J, u, v, w, x, y, K int32
	var e, L, N, O, f, P int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if uint32(g) < uint32(z) {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G0
	f = O - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	m.StepsLeft = c - 1
	P = Fn10873(m, 8584077, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = P
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(i)+80))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+g*20)+18)))
	if B&4 == 0 {
		goto f
	}
	k = i
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if uint32(E) <= uint32(r) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)+104))
	n = *(*int32)(unsafe.Add(a, uint32(G+r*20)+12))
	if n == 0 {
		e = l
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(H) <= uint32(l) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = I + l*20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(s) < uint32(p) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	t = s - p
	if base.B2i32(d != -1)&base.B2i32(uint32(t) < uint32(d)) != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if J&4 != 0 {
		goto h
	}
	u = n - 1
	if d == -1 {
		goto i
	}
	v = d
j:
	if uint32(v) <= uint32(u) {
		goto a
	}
	w = 2
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x != 0 {
		goto k
	}
	y = 4
l:
	K = *(*int32)(unsafe.Add(a, uint32(u<<(uint(w)%32)+y)))
	e = K & 268435455
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(L) <= uint32(e) {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c
	return N + e*36
f:
	j = g - 1
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(q) <= uint32(j) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+j<<2)))))
	k = D
	goto g
h:
	e = n
	goto c
i:
	v = t
	goto j
k:
	y = x + p<<(uint(w)%32)
	goto l
}
func Fn3243(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, h, F, G, H, I, J, c, r, K, d, L, i, s, t, u int32
	var N, v, O, P, e, j, w, x, y, Q, z, R, S, f, k, A int32
	var B, C, T, D, U, l, n, V, E int32
	var o, p, g int64
	_ = V
	q = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+22)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	I = (F | G ^ -1) & base.B2i32(H != 4)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o
	J = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = J
	c = l0 + 8
	r = 512
	K = m.G0
	d = K - 16
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			s = 0
			*(*int32)(unsafe.Add(a, uint32(c))) = s
			t = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = s
			u = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if u != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, u)
				a = m.M
				b = m.StepsLeft
				N = *(*int32)(unsafe.Add(a, uint32(c)))
				v = N
			} else {
				v = t
			}
			if v == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, i)
			a = m.M
			b = m.StepsLeft
			O = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if O != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != 0 {
		e = l0 + 16
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = *(*int32)(unsafe.Add(a, uint32(e)))
			w = 0
			*(*int32)(unsafe.Add(a, uint32(e))) = w
			x = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = w
			y = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = x
			if y != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, y)
				a = m.M
				b = m.StepsLeft
				Q = *(*int32)(unsafe.Add(a, uint32(e)))
				z = Q
			} else {
				z = x
			}
			if z == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, j)
			a = m.M
			b = m.StepsLeft
			R = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if R != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S != 0 {
		f = l0 + 24
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			A = 0
			*(*int32)(unsafe.Add(a, uint32(f))) = A
			B = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = A
			C = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = B
			if C != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, C)
				a = m.M
				b = m.StepsLeft
				T = *(*int32)(unsafe.Add(a, uint32(f)))
				D = T
			} else {
				D = B
			}
			if D == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, k)
			a = m.M
			b = m.StepsLeft
			U = *(*int32)(unsafe.Add(a, uint32(c)+20))
			if U != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	m.G0 = d + 16
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n
	if n != 0 {
		V = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(int32(1))))
	} else {
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = E
	p = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 36
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+188)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 68719476736
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+228)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = 27
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+276)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l0 + 76
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l0 + 120
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = l0 + 164
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l0 + 196
	*(*int64)(unsafe.Add(a, uint32(l0)+288)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = 4
	m.StepsLeft = b
	return l0
}
func Fn3287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, c, z, q, d, f, g, h, r, s, t, u, i int32
	var v, w, j, x, y, k, e, l, A int32
	n = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(o) <= uint32(b) {
		goto d
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	c = p & 255
	if 0 <= p {
		goto e
	}
	q = c & 224
	if q == 192 {
		goto f
	}
	if c&240 == 224 {
		goto g
	}
	if c&248 != 240 {
		goto a
	}
	d = 3
	f = 65536
	g = n
	h = 7
b:
	r = b + 1
	if o-r < d {
		goto a
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if -65 < s {
		goto a
	}
	t = c & h
	u = t << 6
	i = u | s&63
	if q == 192 {
		goto h
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < v {
		goto a
	}
	w = i << 6
	j = w | v&63
	if g != 0 {
		goto i
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < x {
		goto a
	}
	y = j << 6
	k = j
	e = y | x&63
	l = y
c:
	if base.B2i32(k&32736 == 864)|base.B2i32(1114111 < uint32(l)) != 0 {
		goto a
	}
	if uint32(f) <= uint32(e) {
		goto j
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
e:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	A = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(A)
	return
f:
	d = 1
	f = 128
	g = n
	h = 31
	goto b
g:
	d = 2
	f = 2048
	g = 1
	h = 15
	goto b
h:
	k = t
	e = i
	l = u
	goto c
i:
	k = i
	e = j
	l = w
	goto c
}
func Fn3365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, k, l, d, n int32
	var e, c int64
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = 4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+592)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l0 + 80
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+728)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+696)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+664)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+632)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+600)) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 549755813890
	*(*int64)(unsafe.Add(a, uint32(l0)+700)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+668)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+636)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+744)) = -4294967296
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+740)))
	k = j & 224
	*(*uint8)(unsafe.Add(a, uint32(l0)+740)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+760)) = uint8(l)
	base.MemoryFill(m, l0+761, b, int32(126))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+777)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+766)) = uint8(d)
	n = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+763)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(l0)+775)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+773)) = uint8(d)
	return l0
}
func Fn3391(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aj, k, ak, l, x, y, z, al, A, am, an, ao, ap, n, o int32
	var B, C, D, aq, E, ar, as, at, au, p, q, F, G, H, av, I int32
	var aw, ax, ay, e, J, f, K, g, L, d, az, r, aA, s, N, O int32
	var P, aB, Q, aC, aD, aE, aF, t, u, R, S, T, aG, U, aH, aI int32
	var aJ, aK, v, w, V, W, X, aL, Y, aM, aN, aO, h, Z, i, aa int32
	var j, ab, ac, ad, ae, af, ag, ah, ai int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	if c != 0 {
		aj = m.G0
		k = aj - 16
		m.G0 = k
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
		ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if ak != 0 {
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				l = *(*int32)(unsafe.Add(a, uint32(c)))
				x = 0
				*(*int32)(unsafe.Add(a, uint32(c))) = x
				y = *(*int32)(unsafe.Add(a, uint32(l)))
				*(*int32)(unsafe.Add(a, uint32(l))) = x
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(c))) = y
				if z != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, z)
					a = m.M
					b = m.StepsLeft
					al = *(*int32)(unsafe.Add(a, uint32(c)))
					A = al
				} else {
					A = y
				}
				if A == 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
				} else {
				}
				am = *(*int32)(unsafe.Add(a, uint32(c)+36))
				an = *(*int32)(unsafe.Add(a, uint32(l)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+36)) = am + (l - an)
				*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
				m.StepsLeft = b - 1
				Fn2133(m, l)
				a = m.M
				b = m.StepsLeft
				ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if ao != 0 {
					continue
				}
				break
				break
			}
		} else {
		}
		ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if ap != 0 {
			n = c + 8
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				o = *(*int32)(unsafe.Add(a, uint32(n)))
				B = 0
				*(*int32)(unsafe.Add(a, uint32(n))) = B
				C = *(*int32)(unsafe.Add(a, uint32(o)))
				*(*int32)(unsafe.Add(a, uint32(o))) = B
				D = *(*int32)(unsafe.Add(a, uint32(n)))
				*(*int32)(unsafe.Add(a, uint32(n))) = C
				if D != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, D)
					a = m.M
					b = m.StepsLeft
					aq = *(*int32)(unsafe.Add(a, uint32(n)))
					E = aq
				} else {
					E = C
				}
				if E == 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
				} else {
				}
				ar = *(*int32)(unsafe.Add(a, uint32(c)+36))
				as = *(*int32)(unsafe.Add(a, uint32(o)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+36)) = ar + (o - as)
				*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
				m.StepsLeft = b - 1
				Fn2133(m, o)
				a = m.M
				b = m.StepsLeft
				at = *(*int32)(unsafe.Add(a, uint32(c)+12))
				if at != 0 {
					continue
				}
				break
				break
			}
		} else {
		}
		au = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if au != 0 {
			p = c + 16
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				q = *(*int32)(unsafe.Add(a, uint32(p)))
				F = 0
				*(*int32)(unsafe.Add(a, uint32(p))) = F
				G = *(*int32)(unsafe.Add(a, uint32(q)))
				*(*int32)(unsafe.Add(a, uint32(q))) = F
				H = *(*int32)(unsafe.Add(a, uint32(p)))
				*(*int32)(unsafe.Add(a, uint32(p))) = G
				if H != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, H)
					a = m.M
					b = m.StepsLeft
					av = *(*int32)(unsafe.Add(a, uint32(p)))
					I = av
				} else {
					I = G
				}
				if I == 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
				} else {
				}
				aw = *(*int32)(unsafe.Add(a, uint32(c)+36))
				ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+36)) = aw + (q - ax)
				*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
				m.StepsLeft = b - 1
				Fn2133(m, q)
				a = m.M
				b = m.StepsLeft
				ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
				if ay != 0 {
					continue
				}
				break
				break
			}
		} else {
		}
		m.G0 = k + 16
		e = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
		if e != 0 {
			if e != 0 {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
				J = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(e))) = 0
				if J != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, J)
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
		f = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		if f != 0 {
			if f != 0 {
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
				K = *(*int32)(unsafe.Add(a, uint32(f)))
				*(*int32)(unsafe.Add(a, uint32(f))) = 0
				if K != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, K)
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
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		if g != 0 {
			if g != 0 {
				*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
				L = *(*int32)(unsafe.Add(a, uint32(g)))
				*(*int32)(unsafe.Add(a, uint32(g))) = 0
				if L != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, L)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, g)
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
	if d != 0 {
		az = m.G0
		r = az - 16
		m.G0 = r
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
		aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
		if aA != 0 {
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				s = *(*int32)(unsafe.Add(a, uint32(d)))
				N = 0
				*(*int32)(unsafe.Add(a, uint32(d))) = N
				O = *(*int32)(unsafe.Add(a, uint32(s)))
				*(*int32)(unsafe.Add(a, uint32(s))) = N
				P = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(d))) = O
				if P != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, P)
					a = m.M
					b = m.StepsLeft
					aB = *(*int32)(unsafe.Add(a, uint32(d)))
					Q = aB
				} else {
					Q = O
				}
				if Q == 0 {
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
				} else {
				}
				aC = *(*int32)(unsafe.Add(a, uint32(d)+36))
				aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
				*(*int32)(unsafe.Add(a, uint32(d)+36)) = aC + (s - aD)
				*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
				m.StepsLeft = b - 1
				Fn2133(m, s)
				a = m.M
				b = m.StepsLeft
				aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if aE != 0 {
					continue
				}
				break
				break
			}
		} else {
		}
		aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if aF != 0 {
			t = d + 8
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				R = 0
				*(*int32)(unsafe.Add(a, uint32(t))) = R
				S = *(*int32)(unsafe.Add(a, uint32(u)))
				*(*int32)(unsafe.Add(a, uint32(u))) = R
				T = *(*int32)(unsafe.Add(a, uint32(t)))
				*(*int32)(unsafe.Add(a, uint32(t))) = S
				if T != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, T)
					a = m.M
					b = m.StepsLeft
					aG = *(*int32)(unsafe.Add(a, uint32(t)))
					U = aG
				} else {
					U = S
				}
				if U == 0 {
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
				} else {
				}
				aH = *(*int32)(unsafe.Add(a, uint32(d)+36))
				aI = *(*int32)(unsafe.Add(a, uint32(u)+8))
				*(*int32)(unsafe.Add(a, uint32(d)+36)) = aH + (u - aI)
				*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
				m.StepsLeft = b - 1
				Fn2133(m, u)
				a = m.M
				b = m.StepsLeft
				aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
				if aJ != 0 {
					continue
				}
				break
				break
			}
		} else {
		}
		aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
		if aK != 0 {
			v = d + 16
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				w = *(*int32)(unsafe.Add(a, uint32(v)))
				V = 0
				*(*int32)(unsafe.Add(a, uint32(v))) = V
				W = *(*int32)(unsafe.Add(a, uint32(w)))
				*(*int32)(unsafe.Add(a, uint32(w))) = V
				X = *(*int32)(unsafe.Add(a, uint32(v)))
				*(*int32)(unsafe.Add(a, uint32(v))) = W
				if X != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, X)
					a = m.M
					b = m.StepsLeft
					aL = *(*int32)(unsafe.Add(a, uint32(v)))
					Y = aL
				} else {
					Y = W
				}
				if Y == 0 {
					*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
				} else {
				}
				aM = *(*int32)(unsafe.Add(a, uint32(d)+36))
				aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
				*(*int32)(unsafe.Add(a, uint32(d)+36)) = aM + (w - aN)
				*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
				m.StepsLeft = b - 1
				Fn2133(m, w)
				a = m.M
				b = m.StepsLeft
				aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
				if aO != 0 {
					continue
				}
				break
				break
			}
		} else {
		}
		m.G0 = r + 16
		h = *(*int32)(unsafe.Add(a, uint32(d)+16))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
		if h != 0 {
			if h != 0 {
				*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
				Z = *(*int32)(unsafe.Add(a, uint32(h)))
				*(*int32)(unsafe.Add(a, uint32(h))) = 0
				if Z != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, Z)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
		} else {
		}
		i = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
		if i != 0 {
			if i != 0 {
				*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 16
				aa = *(*int32)(unsafe.Add(a, uint32(i)))
				*(*int32)(unsafe.Add(a, uint32(i))) = 0
				if aa != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, aa)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			} else {
			}
		} else {
		}
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		if j != 0 {
			if j != 0 {
				*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 16
				ab = *(*int32)(unsafe.Add(a, uint32(j)))
				*(*int32)(unsafe.Add(a, uint32(j))) = 0
				if ab != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, ab)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			} else {
			}
		} else {
		}
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if ac != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, ac)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if ad != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, ad)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ae != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, ae)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if af != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, af)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ag != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, ag)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ah != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, ah)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, ai)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn3418(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, o, f, p, d, q, g, r, h, s, t, u, I, v, w int32
	var x, y, z, i, j, k, A, J, B, C, D, l, n, E, K, L int32
	var F, G, N, O, e, P int32
	_ = P
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = -2
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = f * -480352335
	if uint32(p) <= 1 {
		goto c
	}
	d = p & o
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = int32(uint32(d) >> (uint(q) % 32))
	r = c + g<<2
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == 0 {
		goto a
	}
	s = 32 - q
	if c != 0 {
		goto e
	}
	t = 0
f:
	u = c + t<<2
	if d == h&-2 {
		goto g
	}
h:
	v = -1
	w = int32(int64(v<<(uint(s)%32)) ^ int64(v))
	x = w & (g + 1)
	y = c + x<<2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto a
	}
	i = 2
	j = z
	k = x
	A = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == j&-2 {
		goto j
	}
k:
	B = (i + k) & w
	C = c + B<<2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		i = i + 1
		j = D
		k = B
		A = C
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	d = o
	goto d
e:
	t = int32(1) << (uint(s) % 32)
	goto f
b:
	if uint32(l) < 2 {
		goto a
	}
	if l&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = 1
	G = L - F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O != 0 {
		goto n
	}
	e = 0
o:
	if base.B2i32(uint32(e) < 5)|base.B2i32(uint32(int32(uint32(e)>>2)) < uint32(G)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn2608(m, l0, int32(uint32(e)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(u+g<<3)))
	if I == f {
		l = h
		n = r
		goto b
	}
	goto h
j:
	J = *(*int32)(unsafe.Add(a, uint32(u+k<<3)))
	if J == f {
		l = j
		n = A
		goto b
	}
	goto k
l:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K + E
	goto m
n:
	e = F << (uint(32-N) % 32)
	goto o
}
func Fn3452(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, g, Y, d, l, w, Z, e, h, x, n, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, y, c, aj, ak, al, f, z, o, A, i, B, C int32
	var D, E, p, F, G, H, am, I, J, K, L, N, q, r, s, O int32
	var an, P, Q, R, t, u, S, ao, ap, T, U, aq, ar, j, as, V int32
	var at, au int32
	var k, W, v int64
	_, _ = as, au
	X = m.G0
	g = X - 16
	m.G0 = g
	if l2 != 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	Y = m.G1
	d = l1 + l2<<2
	l = l1
	w = l2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(Z) < 2 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	e = base.I32_wrap_i64(k)
	h = e & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x == 0 {
		goto i
	}
	c = x
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ak == d {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = -2
	o = *(*int32)(unsafe.Add(a, uint32(g+12)))
	A = o * -480352335
	if uint32(A) <= 1 {
		goto l
	}
	i = A & z
m:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = int32(uint32(i) >> (uint(B) % 32))
	D = C << 2
	E = f + D
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	if p == 0 {
		goto a
	}
	F = 32 - B
	if f != 0 {
		goto n
	}
	G = 0
o:
	H = f + G<<2
	if i == p&-2 {
		goto p
	}
q:
	I = -1
	J = int32(int64(I<<(uint(F)%32)) ^ int64(I))
	K = J & (C + 1)
	L = f + K<<2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto a
	}
	q = 2
	r = N
	s = K
	O = L
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == r&-2 {
		goto s
	}
t:
	P = (q + s) & J
	Q = f + P<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		q = q + 1
		r = R
		s = P
		O = Q
		goto r
	}
a:
	V = w - 1
	if V != 0 {
		d = d + 24
		l = l + 4
		w = V
		goto h
	}
	goto e
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		v = k
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if ac == 1 {
		goto u
	}
v:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn3508(m, ag, e, ai)
	a = m.M
	b = m.StepsLeft
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(W) < 18446743571198377984 {
		goto a
	}
	v = W
b:
	y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if y == 0 {
		goto a
	}
	c = y
	goto j
u:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if ae != af {
		v = k
		goto b
	}
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto a
l:
	i = z
	goto m
n:
	G = int32(1) << (uint(F) % 32)
	goto o
c:
	if uint32(t) < 2 {
		goto a
	}
	if t&1 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = 1
	U = ap - T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 0 {
		goto y
	}
	j = 0
z:
	if base.B2i32(uint32(j) < 5)|base.B2i32(uint32(int32(uint32(j)>>2)) < uint32(U)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn1135(m, c, int32(uint32(j)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
p:
	am = *(*int32)(unsafe.Add(a, uint32(D+H)))
	if am == o {
		t = p
		u = E
		goto c
	}
	goto q
s:
	an = *(*int32)(unsafe.Add(a, uint32(H+s<<2)))
	if an == o {
		t = r
		u = O
		goto c
	}
	goto t
w:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao + S
	goto x
y:
	j = T << (uint(32-aq) % 32)
	goto z
f:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(at)+48)), base.Ui32(l2*28)))
	m.StepsLeft = b - 1
	Fn1062(m, l1)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn3472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, v, w, p, x, q, l, r, y, s, z, A, e, f, B int32
	var t, C, D, g, n, E, F, h, i, G, u, H, I, o, J, K int32
	var j, L, N, k, O int32
	c = l2&1044480 - 16384
	d = int32(uint32(c) >> 17)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if v == 1 {
		if 1044481 <= uint32(c) {
			K = m.G0
			j = K - 16
			m.G0 = j
			*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8
			*(*int32)(unsafe.Add(a, uint32(j))) = d
			m.StepsLeft = b - 1
			L = Fn10873(m, 8584077, j)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, _consts[14])) = L
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			p = w + d<<2
			x = *(*int32)(unsafe.Add(a, uint32(p)+964))
			*(*int32)(unsafe.Add(a, uint32(p)+964)) = int32(int64(x) | int64(int32(1)<<(uint(int32(uint32(c)>>12))%32)))
			m.StepsLeft = b
			return
		}
	} else {
		if 1044481 <= uint32(c) {
			N = m.G0
			k = N - 16
			m.G0 = k
			*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8
			*(*int32)(unsafe.Add(a, uint32(k))) = d
			m.StepsLeft = b - 1
			O = Fn10873(m, 8584077, k)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, _consts[14])) = O
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			l = 1
			r = q + l
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
			y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y + l
			s = l0 + d<<2
			z = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
			*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39]))) = int32(int64(z) | int64(l<<(uint(int32(uint32(c)>>12))%32)))
			if q == 0 {
				A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
				e = A + 952
				f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				B = *(*int32)(unsafe.Add(a, uint32(e)))
				if l0 == B {
					*(*int32)(unsafe.Add(a, uint32(e))) = f
				} else {
				}
				t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if t != 0 {
					*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
				} else {
				}
				if f != 0 {
					C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
				} else {
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
				D = *(*int32)(unsafe.Add(a, uint32(e)+4))
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = D - 1
				g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
				n = *(*int32)(unsafe.Add(a, uint32(g)+944))
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
				if n != 0 {
					*(*int32)(unsafe.Add(a, uint32(n)+16)) = l0
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(g)+944)) = l0
				E = *(*int32)(unsafe.Add(a, uint32(g)+948))
				*(*int32)(unsafe.Add(a, uint32(g)+948)) = E + 1
				m.StepsLeft = b
				return
			}
			if r == 252 {
				F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
				h = F + 944
				i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				G = *(*int32)(unsafe.Add(a, uint32(h)))
				if l0 == G {
					*(*int32)(unsafe.Add(a, uint32(h))) = i
				} else {
				}
				u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if u != 0 {
					*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
				} else {
				}
				if i != 0 {
					H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
				} else {
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
				I = *(*int32)(unsafe.Add(a, uint32(h)+4))
				*(*int32)(unsafe.Add(a, uint32(h)+4)) = I - 1
				*(*int64)(unsafe.Add(a, uint32(l0))) = -8391460049216894069
				*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1953789045
				o = *(*int32)(unsafe.Add(a, uint32(l1)+2936))
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
				if o != 0 {
					*(*int32)(unsafe.Add(a, uint32(o)+16)) = l0
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(l1)+2936)) = l0
				J = *(*int32)(unsafe.Add(a, uint32(l1)+2940))
				*(*int32)(unsafe.Add(a, uint32(l1)+2940)) = J + 1
			} else {
			}
			m.StepsLeft = b
			return
		}
	}
}
func Fn3544(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, e, i, j, k, l, Z, aa, n, o, p, ab, q, ac, ad, c int32
	var r, ae, af, s, t, u, v, ag, ah, w, x, y, ai, z, aj, ak int32
	var g, A, al, am, B, an, C, ao, d, D, ap, aq, E, F, G, H int32
	var ar, as, I, J, K, at, L, au, av, h, N, aw, ax, O, ay, P int32
	var az, aA, f, aB, Q, R, S, T, aC, aD, U, V, W, aE, X, aF int32
	_, _, _, _, _, _, _, _ = aa, ac, ah, aj, as, au, aD, aF
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = int32(uint32(e) >> 3)
	j = int32(1) << (uint(i) % 32)
	k = e&-1048576 | 64
	l = k + int32(uint32(e)>>6)&16380 - 256
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if j&Z != 0 {
		goto a
	}
	if Y == 2 {
		goto e
	}
	n = 1
	o = i&131071 + n
	p = k + int32(uint32(o)>>3)&32764 - 256
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	q = n << (uint(o) % 32)
	if ab&q != 0 {
		goto a
	}
	ac = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(q)))
f:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d) < 2 {
		goto a
	}
	D = d & -1048576
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if ap != 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	E = int32(uint32(d) >> 3)
	F = int32(1) << (uint(E) % 32)
	G = D - -64
	H = G + int32(uint32(d)>>6)&16380 - 256
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if F&ar != 0 {
		goto b
	}
	if aq == 2 {
		goto i
	}
	I = 1
	J = E&131071 + I
	K = G + int32(uint32(J)>>3)&32764 - 256
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	L = I << (uint(J) % 32)
	if at&L != 0 {
		goto b
	}
	au = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(K))), base.Ui32(L)))
j:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(av) < uint32(h+1) {
		goto k
	}
	O = h
l:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(ay+O<<2))) = d | P
	az = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = az + P
a:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aA&16 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f == 0 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	Q = int32(uint32(f) >> 3)
	R = int32(1) << (uint(Q) % 32)
	S = f&-1048576 | 64
	T = S + int32(uint32(f)>>6)&16380 - 256
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if R&aC != 0 {
		goto c
	}
	if aB == 2 {
		goto m
	}
	U = 1
	V = Q&131071 + U
	W = S + int32(uint32(V)>>3)&32764 - 256
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	X = U << (uint(V) % 32)
	if aE&X != 0 {
		goto c
	}
	aF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(W))), base.Ui32(X)))
n:
	m.StepsLeft = b - 1
	Fn3549(m, l0, f)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return
e:
	aa = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(j)))
	goto f
g:
	r = c & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if ae != 0 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	s = int32(uint32(c) >> 3)
	t = int32(1) << (uint(s) % 32)
	u = r - -64
	v = u + int32(uint32(c)>>6)&16380 - 256
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if t&ag != 0 {
		goto d
	}
	if af == 2 {
		goto o
	}
	w = 1
	x = s&131071 + w
	y = u + int32(uint32(x)>>3)&32764 - 256
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	z = w << (uint(x) % 32)
	if ai&z != 0 {
		goto d
	}
	aj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(y))), base.Ui32(z)))
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ak) < uint32(g+1) {
		goto q
	}
	B = g
r:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(an+B<<2))) = c | C
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ao + C
s:
	goto h
d:
	goto s
o:
	ah = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(v))), base.Ui32(t)))
	goto p
t:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto d
q:
	A = 0
	m.StepsLeft = b - 1
	al = Fn3528(m, l0+36, int32(1)<<(uint(A-base.I32_clz(g))%32))
	a = m.M
	b = m.StepsLeft
	if al == A {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = am
	goto r
b:
	goto a
i:
	as = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(H))), base.Ui32(F)))
	goto j
u:
	m.StepsLeft = b - 1
	Fn3529(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	N = 0
	m.StepsLeft = b - 1
	aw = Fn3528(m, l0+36, int32(1)<<(uint(N-base.I32_clz(h))%32))
	a = m.M
	b = m.StepsLeft
	if aw == N {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	O = ax
	goto l
m:
	aD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(T))), base.Ui32(R)))
	goto n
}
func Fn3546(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, d, u, v, h, i, w, x, j, k, l, n, y, z, o int32
	var p, q, A, r, B, s, f, C, e, g, D, E, F, G, H, I int32
	var J int32
	_, _, _, _ = z, B, G, J
	t = m.G0
	c = t - 16
	m.G0 = c
	d = l1 & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u != v {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if h != 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if w != 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if int32(1)<<(uint(x)%32)&140 == 0 {
		goto a
	}
b:
	j = int32(uint32(l1) >> 3)
	k = int32(1) << (uint(j) % 32)
	l = d - -64
	n = l + int32(uint32(l1)>>6)&16380 - 256
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if k&y != 0 {
		goto a
	}
	if h == 2 {
		goto e
	}
	o = 1
	p = j&131071 + o
	q = l + int32(uint32(p)>>3)&32764 - 256
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	r = o << (uint(p) % 32)
	if A&r != 0 {
		goto a
	}
	B = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(r)))
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = 0
	if l1 == f {
		e = f
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if C != 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
	e = l0
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if D != 1 {
		goto g
	}
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+8, 8470205)
	a = m.M
	b = m.StepsLeft
d:
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	z = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(k)))
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8479317)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn3679(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, r, b, g, n, s, t, h, o, d, u, v, i, p, j, k int32
	var w, x, y, z, A, B, C, l, e, D, E int32
	var q int64
	f = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if g == f {
		h = f
		goto b
	}
	n = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+193)))
	if s&1 == n {
		h = n
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1305)))
	h = t ^ 1
b:
	o = 0
	d = base.B2i32(g != o)
	if g == o {
		i = f
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+194)))
	if u&1 == 0 {
		i = f
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1306)))
	i = v ^ 1
c:
	p = 1
	j = h & p
	k = i & p
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1307)))
	if w != d {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1308)))
	if x != j {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1309)))
	if y != k {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1310)))
	if z == d {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(A)
	m.StepsLeft = c - 1
	Fn6653(m, b)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l1)+1314)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l1)+1313)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l1)+1312)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l1)+1311)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l1)+1310)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l1)+1309)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l1)+1308)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l1)+1307)) = uint8(d)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(l)
	m.StepsLeft = c - 1
	Fn3841(m, l1, C+840, b+12)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l1)+2308))
	if e == l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+132)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = q
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1308)))
	E = D ^ 1
	*(*uint8)(unsafe.Add(a, uint32(e)+162)) = uint8(E)
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn3682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, T, q, U, r, e, f, s, g, t, u, V, W, v, w, x int32
	var y, z, h, A, B, c, C, D, d, i, E, F, j, G, H, I int32
	var k, J, l, n, o, X, K, L, N, O, P, Y, Q, R, Z, aa int32
	var S int32
	p = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = 32 - r
	f = int32(1) << (uint(e) % 32)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto a
	}
	g = p
b:
	if uint32(int32(uint32(g*3)>>2)) <= uint32(q+U) {
		goto c
	}
	x = r
	y = e
	z = f
	h = s
d:
	A = -2
	B = T * -480352335
	if uint32(B) <= 1 {
		goto e
	}
	c = B & A
f:
	C = int32(uint32(c) >> (uint(x) % 32))
	D = 2
	d = h + C<<(uint(D)%32)
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(i) < uint32(D) {
		goto g
	}
	F = -1
	j = 1
	G = d
	H = C
	I = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = I | k
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = (j + H) & int32(int64(F<<(uint(y)%32))^int64(F))
	n = J + l<<2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(k) < uint32(o) {
		j = j + k
		G = n
		H = l
		I = o
		goto h
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	K = 2
	L = n
	N = o
	O = J + int32(1)<<(uint(32-X)%32)<<(uint(K)%32) + l<<(uint(K)%32)
i:
	P = 1
	if N == P {
		goto j
	}
	R = c
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = R
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + 1
	S = P
l:
	m.StepsLeft = b
	return S
a:
	g = f
	goto b
c:
	t = 2
	if uint32(q) < uint32(int32(uint32(g)>>(uint(t)%32))) {
		goto m
	}
	u = f
n:
	m.StepsLeft = b - 1
	V = Fn1135(m, l0, u)
	a = m.M
	b = m.StepsLeft
	if V == 2 {
		S = p
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = 32 - v
	x = v
	y = w
	z = int32(1) << (uint(w) % 32)
	h = W
	goto d
m:
	u = t << (uint(e) % 32)
	goto n
e:
	c = A
	goto f
g:
	if h != 0 {
		goto o
	}
	E = 0
p:
	L = d
	N = i
	O = d + E<<2
	goto i
o:
	E = z
	goto p
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y - Q
	R = c | Q
	goto k
}
func Fn3729(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, n, c, F, d, G, o, H, p, I, q, r, s, J, t, u int32
	var K, e, L, v, N, f, O, w, P, g, Q int32
	var x, y, z, R, S, T, A, j, h, U, k, B, i, C, D, l int64
	var V, W int64
	E = m.G0
	n = 16
	c = E - n
	m.G0 = c
	F = m.G0
	d = F - n
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	o = Fn918(m, G, 1, d+8)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	x = *(*int64)(unsafe.Add(a, uint32(d)+8))
	y = 1000000000
	z = base.I64_div_u_s(x, y)
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	R = x - z*y
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(R)
b:
	m.G0 = d + 16
	if uint32(l1) < 127 {
		goto c
	}
	K = m.G0
	e = K - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 127
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	m.StepsLeft = b - 1
	L = Fn10873(m, 8584077, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = L
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(H+40))) = o
	goto b
d:
	w = 0
	P = m.G0
	g = P - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	m.StepsLeft = b - 1
	Q = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = Q
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = 0
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	m.StepsLeft = b - 1
	O = Fn10873(m, 8584077, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = O
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	T = *(*int64)(unsafe.Add(a, uint32(c)))
	A = S + T*1000000000
	p = l0 - -64 + l1<<3
	j = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(A) < uint64(j) {
		goto f
	}
	h = A
g:
	if l1 != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = r - 1
	U = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	k = U
i:
	B = 9223372036854775807
	i = h - k
	if uint64(B) <= uint64(i) {
		goto j
	}
	C = i
k:
	if 0 < i {
		goto l
	}
	D = i
m:
	if uint64(k) < uint64(h) {
		goto n
	}
	l = D
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	u = l0 + l1<<3
	W = *(*int64)(unsafe.Add(a, uint32(u)+1104))
	*(*int64)(unsafe.Add(a, uint32(u)+1104)) = W + l
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2308)) = uint8(I)
	h = j
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = q - 1
	k = j
	goto i
j:
	C = B
	goto k
l:
	D = int64(-9223372036854775807 - 1)
	goto m
n:
	l = C
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = J + s*2176 + l1<<3 - 2072
	V = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = V + l
	goto q
}
func Fn3763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var am uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, an, d, n, g, E, ao, F, G, h, ap, H, I, J, K, o int32
	var p, q, r, s, aq, t, i, ar, u, v, as, w, L, at, au, av int32
	var aw, N, ax, O, x, P, ay, Q, R, az, S, aA, T, aB, U, V int32
	var aC, aD, W, aE, aF, X, aG, aH, aI, aJ, y, aK, aL, Y, aM, aN int32
	var f, aO, aP, aQ, aR, z, aS, e, A, Z, aT, aU, c, aV, aa, aW int32
	var j, ab, aX, ac, aY, aZ, ad, ae, a0, a1, af, a2, a3, ag, a4, a5 int32
	var a6, a7, B, a8, a9, ah, ba, bb, k, bc, ai, bd, l, be int32
	var C, bf, aj, ak, bg, al, bh, bi int64
	_, _, _, _, _, _, _ = ar, aK, aM, aO, aQ, a8, ba
	D = 0
	an = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if an == D {
		goto f
	}
	aN = m.G0
	f = aN - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 0
	aO = 25950264
	bg = *(*int64)(unsafe.Add(a, _consts[42]))
	al = bg*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[42])) = al
	aP = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(al)>>33)), int32(100))
	if aP == 0 {
		goto g
	}
h:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+32)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	z = l1 + 4
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == aS {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = 0
	bd = m.G0
	l = bd - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	m.StepsLeft = b - 1
	be = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = be
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bb = m.G0
	k = bb - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 66
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	m.StepsLeft = b - 1
	bc = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = bc
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aZ = m.G1
	ad = 40
	*(*int32)(unsafe.Add(a, uint32(aZ+ad))) = v
	ae = 8530192
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+ad)))
	m.StepsLeft = b - 1
	af = Fn927(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, _consts[43]))
	if a2 < 0 {
		goto m
	}
	m.StepsLeft = b - 1
	a3 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ag = a3
n:
	a4 = *(*int32)(unsafe.Add(a, _consts[44]))
	a5 = *(*int32)(unsafe.Add(a, _consts[45]))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if a6 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	a7 = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	B = 25925896
	m.StepsLeft = b - 1
	a8 = Fn985(m, ae, a7, 1, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, B)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	a9 = Fn1018(m, af)
	a = m.M
	b = m.StepsLeft
	ah = 25925896
	m.StepsLeft = b - 1
	ba = Fn985(m, af, a9, 1, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = a5
	*(*int32)(unsafe.Add(a, _consts[44])) = a4
	if base.B2i32(ag == 0) == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	E = g & 128
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = g & 15
	if F == n {
		p = n
		q = n
		goto a
	}
	G = m.G1
	h = G + 52
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != H&1073741823 {
		u = 63
		goto b
	}
	if g&3 != 1 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I - 1
	v = 0
r:
	if v != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if as != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	m.StepsLeft = b - 1
	Fn3489(m, l1)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if O != 0 {
		goto u
	}
v:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	T = Fn1044(m, aA)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto c
	}
	aB = m.G1
	U = 40
	*(*int32)(unsafe.Add(a, uint32(aB+U))) = T
	V = 8530256
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC+U)))
	m.StepsLeft = b - 1
	W = Fn927(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, _consts[43]))
	if aE < 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aF = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	X = aF
x:
	aG = *(*int32)(unsafe.Add(a, _consts[44]))
	aH = *(*int32)(unsafe.Add(a, _consts[45]))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aI == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aJ = Fn1018(m, V)
	a = m.M
	b = m.StepsLeft
	y = 25925896
	m.StepsLeft = b - 1
	aK = Fn985(m, V, aJ, 1, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, y)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	aL = Fn1018(m, W)
	a = m.M
	b = m.StepsLeft
	Y = 25925896
	m.StepsLeft = b - 1
	aM = Fn985(m, W, aL, 1, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = aH
	*(*int32)(unsafe.Add(a, _consts[44])) = aG
	if base.B2i32(X == 0) == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = u
	goto r
a:
	r = d + 4
B:
	am++
	if am&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(s), base.Ui32(p)))
	if s != aq {
		goto B
	}
	t = 0
	if base.B2i32(F == t)|base.B2i32(E == t) == t {
		goto C
	}
D:
	i = 0
	if base.B2i32(ao == i)&base.B2i32(i <= s) != 0 {
		u = i
		goto b
	}
	ar = base.AtomicNotify(m, r, int32(0), int32(1))
	u = i
	goto b
d:
	if E != 0 {
		goto E
	}
F:
	J = H << 1 & (g << 29) >> 31 & 2147483647
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(K))) = o
	if o == G+124 {
		p = J
		q = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o-4))) = K
	p = J
	q = h
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = d + 16
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = 0
	goto D
s:
	w = 0
	L = D
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = *(*int32)(unsafe.Add(a, uint32(at+w)))
	av = *(*int32)(unsafe.Add(a, _consts[48]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+324))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, au)
	a = m.M
	b = m.StepsLeft
	N = L + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(N) < uint32(ax) {
		w = w + 4
		L = N
		goto G
	}
	goto t
u:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if 66 <= uint32(x) {
		goto k
	}
	P = x << 3
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	Q = P + (ay + O*2176) - 1056
	C = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	bf = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = C + bf
	R = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if R == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	S = az + R*2176 + P - 528
	aj = *(*int64)(unsafe.Add(a, uint32(S)))
	if C < aj {
		goto H
	}
	ak = C
I:
	*(*int64)(unsafe.Add(a, uint32(S))) = ak
	goto v
H:
	ak = aj
	goto I
w:
	X = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto A
g:
	m.StepsLeft = b - 1
	aQ = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	bh = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	bi = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = bh + bi*1000000000
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = e + 2872
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	Z = *(*int32)(unsafe.Add(a, uint32(e)+2876))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+2876)) = z
	aT = *(*int32)(unsafe.Add(a, uint32(e)+2868))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+2864))
	if uint32(aU) <= uint32(aT) {
		goto e
	}
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	if c == A {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aa
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	j = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 300
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(j)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ab))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+304)) = c
	m.StepsLeft = b - 1
	Fn6647(m, j, l2)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(e)+2868))
	ac = aX + 1
	*(*int32)(unsafe.Add(a, uint32(e)+2868)) = ac
	aY = *(*int32)(unsafe.Add(a, uint32(e)+2864))
	if uint32(ac) < uint32(aY) {
		goto J
	}
e:
	m.G0 = f + 16
	goto c
m:
	ag = 0
	goto n
p:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn3847(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, g, n, aa, ab, x, d, h, y, ac, e, i, z, o, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, A, c, am, an, ao, f, B, p, C int32
	var j, D, E, F, G, q, H, I, J, ap, K, L, N, O, P, r int32
	var s, t, Q, aq, R, S, T, u, v, U, ar, as, V, W, at, au int32
	var k, av, X int32
	var l, Y, w int64
	_ = av
	Z = m.G0
	g = Z - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	x = int32(1) << (uint(32-ab) % 32)
	d = n + x<<2
	h = n
	y = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ac) < 2 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(l) < 18446743571198377984 {
		goto a
	}
	e = base.I32_wrap_i64(l)
	i = e & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z == 0 {
		goto g
	}
	c = z
h:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if am != 1 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if an == d {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = -2
	p = *(*int32)(unsafe.Add(a, uint32(g+12)))
	C = p * -480352335
	if uint32(C) <= 1 {
		goto j
	}
	j = C & B
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = int32(uint32(j) >> (uint(D) % 32))
	F = E << 2
	G = f + F
	q = *(*int32)(unsafe.Add(a, uint32(G)))
	if q == 0 {
		goto a
	}
	H = 32 - D
	if f != 0 {
		goto l
	}
	I = 0
m:
	J = f + I<<2
	if j == q&-2 {
		goto n
	}
o:
	K = -1
	L = int32(int64(K<<(uint(H)%32)) ^ int64(K))
	N = L & (E + 1)
	O = f + N<<2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto a
	}
	r = 2
	s = P
	t = N
	Q = O
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s&-2 {
		goto q
	}
r:
	R = (r + t) & L
	S = f + R<<2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		r = r + 1
		s = T
		t = R
		Q = S
		goto p
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	X = y - 1
	if X != 0 {
		d = d + 8
		h = h + 4
		y = X
		goto f
	}
	goto e
g:
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if ad == 0 {
		goto a
	}
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ae)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		w = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if af == 1 {
		goto s
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn3508(m, aj, e, al)
	a = m.M
	b = m.StepsLeft
	Y = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(Y) < 18446743571198377984 {
		goto a
	}
	w = Y
b:
	A = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if A == 0 {
		goto a
	}
	c = A
	goto h
s:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	if ah != ai {
		w = l
		goto b
	}
	goto t
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto a
j:
	j = B
	goto k
l:
	I = int32(1) << (uint(H) % 32)
	goto m
c:
	if uint32(u) < 2 {
		goto a
	}
	if u&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
v:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = 1
	W = as - V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au != 0 {
		goto w
	}
	k = 0
x:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(W)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
n:
	ap = *(*int32)(unsafe.Add(a, uint32(F+J)))
	if ap == p {
		u = q
		v = G
		goto c
	}
	goto o
q:
	aq = *(*int32)(unsafe.Add(a, uint32(J+t<<2)))
	if aq == p {
		u = s
		v = Q
		goto c
	}
	goto r
u:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar + U
	goto v
w:
	k = V << (uint(32-at) % 32)
	goto x
}
func Fn3858(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, c, q, J, K, r, s, f, t, L, u, e, g, v, h int32
	var i, w, x, y, j, z, A, k, B, l, n, o, N, C, D, p int32
	var O, E, F, P, G int32
	var H int64
	I = m.G0
	d = I - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	q = base.I32_wrap_i64(H)
	J = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn2560(m, c, d+8)
	a = m.M
	b = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	s = 32 - r
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = -2
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = L * -480352335
	if uint32(u) <= 1 {
		e = t
	} else {
		e = u & t
	}
	g = int32(uint32(e) >> (uint(r) % 32))
	v = 2
	h = f + g<<(uint(v)%32)
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(i) < uint32(v) {
		if f != 0 {
			w = int32(1) << (uint(s) % 32)
		} else {
			w = 0
		}
		C = h
		D = i
		p = f + w<<2 + g<<3
	} else {
		x = -1
		y = g
		j = 1
		z = h
		A = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = 1
			*(*int32)(unsafe.Add(a, uint32(z))) = A | k
			B = *(*int32)(unsafe.Add(a, uint32(c)+16))
			l = (y + j) & int32(int64(x<<(uint(s)%32))^int64(x))
			n = B + l<<2
			o = *(*int32)(unsafe.Add(a, uint32(n)))
			if uint32(k) < uint32(o) {
				y = l
				j = j + k
				z = n
				A = o
				continue
			}
			break
			break
		}
		N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		C = n
		D = o
		p = B + int32(1)<<(uint(32-N)%32)<<2 + l<<3
	}
	if D == 1 {
		O = *(*int32)(unsafe.Add(a, uint32(c)+24))
		E = 1
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = O - E
		F = e | E
	} else {
		F = e
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P + G
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(G)
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn3892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, L, N, d, O, P, Q, z, r, Z, s, aa, ab, t, A, B int32
	var C, ac, ad, D, i, ae, af, ag, R, ah, o, u, ai, v, b, aj int32
	var e, w, E, ak, al, j, F, am, p, an, ao, S, f, ap, aq, l int32
	var G, x, ar, as, T, U, g, H, at, q, au, av, V, h, aw, ax int32
	var n, I, y, ay, az, W, X, Y, aA, k, J, aB int32
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = K
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if N < O {
		goto g
	}
	if N <= O {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q != 0 {
		d = Q
		goto b
	}
	z = d
	r = d + 4
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if uint32(aa) <= 23 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B = (0-A)&7 + A
	C = B + 24
	ac = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(ac) < uint32(C))|base.B2i32(uint32(C) < uint32(A)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	if B != 0 {
		i = B
		goto j
	}
d:
	m.StepsLeft = c - 1
	ad = Fn2611(m, s, 24)
	a = m.M
	c = m.StepsLeft
	D = ad
k:
	if D == 0 {
		goto l
	}
	i = D
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(ag)))
	if R != 0 {
		goto m
	}
	o = i
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = base.B2i32(u == o)
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(ai)
	if u == o {
		goto a
	}
	v = o
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aj != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == b {
		goto p
	}
	if w == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	if as != 0 {
		goto e
	}
	T = w
q:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(u == e))
	*(*uint8)(unsafe.Add(a, uint32(T)+12)) = uint8(U)
	if e != u {
		v = e
		goto o
	}
a:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = az + W
	X = i
	Y = W
r:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	m.StepsLeft = c
	return
l:
	aA = m.G0
	k = aA - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8398187
	J = k + 32
	m.StepsLeft = c - 1
	Fn3720(m, J, 8452071, k+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = c - 1
	Fn973(m, aB, 8631474, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = J
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = l1 + 4
	z = L
	r = L
	goto c
g:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 0 {
		d = P
		goto b
	}
	z = d
	r = d
	goto c
h:
	X = d
	Y = 0
	goto r
i:
	m.StepsLeft = c - 1
	ab = Fn2612(m, s, 24)
	a = m.M
	c = m.StepsLeft
	D = ab
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	o = ah
	goto n
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != v {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto u
	}
	q = e
v:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if au == b {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
x:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = g
	h = av
y:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+12)) = uint8(aw)
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ax)
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	if I != 0 {
		goto z
	}
A:
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay == h {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
C:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	goto a
e:
	goto s
p:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E == 0 {
		goto D
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	if ak == 0 {
		T = E
		goto q
	}
D:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al == v {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if F != 0 {
		goto F
	}
	p = e
G:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if an == b {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
I:
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = j
	f = ao
J:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+12)) = uint8(ap)
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aq)
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto K
	}
L:
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if ar == f {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
N:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	goto a
E:
	S = b
	f = e
	goto J
F:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = am
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	goto N
t:
	V = b
	h = e
	goto y
u:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = at
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	goto C
}
func Fn3902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, L, N, d, O, P, Q, z, r, Z, s, aa, ab, t, A, B int32
	var C, ac, ad, D, i, ae, af, ag, R, ah, o, u, ai, v, b, aj int32
	var e, w, E, ak, al, j, F, am, p, an, ao, S, f, ap, aq, l int32
	var G, x, ar, as, T, U, g, H, at, q, au, av, V, h, aw, ax int32
	var n, I, y, ay, az, W, X, Y, aA, k, J, aB int32
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = K
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if N < O {
		goto g
	}
	if N <= O {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q != 0 {
		d = Q
		goto b
	}
	z = d
	r = d + 4
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if uint32(aa) <= 23 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B = (0-A)&7 + A
	C = B + 24
	ac = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(ac) < uint32(C))|base.B2i32(uint32(C) < uint32(A)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	if B != 0 {
		i = B
		goto j
	}
d:
	m.StepsLeft = c - 1
	ad = Fn2611(m, s, 24)
	a = m.M
	c = m.StepsLeft
	D = ad
k:
	if D == 0 {
		goto l
	}
	i = D
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(ag)))
	if R != 0 {
		goto m
	}
	o = i
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = base.B2i32(u == o)
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(ai)
	if u == o {
		goto a
	}
	v = o
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aj != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == b {
		goto p
	}
	if w == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	if as != 0 {
		goto e
	}
	T = w
q:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(u == e))
	*(*uint8)(unsafe.Add(a, uint32(T)+12)) = uint8(U)
	if e != u {
		v = e
		goto o
	}
a:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = az + W
	X = i
	Y = W
r:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	m.StepsLeft = c
	return
l:
	aA = m.G0
	k = aA - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8398187
	J = k + 32
	m.StepsLeft = c - 1
	Fn3720(m, J, 8452071, k+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = c - 1
	Fn973(m, aB, 8631474, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = J
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = l1 + 4
	z = L
	r = L
	goto c
g:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 0 {
		d = P
		goto b
	}
	z = d
	r = d
	goto c
h:
	X = d
	Y = 0
	goto r
i:
	m.StepsLeft = c - 1
	ab = Fn2612(m, s, 24)
	a = m.M
	c = m.StepsLeft
	D = ab
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	o = ah
	goto n
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != v {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto u
	}
	q = e
v:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if au == b {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
x:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = g
	h = av
y:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+12)) = uint8(aw)
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ax)
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	if I != 0 {
		goto z
	}
A:
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay == h {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
C:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	goto a
e:
	goto s
p:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E == 0 {
		goto D
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	if ak == 0 {
		T = E
		goto q
	}
D:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al == v {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if F != 0 {
		goto F
	}
	p = e
G:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if an == b {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
I:
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = j
	f = ao
J:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+12)) = uint8(ap)
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aq)
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto K
	}
L:
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if ar == f {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
N:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	goto a
E:
	S = b
	f = e
	goto J
F:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = am
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	goto N
t:
	V = b
	h = e
	goto y
u:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = at
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	goto C
}
func Fn3955(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, f, e, g, o, p, q, r, d, s, t, h, u, v, w int32
	var x, y, z, i, A, B, C, D, E, F int32
	var j, G, k, H, l, I int64
	_, _, _, _, _, _ = q, t, w, z, C, F
	n = m.G0
	c = n - 80
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = 2
	m.StepsLeft = a - 1
	o = Fn3887(m, e, 8629139, g)
	b = m.M
	a = m.StepsLeft
	j = *(*int64)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	p = Fn3887(m, o, base.I32_wrap_i64(j), base.I32_wrap_i64(int64(uint64(j)>>32)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	q = Fn3887(m, p, 8629114, g)
	b = m.M
	a = m.StepsLeft
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	G = int64(*(*int16)(unsafe.Add(b, uint32(r)+2)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8637602
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = g
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = G
	d = c + 48
	m.StepsLeft = a - 1
	Fn11037(m, d, c+32, 18, 8399834, 19)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn1018(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn3887(m, e, d, s)
	b = m.M
	a = m.StepsLeft
	h = 2
	m.StepsLeft = a - 1
	u = Fn3887(m, e, 8629139, h)
	b = m.M
	a = m.StepsLeft
	k = *(*int64)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	v = Fn3887(m, u, base.I32_wrap_i64(k), base.I32_wrap_i64(int64(uint64(k)>>32)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	w = Fn3887(m, v, 8629114, h)
	b = m.M
	a = m.StepsLeft
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	H = int64(*(*int32)(unsafe.Add(b, uint32(x)+4)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8637602
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = H
	m.StepsLeft = a - 1
	Fn11037(m, d, c+16, 18, 8399834, 19)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	y = Fn1018(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	z = Fn3887(m, e, d, y)
	b = m.M
	a = m.StepsLeft
	i = 2
	m.StepsLeft = a - 1
	A = Fn3887(m, e, 8629139, i)
	b = m.M
	a = m.StepsLeft
	l = *(*int64)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	B = Fn3887(m, A, base.I32_wrap_i64(l), base.I32_wrap_i64(int64(uint64(l)>>32)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn3887(m, B, 8629114, i)
	b = m.M
	a = m.StepsLeft
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	I = int64(*(*uint32)(unsafe.Add(b, uint32(D)+8)))
	*(*int32)(unsafe.Add(b, uint32(c))) = 8637602
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = I
	m.StepsLeft = a - 1
	Fn11037(m, d, c, 18, 8399834, 19)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	E = Fn1018(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	F = Fn3887(m, e, d, E)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 80
	m.StepsLeft = a
	return
}
func Fn4028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, p, b, d, e, q, r, f, s, t, u, g, i, j, v, w int32
	var k, l, x, y, n, z, A, B, C, o, D, E, F int32
	var G, H, I, J, K, L, N int64
	h = 0
	p = m.G0
	b = p - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	s = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	G = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	u = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -2
	if l3 != 0 {
		g = b + 8
	} else {
		g = f
	}
	i = 0
	j = base.B2i32(i < e)
	if j == i {
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		w = *(*int32)(unsafe.Add(a, uint32(v)+52))
		m.StepsLeft = c - 1
		m.T0[w].(func(*base.Module, int32, int32, int32))(m, d, e, g)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	k = 1
	l = e - k
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+204))
	m.StepsLeft = c - 1
	m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, d, l, g, j, k, l)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		n = 87
	} else {
		n = 119
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+176))
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, d, n, f)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+28))
	m.StepsLeft = c - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, d, b+8)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = c - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, o, l1, b+16)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 112
	m.StepsLeft = c
	return F
}
func Fn4124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, X, i, Y, Z, aa, J, x, p, au, av, ab, aw, t, y int32
	var ax, z, c, ay, f, A, K, az, aA, n, L, aB, u, aC, aD, ac int32
	var j, aE, aF, r, N, B, aG, aH, ad, ae, k, O, aI, v, aJ, aK int32
	var af, l, aL, aM, s, P, C, aN, aO, ag, aP, q, aQ, D, e, E int32
	var Q, F, ah, R, aR, w, ai, aj, aS, g, ak, al, am, S, G, o int32
	var aT, aU, an, aV, ao, aW, aX, ap, aY, T, aZ, a0, a1, a2, U, a3 int32
	var a4, a5, a6, a7, a8, a9, aq, ba, bb, bc, bd, be, V, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, ar, bo, bp, bq, as, br, at, bs, bt, bu int32
	var bv, bw, bx, h, by, H, I, bz int32
	var bA, bB, bC, bD, bE, bF int64
	_, _, _, _, _, _, _, _, _ = aR, a7, bb, bj, bl, bo, br, bu, bw
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W == 0 {
		goto j
	}
	i = W
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(l1) < uint32(Y) {
		goto k
	}
	if uint32(l1) <= uint32(Y) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aa != 0 {
		i = aa
		goto c
	}
	J = i
	x = i + 4
d:
	m.StepsLeft = b - 1
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if ab != 0 {
		goto m
	}
	t = p
n:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = base.B2i32(y == t)
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(ax)
	if y == t {
		goto a
	}
	z = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ay != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A == c {
		goto p
	}
	if A == 0 {
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if aH != 0 {
		goto e
	}
	ad = A
q:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(y == f))
	*(*uint8)(unsafe.Add(a, uint32(ad)+12)) = uint8(ae)
	if f != y {
		z = f
		goto o
	}
a:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO + ag
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP + ag
b:
	q = l0 + 4
	aQ = m.G0
	D = aQ - 16
	m.G0 = D
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if e == 0 {
		goto f
	}
	E = e + 4
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q == 0 {
		goto r
	}
	F = Q
	ah = E
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aR = base.B2i32(uint32(R) < uint32(l1))
	if uint32(R) < uint32(l1) {
		goto t
	}
	w = F
u:
	if uint32(R) < uint32(l1) {
		goto v
	}
	ai = 0
w:
	aj = *(*int32)(unsafe.Add(a, uint32(F+ai)))
	if aj != 0 {
		F = aj
		ah = w
		goto s
	}
	if w != E {
		goto x
	}
y:
	g = Q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(l1) < uint32(ak) {
		goto z
	}
	if uint32(l1) <= uint32(ak) {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if am != 0 {
		g = am
		goto g
	}
	S = g
	G = g + 4
h:
	m.StepsLeft = b - 1
	o = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l1
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(aU)))
	if an != 0 {
		goto C
	}
	ao = o
D:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aW, ao)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aX + ap
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY + ap
	T = o
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+20))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if a0 == 1 {
		goto E
	}
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(a9)
	aq = 1
	m.StepsLeft = b - 1
	ba = Fn3887(m, a8, D+15, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bb = Fn658(m, ba, aZ)
	a = m.M
	b = m.StepsLeft
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if bc != aq {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	be = Fn3887(m, bd, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	V = 1
	m.StepsLeft = b - 1
	bf = Fn3887(m, be, 8578998, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bg = Fn3887(m, bf, 8573190, V)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	bi = Fn658(m, bg, bh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn3887(m, bi, 8478658, V)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = D + 16
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bl = Fn3887(m, bk, 8623604, 1)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bn != 0 {
		goto G
	}
	ar = 8573110
H:
	m.StepsLeft = b - 1
	bo = Fn3887(m, bm, ar, 2)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bq != 0 {
		goto I
	}
	as = 8629135
J:
	m.StepsLeft = b - 1
	br = Fn3887(m, bp, as, 3)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(at)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, at, l0, l2)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bw = Fn3887(m, bv, 8623502, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
l:
	bx = m.G0
	h = bx + -64
	m.G0 = h
	by = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(h)+48)) = uint16(by)
	bA = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(h))) = bF
	H = 24
	I = 32
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[60]))))
	*(*uint8)(unsafe.Add(a, uint32(h+I))) = uint8(bz)
	if uint32(H) < 16 {
		goto L
	}
	if 17 < uint32(I) {
		H = int32(uint32(H) >> 4)
		I = I - 1
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn10871(m, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	X = d + 4
	J = X
	x = X
	goto d
k:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z != 0 {
		i = Z
		goto c
	}
	J = i
	x = i
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	t = aw
	goto n
M:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != z {
		goto N
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto O
	}
	v = f
P:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aJ == c {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
R:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = k
	l = aK
S:
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+12)) = uint8(aL)
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(aM)
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	if P != 0 {
		goto T
	}
U:
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == l {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
W:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	goto a
e:
	goto M
p:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K == 0 {
		goto X
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if az == 0 {
		ad = K
		goto q
	}
X:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == z {
		goto Y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	if L != 0 {
		goto Z
	}
	u = f
aa:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if aC == c {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
ac:
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = n
	j = aD
ad:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+12)) = uint8(aE)
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(aF)
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto ae
	}
af:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG == j {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
ah:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	goto a
Y:
	ac = c
	j = f
	goto ad
Z:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = aB
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	goto ah
N:
	af = c
	l = f
	goto S
O:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aI
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = l
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	goto W
B:
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	S = E
	G = E
	goto h
t:
	w = ah
	goto u
v:
	ai = 4
	goto w
x:
	aS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if uint32(aS) <= uint32(l1) {
		T = w
		goto i
	}
	goto y
z:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al != 0 {
		g = al
		goto g
	}
	S = g
	G = g
	goto h
A:
	T = g
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = aV
	goto D
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	a2 = Fn3887(m, a1, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	U = 1
	m.StepsLeft = b - 1
	a3 = Fn3887(m, a2, 8578743, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a4 = Fn3887(m, a3, 8573190, U)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	a6 = Fn658(m, a4, a5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn3887(m, a6, 8478658, U)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	ar = 8582323
	goto H
I:
	as = 8629142
	goto J
}
func Fn4163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, p, B, C, D, E, F, G int64
	var H, q, j, I, r, J, f, s, d, g, t, k, u, v, w, e int32
	var l, x, n, o, y, z, K, c, L, h, i, N int32
	A = int64(*(*uint8)(unsafe.Add(a, uint32(l3&255)+uint32(_consts[61]))))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < H {
		goto b
	}
	r = l0
c:
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	p = base.I64_extend_i32_u(J+l2&65535) | A<<32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(f) < uint32(s) {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = f - d
	t = g >> 3
	k = t + 1
	if uint32(k) < 536870912 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)+12))
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l1 < I {
		q = j
		goto f
	}
	r = j
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f + 8
	m.StepsLeft = b
	return l0
g:
	K = m.G0
	c = K + -64
	m.G0 = c
	L = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(L)
	B = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	C = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	D = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	E = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	F = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	if l == 0 {
		goto a
	}
	h = l
	i = 32
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[60]))))
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(N)
	if uint32(h) < 16 {
		goto a
	}
	if 17 < uint32(i) {
		h = int32(uint32(h) >> 4)
		i = i - 1
		goto h
	}
a:
	m.StepsLeft = b - 1
	Fn10871(m, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn624(m, 8518470, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = s - d
	v = u >> 2
	if uint32(k) < uint32(v) {
		goto j
	}
	w = k
k:
	if 2147483640 <= uint32(u) {
		goto l
	}
	e = w
m:
	if e == 0 {
		goto n
	}
	if 536870912 <= uint32(e) {
		goto i
	}
	l = e << 3
	m.StepsLeft = b - 1
	x = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto g
	}
	n = x
o:
	o = g + n
	*(*int64)(unsafe.Add(a, uint32(o))) = p
	y = o - t<<3
	if g != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = n + e<<3
	z = o + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = y
	if d != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	m.StepsLeft = b
	return l0
j:
	w = v
	goto k
l:
	e = 536870911
	goto m
n:
	n = 0
	goto o
p:
	base.MemoryCopy(m, y, d, g)
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn4279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, E, F, g, j, k, l, G, H, n, c, t, e, I, J, u int32
	var v, h, i, K, L, w, x, y, N, O, z, A, B, C, o, D int32
	var p, q, P, r, Q, d, s, R int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(E) <= 19 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = (0-j)&7 + j
	l = k + 20
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(G) < uint32(l))|base.B2i32(uint32(l) < uint32(j)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	if k != 0 {
		c = k
		goto d
	}
b:
	m.StepsLeft = b - 1
	H = Fn2611(m, f, 20)
	a = m.M
	b = m.StepsLeft
	n = H
e:
	if n == 0 {
		goto f
	}
	c = n
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = 25408692
	I = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if I != 0 {
		goto g
	}
h:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = e + 4
	if u == v {
		goto a
	}
	h = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+28))
	m.StepsLeft = b - 1
	w = m.T0[L].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w < x {
		goto j
	}
	y = x
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+32))
	m.StepsLeft = b - 1
	z = m.T0[O].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z < A {
		goto l
	}
	B = z
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if C != 0 {
		goto n
	}
	p = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if p != P {
		p = q
		goto o
	}
	r = q
p:
	if r != v {
		h = r
		goto i
	}
a:
	m.StepsLeft = b
	return c
f:
	Q = m.G0
	d = Q - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8402548
	s = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, s, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn973(m, R, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = s
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	F = Fn2612(m, f, 20)
	a = m.M
	b = m.StepsLeft
	n = F
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 8589934593
	goto h
j:
	y = w
	goto k
l:
	B = A
	goto m
n:
	o = C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D != 0 {
		o = D
		goto q
	}
	r = o
	goto p
}
func Fn4328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, K, b, L, N, O, r, k, l, P, Q, s, R, t, n, u int32
	var h, S, v, o, w, p, i, T, c, U, V, x, y, z, f, W int32
	var X, Y, A, B, e, C, Z, aa, ab, ac, ad, ae, af, j, ag, ah int32
	var D, E, q, F, ai, aj, ak, G, al, am, an, ao, H int32
	var I, J int64
	g = 0
	K = m.G0
	b = K - 48
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = d - 1
	O = Fn6855(m, l0, L, N, b+12, b+24)
	a = m.M
	d = m.StepsLeft
	if O == g {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if I&1095216660480 == 0 {
		goto a
	}
	r = base.I32_wrap_i64(I)
	if r&24 != 0 {
		goto a
	}
	k = int32(uint32(r) >> 8)
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	s = int32(uint32(Q)>>6) & 31
	if uint32(k) < uint32(s) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	t = R + (k-s)<<3
f:
	J = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = J
	if J == -506806140928 {
		goto a
	}
	H = 1
g:
	m.G0 = b + 48
	m.StepsLeft = d
	return H
a:
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(n)
	u = 12
	h = l0 + u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	v = 32
	o = b + v
	w = 20
	p = b + w
	i = b + 40
	T = m.G0
	c = T - v
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 48
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	if x != 0 {
		goto b
	}
	D = y
	E = h
h:
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(q)
	F = 1
i:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	m.G0 = c + 32
	if F != 0 {
		goto j
	}
	G = g
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	H = G
	goto g
e:
	t = l + k<<3 + 16
	goto f
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	z = Fn6853(m, l0, c+16, c+28, p, i)
	a = m.M
	d = m.StepsLeft
	if z != 0 {
		goto l
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	F = z
	goto i
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = ah
	E = ag
	goto h
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 0
	if base.B2i32(base.B2i32(e == 25511560)|base.B2i32(e == 25511672)|(base.B2i32(e == 25511648)|base.B2i32(e == 25511608))|(base.B2i32(e == 25511536)|base.B2i32(e == 25511512)|(base.B2i32(e == 25511488)|base.B2i32(e == 25511584))) == C)&base.B2i32(e != 25511464) == C {
		goto p
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if aa&48 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ab != 25500332 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f+24)))
	j = ac
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	if j != 0 {
		goto b
	}
q:
	goto n
l:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if W == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	goto m
p:
	Z = *(*int32)(unsafe.Add(a, uint32(f+16)))
	j = Z
	goto d
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if ad&2 != 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	j = af
	goto d
j:
	m.StepsLeft = d - 1
	ak = Fn4329(m, l0, o, p, l2, i, l3)
	a = m.M
	d = m.StepsLeft
	G = ak
	goto k
}
func Fn4381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, I, o, p, J, K, L, N, q, k, r, O, d, P int32
	var Q, y, z, R, A, s, S, T, U, V, e, W, t, X, B, C int32
	var Y, h, Z, f, i, l, aa, u, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, v, al, j, am, an, ao, ap, aq, ar, as, at, au, n, av int32
	var aw, ax, ay, az, D, E, F, w, aA, g, x int64
	G = m.G0
	c = G - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(H) < uint32(I) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G0
	n = au - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	m.StepsLeft = b - 1
	av = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = av
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = c + 16
	m.StepsLeft = b - 1
	Fn4698(m, o, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aw = Fn4943(m, l2, o, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aw
	p = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(L) <= uint32(K) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	N = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	q = c + 40
	k = c + 24
	r = c + 8
	O = m.G0
	d = O - 32
	m.G0 = d
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	if ay<<32 == -541165879296 {
		goto d
	}
	m.StepsLeft = b - 1
	P = Fn1810(m, l1, q)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto d
	}
	e = 0
c:
	m.G0 = d + 32
	if e != 0 {
		goto i
	}
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	m.G0 = c + 48
	m.StepsLeft = b
	return e
d:
	az = int64(*(*uint32)(unsafe.Add(a, uint32(k)+4)))
	if az<<32 == -541165879296 {
		goto k
	}
	m.StepsLeft = b - 1
	Q = Fn1810(m, l1, k)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		e = 0
		goto c
	}
k:
	D = *(*int64)(unsafe.Add(a, uint32(k)))
	E = -4294967296
	F = D & E
	w = *(*int64)(unsafe.Add(a, uint32(q)))
	if w&E != -493921239040 {
		goto l
	}
	if F == -493921239040 {
		goto m
	}
n:
	y = 0
	m.StepsLeft = b - 1
	Fn1069(m, l1, 693, y)
	a = m.M
	b = m.StepsLeft
	e = y
	goto c
m:
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(w)
	z = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = d + 20
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(aA)
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	m.StepsLeft = b - 1
	s = Fn5376(m, l1, d+28, d+16)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto o
	}
p:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	e = base.B2i32(s != 0)
	goto c
l:
	if F == -493921239040 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = w&D&4294967295 | -541165879296
	e = 1
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(s) | -493921239040
	goto p
i:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	t = W - 1
	X = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	B = *(*int32)(unsafe.Add(a, uint32(X)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(C) <= uint32(t) {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	h = Y + t<<3
	Z = m.G0
	f = Z - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(g)
	l = i & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if ab == 0 {
		goto b
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(ac)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if ad == 1 {
		goto q
	}
r:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn3508(m, ai, i, ak)
	a = m.M
	b = m.StepsLeft
b:
	x = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(h))) = x
	if uint64(x) < 18446743571198377984 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&-1048576)))
	if v == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(g) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	m.StepsLeft = b - 1
	Fn1422(m, v, v, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	goto j
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if af != ah {
		goto b
	}
	goto r
e:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if am != 1 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if h == an {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1413(m, j, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	al = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if al != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn4382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, I, o, p, J, K, L, N, q, k, r, O, d, P int32
	var Q, y, z, R, A, s, S, T, U, V, e, W, t, X, B, C int32
	var Y, h, Z, f, i, l, aa, u, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, v, al, j, am, an, ao, ap, aq, ar, as, at, au, n, av int32
	var aw, ax, ay, az, D, E, F, w, aA, g, x int64
	G = m.G0
	c = G - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(H) < uint32(I) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G0
	n = au - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	m.StepsLeft = b - 1
	av = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = av
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = c + 16
	m.StepsLeft = b - 1
	Fn4698(m, o, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aw = Fn4943(m, l2, o, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aw
	p = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(L) <= uint32(K) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	N = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	q = c + 40
	k = c + 24
	r = c + 8
	O = m.G0
	d = O - 32
	m.G0 = d
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	if ay<<32 == -541165879296 {
		goto d
	}
	m.StepsLeft = b - 1
	P = Fn1810(m, l1, q)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto d
	}
	e = 0
c:
	m.G0 = d + 32
	if e != 0 {
		goto i
	}
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	m.G0 = c + 48
	m.StepsLeft = b
	return e
d:
	az = int64(*(*uint32)(unsafe.Add(a, uint32(k)+4)))
	if az<<32 == -541165879296 {
		goto k
	}
	m.StepsLeft = b - 1
	Q = Fn1810(m, l1, k)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		e = 0
		goto c
	}
k:
	D = *(*int64)(unsafe.Add(a, uint32(k)))
	E = -4294967296
	F = D & E
	w = *(*int64)(unsafe.Add(a, uint32(q)))
	if w&E != -493921239040 {
		goto l
	}
	if F == -493921239040 {
		goto m
	}
n:
	y = 0
	m.StepsLeft = b - 1
	Fn1069(m, l1, 693, y)
	a = m.M
	b = m.StepsLeft
	e = y
	goto c
m:
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(w)
	z = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = d + 20
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(aA)
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	m.StepsLeft = b - 1
	s = Fn5378(m, l1, d+28, d+16)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto o
	}
p:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	e = base.B2i32(s != 0)
	goto c
l:
	if F == -493921239040 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = (w|D)&4294967295 | -541165879296
	e = 1
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(s) | -493921239040
	goto p
i:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	t = W - 1
	X = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	B = *(*int32)(unsafe.Add(a, uint32(X)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(C) <= uint32(t) {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	h = Y + t<<3
	Z = m.G0
	f = Z - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(g)
	l = i & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if ab == 0 {
		goto b
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(ac)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if ad == 1 {
		goto q
	}
r:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn3508(m, ai, i, ak)
	a = m.M
	b = m.StepsLeft
b:
	x = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(h))) = x
	if uint64(x) < 18446743571198377984 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&-1048576)))
	if v == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(g) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	m.StepsLeft = b - 1
	Fn1422(m, v, v, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	goto j
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if af != ah {
		goto b
	}
	goto r
e:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if am != 1 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if h == an {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1413(m, j, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	al = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if al != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn4383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, I, o, p, J, K, L, N, q, k, r, O, d, P int32
	var Q, y, z, R, A, s, S, T, U, V, e, W, t, X, B, C int32
	var Y, h, Z, f, i, l, aa, u, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, v, al, j, am, an, ao, ap, aq, ar, as, at, au, n, av int32
	var aw, ax, ay, az, D, E, F, w, aA, g, x int64
	G = m.G0
	c = G - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(H) < uint32(I) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G0
	n = au - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	m.StepsLeft = b - 1
	av = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = av
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = c + 16
	m.StepsLeft = b - 1
	Fn4698(m, o, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aw = Fn4943(m, l2, o, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aw
	p = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(L) <= uint32(K) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	N = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	q = c + 40
	k = c + 24
	r = c + 8
	O = m.G0
	d = O - 32
	m.G0 = d
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	if ay<<32 == -541165879296 {
		goto d
	}
	m.StepsLeft = b - 1
	P = Fn1810(m, l1, q)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto d
	}
	e = 0
c:
	m.G0 = d + 32
	if e != 0 {
		goto i
	}
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	m.G0 = c + 48
	m.StepsLeft = b
	return e
d:
	az = int64(*(*uint32)(unsafe.Add(a, uint32(k)+4)))
	if az<<32 == -541165879296 {
		goto k
	}
	m.StepsLeft = b - 1
	Q = Fn1810(m, l1, k)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		e = 0
		goto c
	}
k:
	D = *(*int64)(unsafe.Add(a, uint32(k)))
	E = -4294967296
	F = D & E
	w = *(*int64)(unsafe.Add(a, uint32(q)))
	if w&E != -493921239040 {
		goto l
	}
	if F == -493921239040 {
		goto m
	}
n:
	y = 0
	m.StepsLeft = b - 1
	Fn1069(m, l1, 693, y)
	a = m.M
	b = m.StepsLeft
	e = y
	goto c
m:
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(w)
	z = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = d + 20
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(aA)
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	m.StepsLeft = b - 1
	s = Fn5377(m, l1, d+28, d+16)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto o
	}
p:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	e = base.B2i32(s != 0)
	goto c
l:
	if F == -493921239040 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = (w^D)&4294967295 | -541165879296
	e = 1
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(s) | -493921239040
	goto p
i:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	t = W - 1
	X = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	B = *(*int32)(unsafe.Add(a, uint32(X)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(C) <= uint32(t) {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	h = Y + t<<3
	Z = m.G0
	f = Z - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(g)
	l = i & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if ab == 0 {
		goto b
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(ac)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if ad == 1 {
		goto q
	}
r:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn3508(m, ai, i, ak)
	a = m.M
	b = m.StepsLeft
b:
	x = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(h))) = x
	if uint64(x) < 18446743571198377984 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&-1048576)))
	if v == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(g) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	m.StepsLeft = b - 1
	Fn1422(m, v, v, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	goto j
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if af != ah {
		goto b
	}
	goto r
e:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if am != 1 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if h == an {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1413(m, j, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	al = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if al != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn4386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, x, k, l, y, z, A, B, r, s, C, n, D, t int32
	var u, E, f, F, d, g, i, G, o, H, I, J, K, L, N, O int32
	var P, Q, R, p, S, h, T, U, V, W, X, Y, Z, aa, ab, j int32
	var ac int32
	var ad, ae, e, q int64
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(w) < uint32(x) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G0
	j = ab - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = c - 1
	ac = Fn10873(m, 8584077, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = ac
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = b + 16
	m.StepsLeft = c - 1
	Fn4698(m, k, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ad = Fn4943(m, l2, k, 0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	l = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(A) <= uint32(z) {
		goto f
	}
	m.StepsLeft = c - 1
	Fn4698(m, b, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ae = Fn4943(m, l2, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	B = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	r = b + 8
	m.StepsLeft = c - 1
	s = Fn5201(m, l1, b+40, b+24, r)
	a = m.M
	c = m.StepsLeft
	if s != 0 {
		goto g
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	m.G0 = b + 48
	m.StepsLeft = c
	return s
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = C - 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	t = *(*int32)(unsafe.Add(a, uint32(D)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(u) <= uint32(n) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	f = E + n<<3
	F = m.G0
	d = F - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if H == 0 {
		goto b
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J == 1 {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[17])))
	m.StepsLeft = c - 1
	Fn3508(m, P, g, R)
	a = m.M
	c = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	if uint64(q) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if p == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = c - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = d + 16
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if L != O {
		goto b
	}
	goto j
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == U {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1413(m, h, d+12)
	a = m.M
	c = m.StepsLeft
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if S != 0 {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, x, k, l, y, z, A, B, r, s, C, n, D, t int32
	var u, E, f, F, d, g, i, G, o, H, I, J, K, L, N, O int32
	var P, Q, R, p, S, h, T, U, V, W, X, Y, Z, aa, ab, j int32
	var ac int32
	var ad, ae, e, q int64
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(w) < uint32(x) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G0
	j = ab - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = c - 1
	ac = Fn10873(m, 8584077, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = ac
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = b + 16
	m.StepsLeft = c - 1
	Fn4698(m, k, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ad = Fn4943(m, l2, k, 0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	l = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(A) <= uint32(z) {
		goto f
	}
	m.StepsLeft = c - 1
	Fn4698(m, b, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ae = Fn4943(m, l2, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	B = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	r = b + 8
	m.StepsLeft = c - 1
	s = Fn5196(m, l1, b+40, b+24, r)
	a = m.M
	c = m.StepsLeft
	if s != 0 {
		goto g
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	m.G0 = b + 48
	m.StepsLeft = c
	return s
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = C - 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	t = *(*int32)(unsafe.Add(a, uint32(D)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(u) <= uint32(n) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	f = E + n<<3
	F = m.G0
	d = F - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if H == 0 {
		goto b
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J == 1 {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[17])))
	m.StepsLeft = c - 1
	Fn3508(m, P, g, R)
	a = m.M
	c = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	if uint64(q) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if p == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = c - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = d + 16
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if L != O {
		goto b
	}
	goto j
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == U {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1413(m, h, d+12)
	a = m.M
	c = m.StepsLeft
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if S != 0 {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, x, k, l, y, z, A, B, r, s, C, n, D, t int32
	var u, E, f, F, d, g, i, G, o, H, I, J, K, L, N, O int32
	var P, Q, R, p, S, h, T, U, V, W, X, Y, Z, aa, ab, j int32
	var ac int32
	var ad, ae, e, q int64
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(w) < uint32(x) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G0
	j = ab - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = c - 1
	ac = Fn10873(m, 8584077, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = ac
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = b + 16
	m.StepsLeft = c - 1
	Fn4698(m, k, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ad = Fn4943(m, l2, k, 0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	l = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(A) <= uint32(z) {
		goto f
	}
	m.StepsLeft = c - 1
	Fn4698(m, b, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ae = Fn4943(m, l2, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	B = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	r = b + 8
	m.StepsLeft = c - 1
	s = Fn5192(m, l1, b+40, b+24, r)
	a = m.M
	c = m.StepsLeft
	if s != 0 {
		goto g
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	m.G0 = b + 48
	m.StepsLeft = c
	return s
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = C - 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	t = *(*int32)(unsafe.Add(a, uint32(D)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(u) <= uint32(n) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	f = E + n<<3
	F = m.G0
	d = F - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if H == 0 {
		goto b
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J == 1 {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[17])))
	m.StepsLeft = c - 1
	Fn3508(m, P, g, R)
	a = m.M
	c = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	if uint64(q) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if p == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = c - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = d + 16
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if L != O {
		goto b
	}
	goto j
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == U {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1413(m, h, d+12)
	a = m.M
	c = m.StepsLeft
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if S != 0 {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, C, D, n, E, o, F, u, v, G, g, H, e, h, j int32
	var I, p, J, K, L, N, O, P, Q, R, S, T, q, U, i, V int32
	var W, X, k, Y int32
	var l, w, x, y, z, f, r int64
	var s, t, c, A float64
	B = m.G0
	d = B - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(C) < uint32(D) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G0
	k = X - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	m.StepsLeft = b - 1
	Y = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = Y
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(l) {
		goto f
	}
	if uint64(l) < 18446743528248705024 {
		goto g
	}
	s = base.F64_convert_i32_s(base.I32_wrap_i64(l))
h:
	t = base.F64_ceil(s)
	if base.F64_lt(s, base.F64_add(t, float64(-0.5))) != 0 {
		goto i
	}
	c = t
j:
	w = base.I64_reinterpret_f64(c)
	x = w & 9223372036854775807
	y = 9218868437227405312
	n = 0
	if base.B2i32(w == int64(-9223372036854775807-1))|base.B2i32(x == y)|base.B2i32(uint64(y) < uint64(x))|base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == n)|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == n)|base.F64_ne(c, base.F64_trunc(c))) == n {
		goto k
	}
	if base.F64_ne(c, c) != 0 {
		goto l
	}
	A = c
m:
	z = base.I64_reinterpret_f64(A)
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	E = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	o = E - 1
	F = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	u = *(*int32)(unsafe.Add(a, uint32(F)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(v) <= uint32(o) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	g = G + o<<3
	H = m.G0
	e = H - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	j = h & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if J == 0 {
		goto b
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(K)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if L == 1 {
		goto o
	}
p:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn3508(m, R, h, T)
	a = m.M
	b = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = r
	if uint64(r) < 18446743571198377984 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if q == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(f) {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, q, q, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
g:
	s = base.F64_reinterpret_i64(l)
	goto h
i:
	c = base.F64_add(t, float64(-1))
	goto j
k:
	z = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c)) | -541165879296
	goto n
l:
	A = math.Float64frombits(uint64(0x7ff8000000000000))
	goto m
o:
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+68))
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if O != Q {
		goto b
	}
	goto p
c:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if V != 1 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == W {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	U = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if U != 0 {
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, L, N, e, u, O, v, w, P, Q, R, x, S, T, d int32
	var p, U, V, W, X, Y, y, h, z, Z, aa, A, B, C, ab, D int32
	var ac, ad, ae, E, F, G, l, af, ag, ah, q, ai, H, I, aj, i int32
	var ak, f, j, n, al, r, am, an, ao, ap, aq, ar, as, at, au, av int32
	var s, aw, k, ax, ay, az, aA, aB, o, aC int32
	var J, g, t int64
	K = m.G0
	c = K - 48
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(L) < uint32(N) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G0
	o = aB - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	m.StepsLeft = b - 1
	aC = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = aC
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, e, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	J = Fn4943(m, l2, e, 0)
	a = m.M
	b = m.StepsLeft
	if J&-4294967296 != -498216206336 {
		goto g
	}
	u = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = c + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	w = base.I32_wrap_i64(J)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	S = 9
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	T = m.G0
	d = T - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if p == x {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	V = *(*int32)(unsafe.Add(a, uint32(U)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V+56)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if p != X {
		goto c
	}
	m.StepsLeft = b - 1
	Y = Fn5435(m, l1, e)
	a = m.M
	b = m.StepsLeft
	l = Y
h:
	m.G0 = d + 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if l != 0 {
		goto i
	}
j:
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	m.G0 = c + 48
	m.StepsLeft = b
	return base.B2i32(l != 0)
k:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if y == 45 {
		goto l
	}
	h = y
m:
	if base.B2i32(28 <= uint32(h))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(h)%32))&1 == 0) != 0 {
		goto k
	}
	z = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[33])))
	m.StepsLeft = b - 1
	A = Fn5881(m, l1, 25377512, Z, p, aa, z)
	a = m.M
	b = m.StepsLeft
	B = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	if A != 0 {
		goto n
	}
	E = z
	F = C
	G = B
o:
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	l = E
	goto h
l:
	h = 2
	goto m
n:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	D = 0
	m.StepsLeft = b - 1
	ac = Fn1633(m, l1, h, base.B2i32(ab != D), d+12, D)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = ac
	F = ae
	G = ad
	goto o
i:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(l) | -498216206336
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	q = ah - 1
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(I) <= uint32(q) {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	i = aj + q<<3
	ak = m.G0
	f = ak - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	j = base.I32_wrap_i64(g)
	n = j & -1048576
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if al != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+32))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if am == 0 {
		goto b
	}
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(an)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ao == 1 {
		goto p
	}
q:
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn3508(m, at, j, av)
	a = m.M
	b = m.StepsLeft
b:
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i))) = t
	if uint64(t) < 18446743571198377984 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&-1048576)))
	if s == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(g) {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, s, s, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	goto j
p:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar+172)))
	if aq != as {
		goto b
	}
	goto q
d:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if ax != 1 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if i == ay {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1413(m, k, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if aw != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	goto a
}
func Fn4478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, f, y, z, A, l, B, n, C, r, s, D, g int32
	var E, d, h, j, F, o, G, H, I, J, K, L, N, O, P, Q int32
	var p, R, i, S, T, U, V, W, k, X int32
	var t, u, e, q int64
	v = m.G0
	c = v - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(w) < uint32(x) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G0
	k = W - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	m.StepsLeft = b - 1
	X = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = X
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8622456
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if t&-4294967296 != -541165879296 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(z) <= uint32(y) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if u&-4294967296 != -493921239040 {
		goto f
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(u)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 32
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	l = Fn5382(m, l1, c+28, base.I64_extend32_s(t))
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto i
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(l != 0)
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(l) | -493921239040
	B = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = B - 1
	C = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(s) <= uint32(n) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	g = D + n<<3
	E = m.G0
	d = E - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(e)
	j = h & -1048576
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if F != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if G == 0 {
		goto b
	}
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(H)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if I == 1 {
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn3508(m, O, h, Q)
	a = m.M
	b = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(g))) = q
	if uint64(q) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if p == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+68))
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L+172)))
	if K != N {
		goto b
	}
	goto l
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if S != 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == T {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	R = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if R != 0 {
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, f, y, z, A, l, B, n, C, r, s, D, g int32
	var E, d, h, j, F, o, G, H, I, J, K, L, N, O, P, Q int32
	var p, R, i, S, T, U, V, W, k, X int32
	var t, u, e, q int64
	v = m.G0
	c = v - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(w) < uint32(x) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G0
	k = W - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	m.StepsLeft = b - 1
	X = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = X
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8622456
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if t&-4294967296 != -541165879296 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(z) <= uint32(y) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if u&-4294967296 != -493921239040 {
		goto f
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(u)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 32
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	l = Fn5381(m, l1, c+28, base.I64_extend32_s(t))
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto i
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(l != 0)
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(l) | -493921239040
	B = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = B - 1
	C = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(s) <= uint32(n) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	g = D + n<<3
	E = m.G0
	d = E - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(e)
	j = h & -1048576
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if F != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if G == 0 {
		goto b
	}
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(H)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if I == 1 {
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn3508(m, O, h, Q)
	a = m.M
	b = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(g))) = q
	if uint64(q) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if p == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+68))
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L+172)))
	if K != N {
		goto b
	}
	goto l
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if S != 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == T {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	R = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if R != 0 {
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, j, k, c, l, z, d, A, B, C, D, f, g, E, n, o int32
	var F, G, H, p, I, J, K, q, L, N, h, O, P, Q, r, R int32
	var S, T, U, V, s, e, W, t, X, Y, Z, u, aa, ab, ac, v int32
	var ad, ae, i, af, ag, ah, w, ai, aj, ak, al, am, an, ao, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if j != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	k = l1 + 16
	c = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	z = *(*int32)(unsafe.Add(a, uint32(l)+72))
	d = *(*int32)(unsafe.Add(a, uint32(z+56)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == c {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c != C {
		goto a
	}
	f = 23
	g = 1148
b:
	E = *(*int32)(unsafe.Add(a, uint32(g+l)+4))
	if E == 0 {
		m.StepsLeft = b - 1
		Fn11172(m, l1, f, 0, 26)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return
	}
g:
	n = l1 + 16
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o == F {
		goto h
	}
	p = o
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = 102
	*(*uint8)(unsafe.Add(a, uint32(p+I))) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = K + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = q
	h = q
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if O == h {
		goto k
	}
	r = h
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(r+R))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = T + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = V + s
	e = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = e + s
	m.StepsLeft = b - 1
	Fn4706(m, l1, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l1, base.I64_extend_i32_u(c), 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l1, l3)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn11169(m, l1, e, W, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	if l4 == 0 {
		goto n
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	x = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if x != 0 {
		c = x
		goto e
	}
	goto d
f:
	f = 22
	g = 1140
	goto b
a:
	D = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if c != D {
		goto g
	}
	f = 24
	g = 1156
	goto b
p:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = N
	goto j
h:
	m.StepsLeft = b - 1
	G = Fn1773(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = H
	goto i
q:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(U)
	goto m
k:
	m.StepsLeft = b - 1
	P = Fn1773(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = Q
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if t == X {
		goto r
	}
	u = t
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = 64
	*(*uint8)(unsafe.Add(a, uint32(u+aa))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = v
	i = v
t:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if af == i {
		goto u
	}
	w = i
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(w+ai))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ak + 1
w:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = am + 1
	m.StepsLeft = b - 1
	Fn4706(m, l1, e)
	a = m.M
	b = m.StepsLeft
	goto o
x:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = ae
	goto t
r:
	m.StepsLeft = b - 1
	Y = Fn11088(m, k, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = Z
	goto s
y:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(al)
	goto w
u:
	m.StepsLeft = b - 1
	ag = Fn11088(m, k, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = ah
	goto v
}
func Fn4884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, g, s, t, u, h, v, w, x, i, y, z, d, A int32
	var B, C, j, D, k, E, l, F, G, e, H, I, J, K, n, L int32
	var N, o, O, P, f, Q, R, S, p, T, U, V int32
	q = l1
	r = l2
	c = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == s {
		goto a
	}
	h = g
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = 156
	*(*uint8)(unsafe.Add(a, uint32(h+v))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = x + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	d = i
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == d {
		goto d
	}
	j = d
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j+D))) = uint8(k)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = E + k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	e = l
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == e {
		goto g
	}
	n = e
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(n+L))) = uint8(q)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = N + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	f = o
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Q == f {
		goto j
	}
	p = f
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(p+T))) = uint8(r)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
l:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = z
	goto c
a:
	m.StepsLeft = b - 1
	t = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = u
	goto b
m:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = G
	goto f
d:
	m.StepsLeft = b - 1
	B = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = C
	goto e
n:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = P
	goto i
g:
	m.StepsLeft = b - 1
	J = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = K
	goto h
o:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(V)
	m.StepsLeft = b - 1
	Fn4706(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	R = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = S
	goto k
}
func Fn5025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, ah, ai, aj, e, o, ak, x, al, y, p, am, an, z, A int32
	var ao, ap, B, aq, C, D, ar, as, q, at, au, k, av, r, aw, E int32
	var f, ax, d, l, F, j, ay, az, aA, G, aB, aC, aD, H, I, s int32
	var J, aE, aF, t, aG, K, aH, g, aI, aJ, aK, L, N, aL, u, aM int32
	var h, aN, n, O, aO, aP, aQ, P, aR, Q, aS, R, aT, S, T, U int32
	var V, aU, aV, W, X, Y, v, aW, aX, aY, Z, aZ, aa, a0, a1, a2 int32
	var a3, a4, ab, a5, a6, a7, i, ac, a8, a9, ad, w, ba, ae, bb, bc int32
	var bd int32
	var af int64
	ag = m.G0
	c = ag - 32
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	if e == 0 {
		goto b
	}
	o = e & -1048576
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if ak != 0 {
		goto b
	}
	x = o - -64
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(e)>>6)&16380-256)))))
	y = int32(uint32(e) >> 3)
	if int32(uint32(al)>>(uint(y)%32))&1 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+32))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if am != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aq == 1 {
		goto b
	}
	C = 1
	D = y&131071 + C
	ar = 0
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(as)>>(uint(D)%32))&C == ar {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = *(*int32)(unsafe.Add(a, uint32(k)+792))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(k)+792)) = av + r
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = k
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aw
	E = 16
	f = c + E
	ax = m.G0
	d = ax - E
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	switch l & 7 {
	case 0:
		goto h
	default:
		t = r
	case 4:
		goto i
	}
d:
	m.G0 = d + 16
	if t != 0 {
		goto j
	}
	ad = 0
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = q
	if q != 0 {
		goto l
	}
	ae = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ae
	if w != 0 {
		goto n
	}
o:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	m.G0 = c + 32
	m.StepsLeft = b
	return ad
g:
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	z = 7
	A = e & z
	if A == z {
		goto p
	}
	B = A
q:
	m.StepsLeft = b - 1
	Fn3508(m, an, e&-8, B)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[17])))
	B = ap
	goto q
i:
	F = 4
	j = l ^ F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 28
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if az != -1 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if G == aB {
		s = j
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if aC != 1 {
		goto s
	}
	H = j
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	m.StepsLeft = b - 1
	I = Fn6029(m, l1, d+12)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		s = I
		goto c
	}
	J = 0
u:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	t = J
	goto d
h:
	m.StepsLeft = b - 1
	Fn3402(m, l1, l)
	a = m.M
	b = m.StepsLeft
	t = r
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = s | 4
	J = 1
	goto u
r:
	m.StepsLeft = b - 1
	Fn3403(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = aA
	goto c
s:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	H = aD
	goto t
j:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 12
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aH
	g = c + 28
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	L = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if L == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if N == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aL = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, g, f, l4)
	a = m.M
	b = m.StepsLeft
	ac = aL
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ad = ac
	goto k
e:
	u = 0
	aM = m.G0
	h = aM - 16
	m.G0 = h
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(u)
	m.StepsLeft = b - 1
	aN = Fn6997(m, l1, g, f, h+8)
	a = m.M
	b = m.StepsLeft
	if aN == u {
		i = u
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if O == 0 {
		goto w
	}
	R = 1
	af = *(*int64)(unsafe.Add(a, uint32(h)+8))
	switch base.I32_wrap_i64(int64(uint64(af)>>32))&255 - 3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	v = base.I32_wrap_i64(af)
f:
	if v&1 == 0 {
		goto z
	}
	if O == 4 {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	Z = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if Z != 0 {
		goto B
	}
	aa = 0
C:
	m.StepsLeft = b - 1
	a0 = Fn7018(m, l1, aa, g, f, l4)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		i = 0
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a1 != 0 {
		i = 1
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if a2 == 3 {
		goto D
	}
	ab = 0
	m.StepsLeft = b - 1
	a5 = Fn5900(m, l1, g, f)
	a = m.M
	b = m.StepsLeft
	if a5 == ab {
		i = ab
		goto a
	}
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	a7 = Fn6704(m, l1, g, a6)
	a = m.M
	b = m.StepsLeft
	i = a7
a:
	m.G0 = h + 16
	ac = i
	goto v
w:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if P != 0 {
		goto F
	}
	Q = 0
G:
	m.StepsLeft = b - 1
	aS = Fn7018(m, l1, Q, g, f, l4)
	a = m.M
	b = m.StepsLeft
	i = aS
	goto a
F:
	aR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = aR
	goto G
y:
	V = 7
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	W = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(W) < 25494368 {
		goto H
	}
	X = V
I:
	if uint32(W) < 25494080 {
		goto J
	}
	Y = X
K:
	v = Y
	goto f
x:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	S = *(*int32)(unsafe.Add(a, uint32(aT-16)))
	if S&32 != 0 {
		goto L
	}
	T = 7
M:
	if S&64 != 0 {
		goto N
	}
	U = T
O:
	v = U
	goto f
L:
	T = 6
	goto M
N:
	U = 2
	goto O
H:
	X = 2
	goto I
J:
	Y = V
	goto K
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 10
	i = R
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 10
	i = R
	goto a
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = aZ
	goto C
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn1165(m, a3, a4)
	a = m.M
	b = m.StepsLeft
	goto E
l:
	ba = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ae = ba
	goto m
n:
	bb = *(*int32)(unsafe.Add(a, uint32(w)+792))
	*(*int32)(unsafe.Add(a, uint32(w)+792)) = bb - 1
	goto o
}
func Fn5035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, N, O, P, e, j, Q, r, R, s, k, S, T, t, u int32
	var U, V, v, W, w, x, X, Y, l, Z, aa, g, ab, n, ac, y int32
	var h, ad, d, i, z, f, ae, af, ag, A, ah, ai, aj, B, C, o int32
	var D, ak, al, p, am, E, an, F, ao, ap, aq, G, H, ar, as, I int32
	var at, au, J, q, av, K, aw, ax, ay int32
	L = m.G0
	c = L - 32
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if e == 0 {
		goto a
	}
	j = e & -1048576
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q != 0 {
		goto a
	}
	r = j - -64
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(e)>>6)&16380-256)))))
	s = int32(uint32(e) >> 3)
	if int32(uint32(R)>>(uint(s)%32))&1 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if S != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if W == 1 {
		goto a
	}
	w = 1
	x = s&131071 + w
	X = 0
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(Y)>>(uint(x)%32))&w == X {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
a:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+792))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(g)+792)) = ab + n
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ac
	y = 16
	h = c + y
	ad = m.G0
	d = ad - y
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	switch i & 7 {
	case 0:
		goto f
	default:
		p = n
	case 4:
		goto g
	}
c:
	m.G0 = d + 16
	if p != 0 {
		goto h
	}
	J = 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = l
	if l != 0 {
		goto j
	}
	K = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = K
	if q != 0 {
		goto l
	}
m:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	m.G0 = c + 32
	m.StepsLeft = b
	return J
e:
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = 7
	u = e & t
	if u == t {
		goto n
	}
	v = u
o:
	m.StepsLeft = b - 1
	Fn3508(m, T, e&-8, v)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[17])))
	v = V
	goto o
g:
	z = 4
	f = i ^ z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d + z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 28
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != -1 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if A == ah {
		o = f
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if ai != 1 {
		goto q
	}
	B = f
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	m.StepsLeft = b - 1
	C = Fn6029(m, l1, d+12)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		o = C
		goto b
	}
	D = 0
s:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	p = D
	goto c
f:
	m.StepsLeft = b - 1
	Fn3402(m, l1, i)
	a = m.M
	b = m.StepsLeft
	p = n
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = o | 4
	D = 1
	goto s
p:
	m.StepsLeft = b - 1
	Fn3403(m, l1, f)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = ag
	goto b
q:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	B = aj
	goto r
h:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 12
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	F = c + 28
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	G = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if G == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ar = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, F, h, l4)
	a = m.M
	b = m.StepsLeft
	I = ar
t:
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	J = I
	goto i
d:
	m.StepsLeft = b - 1
	as = Fn7006(m, l1, F, h, l4)
	a = m.M
	b = m.StepsLeft
	I = as
	goto t
j:
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = av
	goto k
l:
	aw = *(*int32)(unsafe.Add(a, uint32(q)+792))
	*(*int32)(unsafe.Add(a, uint32(q)+792)) = aw - 1
	goto m
}
func Fn5148(m *base.Module, l0 int32) int32 {
	var d, b, e, g, c, h, f, i, j, a int32
	d = 0
	if uint32((l0+1256)&65535) < 1479 {
		a = d
		goto a
	}
	if uint32(l0) <= 1415 {
		goto b
	}
	if uint32(l0) <= 8188 {
		goto c
	}
	if uint32(l0) < 64256 {
		a = d
		goto a
	}
	a = base.B2i32(uint32((l0+1261)&65535) < 65524)
a:
	return a
b:
	b = 1
	if l0&2015 == 912 {
		a = b
		goto a
	}
	if l0 <= 495 {
		goto d
	}
	if base.B2i32(l0 == 496)|base.B2i32(l0 == 1415) != 0 {
		a = b
		goto a
	}
e:
	a = 0
	goto a
d:
	if l0 == 223 {
		a = b
		goto a
	}
	if l0 != 329 {
		goto e
	}
	a = b
	goto a
c:
	if uint32(l0) <= 7834 {
		goto f
	}
	if uint32(l0) < 8016 {
		a = d
		goto a
	}
	e = 1
	g = 65535
	if base.B2i32(l0&8185 == 8016)|base.B2i32(uint32((l0-8064)&g) < 48)|base.B2i32(uint32((l0-8114)&g) < 3) != 0 {
		a = e
		goto a
	}
	c = l0 & 8190
	if c == 8118 {
		a = e
		goto a
	}
	h = (l0 - 8124) & 65535
	if base.B2i32(uint32(h) <= 8)&(int32(base.Ui32(int32(449))>>(uint(h)%32))&1) != 0 {
		a = e
		goto a
	}
	f = 65535
	i = l0 & f
	j = 3
	a = base.B2i32(i == 8188) | (base.B2i32(i == 8140) | base.B2i32(c == 8134) | base.B2i32(l0&8186 == 8146) | base.B2i32(uint32((l0-8162)&f) < uint32(j)) | base.B2i32(c == 8166) | base.B2i32(uint32((l0-8178)&f) < uint32(j)) | base.B2i32(c == 8182))
	goto a
f:
	a = base.B2i32(7829 < uint32(l0))
	goto a
}
func Fn5175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ab, w, b, n, ac, e, x, y, q, ad, d, ae, af, z, A int32
	var B, j, ag, ah, ai, C, D, f, E, aj, ak, al, am, an, ao, ap int32
	var o, aq, ar, F, G, r, H, as, at, I, au, av, i, aw, ax, ay int32
	var J, K, k, s, az, g, aA, p, L, aB, aC, aD, N, aE, O, aF int32
	var P, aG, Q, R, S, T, aH, aI, U, V, W, t, aJ, aK, aL, X int32
	var aM, Y, aN, aO, aP, aQ, aR, Z, aS, aT, aU, h, aV, aW, u, aX int32
	var aY, v, aZ, a0, a1, a2 int32
	var aa int64
	l = 0
	ab = m.G0
	w = 48
	b = ab - w
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 36
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(l)
	e = b + 44
	x = 32
	y = b + x
	q = b + 16
	ad = m.G0
	d = ad - x
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + w
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	if z != 0 {
		goto b
	}
	F = A
	G = n
i:
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(r)
	H = 1
j:
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	m.G0 = d + 32
	if H == 0 {
		v = l
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 48
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	i = b + 8
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	J = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if J != 0 {
		goto l
	}
m:
	k = b + 12
	s = 0
	az = m.G0
	g = az - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(s)
	m.StepsLeft = c - 1
	aA = Fn6997(m, l0, e, i, g+8)
	a = m.M
	c = m.StepsLeft
	if aA == s {
		h = s
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if L == 0 {
		goto n
	}
	P = 1
	aa = *(*int64)(unsafe.Add(a, uint32(g)+8))
	switch base.I32_wrap_i64(int64(uint64(aa)>>32))&255 - 3 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	t = base.I32_wrap_i64(aa)
d:
	if t&1 == 0 {
		goto q
	}
	if L == 4 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	X = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if X != 0 {
		goto s
	}
	Y = 0
t:
	m.StepsLeft = c - 1
	aN = Fn7018(m, l0, Y, e, i, k)
	a = m.M
	c = m.StepsLeft
	if aN == 0 {
		h = 0
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aO != 0 {
		h = 1
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if aP == 3 {
		goto u
	}
	Z = 0
	m.StepsLeft = c - 1
	aS = Fn5900(m, l0, e, i)
	a = m.M
	c = m.StepsLeft
	if aS == Z {
		h = Z
		goto a
	}
v:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	aU = Fn6704(m, l0, e, aT)
	a = m.M
	c = m.StepsLeft
	h = aU
a:
	m.G0 = g + 16
	if h != 0 {
		goto e
	}
	u = 0
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	v = u
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	m.G0 = b + 48
	m.StepsLeft = c
	return v
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	B = Fn6853(m, l0, d+16, d+28, y, q)
	a = m.M
	c = m.StepsLeft
	if B != 0 {
		goto w
	}
x:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	H = B
	goto j
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = ar
	G = aq
	goto i
z:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 0
	if base.B2i32(base.B2i32(f == 25511560)|base.B2i32(f == 25511672)|(base.B2i32(f == 25511648)|base.B2i32(f == 25511608))|(base.B2i32(f == 25511536)|base.B2i32(f == 25511512)|(base.B2i32(f == 25511488)|base.B2i32(f == 25511584))) == E)&base.B2i32(f != 25511464) == E {
		goto A
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ak&48 != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if al != 25500332 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(j+24)))
	o = am
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	if o != 0 {
		goto b
	}
B:
	goto y
w:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ag == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	goto x
A:
	aj = *(*int32)(unsafe.Add(a, uint32(j+16)))
	o = aj
	goto h
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if an&2 != 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	o = ap
	goto h
k:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -515396075519
	v = 1
	goto c
e:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(base.B2i32(aW == 0)) | -515396075520
	u = 1
	goto f
C:
	m.StepsLeft = c - 1
	aV = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, i, b+12)
	a = m.M
	c = m.StepsLeft
	if aV != 0 {
		goto e
	}
	u = 0
	goto f
l:
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if K != 0 {
		goto C
	}
	goto m
n:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	N = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if N != 0 {
		goto D
	}
	O = 0
E:
	m.StepsLeft = c - 1
	aF = Fn7018(m, l0, O, e, i, k)
	a = m.M
	c = m.StepsLeft
	h = aF
	goto a
D:
	aE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = aE
	goto E
p:
	T = 7
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	U = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(U) < 25494368 {
		goto F
	}
	V = T
G:
	if uint32(U) < 25494080 {
		goto H
	}
	W = V
I:
	t = W
	goto d
o:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(aG-16)))
	if Q&32 != 0 {
		goto J
	}
	R = 7
K:
	if Q&64 != 0 {
		goto L
	}
	S = R
M:
	t = S
	goto d
J:
	R = 6
	goto K
L:
	S = 2
	goto M
F:
	V = 2
	goto G
H:
	W = T
	goto I
q:
	*(*int32)(unsafe.Add(a, uint32(k))) = 10
	h = P
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(k))) = 10
	h = P
	goto a
s:
	aM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = aM
	goto t
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = c - 1
	Fn1165(m, aQ, aR)
	a = m.M
	c = m.StepsLeft
	goto v
}
func Fn5267(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, g, i, u, v, h, w, x, y, z, e, j, k, l, f int32
	var n, A, B, C, o, p, q, r int32
	var s, t, D int64
	d = m.G0
	b = d + -64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if g == 0 {
	} else {
		i = d + -40
		u = *(*int32)(unsafe.Add(a, uint32(l0)))
		v = *(*int32)(unsafe.Add(a, uint32(u)+48))
		m.StepsLeft = c - 1
		m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, i, l0, d+-56, 8536729)
		a = m.M
		c = m.StepsLeft
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		w = *(*int32)(unsafe.Add(a, uint32(h)))
		if w != 0 {
			x = *(*int32)(unsafe.Add(a, uint32(l0)))
			y = *(*int32)(unsafe.Add(a, uint32(x)+48))
			m.StepsLeft = c - 1
			m.T0[y].(func(*base.Module, int32, int32, int32, int32))(m, i, l0, h, 8536725)
			a = m.M
			c = m.StepsLeft
			z = *(*int32)(unsafe.Add(a, uint32(b)+8))
			e = z
		} else {
			e = h
		}
		if e != g {
			*(*int64)(unsafe.Add(a, uint32(l1+24))) = base.I64_extend_i32_u(e)
		} else {
		}
		j = *(*int32)(unsafe.Add(a, uint32(e)+8))
		if j == 0 {
		} else {
			k = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
			l = j
			f = e + 16
			n = k
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				s = *(*int64)(unsafe.Add(a, uint32(f)))
				if 18446743571198377984 <= uint64(s) {
					*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
					*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8413388
					*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
					A = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(A)
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
					m.StepsLeft = c - 1
					Fn3522(m, d+-40, d+-16, d+-52)
					a = m.M
					c = m.StepsLeft
					B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
					if B == 0 {
					} else {
						t = *(*int64)(unsafe.Add(a, uint32(b)+24))
						D = *(*int64)(unsafe.Add(a, uint32(b)+48))
						if t == D {
						} else {
							*(*int64)(unsafe.Add(a, uint32(f))) = t
						}
					}
					C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					o = C
				} else {
					o = n
				}
				p = 1
				q = o + p
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
				r = l - p
				if r != 0 {
					l = r
					f = f + 8
					n = q
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
		}
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn5323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, i, b, t, u, j, v, k, w, l, d, n, x, y, e, z int32
	var f, o, g, A, h, p, B, C, D, q, r, E, F int32
	s = m.G0
	i = 16
	b = s - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(u+56)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	if v&1 != 0 {
		k = 0
		w = m.G0
		l = 16
		d = w - l
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
		n = 1
		m.StepsLeft = c - 1
		x = Fn6547(m, l0, n, 682, n, k)
		a = m.M
		c = m.StepsLeft
		m.G0 = d + l
		if x != 0 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
			if y < 2 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
				e = l0 + 1104
				z = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
				if e == z {
					*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
					f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
					*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = f + 3936
					o = *(*int32)(unsafe.Add(a, uint32(f)+3940))
					*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = o
					*(*int32)(unsafe.Add(a, uint32(o))) = e
					*(*int32)(unsafe.Add(a, uint32(f)+3940)) = e
				} else {
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
				g = l0 + 1128
				A = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
				if g == A {
					*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
					h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
					*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = h + 3816
					p = *(*int32)(unsafe.Add(a, uint32(h)+3820))
					*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = p
					*(*int32)(unsafe.Add(a, uint32(p))) = g
					*(*int32)(unsafe.Add(a, uint32(h)+3820)) = g
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
			}
		}
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		r = B
	} else {
		m.StepsLeft = c - 1
		C = Fn1951(m, l0, b+12, l2)
		a = m.M
		c = m.StepsLeft
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if C != 0 {
			q = D
		} else {
			q = 0
		}
		r = q
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	m.G0 = b + 16
	m.StepsLeft = c
	return r
}
func Fn5336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, b, l, e, n, o, p, f, q, g, h, r, s, t, i int32
	var u, v, w, x, y, z, A, B, C, D, j, E, F int32
	var G, H int64
	k = m.G0
	d = 48
	b = k - d
	m.G0 = b
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	e = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G | -498216206336
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+236))
	f = l0 + d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	h = b + 24
	m.StepsLeft = c - 1
	r = Fn6838(m, l0, l2, h, b+8, 2)
	a = m.M
	c = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if r != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
		H = int64(*(*uint32)(unsafe.Add(a, uint32(u)+2404)))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
		v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
		w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
		x = *(*int32)(unsafe.Add(a, uint32(w)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = x | 4
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | -489626271744
		y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
		m.StepsLeft = c - 1
		z = Fn6838(m, l0, l2, b+44, h, 2)
		a = m.M
		c = m.StepsLeft
		A = *(*int32)(unsafe.Add(a, uint32(b)+16))
		B = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(A))) = B
		C = *(*int32)(unsafe.Add(a, uint32(b)+36))
		D = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(C))) = D
		j = z
	} else {
		j = 0
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	m.G0 = b + 48
	m.StepsLeft = c
	return j
}
func Fn5352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, i, j, as, d, k, at, s, G, H, au, I, J, av, t, aw int32
	var l, K, u, L, N, ax, ay, O, az, aA, aB, aC, e, aD, v, P int32
	var Q, aE, R, aF, w, S, T, aG, aH, U, V, aI, p, x, W, aJ int32
	var y, aK, f, X, aL, aM, Y, Z, aN, n, aO, z, o, aP, A, aa int32
	var ab, aQ, ac, ad, aR, aS, aT, c, ae, aU, af, q, h, aV, ag, ah int32
	var aW, ai, aj, aX, ak, al, am, B, an, g, ao, C, r, ap, aY, D int32
	var aq, aZ, E, ar int32
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if i == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 32769 <= uint32(i) {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if 0 < uint32(aO) {
		goto k
	}
	m.StepsLeft = b - 1
	aT = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = aT
c:
	if c != 0 {
		goto l
	}
m:
	an = 0
n:
	g = an
d:
	if g == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ao == r {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1313)))
	if as != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aK = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	f = aK
e:
	if f == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	X = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(X))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X
	m.StepsLeft = b
	return f
q:
	d = j + 1424
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	G = s + 24
	if uint32(G) <= uint32(at) {
		goto s
	}
	t = 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	K = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if K == 99 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aA+832, K)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, _consts[62]))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aw+aB))))
	if aC != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = v + 8
	Q = v + 24
	if uint32(Q) <= uint32(aD) {
		goto u
	}
	m.StepsLeft = b - 1
	aF = Fn3680(m, e)
	a = m.M
	b = m.StepsLeft
	if aF != 99 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	S = w + 8
	T = w + 24
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(aG) < uint32(T) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	*(*int32)(unsafe.Add(a, uint32(w))) = t | d
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = aH + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	if U != 200 {
		p = S
		goto b
	}
	V = S
v:
	x = e
	W = V
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = d
	y = W
g:
	f = y
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	H = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = d | H
	au = *(*int32)(unsafe.Add(a, uint32(j)+1440))
	I = au + H
	*(*int32)(unsafe.Add(a, uint32(j)+1440)) = I
	J = s + 8
	if I != 200 {
		f = J
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1432)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = d
	f = J
	goto e
b:
	y = p
	goto g
t:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	L = u + 8
	N = u + 24
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(ax) < uint32(N) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	*(*int32)(unsafe.Add(a, uint32(u))) = t | d
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = ay + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	if O != 200 {
		p = L
		goto b
	}
	x = l
	W = L
	goto w
x:
	y = 0
	goto g
a:
	m.StepsLeft = b - 1
	aI = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	p = aI
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(v))) = t | d
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = aE + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	if R == 200 {
		V = P
		goto v
	}
	p = P
	goto b
r:
	m.StepsLeft = b
	return 0
j:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aM + Y
	Z = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, Z)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aN - Y
	g = Z
	goto d
k:
	z = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = A + 24
	if !(uint32(aa) <= uint32(aP)) {
		m.StepsLeft = b - 1
		aS = Fn3395(m, l0, 1, 42, 16, z)
		a = m.M
		b = m.StepsLeft
		c = aS
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = z | ab
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	ac = aQ + ab
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = ac
	ad = A + 8
	if ac != 200 {
		c = ad
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = z
	c = ad
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if int32(uint32(aL&8)>>3) != 0 {
		goto y
	}
	ae = 0
z:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(ae))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if uint32(i) < 3 {
		an = c
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	af = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	q = (i<<2 + 7) & 524280
	if base.B2i32(af == 0)|base.B2i32(1024 < uint32(q)) != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = ag + q
	if uint32(aV) < uint32(ah) {
		goto A
	}
	ak = ag
	al = ah
B:
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	g = c
	goto d
y:
	ae = 8
	goto z
f:
	m.StepsLeft = b - 1
	am = Fn3406(m, aU+996, q, base.B2i32(af != 0))
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(B))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	goto m
A:
	m.StepsLeft = b - 1
	aW = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if aW != 99 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = ai + q
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aX) < uint32(aj) {
		goto f
	}
	ak = ai
	al = aj
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	g = c
	goto d
o:
	m.StepsLeft = b
	return 0
p:
	if r == 0 {
		goto h
	}
	ap = r << 2
	if ap == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ao) < 3 {
		goto D
	}
	D = aY
E:
	if D != 0 {
		goto F
	}
	aq = 4
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(r) < 3 {
		goto H
	}
	E = aZ
I:
	if E != 0 {
		goto J
	}
	ar = 4
K:
	base.MemoryCopy(m, aq, ar, ap)
h:
	m.StepsLeft = b
	return g
D:
	D = g + 8
	goto E
F:
	aq = D
	goto G
H:
	E = C + 8
	goto I
J:
	ar = E
	goto K
}
func Fn5422(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, u, n, v, w, x, o, y, p, e, z, j, f, k, g, q int32
	var A, B, h, i, C, D, r, s, t, E, d, l, F int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G0
	d = E - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8483954
	l = d + 32
	m.StepsLeft = c - 1
	Fn3720(m, l, 8452071, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	F = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = c - 1
	Fn973(m, F, 8631474, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = l
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+160))
	v = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if n == v {
		goto e
	}
	o = n
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(y+o<<2))) = l0
	p = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	z = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if z|base.B2i32(e == 0) != 0 {
		goto a
	}
	j = 4
	f = *(*int32)(unsafe.Add(a, uint32(b)+156))
	k = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if k != j {
		goto g
	}
	if f == 4 {
		g = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	g = f
b:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	B = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = A
	if p == q {
		goto a
	}
	h = g
	i = g + e<<2 - 4
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	r = 4
	s = h + r
	t = i - r
	if uint32(s) < uint32(t) {
		h = s
		i = t
		goto i
	}
a:
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	w = Fn3781(m, b+156)
	a = m.M
	c = m.StepsLeft
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+160))
	o = x
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	goto h
g:
	if f != 4 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	g = j
	goto b
}
func Fn5430(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, j, k, d, l, e, f, r, s, t, n, g, o, h, i int32
	var u, v, w, p int32
	var x, y int64
	_, _ = t, w
	q = m.G0
	c = q - 32
	m.G0 = c
	x = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = x
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 4 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 4 {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	}
	m.StepsLeft = b - 1
	Fn5431(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5431(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l != 0 {
		e = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			if f != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(f)))
				s = *(*int32)(unsafe.Add(a, uint32(r)))
				m.StepsLeft = b - 1
				t = m.T0[s].(func(*base.Module, int32) int32)(m, f)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			n = e + 4
			if uint32(n) < uint32(d+l<<2) {
				e = n
				continue
			}
			break
			break
		}
	} else {
	}
	if d != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		h = g
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = 0
			if i != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(i)))
				v = *(*int32)(unsafe.Add(a, uint32(u)))
				m.StepsLeft = b - 1
				w = m.T0[v].(func(*base.Module, int32) int32)(m, i)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			p = h + 4
			if uint32(p) < uint32(g+o<<2) {
				h = p
				continue
			}
			break
			break
		}
	} else {
	}
	if g != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn5435(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, i, g, d, v, w, x, j, y, e, f, k, z, l, A int32
	var h, n, o, p, B, q, C, D, E, r, s, t int32
	u = m.G0
	b = u - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 45 {
		goto e
	}
	g = i
f:
	switch g - 2 {
	case 0:
		d = 0
		goto a
	default:
	case 3:
		goto g
	case 7:
		goto h
	case 11:
		goto i
	case 15:
		goto j
	case 19:
		goto k
	case 23:
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	x = *(*int32)(unsafe.Add(a, uint32(w+56)))
	j = *(*int32)(unsafe.Add(a, uint32(x+d<<2)+876))
	if j != 0 {
		goto m
	}
	switch g - 2 {
	case 0:
		e = 876
		f = 0
		goto b
	default:
	case 3:
		goto n
	case 7:
		goto o
	case 11:
		goto p
	case 15:
		goto q
	case 19:
		goto r
	case 23:
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = 1
	goto a
l:
	d = 6
	goto a
k:
	d = 5
	goto a
j:
	d = 4
	goto a
i:
	d = 3
	goto a
h:
	d = 2
	goto a
e:
	g = 2
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	m.G0 = b + 16
	m.StepsLeft = c
	return r
t:
	r = 0
	s = o
	t = n
	goto c
d:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 0
	m.StepsLeft = c - 1
	C = Fn1633(m, l0, g, base.B2i32(B != q), p, q)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = C
	s = E
	t = D
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 20
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	p = b + 12
	goto d
u:
	n = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if h == 0 {
		goto t
	}
	p = b + 12
	goto d
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	l = *(*int32)(unsafe.Add(a, uint32(z+56)))
	A = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = c - 1
	h = Fn5881(m, l0, 25377512, k, A, f, 0)
	a = m.M
	c = m.StepsLeft
	if h != 0 {
		goto v
	}
w:
	goto u
s:
	e = 900
	f = 16
	goto b
r:
	e = 896
	f = 12
	goto b
q:
	e = 892
	f = 8
	goto b
p:
	e = 888
	f = 6
	goto b
o:
	e = 884
	f = 4
	goto b
n:
	e = 880
	f = 2
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l+e))) = h
	goto w
}
func Fn5460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, v, k, w, x, y, i, l, n, o, z, p, A, d, e int32
	var q, r, B, c, C, D, E, s, g, t, u, j, F, G int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l7))) = h
e:
	d = *(*int32)(unsafe.Add(a, uint32(l6)))
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e&1 == 0 {
		goto f
	}
g:
	c = d | 4
a:
	if l5&28 != 4 {
		goto h
	}
	g = c
i:
	if l5&1 != 0 {
		j = g
		goto b
	}
	t = g | 8192
	if l5&4 != 0 {
		goto j
	}
	u = t
k:
	if l5&8 == 0 {
		j = u
		goto b
	}
	j = t
b:
	*(*int32)(unsafe.Add(a, uint32(l6))) = j | l5<<3&16
	F = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.StepsLeft = b - 1
	G = Fn5461(m, l0, l2, l3, l4, l5&255|F<<8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return G
l:
	n = l + 1
	if uint32(h) < uint32(n) {
		goto m
	}
	o = h
n:
	*(*int32)(unsafe.Add(a, uint32(l7))) = o
	if uint32(i) < 4294966784 {
		goto e
	}
	if l0 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = v - 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w&8 != 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+k<<2)+44))
	i = y
r:
	l = int32(uint32(i) >> 8)
	if l != 16777215 {
		goto l
	}
	goto d
q:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f+k<<1)+36)))
	i = x
	goto r
m:
	o = n
	goto n
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = z + p
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = A - p
	goto p
f:
	q = e & 6
	if q != 0 {
		goto s
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if B&2 == 0 {
		c = d
		goto a
	}
	goto g
s:
	if q != 4 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e&-8)+4))
	if base.B2i32(9 < uint32(r))|base.B2i32(int32(1)<<(uint(r)%32)&769 == 0) != 0 {
		c = d
		goto a
	}
	c = d | 8
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+1476))
	if e == E {
		goto t
	}
	s = c | 512
u:
	g = s
	goto i
t:
	s = c
	goto u
j:
	u = g
	goto k
}
func Fn5467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, k, l, n, o, p, q, r, d, f, y, z, A, s, B, g int32
	var t, C, D, e, h, E, F, G, u, H, v, w, I, J, K, c int32
	var i, L, j int32
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25456072
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l0 + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1 + 56
	x = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25456052
	k = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l3 & k
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if n != 0 {
		goto c
	}
	o = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	p = l3 & -8
	q = l0 + 12
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != 0 {
		goto e
	}
	e = p
	h = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == h {
		goto g
	}
	u = h
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(H+u<<2))) = e
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if I&16 == 0 {
		j = v
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+36))
	e = J
	h = w
	goto f
c:
	o = l & k
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j
	m.StepsLeft = b
	return l0
b:
	K = m.G0
	c = K - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8453581
	i = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, i, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn973(m, L, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = i
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = p
	f = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == f {
		goto j
	}
	s = f
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(B+s<<2))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	if d == l&-8 {
		j = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C&16 == 0 {
		j = g
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+36))
	d = D
	f = t
	goto i
j:
	m.StepsLeft = b - 1
	z = Fn11117(m, q, 16, 64)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = A
	goto k
g:
	m.StepsLeft = b - 1
	F = Fn11117(m, q, 16, 64)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = G
	goto h
}
func Fn5516(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, d, i, z, A, j, B, e, k, C, D, E, F, G, l, g int32
	var n, H, o, I, p, f, h, J, q, r, s, t, u, K, L, N int32
	var b int32
	var v, w, x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	i = 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	j = *(*int32)(unsafe.Add(a, uint32(A+56)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if B == 0 {
		b = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if e == 0 {
		b = i
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+372))
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = c - 1
	Fn6986(m, d+8, e, F|4)
	a = m.M
	c = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if G == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l&24 != 0 {
		goto b
	}
	g = int32(uint32(l) >> 8)
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = int32(uint32(H)>>6) & 31
	if uint32(o) <= uint32(g) {
		goto c
	}
	p = e + g<<3 + 16
d:
	f = 0
	v = *(*int64)(unsafe.Add(a, uint32(p)))
	if v&-4294967296 != -498216206336 {
		b = f
		goto a
	}
	h = base.I32_wrap_i64(v)
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 25515568)&base.B2i32(r != 25515592) != 0 {
		b = f
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if w&8 == 0 {
		b = f
		goto a
	}
	s = base.I32_wrap_i64(w)
	t = 0
	if base.B2i32(s&16 == t)|base.B2i32(s&96 == t) != 0 {
		b = f
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(h+48)))
	if x&-4294967296 == -489626271744 {
		goto e
	}
	u = 0
f:
	if u != D {
		b = f
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = base.B2i32(L == N)
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return b
c:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = I + (g-o)<<3
	goto d
b:
	b = 0
	goto a
e:
	u = base.I32_wrap_i64(x)
	goto f
}
func Fn5674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, v, w, k, x, d, e, y, l, G, n, c, H, z, I int32
	var J, o, p, K, L, N, O, P, Q, R, S, f, q, T, U, A int32
	var B, r, C, g, D, s, V, t, W, X, Y, Z, aa, ab, ac, ad int32
	var h, u, E, F int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = l1 + i
	if base.B2i32(uint32(j) < uint32(i))|base.B2i32(268435455 < uint32(j)) != 0 {
		goto e
	}
	v = 2
	w = (0 - base.I32_clz(j<<(uint(v)%32)-1)) & 31
	if uint32(w) < uint32(v) {
		goto e
	}
	k = int32(1) << (uint(w) % 32)
	x = int32(uint32(k) >> 2)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != l0+16 {
		goto l
	}
	e = k & -4
	m.StepsLeft = b - 1
	y = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		A = i
		B = d
		r = y
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&1 != 0 {
		goto m
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+73)) = uint8(G)
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return F
h:
	F = 1
	goto g
l:
	g = k & -4
	m.StepsLeft = b - 1
	D = Fn1064(m, d, g)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		E = D
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s&1 == 0 {
		goto n
	}
	t = s & -2
	W = *(*int32)(unsafe.Add(a, uint32(t)+112))
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X+172)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+968))
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3511(m, W+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	C = A << 2
	if C != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto h
m:
	o = 0
	p = l & -2
	K = *(*int32)(unsafe.Add(a, uint32(p)+112))
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L+172)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+112))
	P = *(*int32)(unsafe.Add(a, uint32(O)+968))
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, K+832)
	a = m.M
	b = m.StepsLeft
	switch o {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&1 == 0 {
		J = 1
		*(*uint8)(unsafe.Add(a, uint32(n)+74)) = uint8(J)
		m.StepsLeft = b
		return 0
	}
	c = n & -2
	if c != 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return 0
w:
	H = *(*int32)(unsafe.Add(a, uint32(c)+160))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = H + z
	m.StepsLeft = b - 1
	Fn1069(m, c, 129, 0)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = I - z
	goto x
y:
	if q == 0 {
		F = o
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = T
	B = U
	r = q
	goto f
j:
	goto y
b:
	q = 0
	goto j
c:
	if f != 0 {
		q = f
		goto j
	}
	if p == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, p)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	m.StepsLeft = b - 1
	S = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	f = S
	goto c
v:
	m.StepsLeft = b - 1
	R = Fn1064(m, o, e)
	a = m.M
	b = m.StepsLeft
	f = R
	goto c
u:
	m.StepsLeft = b - 1
	Q = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	f = Q
	goto c
r:
	base.MemoryCopy(m, r, B, C)
	goto s
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	goto h
n:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+73)) = uint8(V)
	m.StepsLeft = b
	return 0
z:
	if u != 0 {
		E = u
		goto i
	}
	m.StepsLeft = b
	return 0
k:
	goto z
a:
	u = 0
	goto k
d:
	if h != 0 {
		u = h
		goto k
	}
	if t == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, t)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	m.StepsLeft = b - 1
	ad = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	h = ad
	goto d
q:
	m.StepsLeft = b - 1
	ac = Fn1064(m, d, g)
	a = m.M
	b = m.StepsLeft
	h = ac
	goto d
p:
	m.StepsLeft = b - 1
	ab = Fn1063(m, g, 1)
	a = m.M
	b = m.StepsLeft
	h = ab
	goto d
}
func Fn5762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, C, D, E, F, G, j, d, q, H, r, I, J, K, L int32
	var N, O, c, k, P, s, Q, t, u, R, S, v, w, T, U, f int32
	var e, V, W, l, n, x, o, y, X, p, Y, Z, z, aa, ab, ac int32
	var A, B, ad, g, ae int32
	if l1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G0
	g = ad - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	m.StepsLeft = b - 1
	ae = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = ae
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = int32(uint32(x) >> 25)
	if 3254779904 <= uint32(x) {
		goto f
	}
	y = o << 3
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = X + 72
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+56)))
	z = *(*int32)(unsafe.Add(a, uint32(y+Z)))
	if z == 0 {
		goto g
	}
	B = z
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(B) | -498216206336
	m.StepsLeft = b
	return 1
e:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if C&48 != 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F == 25436536 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(25493792 <= uint32(j))&base.B2i32(uint32(j) < 25494656) != 0 {
		n = j
		goto d
	}
	d = h
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if H&48 != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if I != 25437567 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+672))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if K == N {
		goto n
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if O != 0 {
		f = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if c == 0 {
		f = c
		goto a
	}
	k = c & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P != 0 {
		f = c
		goto a
	}
	s = k - -64
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(c)>>6)&16380-256)))))
	t = int32(uint32(c) >> 3)
	if int32(uint32(Q)>>(uint(t)%32))&1 != 0 {
		f = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+32))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if R != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if S == 1 {
		f = c
		goto a
	}
	v = 1
	w = t&131071 + v
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(w)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(w)%32))&v == T {
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	f = c
a:
	e = f
b:
	if e != 0 {
		goto p
	}
q:
	if e != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	n = E
	goto d
j:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 123, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
l:
	e = d
	goto b
m:
	e = d
	goto b
n:
	e = d
	goto b
o:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	e = c
	goto b
p:
	if d != e {
		d = e
		goto k
	}
	goto q
r:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if base.B2i32(25493792 <= uint32(l))&base.B2i32(uint32(l) < 25494656) != 0 {
		n = l
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	aa = Fn6632(m, l0, p, o, 1)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+56)))
	A = *(*int32)(unsafe.Add(a, uint32(y+ac)))
	if A == 0 {
		goto c
	}
	B = A
	goto h
}
func Fn5793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, q, k, d, e, l, n, r, s, t, u, o, v, w, f int32
	var g, x, y, h, z, A int32
	var i, j int64
	p = m.G0
	b = p - 48
	m.G0 = b
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 52
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if i&-4294967296 == -498216206336 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	h = 1
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	m.G0 = b + 48
	m.StepsLeft = c
	return h
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	h = 0
	goto a
f:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 469, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto b
e:
	k = 12
	d = l0 + k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	l = base.I32_wrap_i64(i)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 25358736 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if t&48 != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	u = Fn5065(m, l0, b+20, b+44)
	a = m.M
	c = m.StepsLeft
	if u == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o == 2 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = w
	g = v
	j = base.I64_extend_i32_u(base.B2i32(o == 0)) | -515396075520
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = j
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	h = 1
	goto a
g:
	f = e
	g = d
	j = -515396075519
	goto c
h:
	f = e
	g = d
	j = -515396075520
	goto c
}
func Fn5819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, q, l, H, d, r, s, t, I, u, e, J, b, K, f, L int32
	var N, O, v, P, Q, i, w, R, S, T, U, x, y, n, V, z int32
	var W, g, X, Y, Z, A, h, j, aa, o, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, p, al, am int32
	var an, B, C, ao, D, E, F, G, ap int64
	k = 0
	if l1 == k {
		goto e
	}
	q = l2 + 16
	if l1 == 1 {
		goto f
	}
	l = l2 + 24
g:
	H = m.G0
	d = H - 16
	m.G0 = d
	r = 0
	s = 8637760
	m.StepsLeft = c - 1
	t = Fn5544(m, l0, r, s, s)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	if t == r {
		p = k
		goto c
	}
	u = d + 12
	e = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	an = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	if an<<32 == -523986010112 {
		goto h
	}
	m.StepsLeft = c - 1
	v = Fn6726(m, l0, q)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == 0 {
		g = e
		goto b
	}
i:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(P)
	B = *(*int64)(unsafe.Add(a, uint32(l)))
	C = B & -4294967296
	if C != -523986010112 {
		goto j
	}
	x = 0
k:
	m.StepsLeft = c - 1
	y = Fn2281(m, l0, b+28, x)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		g = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b))) = -523986010112
	m.StepsLeft = c - 1
	Fn1121(m, n, 3, b)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5546(m, n, V)
	a = m.M
	c = m.StepsLeft
	z = n + 32
	D = -541165879296
	E = *(*int64)(unsafe.Add(a, uint32(z)))
	if E&-4294967296 != D {
		goto l
	}
	F = E & 4294967040
m:
	*(*int64)(unsafe.Add(a, uint32(z))) = ao | F | -541165879296
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(y) | -502511173632
	m.StepsLeft = c - 1
	Fn1121(m, W, 3, b)
	a = m.M
	c = m.StepsLeft
	g = 1
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	m.G0 = b + 32
	if g == 0 {
		p = k
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = Z + 16
	G = *(*int64)(unsafe.Add(a, uint32(A)))
	if uint64(G) < 18446743571198377984 {
		goto a
	}
	h = base.I32_wrap_i64(G)
	j = h & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if ab == 0 {
		goto a
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ac)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if ad == 1 {
		goto n
	}
d:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[17])))
	m.StepsLeft = c - 1
	Fn3508(m, ai, h, ak)
	a = m.M
	c = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(A))) = -541165879296
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ap | -498216206336
	p = 1
c:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	m.G0 = d + 16
	m.StepsLeft = c
	return p
e:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = 8637704
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+448))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	g = e
	goto b
j:
	if C == -489626271744 {
		goto p
	}
	m.StepsLeft = c - 1
	Q = Fn5996(m, l0, l)
	a = m.M
	c = m.StepsLeft
	i = Q
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if i == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	R = Fn5556(m, l0, i, b+19)
	a = m.M
	c = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if R == 0 {
		g = e
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	x = U
	goto k
p:
	i = base.I32_wrap_i64(B)
	goto q
l:
	F = D
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if af != ah {
		goto a
	}
	goto d
	goto d
}
func Fn5830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var p, f, h, i, j, q, g, k int32
	var e, l, n int64
	var r, b, o, a float64
	p = m.G0
	f = p - 16
	m.G0 = f
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(d, _consts[14])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = l2 + 16
	e = *(*int64)(unsafe.Add(d, uint32(h)))
	l = e & -4294967296
	if l == -541165879296 {
		goto d
	}
	if uint64(e) < 18446743528248705024 {
		goto e
	}
	if l != -489626271744 {
		goto b
	}
	i = *(*int32)(unsafe.Add(d, uint32(base.I32_wrap_i64(e))))
	if i&2048 == 0 {
		goto b
	}
	a = base.F64_convert_i32_u(int32(uint32(i) >> 16))
a:
	g = 0
	if base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == g)|base.F64_eq(base.F64_abs(a), math.Float64frombits(uint64(0x7ff0000000000000)))|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == g)|base.F64_ne(a, base.F64_trunc(a))) == g {
		goto f
	}
	n = base.I64_reinterpret_f64(a)
g:
	*(*int64)(unsafe.Add(d, uint32(l2))) = n
	k = 1
h:
	m.G0 = f + 16
	m.StepsLeft = c
	return k
d:
	a = base.F64_convert_i32_s(base.I32_wrap_i64(e))
	goto a
e:
	b = base.F64_reinterpret_i64(e)
i:
	if base.F64_eq(b, float64(0)) != 0 {
		a = float64(0)
		goto a
	}
	if base.F64_eq(b, b) != 0 {
		goto j
	}
	o = float64(0)
k:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		a = o
		goto a
	}
	a = base.F64_add(base.F64_trunc(b), float64(0))
	goto a
b:
	j = 0
	m.StepsLeft = c - 1
	q = Fn1672(m, l0, h, f+8)
	d = m.M
	c = m.StepsLeft
	if q == j {
		k = j
		goto h
	}
	r = *(*float64)(unsafe.Add(d, uint32(f)+8))
	b = r
	goto i
j:
	o = b
	goto k
f:
	n = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a)) | -541165879296
	goto g
}
func Fn5831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e := m.M
	var u, f, i, j, k, l, v, n int32
	var c, h, b, o, p, q int64
	var w, a, g, r, s, t float64
	u = m.G0
	f = u - 16
	m.G0 = f
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(e, _consts[14])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 16
	m.StepsLeft = d
	return n
e:
	n = 0
	goto b
d:
	i = l2 + 16
	c = *(*int64)(unsafe.Add(e, uint32(i)))
	if c&-4294967296 == -541165879296 {
		goto f
	}
	if uint64(c) < 18446743528248705024 {
		a = base.F64_reinterpret_i64(c)
		goto c
	}
	if uint64(c) <= 18446743536838639615 {
		a = base.F64_convert_i32_s(base.I32_wrap_i64(c))
		goto c
	}
	m.StepsLeft = d - 1
	v = Fn1672(m, l0, i, f+8)
	e = m.M
	d = m.StepsLeft
	if v == 0 {
		goto e
	}
	w = *(*float64)(unsafe.Add(e, uint32(f)+8))
	a = w
c:
	h = 0
	if base.F64_eq(a, float64(0)) != 0 {
		b = h
		goto a
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(a)&9223372036854775807) {
		goto g
	}
	g = base.F64_add(base.F64_trunc(a), float64(0))
h:
	if base.F64_le(g, float64(0)) != 0 {
		b = h
		goto a
	}
	r = float64(9.007199254740991e+15)
	if base.F64_gt(g, r) != 0 {
		goto i
	}
	s = g
j:
	b = base.I64_trunc_sat_f64_u(s)
a:
	t = base.F64_convert_i64_u(b)
	o = base.I64_reinterpret_f64(t)
	if base.F64_ne(t, base.F64_convert_i32_s(base.I32_wrap_i64(b))) != 0 {
		goto k
	}
	p = b | -541165879296
l:
	if 2147483647 < uint64(b) {
		goto m
	}
	q = p
n:
	*(*int64)(unsafe.Add(e, uint32(l2))) = q
o:
	n = 1
	goto b
f:
	j = base.I32_wrap_i64(c)
	k = 0
	if k < j {
		goto p
	}
	l = k
q:
	*(*int64)(unsafe.Add(e, uint32(l2))) = base.I64_extend_i32_u(l) | -541165879296
	goto o
p:
	l = j
	goto q
g:
	if base.F64_eq(a, a) != 0 {
		g = a
		goto h
	}
	b = h
	goto a
i:
	s = r
	goto j
k:
	p = o
	goto l
m:
	q = o
	goto n
}
func Fn5958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, y, z, c, e, Y, A, Z, B, C, g, h, i, D, E, F int32
	var j, G, k, aa, H, ab, I, l, n, o, J, K, L, N, ac, p int32
	var ad, O, q, r, s, P, Q, R, t, S, u, ae, T, v, w, x int32
	var U, V, W, X, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	y = 1024
	z = d & y
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e&y == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e&64 != 0 {
		goto e
	}
	p = ac
f:
	if z != 0 {
		goto g
	}
	if c == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d&64 != 0 {
		goto i
	}
	T = ae
j:
	v = T
	w = c - 1
	x = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	W = base.B2i32(U == V)
	if U != V {
		f = W
		goto a
	}
	X = 1
	if w != 0 {
		v = v + 2
		w = w - X
		x = x + X
		goto k
	}
	f = W
a:
	m.StepsLeft = a
	return f
d:
	if z == 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d&64 != 0 {
		goto n
	}
	H = aa
o:
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e&64 != 0 {
		goto p
	}
	I = ab
q:
	l = I
	n = c - 1
	o = H
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	L = base.B2i32(J == K)
	if J != K {
		f = L
		goto a
	}
	N = 1
	if n != 0 {
		l = l + 2
		n = n - N
		o = o + N
		goto r
	}
	f = L
	goto a
l:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e&64 != 0 {
		goto s
	}
	A = Y
t:
	Z = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d&64 != 0 {
		goto u
	}
	B = Z
v:
	C = c << 1
	g = 0
	if C == g {
		k = g
		goto b
	}
	h = A
	i = B
	D = C
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == F {
		goto x
	}
	k = E - F
b:
	m.StepsLeft = a
	return base.B2i32(k == 0)
s:
	A = l0 + 8
	goto t
u:
	B = l1 + 8
	goto v
x:
	j = 1
	G = D - j
	if G != 0 {
		h = h + j
		i = i + j
		D = G
		goto w
	}
	k = g
	goto b
m:
	m.StepsLeft = a
	return 1
n:
	H = l1 + 8
	goto o
p:
	I = l0 + 8
	goto q
e:
	p = l0 + 8
	goto f
g:
	ad = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d&64 != 0 {
		goto y
	}
	O = ad
z:
	q = 0
	if c == q {
		u = q
		goto c
	}
	r = p
	s = O
	P = c
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if Q == R {
		goto B
	}
	u = Q - R
c:
	m.StepsLeft = a
	return base.B2i32(u == 0)
y:
	O = l1 + 8
	goto z
B:
	t = 1
	S = P - t
	if S != 0 {
		r = r + t
		s = s + t
		P = S
		goto A
	}
	u = q
	goto c
h:
	m.StepsLeft = a
	return 1
i:
	T = l1 + 8
	goto j
}
func Fn6051(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d int64
	var k, w, x, y, e, l, n, o, f, z, A, g, c, p, B, h int32
	var q, C, r, s, t, D, i, j, E, u, v int32
	d = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	k = base.I32_wrap_i64(d)
	w = base.B2i32(d&-4294967296 == -523986010112)
	if w|base.B2i32(l0+48 != k) != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	l = 25494368
	if uint32(e) < uint32(l) {
		goto c
	}
	n = l
d:
	if uint32(e) < 25494080 {
		goto e
	}
	o = n
f:
	f = base.I32_div_s(e-o, int32(24))
	if base.B2i32(14 < uint32(f))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(f)%32))&1 == 0) != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[63])))
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)+8))
	if 97 <= uint32(z*A) {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if d&-4294967296 == -523986010112 {
		goto h
	}
	g = k
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = B
	q = p << 2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1048575 < uint32(g-C) {
		goto k
	}
	m.StepsLeft = b
	return 0
c:
	n = 25494080
	goto d
e:
	o = 25493792
	goto f
h:
	g = 0
	goto i
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if t == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+80))
	i = D
	j = t<<2 - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	u = g - E
	if uint32(u) < 1048576 {
		goto n
	}
	v = 4
	if j != 0 {
		i = i + v
		j = j - v
		goto m
	}
n:
	m.StepsLeft = b
	return base.B2i32(1048575 < uint32(u))
k:
	r = 4
	s = q - r
	if s != 0 {
		h = h + r
		q = s
		goto j
	}
	goto b
l:
	m.StepsLeft = b
	return 1
}
func Fn6069(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, aB, aC, z, aD, aE, aF, p, A, B, q, aG, C, aH, aI int32
	var k, D, aJ, aK, d, E, aL, F, G, H, I, J, aM, aN, aO, aP int32
	var j, aQ, aR, K, L, aS, aT, N, O, aU, aV, e, P, Q, aW, R int32
	var S, T, U, aX, aY, aZ, V, W, X, a0, h, r, a1, a2, a3, a4 int32
	var s, g, Y, Z, aa, a5, t, a6, a7, u, a8, f, a9, ab, v, ac int32
	var ba, l, ad, ae, bb, af, ag, ah, ai, aj, bc, bd, be, ak, al, am int32
	var bf, n, bg, bh, an, ao, bi, bj, o, ap, w, bk, i, bl, bm, aq int32
	var x, ar, bn int32
	var as, y, at, au, av, aw, ax, ay, az int64
	_ = bm
	aA = m.G0
	c = aA - 32
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+968))
	if aC&-2 == 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	if p == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if A == 0 {
		ap = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != B {
		ap = B
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	m.StepsLeft = b - 1
	aG = Fn10915(m, l0, l1, l2, l3, c+28, c+27, 8573815)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		o = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	D = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == D)&base.B2i32(k != 25454056) == D {
		goto i
	}
	if k != 25489056 {
		goto e
	}
j:
	N = base.I32_wrap_i64(l2)
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aV = m.G0
	e = aV - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	a0 = Fn6094(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = a0
l:
	r = 0
	if h == r {
		t = r
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aU) | -515396075520
	m.StepsLeft = b - 1
	a2 = Fn5318(m, h, l0, a1, N, O, 1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		t = r
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3-16))))
	if a4&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	y = *(*int64)(unsafe.Add(a, uint32(g)+48))
	Y = base.I32_wrap_i64(y)
	at = *(*int64)(unsafe.Add(a, uint32(g)))
	if at&-4294967296 == -515396075520 {
		goto m
	}
	Z = base.I32_wrap_i64(at) + s
n:
	au = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	aa = base.I32_wrap_i64(au)
	if uint32(aa) < uint32(Y) {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a5 != 0 {
		goto p
	}
	aw = *(*int64)(unsafe.Add(a, uint32(g)+40))
	if uint32(aa) < uint32(base.I32_wrap_i64(aw)+Y) {
		goto q
	}
	ax = aw & 4294967295
r:
	ay = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = y & ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax & ay
c:
	t = h
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+796))
	if a7 != 0 {
		goto s
	}
t:
	m.G0 = e + 16
	o = t
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	bk = m.G0
	i = bk - 32
	m.G0 = i
	bl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(w), base.Ui32(int32(1))))
	if bl == w {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = m.G0
	f = a8 - 16
	m.G0 = f
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a9 != 0 {
		l = 9
		goto g
	}
	ab = 1
	if uint32(u) <= uint32(ab) {
		goto v
	}
	v = u
w:
	ac = (0-v)&7 + v
	if 103 < uint32(ac) {
		l = 25
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>3))+uint32(_consts[65]))))
	l = ba
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bf = Fn6081(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = bf
y:
	if n != 0 {
		goto z
	}
	ao = 0
A:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+796))
	if bj != 0 {
		goto B
	}
C:
	m.G0 = f + 16
	o = ao
	goto b
i:
	as = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(as&16 == 0) == 0 {
		goto j
	}
	if as&128 == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aK = m.G0
	d = aK - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aP = Fn6093(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aP
h:
	if j != 0 {
		goto E
	}
	L = 0
F:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+796))
	if aT != 0 {
		goto G
	}
H:
	m.G0 = d + 16
	o = L
	goto b
D:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = 4
	m.StepsLeft = b - 1
	G = Fn5881(m, l0, 25494080, aL, E, F, 8192)
	a = m.M
	b = m.StepsLeft
	H = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	if G != 0 {
		J = 0
		m.StepsLeft = b - 1
		aM = Fn1633(m, l0, 9, J, d+12, J)
		a = m.M
		b = m.StepsLeft
		aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aN))) = aO
		j = aM
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = 0
	goto h
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aR = Fn5318(m, j, l0, aQ, base.I32_wrap_i64(l2), aJ, 1)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto I
	}
	K = 0
J:
	L = K
	goto F
I:
	K = j
	goto J
G:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto H
k:
	Q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494368, aW, P, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	if R != 0 {
		goto K
	}
	V = Q
	W = T
	X = S
L:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	h = V
	goto l
K:
	U = 0
	m.StepsLeft = b - 1
	aX = Fn1633(m, l0, 17, U, e+12, U)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = aX
	W = aZ
	X = aY
	goto L
m:
	Z = s
	goto n
o:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = av
	goto c
q:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = az
	goto c
p:
	ax = au - y
	goto r
s:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto t
v:
	v = ab
	goto w
x:
	ae = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	af = 4
	m.StepsLeft = b - 1
	ag = Fn5881(m, l0, 25493792, bb, ad, af, ae)
	a = m.M
	b = m.StepsLeft
	ah = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + af
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	if ag != 0 {
		goto M
	}
	ak = ae
	al = ai
	am = ah
N:
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	n = ak
	goto y
M:
	aj = 0
	m.StepsLeft = b - 1
	bc = Fn1633(m, l0, (l+2)&255, aj, f+12, aj)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = bc
	al = be
	am = bd
	goto N
z:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bh = Fn5318(m, n, l0, bg, base.I32_wrap_i64(l2), u, 1)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto O
	}
	an = 0
P:
	ao = an
	goto A
O:
	an = n
	goto P
B:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto C
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bm = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	aq = 1023
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(aq) <= uint32(x) {
		goto S
	}
	ar = x
T:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[66]))) = uint8(bn)
	if 1024 <= uint32(x) {
		goto R
	}
	m.G0 = i + 32
	goto Q
S:
	ar = aq
	goto T
}
func Fn6070(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, aB, aC, z, aD, aE, aF, p, A, B, q, aG, C, aH, aI int32
	var k, D, aJ, aK, d, E, aL, F, G, H, I, J, aM, aN, aO, aP int32
	var j, aQ, aR, K, L, aS, aT, N, O, aU, aV, e, P, Q, aW, R int32
	var S, T, U, aX, aY, aZ, V, W, X, a0, h, r, a1, a2, a3, a4 int32
	var s, g, Y, Z, aa, a5, t, a6, a7, u, a8, f, a9, ab, v, ac int32
	var ba, l, ad, ae, bb, af, ag, ah, ai, aj, bc, bd, be, ak, al, am int32
	var bf, n, bg, bh, an, ao, bi, bj, o, ap, w, bk, i, bl, bm, aq int32
	var x, ar, bn int32
	var as, y, at, au, av, aw, ax, ay, az int64
	_ = bm
	aA = m.G0
	c = aA - 32
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+968))
	if aC&-2 == 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	if p == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if A == 0 {
		ap = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != B {
		ap = B
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	m.StepsLeft = b - 1
	aG = Fn10915(m, l0, l1, l2, l3, c+28, c+27, 8573766)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		o = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	D = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == D)&base.B2i32(k != 25454056) == D {
		goto i
	}
	if k != 25489056 {
		goto e
	}
j:
	N = base.I32_wrap_i64(l2)
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aV = m.G0
	e = aV - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	a0 = Fn6096(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = a0
l:
	r = 0
	if h == r {
		t = r
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aU) | -515396075520
	m.StepsLeft = b - 1
	a2 = Fn5318(m, h, l0, a1, N, O, 1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		t = r
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3-16))))
	if a4&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	y = *(*int64)(unsafe.Add(a, uint32(g)+48))
	Y = base.I32_wrap_i64(y)
	at = *(*int64)(unsafe.Add(a, uint32(g)))
	if at&-4294967296 == -515396075520 {
		goto m
	}
	Z = base.I32_wrap_i64(at) + s
n:
	au = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	aa = base.I32_wrap_i64(au)
	if uint32(aa) < uint32(Y) {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a5 != 0 {
		goto p
	}
	aw = *(*int64)(unsafe.Add(a, uint32(g)+40))
	if uint32(aa) < uint32(base.I32_wrap_i64(aw)+Y) {
		goto q
	}
	ax = aw & 4294967295
r:
	ay = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = y & ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax & ay
c:
	t = h
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+796))
	if a7 != 0 {
		goto s
	}
t:
	m.G0 = e + 16
	o = t
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	bk = m.G0
	i = bk - 32
	m.G0 = i
	bl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(w), base.Ui32(int32(1))))
	if bl == w {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = m.G0
	f = a8 - 16
	m.G0 = f
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a9 != 0 {
		l = 9
		goto g
	}
	ab = 1
	if uint32(u) <= uint32(ab) {
		goto v
	}
	v = u
w:
	ac = (0-v)&7 + v
	if 103 < uint32(ac) {
		l = 25
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>3))+uint32(_consts[65]))))
	l = ba
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bf = Fn6082(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = bf
y:
	if n != 0 {
		goto z
	}
	ao = 0
A:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+796))
	if bj != 0 {
		goto B
	}
C:
	m.G0 = f + 16
	o = ao
	goto b
i:
	as = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(as&16 == 0) == 0 {
		goto j
	}
	if as&128 == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aK = m.G0
	d = aK - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aP = Fn6095(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aP
h:
	if j != 0 {
		goto E
	}
	L = 0
F:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+796))
	if aT != 0 {
		goto G
	}
H:
	m.G0 = d + 16
	o = L
	goto b
D:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = 4
	m.StepsLeft = b - 1
	G = Fn5881(m, l0, 25494104, aL, E, F, 8192)
	a = m.M
	b = m.StepsLeft
	H = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	if G != 0 {
		J = 0
		m.StepsLeft = b - 1
		aM = Fn1633(m, l0, 9, J, d+12, J)
		a = m.M
		b = m.StepsLeft
		aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aN))) = aO
		j = aM
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = 0
	goto h
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aR = Fn5318(m, j, l0, aQ, base.I32_wrap_i64(l2), aJ, 1)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto I
	}
	K = 0
J:
	L = K
	goto F
I:
	K = j
	goto J
G:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto H
k:
	Q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494392, aW, P, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	if R != 0 {
		goto K
	}
	V = Q
	W = T
	X = S
L:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	h = V
	goto l
K:
	U = 0
	m.StepsLeft = b - 1
	aX = Fn1633(m, l0, 17, U, e+12, U)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = aX
	W = aZ
	X = aY
	goto L
m:
	Z = s
	goto n
o:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = av
	goto c
q:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = az
	goto c
p:
	ax = au - y
	goto r
s:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto t
v:
	v = ab
	goto w
x:
	ae = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	af = 4
	m.StepsLeft = b - 1
	ag = Fn5881(m, l0, 25493816, bb, ad, af, ae)
	a = m.M
	b = m.StepsLeft
	ah = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + af
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	if ag != 0 {
		goto M
	}
	ak = ae
	al = ai
	am = ah
N:
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	n = ak
	goto y
M:
	aj = 0
	m.StepsLeft = b - 1
	bc = Fn1633(m, l0, (l+2)&255, aj, f+12, aj)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = bc
	al = be
	am = bd
	goto N
z:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bh = Fn5318(m, n, l0, bg, base.I32_wrap_i64(l2), u, 1)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto O
	}
	an = 0
P:
	ao = an
	goto A
O:
	an = n
	goto P
B:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto C
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bm = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	aq = 1023
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(aq) <= uint32(x) {
		goto S
	}
	ar = x
T:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[66]))) = uint8(bn)
	if 1024 <= uint32(x) {
		goto R
	}
	m.G0 = i + 32
	goto Q
S:
	ar = aq
	goto T
}
func Fn6071(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, aB, aC, A, aD, aE, aF, p, B, C, q, D, aG, E, aH int32
	var aI, k, F, aJ, aK, d, G, aL, H, I, J, K, L, aM, aN, aO int32
	var aP, j, aQ, aR, N, O, aS, aT, P, Q, aU, aV, e, R, S, aW int32
	var T, U, V, W, aX, aY, aZ, X, Y, Z, a0, h, r, a1, a2, a3 int32
	var a4, s, g, aa, t, u, a5, ab, ac, v, a6, a7, ad, a8, f, a9 int32
	var w, ae, x, af, ba, l, ag, ah, bb, ai, aj, ak, al, am, bc, bd int32
	var be, an, ao, ap, bf, n, bg, bh, aq, ar, bi, bj, o, as, y, bk int32
	var i, bl, bm, at, z, au, bn int32
	var av, aw, ax, ay, az int64
	_ = bm
	aA = m.G0
	c = aA - 32
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+968))
	if aC&-2 == 2 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	if p == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if B == 0 {
		as = 0
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if p != C {
		as = C
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	D = 1
	m.StepsLeft = b - 1
	aG = Fn10916(m, l0, l1, l2, l3, c+28, c+27, D, 8574734, 8578224, D, 1)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		o = q
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	F = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == F)&base.B2i32(k != 25454056) == F {
		goto j
	}
	if k != 25489056 {
		goto e
	}
k:
	P = base.I32_wrap_i64(l2)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aV = m.G0
	e = aV - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if R != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	a0 = Fn6098(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = a0
m:
	r = 0
	if h == r {
		v = r
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(P)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(Q)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aU) | -515396075520
	m.StepsLeft = b - 1
	a2 = Fn5318(m, h, l0, a1, P, Q, 2)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		v = r
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3-16))))
	if a4&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	aw = *(*int64)(unsafe.Add(a, uint32(g)))
	if aw&-4294967296 == -515396075520 {
		goto n
	}
	aa = base.I32_wrap_i64(aw) + s
o:
	t = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(g)+48))
	u = base.I32_wrap_i64(ax)
	if uint32(t) < uint32(u) {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a5 != 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint32(u+ab<<1) <= uint32(t) {
		ac = ab
		goto g
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = az
c:
	v = h
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+796))
	if a7 != 0 {
		goto r
	}
s:
	m.G0 = e + 16
	o = v
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	bk = m.G0
	i = bk - 32
	m.G0 = i
	bl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(y), base.Ui32(int32(1))))
	if bl == y {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = m.G0
	f = a8 - 16
	m.G0 = f
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a9 != 0 {
		l = 9
		goto h
	}
	w = 1
	ae = ad << (uint(w) % 32)
	if uint32(ae) <= uint32(w) {
		goto u
	}
	x = ae
v:
	af = (0-x)&7 + x
	if 103 < uint32(af) {
		l = 25
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>3))+uint32(_consts[65]))))
	l = ba
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ag != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bf = Fn6083(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = bf
x:
	if n != 0 {
		goto y
	}
	ar = 0
z:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+796))
	if bj != 0 {
		goto A
	}
B:
	m.G0 = f + 16
	o = ar
	goto b
j:
	av = *(*int64)(unsafe.Add(a, uint32(E+40)))
	if base.B2i32(av&16 == 0) == 0 {
		goto k
	}
	if av&128 == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aK = m.G0
	d = aK - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aP = Fn6097(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aP
i:
	if j != 0 {
		goto D
	}
	O = 0
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+796))
	if aT != 0 {
		goto F
	}
G:
	m.G0 = d + 16
	o = O
	goto b
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = 4
	m.StepsLeft = b - 1
	I = Fn5881(m, l0, 25494128, aL, G, H, 8192)
	a = m.M
	b = m.StepsLeft
	J = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	if I != 0 {
		L = 0
		m.StepsLeft = b - 1
		aM = Fn1633(m, l0, 9, L, d+12, L)
		a = m.M
		b = m.StepsLeft
		aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aN))) = aO
		j = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	j = 0
	goto i
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aR = Fn5318(m, j, l0, aQ, base.I32_wrap_i64(l2), aJ, 2)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto H
	}
	N = 0
I:
	O = N
	goto E
H:
	N = j
	goto I
F:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto G
l:
	S = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	T = Fn5881(m, l0, 25494416, aW, R, 7, S)
	a = m.M
	b = m.StepsLeft
	U = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	if T != 0 {
		goto J
	}
	X = S
	Y = V
	Z = U
K:
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	h = X
	goto m
J:
	W = 0
	m.StepsLeft = b - 1
	aX = Fn1633(m, l0, 17, W, e+12, W)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = aX
	Y = aZ
	Z = aY
	goto K
n:
	aa = s
	goto o
p:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ax & 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(ac)
	goto c
q:
	ac = int32(uint32(t-u) >> 1)
	goto g
r:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto s
u:
	x = w
	goto v
w:
	ah = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ai = 4
	m.StepsLeft = b - 1
	aj = Fn5881(m, l0, 25493840, bb, ag, ai, ah)
	a = m.M
	b = m.StepsLeft
	ak = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	if aj != 0 {
		goto L
	}
	an = ah
	ao = al
	ap = ak
M:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	n = an
	goto x
L:
	am = 0
	m.StepsLeft = b - 1
	bc = Fn1633(m, l0, (l+2)&255, am, f+12, am)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = bc
	ao = be
	ap = bd
	goto M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bh = Fn5318(m, n, l0, bg, base.I32_wrap_i64(l2), ad, 2)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto N
	}
	aq = 0
O:
	ar = aq
	goto z
N:
	aq = n
	goto O
A:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto B
P:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bm = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	at = 1023
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(at) <= uint32(z) {
		goto R
	}
	au = z
S:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[66]))) = uint8(bn)
	if 1024 <= uint32(z) {
		goto Q
	}
	m.G0 = i + 32
	goto P
R:
	au = at
	goto S
}
func Fn6072(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, aB, aC, A, aD, aE, aF, p, B, C, q, D, aG, E, aH int32
	var aI, k, F, aJ, aK, d, G, aL, H, I, J, K, L, aM, aN, aO int32
	var aP, j, aQ, aR, N, O, aS, aT, P, Q, aU, aV, e, R, S, aW int32
	var T, U, V, W, aX, aY, aZ, X, Y, Z, a0, h, r, a1, a2, a3 int32
	var a4, s, g, aa, t, u, a5, ab, ac, v, a6, a7, ad, a8, f, a9 int32
	var w, ae, x, af, ba, l, ag, ah, bb, ai, aj, ak, al, am, bc, bd int32
	var be, an, ao, ap, bf, n, bg, bh, aq, ar, bi, bj, o, as, y, bk int32
	var i, bl, bm, at, z, au, bn int32
	var av, aw, ax, ay, az int64
	_ = bm
	aA = m.G0
	c = aA - 32
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+968))
	if aC&-2 == 2 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	if p == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if B == 0 {
		as = 0
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if p != C {
		as = C
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	D = 1
	m.StepsLeft = b - 1
	aG = Fn10916(m, l0, l1, l2, l3, c+28, c+27, D, 8574681, 8578224, D, 1)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		o = q
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	F = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == F)&base.B2i32(k != 25454056) == F {
		goto j
	}
	if k != 25489056 {
		goto e
	}
k:
	P = base.I32_wrap_i64(l2)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aV = m.G0
	e = aV - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if R != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	a0 = Fn6100(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = a0
m:
	r = 0
	if h == r {
		v = r
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(P)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(Q)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aU) | -515396075520
	m.StepsLeft = b - 1
	a2 = Fn5318(m, h, l0, a1, P, Q, 2)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		v = r
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3-16))))
	if a4&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	aw = *(*int64)(unsafe.Add(a, uint32(g)))
	if aw&-4294967296 == -515396075520 {
		goto n
	}
	aa = base.I32_wrap_i64(aw) + s
o:
	t = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(g)+48))
	u = base.I32_wrap_i64(ax)
	if uint32(t) < uint32(u) {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a5 != 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint32(u+ab<<1) <= uint32(t) {
		ac = ab
		goto g
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = az
c:
	v = h
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+796))
	if a7 != 0 {
		goto r
	}
s:
	m.G0 = e + 16
	o = v
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	bk = m.G0
	i = bk - 32
	m.G0 = i
	bl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(y), base.Ui32(int32(1))))
	if bl == y {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = m.G0
	f = a8 - 16
	m.G0 = f
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a9 != 0 {
		l = 9
		goto h
	}
	w = 1
	ae = ad << (uint(w) % 32)
	if uint32(ae) <= uint32(w) {
		goto u
	}
	x = ae
v:
	af = (0-x)&7 + x
	if 103 < uint32(af) {
		l = 25
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>3))+uint32(_consts[65]))))
	l = ba
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ag != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bf = Fn6084(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = bf
x:
	if n != 0 {
		goto y
	}
	ar = 0
z:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+796))
	if bj != 0 {
		goto A
	}
B:
	m.G0 = f + 16
	o = ar
	goto b
j:
	av = *(*int64)(unsafe.Add(a, uint32(E+40)))
	if base.B2i32(av&16 == 0) == 0 {
		goto k
	}
	if av&128 == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aK = m.G0
	d = aK - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aP = Fn6099(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aP
i:
	if j != 0 {
		goto D
	}
	O = 0
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+796))
	if aT != 0 {
		goto F
	}
G:
	m.G0 = d + 16
	o = O
	goto b
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = 4
	m.StepsLeft = b - 1
	I = Fn5881(m, l0, 25494152, aL, G, H, 8192)
	a = m.M
	b = m.StepsLeft
	J = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	if I != 0 {
		L = 0
		m.StepsLeft = b - 1
		aM = Fn1633(m, l0, 9, L, d+12, L)
		a = m.M
		b = m.StepsLeft
		aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aN))) = aO
		j = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	j = 0
	goto i
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aR = Fn5318(m, j, l0, aQ, base.I32_wrap_i64(l2), aJ, 2)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto H
	}
	N = 0
I:
	O = N
	goto E
H:
	N = j
	goto I
F:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto G
l:
	S = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	T = Fn5881(m, l0, 25494440, aW, R, 7, S)
	a = m.M
	b = m.StepsLeft
	U = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	if T != 0 {
		goto J
	}
	X = S
	Y = V
	Z = U
K:
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	h = X
	goto m
J:
	W = 0
	m.StepsLeft = b - 1
	aX = Fn1633(m, l0, 17, W, e+12, W)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = aX
	Y = aZ
	Z = aY
	goto K
n:
	aa = s
	goto o
p:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ax & 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(ac)
	goto c
q:
	ac = int32(uint32(t-u) >> 1)
	goto g
r:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto s
u:
	x = w
	goto v
w:
	ah = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ai = 4
	m.StepsLeft = b - 1
	aj = Fn5881(m, l0, 25493864, bb, ag, ai, ah)
	a = m.M
	b = m.StepsLeft
	ak = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	if aj != 0 {
		goto L
	}
	an = ah
	ao = al
	ap = ak
M:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	n = an
	goto x
L:
	am = 0
	m.StepsLeft = b - 1
	bc = Fn1633(m, l0, (l+2)&255, am, f+12, am)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = bc
	ao = be
	ap = bd
	goto M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bh = Fn5318(m, n, l0, bg, base.I32_wrap_i64(l2), ad, 2)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto N
	}
	aq = 0
O:
	ar = aq
	goto z
N:
	aq = n
	goto O
A:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto B
P:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bm = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	at = 1023
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(at) <= uint32(z) {
		goto R
	}
	au = z
S:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[66]))) = uint8(bn)
	if 1024 <= uint32(z) {
		goto Q
	}
	m.G0 = i + 32
	goto P
R:
	au = at
	goto S
}
func Fn6073(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, aB, z, aC, aD, aE, p, A, B, q, aF, C, aG, aH int32
	var k, D, aI, aJ, d, E, aK, F, G, H, I, J, aL, aM, aN, aO int32
	var j, aP, aQ, K, L, aR, aS, N, O, aT, aU, e, P, Q, aV, R int32
	var S, T, U, aW, aX, aY, V, W, X, aZ, h, r, a0, a1, a2, a3 int32
	var s, g, Y, t, u, a4, Z, aa, v, a5, a6, ab, a7, f, a8, ac int32
	var ad, w, ae, a9, l, af, ag, ba, ah, ai, aj, ak, al, bb, bc, bd int32
	var am, an, ao, be, n, bf, bg, ap, aq, bh, bi, o, ar, x, bj, i int32
	var bk, bl, as, y, at, bm int32
	var au, av, aw, ax, ay int64
	_ = bl
	az = m.G0
	c = az - 32
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+968))
	if aB&-2 == 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	if p == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if A == 0 {
		ar = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != B {
		ar = B
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	m.StepsLeft = b - 1
	aF = Fn10916(m, l0, l1, l2, l3, c+28, c+27, 2, 8577728, 8576576, 3, 2)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		o = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	D = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == D)&base.B2i32(k != 25454056) == D {
		goto j
	}
	if k != 25489056 {
		goto e
	}
k:
	N = base.I32_wrap_i64(l2)
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aU = m.G0
	e = aU - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aZ = Fn6102(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = aZ
m:
	r = 0
	if h == r {
		v = r
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aT) | -515396075520
	m.StepsLeft = b - 1
	a1 = Fn5318(m, h, l0, a0, N, O, 4)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		v = r
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2-16))))
	if a3&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	av = *(*int64)(unsafe.Add(a, uint32(g)))
	if av&-4294967296 == -515396075520 {
		goto n
	}
	Y = base.I32_wrap_i64(av) + s
o:
	t = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(g)+48))
	u = base.I32_wrap_i64(aw)
	if uint32(t) < uint32(u) {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a4 != 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint32(u+Z<<2) <= uint32(t) {
		aa = Z
		goto g
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
c:
	v = h
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+796))
	if a6 != 0 {
		goto r
	}
s:
	m.G0 = e + 16
	o = v
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	bj = m.G0
	i = bj - 32
	m.G0 = i
	bk = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(x), base.Ui32(int32(1))))
	if bk == x {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = m.G0
	f = a7 - 16
	m.G0 = f
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a8 != 0 {
		l = 9
		goto h
	}
	ac = 1
	ad = ab << 2
	if uint32(ad) <= uint32(ac) {
		goto u
	}
	w = ad
v:
	ae = (0-w)&7 + w
	if 103 < uint32(ae) {
		l = 25
		goto h
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae)>>3))+uint32(_consts[65]))))
	l = a9
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if af != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	be = Fn6085(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = be
x:
	if n != 0 {
		goto y
	}
	aq = 0
z:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+796))
	if bi != 0 {
		goto A
	}
B:
	m.G0 = f + 16
	o = aq
	goto b
j:
	au = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(au&16 == 0) == 0 {
		goto k
	}
	if au&128 == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aO = Fn6101(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aO
i:
	if j != 0 {
		goto D
	}
	L = 0
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+796))
	if aS != 0 {
		goto F
	}
G:
	m.G0 = d + 16
	o = L
	goto b
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = 4
	m.StepsLeft = b - 1
	G = Fn5881(m, l0, 25494176, aK, E, F, 8192)
	a = m.M
	b = m.StepsLeft
	H = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	if G != 0 {
		J = 0
		m.StepsLeft = b - 1
		aL = Fn1633(m, l0, 9, J, d+12, J)
		a = m.M
		b = m.StepsLeft
		aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aM))) = aN
		j = aL
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = 0
	goto i
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aQ = Fn5318(m, j, l0, aP, base.I32_wrap_i64(l2), aI, 4)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto H
	}
	K = 0
I:
	L = K
	goto E
H:
	K = j
	goto I
F:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto G
l:
	Q = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494464, aV, P, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	if R != 0 {
		goto J
	}
	V = Q
	W = T
	X = S
K:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	h = V
	goto m
J:
	U = 0
	m.StepsLeft = b - 1
	aW = Fn1633(m, l0, 17, U, e+12, U)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = aW
	W = aY
	X = aX
	goto K
n:
	Y = s
	goto o
p:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aw & 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(aa)
	goto c
q:
	aa = int32(uint32(t-u) >> 2)
	goto g
r:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto s
u:
	w = ac
	goto v
w:
	ag = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = 4
	m.StepsLeft = b - 1
	ai = Fn5881(m, l0, 25493888, ba, af, ah, ag)
	a = m.M
	b = m.StepsLeft
	aj = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	if ai != 0 {
		goto L
	}
	am = ag
	an = ak
	ao = aj
M:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	n = am
	goto x
L:
	al = 0
	m.StepsLeft = b - 1
	bb = Fn1633(m, l0, (l+2)&255, al, f+12, al)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = bb
	an = bd
	ao = bc
	goto M
y:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bg = Fn5318(m, n, l0, bf, base.I32_wrap_i64(l2), ab, 4)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto N
	}
	ap = 0
O:
	aq = ap
	goto z
N:
	ap = n
	goto O
A:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto B
P:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bl = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	as = 1023
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(as) <= uint32(y) {
		goto R
	}
	at = y
S:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[66]))) = uint8(bm)
	if 1024 <= uint32(y) {
		goto Q
	}
	m.G0 = i + 32
	goto P
R:
	at = as
	goto S
}
func Fn6074(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, aB, z, aC, aD, aE, p, A, B, q, aF, C, aG, aH int32
	var k, D, aI, aJ, d, E, aK, F, G, H, I, J, aL, aM, aN, aO int32
	var j, aP, aQ, K, L, aR, aS, N, O, aT, aU, e, P, Q, aV, R int32
	var S, T, U, aW, aX, aY, V, W, X, aZ, h, r, a0, a1, a2, a3 int32
	var s, g, Y, t, u, a4, Z, aa, v, a5, a6, ab, a7, f, a8, ac int32
	var ad, w, ae, a9, l, af, ag, ba, ah, ai, aj, ak, al, bb, bc, bd int32
	var am, an, ao, be, n, bf, bg, ap, aq, bh, bi, o, ar, x, bj, i int32
	var bk, bl, as, y, at, bm int32
	var au, av, aw, ax, ay int64
	_ = bl
	az = m.G0
	c = az - 32
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+968))
	if aB&-2 == 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	if p == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if A == 0 {
		ar = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != B {
		ar = B
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	m.StepsLeft = b - 1
	aF = Fn10916(m, l0, l1, l2, l3, c+28, c+27, 2, 8577243, 8576576, 3, 2)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		o = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	D = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == D)&base.B2i32(k != 25454056) == D {
		goto j
	}
	if k != 25489056 {
		goto e
	}
k:
	N = base.I32_wrap_i64(l2)
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aU = m.G0
	e = aU - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aZ = Fn6104(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = aZ
m:
	r = 0
	if h == r {
		v = r
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aT) | -515396075520
	m.StepsLeft = b - 1
	a1 = Fn5318(m, h, l0, a0, N, O, 4)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		v = r
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2-16))))
	if a3&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	av = *(*int64)(unsafe.Add(a, uint32(g)))
	if av&-4294967296 == -515396075520 {
		goto n
	}
	Y = base.I32_wrap_i64(av) + s
o:
	t = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(g)+48))
	u = base.I32_wrap_i64(aw)
	if uint32(t) < uint32(u) {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a4 != 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint32(u+Z<<2) <= uint32(t) {
		aa = Z
		goto g
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
c:
	v = h
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+796))
	if a6 != 0 {
		goto r
	}
s:
	m.G0 = e + 16
	o = v
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	bj = m.G0
	i = bj - 32
	m.G0 = i
	bk = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(x), base.Ui32(int32(1))))
	if bk == x {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = m.G0
	f = a7 - 16
	m.G0 = f
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a8 != 0 {
		l = 9
		goto h
	}
	ac = 1
	ad = ab << 2
	if uint32(ad) <= uint32(ac) {
		goto u
	}
	w = ad
v:
	ae = (0-w)&7 + w
	if 103 < uint32(ae) {
		l = 25
		goto h
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae)>>3))+uint32(_consts[65]))))
	l = a9
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if af != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	be = Fn6086(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = be
x:
	if n != 0 {
		goto y
	}
	aq = 0
z:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+796))
	if bi != 0 {
		goto A
	}
B:
	m.G0 = f + 16
	o = aq
	goto b
j:
	au = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(au&16 == 0) == 0 {
		goto k
	}
	if au&128 == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aO = Fn6103(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aO
i:
	if j != 0 {
		goto D
	}
	L = 0
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+796))
	if aS != 0 {
		goto F
	}
G:
	m.G0 = d + 16
	o = L
	goto b
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = 4
	m.StepsLeft = b - 1
	G = Fn5881(m, l0, 25494200, aK, E, F, 8192)
	a = m.M
	b = m.StepsLeft
	H = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	if G != 0 {
		J = 0
		m.StepsLeft = b - 1
		aL = Fn1633(m, l0, 9, J, d+12, J)
		a = m.M
		b = m.StepsLeft
		aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aM))) = aN
		j = aL
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = 0
	goto i
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aQ = Fn5318(m, j, l0, aP, base.I32_wrap_i64(l2), aI, 4)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto H
	}
	K = 0
I:
	L = K
	goto E
H:
	K = j
	goto I
F:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto G
l:
	Q = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494488, aV, P, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	if R != 0 {
		goto J
	}
	V = Q
	W = T
	X = S
K:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	h = V
	goto m
J:
	U = 0
	m.StepsLeft = b - 1
	aW = Fn1633(m, l0, 17, U, e+12, U)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = aW
	W = aY
	X = aX
	goto K
n:
	Y = s
	goto o
p:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aw & 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(aa)
	goto c
q:
	aa = int32(uint32(t-u) >> 2)
	goto g
r:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto s
u:
	w = ac
	goto v
w:
	ag = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = 4
	m.StepsLeft = b - 1
	ai = Fn5881(m, l0, 25493912, ba, af, ah, ag)
	a = m.M
	b = m.StepsLeft
	aj = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	if ai != 0 {
		goto L
	}
	am = ag
	an = ak
	ao = aj
M:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	n = am
	goto x
L:
	al = 0
	m.StepsLeft = b - 1
	bb = Fn1633(m, l0, (l+2)&255, al, f+12, al)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = bb
	an = bd
	ao = bc
	goto M
y:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bg = Fn5318(m, n, l0, bf, base.I32_wrap_i64(l2), ab, 4)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto N
	}
	ap = 0
O:
	aq = ap
	goto z
N:
	ap = n
	goto O
A:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto B
P:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bl = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	as = 1023
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(as) <= uint32(y) {
		goto R
	}
	at = y
S:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[66]))) = uint8(bm)
	if 1024 <= uint32(y) {
		goto Q
	}
	m.G0 = i + 32
	goto P
R:
	at = as
	goto S
}
func Fn6075(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, aB, z, aC, aD, aE, p, A, B, q, aF, C, aG, aH int32
	var k, D, aI, aJ, d, E, aK, F, G, H, I, J, aL, aM, aN, aO int32
	var j, aP, aQ, K, L, aR, aS, N, O, aT, aU, e, P, Q, aV, R int32
	var S, T, U, aW, aX, aY, V, W, X, aZ, h, r, a0, a1, a2, a3 int32
	var s, g, Y, t, u, a4, Z, aa, v, a5, a6, ab, a7, f, a8, ac int32
	var ad, w, ae, a9, l, af, ag, ba, ah, ai, aj, ak, al, bb, bc, bd int32
	var am, an, ao, be, n, bf, bg, ap, aq, bh, bi, o, ar, x, bj, i int32
	var bk, bl, as, y, at, bm int32
	var au, av, aw, ax, ay int64
	_ = bl
	az = m.G0
	c = az - 32
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+968))
	if aB&-2 == 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	if p == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if A == 0 {
		ar = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != B {
		ar = B
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	m.StepsLeft = b - 1
	aF = Fn10916(m, l0, l1, l2, l3, c+28, c+27, 2, 8577910, 8576576, 3, 2)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		o = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	D = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == D)&base.B2i32(k != 25454056) == D {
		goto j
	}
	if k != 25489056 {
		goto e
	}
k:
	N = base.I32_wrap_i64(l2)
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aU = m.G0
	e = aU - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aZ = Fn6106(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = aZ
m:
	r = 0
	if h == r {
		v = r
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aT) | -515396075520
	m.StepsLeft = b - 1
	a1 = Fn5318(m, h, l0, a0, N, O, 4)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		v = r
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2-16))))
	if a3&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	av = *(*int64)(unsafe.Add(a, uint32(g)))
	if av&-4294967296 == -515396075520 {
		goto n
	}
	Y = base.I32_wrap_i64(av) + s
o:
	t = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(g)+48))
	u = base.I32_wrap_i64(aw)
	if uint32(t) < uint32(u) {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a4 != 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint32(u+Z<<2) <= uint32(t) {
		aa = Z
		goto g
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
c:
	v = h
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+796))
	if a6 != 0 {
		goto r
	}
s:
	m.G0 = e + 16
	o = v
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	bj = m.G0
	i = bj - 32
	m.G0 = i
	bk = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(x), base.Ui32(int32(1))))
	if bk == x {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = m.G0
	f = a7 - 16
	m.G0 = f
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a8 != 0 {
		l = 9
		goto h
	}
	ac = 1
	ad = ab << 2
	if uint32(ad) <= uint32(ac) {
		goto u
	}
	w = ad
v:
	ae = (0-w)&7 + w
	if 103 < uint32(ae) {
		l = 25
		goto h
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae)>>3))+uint32(_consts[65]))))
	l = a9
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if af != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	be = Fn6087(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = be
x:
	if n != 0 {
		goto y
	}
	aq = 0
z:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+796))
	if bi != 0 {
		goto A
	}
B:
	m.G0 = f + 16
	o = aq
	goto b
j:
	au = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(au&16 == 0) == 0 {
		goto k
	}
	if au&128 == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aO = Fn6105(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aO
i:
	if j != 0 {
		goto D
	}
	L = 0
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+796))
	if aS != 0 {
		goto F
	}
G:
	m.G0 = d + 16
	o = L
	goto b
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = 4
	m.StepsLeft = b - 1
	G = Fn5881(m, l0, 25494224, aK, E, F, 8192)
	a = m.M
	b = m.StepsLeft
	H = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	if G != 0 {
		J = 0
		m.StepsLeft = b - 1
		aL = Fn1633(m, l0, 9, J, d+12, J)
		a = m.M
		b = m.StepsLeft
		aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aM))) = aN
		j = aL
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = 0
	goto i
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aQ = Fn5318(m, j, l0, aP, base.I32_wrap_i64(l2), aI, 4)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto H
	}
	K = 0
I:
	L = K
	goto E
H:
	K = j
	goto I
F:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto G
l:
	Q = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494512, aV, P, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	if R != 0 {
		goto J
	}
	V = Q
	W = T
	X = S
K:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	h = V
	goto m
J:
	U = 0
	m.StepsLeft = b - 1
	aW = Fn1633(m, l0, 17, U, e+12, U)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = aW
	W = aY
	X = aX
	goto K
n:
	Y = s
	goto o
p:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aw & 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(aa)
	goto c
q:
	aa = int32(uint32(t-u) >> 2)
	goto g
r:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto s
u:
	w = ac
	goto v
w:
	ag = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = 4
	m.StepsLeft = b - 1
	ai = Fn5881(m, l0, 25493936, ba, af, ah, ag)
	a = m.M
	b = m.StepsLeft
	aj = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	if ai != 0 {
		goto L
	}
	am = ag
	an = ak
	ao = aj
M:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	n = am
	goto x
L:
	al = 0
	m.StepsLeft = b - 1
	bb = Fn1633(m, l0, (l+2)&255, al, f+12, al)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = bb
	an = bd
	ao = bc
	goto M
y:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bg = Fn5318(m, n, l0, bf, base.I32_wrap_i64(l2), ab, 4)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto N
	}
	ap = 0
O:
	aq = ap
	goto z
N:
	ap = n
	goto O
A:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto B
P:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bl = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	as = 1023
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(as) <= uint32(y) {
		goto R
	}
	at = y
S:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[66]))) = uint8(bm)
	if 1024 <= uint32(y) {
		goto Q
	}
	m.G0 = i + 32
	goto P
R:
	at = as
	goto S
}
func Fn6076(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, aB, z, aC, aD, aE, p, A, B, q, aF, C, aG, aH int32
	var k, D, aI, aJ, d, E, aK, F, G, H, I, J, aL, aM, aN, aO int32
	var j, aP, aQ, K, L, aR, aS, N, O, aT, aU, e, P, Q, aV, R int32
	var S, T, U, aW, aX, aY, V, W, X, aZ, h, r, a0, a1, a2, a3 int32
	var s, g, Y, t, u, a4, Z, aa, v, a5, a6, ab, a7, f, a8, ac int32
	var ad, w, ae, a9, l, af, ag, ba, ah, ai, aj, ak, al, bb, bc, bd int32
	var am, an, ao, be, n, bf, bg, ap, aq, bh, bi, o, ar, x, bj, i int32
	var bk, bl, as, y, at, bm int32
	var au, av, aw, ax, ay int64
	_ = bl
	az = m.G0
	c = az - 32
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+968))
	if aB&-2 == 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	if p == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if A == 0 {
		ar = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != B {
		ar = B
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	m.StepsLeft = b - 1
	aF = Fn10916(m, l0, l1, l2, l3, c+28, c+27, 3, 8575704, 8574436, 7, 3)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		o = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	D = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == D)&base.B2i32(k != 25454056) == D {
		goto j
	}
	if k != 25489056 {
		goto e
	}
k:
	N = base.I32_wrap_i64(l2)
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aU = m.G0
	e = aU - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aZ = Fn6108(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = aZ
m:
	r = 0
	if h == r {
		v = r
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aT) | -515396075520
	m.StepsLeft = b - 1
	a1 = Fn5318(m, h, l0, a0, N, O, 8)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		v = r
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2-16))))
	if a3&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	av = *(*int64)(unsafe.Add(a, uint32(g)))
	if av&-4294967296 == -515396075520 {
		goto n
	}
	Y = base.I32_wrap_i64(av) + s
o:
	t = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(g)+48))
	u = base.I32_wrap_i64(aw)
	if uint32(t) < uint32(u) {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a4 != 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint32(u+Z<<3) <= uint32(t) {
		aa = Z
		goto g
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
c:
	v = h
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+796))
	if a6 != 0 {
		goto r
	}
s:
	m.G0 = e + 16
	o = v
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	bj = m.G0
	i = bj - 32
	m.G0 = i
	bk = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(x), base.Ui32(int32(1))))
	if bk == x {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = m.G0
	f = a7 - 16
	m.G0 = f
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a8 != 0 {
		l = 9
		goto h
	}
	ac = 1
	ad = ab << 3
	if uint32(ad) <= uint32(ac) {
		goto u
	}
	w = ad
v:
	ae = (0-w)&7 + w
	if 103 < uint32(ae) {
		l = 25
		goto h
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae)>>3))+uint32(_consts[65]))))
	l = a9
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if af != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	be = Fn6088(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = be
x:
	if n != 0 {
		goto y
	}
	aq = 0
z:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+796))
	if bi != 0 {
		goto A
	}
B:
	m.G0 = f + 16
	o = aq
	goto b
j:
	au = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(au&16 == 0) == 0 {
		goto k
	}
	if au&128 == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aO = Fn6107(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aO
i:
	if j != 0 {
		goto D
	}
	L = 0
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+796))
	if aS != 0 {
		goto F
	}
G:
	m.G0 = d + 16
	o = L
	goto b
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = 4
	m.StepsLeft = b - 1
	G = Fn5881(m, l0, 25494248, aK, E, F, 8192)
	a = m.M
	b = m.StepsLeft
	H = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	if G != 0 {
		J = 0
		m.StepsLeft = b - 1
		aL = Fn1633(m, l0, 9, J, d+12, J)
		a = m.M
		b = m.StepsLeft
		aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aM))) = aN
		j = aL
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = 0
	goto i
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aQ = Fn5318(m, j, l0, aP, base.I32_wrap_i64(l2), aI, 8)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto H
	}
	K = 0
I:
	L = K
	goto E
H:
	K = j
	goto I
F:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto G
l:
	Q = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494536, aV, P, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	if R != 0 {
		goto J
	}
	V = Q
	W = T
	X = S
K:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	h = V
	goto m
J:
	U = 0
	m.StepsLeft = b - 1
	aW = Fn1633(m, l0, 17, U, e+12, U)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = aW
	W = aY
	X = aX
	goto K
n:
	Y = s
	goto o
p:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aw & 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(aa)
	goto c
q:
	aa = int32(uint32(t-u) >> 3)
	goto g
r:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto s
u:
	w = ac
	goto v
w:
	ag = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = 4
	m.StepsLeft = b - 1
	ai = Fn5881(m, l0, 25493960, ba, af, ah, ag)
	a = m.M
	b = m.StepsLeft
	aj = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	if ai != 0 {
		goto L
	}
	am = ag
	an = ak
	ao = aj
M:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	n = am
	goto x
L:
	al = 0
	m.StepsLeft = b - 1
	bb = Fn1633(m, l0, (l+2)&255, al, f+12, al)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = bb
	an = bd
	ao = bc
	goto M
y:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bg = Fn5318(m, n, l0, bf, base.I32_wrap_i64(l2), ab, 8)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto N
	}
	ap = 0
O:
	aq = ap
	goto z
N:
	ap = n
	goto O
A:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto B
P:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bl = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	as = 1023
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(as) <= uint32(y) {
		goto R
	}
	at = y
S:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[66]))) = uint8(bm)
	if 1024 <= uint32(y) {
		goto Q
	}
	m.G0 = i + 32
	goto P
R:
	at = as
	goto S
}
func Fn6077(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, aB, aC, z, aD, aE, aF, p, A, B, q, aG, C, aH, aI int32
	var k, D, aJ, aK, d, E, aL, F, G, H, I, J, aM, aN, aO, aP int32
	var j, aQ, aR, K, L, aS, aT, N, O, aU, aV, e, P, Q, aW, R int32
	var S, T, U, aX, aY, aZ, V, W, X, a0, h, r, a1, a2, a3, a4 int32
	var s, g, Y, Z, aa, a5, t, a6, a7, u, a8, f, a9, ab, v, ac int32
	var ba, l, ad, ae, bb, af, ag, ah, ai, aj, bc, bd, be, ak, al, am int32
	var bf, n, bg, bh, an, ao, bi, bj, o, ap, w, bk, i, bl, bm, aq int32
	var x, ar, bn int32
	var as, y, at, au, av, aw, ax, ay, az int64
	_ = bm
	aA = m.G0
	c = aA - 32
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+968))
	if aC&-2 == 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	if p == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if A == 0 {
		ap = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != B {
		ap = B
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	m.StepsLeft = b - 1
	aG = Fn10915(m, l0, l1, l2, l3, c+28, c+27, 8529025)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		o = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	D = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == D)&base.B2i32(k != 25454056) == D {
		goto i
	}
	if k != 25489056 {
		goto e
	}
j:
	N = base.I32_wrap_i64(l2)
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aV = m.G0
	e = aV - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	a0 = Fn6110(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = a0
l:
	r = 0
	if h == r {
		t = r
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aU) | -515396075520
	m.StepsLeft = b - 1
	a2 = Fn5318(m, h, l0, a1, N, O, 1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		t = r
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3-16))))
	if a4&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	y = *(*int64)(unsafe.Add(a, uint32(g)+48))
	Y = base.I32_wrap_i64(y)
	at = *(*int64)(unsafe.Add(a, uint32(g)))
	if at&-4294967296 == -515396075520 {
		goto m
	}
	Z = base.I32_wrap_i64(at) + s
n:
	au = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	aa = base.I32_wrap_i64(au)
	if uint32(aa) < uint32(Y) {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a5 != 0 {
		goto p
	}
	aw = *(*int64)(unsafe.Add(a, uint32(g)+40))
	if uint32(aa) < uint32(base.I32_wrap_i64(aw)+Y) {
		goto q
	}
	ax = aw & 4294967295
r:
	ay = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = y & ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax & ay
c:
	t = h
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+796))
	if a7 != 0 {
		goto s
	}
t:
	m.G0 = e + 16
	o = t
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	bk = m.G0
	i = bk - 32
	m.G0 = i
	bl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(w), base.Ui32(int32(1))))
	if bl == w {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = m.G0
	f = a8 - 16
	m.G0 = f
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a9 != 0 {
		l = 9
		goto g
	}
	ab = 1
	if uint32(u) <= uint32(ab) {
		goto v
	}
	v = u
w:
	ac = (0-v)&7 + v
	if 103 < uint32(ac) {
		l = 25
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>3))+uint32(_consts[65]))))
	l = ba
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bf = Fn6089(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = bf
y:
	if n != 0 {
		goto z
	}
	ao = 0
A:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+796))
	if bj != 0 {
		goto B
	}
C:
	m.G0 = f + 16
	o = ao
	goto b
i:
	as = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(as&16 == 0) == 0 {
		goto j
	}
	if as&128 == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aK = m.G0
	d = aK - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aP = Fn6109(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aP
h:
	if j != 0 {
		goto E
	}
	L = 0
F:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+796))
	if aT != 0 {
		goto G
	}
H:
	m.G0 = d + 16
	o = L
	goto b
D:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = 4
	m.StepsLeft = b - 1
	G = Fn5881(m, l0, 25494272, aL, E, F, 8192)
	a = m.M
	b = m.StepsLeft
	H = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	if G != 0 {
		J = 0
		m.StepsLeft = b - 1
		aM = Fn1633(m, l0, 9, J, d+12, J)
		a = m.M
		b = m.StepsLeft
		aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aN))) = aO
		j = aM
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = 0
	goto h
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aR = Fn5318(m, j, l0, aQ, base.I32_wrap_i64(l2), aJ, 1)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto I
	}
	K = 0
J:
	L = K
	goto F
I:
	K = j
	goto J
G:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto H
k:
	Q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494560, aW, P, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	if R != 0 {
		goto K
	}
	V = Q
	W = T
	X = S
L:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	h = V
	goto l
K:
	U = 0
	m.StepsLeft = b - 1
	aX = Fn1633(m, l0, 17, U, e+12, U)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = aX
	W = aZ
	X = aY
	goto L
m:
	Z = s
	goto n
o:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = av
	goto c
q:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = az
	goto c
p:
	ax = au - y
	goto r
s:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto t
v:
	v = ab
	goto w
x:
	ae = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	af = 4
	m.StepsLeft = b - 1
	ag = Fn5881(m, l0, 25493984, bb, ad, af, ae)
	a = m.M
	b = m.StepsLeft
	ah = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + af
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	if ag != 0 {
		goto M
	}
	ak = ae
	al = ai
	am = ah
N:
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	n = ak
	goto y
M:
	aj = 0
	m.StepsLeft = b - 1
	bc = Fn1633(m, l0, (l+2)&255, aj, f+12, aj)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = bc
	al = be
	am = bd
	goto N
z:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bh = Fn5318(m, n, l0, bg, base.I32_wrap_i64(l2), u, 1)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto O
	}
	an = 0
P:
	ao = an
	goto A
O:
	an = n
	goto P
B:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto C
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bm = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	aq = 1023
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(aq) <= uint32(x) {
		goto S
	}
	ar = x
T:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[66]))) = uint8(bn)
	if 1024 <= uint32(x) {
		goto R
	}
	m.G0 = i + 32
	goto Q
S:
	ar = aq
	goto T
}
func Fn6078(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, aB, z, aC, aD, aE, p, A, B, q, aF, C, aG, aH int32
	var k, D, aI, aJ, d, E, aK, F, G, H, I, J, aL, aM, aN, aO int32
	var j, aP, aQ, K, L, aR, aS, N, O, aT, aU, e, P, Q, aV, R int32
	var S, T, U, aW, aX, aY, V, W, X, aZ, h, r, a0, a1, a2, a3 int32
	var s, g, Y, t, u, a4, Z, aa, v, a5, a6, ab, a7, f, a8, ac int32
	var ad, w, ae, a9, l, af, ag, ba, ah, ai, aj, ak, al, bb, bc, bd int32
	var am, an, ao, be, n, bf, bg, ap, aq, bh, bi, o, ar, x, bj, i int32
	var bk, bl, as, y, at, bm int32
	var au, av, aw, ax, ay int64
	_ = bl
	az = m.G0
	c = az - 32
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+968))
	if aB&-2 == 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	if p == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if A == 0 {
		ar = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != B {
		ar = B
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	m.StepsLeft = b - 1
	aF = Fn10916(m, l0, l1, l2, l3, c+28, c+27, 3, 8575465, 8574436, 7, 3)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		o = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	D = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == D)&base.B2i32(k != 25454056) == D {
		goto j
	}
	if k != 25489056 {
		goto e
	}
k:
	N = base.I32_wrap_i64(l2)
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aU = m.G0
	e = aU - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aZ = Fn6112(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = aZ
m:
	r = 0
	if h == r {
		v = r
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aT) | -515396075520
	m.StepsLeft = b - 1
	a1 = Fn5318(m, h, l0, a0, N, O, 8)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		v = r
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2-16))))
	if a3&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	av = *(*int64)(unsafe.Add(a, uint32(g)))
	if av&-4294967296 == -515396075520 {
		goto n
	}
	Y = base.I32_wrap_i64(av) + s
o:
	t = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(g)+48))
	u = base.I32_wrap_i64(aw)
	if uint32(t) < uint32(u) {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a4 != 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint32(u+Z<<3) <= uint32(t) {
		aa = Z
		goto g
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
c:
	v = h
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+796))
	if a6 != 0 {
		goto r
	}
s:
	m.G0 = e + 16
	o = v
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	bj = m.G0
	i = bj - 32
	m.G0 = i
	bk = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(x), base.Ui32(int32(1))))
	if bk == x {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = m.G0
	f = a7 - 16
	m.G0 = f
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a8 != 0 {
		l = 9
		goto h
	}
	ac = 1
	ad = ab << 3
	if uint32(ad) <= uint32(ac) {
		goto u
	}
	w = ad
v:
	ae = (0-w)&7 + w
	if 103 < uint32(ae) {
		l = 25
		goto h
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae)>>3))+uint32(_consts[65]))))
	l = a9
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if af != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	be = Fn6090(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = be
x:
	if n != 0 {
		goto y
	}
	aq = 0
z:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+796))
	if bi != 0 {
		goto A
	}
B:
	m.G0 = f + 16
	o = aq
	goto b
j:
	au = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(au&16 == 0) == 0 {
		goto k
	}
	if au&128 == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aO = Fn6111(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aO
i:
	if j != 0 {
		goto D
	}
	L = 0
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+796))
	if aS != 0 {
		goto F
	}
G:
	m.G0 = d + 16
	o = L
	goto b
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = 4
	m.StepsLeft = b - 1
	G = Fn5881(m, l0, 25494296, aK, E, F, 8192)
	a = m.M
	b = m.StepsLeft
	H = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	if G != 0 {
		J = 0
		m.StepsLeft = b - 1
		aL = Fn1633(m, l0, 9, J, d+12, J)
		a = m.M
		b = m.StepsLeft
		aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aM))) = aN
		j = aL
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = 0
	goto i
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aQ = Fn5318(m, j, l0, aP, base.I32_wrap_i64(l2), aI, 8)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto H
	}
	K = 0
I:
	L = K
	goto E
H:
	K = j
	goto I
F:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto G
l:
	Q = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494584, aV, P, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	if R != 0 {
		goto J
	}
	V = Q
	W = T
	X = S
K:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	h = V
	goto m
J:
	U = 0
	m.StepsLeft = b - 1
	aW = Fn1633(m, l0, 17, U, e+12, U)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = aW
	W = aY
	X = aX
	goto K
n:
	Y = s
	goto o
p:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aw & 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(aa)
	goto c
q:
	aa = int32(uint32(t-u) >> 3)
	goto g
r:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto s
u:
	w = ac
	goto v
w:
	ag = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = 4
	m.StepsLeft = b - 1
	ai = Fn5881(m, l0, 25494008, ba, af, ah, ag)
	a = m.M
	b = m.StepsLeft
	aj = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	if ai != 0 {
		goto L
	}
	am = ag
	an = ak
	ao = aj
M:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	n = am
	goto x
L:
	al = 0
	m.StepsLeft = b - 1
	bb = Fn1633(m, l0, (l+2)&255, al, f+12, al)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = bb
	an = bd
	ao = bc
	goto M
y:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bg = Fn5318(m, n, l0, bf, base.I32_wrap_i64(l2), ab, 8)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto N
	}
	ap = 0
O:
	aq = ap
	goto z
N:
	ap = n
	goto O
A:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto B
P:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bl = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	as = 1023
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(as) <= uint32(y) {
		goto R
	}
	at = y
S:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[66]))) = uint8(bm)
	if 1024 <= uint32(y) {
		goto Q
	}
	m.G0 = i + 32
	goto P
R:
	at = as
	goto S
}
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, aB, z, aC, aD, aE, p, A, B, q, aF, C, aG, aH int32
	var k, D, aI, aJ, d, E, aK, F, G, H, I, J, aL, aM, aN, aO int32
	var j, aP, aQ, K, L, aR, aS, N, O, aT, aU, e, P, Q, aV, R int32
	var S, T, U, aW, aX, aY, V, W, X, aZ, h, r, a0, a1, a2, a3 int32
	var s, g, Y, t, u, a4, Z, aa, v, a5, a6, ab, a7, f, a8, ac int32
	var ad, w, ae, a9, l, af, ag, ba, ah, ai, aj, ak, al, bb, bc, bd int32
	var am, an, ao, be, n, bf, bg, ap, aq, bh, bi, o, ar, x, bj, i int32
	var bk, bl, as, y, at, bm int32
	var au, av, aw, ax, ay int64
	_ = bl
	az = m.G0
	c = az - 32
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+968))
	if aB&-2 == 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	if p == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if A == 0 {
		ar = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != B {
		ar = B
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	m.StepsLeft = b - 1
	aF = Fn10916(m, l0, l1, l2, l3, c+28, c+27, 3, 8575125, 8574436, 7, 3)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		o = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	D = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == D)&base.B2i32(k != 25454056) == D {
		goto j
	}
	if k != 25489056 {
		goto e
	}
k:
	N = base.I32_wrap_i64(l2)
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aU = m.G0
	e = aU - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aZ = Fn6114(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = aZ
m:
	r = 0
	if h == r {
		v = r
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aT) | -515396075520
	m.StepsLeft = b - 1
	a1 = Fn5318(m, h, l0, a0, N, O, 8)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		v = r
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2-16))))
	if a3&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	av = *(*int64)(unsafe.Add(a, uint32(g)))
	if av&-4294967296 == -515396075520 {
		goto n
	}
	Y = base.I32_wrap_i64(av) + s
o:
	t = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(g)+48))
	u = base.I32_wrap_i64(aw)
	if uint32(t) < uint32(u) {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a4 != 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint32(u+Z<<3) <= uint32(t) {
		aa = Z
		goto g
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
c:
	v = h
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+796))
	if a6 != 0 {
		goto r
	}
s:
	m.G0 = e + 16
	o = v
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	bj = m.G0
	i = bj - 32
	m.G0 = i
	bk = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(x), base.Ui32(int32(1))))
	if bk == x {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = m.G0
	f = a7 - 16
	m.G0 = f
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a8 != 0 {
		l = 9
		goto h
	}
	ac = 1
	ad = ab << 3
	if uint32(ad) <= uint32(ac) {
		goto u
	}
	w = ad
v:
	ae = (0-w)&7 + w
	if 103 < uint32(ae) {
		l = 25
		goto h
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae)>>3))+uint32(_consts[65]))))
	l = a9
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if af != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	be = Fn6091(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = be
x:
	if n != 0 {
		goto y
	}
	aq = 0
z:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+796))
	if bi != 0 {
		goto A
	}
B:
	m.G0 = f + 16
	o = aq
	goto b
j:
	au = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(au&16 == 0) == 0 {
		goto k
	}
	if au&128 == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aO = Fn6113(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aO
i:
	if j != 0 {
		goto D
	}
	L = 0
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+796))
	if aS != 0 {
		goto F
	}
G:
	m.G0 = d + 16
	o = L
	goto b
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = 4
	m.StepsLeft = b - 1
	G = Fn5881(m, l0, 25494320, aK, E, F, 8192)
	a = m.M
	b = m.StepsLeft
	H = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	if G != 0 {
		J = 0
		m.StepsLeft = b - 1
		aL = Fn1633(m, l0, 9, J, d+12, J)
		a = m.M
		b = m.StepsLeft
		aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aM))) = aN
		j = aL
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = 0
	goto i
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aQ = Fn5318(m, j, l0, aP, base.I32_wrap_i64(l2), aI, 8)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto H
	}
	K = 0
I:
	L = K
	goto E
H:
	K = j
	goto I
F:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto G
l:
	Q = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25494608, aV, P, 7, Q)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	if R != 0 {
		goto J
	}
	V = Q
	W = T
	X = S
K:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	h = V
	goto m
J:
	U = 0
	m.StepsLeft = b - 1
	aW = Fn1633(m, l0, 17, U, e+12, U)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = aW
	W = aY
	X = aX
	goto K
n:
	Y = s
	goto o
p:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aw & 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(aa)
	goto c
q:
	aa = int32(uint32(t-u) >> 3)
	goto g
r:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto s
u:
	w = ac
	goto v
w:
	ag = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = 4
	m.StepsLeft = b - 1
	ai = Fn5881(m, l0, 25494032, ba, af, ah, ag)
	a = m.M
	b = m.StepsLeft
	aj = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	if ai != 0 {
		goto L
	}
	am = ag
	an = ak
	ao = aj
M:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	n = am
	goto x
L:
	al = 0
	m.StepsLeft = b - 1
	bb = Fn1633(m, l0, (l+2)&255, al, f+12, al)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = bb
	an = bd
	ao = bc
	goto M
y:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bg = Fn5318(m, n, l0, bf, base.I32_wrap_i64(l2), ab, 8)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto N
	}
	ap = 0
O:
	aq = ap
	goto z
N:
	ap = n
	goto O
A:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto B
P:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bl = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	as = 1023
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(as) <= uint32(y) {
		goto R
	}
	at = y
S:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[66]))) = uint8(bm)
	if 1024 <= uint32(y) {
		goto Q
	}
	m.G0 = i + 32
	goto P
R:
	at = as
	goto S
}
func Fn6080(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, aB, aC, A, aD, aE, aF, p, B, C, q, D, aG, E, aH int32
	var aI, k, F, aJ, aK, d, G, aL, H, I, J, K, L, aM, aN, aO int32
	var aP, j, aQ, aR, N, O, aS, aT, P, Q, aU, aV, e, R, S, aW int32
	var T, U, V, W, aX, aY, aZ, X, Y, Z, a0, h, r, a1, a2, a3 int32
	var a4, s, g, aa, t, u, a5, ab, ac, v, a6, a7, ad, a8, f, a9 int32
	var w, ae, x, af, ba, l, ag, ah, bb, ai, aj, ak, al, am, bc, bd int32
	var be, an, ao, ap, bf, n, bg, bh, aq, ar, bi, bj, o, as, y, bk int32
	var i, bl, bm, at, z, au, bn int32
	var av, aw, ax, ay, az int64
	_ = bm
	aA = m.G0
	c = aA - 32
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+968))
	if aC&-2 == 2 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	if p == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if B == 0 {
		as = 0
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if p != C {
		as = C
		goto d
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	D = 1
	m.StepsLeft = b - 1
	aG = Fn10916(m, l0, l1, l2, l3, c+28, c+27, D, 8574863, 8578224, D, 1)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		o = q
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	F = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == F)&base.B2i32(k != 25454056) == F {
		goto j
	}
	if k != 25489056 {
		goto e
	}
k:
	P = base.I32_wrap_i64(l2)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aV = m.G0
	e = aV - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if R != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	a0 = Fn6116(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = a0
m:
	r = 0
	if h == r {
		v = r
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = base.I64_extend_i32_u(P)
	*(*int64)(unsafe.Add(a, uint32(h+56))) = base.I64_extend_i32_u(Q)
	*(*int64)(unsafe.Add(a, uint32(h+48))) = base.I64_extend_i32_u(aU) | -515396075520
	m.StepsLeft = b - 1
	a2 = Fn5318(m, h, l0, a1, P, Q, 2)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		v = r
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3-16))))
	if a4&8 != 0 {
		goto c
	}
	s = 16
	g = h + s
	aw = *(*int64)(unsafe.Add(a, uint32(g)))
	if aw&-4294967296 == -515396075520 {
		goto n
	}
	aa = base.I32_wrap_i64(aw) + s
o:
	t = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(g)+48))
	u = base.I32_wrap_i64(ax)
	if uint32(t) < uint32(u) {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a5 != 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint32(u+ab<<1) <= uint32(t) {
		ac = ab
		goto g
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = az
c:
	v = h
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+796))
	if a7 != 0 {
		goto r
	}
s:
	m.G0 = e + 16
	o = v
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	bk = m.G0
	i = bk - 32
	m.G0 = i
	bl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(y), base.Ui32(int32(1))))
	if bl == y {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = m.G0
	f = a8 - 16
	m.G0 = f
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a9 != 0 {
		l = 9
		goto h
	}
	w = 1
	ae = ad << (uint(w) % 32)
	if uint32(ae) <= uint32(w) {
		goto u
	}
	x = ae
v:
	af = (0-x)&7 + x
	if 103 < uint32(af) {
		l = 25
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>3))+uint32(_consts[65]))))
	l = ba
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ag != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bf = Fn6092(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	n = bf
x:
	if n != 0 {
		goto y
	}
	ar = 0
z:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+796))
	if bj != 0 {
		goto A
	}
B:
	m.G0 = f + 16
	o = ar
	goto b
j:
	av = *(*int64)(unsafe.Add(a, uint32(E+40)))
	if base.B2i32(av&16 == 0) == 0 {
		goto k
	}
	if av&128 == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aK = m.G0
	d = aK - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aP = Fn6115(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = aP
i:
	if j != 0 {
		goto D
	}
	O = 0
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+796))
	if aT != 0 {
		goto F
	}
G:
	m.G0 = d + 16
	o = O
	goto b
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = 4
	m.StepsLeft = b - 1
	I = Fn5881(m, l0, 25494344, aL, G, H, 8192)
	a = m.M
	b = m.StepsLeft
	J = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	if I != 0 {
		L = 0
		m.StepsLeft = b - 1
		aM = Fn1633(m, l0, 9, L, d+12, L)
		a = m.M
		b = m.StepsLeft
		aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aN))) = aO
		j = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	j = 0
	goto i
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aR = Fn5318(m, j, l0, aQ, base.I32_wrap_i64(l2), aJ, 2)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto H
	}
	N = 0
I:
	O = N
	goto E
H:
	N = j
	goto I
F:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto G
l:
	S = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	T = Fn5881(m, l0, 25494632, aW, R, 7, S)
	a = m.M
	b = m.StepsLeft
	U = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	if T != 0 {
		goto J
	}
	X = S
	Y = V
	Z = U
K:
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	h = X
	goto m
J:
	W = 0
	m.StepsLeft = b - 1
	aX = Fn1633(m, l0, 17, W, e+12, W)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = aX
	Y = aZ
	Z = aY
	goto K
n:
	aa = s
	goto o
p:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ax & 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(ac)
	goto c
q:
	ac = int32(uint32(t-u) >> 1)
	goto g
r:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto s
u:
	x = w
	goto v
w:
	ah = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ai = 4
	m.StepsLeft = b - 1
	aj = Fn5881(m, l0, 25494056, bb, ag, ai, ah)
	a = m.M
	b = m.StepsLeft
	ak = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	if aj != 0 {
		goto L
	}
	an = ah
	ao = al
	ap = ak
M:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	n = an
	goto x
L:
	am = 0
	m.StepsLeft = b - 1
	bc = Fn1633(m, l0, (l+2)&255, am, f+12, am)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = bc
	ao = be
	ap = bd
	goto M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bh = Fn5318(m, n, l0, bg, base.I32_wrap_i64(l2), ad, 2)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto N
	}
	aq = 0
O:
	ar = aq
	goto z
N:
	aq = n
	goto O
A:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto B
P:
	*(*int32)(unsafe.Add(a, _consts[14])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1024
	m.StepsLeft = b - 1
	bm = Fn10906(m, i+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	at = 1023
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(at) <= uint32(z) {
		goto R
	}
	au = z
S:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[66]))) = uint8(bn)
	if 1024 <= uint32(z) {
		goto Q
	}
	m.G0 = i + 32
	goto P
R:
	au = at
	goto S
}
func Fn6126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ca, cb, cc, am, aL, aM, aN, cd, an, ce, c, cf, cg, aO, ch, ci int32
	var cj, ao, aP, aQ, p, ck, aR, cl, cm, q, aS, cn, co, cp, cq, cr int32
	var cs, ct, r, aT, cu, ap, cv, d, cw, cx, aU, cy, cz, cA, aq, aV int32
	var aW, s, cB, aX, cC, cD, t, aY, cE, cF, cG, cH, cI, cJ, cK, u int32
	var aZ, cL, ar, cM, e, cN, cO, a0, cP, cQ, cR, as, a1, a2, v, cS int32
	var a3, cT, cU, w, a4, cV, cW, cX, cY, cZ, c0, c1, x, a5, c2, at int32
	var c3, f, c4, c5, a6, c6, c7, c8, au, a7, a8, y, c9, a9, da, db int32
	var z, ba, dc, dd, de, df, dg, dh, di, A, bb, dj, av, dk, g, dl int32
	var dm, bc, dn, do, dp, aw, bd, be, B, dq, bf, dr, ds, C, bg, dt int32
	var du, dv, dw, dx, dy, dz, D, bh, dA, ax, dB, h, dC, dD, bi, dE int32
	var dF, dG, ay, bj, bk, E, dH, bl, dI, dJ, F, bm, dK, dL, dM, dN int32
	var dO, dP, dQ, G, bn, dR, az, dS, i, dT, dU, bo, dV, dW, dX, aA int32
	var bp, bq, H, dY, br, dZ, d0, I, bs, d1, d2, d3, d4, d5, d6, d7 int32
	var J, bt, d8, aB, d9, j, ea, eb, bu, ec, ed, ee, aC, bv, bw, K int32
	var ef, bx, eg, eh, L, by, ei, ej, ek, el, em, en, eo, N, bz, ep int32
	var aD, eq, k, er, es, bA, et, eu, ev, aE, bB, bC, O, ew, bD, ex int32
	var ey, P, bE, ez, eA, eB, eC, eD, eE, eF, Q, bF, eG, aF, eH, l int32
	var eI, eJ, bG, eK, eL, eM, aG, bH, bI, R, eN, bJ, eO, eP, S, bK int32
	var eQ, eR, eS, eT, eU, eV, eW, T, bL, eX, aH, eY, n, eZ, e0, bM int32
	var e1, e2, e3, aI, bN, bO, U, e4, bP, e5, e6, V, bQ, e7, e8, e9 int32
	var fa, fb, fc, fd, W, bR, fe, aJ, ff, o, fg, fh, bS, fi, fj, fk int32
	var aK, bT, bU, X, fl, bV, fm, fn, Y, bW, fo, fp, fq, fr, fs, ft int32
	var fu, Z, bX, fv int32
	var aa, bY, ab, bZ, ac, b0, ad, b1, ae, b2, af, b3, ag, b4, ah, b5 int64
	var ai, b6, aj, b7, ak, b8, al, b9 int64
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	am = *(*int32)(unsafe.Add(a, uint32(cc)))
	aL = 25494368
	if uint32(am) < uint32(aL) {
		goto W
	}
	aM = aL
X:
	if uint32(am) < 25494080 {
		goto Y
	}
	aN = aM
Z:
	cd = base.I32_div_s(am-aN, int32(24))
	switch cd {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 8:
		goto ai
	case 9:
		goto aj
	case 10:
		goto ak
	case 11:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	al = base.I64_extend_i32_u(l3)
	aJ = 8637760
	ff = m.G0
	o = ff - 32
	m.G0 = o
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+968))
	if fh&-2 == 2 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bS == 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bS)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(fk)))
	if aK == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bT == 0 {
		bX = 0
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if aK != bU {
		bX = bU
		goto y
	}
a:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = X
	*(*uint8)(unsafe.Add(a, uint32(o)+27)) = uint8(X)
	m.StepsLeft = b - 1
	fl = Fn6265(m, l0, l2, al, base.I64_extend_i32_u(l4), o+28, o+27)
	a = m.M
	b = m.StepsLeft
	if fl == X {
		Z = X
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	fm = *(*int32)(unsafe.Add(a, uint32(bV)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	Y = *(*int32)(unsafe.Add(a, uint32(fn)))
	bW = 0
	if base.B2i32(base.B2i32(Y == 25454080)|base.B2i32(Y == 25454032) == bW)&base.B2i32(Y != 25454056) == bW {
		goto am
	}
	if Y != 25489056 {
		goto z
	}
an:
	fq = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+27)))
	m.StepsLeft = b - 1
	fs = Fn6267(m, l0, l2, base.I32_wrap_i64(al), fq, fr, aJ)
	a = m.M
	b = m.StepsLeft
	Z = fs
b:
	m.G0 = o + 32
	m.StepsLeft = b
	return Z
al:
	ak = base.I64_extend_i32_u(l3)
	aH = 8637760
	eY = m.G0
	n = eY - 32
	m.G0 = n
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+968))
	if e0&-2 == 2 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bM == 0 {
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e3)))
	if aI == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bN == 0 {
		bR = 0
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if aI != bO {
		bR = bO
		goto A
	}
c:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = U
	*(*uint8)(unsafe.Add(a, uint32(n)+27)) = uint8(U)
	m.StepsLeft = b - 1
	e4 = Fn6295(m, l0, l2, ak, base.I64_extend_i32_u(l4), n+28, n+27)
	a = m.M
	b = m.StepsLeft
	if e4 == U {
		W = U
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	V = *(*int32)(unsafe.Add(a, uint32(e6)))
	bQ = 0
	if base.B2i32(base.B2i32(V == 25454080)|base.B2i32(V == 25454032) == bQ)&base.B2i32(V != 25454056) == bQ {
		goto ao
	}
	if V != 25489056 {
		goto B
	}
ap:
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+27)))
	m.StepsLeft = b - 1
	fb = Fn6297(m, l0, l2, base.I32_wrap_i64(ak), e9, fa, aH)
	a = m.M
	b = m.StepsLeft
	W = fb
d:
	m.G0 = n + 32
	m.StepsLeft = b
	return W
ak:
	aj = base.I64_extend_i32_u(l3)
	aF = 8637760
	eH = m.G0
	l = eH - 32
	m.G0 = l
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+968))
	if eJ&-2 == 2 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bG == 0 {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bG)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(eM)))
	if aG == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bH == 0 {
		bL = 0
		goto C
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if aG != bI {
		bL = bI
		goto C
	}
e:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = R
	*(*uint8)(unsafe.Add(a, uint32(l)+27)) = uint8(R)
	m.StepsLeft = b - 1
	eN = Fn6292(m, l0, l2, aj, base.I64_extend_i32_u(l4), l+28, l+27)
	a = m.M
	b = m.StepsLeft
	if eN == R {
		T = R
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	eO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	S = *(*int32)(unsafe.Add(a, uint32(eP)))
	bK = 0
	if base.B2i32(base.B2i32(S == 25454080)|base.B2i32(S == 25454032) == bK)&base.B2i32(S != 25454056) == bK {
		goto aq
	}
	if S != 25489056 {
		goto D
	}
ar:
	eS = *(*int32)(unsafe.Add(a, uint32(l)+28))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+27)))
	m.StepsLeft = b - 1
	eU = Fn6294(m, l0, l2, base.I32_wrap_i64(aj), eS, eT, aF)
	a = m.M
	b = m.StepsLeft
	T = eU
f:
	m.G0 = l + 32
	m.StepsLeft = b
	return T
aj:
	ai = base.I64_extend_i32_u(l3)
	aD = 8637760
	eq = m.G0
	k = eq - 32
	m.G0 = k
	er = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	es = *(*int32)(unsafe.Add(a, uint32(er)+968))
	if es&-2 == 2 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bA == 0 {
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(bA)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ev)))
	if aE == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bB == 0 {
		bF = 0
		goto E
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if aE != bC {
		bF = bC
		goto E
	}
g:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = O
	*(*uint8)(unsafe.Add(a, uint32(k)+27)) = uint8(O)
	m.StepsLeft = b - 1
	ew = Fn6289(m, l0, l2, ai, base.I64_extend_i32_u(l4), k+28, k+27)
	a = m.M
	b = m.StepsLeft
	if ew == O {
		Q = O
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	ex = *(*int32)(unsafe.Add(a, uint32(bD)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	P = *(*int32)(unsafe.Add(a, uint32(ey)))
	bE = 0
	if base.B2i32(base.B2i32(P == 25454080)|base.B2i32(P == 25454032) == bE)&base.B2i32(P != 25454056) == bE {
		goto as
	}
	if P != 25489056 {
		goto F
	}
at:
	eB = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+27)))
	m.StepsLeft = b - 1
	eD = Fn6291(m, l0, l2, base.I32_wrap_i64(ai), eB, eC, aD)
	a = m.M
	b = m.StepsLeft
	Q = eD
h:
	m.G0 = k + 32
	m.StepsLeft = b
	return Q
ai:
	ah = base.I64_extend_i32_u(l3)
	aB = 8637760
	d9 = m.G0
	j = d9 - 32
	m.G0 = j
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+968))
	if eb&-2 == 2 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu == 0 {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bu)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ee)))
	if aC == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv == 0 {
		bz = 0
		goto G
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if aC != bw {
		bz = bw
		goto G
	}
i:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = K
	*(*uint8)(unsafe.Add(a, uint32(j)+27)) = uint8(K)
	m.StepsLeft = b - 1
	ef = Fn6286(m, l0, l2, ah, base.I64_extend_i32_u(l4), j+28, j+27)
	a = m.M
	b = m.StepsLeft
	if ef == K {
		N = K
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	eg = *(*int32)(unsafe.Add(a, uint32(bx)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	L = *(*int32)(unsafe.Add(a, uint32(eh)))
	by = 0
	if base.B2i32(base.B2i32(L == 25454080)|base.B2i32(L == 25454032) == by)&base.B2i32(L != 25454056) == by {
		goto au
	}
	if L != 25489056 {
		goto H
	}
av:
	ek = *(*int32)(unsafe.Add(a, uint32(j)+28))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(j)+27)))
	m.StepsLeft = b - 1
	em = Fn6288(m, l0, l2, base.I32_wrap_i64(ah), ek, el, aB)
	a = m.M
	b = m.StepsLeft
	N = em
j:
	m.G0 = j + 32
	m.StepsLeft = b
	return N
ah:
	ag = base.I64_extend_i32_u(l3)
	az = 8637760
	dS = m.G0
	i = dS - 32
	m.G0 = i
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+968))
	if dU&-2 == 2 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bo == 0 {
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bo)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(dX)))
	if aA == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bp == 0 {
		bt = 0
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if aA != bq {
		bt = bq
		goto I
	}
k:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = H
	*(*uint8)(unsafe.Add(a, uint32(i)+27)) = uint8(H)
	m.StepsLeft = b - 1
	dY = Fn6283(m, l0, l2, ag, base.I64_extend_i32_u(l4), i+28, i+27)
	a = m.M
	b = m.StepsLeft
	if dY == H {
		J = H
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(br)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	I = *(*int32)(unsafe.Add(a, uint32(d0)))
	bs = 0
	if base.B2i32(base.B2i32(I == 25454080)|base.B2i32(I == 25454032) == bs)&base.B2i32(I != 25454056) == bs {
		goto aw
	}
	if I != 25489056 {
		goto J
	}
ax:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	m.StepsLeft = b - 1
	d5 = Fn6285(m, l0, l2, base.I32_wrap_i64(ag), d3, d4, az)
	a = m.M
	b = m.StepsLeft
	J = d5
l:
	m.G0 = i + 32
	m.StepsLeft = b
	return J
ag:
	af = base.I64_extend_i32_u(l3)
	ax = 8637760
	dB = m.G0
	h = dB - 32
	m.G0 = h
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+968))
	if dD&-2 == 2 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bi == 0 {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bi)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dG)))
	if ay == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bj == 0 {
		bn = 0
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ay != bk {
		bn = bk
		goto K
	}
m:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = E
	*(*uint8)(unsafe.Add(a, uint32(h)+27)) = uint8(E)
	m.StepsLeft = b - 1
	dH = Fn6280(m, l0, l2, af, base.I64_extend_i32_u(l4), h+28, h+27)
	a = m.M
	b = m.StepsLeft
	if dH == E {
		G = E
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	dI = *(*int32)(unsafe.Add(a, uint32(bl)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	F = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bm = 0
	if base.B2i32(base.B2i32(F == 25454080)|base.B2i32(F == 25454032) == bm)&base.B2i32(F != 25454056) == bm {
		goto ay
	}
	if F != 25489056 {
		goto L
	}
az:
	dM = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+27)))
	m.StepsLeft = b - 1
	dO = Fn6282(m, l0, l2, base.I32_wrap_i64(af), dM, dN, ax)
	a = m.M
	b = m.StepsLeft
	G = dO
n:
	m.G0 = h + 32
	m.StepsLeft = b
	return G
af:
	ae = base.I64_extend_i32_u(l3)
	av = 8637760
	dk = m.G0
	g = dk - 32
	m.G0 = g
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+968))
	if dm&-2 == 2 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bc == 0 {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bc)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(dp)))
	if aw == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bd == 0 {
		bh = 0
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if aw != be {
		bh = be
		goto M
	}
o:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = B
	*(*uint8)(unsafe.Add(a, uint32(g)+27)) = uint8(B)
	m.StepsLeft = b - 1
	dq = Fn6277(m, l0, l2, ae, base.I64_extend_i32_u(l4), g+28, g+27)
	a = m.M
	b = m.StepsLeft
	if dq == B {
		D = B
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	dr = *(*int32)(unsafe.Add(a, uint32(bf)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	C = *(*int32)(unsafe.Add(a, uint32(ds)))
	bg = 0
	if base.B2i32(base.B2i32(C == 25454080)|base.B2i32(C == 25454032) == bg)&base.B2i32(C != 25454056) == bg {
		goto aA
	}
	if C != 25489056 {
		goto N
	}
aB:
	dv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	m.StepsLeft = b - 1
	dx = Fn6279(m, l0, l2, base.I32_wrap_i64(ae), dv, dw, av)
	a = m.M
	b = m.StepsLeft
	D = dx
p:
	m.G0 = g + 32
	m.StepsLeft = b
	return D
ae:
	ad = base.I64_extend_i32_u(l3)
	at = 8637760
	c3 = m.G0
	f = c3 - 32
	m.G0 = f
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+968))
	if c5&-2 == 2 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a6 == 0 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	au = *(*int32)(unsafe.Add(a, uint32(c8)))
	if au == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if a7 == 0 {
		bb = 0
		goto O
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if au != a8 {
		bb = a8
		goto O
	}
q:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(y)
	m.StepsLeft = b - 1
	c9 = Fn6274(m, l0, l2, ad, base.I64_extend_i32_u(l4), f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if c9 == y {
		A = y
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	da = *(*int32)(unsafe.Add(a, uint32(a9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	z = *(*int32)(unsafe.Add(a, uint32(db)))
	ba = 0
	if base.B2i32(base.B2i32(z == 25454080)|base.B2i32(z == 25454032) == ba)&base.B2i32(z != 25454056) == ba {
		goto aC
	}
	if z != 25489056 {
		goto P
	}
aD:
	de = *(*int32)(unsafe.Add(a, uint32(f)+28))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	dg = Fn6276(m, l0, l2, base.I32_wrap_i64(ad), de, df, at)
	a = m.M
	b = m.StepsLeft
	A = dg
r:
	m.G0 = f + 32
	m.StepsLeft = b
	return A
ad:
	ac = base.I64_extend_i32_u(l3)
	ar = 8637760
	cM = m.G0
	e = cM - 32
	m.G0 = e
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+968))
	if cO&-2 == 2 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a0 == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	as = *(*int32)(unsafe.Add(a, uint32(cR)))
	if as == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if a1 == 0 {
		a5 = 0
		goto Q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if as != a2 {
		a5 = a2
		goto Q
	}
s:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(v)
	m.StepsLeft = b - 1
	cS = Fn6271(m, l0, l2, ac, base.I64_extend_i32_u(l4), e+28, e+27)
	a = m.M
	b = m.StepsLeft
	if cS == v {
		x = v
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cT = *(*int32)(unsafe.Add(a, uint32(a3)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	w = *(*int32)(unsafe.Add(a, uint32(cU)))
	a4 = 0
	if base.B2i32(base.B2i32(w == 25454080)|base.B2i32(w == 25454032) == a4)&base.B2i32(w != 25454056) == a4 {
		goto aE
	}
	if w != 25489056 {
		goto R
	}
aF:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	m.StepsLeft = b - 1
	cZ = Fn6273(m, l0, l2, base.I32_wrap_i64(ac), cX, cY, ar)
	a = m.M
	b = m.StepsLeft
	x = cZ
t:
	m.G0 = e + 32
	m.StepsLeft = b
	return x
ac:
	ab = base.I64_extend_i32_u(l3)
	ap = 8637760
	cv = m.G0
	d = cv - 32
	m.G0 = d
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+968))
	if cx&-2 == 2 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU == 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aU)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cA)))
	if aq == 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aV == 0 {
		aZ = 0
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aq != aW {
		aZ = aW
		goto S
	}
u:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(s)
	m.StepsLeft = b - 1
	cB = Fn6268(m, l0, l2, ab, base.I64_extend_i32_u(l4), d+28, d+27)
	a = m.M
	b = m.StepsLeft
	if cB == s {
		u = s
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	cC = *(*int32)(unsafe.Add(a, uint32(aX)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	t = *(*int32)(unsafe.Add(a, uint32(cD)))
	aY = 0
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == aY)&base.B2i32(t != 25454056) == aY {
		goto aG
	}
	if t != 25489056 {
		goto T
	}
aH:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	m.StepsLeft = b - 1
	cI = Fn6270(m, l0, l2, base.I32_wrap_i64(ab), cG, cH, ap)
	a = m.M
	b = m.StepsLeft
	u = cI
v:
	m.G0 = d + 32
	m.StepsLeft = b
	return u
ab:
	aa = base.I64_extend_i32_u(l3)
	an = 8637760
	ce = m.G0
	c = ce - 32
	m.G0 = c
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+968))
	if cg&-2 == 2 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO == 0 {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aO)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ao == 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aP == 0 {
		aT = 0
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ao != aQ {
		aT = aQ
		goto U
	}
w:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(p)
	m.StepsLeft = b - 1
	ck = Fn6300(m, l0, l2, aa, base.I64_extend_i32_u(l4), c+28, c+27)
	a = m.M
	b = m.StepsLeft
	if ck == p {
		r = p
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	cl = *(*int32)(unsafe.Add(a, uint32(aR)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	q = *(*int32)(unsafe.Add(a, uint32(cm)))
	aS = 0
	if base.B2i32(base.B2i32(q == 25454080)|base.B2i32(q == 25454032) == aS)&base.B2i32(q != 25454056) == aS {
		goto aI
	}
	if q != 25489056 {
		goto V
	}
aJ:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	m.StepsLeft = b - 1
	cr = Fn6302(m, l0, l2, base.I32_wrap_i64(aa), cp, cq, an)
	a = m.M
	b = m.StepsLeft
	r = cr
x:
	m.G0 = c + 32
	m.StepsLeft = b
	return r
W:
	aM = 25494080
	goto X
Y:
	aN = 25493792
	goto Z
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	m.StepsLeft = b - 1
	cu = Fn10873(m, 8532912, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = cu
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ct = Fn6170(m, l0, l2, base.I32_wrap_i64(aa), cs, an)
	a = m.M
	b = m.StepsLeft
	r = ct
	goto x
aI:
	bY = *(*int64)(unsafe.Add(a, uint32(aR+40)))
	if base.B2i32(bY&16 == 0) == 0 {
		goto aJ
	}
	if bY&128 == 0 {
		goto V
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	co = Fn6301(m, l0, l2, base.I32_wrap_i64(aa), cn, an)
	a = m.M
	b = m.StepsLeft
	r = co
	goto x
S:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	m.StepsLeft = b - 1
	cL = Fn10873(m, 8532912, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = cL
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	cK = Fn6172(m, l0, l2, base.I32_wrap_i64(ab), cJ, ap)
	a = m.M
	b = m.StepsLeft
	u = cK
	goto v
aG:
	bZ = *(*int64)(unsafe.Add(a, uint32(aX+40)))
	if base.B2i32(bZ&16 == 0) == 0 {
		goto aH
	}
	if bZ&128 == 0 {
		goto T
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	cF = Fn6269(m, l0, l2, base.I32_wrap_i64(ab), cE, ap)
	a = m.M
	b = m.StepsLeft
	u = cF
	goto v
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	m.StepsLeft = b - 1
	c2 = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = c2
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	c1 = Fn6174(m, l0, l2, base.I32_wrap_i64(ac), c0, ar)
	a = m.M
	b = m.StepsLeft
	x = c1
	goto t
aE:
	b0 = *(*int64)(unsafe.Add(a, uint32(a3+40)))
	if base.B2i32(b0&16 == 0) == 0 {
		goto aF
	}
	if b0&128 == 0 {
		goto R
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	cW = Fn6272(m, l0, l2, base.I32_wrap_i64(ac), cV, ar)
	a = m.M
	b = m.StepsLeft
	x = cW
	goto t
O:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	m.StepsLeft = b - 1
	dj = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = dj
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	di = Fn6176(m, l0, l2, base.I32_wrap_i64(ad), dh, at)
	a = m.M
	b = m.StepsLeft
	A = di
	goto r
aC:
	b1 = *(*int64)(unsafe.Add(a, uint32(a9+40)))
	if base.B2i32(b1&16 == 0) == 0 {
		goto aD
	}
	if b1&128 == 0 {
		goto P
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dd = Fn6275(m, l0, l2, base.I32_wrap_i64(ad), dc, at)
	a = m.M
	b = m.StepsLeft
	A = dd
	goto r
M:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	m.StepsLeft = b - 1
	dA = Fn10873(m, 8532912, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = dA
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	dz = Fn6178(m, l0, l2, base.I32_wrap_i64(ae), dy, av)
	a = m.M
	b = m.StepsLeft
	D = dz
	goto p
aA:
	b2 = *(*int64)(unsafe.Add(a, uint32(bf+40)))
	if base.B2i32(b2&16 == 0) == 0 {
		goto aB
	}
	if b2&128 == 0 {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	du = Fn6278(m, l0, l2, base.I32_wrap_i64(ae), dt, av)
	a = m.M
	b = m.StepsLeft
	D = du
	goto p
K:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	m.StepsLeft = b - 1
	dR = Fn10873(m, 8532912, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = dR
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+28))
	m.StepsLeft = b - 1
	dQ = Fn6180(m, l0, l2, base.I32_wrap_i64(af), dP, ax)
	a = m.M
	b = m.StepsLeft
	G = dQ
	goto n
ay:
	b3 = *(*int64)(unsafe.Add(a, uint32(bl+40)))
	if base.B2i32(b3&16 == 0) == 0 {
		goto az
	}
	if b3&128 == 0 {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)+28))
	m.StepsLeft = b - 1
	dL = Fn6281(m, l0, l2, base.I32_wrap_i64(af), dK, ax)
	a = m.M
	b = m.StepsLeft
	G = dL
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	m.StepsLeft = b - 1
	d8 = Fn10873(m, 8532912, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = d8
	base.Wasm_trap_unreachable()
	for {
	}
J:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	m.StepsLeft = b - 1
	d7 = Fn6182(m, l0, l2, base.I32_wrap_i64(ag), d6, az)
	a = m.M
	b = m.StepsLeft
	J = d7
	goto l
aw:
	b4 = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(b4&16 == 0) == 0 {
		goto ax
	}
	if b4&128 == 0 {
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	m.StepsLeft = b - 1
	d2 = Fn6284(m, l0, l2, base.I32_wrap_i64(ag), d1, az)
	a = m.M
	b = m.StepsLeft
	J = d2
	goto l
G:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	m.StepsLeft = b - 1
	ep = Fn10873(m, 8532912, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = ep
	base.Wasm_trap_unreachable()
	for {
	}
H:
	en = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	eo = Fn6184(m, l0, l2, base.I32_wrap_i64(ah), en, aB)
	a = m.M
	b = m.StepsLeft
	N = eo
	goto j
au:
	b5 = *(*int64)(unsafe.Add(a, uint32(bx+40)))
	if base.B2i32(b5&16 == 0) == 0 {
		goto av
	}
	if b5&128 == 0 {
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	ej = Fn6287(m, l0, l2, base.I32_wrap_i64(ah), ei, aB)
	a = m.M
	b = m.StepsLeft
	N = ej
	goto j
E:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	m.StepsLeft = b - 1
	eG = Fn10873(m, 8532912, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = eG
	base.Wasm_trap_unreachable()
	for {
	}
F:
	eE = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	eF = Fn6186(m, l0, l2, base.I32_wrap_i64(ai), eE, aD)
	a = m.M
	b = m.StepsLeft
	Q = eF
	goto h
as:
	b6 = *(*int64)(unsafe.Add(a, uint32(bD+40)))
	if base.B2i32(b6&16 == 0) == 0 {
		goto at
	}
	if b6&128 == 0 {
		goto F
	}
	ez = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	eA = Fn6290(m, l0, l2, base.I32_wrap_i64(ai), ez, aD)
	a = m.M
	b = m.StepsLeft
	Q = eA
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	m.StepsLeft = b - 1
	eX = Fn10873(m, 8532912, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = eX
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	eW = Fn6188(m, l0, l2, base.I32_wrap_i64(aj), eV, aF)
	a = m.M
	b = m.StepsLeft
	T = eW
	goto f
aq:
	b7 = *(*int64)(unsafe.Add(a, uint32(bJ+40)))
	if base.B2i32(b7&16 == 0) == 0 {
		goto ar
	}
	if b7&128 == 0 {
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	eR = Fn6293(m, l0, l2, base.I32_wrap_i64(aj), eQ, aF)
	a = m.M
	b = m.StepsLeft
	T = eR
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	m.StepsLeft = b - 1
	fe = Fn10873(m, 8532912, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = fe
	base.Wasm_trap_unreachable()
	for {
	}
B:
	fc = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	fd = Fn6190(m, l0, l2, base.I32_wrap_i64(ak), fc, aH)
	a = m.M
	b = m.StepsLeft
	W = fd
	goto d
ao:
	b8 = *(*int64)(unsafe.Add(a, uint32(bP+40)))
	if base.B2i32(b8&16 == 0) == 0 {
		goto ap
	}
	if b8&128 == 0 {
		goto B
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	e8 = Fn6296(m, l0, l2, base.I32_wrap_i64(ak), e7, aH)
	a = m.M
	b = m.StepsLeft
	W = e8
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	m.StepsLeft = b - 1
	fv = Fn10873(m, 8532912, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = fv
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ft = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	fu = Fn6168(m, l0, l2, base.I32_wrap_i64(al), ft, aJ)
	a = m.M
	b = m.StepsLeft
	Z = fu
	goto b
am:
	b9 = *(*int64)(unsafe.Add(a, uint32(bV+40)))
	if base.B2i32(b9&16 == 0) == 0 {
		goto an
	}
	if b9&128 == 0 {
		goto z
	}
	fo = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	fp = Fn6266(m, l0, l2, base.I32_wrap_i64(al), fo, aJ)
	a = m.M
	b = m.StepsLeft
	Z = fp
	goto b
}
func Fn6299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ca, cb, cc, am, aL, aM, aN, cd, an, ce, c, cf, cg, aO, ch, ci int32
	var cj, ao, aP, aQ, p, ck, aR, cl, cm, q, aS, cn, co, cp, cq, cr int32
	var cs, ct, r, aT, cu, ap, cv, d, cw, cx, aU, cy, cz, cA, aq, aV int32
	var aW, s, cB, aX, cC, cD, t, aY, cE, cF, cG, cH, cI, cJ, cK, u int32
	var aZ, cL, ar, cM, e, cN, cO, a0, cP, cQ, cR, as, a1, a2, v, cS int32
	var a3, cT, cU, w, a4, cV, cW, cX, cY, cZ, c0, c1, x, a5, c2, at int32
	var c3, f, c4, c5, a6, c6, c7, c8, au, a7, a8, y, c9, a9, da, db int32
	var z, ba, dc, dd, de, df, dg, dh, di, A, bb, dj, av, dk, g, dl int32
	var dm, bc, dn, do, dp, aw, bd, be, B, dq, bf, dr, ds, C, bg, dt int32
	var du, dv, dw, dx, dy, dz, D, bh, dA, ax, dB, h, dC, dD, bi, dE int32
	var dF, dG, ay, bj, bk, E, dH, bl, dI, dJ, F, bm, dK, dL, dM, dN int32
	var dO, dP, dQ, G, bn, dR, az, dS, i, dT, dU, bo, dV, dW, dX, aA int32
	var bp, bq, H, dY, br, dZ, d0, I, bs, d1, d2, d3, d4, d5, d6, d7 int32
	var J, bt, d8, aB, d9, j, ea, eb, bu, ec, ed, ee, aC, bv, bw, K int32
	var ef, bx, eg, eh, L, by, ei, ej, ek, el, em, en, eo, N, bz, ep int32
	var aD, eq, k, er, es, bA, et, eu, ev, aE, bB, bC, O, ew, bD, ex int32
	var ey, P, bE, ez, eA, eB, eC, eD, eE, eF, Q, bF, eG, aF, eH, l int32
	var eI, eJ, bG, eK, eL, eM, aG, bH, bI, R, eN, bJ, eO, eP, S, bK int32
	var eQ, eR, eS, eT, eU, eV, eW, T, bL, eX, aH, eY, n, eZ, e0, bM int32
	var e1, e2, e3, aI, bN, bO, U, e4, bP, e5, e6, V, bQ, e7, e8, e9 int32
	var fa, fb, fc, fd, W, bR, fe, aJ, ff, o, fg, fh, bS, fi, fj, fk int32
	var aK, bT, bU, X, fl, bV, fm, fn, Y, bW, fo, fp, fq, fr, fs, ft int32
	var fu, Z, bX, fv int32
	var aa, bY, ab, bZ, ac, b0, ad, b1, ae, b2, af, b3, ag, b4, ah, b5 int64
	var ai, b6, aj, b7, ak, b8, al, b9 int64
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	am = *(*int32)(unsafe.Add(a, uint32(cc)))
	aL = 25494368
	if uint32(am) < uint32(aL) {
		goto W
	}
	aM = aL
X:
	if uint32(am) < 25494080 {
		goto Y
	}
	aN = aM
Z:
	cd = base.I32_div_s(am-aN, int32(24))
	switch cd {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 8:
		goto ai
	case 9:
		goto aj
	case 10:
		goto ak
	case 11:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	al = base.I64_extend_i32_u(l3)
	aJ = 8637760
	ff = m.G0
	o = ff - 32
	m.G0 = o
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+968))
	if fh&-2 == 2 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bS == 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bS)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(fk)))
	if aK == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bT == 0 {
		bX = 0
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if aK != bU {
		bX = bU
		goto y
	}
a:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = X
	*(*uint8)(unsafe.Add(a, uint32(o)+27)) = uint8(X)
	m.StepsLeft = b - 1
	fl = Fn6265(m, l0, l2, al, -1, o+28, o+27)
	a = m.M
	b = m.StepsLeft
	if fl == X {
		Z = X
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	fm = *(*int32)(unsafe.Add(a, uint32(bV)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	Y = *(*int32)(unsafe.Add(a, uint32(fn)))
	bW = 0
	if base.B2i32(base.B2i32(Y == 25454080)|base.B2i32(Y == 25454032) == bW)&base.B2i32(Y != 25454056) == bW {
		goto am
	}
	if Y != 25489056 {
		goto z
	}
an:
	fq = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+27)))
	m.StepsLeft = b - 1
	fs = Fn6267(m, l0, l2, base.I32_wrap_i64(al), fq, fr, aJ)
	a = m.M
	b = m.StepsLeft
	Z = fs
b:
	m.G0 = o + 32
	m.StepsLeft = b
	return Z
al:
	ak = base.I64_extend_i32_u(l3)
	aH = 8637760
	eY = m.G0
	n = eY - 32
	m.G0 = n
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+968))
	if e0&-2 == 2 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bM == 0 {
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e3)))
	if aI == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bN == 0 {
		bR = 0
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if aI != bO {
		bR = bO
		goto A
	}
c:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = U
	*(*uint8)(unsafe.Add(a, uint32(n)+27)) = uint8(U)
	m.StepsLeft = b - 1
	e4 = Fn6295(m, l0, l2, ak, -1, n+28, n+27)
	a = m.M
	b = m.StepsLeft
	if e4 == U {
		W = U
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	V = *(*int32)(unsafe.Add(a, uint32(e6)))
	bQ = 0
	if base.B2i32(base.B2i32(V == 25454080)|base.B2i32(V == 25454032) == bQ)&base.B2i32(V != 25454056) == bQ {
		goto ao
	}
	if V != 25489056 {
		goto B
	}
ap:
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+27)))
	m.StepsLeft = b - 1
	fb = Fn6297(m, l0, l2, base.I32_wrap_i64(ak), e9, fa, aH)
	a = m.M
	b = m.StepsLeft
	W = fb
d:
	m.G0 = n + 32
	m.StepsLeft = b
	return W
ak:
	aj = base.I64_extend_i32_u(l3)
	aF = 8637760
	eH = m.G0
	l = eH - 32
	m.G0 = l
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+968))
	if eJ&-2 == 2 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bG == 0 {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bG)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(eM)))
	if aG == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bH == 0 {
		bL = 0
		goto C
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if aG != bI {
		bL = bI
		goto C
	}
e:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = R
	*(*uint8)(unsafe.Add(a, uint32(l)+27)) = uint8(R)
	m.StepsLeft = b - 1
	eN = Fn6292(m, l0, l2, aj, -1, l+28, l+27)
	a = m.M
	b = m.StepsLeft
	if eN == R {
		T = R
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	eO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	S = *(*int32)(unsafe.Add(a, uint32(eP)))
	bK = 0
	if base.B2i32(base.B2i32(S == 25454080)|base.B2i32(S == 25454032) == bK)&base.B2i32(S != 25454056) == bK {
		goto aq
	}
	if S != 25489056 {
		goto D
	}
ar:
	eS = *(*int32)(unsafe.Add(a, uint32(l)+28))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+27)))
	m.StepsLeft = b - 1
	eU = Fn6294(m, l0, l2, base.I32_wrap_i64(aj), eS, eT, aF)
	a = m.M
	b = m.StepsLeft
	T = eU
f:
	m.G0 = l + 32
	m.StepsLeft = b
	return T
aj:
	ai = base.I64_extend_i32_u(l3)
	aD = 8637760
	eq = m.G0
	k = eq - 32
	m.G0 = k
	er = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	es = *(*int32)(unsafe.Add(a, uint32(er)+968))
	if es&-2 == 2 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bA == 0 {
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(bA)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ev)))
	if aE == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bB == 0 {
		bF = 0
		goto E
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if aE != bC {
		bF = bC
		goto E
	}
g:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = O
	*(*uint8)(unsafe.Add(a, uint32(k)+27)) = uint8(O)
	m.StepsLeft = b - 1
	ew = Fn6289(m, l0, l2, ai, -1, k+28, k+27)
	a = m.M
	b = m.StepsLeft
	if ew == O {
		Q = O
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	ex = *(*int32)(unsafe.Add(a, uint32(bD)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	P = *(*int32)(unsafe.Add(a, uint32(ey)))
	bE = 0
	if base.B2i32(base.B2i32(P == 25454080)|base.B2i32(P == 25454032) == bE)&base.B2i32(P != 25454056) == bE {
		goto as
	}
	if P != 25489056 {
		goto F
	}
at:
	eB = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+27)))
	m.StepsLeft = b - 1
	eD = Fn6291(m, l0, l2, base.I32_wrap_i64(ai), eB, eC, aD)
	a = m.M
	b = m.StepsLeft
	Q = eD
h:
	m.G0 = k + 32
	m.StepsLeft = b
	return Q
ai:
	ah = base.I64_extend_i32_u(l3)
	aB = 8637760
	d9 = m.G0
	j = d9 - 32
	m.G0 = j
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+968))
	if eb&-2 == 2 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu == 0 {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bu)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ee)))
	if aC == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv == 0 {
		bz = 0
		goto G
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if aC != bw {
		bz = bw
		goto G
	}
i:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = K
	*(*uint8)(unsafe.Add(a, uint32(j)+27)) = uint8(K)
	m.StepsLeft = b - 1
	ef = Fn6286(m, l0, l2, ah, -1, j+28, j+27)
	a = m.M
	b = m.StepsLeft
	if ef == K {
		N = K
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	eg = *(*int32)(unsafe.Add(a, uint32(bx)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	L = *(*int32)(unsafe.Add(a, uint32(eh)))
	by = 0
	if base.B2i32(base.B2i32(L == 25454080)|base.B2i32(L == 25454032) == by)&base.B2i32(L != 25454056) == by {
		goto au
	}
	if L != 25489056 {
		goto H
	}
av:
	ek = *(*int32)(unsafe.Add(a, uint32(j)+28))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(j)+27)))
	m.StepsLeft = b - 1
	em = Fn6288(m, l0, l2, base.I32_wrap_i64(ah), ek, el, aB)
	a = m.M
	b = m.StepsLeft
	N = em
j:
	m.G0 = j + 32
	m.StepsLeft = b
	return N
ah:
	ag = base.I64_extend_i32_u(l3)
	az = 8637760
	dS = m.G0
	i = dS - 32
	m.G0 = i
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+968))
	if dU&-2 == 2 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bo == 0 {
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bo)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(dX)))
	if aA == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bp == 0 {
		bt = 0
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if aA != bq {
		bt = bq
		goto I
	}
k:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = H
	*(*uint8)(unsafe.Add(a, uint32(i)+27)) = uint8(H)
	m.StepsLeft = b - 1
	dY = Fn6283(m, l0, l2, ag, -1, i+28, i+27)
	a = m.M
	b = m.StepsLeft
	if dY == H {
		J = H
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(br)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	I = *(*int32)(unsafe.Add(a, uint32(d0)))
	bs = 0
	if base.B2i32(base.B2i32(I == 25454080)|base.B2i32(I == 25454032) == bs)&base.B2i32(I != 25454056) == bs {
		goto aw
	}
	if I != 25489056 {
		goto J
	}
ax:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	m.StepsLeft = b - 1
	d5 = Fn6285(m, l0, l2, base.I32_wrap_i64(ag), d3, d4, az)
	a = m.M
	b = m.StepsLeft
	J = d5
l:
	m.G0 = i + 32
	m.StepsLeft = b
	return J
ag:
	af = base.I64_extend_i32_u(l3)
	ax = 8637760
	dB = m.G0
	h = dB - 32
	m.G0 = h
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+968))
	if dD&-2 == 2 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bi == 0 {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bi)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dG)))
	if ay == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bj == 0 {
		bn = 0
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ay != bk {
		bn = bk
		goto K
	}
m:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = E
	*(*uint8)(unsafe.Add(a, uint32(h)+27)) = uint8(E)
	m.StepsLeft = b - 1
	dH = Fn6280(m, l0, l2, af, -1, h+28, h+27)
	a = m.M
	b = m.StepsLeft
	if dH == E {
		G = E
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	dI = *(*int32)(unsafe.Add(a, uint32(bl)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	F = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bm = 0
	if base.B2i32(base.B2i32(F == 25454080)|base.B2i32(F == 25454032) == bm)&base.B2i32(F != 25454056) == bm {
		goto ay
	}
	if F != 25489056 {
		goto L
	}
az:
	dM = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+27)))
	m.StepsLeft = b - 1
	dO = Fn6282(m, l0, l2, base.I32_wrap_i64(af), dM, dN, ax)
	a = m.M
	b = m.StepsLeft
	G = dO
n:
	m.G0 = h + 32
	m.StepsLeft = b
	return G
af:
	ae = base.I64_extend_i32_u(l3)
	av = 8637760
	dk = m.G0
	g = dk - 32
	m.G0 = g
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+968))
	if dm&-2 == 2 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bc == 0 {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bc)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(dp)))
	if aw == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bd == 0 {
		bh = 0
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if aw != be {
		bh = be
		goto M
	}
o:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = B
	*(*uint8)(unsafe.Add(a, uint32(g)+27)) = uint8(B)
	m.StepsLeft = b - 1
	dq = Fn6277(m, l0, l2, ae, -1, g+28, g+27)
	a = m.M
	b = m.StepsLeft
	if dq == B {
		D = B
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	dr = *(*int32)(unsafe.Add(a, uint32(bf)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	C = *(*int32)(unsafe.Add(a, uint32(ds)))
	bg = 0
	if base.B2i32(base.B2i32(C == 25454080)|base.B2i32(C == 25454032) == bg)&base.B2i32(C != 25454056) == bg {
		goto aA
	}
	if C != 25489056 {
		goto N
	}
aB:
	dv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	m.StepsLeft = b - 1
	dx = Fn6279(m, l0, l2, base.I32_wrap_i64(ae), dv, dw, av)
	a = m.M
	b = m.StepsLeft
	D = dx
p:
	m.G0 = g + 32
	m.StepsLeft = b
	return D
ae:
	ad = base.I64_extend_i32_u(l3)
	at = 8637760
	c3 = m.G0
	f = c3 - 32
	m.G0 = f
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+968))
	if c5&-2 == 2 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a6 == 0 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	au = *(*int32)(unsafe.Add(a, uint32(c8)))
	if au == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if a7 == 0 {
		bb = 0
		goto O
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if au != a8 {
		bb = a8
		goto O
	}
q:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(y)
	m.StepsLeft = b - 1
	c9 = Fn6274(m, l0, l2, ad, -1, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if c9 == y {
		A = y
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	da = *(*int32)(unsafe.Add(a, uint32(a9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	z = *(*int32)(unsafe.Add(a, uint32(db)))
	ba = 0
	if base.B2i32(base.B2i32(z == 25454080)|base.B2i32(z == 25454032) == ba)&base.B2i32(z != 25454056) == ba {
		goto aC
	}
	if z != 25489056 {
		goto P
	}
aD:
	de = *(*int32)(unsafe.Add(a, uint32(f)+28))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	dg = Fn6276(m, l0, l2, base.I32_wrap_i64(ad), de, df, at)
	a = m.M
	b = m.StepsLeft
	A = dg
r:
	m.G0 = f + 32
	m.StepsLeft = b
	return A
ad:
	ac = base.I64_extend_i32_u(l3)
	ar = 8637760
	cM = m.G0
	e = cM - 32
	m.G0 = e
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+968))
	if cO&-2 == 2 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a0 == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	as = *(*int32)(unsafe.Add(a, uint32(cR)))
	if as == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if a1 == 0 {
		a5 = 0
		goto Q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if as != a2 {
		a5 = a2
		goto Q
	}
s:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(v)
	m.StepsLeft = b - 1
	cS = Fn6271(m, l0, l2, ac, -1, e+28, e+27)
	a = m.M
	b = m.StepsLeft
	if cS == v {
		x = v
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cT = *(*int32)(unsafe.Add(a, uint32(a3)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	w = *(*int32)(unsafe.Add(a, uint32(cU)))
	a4 = 0
	if base.B2i32(base.B2i32(w == 25454080)|base.B2i32(w == 25454032) == a4)&base.B2i32(w != 25454056) == a4 {
		goto aE
	}
	if w != 25489056 {
		goto R
	}
aF:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	m.StepsLeft = b - 1
	cZ = Fn6273(m, l0, l2, base.I32_wrap_i64(ac), cX, cY, ar)
	a = m.M
	b = m.StepsLeft
	x = cZ
t:
	m.G0 = e + 32
	m.StepsLeft = b
	return x
ac:
	ab = base.I64_extend_i32_u(l3)
	ap = 8637760
	cv = m.G0
	d = cv - 32
	m.G0 = d
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+968))
	if cx&-2 == 2 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU == 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aU)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cA)))
	if aq == 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aV == 0 {
		aZ = 0
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aq != aW {
		aZ = aW
		goto S
	}
u:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(s)
	m.StepsLeft = b - 1
	cB = Fn6268(m, l0, l2, ab, -1, d+28, d+27)
	a = m.M
	b = m.StepsLeft
	if cB == s {
		u = s
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	cC = *(*int32)(unsafe.Add(a, uint32(aX)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	t = *(*int32)(unsafe.Add(a, uint32(cD)))
	aY = 0
	if base.B2i32(base.B2i32(t == 25454080)|base.B2i32(t == 25454032) == aY)&base.B2i32(t != 25454056) == aY {
		goto aG
	}
	if t != 25489056 {
		goto T
	}
aH:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	m.StepsLeft = b - 1
	cI = Fn6270(m, l0, l2, base.I32_wrap_i64(ab), cG, cH, ap)
	a = m.M
	b = m.StepsLeft
	u = cI
v:
	m.G0 = d + 32
	m.StepsLeft = b
	return u
ab:
	aa = base.I64_extend_i32_u(l3)
	an = 8637760
	ce = m.G0
	c = ce - 32
	m.G0 = c
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+968))
	if cg&-2 == 2 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO == 0 {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aO)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ao == 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aP == 0 {
		aT = 0
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ao != aQ {
		aT = aQ
		goto U
	}
w:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(p)
	m.StepsLeft = b - 1
	ck = Fn6300(m, l0, l2, aa, -1, c+28, c+27)
	a = m.M
	b = m.StepsLeft
	if ck == p {
		r = p
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	cl = *(*int32)(unsafe.Add(a, uint32(aR)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	q = *(*int32)(unsafe.Add(a, uint32(cm)))
	aS = 0
	if base.B2i32(base.B2i32(q == 25454080)|base.B2i32(q == 25454032) == aS)&base.B2i32(q != 25454056) == aS {
		goto aI
	}
	if q != 25489056 {
		goto V
	}
aJ:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	m.StepsLeft = b - 1
	cr = Fn6302(m, l0, l2, base.I32_wrap_i64(aa), cp, cq, an)
	a = m.M
	b = m.StepsLeft
	r = cr
x:
	m.G0 = c + 32
	m.StepsLeft = b
	return r
W:
	aM = 25494080
	goto X
Y:
	aN = 25493792
	goto Z
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	m.StepsLeft = b - 1
	cu = Fn10873(m, 8532912, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = cu
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ct = Fn6170(m, l0, l2, base.I32_wrap_i64(aa), cs, an)
	a = m.M
	b = m.StepsLeft
	r = ct
	goto x
aI:
	bY = *(*int64)(unsafe.Add(a, uint32(aR+40)))
	if base.B2i32(bY&16 == 0) == 0 {
		goto aJ
	}
	if bY&128 == 0 {
		goto V
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	co = Fn6301(m, l0, l2, base.I32_wrap_i64(aa), cn, an)
	a = m.M
	b = m.StepsLeft
	r = co
	goto x
S:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	m.StepsLeft = b - 1
	cL = Fn10873(m, 8532912, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = cL
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	cK = Fn6172(m, l0, l2, base.I32_wrap_i64(ab), cJ, ap)
	a = m.M
	b = m.StepsLeft
	u = cK
	goto v
aG:
	bZ = *(*int64)(unsafe.Add(a, uint32(aX+40)))
	if base.B2i32(bZ&16 == 0) == 0 {
		goto aH
	}
	if bZ&128 == 0 {
		goto T
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	cF = Fn6269(m, l0, l2, base.I32_wrap_i64(ab), cE, ap)
	a = m.M
	b = m.StepsLeft
	u = cF
	goto v
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	m.StepsLeft = b - 1
	c2 = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = c2
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	c1 = Fn6174(m, l0, l2, base.I32_wrap_i64(ac), c0, ar)
	a = m.M
	b = m.StepsLeft
	x = c1
	goto t
aE:
	b0 = *(*int64)(unsafe.Add(a, uint32(a3+40)))
	if base.B2i32(b0&16 == 0) == 0 {
		goto aF
	}
	if b0&128 == 0 {
		goto R
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	cW = Fn6272(m, l0, l2, base.I32_wrap_i64(ac), cV, ar)
	a = m.M
	b = m.StepsLeft
	x = cW
	goto t
O:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	m.StepsLeft = b - 1
	dj = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = dj
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	di = Fn6176(m, l0, l2, base.I32_wrap_i64(ad), dh, at)
	a = m.M
	b = m.StepsLeft
	A = di
	goto r
aC:
	b1 = *(*int64)(unsafe.Add(a, uint32(a9+40)))
	if base.B2i32(b1&16 == 0) == 0 {
		goto aD
	}
	if b1&128 == 0 {
		goto P
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dd = Fn6275(m, l0, l2, base.I32_wrap_i64(ad), dc, at)
	a = m.M
	b = m.StepsLeft
	A = dd
	goto r
M:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	m.StepsLeft = b - 1
	dA = Fn10873(m, 8532912, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = dA
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	dz = Fn6178(m, l0, l2, base.I32_wrap_i64(ae), dy, av)
	a = m.M
	b = m.StepsLeft
	D = dz
	goto p
aA:
	b2 = *(*int64)(unsafe.Add(a, uint32(bf+40)))
	if base.B2i32(b2&16 == 0) == 0 {
		goto aB
	}
	if b2&128 == 0 {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	du = Fn6278(m, l0, l2, base.I32_wrap_i64(ae), dt, av)
	a = m.M
	b = m.StepsLeft
	D = du
	goto p
K:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	m.StepsLeft = b - 1
	dR = Fn10873(m, 8532912, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = dR
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+28))
	m.StepsLeft = b - 1
	dQ = Fn6180(m, l0, l2, base.I32_wrap_i64(af), dP, ax)
	a = m.M
	b = m.StepsLeft
	G = dQ
	goto n
ay:
	b3 = *(*int64)(unsafe.Add(a, uint32(bl+40)))
	if base.B2i32(b3&16 == 0) == 0 {
		goto az
	}
	if b3&128 == 0 {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)+28))
	m.StepsLeft = b - 1
	dL = Fn6281(m, l0, l2, base.I32_wrap_i64(af), dK, ax)
	a = m.M
	b = m.StepsLeft
	G = dL
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	m.StepsLeft = b - 1
	d8 = Fn10873(m, 8532912, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = d8
	base.Wasm_trap_unreachable()
	for {
	}
J:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	m.StepsLeft = b - 1
	d7 = Fn6182(m, l0, l2, base.I32_wrap_i64(ag), d6, az)
	a = m.M
	b = m.StepsLeft
	J = d7
	goto l
aw:
	b4 = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(b4&16 == 0) == 0 {
		goto ax
	}
	if b4&128 == 0 {
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	m.StepsLeft = b - 1
	d2 = Fn6284(m, l0, l2, base.I32_wrap_i64(ag), d1, az)
	a = m.M
	b = m.StepsLeft
	J = d2
	goto l
G:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	m.StepsLeft = b - 1
	ep = Fn10873(m, 8532912, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = ep
	base.Wasm_trap_unreachable()
	for {
	}
H:
	en = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	eo = Fn6184(m, l0, l2, base.I32_wrap_i64(ah), en, aB)
	a = m.M
	b = m.StepsLeft
	N = eo
	goto j
au:
	b5 = *(*int64)(unsafe.Add(a, uint32(bx+40)))
	if base.B2i32(b5&16 == 0) == 0 {
		goto av
	}
	if b5&128 == 0 {
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	ej = Fn6287(m, l0, l2, base.I32_wrap_i64(ah), ei, aB)
	a = m.M
	b = m.StepsLeft
	N = ej
	goto j
E:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	m.StepsLeft = b - 1
	eG = Fn10873(m, 8532912, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = eG
	base.Wasm_trap_unreachable()
	for {
	}
F:
	eE = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	eF = Fn6186(m, l0, l2, base.I32_wrap_i64(ai), eE, aD)
	a = m.M
	b = m.StepsLeft
	Q = eF
	goto h
as:
	b6 = *(*int64)(unsafe.Add(a, uint32(bD+40)))
	if base.B2i32(b6&16 == 0) == 0 {
		goto at
	}
	if b6&128 == 0 {
		goto F
	}
	ez = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	eA = Fn6290(m, l0, l2, base.I32_wrap_i64(ai), ez, aD)
	a = m.M
	b = m.StepsLeft
	Q = eA
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	m.StepsLeft = b - 1
	eX = Fn10873(m, 8532912, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = eX
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	eW = Fn6188(m, l0, l2, base.I32_wrap_i64(aj), eV, aF)
	a = m.M
	b = m.StepsLeft
	T = eW
	goto f
aq:
	b7 = *(*int64)(unsafe.Add(a, uint32(bJ+40)))
	if base.B2i32(b7&16 == 0) == 0 {
		goto ar
	}
	if b7&128 == 0 {
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	eR = Fn6293(m, l0, l2, base.I32_wrap_i64(aj), eQ, aF)
	a = m.M
	b = m.StepsLeft
	T = eR
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	m.StepsLeft = b - 1
	fe = Fn10873(m, 8532912, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = fe
	base.Wasm_trap_unreachable()
	for {
	}
B:
	fc = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	fd = Fn6190(m, l0, l2, base.I32_wrap_i64(ak), fc, aH)
	a = m.M
	b = m.StepsLeft
	W = fd
	goto d
ao:
	b8 = *(*int64)(unsafe.Add(a, uint32(bP+40)))
	if base.B2i32(b8&16 == 0) == 0 {
		goto ap
	}
	if b8&128 == 0 {
		goto B
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	e8 = Fn6296(m, l0, l2, base.I32_wrap_i64(ak), e7, aH)
	a = m.M
	b = m.StepsLeft
	W = e8
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	m.StepsLeft = b - 1
	fv = Fn10873(m, 8532912, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = fv
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ft = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	fu = Fn6168(m, l0, l2, base.I32_wrap_i64(al), ft, aJ)
	a = m.M
	b = m.StepsLeft
	Z = fu
	goto b
am:
	b9 = *(*int64)(unsafe.Add(a, uint32(bV+40)))
	if base.B2i32(b9&16 == 0) == 0 {
		goto an
	}
	if b9&128 == 0 {
		goto z
	}
	fo = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	fp = Fn6266(m, l0, l2, base.I32_wrap_i64(al), fo, aJ)
	a = m.M
	b = m.StepsLeft
	Z = fp
	goto b
}
func Fn6381(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, i, y, d, e, z, j, F, k, c, G, A, H int32
	var I, l, n, J, K, L, N, O, P, Q, R, f, o, S, T, p int32
	var B, q, g, C, r, U, s, V, W, X, Y, Z, aa, ab, ac, h int32
	var t, D, E int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 268435199 < uint32(u) {
		goto e
	}
	v = 2
	w = u << (uint(v) % 32)
	x = (0 - base.I32_clz(w+1023)) & 31
	if uint32(x) < uint32(v) {
		goto e
	}
	i = int32(1) << (uint(x) % 32)
	y = int32(uint32(i) >> 2)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != l0+16 {
		goto l
	}
	e = i & -4
	m.StepsLeft = b - 1
	z = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		p = w
		B = d
		q = z
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j&1 != 0 {
		goto m
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+73)) = uint8(F)
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return E
h:
	E = 1
	goto g
l:
	g = i & -4
	m.StepsLeft = b - 1
	C = Fn1064(m, d, g)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		D = C
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r&1 == 0 {
		goto n
	}
	s = r & -2
	V = *(*int32)(unsafe.Add(a, uint32(s)+112))
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+968))
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3511(m, V+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if p != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto h
m:
	l = 0
	n = j & -2
	J = *(*int32)(unsafe.Add(a, uint32(n)+112))
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+112))
	O = *(*int32)(unsafe.Add(a, uint32(N)+968))
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, J+832)
	a = m.M
	b = m.StepsLeft
	switch l {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k&1 == 0 {
		I = 1
		*(*uint8)(unsafe.Add(a, uint32(k)+74)) = uint8(I)
		m.StepsLeft = b
		return 0
	}
	c = k & -2
	if c != 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return 0
w:
	G = *(*int32)(unsafe.Add(a, uint32(c)+160))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = G + A
	m.StepsLeft = b - 1
	Fn1069(m, c, 129, 0)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = H - A
	goto x
y:
	if o == 0 {
		E = l
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = S << 2
	B = T
	q = o
	goto f
j:
	goto y
b:
	o = 0
	goto j
c:
	if f != 0 {
		o = f
		goto j
	}
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, n)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	m.StepsLeft = b - 1
	R = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	f = R
	goto c
v:
	m.StepsLeft = b - 1
	Q = Fn1064(m, l, e)
	a = m.M
	b = m.StepsLeft
	f = Q
	goto c
u:
	m.StepsLeft = b - 1
	P = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	f = P
	goto c
r:
	base.MemoryCopy(m, q, B, p)
	goto s
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	goto h
n:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+73)) = uint8(U)
	m.StepsLeft = b
	return 0
z:
	if t != 0 {
		D = t
		goto i
	}
	m.StepsLeft = b
	return 0
k:
	goto z
a:
	t = 0
	goto k
d:
	if h != 0 {
		t = h
		goto k
	}
	if s == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, s)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	m.StepsLeft = b - 1
	ac = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	h = ac
	goto d
q:
	m.StepsLeft = b - 1
	ab = Fn1064(m, d, g)
	a = m.M
	b = m.StepsLeft
	h = ab
	goto d
p:
	m.StepsLeft = b - 1
	aa = Fn1063(m, g, 1)
	a = m.M
	b = m.StepsLeft
	h = aa
	goto d
}
func Fn6438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var p, H, I, d, J, q, K, L, r, s, t, e, u, N, v, c int32
	var f, w, g, h, x, y, i, z, A, B, j, C, k, l, n, O int32
	var D, E, o, P, F, G, Q int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if J&1 != 0 {
		q = 1
		*(*int32)(unsafe.Add(a, uint32(d))) = q
		K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K + q
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L - r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	t = 32 - s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = -2
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = N * -480352335
	if uint32(v) <= uint32(r) {
		c = u
	} else {
		c = v & u
	}
	f = int32(uint32(c) >> (uint(s) % 32))
	w = 2
	g = e + f<<(uint(w)%32)
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(h) < uint32(w) {
		if e != 0 {
			x = int32(1) << (uint(t) % 32)
		} else {
			x = 0
		}
		D = g
		E = h
		o = e + x<<2 + f<<3
	} else {
		y = -1
		i = 1
		z = g
		A = f
		B = h
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = 1
			*(*int32)(unsafe.Add(a, uint32(z))) = B | j
			C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			k = (i + A) & int32(int64(y<<(uint(t)%32))^int64(y))
			l = C + k<<2
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			if uint32(j) < uint32(n) {
				i = i + j
				z = l
				A = k
				B = n
				continue
			}
			break
			break
		}
		O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
		D = l
		E = n
		o = C + int32(1)<<(uint(32-O)%32)<<2 + k<<3
	}
	if E == 1 {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		F = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = P - F
		G = c | F
	} else {
		G = c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = G
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q + 1
	m.StepsLeft = b
	return
}
func Fn6522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, h, n, o, i, y, e, f, z, j, p, A int32
	var B, g, C, D int32
	var q, d, k int64
	var r, s, E, F, l, t float64
	u = m.G0
	c = u - 16
	m.G0 = c
	q = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	w = base.B2i32(q != 0)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(w) | -541165879296
	d = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(d) <= 18446743536838639615 {
		goto c
	}
	if d&-4294967296 == -489626271744 {
		goto d
	}
	m.StepsLeft = b - 1
	B = Fn6521(m, l0, c+8, l2, l3)
	a = m.M
	b = m.StepsLeft
	g = B
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	m.G0 = c + 16
	m.StepsLeft = b
	return g
c:
	if uint64(d) < 18446743528248705024 {
		goto e
	}
	r = base.F64_convert_i32_s(base.I32_wrap_i64(d))
f:
	if q != 0 {
		goto g
	}
	s = float64(0)
h:
	x = base.F64_eq(r, s)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(x)
	g = 1
	goto a
e:
	r = base.F64_reinterpret_i64(d)
	goto f
g:
	s = float64(1)
	goto h
d:
	h = base.I32_wrap_i64(d)
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n&16 == 0 {
		goto i
	}
	e = n
	f = h
j:
	if e&2048 != 0 {
		l = base.F64_convert_i32_u(int32(uint32(e) >> 16))
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e&64 != 0 {
		goto k
	}
	j = z
l:
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e&1024 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	F = Fn1803(m, j, p)
	a = m.M
	b = m.StepsLeft
	l = F
b:
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(k) < 18446743528248705024 {
		goto n
	}
	t = base.F64_convert_i32_s(base.I32_wrap_i64(k))
o:
	A = base.F64_eq(l, t)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(A)
	g = 1
	goto a
i:
	o = 0
	m.StepsLeft = b - 1
	i = Fn5955(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if i == o {
		g = o
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	e = y
	f = i
	goto j
k:
	j = f + 8
	goto l
m:
	m.StepsLeft = b - 1
	E = Fn1801(m, j, p)
	a = m.M
	b = m.StepsLeft
	l = E
	goto b
n:
	t = base.F64_reinterpret_i64(k)
	goto o
}
func Fn6588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, e, p, q, f, g, r, s, t, u, v, h, i, w, x int32
	var j, y, z, k, A, c, B, l, C, n, D int32
	_ = D
	o = l2
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	e = l0 + 4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if p&1 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 2
	m.StepsLeft = b - 1
	s = Fn7120(m, e, l1, 0)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	switch t - 1 {
	case 0:
		goto b
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = b
	return l0
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != 8 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 1 {
		goto e
	}
	n = k
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 2
	m.StepsLeft = b - 1
	D = Fn7120(m, e, n, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if g == f {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if v&1 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 1 {
		goto g
	}
	j = h
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = x
	goto h
e:
	if c != 0 {
		goto i
	}
	l = 0
j:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = l
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = C
	goto f
i:
	l = c | 1
	goto j
}
func Fn6601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, q, b, j, r, s, t, u, v, w, x, e, d, k, l, y int32
	var z, A, B, C, n, D, E, F, G, H, I, J, f, g, h int32
	var o, p int64
	i = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch j - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 16
	o = *(*int64)(unsafe.Add(a, uint32(d+k)))
	p = *(*int64)(unsafe.Add(a, uint32(e+k)))
	if (o^p)&4294935319 != 0 {
		h = i
		goto c
	}
	if base.B2i32(o&p&32 == 0) == 0 {
		goto g
	}
h:
	if j != 2 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if D == 1 {
		goto j
	}
	if n != 1 {
		goto d
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f = I & -4
	g = d
b:
	h = base.B2i32(f == g)
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return h
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(v)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w-16)))
	e = x
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r != 1 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+344))
		e = u
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e = t & -4
	goto a
g:
	l = 32
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = *(*int32)(unsafe.Add(a, uint32(d+l)))
	if y != z {
		h = i
		goto c
	}
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(A)+44))
	C = *(*int32)(unsafe.Add(a, uint32(B-16)))
	f = C
	g = d
	goto b
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	f = J
	g = d
	goto b
j:
	switch n {
	case 0, 7:
	case 1:
		goto k
	default:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 44
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	m.StepsLeft = c - 1
	F = Fn4959(m, l0+120, b)
	a = m.M
	c = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = F
	g = G
	goto b
}
func Fn6626(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, s, j, h, f, k, t, l, n, c, d, u, v, o, w int32
	var x, y, p, z, A, B, C, D, E, F, q, G, g, i, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25513096
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto d
	}
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if G != 0 {
		goto b
	}
	g = l0 + 4
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == g {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
b:
	m.StepsLeft = b
	return l0
d:
	r = m.G1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(1) << (uint(32-s) % 32)
	h = e
	f = e + j<<2
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(t) < 2 {
		goto a
	}
	l = f + 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if n != 0 {
		goto g
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto a
	}
	d = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c-8)))
	o = v & -4
j:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if x == 0 {
		goto a
	}
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(y)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if z == 1 {
		goto k
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn3508(m, D, c, F)
	a = m.M
	b = m.StepsLeft
a:
	q = k - 1
	if q != 0 {
		h = h + 4
		f = f + 8
		k = q
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	o = d + 32
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+68))
	C = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if B != C {
		goto a
	}
	goto c
	goto c
}
func Fn6644(m *base.Module, l0 int32) {
	var aa uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, e, x, y, z, A, f, B, ac, C, D, ad, d, k, g int32
	var E, ae, F, G, h, af, H, I, J, K, l, n, o, p, q, ag int32
	var r, i, ah, s, t, ai, L, u, N, aj, ak, al, am, O, an, P int32
	var ao, Q, R, ap, aq, S, ar, as, T, at, au, av, aw, v, ax, ay int32
	var U, az, aA, j, aB, aC, V, W, aD, aE, X, aF, aG, Y, aH, aI int32
	var aJ, aK, w, aL, aM, Z, aN int32
	_, _, _, _, _ = ah, ax, az, aL, aN
	ab = m.G0
	c = ab - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	x = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	y = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	m.StepsLeft = b - 1
	z = Fn1044(m, x)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto d
	}
	ao = m.G1
	Q = 40
	*(*int32)(unsafe.Add(a, uint32(ao+Q))) = z
	R = 8530256
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap+Q)))
	m.StepsLeft = b - 1
	S = Fn927(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, _consts[43]))
	if ar < 0 {
		goto e
	}
	m.StepsLeft = b - 1
	as = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	T = as
f:
	at = *(*int32)(unsafe.Add(a, _consts[44]))
	au = *(*int32)(unsafe.Add(a, _consts[45]))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if av == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aw = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	v = 25925896
	m.StepsLeft = b - 1
	ax = Fn985(m, R, aw, 1, v)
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
g:
	m.StepsLeft = b - 1
	ay = Fn1018(m, S)
	a = m.M
	b = m.StepsLeft
	U = 25925896
	m.StepsLeft = b - 1
	az = Fn985(m, S, ay, 1, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = au
	*(*int32)(unsafe.Add(a, _consts[44])) = at
	if base.B2i32(T == 0) == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aC = m.G1
	V = 40
	*(*int32)(unsafe.Add(a, uint32(aC+V))) = t
	W = 8530192
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD+V)))
	m.StepsLeft = b - 1
	X = Fn927(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, _consts[43]))
	if aF < 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aG = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	Y = aG
l:
	aH = *(*int32)(unsafe.Add(a, _consts[44]))
	aI = *(*int32)(unsafe.Add(a, _consts[45]))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if aJ == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aK = Fn1018(m, W)
	a = m.M
	b = m.StepsLeft
	w = 25925896
	m.StepsLeft = b - 1
	aL = Fn985(m, W, aK, 1, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, w)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	aM = Fn1018(m, X)
	a = m.M
	b = m.StepsLeft
	Z = 25925896
	m.StepsLeft = b - 1
	aN = Fn985(m, X, aM, 1, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = aI
	*(*int32)(unsafe.Add(a, _consts[44])) = aH
	if base.B2i32(Y == 0) == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aA = m.G0
	j = aA - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	m.StepsLeft = b - 1
	aB = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = aB
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = base.I32_ctz(A)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A & base.I32_rotl(int32(-2), f)
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(B) <= uint32(f) {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(ac+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = l0
	D = 1
	m.StepsLeft = b - 1
	ad = Fn11036(m, C+12, D, D)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	E = g & 128
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = g & 15
	if F == k {
		n = k
		o = k
		goto a
	}
	G = m.G1
	h = G + 52
	af = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if af != H&1073741823 {
		s = 63
		goto b
	}
	if g&3 != 1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I - 1
	t = 0
r:
	if t != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != P {
		goto u
	}
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	t = s
	goto r
a:
	p = d + 4
w:
	aa++
	if aa&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(q), base.Ui32(n)))
	if q != ag {
		goto w
	}
	r = 0
	if base.B2i32(F == r)|base.B2i32(E == r) == r {
		goto x
	}
y:
	i = 0
	if base.B2i32(ae == i)&base.B2i32(i <= q) != 0 {
		s = i
		goto b
	}
	ah = base.AtomicNotify(m, p, int32(0), int32(1))
	s = i
	goto b
c:
	if E != 0 {
		goto z
	}
A:
	J = H << 1 & (g << 29) >> 31 & 2147483647
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	if l == G+124 {
		n = J
		o = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l-4))) = K
	n = J
	o = h
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = d + 16
	goto A
x:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = 0
	goto y
s:
	L = 0
	u = L
	N = L
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+u)))
	al = *(*int32)(unsafe.Add(a, _consts[48]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+324))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, ak)
	a = m.M
	b = m.StepsLeft
	O = N + 1
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(O) < uint32(an) {
		u = u + 4
		N = O
		goto B
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto v
e:
	T = 0
	goto f
h:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto i
k:
	Y = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn6659(m *base.Module, l0 int32, l1 int32) int32 {
	var Y uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, u, v, w, x, aa, y, ab, ac, z, ad, A, ae, B, d int32
	var h, e, C, af, D, E, f, ag, F, G, H, I, i, j, k, l int32
	var n, ah, o, g, ai, p, q, aj, J, r, K, ak, al, am, an, L int32
	var ao, N, ap, O, P, aq, ar, Q, as, at, R, au, av, aw, ax, s int32
	var ay, az, S, aA, aB, T, U, aC, aD, V, aE, aF, W, aG, aH, aI int32
	var aJ, t, aK, aL, X, aM int32
	_, _, _, _, _ = ai, ay, aA, aK, aM
	Z = m.G0
	c = Z - 32
	m.G0 = c
	u = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	v = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	m.StepsLeft = b - 1
	w = Fn1044(m, u)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto d
	}
	ap = m.G1
	O = 40
	*(*int32)(unsafe.Add(a, uint32(ap+O))) = w
	P = 8530256
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq+O)))
	m.StepsLeft = b - 1
	Q = Fn927(m, ar)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, _consts[43]))
	if as < 0 {
		goto e
	}
	m.StepsLeft = b - 1
	at = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	R = at
f:
	au = *(*int32)(unsafe.Add(a, _consts[44]))
	av = *(*int32)(unsafe.Add(a, _consts[45]))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aw == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ax = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	s = 25925896
	m.StepsLeft = b - 1
	ay = Fn985(m, P, ax, 1, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, s)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	az = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	S = 25925896
	m.StepsLeft = b - 1
	aA = Fn985(m, Q, az, 1, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = av
	*(*int32)(unsafe.Add(a, _consts[44])) = au
	if base.B2i32(R == 0) == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aB = m.G1
	T = 40
	*(*int32)(unsafe.Add(a, uint32(aB+T))) = q
	U = 8530192
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC+T)))
	m.StepsLeft = b - 1
	V = Fn927(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, _consts[43]))
	if aE < 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aF = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	W = aF
l:
	aG = *(*int32)(unsafe.Add(a, _consts[44]))
	aH = *(*int32)(unsafe.Add(a, _consts[45]))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if aI == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aJ = Fn1018(m, U)
	a = m.M
	b = m.StepsLeft
	t = 25925896
	m.StepsLeft = b - 1
	aK = Fn985(m, U, aJ, 1, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, t)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	aL = Fn1018(m, V)
	a = m.M
	b = m.StepsLeft
	X = 25925896
	m.StepsLeft = b - 1
	aM = Fn985(m, V, aL, 1, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = aH
	*(*int32)(unsafe.Add(a, _consts[44])) = aG
	if base.B2i32(W == 0) == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if x == aa {
		goto p
	}
	z = x
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(ad+z<<2))) = l1
	A = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = ae + A
	m.StepsLeft = b - 1
	Fn6647(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	B = A
r:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	C = e & 128
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = e & 15
	if D == h {
		j = h
		k = h
		goto a
	}
	E = m.G1
	f = E + 52
	ag = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag != F&1073741823 {
		p = 63
		goto b
	}
	if e&3 != 1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G - 1
	q = 0
s:
	if q != 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aj != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != N {
		goto v
	}
w:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
p:
	y = 3
	m.StepsLeft = b - 1
	ab = Fn11080(m, l0+236, 1, 4, 2, y, y, 268435455)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+240))
		z = ac
		goto q
	}
	B = 0
	goto r
b:
	q = p
	goto s
a:
	l = d + 4
x:
	Y++
	if Y&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(n), base.Ui32(j)))
	if n != ah {
		goto x
	}
	o = 0
	if base.B2i32(D == o)|base.B2i32(C == o) == o {
		goto y
	}
z:
	g = 0
	if base.B2i32(af == g)&base.B2i32(g <= n) != 0 {
		p = g
		goto b
	}
	ai = base.AtomicNotify(m, l, int32(0), int32(1))
	p = g
	goto b
c:
	if C != 0 {
		goto A
	}
B:
	H = F << 1 & (e << 29) >> 31 & 2147483647
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	if i == E+124 {
		j = H
		k = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i-4))) = I
	j = H
	k = f
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = d + 16
	goto B
y:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 0
	goto z
t:
	J = 0
	r = J
	K = J
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak+r)))
	am = *(*int32)(unsafe.Add(a, _consts[48]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+324))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	L = K + 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(L) < uint32(ao) {
		r = r + 4
		K = L
		goto C
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto w
e:
	R = 0
	goto f
h:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto i
k:
	W = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn6660(m *base.Module, l0 int32, l1 int32) {
	var T uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, U, d, c, g, w, V, x, y, h, W, z, A, B, C, k int32
	var l, n, o, p, X, q, i, Y, r, s, Z, t, D, aa, ab, ac int32
	var ad, E, ae, af, ag, ah, F, e, G, ai, aj, j, ak, al, am, an int32
	var ao, ap, H, aq, ar, I, J, as, at, K, au, av, L, aw, ax, ay int32
	var az, u, aA, aB, N, aC, aD, O, P, aE, aF, Q, aG, aH, R, aI int32
	var aJ, aK, aL, v, aM, aN, S, aO int32
	_, _, _, _, _, _ = Y, am, aA, aC, aM, aO
	f = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	w = g & 128
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = g & 15
	if x == f {
		l = f
		n = f
		goto a
	}
	y = m.G1
	h = y + 52
	W = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W != z&1073741823 {
		r = 63
		goto b
	}
	if g&3 != 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A - 1
	s = 0
e:
	if s == 0 {
		goto f
	}
	ar = m.G1
	I = 40
	*(*int32)(unsafe.Add(a, uint32(ar+I))) = s
	J = 8530192
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as+I)))
	m.StepsLeft = b - 1
	K = Fn927(m, at)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, _consts[43]))
	if au < 0 {
		goto g
	}
	m.StepsLeft = b - 1
	av = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	L = av
h:
	aw = *(*int32)(unsafe.Add(a, _consts[44]))
	ax = *(*int32)(unsafe.Add(a, _consts[45]))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if ay == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	az = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	aA = Fn985(m, J, az, 1, u)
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
	aB = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	N = 25925896
	m.StepsLeft = b - 1
	aC = Fn985(m, K, aB, 1, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = ax
	*(*int32)(unsafe.Add(a, _consts[44])) = aw
	if base.B2i32(L == 0) == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aD = m.G1
	O = 40
	*(*int32)(unsafe.Add(a, uint32(aD+O))) = F
	P = 8530256
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE+O)))
	m.StepsLeft = b - 1
	Q = Fn927(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, _consts[43]))
	if aG < 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aH = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	R = aH
p:
	aI = *(*int32)(unsafe.Add(a, _consts[44]))
	aJ = *(*int32)(unsafe.Add(a, _consts[45]))
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aK == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aL = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	v = 25925896
	m.StepsLeft = b - 1
	aM = Fn985(m, P, aL, 1, v)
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
q:
	m.StepsLeft = b - 1
	aN = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	S = 25925896
	m.StepsLeft = b - 1
	aO = Fn985(m, Q, aN, 1, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = aJ
	*(*int32)(unsafe.Add(a, _consts[44])) = aI
	if base.B2i32(R == 0) == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = r
	goto e
a:
	o = c + 4
t:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	X = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(p), base.Ui32(l)))
	if p != X {
		goto t
	}
	q = 0
	if base.B2i32(x == q)|base.B2i32(w == q) == q {
		goto u
	}
v:
	i = 0
	if base.B2i32(V == i)&base.B2i32(i <= p) != 0 {
		r = i
		goto b
	}
	Y = base.AtomicNotify(m, o, int32(0), int32(1))
	r = i
	goto b
c:
	if w != 0 {
		goto w
	}
x:
	B = z << 1 & (g << 29) >> 31 & 2147483647
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	if k == y+124 {
		l = B
		n = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k-4))) = C
	l = B
	n = h
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = c + 16
	goto x
u:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = 0
	goto v
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	F = Fn1044(m, ah)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if G == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	ai = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	aj = m.T0[G].(func(*base.Module, int32, int32) int32)(m, ai, d+12)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if j != 0 {
		goto A
	}
B:
	if aj != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+160))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if an != ao+ap {
		goto d
	}
	H = 1
	m.StepsLeft = b - 1
	aq = Fn11036(m, e+168, H, H)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto l
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
y:
	t = 0
	D = f
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+t)))
	ac = *(*int32)(unsafe.Add(a, _consts[48]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+324))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	E = D + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(E) < uint32(ae) {
		t = t + 4
		D = E
		goto C
	}
	goto z
A:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto B
g:
	L = 0
	goto h
j:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto k
o:
	R = 0
	goto p
r:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn6700(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, D, E, F, o, G, p, g, h, j, H, I, J, K, q int32
	var d, e, r, L, s, i, t, N, k, u, O, v, w, x, P, l int32
	var y, Q, z, A, R, S, T, U, V, W, X, B, Y, Z, aa, ab int32
	var n int32
	var C int64
	f = m.G0
	c = f + -64
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = *(*int32)(unsafe.Add(a, uint32(D)+72))
	F = *(*int32)(unsafe.Add(a, uint32(E+56)))
	o = *(*int32)(unsafe.Add(a, uint32(F)+868))
	if o != 0 {
		n = o
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + -60
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c))) = 25358704
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 | 1
	p = f + -36
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	g = 0
	m.StepsLeft = b - 1
	h = Fn6688(m, l0, 8637760, f+-52, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	if h == g {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if C&-4294967296 != -523986010112 {
		goto c
	}
	j = 0
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+38)))
	I = H | 8
	*(*uint8)(unsafe.Add(a, uint32(j)+38)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	q = *(*int32)(unsafe.Add(a, uint32(K+56)))
	*(*int32)(unsafe.Add(a, uint32(q)+868)) = h
	d = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q + 868
	e = d + 128
	r = f + -4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if L != 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+256))
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if t != 0 {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if x != 0 {
		goto g
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if R != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(U) < uint32(V) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 20)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25358724
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p != B {
		goto k
	}
l:
	if h == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+56)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+868))
	n = ab
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return n
c:
	j = base.I32_wrap_i64(C)
	goto d
n:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = N
	u = t << 2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(s-O) <= 1048575 {
		goto a
	}
	v = 4
	w = u - v
	if w != 0 {
		k = k + v
		u = w
		goto o
	}
	goto f
g:
	P = *(*int32)(unsafe.Add(a, uint32(i)+80))
	l = P
	y = x << 2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(s-Q) <= 1048575 {
		goto a
	}
	z = 4
	A = y - z
	if A != 0 {
		l = l + z
		y = A
		goto p
	}
	goto h
i:
	m.StepsLeft = b - 1
	S = Fn1535(m, e, d+156)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto n
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	n = 0
	goto b
}
func Fn6753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, al, c, x, C, e, am, D, k, an, ao, ap, aq, E, ar, as int32
	var at, au, av, aw, F, G, H, I, q, ax, ay, az, aA, r, f, aB int32
	var J, l, aC, aD, aE, aF, K, aG, aH, aI, aJ, aK, aL, L, N, O int32
	var P, s, aM, aN, aO, aP, t, aQ, aR, Q, h, d, y, aS, R, aT int32
	var aU, S, p, aV, aW, T, aX, U, aY, aZ, a0, V, u, j, g, a1 int32
	var a2, a3, W, z, v, X, Y, Z, A, B, a4, aa, a5, a6, a7, ab int32
	var ac, a8, a9, i, ad, w, ba, bb, bc, bd, ae, af, ag, be, bf, bg int32
	var ah, bh, n, bi, ai, aj, ak int32
	_, _ = am, aB
	o = 0
	al = m.G0
	c = al - 128
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25954156
	x = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | C
	if l2 == C {
		goto i
	}
	f = c + 12
	aB = 8628268
	J = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if aC == 1 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aJ-l) <= 3 {
		goto k
	}
	L = l
l:
	N = L + 4
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	if uint32(l) <= uint32(N) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+116))
	switch bi - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
c:
	m.G0 = c + 128
	m.StepsLeft = b
	return n
f:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aQ&16 == 0 {
		goto p
	}
	h = l1
q:
	d = c + 12
	y = c + 16
	aS = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if aS != 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R&1024 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aZ = Fn5134(m, d)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto g
	}
	i = 0
a:
	if i == 0 {
		n = o
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if ad == w {
		goto s
	}
	ae = ad - w
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if be == 1 {
		goto t
	}
	m.StepsLeft = b - 1
	bg = Fn6721(m, ag, af+w<<1, ae)
	a = m.M
	b = m.StepsLeft
	ah = bg
u:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bh
	n = ah
	goto b
i:
	e = c + 12
	am = 8628273
	D = c + 16
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if an == 1 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(au-k) <= 3 {
		goto w
	}
	F = k
x:
	G = F + 4
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	if uint32(k) <= uint32(G) {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if r != 0 {
		goto f
	}
	n = o
	goto b
v:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ao) < uint32(k+4) {
		goto z
	}
	E = k
A:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(E+ar))) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at + 4
	r = 1
	goto d
z:
	m.StepsLeft = b - 1
	ap = Fn1105(m, D, 4)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
		E = aq
		goto A
	}
	r = 0
	goto d
w:
	m.StepsLeft = b - 1
	av = Fn1106(m, D, 4)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
		F = aw
		goto x
	}
	r = 0
	goto d
y:
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H != 0 {
		goto B
	}
	I = 2
C:
	q = k<<1 + I
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(az)
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(aA)
	r = 1
	goto d
B:
	I = H
	goto C
e:
	if t == 0 {
		n = o
		goto b
	}
	goto f
j:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aD) < uint32(l+4) {
		goto D
	}
	K = l
E:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(K+aG))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aI + 4
	t = 1
	goto e
D:
	m.StepsLeft = b - 1
	aE = Fn1105(m, J, 4)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
		K = aF
		goto E
	}
	t = 0
	goto e
k:
	m.StepsLeft = b - 1
	aK = Fn1106(m, J, 4)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
		L = aL
		goto l
	}
	t = 0
	goto e
m:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O != 0 {
		goto F
	}
	P = 2
G:
	s = l<<1 + P
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aM)
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(aP)
	t = 1
	goto e
F:
	P = O
	goto G
p:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Q = Fn5955(m, l1, aR)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		n = o
		goto b
	}
	h = Q
	goto q
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V&64 != 0 {
		goto H
	}
	u = a0
I:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if V&1024 != 0 {
		goto J
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(a5) < uint32(g+j) {
		goto K
	}
	ab = j
L:
	ac = g << 1
	if ac != 0 {
		goto M
	}
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a9 + g
O:
	i = 1
	goto a
r:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aU) < uint32(S+p) {
		goto P
	}
	T = S
Q:
	if p != 0 {
		goto R
	}
S:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aY + p
	i = 1
	goto a
P:
	m.StepsLeft = b - 1
	aV = Fn1105(m, y, p)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
		T = aW
		goto Q
	}
	i = 0
	goto a
R:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R&64 != 0 {
		goto T
	}
	U = aT
U:
	base.MemoryCopy(m, aX+T, U, p)
	goto S
T:
	U = h + 8
	goto U
H:
	u = h + 8
	goto I
V:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(a1-j) < uint32(g) {
		goto W
	}
	W = j
X:
	z = W + g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	if uint32(z) < uint32(j) {
		goto V
	}
	if u != 0 {
		goto Y
	}
	v = 1
Z:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X != 0 {
		goto aa
	}
	Y = 2
ab:
	Z = j<<1 + Y
	if uint32(g) <= 15 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn315(m, v, g, Z, z-j)
	a = m.M
	b = m.StepsLeft
	i = 1
	goto a
W:
	m.StepsLeft = b - 1
	a2 = Fn1106(m, y, g)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		W = a3
		goto X
	}
	i = 0
	goto a
Y:
	v = u
	goto Z
aa:
	Y = X
	goto ab
ac:
	if g == 0 {
		goto ad
	}
	A = Z
	B = v
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(a4)
	aa = B + 1
	if uint32(aa) < uint32(v+g) {
		A = A + 2
		B = aa
		goto ae
	}
	goto O
ad:
	i = 1
	goto a
K:
	m.StepsLeft = b - 1
	a6 = Fn1106(m, y, g)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		ab = a7
		goto L
	}
	i = 0
	goto a
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, a8+ab<<1, u, ac)
	goto N
s:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[34])))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+448))
	n = bd
	goto b
t:
	m.StepsLeft = b - 1
	bf = Fn6720(m, ag, w+af, ae)
	a = m.M
	b = m.StepsLeft
	ah = bf
	goto u
h:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto c
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aj == x {
		goto c
	}
	ak = aj
	goto h
n:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ai != x {
		ak = ai
		goto h
	}
	goto c
	goto c
}
func Fn6799(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, S, u, e, v, w, T, U, V, W, c, x, i, f, y, X int32
	var g, z, A, j, B, k, o, C, D, p, Y, E, F, G, H, q int32
	var l, r, Z, I, J, K, L, N, aa, ab, O, P, ac, ad, ae, af int32
	var Q, ag, s, t, d int32
	var h, R, ah int64
	n = 0
	S = m.G0
	u = 16
	e = S - u
	m.G0 = e
	h = *(*int64)(unsafe.Add(a, uint32(l0+u)))
	if h&7 != 0 {
		d = n
		goto a
	}
	v = base.I32_wrap_i64(h)
	if base.B2i32(v&96 == 0)|v&16 != 0 {
		d = n
		goto a
	}
	if base.B2i32(h&32 == 0) == 0 {
		goto f
	}
	if h&64 == 0 {
		goto g
	}
	if h&8 == 0 {
		goto h
	}
	c = e + 4
	x = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+4))
	R = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	if R&-4294967296 == -489626271744 {
		goto i
	}
	i = 0
j:
	f = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if y != 0 {
		f = y
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+396))
	if X == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+392))
	z = -2
	A = i * -480352335
	if uint32(A) <= 1 {
		goto l
	}
	j = A & z
m:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+384)))
	k = int32(uint32(j) >> (uint(B) % 32))
	o = *(*int32)(unsafe.Add(a, uint32(g+k<<2)))
	if o == 0 {
		goto b
	}
	C = 32 - B
	if g != 0 {
		goto n
	}
	D = 0
o:
	p = g + D<<2
	if j == o&-2 {
		goto p
	}
q:
	E = -1
	F = int32(int64(E<<(uint(C)%32)) ^ int64(E))
	G = F & (k + 1)
	H = *(*int32)(unsafe.Add(a, uint32(g+G<<2)))
	if H == 0 {
		goto b
	}
	q = 2
	l = G
	r = H
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == r&-2 {
		goto s
	}
c:
	I = (q + l) & F
	J = *(*int32)(unsafe.Add(a, uint32(g+I<<2)))
	if J != 0 {
		q = q + 1
		l = I
		r = J
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
t:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ab == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)+376))
	ac = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if uint32(ac) <= uint32(O) {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(P)+88))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+O*36)+1)))
	if ae&128 != 0 {
		d = 0
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	Q = base.B2i32(af&32 == 0)
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	s = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if Q != 0 {
		t = s
		goto d
	}
	if s&16384 != 0 {
		d = 0
		goto a
	}
	t = s
d:
	d = base.B2i32(t&256 == 0)
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
v:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+41)))
	if U&128 == w {
		Q = w
		goto w
	}
	d = n
	goto a
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+40))
	t = W
	goto d
i:
	i = base.I32_wrap_i64(R)
	goto j
l:
	j = z
	goto m
n:
	D = int32(1) << (uint(C) % 32)
	goto o
e:
	if uint32(L) < 2 {
		goto b
	}
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(N)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(N)
	ah = *(*int64)(unsafe.Add(a, uint32(p+K*12)+4))
	*(*int64)(unsafe.Add(a, uint32(c))) = ah
	goto t
p:
	Y = *(*int32)(unsafe.Add(a, uint32(p+k*12)))
	if Y == i {
		K = k
		L = o
		goto e
	}
	goto q
s:
	Z = *(*int32)(unsafe.Add(a, uint32(p+l*12)))
	if Z == i {
		K = l
		L = r
		goto e
	}
	goto c
	goto c
}
func Fn6909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, h, k, e, z, l, n, o, d, A, B, i, p, C int32
	var j, q, r, D, E, F, s, G, f, H, t, I, u, v, w, J int32
	var K, g int32
	_ = H
	x = m.G0
	c = x - 16
	m.G0 = c
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if y == 0 {
		goto b
	}
	h = l2 + 2
	k = 1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = k + 1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if z != 0 {
		h = h + 2
		k = e
		goto c
	}
	l = 0
	if e < l {
		goto d
	}
	n = e
	o = e - 1
e:
	m.StepsLeft = b - 1
	d = Fn1061(m, n<<1)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto f
	}
	i = o << 1
	if i != 0 {
		goto g
	}
h:
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(d+i))) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if C == p {
		goto i
	}
	j = d + 2
	q = 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if D != 0 {
		j = j + 2
		q = r
		goto j
	}
	m.StepsLeft = b - 1
	Fn5932(m, c+12, c+8, r)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	s = Fn5928(m, l0+76)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	m.StepsLeft = b - 1
	H = Fn5928(m, c+12)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	u = base.B2i32(I != f)
	if t == f {
		g = u
		goto a
	}
	v = t
	w = u
m:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	g = w
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
d:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+74)) = uint8(K)
	g = l
	goto a
b:
	n = 1
	o = 0
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+73)) = uint8(B)
	g = 0
	goto a
g:
	base.MemoryCopy(m, d, l2, i)
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	v = d
	w = 1
	goto m
k:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(F)
	goto l
}
func Fn6920(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, e, c, aa, d, x, y, f, z, j, A, k, B, C, D, E int32
	var ab, F, G, H, I, J, l, n, o, K, L, ac, N, O, P, Q int32
	var R, S, p, q, ad, r, s, T, g, U, V, ae, t, af, u, v int32
	var W, h, X, Y, ag, w, ah, ai, aj, i, ak, al int32
	_ = al
	Z = m.G0
	e = Z - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aa == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = -2
	y = l1 * -480352335
	if uint32(y) <= 1 {
		goto d
	}
	f = y & x
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	j = int32(uint32(f) >> (uint(z) % 32))
	A = d + j<<2
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	if k == 0 {
		goto a
	}
	B = 32 - z
	if d != 0 {
		goto f
	}
	C = 0
g:
	D = d + C<<2
	if f == k&-2 {
		goto h
	}
i:
	F = -1
	G = int32(int64(F<<(uint(B)%32)) ^ int64(F))
	H = G & (j + 1)
	I = d + H<<2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		goto a
	}
	l = 2
	n = H
	o = J
	K = I
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == o&-2 {
		goto k
	}
l:
	N = (l + n) & G
	O = d + N<<2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		l = l + 1
		n = N
		o = P
		K = O
		goto j
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	f = x
	goto e
f:
	C = int32(1) << (uint(B) % 32)
	goto g
b:
	if uint32(Q) < 2 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(S) | base.I64_extend_i32_u(R)<<32
	p = e + 8
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if W != 0 {
		goto n
	}
	w = v
o:
	if w == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
c:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah - 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aj != 0 {
		goto p
	}
	i = 0
q:
	if uint32(i) < 5 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(int32(uint32(i)>>2)) < uint32(ak) {
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn6922(m, c, int32(uint32(i)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	E = D + j*20
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if ab == l1 {
		Q = k
		R = A
		S = E
		goto b
	}
	goto i
k:
	L = D + n*20
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if ac == l1 {
		Q = o
		R = K
		S = L
		goto b
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if T != 0 {
		goto r
	}
	t = s
s:
	if t != 4 {
		goto t
	}
u:
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af + 1
	goto c
r:
	g = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if U != 0 {
		goto w
	}
x:
	V = g + 4
	if uint32(V) < uint32(s+T<<2) {
		g = V
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = ae
	goto s
w:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto x
t:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto u
n:
	h = v
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if X != 0 {
		goto z
	}
A:
	Y = h + 4
	if uint32(Y) < uint32(v+W<<2) {
		h = Y
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)+8))
	w = ag
	goto o
z:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto A
p:
	i = int32(1) << (uint(32-ai) % 32)
	goto q
}
func Fn7002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, o, p, g, q, r, h, i, y, s, j, k, t, u, v int32
	var z, e, A, f, B, C, D, E, l, F, G, c int32
	var w, x int64
	d = 2
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o&4 != 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = p - 16
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(l2) < 1001 {
		goto b
	}
	if 268435453 < uint32(l2) {
		c = d
		goto a
	}
	r = int32(uint32(l2) >> 3)
	if uint32(r) <= 1 {
		goto b
	}
	h = r - 1
	if uint32(q) < uint32(h) {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if y&128 != 0 {
		goto f
	}
	if uint32(i) < uint32(h) {
		c = d
		goto a
	}
b:
	if base.B2i32(o&16384 == 0)|q != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+72))
	f = *(*int32)(unsafe.Add(a, uint32(A+56)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B != l0 {
		goto g
	}
	l = e + 1140
d:
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if F != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6407(m, l1, l0)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	G = Fn6989(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	c = G
a:
	m.StepsLeft = b
	return c
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if i == 0 {
		c = d
		goto a
	}
	s = i
	j = p
	k = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int64)(unsafe.Add(a, uint32(j)))
	x = w & -4294967296
	if base.B2i32(base.I32_wrap_i64(w) != 1)&base.B2i32(x == -506806140928) != 0 {
		goto h
	}
	if x != -506806140928 {
		goto j
	}
	u = k
k:
	v = s - 1
	if v != 0 {
		s = v
		j = j + 8
		k = u
		goto i
	}
	c = d
	goto a
j:
	t = k - 1
	if t == 0 {
		goto b
	}
	u = t
	goto k
l:
	l = e + 1148
	goto d
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if C != 0 {
		goto m
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if l0 != E {
		goto c
	}
	l = e + 1156
	goto d
m:
	D = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if l0 == D {
		goto l
	}
	goto e
	goto e
}
func Fn7049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, ab, e, x, y, z, A, B, C, D, ac, ad, f, q, E, F int32
	var ae, d, G, g, h, H, I, J, af, ag, K, r, ah, ai, aj, L int32
	var N, O, P, ak, Q, al, am, an, p, ao, ap, aq, R, S, j, n int32
	var b, T, k, U, ar, as, V, s, t, u, W, at, au, av, aw, ax int32
	var l, X int32
	var i, Y, Z, aa, v int64
	var o float64
	w = 0
	ab = m.G0
	e = ab - 16
	m.G0 = e
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = base.I64_rotl(i&-4294967296+541165879296, int64(31))
	if 6 < uint64(Y) {
		goto g
	}
	switch base.I32_wrap_i64(Y) - 1 {
	case 0:
		l = w
		goto c
	case 1, 2, 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	x = base.I32_wrap_i64(i)
	if 0 <= x-1073741824 {
		goto d
	}
	y = 1
	l = x<<(uint(y)%32) | y
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	X = 1
n:
	m.G0 = e + 16
	m.StepsLeft = c
	return X
d:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	D = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	ac = 25517152
	ad = m.G0
	f = ad - 16
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if E == D {
		goto o
	}
	d = E
p:
	switch d {
	case 0, 9, 10, 11:
		goto q
	case 1:
		goto r
	case 2, 3, 4:
		g = 0
		h = d
		goto a
	case 5, 6, 7:
		goto s
	default:
	case 13, 14, 15:
		goto t
	case 17, 18, 19:
		goto u
	case 21, 22, 23:
		goto v
	case 25, 26, 27:
		G = d
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if 18446743528248705023 < uint64(i) {
		goto d
	}
	o = base.F64_reinterpret_i64(i)
	z = 0
	Z = i & 9223372036854775807
	aa = 9218868437227405312
	if base.B2i32(base.F64_ge(o, float64(-2.147483648e+09)) == z)|(base.B2i32(i == int64(-9223372036854775807-1))|base.B2i32(Z == aa)|base.B2i32(uint64(aa) < uint64(Z)))|(base.B2i32(base.F64_le(o, float64(2.147483647e+09)) == z)|base.F64_ne(o, base.F64_trunc(o))) != 0 {
		goto d
	}
	A = base.I32_trunc_sat_f64_s(o)
	if 0 <= A-1073741824 {
		goto d
	}
	B = 1
	l = A<<(uint(B)%32) | B
	goto c
l:
	l = base.I32_wrap_i64(i)
	goto c
m:
	l = base.I32_wrap_i64(i) | 2
	goto c
w:
	if j == 0 {
		X = w
		goto n
	}
	n = 0
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = v
	if uint64(v) < 18446743571198377984 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if b == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if T != j {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(n) < uint32(k) {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+196))
	V = as + k
	if uint32(V) < uint32(n) {
		goto e
	}
	s = 1
	t = V
y:
	if uint32(n) < uint32(k) {
		goto z
	}
	u = k
A:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = u
	if uint32(s) < uint32(t) {
		goto B
	}
	W = s
C:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = W - u
D:
	l = j
	goto c
a:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	if I == H {
		r = H
		goto i
	}
	J = 0
	af = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if af == J {
		r = J
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if ag&128 != 0 {
		goto E
	}
	K = 1
F:
	r = K
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ai = *(*int32)(unsafe.Add(a, _consts[22]))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = c - 1
	L = Fn5881(m, l0, ac, ah, ai, g, aj)
	a = m.M
	c = m.StepsLeft
	N = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	if L != 0 {
		goto G
	}
	R = O
	S = N
	j = C
H:
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	m.G0 = f + 16
	goto w
s:
	g = 2
	h = d
	goto a
h:
	g = 16
	h = G
	goto a
o:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if 16 < uint32(F) {
		G = 25
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[23]))))
	d = ae
	goto p
v:
	g = 12
	h = d
	goto a
u:
	g = 8
	h = d
	goto a
r:
	g = 7
	h = d
	goto a
t:
	g = 6
	h = d
	goto a
q:
	g = 4
	h = d
	goto a
E:
	K = 2
	goto F
G:
	P = 1
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak != 0 {
		p = P
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	if Q == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if al == 0 {
		goto j
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if am&16 == 0 {
		p = P
		goto f
	}
j:
	if q == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	p = an & 1
f:
	m.StepsLeft = c - 1
	ao = Fn1633(m, l0, (h+r)&255, p, f+12, q)
	a = m.M
	c = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = aq
	S = ap
	j = ao
	goto H
I:
	p = 0
	goto f
J:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto D
e:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if at != 1 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if au != 0 {
		goto b
	}
	if T != 0 {
		goto K
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	aw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(aw) < uint32(ax) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, b, 21)
	a = m.M
	c = m.StepsLeft
	goto b
x:
	U = 1
	if uint32(U) < uint32(k) {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+196))
	s = U
	t = ar + k
	goto y
z:
	u = n
	goto A
B:
	W = t
	goto C
K:
	m.StepsLeft = c - 1
	av = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if av == 0 {
		goto J
	}
	goto k
	goto k
}
func Fn7055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, i, j, k, e, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, f, g, h, z, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == b {
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = i & 255
	if 0 <= i {
		goto d
	}
	e = 0
	if d == j {
		c = e
		goto a
	}
	l = k & 127
	n = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	o = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	p = n & 255
	if 0 <= n {
		goto e
	}
	if d == o {
		c = e
		goto a
	}
	q = p<<7&16256 | l
	r = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	s = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	t = r & 255
	if 0 <= r {
		goto f
	}
	if d == s {
		c = e
		goto a
	}
	u = t<<14&2080768 | q
	v = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	w = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	x = v & 255
	if 0 <= v {
		goto g
	}
	if d == w {
		c = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 5
	if 15 < uint32(y) {
		c = e
		goto a
	}
	z = x<<21&266338304 | y<<28 | u
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	c = 1
a:
	return c
c:
	return 0
b:
	z = int32(int64(g<<(uint(f)%32)) | int64(h))
	goto h
d:
	f = 0
	g = k
	h = 0
	goto b
e:
	f = 7
	g = p
	h = l
	goto b
f:
	f = 14
	g = t
	h = q
	goto b
g:
	f = 21
	g = x
	h = u
	goto b
}
func Fn7172(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var V, h, b, x, i, j, W, p, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, y, e, k, l, f, ah, ai, d, aj, g, z, q, A, n int32
	var B, C, D, E, r, F, G, H, ak, I, J, K, L, N, s, t int32
	var u, O, al, P, Q, R, v, w, S, am, an, T, U, ao, ap, o int32
	var aq int32
	_ = aq
	V = m.G0
	h = V - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	x = 1
	i = b & (b<<(uint(x)%32) ^ -1) & 3
	switch i - x {
	case 0:
		k = b
		l = i
		goto b
	default:
	case 2:
		goto e
	}
	j = b & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W != 0 {
		k = b
		l = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if X == 0 {
		k = b
		l = i
		goto b
	}
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(b)>>6)&16380-192)))))
	if int32(uint32(Y)>>(uint(int32(uint32(b)>>3))%32))&1 != 0 {
		e = b
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if Z == 1 {
		goto f
	}
g:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b&-4096)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[17])))
	m.StepsLeft = c - 1
	Fn3508(m, ae, b&-4, ag)
	a = m.M
	c = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto a
	}
	e = y
c:
	k = e
	l = e & (e<<1 ^ -1) & 3
b:
	switch l - 1 {
	case 0:
		goto a
	default:
	case 2:
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if ah != 1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+228))
	if l0 == ai {
		goto i
	}
	d = f + 200
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = -2
	q = *(*int32)(unsafe.Add(a, uint32(h+12)))
	A = q * -480352335
	if uint32(A) <= 1 {
		goto j
	}
	n = A & z
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	C = int32(uint32(n) >> (uint(B) % 32))
	D = C << 2
	E = g + D
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if r == 0 {
		goto a
	}
	F = 32 - B
	if g != 0 {
		goto l
	}
	G = 0
m:
	H = g + G<<2
	if n == r&-2 {
		goto n
	}
o:
	I = -1
	J = int32(int64(I<<(uint(F)%32)) ^ int64(I))
	K = J & (C + 1)
	L = g + K<<2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto a
	}
	s = 2
	t = N
	u = K
	O = L
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n == t&-2 {
		goto q
	}
r:
	P = (s + u) & J
	Q = g + P<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		s = s + 1
		t = R
		u = P
		O = Q
		goto p
	}
a:
	m.G0 = h + 16
	m.StepsLeft = c
	return l0
e:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if ab != ad {
		e = b
		goto c
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = 0
	goto a
j:
	n = z
	goto k
l:
	G = int32(1) << (uint(F) % 32)
	goto m
d:
	if uint32(v) < 2 {
		goto a
	}
	if v&1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
t:
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = 1
	U = an - T
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap != 0 {
		goto u
	}
	o = 0
v:
	if base.B2i32(uint32(o) < 5)|base.B2i32(uint32(int32(uint32(o)>>2)) < uint32(U)) != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aq = Fn1135(m, d, int32(uint32(o)>>1))
	a = m.M
	c = m.StepsLeft
	goto a
n:
	ak = *(*int32)(unsafe.Add(a, uint32(D+H)))
	if ak == q {
		v = r
		w = E
		goto d
	}
	goto o
q:
	al = *(*int32)(unsafe.Add(a, uint32(H+u<<2)))
	if al == q {
		v = t
		w = O
		goto d
	}
	goto r
s:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = S
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am + S
	goto t
u:
	o = T << (uint(32-ao) % 32)
	goto v
}
func Fn7210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ae, h, C, af, p, ag, e, r, D, E, ah, d, F, i, j int32
	var G, H, I, ai, aj, J, s, ak, al, am, K, L, N, O, an, P int32
	var ao, ap, aq, q, ar, as, at, Q, R, k, S, c, T, au, av, aw int32
	var t, U, V, ax, ay, az, aA, aB, aC, W, aD, aE, f, X, aF, aG int32
	var aH, aI, aJ, u, Y, aK, aL, aM, v, aN, aO, aP, aQ, w, Z, aR int32
	var g, aS, aa, ab, o, aT, x, n, y, aU, aV, ac, ad, aW, aX, aY int32
	var aZ, a0, a1, z, a2, l, A, a3 int32
	_, _ = aE, aN
	B = 0
	ae = m.G0
	h = ae - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	C = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	af = 25520320
	p = h + 12
	ag = m.G0
	e = ag - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if D == C {
		goto k
	}
	d = D
l:
	switch d {
	case 0, 9, 10, 11:
		goto m
	case 1:
		goto n
	case 2, 3, 4:
		i = 0
		j = d
		goto a
	case 5, 6, 7:
		goto o
	default:
	case 13, 14, 15:
		goto p
	case 17, 18, 19:
		goto q
	case 21, 22, 23:
		goto r
	case 25, 26, 27:
		F = d
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a2 = m.G0
	l = a2 - 1056
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8579281
	A = l + 32
	m.StepsLeft = b - 1
	Fn3720(m, A, 8452071, l+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	a3 = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn973(m, a3, 8631474, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = A
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if k != 0 {
		goto u
	}
v:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+796))
	if aQ != 0 {
		goto w
	}
e:
	m.G0 = h + 32
	m.StepsLeft = b
	return k
a:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[80]))
	if H == G {
		s = G
		goto f
	}
	I = 0
	ai = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if ai == I {
		s = I
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if aj&128 != 0 {
		goto x
	}
	J = 1
y:
	s = J
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	K = Fn5881(m, l0, af, ak, al, i, am)
	a = m.M
	b = m.StepsLeft
	L = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	if K != 0 {
		goto z
	}
	Q = N
	R = L
	k = B
A:
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	m.G0 = e + 16
	goto t
o:
	i = 2
	j = d
	goto a
d:
	i = 16
	j = F
	goto a
k:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if 16 < uint32(E) {
		F = 25
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[23]))))
	d = ah
	goto l
r:
	i = 12
	j = d
	goto a
q:
	i = 8
	j = d
	goto a
n:
	i = 7
	j = d
	goto a
p:
	i = 6
	j = d
	goto a
m:
	i = 4
	j = d
	goto a
x:
	J = 2
	goto y
z:
	O = 1
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if an != 0 {
		q = O
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[80]))
	if P == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if ao == 0 {
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if ap&16 == 0 {
		q = O
		goto c
	}
g:
	if r == 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	q = aq & 1
c:
	m.StepsLeft = b - 1
	ar = Fn1633(m, l0, (j+s)&255, q, e+12, r)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = at
	R = as
	k = ar
	goto A
B:
	q = 0
	goto c
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = base.I64_extend_i32_u(S) | -498216206336
	c = *(*int32)(unsafe.Add(a, uint32(S&-1048576)))
	if c == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if T != k {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+192))
	switch au {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
C:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ax != 1 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if ay != 0 {
		goto b
	}
	if T != 0 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = k
	aA = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aA) < uint32(aB) {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if aC == 0 {
		goto H
	}
I:
	f = *(*int32)(unsafe.Add(a, uint32(c)+256))
	X = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+968))
	if aG == 3 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if aH != 99 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = aJ - 1
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(Y) <= uint32(u) {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+u<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(f))) = aL - -1048576
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	v = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	aN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(v)+1260)), base.Ui32(int32(1))))
	aO = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+1276)), uint32(aO))
	m.StepsLeft = b - 1
	Fn7353(m, v)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(k+32))) = base.I64_extend_i32_u(l2) | -515396075520
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	U = 1
	if uint32(t) <= uint32(U) {
		goto K
	}
	V = t
L:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = V
	goto b
D:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+196))
	t = aw
	goto h
E:
	av = *(*int32)(unsafe.Add(a, uint32(c)+196))
	t = av + 1
	goto h
K:
	V = U
	goto L
F:
	m.StepsLeft = b - 1
	az = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto s
	}
	goto G
H:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(W)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+252))
	aE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aD)+2284)), base.Ui32(W)))
	goto I
J:
	m.StepsLeft = b - 1
	Fn10874(m, u, Y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	w = h + 28
	Z = 0
	aR = m.G0
	g = aR - 16
	m.G0 = g
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+248))
	*(*int32)(unsafe.Add(a, uint32(aa)+248)) = Z
	if ab == Z {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(w)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+1100))
	if 1 < aT {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+160))
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = x + 1
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+84))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1304)))
	if aU != 0 {
		z = x
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if aV == 4 {
		z = x
		goto j
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+1304)) = uint8(ac)
	ad = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n + ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ab
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aX, n, g+ad)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+1304)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+160))
	z = a1 - ac
j:
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = z
i:
	m.G0 = g + 16
	goto e
	goto e
}
func Fn7231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, n, Z, aa, ab, ac, v, w, o, ad, k, i, ae, p, j int32
	var af, q, x, y, ag, z, A, ah, ai, aj, f, B, ak, C, D, g int32
	var E, al, am, F, an, ao, G, H, I, J, K, l, L, ap, aq, ar int32
	var as, at, N, au, d, av, O, P, aw, ax, Q, r, R, ay, S, az int32
	var aA, aB, aC, e, T, U, s int32
	var t, h, V, W, X, u int64
	_ = ak
	Y = m.G0
	c = Y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto d
	}
	n = base.I32_wrap_i64(t)
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 25520344 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if as&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	at = Fn5044(m, l0, 3854, 3855, c+4)
	a = m.M
	b = m.StepsLeft
	s = at
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return s
d:
	N = c + 4
	au = m.G0
	d = au - 32
	m.G0 = d
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	O = av - 16
	X = *(*int64)(unsafe.Add(a, uint32(O)))
	if X&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, O, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	s = 0
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 52
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	w = *(*int32)(unsafe.Add(a, uint32(n+v)))
	o = *(*int32)(unsafe.Add(a, uint32(w)+96))
	h = base.I64_extend_i32_u(o)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(w)+80)))
	switch ad {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599583
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	s = L
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = W
	L = 1
	goto f
l:
	if o < 0 {
		goto n
	}
	V = h | -541165879296
o:
	W = V
	goto g
p:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	L = k
	goto f
m:
	k = 0
	if h == 0 {
		goto q
	}
	ak = base.B2i32(uint64(h) < 4294967296)
	if uint64(h) < 4294967296 {
		goto r
	}
	C = 2
s:
	D = 0
	m.StepsLeft = b - 1
	g = Fn5350(m, l0, C, D, k)
	a = m.M
	b = m.StepsLeft
	if g == D {
		K = k
		goto t
	}
	E = g + 8
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(am) < 3 {
		goto u
	}
	F = al
v:
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(h)
	if uint64(h) < 4294967296 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(ao) < 3 {
		goto x
	}
	G = an
y:
	H = G
	I = base.I32_wrap_i64(int64(uint64(h) >> 32))
	J = g
z:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I
	K = J
t:
	l = K
h:
	if l == 0 {
		goto p
	}
	W = base.I64_extend_i32_u(l) | -493921239040
	goto g
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1313)))
	if uint32(k) < uint32(ae) {
		goto A
	}
	m.StepsLeft = b - 1
	aj = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	f = aj
c:
	if f == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	B = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(B))
	H = f
	I = B
	J = f
	goto z
A:
	p = i + 1424
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	x = q + 24
	if !(uint32(x) <= uint32(af)) {
		m.StepsLeft = b - 1
		ai = Fn3395(m, l0, 1, 42, 16, p)
		a = m.M
		b = m.StepsLeft
		f = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	y = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = p | y
	ag = *(*int32)(unsafe.Add(a, uint32(i)+1440))
	z = ag + y
	*(*int32)(unsafe.Add(a, uint32(i)+1440)) = z
	A = q + 8
	if z != 200 {
		f = A
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+1432)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = p
	f = A
	goto c
B:
	l = 0
	goto h
r:
	C = 1
	goto s
u:
	F = E
	goto v
w:
	l = g
	goto h
x:
	G = E
	goto y
n:
	V = base.I64_reinterpret_f64(base.F64_convert_i32_u(o))
	goto o
C:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	R = Fn5683(m, l0, P, d+28)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto D
	}
E:
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = U
	if T == U {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	P = base.I32_wrap_i64(X)
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)))
	if base.B2i32(Q == 25515568)|base.B2i32(Q == 25515592) != 0 {
		goto C
	}
	goto k
D:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	u = *(*int64)(unsafe.Add(a, uint32(ay-8)))
	if 18446743528248705024 <= uint64(u) {
		goto F
	}
	S = 0
G:
	switch S {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto E
J:
	e = 8477382
	goto a
K:
	e = 8534366
	goto a
L:
	az = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	e = aC
	goto a
M:
	e = 8411591
	goto a
O:
	e = 8479425
	goto a
N:
	e = 8493787
	goto a
H:
	e = 8480040
	goto a
I:
	e = 8529440
	goto a
F:
	S = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto G
}
func Fn7252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, w, g, h, i, j, k, c, d, l, n, x, y, o, p, q int32
	var r, s, e, f, t, u, z, A int32
	var B, C int64
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = l1 + 16
	if g == h {
		i = l0 + 16
		*(*int32)(unsafe.Add(a, uint32(l0))) = i
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if j == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l1)))
			c = k
			d = i
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				B = *(*int64)(unsafe.Add(a, uint32(c)))
				*(*int64)(unsafe.Add(a, uint32(d))) = B
				l = 8
				n = c + l
				if uint32(n) < uint32(k+j<<3) {
					c = n
					d = d + l
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 68719476736
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = y
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = l2 + 16
	if o == p {
		q = l0 + 160
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		if r == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = s
			f = q
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				C = *(*int64)(unsafe.Add(a, uint32(e)))
				*(*int64)(unsafe.Add(a, uint32(f))) = C
				t = 8
				u = e + t
				if uint32(u) < uint32(s+r<<3) {
					e = u
					f = f + t
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = o
		*(*int32)(unsafe.Add(a, uint32(l2))) = p
		*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 68719476736
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = -1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < 1001 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		if 1001 <= uint32(A) {
			*(*int32)(unsafe.Add(a, _consts[14])) = 8587529
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			m.StepsLeft = b
			return l0
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[14])) = 8588968
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn7352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, x, h, C, p, i, d, e, f, D, E, q, r, j int32
	var k, F, s, l, g, t, u, G, H, v, w, y, I, J, z, K int32
	var n, L, N, o, O, P int32
	_, _, _ = B, I, P
	A = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[82]))))
	if c != 0 {
		goto b
	}
	z = 0
c:
	m.StepsLeft = b
	return z
a:
	P = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+56)), base.Ui32(int32(1))))
	m.StepsLeft = b
	return 0
d:
	N = m.G0
	o = N - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	m.StepsLeft = b - 1
	O = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = O
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = m.G0
	n = K - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	m.StepsLeft = b - 1
	L = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = L
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+56)), base.Ui32(int32(1))))
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+52))))
	h = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if h != 0 {
		goto f
	}
g:
	if l1 != 0 {
		goto h
	}
	goto a
i:
	if l1 != 0 {
		goto j
	}
k:
	I = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+56)), base.Ui32(int32(1))))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	z = J
	goto c
f:
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	p = h
	i = A
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(uint32(p-i)>>1) + i
	if uint32(h) <= uint32(d) {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(C+d<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = base.B2i32(uint32(l0) < uint32(f))
	if D == 0 {
		goto m
	}
n:
	if uint32(l0) < uint32(f) {
		goto o
	}
	q = p
p:
	if uint32(l0) < uint32(f) {
		goto q
	}
	r = d + 1
r:
	if q != r {
		p = q
		i = r
		goto l
	}
	goto g
m:
	E = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l0) < uint32(f+E) {
		goto i
	}
	goto n
o:
	q = d
	goto p
q:
	r = i
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if j != 0 {
		goto s
	}
t:
	y = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto k
s:
	k = l0 - f
	F = *(*int32)(unsafe.Add(a, uint32(e)+72))
	s = j
	l = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(uint32(s-l)>>1) + l
	if uint32(j) <= uint32(g) {
		goto d
	}
	t = F + g*28
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	G = base.B2i32(uint32(k) < uint32(u))
	if G == 0 {
		goto w
	}
x:
	if uint32(k) < uint32(u) {
		goto y
	}
	v = s
z:
	if uint32(k) < uint32(u) {
		goto A
	}
	w = g + 1
B:
	if v != w {
		s = v
		l = w
		goto v
	}
	goto t
w:
	H = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(k) < uint32(H) {
		y = t
		goto u
	}
	goto x
y:
	v = g
	goto z
A:
	w = l
	goto B
}
func Fn7503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, q, k, L, N, O, f, r, P, s, Q, R, S, T, U int32
	var V, d, l, W, t, X, u, v, Y, Z, w, x, aa, ab, i, g int32
	var ac, ad, ae, af, ag, ah, ai, y, z, aj, ak, al, am, an, ao, ap int32
	var A, aq, e, ar, B, C, as, at, D, n, E, au, F, av, aw, ax int32
	var ay, h, G, H, j int32
	var o, I, J, p int64
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(o == -506806140923))
	q = l2 + 8
	if o&-4294967296 != -498216206336 {
		goto d
	}
	k = base.I32_wrap_i64(o)
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25524944 {
		goto d
	}
	f = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if P&48 != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if Q != 25437567 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+672))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if S == U {
		goto k
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if V != 0 {
		i = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		i = d
		goto b
	}
	l = d & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if W != 0 {
		i = d
		goto b
	}
	t = l - -64
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(d)>>6)&16380-256)))))
	u = int32(uint32(d) >> 3)
	if int32(uint32(X)>>(uint(u)%32))&1 != 0 {
		i = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if Y != 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if Z == 1 {
		i = d
		goto b
	}
	w = 1
	x = u&131071 + w
	aa = 0
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(ab)>>(uint(x)%32))&w == aa {
		i = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
b:
	g = i
c:
	if g != 0 {
		goto m
	}
n:
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	m.StepsLeft = b - 1
	ag = Fn7448(m, l0, 50, c+28, q)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	y = 0
	if ag == y {
		j = y
		goto e
	}
d:
	I = *(*int64)(unsafe.Add(a, uint32(q)))
	if I&-4294967296 != -498216206336 {
		goto g
	}
	z = base.I32_wrap_i64(I)
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 25524944 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if ao&48 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ap = Fn5044(m, l0, 4021, 4022, c+8)
	a = m.M
	b = m.StepsLeft
	j = ap
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
i:
	g = f
	goto c
j:
	g = f
	goto c
k:
	g = f
	goto c
l:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	g = d
	goto c
m:
	if f != g {
		f = g
		goto h
	}
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 25524944 {
		goto d
	}
	goto p
g:
	A = c + 8
	aq = m.G0
	e = aq - 32
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ar - 16
	J = *(*int64)(unsafe.Add(a, uint32(B)))
	if J&-4294967296 == -498216206336 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, B, 25355324)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = e + 32
	j = 0
	goto e
q:
	m.StepsLeft = b - 1
	am = Fn7504(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	j = am
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	E = Fn5683(m, l0, C, e+28)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, uint32(e)+28))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	if G == H {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto f
r:
	C = base.I32_wrap_i64(J)
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = *(*int32)(unsafe.Add(a, uint32(at)))
	if base.B2i32(D == 25515568)|base.B2i32(D == 25515592) != 0 {
		goto t
	}
	goto s
u:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	p = *(*int64)(unsafe.Add(a, uint32(au-8)))
	if 18446743528248705024 <= uint64(p) {
		goto w
	}
	F = 0
x:
	switch F {
	case 0, 2:
		h = 8463970
		goto a
	default:
	case 4:
		goto y
	case 6:
		goto z
	case 8:
		goto A
	case 10:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto v
A:
	h = 8477382
	goto a
B:
	h = 8534366
	goto a
C:
	av = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	h = ay
	goto a
D:
	h = 8411591
	goto a
F:
	h = 8479425
	goto a
E:
	h = 8493787
	goto a
y:
	h = 8480040
	goto a
z:
	h = 8529440
	goto a
w:
	F = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto x
}
func Fn7528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, q, k, L, N, O, f, r, P, s, Q, R, S, T, U int32
	var V, d, l, W, t, X, u, v, Y, Z, w, x, aa, ab, i, g int32
	var ac, ad, ae, af, ag, ah, ai, y, z, aj, ak, al, am, an, ao, ap int32
	var A, aq, e, ar, B, C, as, at, D, n, E, au, F, av, aw, ax int32
	var ay, h, G, H, j int32
	var o, I, J, p int64
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(o == -506806140923))
	q = l2 + 8
	if o&-4294967296 != -498216206336 {
		goto d
	}
	k = base.I32_wrap_i64(o)
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25524944 {
		goto d
	}
	f = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if P&48 != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if Q != 25437567 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+672))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if S == U {
		goto k
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if V != 0 {
		i = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		i = d
		goto b
	}
	l = d & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if W != 0 {
		i = d
		goto b
	}
	t = l - -64
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(d)>>6)&16380-256)))))
	u = int32(uint32(d) >> 3)
	if int32(uint32(X)>>(uint(u)%32))&1 != 0 {
		i = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if Y != 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if Z == 1 {
		i = d
		goto b
	}
	w = 1
	x = u&131071 + w
	aa = 0
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(ab)>>(uint(x)%32))&w == aa {
		i = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
b:
	g = i
c:
	if g != 0 {
		goto m
	}
n:
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	m.StepsLeft = b - 1
	ag = Fn7448(m, l0, 50, c+28, q)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	y = 0
	if ag == y {
		j = y
		goto e
	}
d:
	I = *(*int64)(unsafe.Add(a, uint32(q)))
	if I&-4294967296 != -498216206336 {
		goto g
	}
	z = base.I32_wrap_i64(I)
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 25524944 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if ao&48 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ap = Fn5044(m, l0, 4021, 4026, c+8)
	a = m.M
	b = m.StepsLeft
	j = ap
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
i:
	g = f
	goto c
j:
	g = f
	goto c
k:
	g = f
	goto c
l:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	g = d
	goto c
m:
	if f != g {
		f = g
		goto h
	}
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 25524944 {
		goto d
	}
	goto p
g:
	A = c + 8
	aq = m.G0
	e = aq - 32
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ar - 16
	J = *(*int64)(unsafe.Add(a, uint32(B)))
	if J&-4294967296 == -498216206336 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, B, 25355324)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = e + 32
	j = 0
	goto e
q:
	m.StepsLeft = b - 1
	am = Fn10928(m, l0, c+8, 10, 1, 4027, 96)
	a = m.M
	b = m.StepsLeft
	j = am
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	E = Fn5683(m, l0, C, e+28)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, uint32(e)+28))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	if G == H {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto f
r:
	C = base.I32_wrap_i64(J)
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = *(*int32)(unsafe.Add(a, uint32(at)))
	if base.B2i32(D == 25515568)|base.B2i32(D == 25515592) != 0 {
		goto t
	}
	goto s
u:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	p = *(*int64)(unsafe.Add(a, uint32(au-8)))
	if 18446743528248705024 <= uint64(p) {
		goto w
	}
	F = 0
x:
	switch F {
	case 0, 2:
		h = 8463970
		goto a
	default:
	case 4:
		goto y
	case 6:
		goto z
	case 8:
		goto A
	case 10:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto v
A:
	h = 8477382
	goto a
B:
	h = 8534366
	goto a
C:
	av = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	h = ay
	goto a
D:
	h = 8411591
	goto a
F:
	h = 8479425
	goto a
E:
	h = 8493787
	goto a
y:
	h = 8480040
	goto a
z:
	h = 8529440
	goto a
w:
	F = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto x
}
func Fn7599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, q, b, r, s, h, d, t, j, u, i, v, w, k, x, y int32
	var z, l, n, A, B, C, o, D, p, e, E, F, G, H, I, f int32
	var J int32
	g = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	h = -40
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	m.StepsLeft = c - 1
	t = Fn6631(m, l0, d)
	a = m.M
	c = m.StepsLeft
	if t == 0 {
		goto c
	}
d:
	p = h + 4
	if p != 0 {
		h = p
		goto b
	}
	e = 1
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	m.G0 = b + 32
	m.StepsLeft = c
	return e
e:
	I = m.G0
	f = I - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	m.StepsLeft = c - 1
	J = Fn10873(m, 8584077, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = J
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if 97 <= uint32(d) {
		goto e
	}
	j = d << 3
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = u + 72
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(v+56)))
	k = *(*int32)(unsafe.Add(a, uint32(j+w)))
	if k == 0 {
		goto f
	}
	n = k
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	C = *(*int32)(unsafe.Add(a, uint32(B+d<<2)+2144))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n) | -498216206336
	o = 0
	m.StepsLeft = c - 1
	D = Fn6838(m, l0, l1, b+28, b+8, o)
	a = m.M
	c = m.StepsLeft
	if D == o {
		e = g
		goto a
	}
	goto d
f:
	m.StepsLeft = c - 1
	x = Fn6632(m, l0, i, d, 1)
	a = m.M
	c = m.StepsLeft
	if x == 0 {
		e = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(y+56)))
	l = *(*int32)(unsafe.Add(a, uint32(z+j)))
	if l == 0 {
		e = g
		goto a
	}
	n = l
	goto g
}
func Fn7683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, p, b, z, q, A, B, r, s, i, C, D, E, F, t, u int32
	var G, H, I, J, K, L, N, O, P, Q, l, h, d, v, R, S int32
	var n, T, U, V, f, o, W, X int32
	var Y, e, w, j, k int64
	var x, Z, g float64
	y = m.G0
	p = 48
	b = y - p
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	q = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	r = b + 44
	s = b + 24
	i = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	t = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if t != 0 {
		goto d
	}
e:
	m.StepsLeft = c - 1
	G = Fn6978(m, l0, l1, s, r, i)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if G != 0 {
		goto b
	}
	o = 0
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	m.G0 = b + 48
	m.StepsLeft = c
	return o
b:
	l = 0
	h = m.G0
	d = h + -64
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(i)))
	w = e & -4294967296
	if w != -541165879296 {
		goto f
	}
	n = base.I32_wrap_i64(e)
	if base.B2i32(l3 <= n)&base.B2i32(n <= l4) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l5))) = e&4294967295 | 4294967296
h:
	f = 1
a:
	m.G0 = d - -64
	o = f
	goto c
i:
	m.StepsLeft = c - 1
	L = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, s, r, i)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if L != 0 {
		goto b
	}
	o = 0
	goto c
d:
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto i
	}
	goto e
j:
	if uint64(e) <= 18446743536838639615 {
		goto k
	}
	m.StepsLeft = c - 1
	U = Fn1672(m, l0, i, h+-40)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		f = l
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(d)+24))
	g = Z
l:
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807))|base.F64_lt(g, base.F64_convert_i32_s(l3))|base.F64_gt(g, base.F64_convert_i32_s(l4)) != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l5))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(base.F64_floor(g))) | 4294967296
	goto h
f:
	if w != -523986010112 {
		goto j
	}
	v = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if R == 0 {
		f = v
		goto a
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+4)) = uint8(S)
	f = v
	goto a
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	m.StepsLeft = c - 1
	T = Fn1788(m, h+-32, base.F64_convert_i32_s(n), 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	m.StepsLeft = c - 1
	Fn1069(m, l0, 535, h+-48)
	a = m.M
	c = m.StepsLeft
	f = l
	goto a
k:
	if uint64(e) < 18446743528248705024 {
		goto n
	}
	x = base.F64_convert_i32_s(base.I32_wrap_i64(e))
o:
	g = x
	goto l
n:
	x = base.F64_reinterpret_i64(e)
	goto o
m:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
	m.StepsLeft = c - 1
	V = Fn1788(m, h+-32, g, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	m.StepsLeft = c - 1
	Fn1069(m, l0, 535, d)
	a = m.M
	c = m.StepsLeft
	f = l
	goto a
}
func Fn7726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, c, k, D, l, n, o, d, p, e, f, q, r, s, t, E int32
	var F, u, v, w, x, g, h, i, y, G, H, z, A, j int32
	var B, I, J, K, L int64
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = -2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = -1640531527
	n = 5
	o = (D ^ base.I32_rotl((base.I32_rotl(base.I32_wrap_i64(B)*l, n)^base.I32_wrap_i64(int64(uint64(B)>>32)))*l, n)) * -480352335
	if uint32(o) <= 1 {
		goto e
	}
	d = o & k
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = int32(uint32(d) >> (uint(p) % 32))
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2)))
	if f == 0 {
		goto a
	}
	q = 32 - p
	if c != 0 {
		goto g
	}
	r = 0
h:
	s = c + r<<2
	if d == f&-2 {
		goto i
	}
j:
	u = -1
	v = int32(int64(u<<(uint(q)%32)) ^ int64(u))
	w = v & (e + 1)
	x = *(*int32)(unsafe.Add(a, uint32(c+w<<2)))
	if x == 0 {
		goto a
	}
	g = 2
	h = x
	i = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == h&-2 {
		goto l
	}
b:
	z = (g + i) & v
	A = *(*int32)(unsafe.Add(a, uint32(c+z<<2)))
	if A != 0 {
		g = g + 1
		h = A
		i = z
		goto k
	}
a:
	j = 0
c:
	m.StepsLeft = b
	return base.B2i32(1 < uint32(j))
d:
	m.StepsLeft = b
	return 0
e:
	d = k
	goto f
g:
	r = int32(1) << (uint(q) % 32)
	goto h
i:
	t = s + e*10
	I = *(*int64)(unsafe.Add(a, uint32(t)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(t)+8)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1+8))))
	if I^J|base.I64_extend_i32_u(E^F)&65535 == 0 {
		j = f
		goto c
	}
	goto j
l:
	y = s + i*10
	K = *(*int64)(unsafe.Add(a, uint32(y)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(y)+8)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1+8))))
	if K^L|base.I64_extend_i32_u(G^H)&65535 == 0 {
		j = h
		goto c
	}
	goto b
	goto b
}
func Fn7729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, q, k, L, N, O, f, r, P, s, Q, R, S, T, U int32
	var V, d, l, W, t, X, u, v, Y, Z, w, x, aa, ab, i, g int32
	var ac, ad, ae, af, ag, ah, ai, y, z, aj, ak, al, am, an, ao, ap int32
	var A, aq, e, ar, B, C, as, at, D, n, E, au, F, av, aw, ax int32
	var ay, h, G, H, j int32
	var o, I, J, p int64
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(o == -506806140923))
	q = l2 + 8
	if o&-4294967296 != -498216206336 {
		goto d
	}
	k = base.I32_wrap_i64(o)
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25532888 {
		goto d
	}
	f = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if P&48 != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if Q != 25437567 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+672))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if S == U {
		goto k
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if V != 0 {
		i = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		i = d
		goto b
	}
	l = d & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if W != 0 {
		i = d
		goto b
	}
	t = l - -64
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(d)>>6)&16380-256)))))
	u = int32(uint32(d) >> 3)
	if int32(uint32(X)>>(uint(u)%32))&1 != 0 {
		i = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if Y != 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if Z == 1 {
		i = d
		goto b
	}
	w = 1
	x = u&131071 + w
	aa = 0
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(ab)>>(uint(x)%32))&w == aa {
		i = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
b:
	g = i
c:
	if g != 0 {
		goto m
	}
n:
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	m.StepsLeft = b - 1
	ag = Fn7448(m, l0, 55, c+28, q)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	y = 0
	if ag == y {
		j = y
		goto e
	}
d:
	I = *(*int64)(unsafe.Add(a, uint32(q)))
	if I&-4294967296 != -498216206336 {
		goto g
	}
	z = base.I32_wrap_i64(I)
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 25532888 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if ao&48 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ap = Fn5044(m, l0, 4163, 4164, c+8)
	a = m.M
	b = m.StepsLeft
	j = ap
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
i:
	g = f
	goto c
j:
	g = f
	goto c
k:
	g = f
	goto c
l:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	g = d
	goto c
m:
	if f != g {
		f = g
		goto h
	}
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 25532888 {
		goto d
	}
	goto p
g:
	A = c + 8
	aq = m.G0
	e = aq - 32
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ar - 16
	J = *(*int64)(unsafe.Add(a, uint32(B)))
	if J&-4294967296 == -498216206336 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, B, 25355324)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = e + 32
	j = 0
	goto e
q:
	m.StepsLeft = b - 1
	am = Fn7730(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	j = am
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	E = Fn5683(m, l0, C, e+28)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, uint32(e)+28))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	if G == H {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto f
r:
	C = base.I32_wrap_i64(J)
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = *(*int32)(unsafe.Add(a, uint32(at)))
	if base.B2i32(D == 25515568)|base.B2i32(D == 25515592) != 0 {
		goto t
	}
	goto s
u:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	p = *(*int64)(unsafe.Add(a, uint32(au-8)))
	if 18446743528248705024 <= uint64(p) {
		goto w
	}
	F = 0
x:
	switch F {
	case 0, 2:
		h = 8463970
		goto a
	default:
	case 4:
		goto y
	case 6:
		goto z
	case 8:
		goto A
	case 10:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto v
A:
	h = 8477382
	goto a
B:
	h = 8534366
	goto a
C:
	av = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	h = ay
	goto a
D:
	h = 8411591
	goto a
F:
	h = 8479425
	goto a
E:
	h = 8493787
	goto a
y:
	h = 8480040
	goto a
z:
	h = 8529440
	goto a
w:
	F = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto x
}
func Fn7745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, t, n, ac, ad, ae, g, u, af, v, ag, ah, ai, aj, ak int32
	var al, d, o, am, w, an, x, y, ao, ap, z, A, aq, ar, j, h int32
	var as, at, au, av, aw, ax, ay, B, C, az, aA, aB, D, E, aC, e int32
	var aD, F, aE, G, k, H, I, aF, aG, p, J, aH, aI, K, aJ, aK int32
	var aL, aM, aN, L, aO, f, aP, N, O, aQ, aR, P, q, Q, aS, R int32
	var aT, aU, aV, aW, i, S, T, l int32
	var r, U, V, W, aX, X, Y, Z, aa, s int64
	ab = m.G0
	c = ab - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(r == -506806140923))
	t = l2 + 8
	if r&-4294967296 != -498216206336 {
		goto d
	}
	n = base.I32_wrap_i64(r)
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 25532888 {
		goto d
	}
	g = n
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if af&48 != 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ag != 25437567 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+672))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai == ak {
		goto l
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if al != 0 {
		j = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if d == 0 {
		j = d
		goto b
	}
	o = d & -1048576
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am != 0 {
		j = d
		goto b
	}
	w = o - -64
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(d)>>6)&16380-256)))))
	x = int32(uint32(d) >> 3)
	if int32(uint32(an)>>(uint(x)%32))&1 != 0 {
		j = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if ao != 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ap == 1 {
		j = d
		goto b
	}
	z = 1
	A = x&131071 + z
	aq = 0
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(A)>>3)&32764-256)))))
	if int32(uint32(ar)>>(uint(A)%32))&z == aq {
		j = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	j = d
b:
	h = j
c:
	if h != 0 {
		goto n
	}
o:
	if h != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	m.StepsLeft = b - 1
	aw = Fn7448(m, l0, 55, c+28, t)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	B = 0
	if aw == B {
		l = B
		goto e
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(t)))
	if U&-4294967296 != -498216206336 {
		goto g
	}
	C = base.I32_wrap_i64(U)
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 25532888 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if aM&48 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aN = Fn5044(m, l0, 4163, 4168, c+8)
	a = m.M
	b = m.StepsLeft
	l = aN
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return l
j:
	h = g
	goto c
k:
	h = g
	goto c
l:
	h = g
	goto c
m:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	h = d
	goto c
n:
	if g != h {
		g = h
		goto i
	}
	goto o
p:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 25532888 {
		goto d
	}
	goto q
g:
	L = c + 8
	aO = m.G0
	f = aO - 32
	m.G0 = f
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aP - 16
	aa = *(*int64)(unsafe.Add(a, uint32(N)))
	if aa&-4294967296 == -498216206336 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	q = Fn6416(m, l0, 1, N, 25355324)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = f + 32
	l = 0
	goto e
r:
	D = 8
	E = c + D
	aC = m.G0
	e = aC - 32
	m.G0 = e
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(aD-D)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aE
	V = *(*int64)(unsafe.Add(a, uint32(F - -64)))
	if V&-4294967296 == -523986010112 {
		goto h
	}
	W = V & 4294967295
	if W == 0 {
		goto h
	}
	Z = W | -498216206336
u:
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(aI-16))) = Z
	K = 1
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	m.G0 = e + 32
	l = K
	goto e
h:
	k = 0
	H = 1
	I = 8637760
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[34])))
	m.StepsLeft = b - 1
	p = Fn6769(m, l0, 4169, H, k, I, aG+448, I, H, k)
	a = m.M
	b = m.StepsLeft
	if p == k {
		K = k
		goto v
	}
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	X = -498216206336
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aX | X
	J = e + 24
	m.StepsLeft = b - 1
	Fn1206(m, p, 4, J)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Y = base.I64_extend_i32_u(p) | X
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Y
	m.StepsLeft = b - 1
	Fn1121(m, aH, 6, J)
	a = m.M
	b = m.StepsLeft
	Z = Y
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	Q = Fn5683(m, l0, O, f+28)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto x
	}
y:
	S = *(*int32)(unsafe.Add(a, uint32(f)+28))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = T
	if S == T {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto f
s:
	O = base.I32_wrap_i64(aa)
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(P == 25515568)|base.B2i32(P == 25515592) != 0 {
		goto w
	}
	goto t
x:
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	s = *(*int64)(unsafe.Add(a, uint32(aS-8)))
	if 18446743528248705024 <= uint64(s) {
		goto z
	}
	R = 0
A:
	switch R {
	case 0, 2:
		i = 8463970
		goto a
	default:
	case 4:
		goto B
	case 6:
		goto C
	case 8:
		goto D
	case 10:
		goto E
	case 12:
		goto F
	case 13:
		goto G
	case 14:
		goto H
	case 15:
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto y
D:
	i = 8477382
	goto a
E:
	i = 8534366
	goto a
F:
	aT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	i = aW
	goto a
G:
	i = 8411591
	goto a
I:
	i = 8479425
	goto a
H:
	i = 8493787
	goto a
B:
	i = 8480040
	goto a
C:
	i = 8529440
	goto a
z:
	R = base.I32_wrap_i64(int64(uint64(s)>>32)) & 15
	goto A
}
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, g, s, h, t, u, i, e, j, v, w, x, k, y, z int32
	var l, n, o, A, p, d int32
	var q, B, f, C int64
	r = m.G0
	c = r - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if g == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g+40)))
	h = s >> 12
	if h == -524288 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s(h) * 1000000000
	d = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int64)(unsafe.Add(a, uint32(t+32)))
	if q&-4294967296 == -541165879296 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	i = Fn8282(m, l0, l1+16)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	v = base.I32_div_s(u, int32(1000000))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+24))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, j, base.F64_convert_i64_s(base.I64_extend_i32_s(v)+B*1000), e, c+12, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e < k {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = base.I64_extend_i32_s(y+z) * 1000000
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = f
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if n == 0 {
		d = l
		goto a
	}
	o = n + 40
	A = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	C = base.I64_div_s(f, int64(1000000000))
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(A|base.I32_wrap_i64(C)<<12) | -541165879296
	d = l
	goto a
e:
	if k == 7 {
		goto g
	}
	p = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, p, 1)
	a = m.M
	b = m.StepsLeft
	d = p
	goto a
c:
	f = base.I64_extend32_s(q) * 60000000000
	goto f
d:
	d = 0
	goto a
g:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
}
func Fn8322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, x, i, d, Y, n, c, y, b, Z, o, aa, z, A, p, ab int32
	var B, ac, C, ad, D, r, j, E, s, t, F, e, ae, G, H, f int32
	var af, I, ag, J, ah, K, ai, L, aj, N, k, O, u, P, ak, l int32
	var v, g, al, am, h, w, Q, an, R, ao, S, T, U, ap, V, W int32
	var q int32
	X = m.G0
	x = 16
	i = X - x
	m.G0 = i
	d = i + 8
	Y = m.G0
	n = Y - x
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = c + 4
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < uint32(y) {
		goto c
	}
	if uint32(b) <= uint32(c) {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = Z + c
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	z = aa - 48
	if 9 < uint32(z&255) {
		goto c
	}
	A = b - c
	if uint32(A) <= uint32(b) {
		goto k
	}
	p = 0
l:
	if p == 1 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	B = ab - 48
	if 9 < uint32(B&255) {
		goto c
	}
	if p == 2 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	C = (ac - 48) & 255
	if 9 < uint32(C) {
		goto c
	}
	if p == 3 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	D = (ad - 48) & 255
	if 9 < uint32(D) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	r = 10
	*(*int32)(unsafe.Add(a, uint32(d))) = ((B+z*r)&255*r+C)*r + D
d:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if P != 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l + 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(g) < uint32(v) {
		h = l
		goto f
	}
	if uint32(g) <= uint32(l) {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+l))))
	if am != 45 {
		h = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	h = v
f:
	w = 767
	Q = h + 2
	if uint32(g) < uint32(Q) {
		q = w
		goto e
	}
	if uint32(g) <= uint32(h) {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = an + h
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	S = ao - 48
	if 9 < uint32(S&255) {
		q = w
		goto e
	}
	T = g - h
	if uint32(T) <= uint32(g) {
		goto o
	}
	U = 0
p:
	if U == 1 {
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	V = ap - 48
	if 9 < uint32(V&255) {
		q = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	W = V + S*10
	if uint32((W-1)&255) < 12 {
		goto q
	}
	q = 773
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
h:
	m.G0 = i + 16
	return
a:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = c + 1
	if uint32(b) < uint32(j) {
		goto i
	}
	if uint32(b) <= uint32(c) {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(E+c))))
	switch s - 43 {
	case 0:
		t = n + 14
		goto j
	default:
	case 2:
		goto r
	}
	t = n + 16
j:
	if t-(n+14) == 2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	F = c + 7
	if uint32(b) < uint32(F) {
		goto b
	}
	if uint32(b) <= uint32(j) {
		goto a
	}
	e = j + E
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	G = ae - 48
	if 9 < uint32(G&255) {
		goto b
	}
	H = b - j
	if uint32(H) <= uint32(b) {
		goto s
	}
	f = 0
t:
	if f == 1 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	I = af - 48
	if 9 < uint32(I&255) {
		goto b
	}
	if f == 2 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	J = (ag - 48) & 255
	if 9 < uint32(J) {
		goto b
	}
	if f == 3 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	K = (ah - 48) & 255
	if 9 < uint32(K) {
		goto b
	}
	if f == 4 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	L = (ai - 48) & 255
	if 9 < uint32(L) {
		goto b
	}
	if f == 5 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	N = (aj - 48) & 255
	if 9 < uint32(N) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	k = 10
	O = ((((I+G*k)&255*k+J)*k+K)*k+L)*k + N
	if s != 43 {
		goto u
	}
	u = O
v:
	if u|base.B2i32(s == 43) == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	goto d
k:
	p = A
	goto l
i:
	*(*int64)(unsafe.Add(a, uint32(d))) = 3289944948736
	goto d
r:
	t = n + 15
	goto j
b:
	*(*int64)(unsafe.Add(a, uint32(d))) = 3285649981440
	goto d
s:
	f = H
	goto t
u:
	u = 0 - O
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(d))) = 3281355014144
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	goto h
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W & 255
	goto h
o:
	U = T
	goto p
}
func Fn8367(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, am, b, an, h, ao, ap, c, A, B, q, C, k, r, aq, s int32
	var D, t, E, F, G, H, I, J, K, L, u, ar, as, N, O, at int32
	var au, f, l, P, Q, R, av, aw, v, ax, n, ay, az, aA, S, o int32
	var aB, w, aC, aD int32
	var p, aE, aF, aG, T, aH, U, V, W, x, X, Y, i, y, Z, aa int64
	var ab, z, e, ac, g, ad, ae, af, ag, ah, ai, aj, ak, aI, al, aJ int64
	var aK float64
	j = 0
	p = 0
	am = m.G0
	b = am - 128
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(an-8)))
	aE = int64(*(*int8)(unsafe.Add(a, uint32(h+40))))
	aK = *(*float64)(unsafe.Add(a, uint32(h+16)))
	aF = *(*int64)(unsafe.Add(a, uint32(h+32)))
	aG = *(*int64)(unsafe.Add(a, uint32(h+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	T = base.I64_trunc_sat_f64_s(aK)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	aH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	m.StepsLeft = d - 1
	ap = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	d = m.StepsLeft
	if ap == j {
		w = j
		goto c
	}
	c = b + 8
	A = b + 112
	U = *(*int64)(unsafe.Add(a, uint32(b)+104))
	V = 1000000000
	W = base.I64_div_s(U, V)
	x = U - W*V
	B = base.I32_wrap_i64(x)
	if x < 0 {
		goto f
	}
	q = B
g:
	C = *(*int32)(unsafe.Add(a, uint32(A)+8))
	k = C + q
	if base.B2i32(q < 0) == base.B2i32(k < C) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	m.G0 = b + 128
	m.StepsLeft = d
	return w
i:
	au = m.G0
	f = au - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(l+271820) < 547580 {
		goto a
	}
	if l < 0 {
		goto j
	}
	if l != 275760 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q == 9 {
		goto k
	}
	R = base.B2i32(Q < 10)
l:
	if R != 0 {
		goto a
	}
b:
	S = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 753, S)
	a = m.M
	d = m.StepsLeft
	o = S
d:
	m.G0 = f + 16
	if o == 0 {
		w = j
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aB-16))) = base.I64_extend_i32_u(o) | -498216206336
	w = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = B + 1000000000
	goto g
h:
	X = x>>63 + W
	Y = *(*int64)(unsafe.Add(a, uint32(A)))
	i = Y + X
	r = base.B2i32(X < 0) ^ base.B2i32(i < Y)
	if 1000000000 <= k {
		goto m
	}
	if r != 0 {
		goto e
	}
	ab = i
	s = k
n:
	D = 1000000
	t = base.I32_div_s(s, D)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	E = s - t*D
	F = 1000
	G = base.I32_div_s(E, F)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E - G*F
	z = 1000
	e = base.I64_extend_i32_s(t) + ab*z
	ac = base.I64_div_s(e, z)
	g = 63
	ad = 60
	ae = base.I64_rem_s((e-ac*z)>>(uint(g)%64)+ac, ad)
	H = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(ae>>(uint(g)%64))&H + base.I32_wrap_i64(ae)
	af = 60000
	ag = base.I64_div_s(e, af)
	ah = base.I64_rem_s((e-ag*af)>>(uint(g)%64)+ag, ad)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(ah>>(uint(g)%64))&H + base.I32_wrap_i64(ah)
	ai = 3600000
	aj = base.I64_div_s(e, ai)
	ak = base.I64_rem_s((e-aj*ai)>>(uint(g)%64)+aj, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(ak>>(uint(g)%64))&24 + base.I32_wrap_i64(ak)
	aI = base.I64_div_u_s(e+46387767571200000, int64(86400000))
	I = 3
	J = base.I32_wrap_i64(aI)<<2 | I
	K = 146097
	L = base.I32_div_u_s(J, K)
	al = base.I64_extend_i32_u(J-L*K|I) * 2939745
	u = base.I32_wrap_i64(al)
	ar = base.B2i32(3598247879 < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(c))) = L*100 + base.I32_wrap_i64(int64(uint64(al)>>32)) + ar - 1468000
	as = base.I32_div_u_s(u, int32(11758980))
	N = as*2141 + 132377
	if 3598247879 < uint32(u) {
		goto o
	}
	O = 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(N)>>16) + O
	at = base.I32_div_u_s(N&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 1
	goto i
m:
	y = i + 1
	aq = base.B2i32(y < i)
	if r|aq != 0 {
		goto e
	}
	if y < i {
		goto q
	}
	Z = y
r:
	if r != 0 {
		goto s
	}
	aa = Z
t:
	ab = aa
	s = k - 1000000000
	goto n
q:
	Z = 0
	goto r
s:
	aa = 1
	goto t
o:
	O = -11
	goto p
a:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	ax = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = d - 1
	n = Fn6851(m, l0, 25536320, 8637760, f)
	a = m.M
	d = m.StepsLeft
	if n == v {
		o = v
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = base.I64_extend_i32_u(ay|(az<<8|aA<<12)) | -541165879296
	aJ = *(*int64)(unsafe.Add(a, uint32(b+88)))
	*(*int64)(unsafe.Add(a, uint32(n+24))) = aJ
	o = n
	goto d
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 14 <= aw {
		goto b
	}
	goto a
u:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av <= 18 {
		goto b
	}
	goto a
j:
	if l != -271821 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P == 4 {
		goto u
	}
	R = base.B2i32(3 < P)
	goto l
}
func Fn8371(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, ar, c, as, h, at, au, b, B, C, q, D, l, r, av, s int32
	var E, t, F, G, H, I, J, K, L, N, u, aw, ax, O, P, ay int32
	var az, f, n, v, Q, R, S, aA, aB, aC, aD, aE, aF, T, aG, U int32
	var w, aH, i, aI, aJ, aK, o, aL, x, aM, aN int32
	var p, aO, aP, aQ, V, aR, W, X, Y, y, Z, aa, j, z, ab, ac int64
	var ad, A, e, ae, g, af, ag, ah, ai, aj, ak, al, am, aS, an, aT int64
	var aU, aV, aW, aX, aY, ao, ap, aZ int64
	var a0, aq float64
	k = 0
	p = 0
	ar = m.G0
	c = ar - 128
	m.G0 = c
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(as-8)))
	aO = int64(*(*int8)(unsafe.Add(a, uint32(h+40))))
	a0 = *(*float64)(unsafe.Add(a, uint32(h+16)))
	aP = *(*int64)(unsafe.Add(a, uint32(h+32)))
	aQ = *(*int64)(unsafe.Add(a, uint32(h+24)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(c)+72)) = uint32(aQ)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = h
	*(*uint32)(unsafe.Add(a, uint32(c)+80)) = uint32(aP)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = at
	V = base.I64_trunc_sat_f64_s(a0)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aO&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	aR = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = V
	m.StepsLeft = d - 1
	au = Fn8290(m, l0, c - -64, c+104)
	a = m.M
	d = m.StepsLeft
	if au == k {
		x = k
		goto c
	}
	b = c + 8
	B = c + 112
	W = *(*int64)(unsafe.Add(a, uint32(c)+104))
	X = 1000000000
	Y = base.I64_div_s(W, X)
	y = W - Y*X
	C = base.I32_wrap_i64(y)
	if y < 0 {
		goto f
	}
	q = C
g:
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	l = D + q
	if base.B2i32(q < 0) == base.B2i32(l < D) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	m.G0 = c + 128
	m.StepsLeft = d
	return x
i:
	az = m.G0
	f = az - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(n+271820) < 547580 {
		goto a
	}
	if n < 0 {
		goto j
	}
	if n != 275760 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T == 9 {
		goto k
	}
	if T < 10 {
		goto a
	}
b:
	U = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 755, U)
	a = m.M
	d = m.StepsLeft
	o = U
d:
	m.G0 = f + 16
	if o == 0 {
		x = k
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aL-16))) = base.I64_extend_i32_u(o) | -498216206336
	x = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = C + 1000000000
	goto g
h:
	Z = y>>63 + Y
	aa = *(*int64)(unsafe.Add(a, uint32(B)))
	j = aa + Z
	r = base.B2i32(Z < 0) ^ base.B2i32(j < aa)
	if 1000000000 <= l {
		goto l
	}
	if r != 0 {
		goto e
	}
	ad = j
	s = l
m:
	E = 1000000
	t = base.I32_div_s(s, E)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	F = s - t*E
	G = 1000
	H = base.I32_div_s(F, G)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F - H*G
	A = 1000
	e = base.I64_extend_i32_s(t) + ad*A
	ae = base.I64_div_s(e, A)
	g = 63
	af = 60
	ag = base.I64_rem_s((e-ae*A)>>(uint(g)%64)+ae, af)
	I = 60
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = base.I32_wrap_i64(ag>>(uint(g)%64))&I + base.I32_wrap_i64(ag)
	ah = 60000
	ai = base.I64_div_s(e, ah)
	aj = base.I64_rem_s((e-ai*ah)>>(uint(g)%64)+ai, af)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_wrap_i64(aj>>(uint(g)%64))&I + base.I32_wrap_i64(aj)
	ak = 3600000
	al = base.I64_div_s(e, ak)
	am = base.I64_rem_s((e-al*ak)>>(uint(g)%64)+al, int64(24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(am>>(uint(g)%64))&24 + base.I32_wrap_i64(am)
	aS = base.I64_div_u_s(e+46387767571200000, int64(86400000))
	J = 3
	K = base.I32_wrap_i64(aS)<<2 | J
	L = 146097
	N = base.I32_div_u_s(K, L)
	an = base.I64_extend_i32_u(K-N*L|J) * 2939745
	u = base.I32_wrap_i64(an)
	aw = base.B2i32(3598247879 < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(b))) = N*100 + base.I32_wrap_i64(int64(uint64(an)>>32)) + aw - 1468000
	ax = base.I32_div_u_s(u, int32(11758980))
	O = ax*2141 + 132377
	if 3598247879 < uint32(u) {
		goto n
	}
	P = 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(O)>>16) + P
	ay = base.I32_div_u_s(O&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay + 1
	goto i
l:
	z = j + 1
	av = base.B2i32(z < j)
	if r|av != 0 {
		goto e
	}
	if z < j {
		goto p
	}
	ab = z
q:
	if r != 0 {
		goto r
	}
	ac = ab
s:
	ad = ac
	s = l - 1000000000
	goto m
p:
	ab = 0
	goto q
r:
	ac = 1
	goto s
n:
	P = -11
	goto o
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	aH = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = d - 1
	i = Fn6851(m, l0, 25540488, 8637760, f)
	a = m.M
	d = m.StepsLeft
	if i == w {
		o = w
		goto d
	}
	aT = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	aU = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	aV = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	aW = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = base.I64_extend_i32_u(aI|(aJ<<8|aK<<12)) | -541165879296
	ao = aT | (aX<<36 | aY<<42 | aW<<30 | aV<<20 | aU<<10)
	aq = base.F64_reinterpret_i64(ao)
	if base.F64_ne(aq, aq) != 0 {
		goto t
	}
	ap = ao
u:
	*(*int64)(unsafe.Add(a, uint32(i+24))) = ap
	aZ = *(*int64)(unsafe.Add(a, uint32(c+88)))
	*(*int64)(unsafe.Add(a, uint32(i+32))) = aZ
	o = i
	goto d
j:
	if n != -271821 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(v == 4)&base.B2i32(Q == 19) == 0 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aF != 0 {
		goto a
	}
	goto b
v:
	R = 4
	if v == R {
		goto w
	}
	S = base.B2i32(R < v)
x:
	if S != 0 {
		goto a
	}
	goto b
w:
	S = base.B2i32(19 < Q)
	goto x
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 14 <= aG {
		goto b
	}
	goto a
t:
	ap = 9221120237041090560
	goto u
}
func Fn8407(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var k, aV, aW, aX, D, aY, E, F, G, n, H, I, i, o, J, K int64
	var L, p, f, N, g, O, P, Q, R, S, T, U, V, aZ, W, a0 int64
	var X int64
	var a1, b, a2, j, a3, Y, c, e, Z, q, aa, l, r, a4, s, ab int32
	var t, ac, ad, ae, af, ag, ah, ai, aj, u, a5, a6, ak, al, a7, a8 int32
	var a9, am, ba, d, bb, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, bc, aA, v, aB, bd, aC, aD, aE, w, x, aF, aG, aH, be int32
	var y, aI, aJ, aK, aL, aM, aN, aO, bf, z, bg, aP, A, aQ, bh, aR int32
	var B, aS, C, aT, aU, bi, bj int32
	var bk float64
	k = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(a2-8)))
	aV = int64(*(*int8)(unsafe.Add(a, uint32(j+40))))
	bk = *(*float64)(unsafe.Add(a, uint32(j+16)))
	aW = *(*int64)(unsafe.Add(a, uint32(j+32)))
	aX = *(*int64)(unsafe.Add(a, uint32(j+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aX)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	D = base.I64_trunc_sat_f64_s(bk)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	aY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	m.StepsLeft = h - 1
	Y = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	h = m.StepsLeft
	if Y != 0 {
		goto f
	}
g:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	m.G0 = b + 128
	m.StepsLeft = h
	return Y
f:
	c = b + 8
	e = b + 112
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	F = 1000000000
	G = base.I64_div_s(E, F)
	n = E - G*F
	Z = base.I32_wrap_i64(n)
	if n < 0 {
		goto h
	}
	q = Z
i:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = aa + q
	if base.B2i32(q < 0) == base.B2i32(l < aa) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if a9 != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = base.I32_rem_s(d, int32(100))
	if bb != 0 {
		goto m
	}
	an = 15
n:
	ao = an & d
	if ao != 0 {
		goto o
	}
	ap = 25534708
p:
	aq = 4
	ar = *(*int32)(unsafe.Add(a, uint32(ba<<2+ap-aq)))
	as = d - 1601
	at = 400
	au = base.I32_div_s(as, at)
	av = d * 365
	aw = au + av
	ax = d - 1969
	ay = base.I32_div_s(ax, aq)
	az = d - 1901
	bc = base.I32_div_s(az, int32(-100))
	aA = ay + bc
	v = 31
	aB = (as - au*at) >> (uint(v) % 32)
	bd = base.I32_rem_s(az, int32(100))
	aC = int32(uint32(bd) >> (uint(v) % 32))
	aD = (ax - ay<<2) >> (uint(v) % 32)
	aE = 7
	w = base.I32_rem_s(am+(aw+(ar+aA))+aB+aC+aD-719047, aE)
	if w < 0 {
		goto q
	}
	x = w
r:
	if x != 0 {
		goto s
	}
	aF = 7
t:
	aG = am + ar - aF
	aH = aG + 10
	be = base.I32_div_s(aH, int32(7))
	if uint32(aG+16) <= 12 {
		goto u
	}
	if 6 < uint32(aH-371) {
		goto a
	}
	aS = 7
	C = base.I32_rem_s(aw+aA+aB+aC+aD-719046, aS)
	if C < 0 {
		goto v
	}
	aT = C
w:
	switch aT - 3 {
	case 0:
		goto x
	case 1:
		goto a
	default:
	}
y:
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(e))) = d + aU
b:
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+116)))
	X = a0 | -541165879296
z:
	*(*int64)(unsafe.Add(a, uint32(a8-16))) = X
	goto g
c:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = Z + 1000000000
	goto i
j:
	H = n>>63 + G
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	i = I + H
	r = base.B2i32(H < 0) ^ base.B2i32(i < I)
	if 1000000000 <= l {
		goto A
	}
	if r != 0 {
		goto c
	}
	L = i
	s = l
B:
	ab = 1000000
	t = base.I32_div_s(s, ab)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	ac = s - t*ab
	ad = 1000
	ae = base.I32_div_s(ac, ad)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac - ae*ad
	p = 1000
	f = base.I64_extend_i32_s(t) + L*p
	N = base.I64_div_s(f, p)
	g = 63
	O = 60
	P = base.I64_rem_s((f-N*p)>>(uint(g)%64)+N, O)
	af = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(P>>(uint(g)%64))&af + base.I32_wrap_i64(P)
	Q = 60000
	R = base.I64_div_s(f, Q)
	S = base.I64_rem_s((f-R*Q)>>(uint(g)%64)+R, O)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(S>>(uint(g)%64))&af + base.I32_wrap_i64(S)
	T = 3600000
	U = base.I64_div_s(f, T)
	V = base.I64_rem_s((f-U*T)>>(uint(g)%64)+U, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(V>>(uint(g)%64))&24 + base.I32_wrap_i64(V)
	aZ = base.I64_div_u_s(f+46387767571200000, int64(86400000))
	ag = 3
	ah = base.I32_wrap_i64(aZ)<<2 | ag
	ai = 146097
	aj = base.I32_div_u_s(ah, ai)
	W = base.I64_extend_i32_u(ah-aj*ai|ag) * 2939745
	u = base.I32_wrap_i64(W)
	a5 = base.B2i32(3598247879 < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj*100 + base.I32_wrap_i64(int64(uint64(W)>>32)) + a5 - 1468000
	a6 = base.I32_div_u_s(u, int32(11758980))
	ak = a6*2141 + 132377
	if 3598247879 < uint32(u) {
		goto C
	}
	al = 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(ak)>>16) + al
	a7 = base.I32_div_u_s(ak&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7 + 1
	goto k
A:
	o = i + 1
	a4 = base.B2i32(o < i)
	if r|a4 != 0 {
		goto c
	}
	if o < i {
		goto E
	}
	J = o
F:
	if r != 0 {
		goto G
	}
	K = J
H:
	L = K
	s = l - 1000000000
	goto B
E:
	J = 0
	goto F
G:
	K = 1
	goto H
C:
	al = -11
	goto D
l:
	X = -523986010112
	goto z
m:
	an = 3
	goto n
o:
	ap = 25534656
	goto p
q:
	x = w + aE
	goto r
s:
	aF = x
	goto t
u:
	y = d - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	aI = 52
	aJ = d - 1970
	aK = base.I32_div_s(aJ, int32(4))
	aL = d - 1602
	aM = 400
	aN = base.I32_div_s(aL, aM)
	aO = d - 1902
	bf = base.I32_div_s(aO, int32(-100))
	z = 31
	bg = base.I32_rem_s(aO, int32(100))
	aP = 7
	A = base.I32_rem_s(aK+(av+aN+bf)+(aL-aN*aM)>>(uint(z)%32)+int32(uint32(bg)>>(uint(z)%32))+(aJ-aK<<2)>>(uint(z)%32)-719411, aP)
	if A < 0 {
		goto I
	}
	aQ = A
J:
	switch aQ - 3 {
	case 0:
		goto K
	case 1:
		goto d
	default:
		B = aI
	}
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	goto b
d:
	B = 53
	goto e
K:
	bh = base.I32_rem_s(y, int32(100))
	if bh != 0 {
		goto L
	}
	aR = 15
M:
	if aR&y != 0 {
		B = aI
		goto e
	}
	goto d
I:
	aQ = A + aP
	goto J
L:
	aR = 3
	goto M
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto b
x:
	if ao == 0 {
		goto a
	}
	goto y
v:
	aT = C + aS
	goto w
}
func Fn8409(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var k, aV, aW, aX, D, aY, E, F, G, n, H, I, i, o, J, K int64
	var L, p, f, N, g, O, P, Q, R, S, T, U, V, aZ, W, a0 int64
	var X int64
	var a1, b, a2, j, a3, Y, c, e, Z, q, aa, l, r, a4, s, ab int32
	var t, ac, ad, ae, af, ag, ah, ai, aj, u, a5, a6, ak, al, a7, a8 int32
	var a9, am, ba, d, bb, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, bc, aA, v, aB, bd, aC, aD, aE, w, x, aF, aG, aH, be int32
	var y, aI, aJ, aK, aL, aM, aN, aO, bf, z, bg, aP, A, aQ, bh, aR int32
	var B, aS, C, aT, aU, bi, bj int32
	var bk float64
	k = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(a2-8)))
	aV = int64(*(*int8)(unsafe.Add(a, uint32(j+40))))
	bk = *(*float64)(unsafe.Add(a, uint32(j+16)))
	aW = *(*int64)(unsafe.Add(a, uint32(j+32)))
	aX = *(*int64)(unsafe.Add(a, uint32(j+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aX)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	D = base.I64_trunc_sat_f64_s(bk)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	aY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	m.StepsLeft = h - 1
	Y = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	h = m.StepsLeft
	if Y != 0 {
		goto f
	}
g:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	m.G0 = b + 128
	m.StepsLeft = h
	return Y
f:
	c = b + 8
	e = b + 112
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	F = 1000000000
	G = base.I64_div_s(E, F)
	n = E - G*F
	Z = base.I32_wrap_i64(n)
	if n < 0 {
		goto h
	}
	q = Z
i:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = aa + q
	if base.B2i32(q < 0) == base.B2i32(l < aa) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if a9 != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = base.I32_rem_s(d, int32(100))
	if bb != 0 {
		goto m
	}
	an = 15
n:
	ao = an & d
	if ao != 0 {
		goto o
	}
	ap = 25534708
p:
	aq = 4
	ar = *(*int32)(unsafe.Add(a, uint32(ba<<2+ap-aq)))
	as = d - 1601
	at = 400
	au = base.I32_div_s(as, at)
	av = d * 365
	aw = au + av
	ax = d - 1969
	ay = base.I32_div_s(ax, aq)
	az = d - 1901
	bc = base.I32_div_s(az, int32(-100))
	aA = ay + bc
	v = 31
	aB = (as - au*at) >> (uint(v) % 32)
	bd = base.I32_rem_s(az, int32(100))
	aC = int32(uint32(bd) >> (uint(v) % 32))
	aD = (ax - ay<<2) >> (uint(v) % 32)
	aE = 7
	w = base.I32_rem_s(am+(aw+(ar+aA))+aB+aC+aD-719047, aE)
	if w < 0 {
		goto q
	}
	x = w
r:
	if x != 0 {
		goto s
	}
	aF = 7
t:
	aG = am + ar - aF
	aH = aG + 10
	be = base.I32_div_s(aH, int32(7))
	if uint32(aG+16) <= 12 {
		goto u
	}
	if 6 < uint32(aH-371) {
		goto a
	}
	aS = 7
	C = base.I32_rem_s(aw+aA+aB+aC+aD-719046, aS)
	if C < 0 {
		goto v
	}
	aT = C
w:
	switch aT - 3 {
	case 0:
		goto x
	case 1:
		goto a
	default:
	}
y:
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(e))) = d + aU
b:
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+112)))
	X = a0 | -541165879296
z:
	*(*int64)(unsafe.Add(a, uint32(a8-16))) = X
	goto g
c:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = Z + 1000000000
	goto i
j:
	H = n>>63 + G
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	i = I + H
	r = base.B2i32(H < 0) ^ base.B2i32(i < I)
	if 1000000000 <= l {
		goto A
	}
	if r != 0 {
		goto c
	}
	L = i
	s = l
B:
	ab = 1000000
	t = base.I32_div_s(s, ab)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	ac = s - t*ab
	ad = 1000
	ae = base.I32_div_s(ac, ad)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac - ae*ad
	p = 1000
	f = base.I64_extend_i32_s(t) + L*p
	N = base.I64_div_s(f, p)
	g = 63
	O = 60
	P = base.I64_rem_s((f-N*p)>>(uint(g)%64)+N, O)
	af = 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(P>>(uint(g)%64))&af + base.I32_wrap_i64(P)
	Q = 60000
	R = base.I64_div_s(f, Q)
	S = base.I64_rem_s((f-R*Q)>>(uint(g)%64)+R, O)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(S>>(uint(g)%64))&af + base.I32_wrap_i64(S)
	T = 3600000
	U = base.I64_div_s(f, T)
	V = base.I64_rem_s((f-U*T)>>(uint(g)%64)+U, int64(24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(V>>(uint(g)%64))&24 + base.I32_wrap_i64(V)
	aZ = base.I64_div_u_s(f+46387767571200000, int64(86400000))
	ag = 3
	ah = base.I32_wrap_i64(aZ)<<2 | ag
	ai = 146097
	aj = base.I32_div_u_s(ah, ai)
	W = base.I64_extend_i32_u(ah-aj*ai|ag) * 2939745
	u = base.I32_wrap_i64(W)
	a5 = base.B2i32(3598247879 < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj*100 + base.I32_wrap_i64(int64(uint64(W)>>32)) + a5 - 1468000
	a6 = base.I32_div_u_s(u, int32(11758980))
	ak = a6*2141 + 132377
	if 3598247879 < uint32(u) {
		goto C
	}
	al = 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(ak)>>16) + al
	a7 = base.I32_div_u_s(ak&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7 + 1
	goto k
A:
	o = i + 1
	a4 = base.B2i32(o < i)
	if r|a4 != 0 {
		goto c
	}
	if o < i {
		goto E
	}
	J = o
F:
	if r != 0 {
		goto G
	}
	K = J
H:
	L = K
	s = l - 1000000000
	goto B
E:
	J = 0
	goto F
G:
	K = 1
	goto H
C:
	al = -11
	goto D
l:
	X = -523986010112
	goto z
m:
	an = 3
	goto n
o:
	ap = 25534656
	goto p
q:
	x = w + aE
	goto r
s:
	aF = x
	goto t
u:
	y = d - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	aI = 52
	aJ = d - 1970
	aK = base.I32_div_s(aJ, int32(4))
	aL = d - 1602
	aM = 400
	aN = base.I32_div_s(aL, aM)
	aO = d - 1902
	bf = base.I32_div_s(aO, int32(-100))
	z = 31
	bg = base.I32_rem_s(aO, int32(100))
	aP = 7
	A = base.I32_rem_s(aK+(av+aN+bf)+(aL-aN*aM)>>(uint(z)%32)+int32(uint32(bg)>>(uint(z)%32))+(aJ-aK<<2)>>(uint(z)%32)-719411, aP)
	if A < 0 {
		goto I
	}
	aQ = A
J:
	switch aQ - 3 {
	case 0:
		goto K
	case 1:
		goto d
	default:
		B = aI
	}
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	goto b
d:
	B = 53
	goto e
K:
	bh = base.I32_rem_s(y, int32(100))
	if bh != 0 {
		goto L
	}
	aR = 15
M:
	if aR&y != 0 {
		B = aI
		goto e
	}
	goto d
I:
	aQ = A + aP
	goto J
L:
	aR = 3
	goto M
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto b
x:
	if ao == 0 {
		goto a
	}
	goto y
v:
	aT = C + aS
	goto w
}
func Fn8440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, ao, P, Q, ap, c, w, q, R, aq, S, ar, as, x, d int32
	var y, g, at, T, U, au, h, z, r, V, av, W, aw, ax, A, ay int32
	var az, aA, aB, aC, X, Y, aD, aE, aF, aG, Z, aH, aI, n, t, B int32
	var i, aJ, aa, ab, aK, j, C, s, ac, aL, ad, aM, aN, D, aO, aP int32
	var aQ, E, aR, ae, af, aS, aT, aU, aV, ag, aW, aX, e, aY, ah, l int32
	var ai, aZ, o, F, u, p, G, H, I, a0, a1, aj, ak, J, K, L int32
	var a2, a3, al, am, N, O, a4, a5, a6, an, a7, a8, k int32
	_, _, _ = ay, aB, aO
	v = m.G0
	f = v + -64
	m.G0 = f
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		k = l0
		goto a
	}
	P = 0
	if l1|base.B2i32(l2 == P) != 0 {
		goto o
	}
	Q = P
p:
	if Q == 0 {
		goto q
	}
	if l2 < 0 {
		goto r
	}
	c = l2
s:
	if c <= 0 {
		k = l0
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	R = w + q
	if R == l1 {
		goto t
	}
	if base.B2i32(uint32(l1) < uint32(w))|base.B2i32(uint32(R) <= uint32(l1)) != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < as-q {
		goto e
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v + -47
	d = v + -56
	y = m.G0
	g = y + -64
	m.G0 = g
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x < at {
		goto b
	}
	T = 0
	if l1|base.B2i32(c == T) != 0 {
		goto u
	}
	U = T
v:
	if U == 0 {
		goto w
	}
	if c < 0 {
		goto x
	}
	h = c
y:
	if h <= 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+52))
	V = z + r
	if V == l1 {
		goto z
	}
	if base.B2i32(uint32(l1) < uint32(z))|base.B2i32(uint32(V) <= uint32(l1)) != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h < ax-r {
		goto f
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y + -47
	m.StepsLeft = b - 1
	ay = Fn8440(m, y+-56, l1, h, l3)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.StepsLeft = b - 1
	aB = Fn8440(m, d, az, aA, l3)
	a = m.M
	b = m.StepsLeft
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aC == A {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g - -64
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+60))
	B = m.G0
	i = B + -64
	m.G0 = i
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aJ {
		e = l0
		goto c
	}
	aa = 0
	if n|base.B2i32(t == aa) != 0 {
		goto A
	}
	ab = aa
B:
	if ab == 0 {
		goto C
	}
	if t < 0 {
		goto D
	}
	j = t
E:
	if j <= 0 {
		e = l0
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ac = C + s
	if ac == n {
		goto F
	}
	if base.B2i32(uint32(n) < uint32(C))|base.B2i32(uint32(ac) <= uint32(n)) != 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j < aN-s {
		goto g
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B + -47
	m.StepsLeft = b - 1
	aO = Fn8440(m, B+-56, n, j, l3)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	E = Fn8440(m, l0, aP, aQ, l3)
	a = m.M
	b = m.StepsLeft
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aR == D {
		e = E
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ae == 25542640 {
		e = E
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	e = E
c:
	m.G0 = i - -64
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aY == 0 {
		k = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ah == 25542640 {
		k = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	k = e
a:
	m.G0 = f - -64
	m.StepsLeft = b
	return k
o:
	Q = base.B2i32(-1 <= l2)
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	k = l0
	goto a
r:
	m.StepsLeft = b - 1
	ap = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	c = ap
	goto s
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(aq-q <= c) {
		S = c + q
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = S
		ar = 0
		*(*uint8)(unsafe.Add(a, uint32(S+w))) = uint8(ar)
		k = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	k = l0
	goto a
e:
	l = c + q + 1
	ai = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ai < aZ {
		N = ai
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l <= o {
		N = 1
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	u = F + 1
	p = l + o
	if base.B2i32(p <= l)|base.B2i32(p <= 0) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	G = Fn1061(m, p)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto h
	}
	if F < 0 {
		goto i
	}
	if u < o {
		goto G
	}
	H = o
H:
	if H < p {
		goto I
	}
	I = p
J:
	if I == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, G, a0, I)
i:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a1 == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
j:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	O = ak
k:
	if O == 0 {
		k = l0
		goto a
	}
	if c != 0 {
		goto K
	}
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = a6 + c
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = an
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(a7+an))) = uint8(a8)
	k = l0
	goto a
u:
	U = base.B2i32(-1 <= c)
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
x:
	m.StepsLeft = b - 1
	au = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	h = au
	goto y
z:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(av-r <= h) {
		W = h + r
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = W
		aw = 0
		*(*uint8)(unsafe.Add(a, uint32(W+z))) = uint8(aw)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
f:
	Y = 0
	m.StepsLeft = b - 1
	aD = Fn8438(m, d, h+r+1, Y, l3)
	a = m.M
	b = m.StepsLeft
	if aD == Y {
		goto b
	}
	if h != 0 {
		goto M
	}
N:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Z = aG + h
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Z
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+Z))) = uint8(aI)
	goto b
M:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, aE+aF, l1, h)
	goto N
A:
	ab = base.B2i32(-1 <= t)
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = l0
	goto c
D:
	m.StepsLeft = b - 1
	aK = Fn1018(m, n)
	a = m.M
	b = m.StepsLeft
	j = aK
	goto E
F:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(aL-s <= j) {
		ad = j + s
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ad
		aM = 0
		*(*uint8)(unsafe.Add(a, uint32(ad+C))) = uint8(aM)
		e = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	e = l0
	goto c
g:
	af = 0
	m.StepsLeft = b - 1
	aS = Fn8438(m, l0, j+s+1, af, l3)
	a = m.M
	b = m.StepsLeft
	if aS == af {
		e = l0
		goto c
	}
	if j != 0 {
		goto O
	}
P:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ag = aV + j
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ag
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+ag))) = uint8(aX)
	e = l0
	goto c
O:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, aT+aU, n, j)
	goto P
d:
	O = N
	goto k
h:
	if l <= 0 {
		goto l
	}
	m.StepsLeft = b - 1
	J = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto l
	}
	if F < 0 {
		goto m
	}
	if u < o {
		goto Q
	}
	K = o
R:
	if K < l {
		goto S
	}
	L = l
T:
	if L == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, J, a2, L)
m:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a3 == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
n:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	O = am
	goto k
G:
	H = u
	goto H
I:
	I = H
	goto J
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	N = 0
	goto d
Q:
	K = u
	goto R
S:
	L = K
	goto T
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, a4+a5, l1, c)
	goto L
}
func Fn8490(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, C, D, E, r, s, h, i, t, F, e, j, u, k, v int32
	var G, l, w, H, d, x, I, n, y, o, J, f, p, z, q, A int32
	var K, L, N, O, P, B int32
	var Q int64
	_ = N
	g = m.G0
	c = g + -64
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < C {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch D {
	case 0:
		h = 8637602
		goto b
	case 1:
		goto g
	case 2:
		goto h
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
	return
b:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c))) = g + -55
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c
	m.StepsLeft = b - 1
	Fn8515(m, h, g+-8, l1)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < t {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 0
	H = m.G0
	d = H - 32
	m.G0 = d
	if l == w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	m.StepsLeft = b - 1
	L = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	Q = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	m.StepsLeft = b - 1
	N = Fn8479(m, l0, d+8, w)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = d + 32
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	h = l0 + 19
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if r != 0 {
		goto k
	}
	s = 8637602
l:
	h = s
	goto b
k:
	s = r
	goto l
i:
	if t != 7 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if F != 2 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = 0
	if base.B2i32(j == u)|base.B2i32(j == 25542640) == u {
		goto m
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = 0
	if base.B2i32(k == v)|base.B2i32(k == 25542640) == v {
		goto o
	}
p:
	if e == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
d:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(G)
	goto c
m:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto p
j:
	x = *(*int32)(unsafe.Add(a, _consts[84]))
	if x == 0 {
		goto q
	}
	n = x
r:
	if l0 == n {
		goto f
	}
	y = 4
	o = l0 + y
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if J != 2 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = 0
	if base.B2i32(p == z)|base.B2i32(p == 25542640) == z {
		goto s
	}
t:
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = 0
	if base.B2i32(q == A)|base.B2i32(q == 25542640) == A {
		goto u
	}
v:
	if f == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
e:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(K)
	m.StepsLeft = b - 1
	Fn8478(m, o, n+y)
	a = m.M
	b = m.StepsLeft
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	I = Fn8475(m, d+28)
	a = m.M
	b = m.StepsLeft
	n = I
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn8682(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var r, s, D, E, d, t, u, g, v, F, w, x, y, e, h, i int32
	var j, k, G, H, c, l, I, z, n, J, o, p, A, B, q, C int32
	var f int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 2
	D = base.I32_div_s(r, s)
	if s <= r {
		goto d
	}
e:
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h == e {
		f = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i <= 0 {
		f = e
		goto a
	}
	j = e
	k = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k < i {
		goto g
	}
	c = 0
h:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(l) < 32 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = base.I32_extend16_s(l)
	if z < 0 {
		goto i
	}
	n = z >> 5
j:
	if n == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l&2 != 0 {
		goto l
	}
	o = J
m:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if base.B2i32(n == 1)|base.B2i32(p&64512 != 55296) != 0 {
		q = p
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if A&64512 == 56320 {
		goto n
	}
	B = p
o:
	q = B
c:
	if l1 != q&255 {
		goto b
	}
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return f
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = E
	t = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 255
	v = u & g
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	w = F - 1
	x = w & g
	if uint32(u^w) <= uint32(g) {
		goto q
	}
	if base.B2i32(uint32(l1) <= uint32(x))|base.B2i32(uint32(v) <= uint32(l1)) != 0 {
		f = 1
		goto a
	}
r:
	y = t - 1
	if y != 0 {
		d = d + 8
		t = y
		goto p
	}
	goto e
q:
	if base.B2i32(uint32(l1) < uint32(v))|base.B2i32(uint32(x) < uint32(l1)) != 0 {
		goto r
	}
	m.StepsLeft = b
	return 1
s:
	f = 0
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G+j)))
	c = H
	goto h
b:
	C = k + 1
	if i != C {
		j = j + 4
		k = C
		goto f
	}
	goto s
i:
	n = I
	goto j
k:
	q = 255
	goto c
l:
	o = c + 6
	goto m
n:
	B = A
	goto o
}
func Fn8683(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var r, s, D, E, d, t, u, g, v, F, w, x, y, e, h, i int32
	var j, k, G, H, c, l, I, z, n, J, o, p, A, B, q, C int32
	var f int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = 2
	D = base.I32_div_s(r, s)
	if s <= r {
		goto d
	}
e:
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == e {
		f = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i <= 0 {
		f = e
		goto a
	}
	j = e
	k = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k < i {
		goto g
	}
	c = 0
h:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(l) < 32 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = base.I32_extend16_s(l)
	if z < 0 {
		goto i
	}
	n = z >> 5
j:
	if n == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l&2 != 0 {
		goto l
	}
	o = J
m:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if base.B2i32(n == 1)|base.B2i32(p&64512 != 55296) != 0 {
		q = p
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if A&64512 == 56320 {
		goto n
	}
	B = p
o:
	q = B
c:
	if l1 != q&255 {
		goto b
	}
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return f
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = E
	t = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 255
	v = u & g
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	w = F - 1
	x = w & g
	if uint32(u^w) <= uint32(g) {
		goto q
	}
	if base.B2i32(uint32(l1) <= uint32(x))|base.B2i32(uint32(v) <= uint32(l1)) != 0 {
		f = 1
		goto a
	}
r:
	y = t - 1
	if y != 0 {
		d = d + 8
		t = y
		goto p
	}
	goto e
q:
	if base.B2i32(uint32(l1) < uint32(v))|base.B2i32(uint32(x) < uint32(l1)) != 0 {
		goto r
	}
	m.StepsLeft = b
	return 1
s:
	f = 0
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G+j)))
	c = H
	goto h
b:
	C = k + 1
	if i != C {
		j = j + 4
		k = C
		goto f
	}
	goto s
i:
	n = I
	goto j
k:
	q = 255
	goto c
l:
	o = c + 6
	goto m
n:
	B = A
	goto o
}
func Fn8692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, x, k, l, n, e, o, p, y, z, A, f, c, B, q int32
	var g, r, s, C, t, D, E, h, u, F, v, w, i int32
	j = 1114113
	if j <= l1 {
		goto e
	}
	d = l1
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x < d {
		goto g
	}
	v = 1
h:
	m.StepsLeft = b
	return v
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if base.B2i32(i == l0+52)|base.B2i32(i == 25542640) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	m.StepsLeft = b
	return 1
e:
	d = j
	goto f
g:
	if l1 <= 24 {
		e = d + 25
		goto b
	}
	if uint32(l1) <= 2500 {
		e = d * 5
		goto b
	}
	k = 1114113
	l = d << 1
	if uint32(k) <= uint32(l) {
		goto k
	}
	n = l
l:
	e = n
b:
	o = e << 2
	if o == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	p = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		w = p
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if y|z != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f != 0 {
		goto n
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q <= 0 {
		goto d
	}
	g = 0
	r = q
	s = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(C+g)))
	if t != 0 {
		goto q
	}
	h = r
r:
	u = s + 1
	if u < h {
		g = g + 4
		r = h
		s = u
		goto p
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
c:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(F)
	v = 0
	goto h
k:
	n = k
	goto l
m:
	w = 25542640
	goto a
n:
	if f != 25542640 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto o
s:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto t
q:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = E
	goto r
i:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto j
}
func Fn8806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, e, f, p, q, r, s, b, g, t, h, u, v, w, i int32
	var j, x, k, l, y, z, A, c, B, d int32
	if 55296 <= uint32(l1) {
		goto c
	}
	b = 1
	g = int32(uint32(l1) >> 5)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g<<(uint(b)%32))+uint32(_consts[85]))))
	h = l1 & 31
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<3+h<<(uint(b)%32))+uint32(_consts[85]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[86]))))
	if v&b != 0 {
		d = b
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[87]))))
	c = w<<2 + h
b:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[87]))))
	d = base.B2i32(B&31 == 9)
a:
	return d
d:
	if uint32(l1) < 56320 {
		goto e
	}
	i = 0
f:
	j = int32(uint32(l1)>>4)&268435454 + i
	x = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[85]))))
	k = l1 & 31
	l = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<3+k<<(uint(l)%32))+uint32(_consts[85]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[86]))))
	if z&l != 0 {
		d = 1
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[87]))))
	c = A<<2 + k
	goto b
c:
	if uint32(l1) < 65536 {
		goto d
	}
	if uint32(l1) <= 1114111 {
		goto g
	}
	e = 6052
h:
	f = 1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e<<(uint(f)%32))+uint32(_consts[85]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[86]))))
	if q&f != 0 {
		d = 1
		goto a
	}
	if 1114111 < uint32(l1) {
		c = 4756
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[89]))))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+r<<1)+uint32(_consts[87]))))
	c = l1&31 + s<<2
	goto b
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[88]))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+n<<1)+uint32(_consts[85]))))
	e = l1&31 + o<<2
	goto h
e:
	i = 640
	goto f
}
func Fn8841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var n, s, h, f, i, o, t, u, b, d, p, j, v, q, w, x int32
	var y, z, k, A, e, c, r, l int32
	n = 0
	if l2 != 0 {
		goto c
	}
d:
	l = 0
b:
	m.StepsLeft = g
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		l = n
		goto b
	}
	if l0 != 0 {
		goto e
	}
	r = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f&-268435456 == 1610612736 {
		goto g
	}
	if 268435455 < uint32(f) {
		e = 0
		c = n
		goto a
	}
	if f != 0 {
		goto h
	}
	k = 25856192
i:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	e = A
	c = k + 4
a:
	if l1 != 0 {
		goto j
	}
k:
	if c != 0 {
		l = c
		goto b
	}
	r = 17
	goto f
g:
	i = f & 268435455
	o = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if i < o {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b = u + (i-o)<<1
m:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if d&64512 != 56320 {
		goto n
	}
	if uint32(d) <= 57326 {
		goto o
	}
	if uint32(d) <= 57342 {
		goto p
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	e = x | y<<16
	c = b + 6
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(h)+44))
	b = t + i<<1
	goto m
n:
	if d != 0 {
		goto q
	}
	q = b
r:
	e = (q - b) >> 1
	c = b
	goto a
q:
	p = b
s:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	j = p + 2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if v != 0 {
		p = j
		goto s
	}
	q = j
	goto r
o:
	e = d & 1023
	c = b + 2
	goto a
p:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	e = w | d<<16 + 537985024
	c = b + 4
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(h)+24))
	k = z + f<<2
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto k
}
func Fn8975(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ds, e, dt, du, dv, ah, dw, dx, ai, aj, ak, al, dy, dz, dA, am int32
	var dB, an, dC, b, f, dD, ao, ap, aq, h, ar, as, at, au, i, av int32
	var aw, ax, ay, j, az, aA, aB, aC, k, aD, aE, aF, aG, l, aH, aI int32
	var aJ, aK, n, aL, aM, aN, aO, o, aP, aQ, aR, aS, p, aT, aU, aV int32
	var aW, q, aX, aY, aZ, a0, r, a1, a2, a3, a4, s, a5, a6, a7, a8 int32
	var t, a9, ba, bb, bc, u, bd, be, bf, bg, v, bh, bi, bj, bk, w int32
	var bl, bm, bn, bo, x, bp, bq, br, bs, y, bt, bu, bv, bw, z, bx int32
	var by, bz, bA, A, bB, bC, bD, bE, B, bF, bG, bH, bI, C, bJ, bK int32
	var bL, bM, D, bN, E, dE, bO, bP, bQ, F, bR, bS, bT, dF, dG, dH int32
	var G, dI, dJ, dK, dL, dM, dN, bU, dO, bV, dP, c, g, dQ, bW, bX int32
	var bY, H, bZ, b0, b1, b2, I, b3, b4, b5, b6, J, b7, b8, b9, ca int32
	var K, cb, cc, cd, ce, L, cf, cg, ch, ci, N, cj, ck, cl, cm, O int32
	var cn, co, cp, cq, P, cr, cs, ct, cu, Q, cv, cw, cx, cy, R, cz int32
	var cA, cB, cC, S, cD, cE, cF, cG, T, cH, cI, cJ, cK, U, cL, cM int32
	var cN, cO, V, cP, cQ, cR, cS, W, cT, cU, cV, cW, X, cX, cY, cZ int32
	var c0, Y, c1, c2, c3, c4, Z, c5, c6, c7, c8, aa, c9, da, db, dc int32
	var ab, dd, de, df, dg, ac, dh, di, dj, dk, ad, dl, ae, dR, dm, dn int32
	var do, af, dp, dq, dr, dS, dT, dU, ag, dV, dW, dX int32
	ds = m.G0
	e = ds - 16
	m.G0 = e
	dt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dt {
		goto a
	}
	if 24 <= uint32(l1) {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+88))
	m.StepsLeft = d - 1
	ah = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	d = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+84))
	m.StepsLeft = d - 1
	ai = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	d = m.StepsLeft
	aj = l0 + l1<<2
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ah < al {
		goto d
	}
	if ai <= al {
		goto a
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if dL&8 != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ai
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if bU == 127 {
		goto g
	}
	ag = bU
h:
	dV = ag + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dV)
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+100)) = uint8(ag)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	dX = dW & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(dX)
a:
	m.G0 = e + 16
	m.StepsLeft = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
d:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if dy&8 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if am == 127 {
		goto k
	}
	G = am
l:
	dI = G + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dI)
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+100)) = uint8(G)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	dK = dJ & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(dK)
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+128))
	m.StepsLeft = d - 1
	m.T0[dA].(func(*base.Module, int32, int32))(m, l0, e+8)
	a = m.M
	d = m.StepsLeft
	goto j
k:
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dB)
	an = 24
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	b = base.I32_extend8_s(dC)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	dD = base.B2i32(base.I32_extend8_s(f) <= b)
	ao = 127
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	aq = base.I32_extend8_s(ap)
	if base.I32_extend8_s(f) <= b {
		goto n
	}
	h = f
o:
	ar = base.B2i32(b < aq) & base.B2i32(aq < base.I32_extend8_s(h))
	if ar != 0 {
		goto p
	}
	as = 0 - (dD | base.B2i32(f == ao))
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	au = base.I32_extend8_s(at)
	if ar != 0 {
		goto r
	}
	i = h
s:
	av = base.B2i32(b < au) & base.B2i32(au < base.I32_extend8_s(i))
	if av != 0 {
		goto t
	}
	aw = as
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	ay = base.I32_extend8_s(ax)
	if av != 0 {
		goto v
	}
	j = i
w:
	az = base.B2i32(b < ay) & base.B2i32(ay < base.I32_extend8_s(j))
	if az != 0 {
		goto x
	}
	aA = aw
y:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	aC = base.I32_extend8_s(aB)
	if az != 0 {
		goto z
	}
	k = j
A:
	aD = base.B2i32(b < aC) & base.B2i32(aC < base.I32_extend8_s(k))
	if aD != 0 {
		goto B
	}
	aE = aA
C:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	aG = base.I32_extend8_s(aF)
	if aD != 0 {
		goto D
	}
	l = k
E:
	aH = base.B2i32(b < aG) & base.B2i32(aG < base.I32_extend8_s(l))
	if aH != 0 {
		goto F
	}
	aI = aE
G:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	aK = base.I32_extend8_s(aJ)
	if aH != 0 {
		goto H
	}
	n = l
I:
	aL = base.B2i32(b < aK) & base.B2i32(aK < base.I32_extend8_s(n))
	if aL != 0 {
		goto J
	}
	aM = aI
K:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	aO = base.I32_extend8_s(aN)
	if aL != 0 {
		goto L
	}
	o = n
M:
	aP = base.B2i32(b < aO) & base.B2i32(aO < base.I32_extend8_s(o))
	if aP != 0 {
		goto N
	}
	aQ = aM
O:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	aS = base.I32_extend8_s(aR)
	if aP != 0 {
		goto P
	}
	p = o
Q:
	aT = base.B2i32(b < aS) & base.B2i32(aS < base.I32_extend8_s(p))
	if aT != 0 {
		goto R
	}
	aU = aQ
S:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	aW = base.I32_extend8_s(aV)
	if aT != 0 {
		goto T
	}
	q = p
U:
	aX = base.B2i32(b < aW) & base.B2i32(aW < base.I32_extend8_s(q))
	if aX != 0 {
		goto V
	}
	aY = aU
W:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	a0 = base.I32_extend8_s(aZ)
	if aX != 0 {
		goto X
	}
	r = q
Y:
	a1 = base.B2i32(b < a0) & base.B2i32(a0 < base.I32_extend8_s(r))
	if a1 != 0 {
		goto Z
	}
	a2 = aY
aa:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	a4 = base.I32_extend8_s(a3)
	if a1 != 0 {
		goto ab
	}
	s = r
ac:
	a5 = base.B2i32(b < a4) & base.B2i32(a4 < base.I32_extend8_s(s))
	if a5 != 0 {
		goto ad
	}
	a6 = a2
ae:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	a8 = base.I32_extend8_s(a7)
	if a5 != 0 {
		goto af
	}
	t = s
ag:
	a9 = base.B2i32(b < a8) & base.B2i32(a8 < base.I32_extend8_s(t))
	if a9 != 0 {
		goto ah
	}
	ba = a6
ai:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	bc = base.I32_extend8_s(bb)
	if a9 != 0 {
		goto aj
	}
	u = t
ak:
	bd = base.B2i32(b < bc) & base.B2i32(bc < base.I32_extend8_s(u))
	if bd != 0 {
		goto al
	}
	be = ba
am:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	bg = base.I32_extend8_s(bf)
	if bd != 0 {
		goto an
	}
	v = u
ao:
	bh = base.B2i32(b < bg) & base.B2i32(bg < base.I32_extend8_s(v))
	if bh != 0 {
		goto ap
	}
	bi = be
aq:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	bk = base.I32_extend8_s(bj)
	if bh != 0 {
		goto ar
	}
	w = v
as:
	bl = base.B2i32(b < bk) & base.B2i32(bk < base.I32_extend8_s(w))
	if bl != 0 {
		goto at
	}
	bm = bi
au:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	bo = base.I32_extend8_s(bn)
	if bl != 0 {
		goto av
	}
	x = w
aw:
	bp = base.B2i32(b < bo) & base.B2i32(bo < base.I32_extend8_s(x))
	if bp != 0 {
		goto ax
	}
	bq = bm
ay:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	bs = base.I32_extend8_s(br)
	if bp != 0 {
		goto az
	}
	y = x
aA:
	bt = base.B2i32(b < bs) & base.B2i32(bs < base.I32_extend8_s(y))
	if bt != 0 {
		goto aB
	}
	bu = bq
aC:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	bw = base.I32_extend8_s(bv)
	if bt != 0 {
		goto aD
	}
	z = y
aE:
	bx = base.B2i32(b < bw) & base.B2i32(bw < base.I32_extend8_s(z))
	if bx != 0 {
		goto aF
	}
	by = bu
aG:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	bA = base.I32_extend8_s(bz)
	if bx != 0 {
		goto aH
	}
	A = z
aI:
	bB = base.B2i32(b < bA) & base.B2i32(bA < base.I32_extend8_s(A))
	if bB != 0 {
		goto aJ
	}
	bC = by
aK:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	bE = base.I32_extend8_s(bD)
	if bB != 0 {
		goto aL
	}
	B = A
aM:
	bF = base.B2i32(b < bE) & base.B2i32(bE < base.I32_extend8_s(B))
	if bF != 0 {
		goto aN
	}
	bG = bC
aO:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	bI = base.I32_extend8_s(bH)
	if bF != 0 {
		goto aP
	}
	C = B
aQ:
	bJ = base.B2i32(b < bI) & base.B2i32(bI < base.I32_extend8_s(C))
	if bJ != 0 {
		goto aR
	}
	bK = bG
aS:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	bM = base.I32_extend8_s(bL)
	if bJ != 0 {
		goto aT
	}
	D = C
aU:
	bN = base.B2i32(b < bM) & base.B2i32(bM < base.I32_extend8_s(D))
	if bN != 0 {
		goto aV
	}
	E = bK
aW:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	bO = base.I32_extend8_s(dE)
	if bN != 0 {
		goto aX
	}
	bP = D
aY:
	if bO < base.I32_extend8_s(bP) {
		goto aZ
	}
	bQ = E
a0:
	if b < bO {
		goto a1
	}
	F = E
a2:
	if 0 <= F {
		goto a3
	}
a4:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	dG = dF + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dG)
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	G = dH
	goto l
n:
	h = ao
	goto o
p:
	as = 1
	goto q
r:
	i = ap
	goto s
t:
	aw = 2
	goto u
v:
	j = at
	goto w
x:
	aA = 3
	goto y
z:
	k = ax
	goto A
B:
	aE = 4
	goto C
D:
	l = aB
	goto E
F:
	aI = 5
	goto G
H:
	n = aF
	goto I
J:
	aM = 6
	goto K
L:
	o = aJ
	goto M
N:
	aQ = 7
	goto O
P:
	p = aN
	goto Q
R:
	aU = 8
	goto S
T:
	q = aR
	goto U
V:
	aY = 9
	goto W
X:
	r = aV
	goto Y
Z:
	a2 = 10
	goto aa
ab:
	s = aZ
	goto ac
ad:
	a6 = 11
	goto ae
af:
	t = a3
	goto ag
ah:
	ba = 12
	goto ai
aj:
	u = a7
	goto ak
al:
	be = 13
	goto am
an:
	v = bb
	goto ao
ap:
	bi = 14
	goto aq
ar:
	w = bf
	goto as
at:
	bm = 15
	goto au
av:
	x = bj
	goto aw
ax:
	bq = 16
	goto ay
az:
	y = bn
	goto aA
aB:
	bu = 17
	goto aC
aD:
	z = br
	goto aE
aF:
	by = 18
	goto aG
aH:
	A = bv
	goto aI
aJ:
	bC = 19
	goto aK
aL:
	B = bz
	goto aM
aN:
	bG = 20
	goto aO
aP:
	C = bD
	goto aQ
aR:
	bK = 21
	goto aS
aT:
	D = bH
	goto aU
aV:
	E = 22
	goto aW
aX:
	bP = bL
	goto aY
aZ:
	bQ = 23
	goto a0
a1:
	F = bQ
	goto a2
a3:
	bR = 1
	bS = b + bR
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bS)
	*(*uint8)(unsafe.Add(a, uint32(F+(l0+100)))) = uint8(bS)
	bT = an - bR
	if bT != 0 {
		an = bT
		goto m
	}
	goto a4
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+128))
	m.StepsLeft = d - 1
	m.T0[dN].(func(*base.Module, int32, int32))(m, l0, e+12)
	a = m.M
	d = m.StepsLeft
	goto f
g:
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dO)
	bV = 24
a5:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	c = base.I32_extend8_s(dP)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	dQ = base.B2i32(base.I32_extend8_s(g) <= c)
	bW = 127
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	bY = base.I32_extend8_s(bX)
	if base.I32_extend8_s(g) <= c {
		goto a6
	}
	H = g
a7:
	bZ = base.B2i32(c < bY) & base.B2i32(bY < base.I32_extend8_s(H))
	if bZ != 0 {
		goto a8
	}
	b0 = 0 - (dQ | base.B2i32(g == bW))
a9:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	b2 = base.I32_extend8_s(b1)
	if bZ != 0 {
		goto ba
	}
	I = H
bb:
	b3 = base.B2i32(c < b2) & base.B2i32(b2 < base.I32_extend8_s(I))
	if b3 != 0 {
		goto bc
	}
	b4 = b0
bd:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	b6 = base.I32_extend8_s(b5)
	if b3 != 0 {
		goto be
	}
	J = I
bf:
	b7 = base.B2i32(c < b6) & base.B2i32(b6 < base.I32_extend8_s(J))
	if b7 != 0 {
		goto bg
	}
	b8 = b4
bh:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	ca = base.I32_extend8_s(b9)
	if b7 != 0 {
		goto bi
	}
	K = J
bj:
	cb = base.B2i32(c < ca) & base.B2i32(ca < base.I32_extend8_s(K))
	if cb != 0 {
		goto bk
	}
	cc = b8
bl:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	ce = base.I32_extend8_s(cd)
	if cb != 0 {
		goto bm
	}
	L = K
bn:
	cf = base.B2i32(c < ce) & base.B2i32(ce < base.I32_extend8_s(L))
	if cf != 0 {
		goto bo
	}
	cg = cc
bp:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	ci = base.I32_extend8_s(ch)
	if cf != 0 {
		goto bq
	}
	N = L
br:
	cj = base.B2i32(c < ci) & base.B2i32(ci < base.I32_extend8_s(N))
	if cj != 0 {
		goto bs
	}
	ck = cg
bt:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	cm = base.I32_extend8_s(cl)
	if cj != 0 {
		goto bu
	}
	O = N
bv:
	cn = base.B2i32(c < cm) & base.B2i32(cm < base.I32_extend8_s(O))
	if cn != 0 {
		goto bw
	}
	co = ck
bx:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	cq = base.I32_extend8_s(cp)
	if cn != 0 {
		goto by
	}
	P = O
bz:
	cr = base.B2i32(c < cq) & base.B2i32(cq < base.I32_extend8_s(P))
	if cr != 0 {
		goto bA
	}
	cs = co
bB:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	cu = base.I32_extend8_s(ct)
	if cr != 0 {
		goto bC
	}
	Q = P
bD:
	cv = base.B2i32(c < cu) & base.B2i32(cu < base.I32_extend8_s(Q))
	if cv != 0 {
		goto bE
	}
	cw = cs
bF:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	cy = base.I32_extend8_s(cx)
	if cv != 0 {
		goto bG
	}
	R = Q
bH:
	cz = base.B2i32(c < cy) & base.B2i32(cy < base.I32_extend8_s(R))
	if cz != 0 {
		goto bI
	}
	cA = cw
bJ:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	cC = base.I32_extend8_s(cB)
	if cz != 0 {
		goto bK
	}
	S = R
bL:
	cD = base.B2i32(c < cC) & base.B2i32(cC < base.I32_extend8_s(S))
	if cD != 0 {
		goto bM
	}
	cE = cA
bN:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	cG = base.I32_extend8_s(cF)
	if cD != 0 {
		goto bO
	}
	T = S
bP:
	cH = base.B2i32(c < cG) & base.B2i32(cG < base.I32_extend8_s(T))
	if cH != 0 {
		goto bQ
	}
	cI = cE
bR:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	cK = base.I32_extend8_s(cJ)
	if cH != 0 {
		goto bS
	}
	U = T
bT:
	cL = base.B2i32(c < cK) & base.B2i32(cK < base.I32_extend8_s(U))
	if cL != 0 {
		goto bU
	}
	cM = cI
bV:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	cO = base.I32_extend8_s(cN)
	if cL != 0 {
		goto bW
	}
	V = U
bX:
	cP = base.B2i32(c < cO) & base.B2i32(cO < base.I32_extend8_s(V))
	if cP != 0 {
		goto bY
	}
	cQ = cM
bZ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	cS = base.I32_extend8_s(cR)
	if cP != 0 {
		goto b0
	}
	W = V
b1:
	cT = base.B2i32(c < cS) & base.B2i32(cS < base.I32_extend8_s(W))
	if cT != 0 {
		goto b2
	}
	cU = cQ
b3:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	cW = base.I32_extend8_s(cV)
	if cT != 0 {
		goto b4
	}
	X = W
b5:
	cX = base.B2i32(c < cW) & base.B2i32(cW < base.I32_extend8_s(X))
	if cX != 0 {
		goto b6
	}
	cY = cU
b7:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	c0 = base.I32_extend8_s(cZ)
	if cX != 0 {
		goto b8
	}
	Y = X
b9:
	c1 = base.B2i32(c < c0) & base.B2i32(c0 < base.I32_extend8_s(Y))
	if c1 != 0 {
		goto ca
	}
	c2 = cY
cb:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	c4 = base.I32_extend8_s(c3)
	if c1 != 0 {
		goto cc
	}
	Z = Y
cd:
	c5 = base.B2i32(c < c4) & base.B2i32(c4 < base.I32_extend8_s(Z))
	if c5 != 0 {
		goto ce
	}
	c6 = c2
cf:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	c8 = base.I32_extend8_s(c7)
	if c5 != 0 {
		goto cg
	}
	aa = Z
ch:
	c9 = base.B2i32(c < c8) & base.B2i32(c8 < base.I32_extend8_s(aa))
	if c9 != 0 {
		goto ci
	}
	da = c6
cj:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	dc = base.I32_extend8_s(db)
	if c9 != 0 {
		goto ck
	}
	ab = aa
cl:
	dd = base.B2i32(c < dc) & base.B2i32(dc < base.I32_extend8_s(ab))
	if dd != 0 {
		goto cm
	}
	de = da
cn:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	dg = base.I32_extend8_s(df)
	if dd != 0 {
		goto co
	}
	ac = ab
cp:
	dh = base.B2i32(c < dg) & base.B2i32(dg < base.I32_extend8_s(ac))
	if dh != 0 {
		goto cq
	}
	di = de
cr:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	dk = base.I32_extend8_s(dj)
	if dh != 0 {
		goto cs
	}
	ad = ac
ct:
	dl = base.B2i32(c < dk) & base.B2i32(dk < base.I32_extend8_s(ad))
	if dl != 0 {
		goto cu
	}
	ae = di
cv:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	dm = base.I32_extend8_s(dR)
	if dl != 0 {
		goto cw
	}
	dn = ad
cx:
	if dm < base.I32_extend8_s(dn) {
		goto cy
	}
	do = ae
cz:
	if c < dm {
		goto cA
	}
	af = ae
cB:
	if 0 <= af {
		goto cC
	}
b:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	dT = dS + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dT)
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ag = dU
	goto h
a6:
	H = bW
	goto a7
a8:
	b0 = 1
	goto a9
ba:
	I = bX
	goto bb
bc:
	b4 = 2
	goto bd
be:
	J = b1
	goto bf
bg:
	b8 = 3
	goto bh
bi:
	K = b5
	goto bj
bk:
	cc = 4
	goto bl
bm:
	L = b9
	goto bn
bo:
	cg = 5
	goto bp
bq:
	N = cd
	goto br
bs:
	ck = 6
	goto bt
bu:
	O = ch
	goto bv
bw:
	co = 7
	goto bx
by:
	P = cl
	goto bz
bA:
	cs = 8
	goto bB
bC:
	Q = cp
	goto bD
bE:
	cw = 9
	goto bF
bG:
	R = ct
	goto bH
bI:
	cA = 10
	goto bJ
bK:
	S = cx
	goto bL
bM:
	cE = 11
	goto bN
bO:
	T = cB
	goto bP
bQ:
	cI = 12
	goto bR
bS:
	U = cF
	goto bT
bU:
	cM = 13
	goto bV
bW:
	V = cJ
	goto bX
bY:
	cQ = 14
	goto bZ
b0:
	W = cN
	goto b1
b2:
	cU = 15
	goto b3
b4:
	X = cR
	goto b5
b6:
	cY = 16
	goto b7
b8:
	Y = cV
	goto b9
ca:
	c2 = 17
	goto cb
cc:
	Z = cZ
	goto cd
ce:
	c6 = 18
	goto cf
cg:
	aa = c3
	goto ch
ci:
	da = 19
	goto cj
ck:
	ab = c7
	goto cl
cm:
	de = 20
	goto cn
co:
	ac = db
	goto cp
cq:
	di = 21
	goto cr
cs:
	ad = df
	goto ct
cu:
	ae = 22
	goto cv
cw:
	dn = dj
	goto cx
cy:
	do = 23
	goto cz
cA:
	af = do
	goto cB
cC:
	dp = 1
	dq = c + dp
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(af+(l0+100)))) = uint8(dq)
	dr = bV - dp
	if dr != 0 {
		bV = dr
		goto a5
	}
	goto b
	goto b
}
func Fn9025(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, v, w, e, x, f, l, y, g, n, h, o, p, z, A int32
	var B, i, q, C, j, r, k, s, t, D, E, F, d, G, H, I int32
	_ = H
	u = m.G0
	c = u - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+32))
	m.StepsLeft = a - 1
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if x&1 != 0 {
		goto b
	}
	i = -1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	C = *(*int32)(unsafe.Add(b, uint32(q)+28))
	j = i*12 + 8
	r = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = r + 1
	if C <= k {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(q)))
	t = j + 12
	D = *(*int32)(unsafe.Add(b, uint32(s+j+4)))
	if D < 0 {
		j = t
		r = k
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(t+s)))
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = Fn1061(m, 64)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l0
	m.StepsLeft = a - 1
	Fn8594(m, c+28, F, c+16, c+12, 3, l2)
	b = m.M
	a = m.StepsLeft
	I = *(*int32)(unsafe.Add(b, uint32(l2)))
	if I <= 0 {
		i = k
		goto c
	}
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	f = -1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	y = *(*int32)(unsafe.Add(b, uint32(l)+28))
	g = f*12 + 8
	n = f
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = n + 1
	if y <= h {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l)))
	p = g + 12
	z = *(*int32)(unsafe.Add(b, uint32(o+g+4)))
	if z < 0 {
		g = p
		n = h
		goto h
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	B = *(*int32)(unsafe.Add(b, uint32(p+o)))
	m.StepsLeft = a - 1
	Fn8595(m, c+28, A, B)
	b = m.M
	a = m.StepsLeft
	f = h
	goto g
e:
	G = 2
	*(*uint16)(unsafe.Add(b, uint32(d)+4)) = uint16(G)
	*(*int32)(unsafe.Add(b, uint32(d))) = 25837860
	m.StepsLeft = a - 1
	H = Fn8750(m, d, E, 0)
	b = m.M
	a = m.StepsLeft
	goto f
}
func Fn9086(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, w, d, b, i, x, j, k, l, n, o, f, p, y, q, z int32
	var A, r, g, s, t, u, B, C, v, D, E, h int32
	var F int64
	e = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	m.StepsLeft = c - 1
	b = Fn1061(m, 144)
	a = m.M
	c = m.StepsLeft
	if b == e {
		h = e
		goto a
	}
	i = 32
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
	j = 25863332
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 4771
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 25857440
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	F = *(*int64)(unsafe.Add(a, uint32(l0)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = F
	m.StepsLeft = c - 1
	l = Fn1061(m, i)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	if l == k {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 8
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if o <= n {
		goto b
	}
	f = 0
	p = e
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	q = *(*int32)(unsafe.Add(a, uint32(y+f)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+28))
	m.StepsLeft = c - 1
	r = m.T0[A].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	c = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g <= 0 {
		goto e
	}
	s = g
f:
	if r != 0 {
		goto g
	}
	t = s
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	m.StepsLeft = c - 1
	Fn8933(m, b+116, r, d+12)
	a = m.M
	c = m.StepsLeft
	u = p + 1
	if o != u {
		f = f + 4
		p = u
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B <= 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	v = C
i:
	D = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = c - 1
	m.T0[D].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	h = 0
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return h
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	h = b
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	v = j
	goto i
e:
	s = 7
	goto f
g:
	t = g
	goto h
}
func Fn9097(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, c, r, d, s, e, t, u, f, v, g, w, h, x, y int32
	var i, z, j, A, k, B, C, l, D, n, E, o int32
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25863560
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if p&4 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+216))
		c = q - 4
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		d = r - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+216))
			e = s - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 25837860
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if t&4 == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		f = u - 4
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		g = v - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+152))
			h = w - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 25837860
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if x&4 == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		i = y - 4
		z = *(*int32)(unsafe.Add(a, uint32(i)))
		j = z - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			k = A - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25862600
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if B&4 == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		l = C - 4
		D = *(*int32)(unsafe.Add(a, uint32(l)))
		n = D - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			o = E - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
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
func Fn9346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, d, u, v, q, w, c, e, f, j, x, y, h, z, l int32
	var r, n, A, B, o, C, s, t, k, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = base.I32_div_s(g, int32(4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= d {
		k = d
		p = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	c = d
	e = d << 2
	f = u + d<<4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	x = base.B2i32(c < j)
	if c < j {
		h = j
		goto b
	}
	if g <= e {
		h = 0
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	h = y
b:
	if x|base.B2i32(g <= e+1) == 0 {
		goto h
	}
	l = j
i:
	switch w {
	case 0:
		r = d
		goto c
	case 1:
		goto j
	case 2:
		goto k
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
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_s(k + base.B2i32(k != i))
	m.StepsLeft = b
	return p
l:
	k = i
	p = 0
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	l = z
	goto i
d:
	t = c + 1
	if i != t {
		c = t
		e = e + 4
		f = f + 16
		goto g
	}
	goto l
c:
	n = 0
	A = base.B2i32(c < n)
	if c < n {
		o = n
		goto e
	}
	if g <= e+2 {
		o = 0
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(f+8)))
	o = B
e:
	if A|base.B2i32(g <= e+3) != 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(f+12)))
	s = C
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h
	k = r
	p = 1
	goto a
f:
	r = c
	goto c
k:
	if base.B2i32(q != h)|base.B2i32(l != v) != 0 {
		goto d
	}
	goto f
j:
	if q == h {
		goto f
	}
	goto d
m:
	s = 0
	goto n
}
func Fn9502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, u, h, v, w, x, y, j, z, k, A, e, B, l int32
	var n, f, g, C, D, o, E, F, G, p, H, I, J, q, K, L int32
	var N, r, O, s, i int32
	d = 0
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < t {
		i = d
		goto a
	}
	if l0 == l2 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if c == 0 {
		i = d
		goto a
	}
	if l1 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	h = u - c
	if h < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = v + c
	e = h
c:
	if c <= 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto d
	}
	l = 84
	n = 4
	f = 0
	g = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 0 {
		goto g
	}
	o = l0 + n
h:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if G != 0 {
		goto i
	}
	p = l2 + n
j:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1+p+g))))
	*(*uint16)(unsafe.Add(a, uint32(o+e<<1+g))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J != 0 {
		goto k
	}
	q = l0 + l
l:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if N != 0 {
		goto m
	}
	r = l2 + l
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(K+r+f))))
	*(*uint8)(unsafe.Add(a, uint32(q+e+f))) = uint8(O)
	s = f + 1
	if c != s {
		f = s
		g = g + 2
		goto f
	}
d:
	i = c
a:
	m.StepsLeft = b
	return i
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return 0
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != w {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y != 0 {
		goto p
	}
	j = 40
q:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	k = z + l1
	if !(j-k < c) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + c
		e = k
		goto c
	}
o:
	m.StepsLeft = b - 1
	A = Fn9499(m, l0, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	e = A
	goto c
p:
	j = x
	goto q
g:
	o = C
	goto h
i:
	p = F
	goto j
k:
	q = I
	goto l
m:
	r = L
	goto n
}
func Fn9533(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, C, D, E, F, n, c, d, G, o, p, q, H, g, e int32
	var I, h, r, s, t, i, j, k, u, l, v, w, f, J int32
	var x, y, z int64
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	B = *(*int32)(unsafe.Add(b, uint32(A)+16))
	m.StepsLeft = a - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	E = *(*int32)(unsafe.Add(b, uint32(D)+12))
	m.StepsLeft = a - 1
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto d
	}
	n = 1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		f = n
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if d+G < 0 {
		goto e
	}
	o = d + c - 1
	if o < 18 {
		f = n
		goto a
	}
	p = 0
	if o != 18 {
		f = p
		goto a
	}
	if c <= 0 {
		goto b
	}
	q = 18 - d
	x = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 1 {
		goto f
	}
	i = 72 - d<<2
	j = 25882416
	k = q
	y = base.I64_extend_i32_u(c)
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 15
	if uint32(k) <= uint32(u) {
		goto h
	}
	l = 0
i:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if l == v {
		goto j
	}
	f = base.B2i32(l < base.I32_extend8_s(v))
a:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
b:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	m.StepsLeft = a
	return J & 1
e:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a
	return base.B2i32(base.I32_extend8_s(h) < base.I32_extend8_s(r))
f:
	g = p
	e = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(c) {
		goto m
	}
	h = 0
n:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[90]))))
	if r != h&255 {
		goto k
	}
	s = 1
	t = g + s
	if c != t {
		g = t
		e = e - s
		goto l
	}
	goto b
m:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(e+base.I32_wrap_i64(x)))))
	h = I
	goto n
h:
	l = base.I32_wrap_i64(int64(uint64(x)>>(uint(base.I64_extend_i32_u(i))%64))) & u
	goto i
j:
	w = 1
	z = y - 1
	if z == 0 {
		goto b
	}
	i = i - 4
	j = j + w
	k = k - w
	y = z
	goto g
}
func Fn9572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, f, g, h, o, d, e, p, i, j int32
	var q int64
	k = m.G0
	b = k - 96
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, _consts[91]))
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = 1
	m.StepsLeft = c - 1
	Fn9562(m, l2)
	a = m.M
	c = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[92])) = g
	if g <= 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = 25883410
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 45
	m.StepsLeft = c - 1
	Fn9570(m, l0, b+8, l2)
	a = m.M
	c = m.StepsLeft
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if p == e {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j != 25542640 {
		goto g
	}
h:
	m.G0 = b + 96
	m.StepsLeft = c
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = 25883410
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = q
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	d = o
	goto b
e:
	f = *(*int32)(unsafe.Add(a, _consts[92]))
	if f <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto f
g:
	m.StepsLeft = c - 1
	Fn1062(m, j)
	a = m.M
	c = m.StepsLeft
	goto h
}
func Fn9661(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, r, s, d, c, g, t, u, h, v, w, O, i, x, P int32
	var j, y, Q, z, R, A, B, C, k, D, E, S, l, T, U, V int32
	var n, F, W, G, H, I, o, J, K, X, p, Y, Z, aa, q, L int32
	var ab, N int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25884996
	e = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if e == 0 {
	} else {
		f = e - 4
		r = *(*int32)(unsafe.Add(a, uint32(f)))
		if r != 0 {
			s = 12
			d = r*s + e - s
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				*(*int32)(unsafe.Add(a, uint32(d))) = 25879776
				c = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if c != 0 {
					g = *(*int32)(unsafe.Add(a, uint32(c)+52))
					t = 0
					if base.B2i32(g == t)|base.B2i32(g == 25542640) == t {
						m.StepsLeft = b - 1
						Fn1062(m, g)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					u = *(*int32)(unsafe.Add(a, uint32(c)+4))
					if 0 < u {
						h = 0
						v = u
						w = 0
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							O = *(*int32)(unsafe.Add(a, uint32(c)+8))
							i = *(*int32)(unsafe.Add(a, uint32(O+h)))
							x = 0
							if base.B2i32(i == x)|base.B2i32(i == 25542640) == x {
								m.StepsLeft = b - 1
								Fn1062(m, i)
								a = m.M
								b = m.StepsLeft
								P = *(*int32)(unsafe.Add(a, uint32(c)+4))
								j = P
							} else {
								j = v
							}
							y = w + 1
							if y < j {
								h = h + 4
								v = j
								w = y
								continue
							}
							break
							break
						}
					} else {
					}
					Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
					if Q == 0 {
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(c)+8))
						if z == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, z)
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
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
				} else {
				}
				if e != d {
					d = d - 12
					continue
				}
				break
				break
			}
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if R == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		if A == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, A)
			a = m.M
			b = m.StepsLeft
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < B {
		C = 0
		k = C
		D = B
		E = C
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			l = *(*int32)(unsafe.Add(a, uint32(S+k)))
			if l != 0 {
				T = *(*int32)(unsafe.Add(a, uint32(l)))
				U = *(*int32)(unsafe.Add(a, uint32(T)+4))
				m.StepsLeft = b - 1
				m.T0[U].(func(*base.Module, int32))(m, l)
				a = m.M
				b = m.StepsLeft
				V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
				n = V
			} else {
				n = D
			}
			F = E + 1
			if F < n {
				k = k + 4
				D = n
				E = F
				continue
			}
			break
			break
		}
	} else {
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if W == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if G == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, G)
			a = m.M
			b = m.StepsLeft
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < H {
		I = 0
		o = I
		J = H
		K = I
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			p = *(*int32)(unsafe.Add(a, uint32(X+o)))
			if p != 0 {
				Y = *(*int32)(unsafe.Add(a, uint32(p)))
				Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
				m.StepsLeft = b - 1
				m.T0[Z].(func(*base.Module, int32))(m, p)
				a = m.M
				b = m.StepsLeft
				aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				q = aa
			} else {
				q = J
			}
			L = K + 1
			if L < q {
				o = o + 4
				J = q
				K = L
				continue
			}
			break
			break
		}
	} else {
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ab == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if N == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, N)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9683(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, c, r, d, s, e, t, u, f, v, g, w, h, x, y int32
	var i, z, j, A, k, B, C, l, D, n, E, o int32
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885668
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if p&4 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+232))
		c = q - 4
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		d = r - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+232))
			e = s - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 25837860
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if t&4 == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		f = u - 4
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		g = v - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+164))
			h = w - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885808
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if x&4 == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		i = y - 4
		z = *(*int32)(unsafe.Add(a, uint32(i)))
		j = z - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			k = A - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if B&4 == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		l = C - 4
		D = *(*int32)(unsafe.Add(a, uint32(l)))
		n = D - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			o = E - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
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
func Fn9729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, h, i, d, e, j, k, s, t, l, n, f, g, u int32
	var v, w, x, o, p, y int32
	var z int64
	_, _ = u, w
	q = m.G0
	c = q - 48
	m.G0 = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch s {
	case 0:
		f = 8637602
		goto a
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879776
	h = 12
	m.StepsLeft = b - 1
	i = Fn9504(m, l0, l1+h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = 25882852
	d = l1 + 24
	e = i + h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(j)
	k = 2
	if j != 0 {
		d = d + k
		e = e + k
		goto f
	}
	goto b
a:
	g = c + 24
	m.StepsLeft = b - 1
	u = Fn8564(m, f, g, 4, c+32)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if v <= 0 {
		goto g
	}
	x = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(x)
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 377962889304
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25882852
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 5789784
	p = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	m.StepsLeft = b - 1
	y = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	m.StepsLeft = b - 1
	Fn9512(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	f = l2 + 19
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	l = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if l != 0 {
		goto h
	}
	n = 8637602
i:
	f = n
	goto a
h:
	n = l
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	m.StepsLeft = b - 1
	w = Fn9558(m, l0, c+20, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	goto b
}
func Fn9730(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	c := m.M
	var h, B, k, e, C, l, o, d, i, p, b, q, r, s, a, t int32
	var u, D, v, w, x, j, f, y, z, A, n int32
	h = 0
	B = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(c, uint32(l0)+4)))
	if k < h {
		goto e
	}
	e = k >> 5
f:
	if e <= 0 {
		n = h
		goto b
	}
	C = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if k&2 != 0 {
		goto g
	}
	l = C
h:
	o = 0
	d = h
	i = h
i:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if uint32(e) <= uint32(d) {
		a = 65535
		goto a
	}
	p = l + d<<1
	b = int32(*(*uint16)(unsafe.Add(c, uint32(p))))
	if b&63488 != 55296 {
		a = b
		goto a
	}
	if b&1024 == 0 {
		goto j
	}
	if d == 0 {
		a = b
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(c, uint32(p-2))))
	if s&64512 != 55296 {
		a = b
		goto a
	}
	a = b + s<<10 - 56613888
a:
	switch o - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	t = 39
	j = base.B2i32(a == t)
	f = i + base.B2i32(a != t)
c:
	if uint32(a) < 65536 {
		goto n
	}
	y = 2
o:
	z = y + d
	if z < e {
		o = j
		d = z
		i = f
		goto i
	}
	A = 1
	if uint32(A) < uint32(j-A) {
		n = f
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = 1
	n = f
b:
	m.StepsLeft = g
	return n
e:
	e = B
	goto f
g:
	l = l0 + 6
	goto h
j:
	q = d + 1
	if q == e {
		a = b
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(c, uint32(l+q<<1))))
	if r&64512 != 56320 {
		a = b
		goto a
	}
	a = b<<10 + r - 56613888
	goto a
d:
	j = x
	f = i + 1
	goto c
m:
	if a == 39 {
		goto p
	}
	w = 3
q:
	x = w
	goto d
l:
	D = base.B2i32(a != 39)
	if a != 39 {
		goto r
	}
	v = 3
s:
	j = v
	f = D + i
	goto c
k:
	if a != 39 {
		goto t
	}
	u = 0
u:
	x = u
	goto d
t:
	u = 2
	goto u
r:
	v = 2
	goto s
p:
	w = 2
	goto q
n:
	y = 1
	goto o
}
func Fn10162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, j, u, v, o, p, k, g, d, w, q, x, y, e, z, f int32
	var l, r, n, s, h, A, c, B, C, i int32
	t = m.G0
	j = t - 48
	m.G0 = j
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	switch u {
	case 0:
		k = 8637602
		goto a
	case 1:
		goto e
	case 2:
		goto f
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
	g = 0
	m.StepsLeft = b - 1
	d = Fn8485(m, j+12, k, g, g, g)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, _consts[94]))
	if w == g {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn9075(m, q, d, 1, l2)
	a = m.M
	b = m.StepsLeft
	e = x
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25543456
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z != 2 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = 0
	if base.B2i32(l == r)|base.B2i32(l == 25542640) == r {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = 0
	if base.B2i32(n == s)|base.B2i32(n == 25542640) == s {
		goto j
	}
k:
	if f == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
b:
	h = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < A {
		i = h
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 25895696
	i = c
c:
	m.G0 = j + 48
	m.StepsLeft = b
	return i
e:
	k = l0 + 31
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if o != 0 {
		goto m
	}
	p = 8637602
n:
	k = p
	goto a
m:
	p = o
	goto n
d:
	m.StepsLeft = b - 1
	y = Fn10151(m, d, 1, l2)
	a = m.M
	b = m.StepsLeft
	e = y
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	if e == 0 {
		i = h
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	i = h
	goto c
}
func Fn10196(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, g, u, i, j, v, w, x, y, z, k, A int32
	var l, n, o int32
	var p, f, h, d float64
	var e int64
	q = m.G0
	c = q + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+136))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if t == 7 {
		d = l1
	} else {
		p = base.F64_abs(l1)
		if base.F64_eq(p, math.Float64frombits(uint64(0x7ff0000000000000)))|base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(p))) != 0 {
			d = l1
		} else {
			e = 0
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
			g = 0
			*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(g)
			*(*int32)(unsafe.Add(a, uint32(c))) = 25882208
			*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(g)
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
			*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
			*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
			*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
			*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(g)
			if base.I64_reinterpret_f64(l1) < e {
				u = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
				f = base.F64_neg(l1)
				i = 5
			} else {
				f = l1
				i = 4
			}
			if base.F64_ne(f, f) != 0 {
				*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
			} else {
				if base.F64_eq(f, float64(0)) != 0 {
				} else {
					m.StepsLeft = b - 1
					Fn9530(m, c, f)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn9517(m, c)
					a = m.M
					b = m.StepsLeft
				}
			}
			j = 0
			v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			w = *(*int32)(unsafe.Add(a, uint32(l0)))
			x = *(*int32)(unsafe.Add(a, uint32(w)+136))
			m.StepsLeft = b - 1
			y = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn9521(m, c, j-v, y, j, l4)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			h = Fn9525(m, c)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(c))) = 25882208
			z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
			if z != 1 {
				d = h
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(c)+48))
				if k == 25542640 {
					d = h
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, k)
					a = m.M
					b = m.StepsLeft
					d = h
				}
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	m.StepsLeft = b - 1
	n = Fn10213(m, l2, d)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		if l < 0 {
			o = A
		} else {
			o = l >> 5
		}
		m.StepsLeft = b - 1
		Fn10224(m, n, d, l3, o, 1, l4)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn10288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, p, b, f, d, g, q, r, s, t, u, h, v, i, w, j int32
	var x, y, k, z, l, A, n int32
	var o int64
	_ = s
	e = 0
	p = m.G0
	b = p - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25872676
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(f)
	d = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = 25872580
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(q)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_s(l2)
	m.StepsLeft = c - 1
	r = Fn10286(m, l1, b, base.F64_convert_i32_s(l2), b+96, b+160, l3)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = c - 1
	s = Fn8750(m, l0, r, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	m.StepsLeft = c - 1
	Fn9332(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if t&4 == e {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)+44))
		h = u - 4
		v = *(*int32)(unsafe.Add(a, uint32(h)))
		i = v - 1
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if i != 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(b)+44))
			j = w - 4
			if j == 25542640 {
			} else {
				m.StepsLeft = c - 1
				Fn1062(m, j)
				a = m.M
				c = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25837860
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if x&4 == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(b)+112))
		k = y - 4
		z = *(*int32)(unsafe.Add(a, uint32(k)))
		l = z - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = l
		if l != 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(b)+112))
			n = A - 4
			if n == 25542640 {
			} else {
				m.StepsLeft = c - 1
				Fn1062(m, n)
				a = m.M
				c = m.StepsLeft
			}
		}
	}
	m.G0 = b + 176
	m.StepsLeft = c
	return
}
func Fn10304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, K, L, s, N, t, O, h, i, P, j, u, Q, v, R, w int32
	var x, k, l, n, y, z, A, o, B, p, q, S, r, T, C, U int32
	var D, g, E, e, V, f, W, F, X, Y, G, Z, aa, H, ab, ac int32
	var I, ad, ae, J, c int32
	d = 0
	if l0 == l1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K != L {
		c = d
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if s&1 != 0 {
		goto d
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if t&1 != 0 {
		c = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = base.I32_extend16_s(s)
	if h < 0 {
		goto e
	}
	i = h >> 5
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = base.I32_extend16_s(t)
	if j < 0 {
		goto g
	}
	u = j >> 5
h:
	if i != u {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h&2 != 0 {
		goto i
	}
	v = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if j&2 != 0 {
		goto k
	}
	w = R
l:
	x = i << 1
	k = 0
	if x == k {
		p = k
		goto b
	}
	l = v
	n = w
	y = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z == A {
		goto n
	}
	p = z - A
b:
	if p != 0 {
		c = d
		goto a
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if q != S {
		c = d
		goto a
	}
	r = 1
	if q <= 0 {
		c = r
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	D = *(*int32)(unsafe.Add(a, uint32(U)))
	if C == D {
		c = r
		goto a
	}
	g = 0
	E = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = g + C
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	f = g + D
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != W {
		goto q
	}
	F = 4
	X = *(*int32)(unsafe.Add(a, uint32(e+F)))
	Y = *(*int32)(unsafe.Add(a, uint32(f+F)))
	if X != Y {
		goto r
	}
	G = 8
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e+G))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(f+G))))
	if Z != aa {
		goto s
	}
	H = 10
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e+H))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(f+H))))
	if ab != ac {
		goto t
	}
	I = 12
	ad = *(*int32)(unsafe.Add(a, uint32(e+I)))
	ae = *(*int32)(unsafe.Add(a, uint32(f+I)))
	if ad != ae {
		goto u
	}
	J = E - 1
	if J != 0 {
		g = g + 16
		E = J
		goto p
	}
	c = r
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if N&1 != 0 {
		goto o
	}
	c = d
	goto a
e:
	i = O
	goto f
g:
	u = P
	goto h
i:
	v = l0 + 14
	goto j
k:
	w = l1 + 14
	goto l
n:
	o = 1
	B = y - o
	if B != 0 {
		l = l + o
		n = n + o
		y = B
		goto m
	}
	p = k
	goto b
q:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b
	return 0
}
func Fn10383(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, h, P, i, Q, j, R, S, k, T, l, U, n, V, W int32
	var o, X, p, Y, q, c, d, e, r, f, g, Z, s, aa, t, ab int32
	var u, ac, v, w, x, y, z, A, B, C, ad, ae, D, af, E, ag int32
	var F, ah, ai, G, aj, H, ak, I, al, am, J, an, K, ao, L int32
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25900464
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if N&4 == 0 {
	} else {
		O = *(*int32)(unsafe.Add(a, uint32(l0)+392))
		h = O - 4
		P = *(*int32)(unsafe.Add(a, uint32(h)))
		i = P - 1
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if i != 0 {
		} else {
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+392))
			j = Q - 4
			if j == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 25837860
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+316)))
	if R&4 == 0 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+328))
		k = S - 4
		T = *(*int32)(unsafe.Add(a, uint32(k)))
		l = T - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = l
		if l != 0 {
		} else {
			U = *(*int32)(unsafe.Add(a, uint32(l0)+328))
			n = U - 4
			if n == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, n)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 25898948
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+248)))
	if V&4 == 0 {
	} else {
		W = *(*int32)(unsafe.Add(a, uint32(l0)+260))
		o = W - 4
		X = *(*int32)(unsafe.Add(a, uint32(o)))
		p = X - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = p
		if p != 0 {
		} else {
			Y = *(*int32)(unsafe.Add(a, uint32(l0)+260))
			q = Y - 4
			if q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	c = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(c))) = 25900324
	d = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if d == 0 {
	} else {
		e = d - 4
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		if r != 0 {
			f = r << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				g = f + d
				*(*int32)(unsafe.Add(a, uint32(g+-64))) = 25837860
				Z = int32(*(*uint8)(unsafe.Add(a, uint32(g-60))))
				if Z&4 == 0 {
				} else {
					s = g - 48
					aa = *(*int32)(unsafe.Add(a, uint32(s)))
					t = aa - 4
					ab = *(*int32)(unsafe.Add(a, uint32(t)))
					u = ab - 1
					*(*int32)(unsafe.Add(a, uint32(t))) = u
					if u != 0 {
					} else {
						ac = *(*int32)(unsafe.Add(a, uint32(s)))
						v = ac - 4
						if v == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, v)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				w = f + -64
				if w != 0 {
					f = w
					continue
				}
				break
				break
			}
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
	x = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if x == 0 {
	} else {
		m.StepsLeft = b - 1
		y = Fn8674(m, x)
		a = m.M
		b = m.StepsLeft
		if y == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, y)
			a = m.M
			b = m.StepsLeft
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if z == 0 {
	} else {
		m.StepsLeft = b - 1
		A = Fn8674(m, z)
		a = m.M
		b = m.StepsLeft
		if A == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, A)
			a = m.M
			b = m.StepsLeft
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if B == 0 {
	} else {
		m.StepsLeft = b - 1
		C = Fn8674(m, B)
		a = m.M
		b = m.StepsLeft
		if C == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, C)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25837860
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if ad&4 == 0 {
	} else {
		ae = *(*int32)(unsafe.Add(a, uint32(c)+92))
		D = ae - 4
		af = *(*int32)(unsafe.Add(a, uint32(D)))
		E = af - 1
		*(*int32)(unsafe.Add(a, uint32(D))) = E
		if E != 0 {
		} else {
			ag = *(*int32)(unsafe.Add(a, uint32(c)+92))
			F = ag - 4
			if F == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, F)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ah&4 == 0 {
	} else {
		ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
		G = ai - 4
		aj = *(*int32)(unsafe.Add(a, uint32(G)))
		H = aj - 1
		*(*int32)(unsafe.Add(a, uint32(G))) = H
		if H != 0 {
		} else {
			ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
			I = ak - 4
			if I == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, I)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if al&4 == 0 {
	} else {
		am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		J = am - 4
		an = *(*int32)(unsafe.Add(a, uint32(J)))
		K = an - 1
		*(*int32)(unsafe.Add(a, uint32(J))) = K
		if K != 0 {
		} else {
			ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			L = ao - 4
			if L == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, L)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var ai, bi, H, aj, q, bj, bk, w, x, y, ak, b, al, d, e, am int32
	var bl, an, bm, z, ao, ap, j, aq, ar, bn, as, I, bo, at, bp, J int32
	var K, L, N, au, A, av, O, P, aw, bq, B, br, Q, ax, ay, az int32
	var bs, aA, bt, aB, aC, aD, aE, R, S, bu, T, aF, aG, bv, aH, C int32
	var f, k, r, aI, aJ, g, aK, aL, bw, aM, aN, bx, by, bz, l, aO int32
	var s, aP, U, bA, bB, V, bC, D, aQ, aR, n, aS, aT, bD, aU, W int32
	var bE, aV, bF, X, Y, Z, aa, aW, E, aX, ab, ac, aY, bG, F, bH int32
	var ad, aZ, a0, a1, bI, a2, bJ, a3, a4, a5, a6, ae, af, bK, ag, a7 int32
	var a8, bL, a9, G, h, o, t, ba, bb, i, bc, bd, bM, be, bf, bN int32
	var bO, bP, p, bg, u, bh, ah, bQ, v int32
	ai = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l9)))
	if ai < bi {
		v = ai
		goto c
	}
	H = 0
	aj = 31
	if base.B2i32(base.B2i32(1 < uint32(l1))|base.B2i32(11 < uint32(l3))|(base.B2i32(l4 <= H)|base.B2i32(86399999 < uint32(l6)))|(base.B2i32(uint32((l5-8)&255) < 249)|base.B2i32(l7 < l4)) == H)&base.B2i32(uint32(aj-l8|(aj-l7)) < 4) == H {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if base.B2i32(bj == 0)|base.B2i32(l1 != 1) != 0 {
		v = q
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l2 < bk {
		v = q
		goto c
	}
	w = 0
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	ak = base.B2i32(y < x)
	b = base.I32_extend8_s(l7)
	al = base.I32_extend8_s(l8)
	d = base.I32_extend8_s(l4)
	e = base.I32_extend8_s(l5)
	am = w - q
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bl == 2 {
		goto j
	}
	an = w
k:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+70)))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = l6 + an
	if 86400000 <= j {
		goto l
	}
	if 0 <= j {
		C = l3
		f = d
		k = e
		r = j
		goto f
	}
	aC = l3
	aD = d
	aE = e
	R = j
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = aD - 1
	bu = base.B2i32(base.I32_extend8_s(S) <= 0)
	if base.I32_extend8_s(S) <= 0 {
		goto n
	}
	T = S
o:
	aF = R + 86400000
	aG = aC - bu
	bv = base.I32_rem_s(base.I32_extend8_s(aE)+5, int32(7))
	aH = bv + 1
	if uint32(R) < 4208567296 {
		aC = aG
		aD = T
		aE = aH
		R = aF
		goto m
	}
	C = aG
	f = T
	k = aH
	r = aF
f:
	aI = base.I32_extend8_s(C)
	if aI < x {
		s = -1
		goto d
	}
	aJ = 1
	if x < aI {
		s = aJ
		goto d
	}
	if ao < b {
		goto p
	}
	g = b
q:
	switch bm - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		l = 0
	}
a:
	aO = base.I32_extend8_s(f)
	if aO < l {
		goto v
	}
	if l < aO {
		s = aJ
		goto d
	}
	if r < ap {
		s = -1
		goto d
	}
	s = base.B2i32(ap < r)
d:
	aP = s
w:
	U = base.B2i32(0 <= aP)
	if ak != U {
		goto x
	}
	ah = w
y:
	if U&base.B2i32(x <= y)&ah|ak&(U|ah) == 0 {
		v = q
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = bQ + q
c:
	m.StepsLeft = c
	return v
i:
	*(*int32)(unsafe.Add(a, uint32(l9))) = 1
	m.StepsLeft = c
	return -1
j:
	an = am
	goto k
l:
	aq = 86400000
	ar = j - aq
	bn = base.I32_div_u_s(ar, aq)
	if bn&1 == 0 {
		goto z
	}
	J = l3
	K = d
	L = e
	N = j
A:
	if uint32(ar) < 86400000 {
		C = J
		f = K
		k = L
		r = N
		goto f
	}
	au = J
	A = K
	av = L
	O = N
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = 1
	aw = 2
	bq = base.B2i32(b < base.I32_extend8_s(A+P))
	if b < base.I32_extend8_s(A+P) {
		goto C
	}
	B = A + aw
D:
	br = base.B2i32(b < base.I32_extend8_s(B))
	if b < base.I32_extend8_s(B) {
		goto E
	}
	Q = B
F:
	ax = au + bq + br
	ay = O - 172800000
	az = 7
	bs = base.I32_rem_s(base.I32_extend8_s(av), az)
	aA = 1
	bt = base.I32_rem_s(base.I32_extend8_s(bs+aA), az)
	aB = bt + aA
	if 259199999 < O {
		au = ax
		A = Q
		av = aB
		O = ay
		goto B
	}
	C = ax
	f = Q
	k = aB
	r = ay
	goto f
z:
	as = 1
	I = d + as
	bo = base.B2i32(b < base.I32_extend8_s(I))
	if b < base.I32_extend8_s(I) {
		goto G
	}
	at = I
H:
	bp = base.I32_rem_s(e, int32(7))
	J = l3 + bo
	K = at
	L = bp + 1
	N = j - 86400000
	goto A
G:
	at = as
	goto H
C:
	B = aw
	goto D
E:
	Q = P
	goto F
n:
	T = al
	goto o
p:
	g = ao
	goto q
u:
	bz = base.I32_rem_s(base.I32_extend8_s(k)+(g-z)-base.I32_extend8_s(f)+49, int32(7))
	l = g - bz
	goto a
t:
	by = base.I32_rem_s(base.I32_extend8_s(f)+(z-(g+base.I32_extend8_s(k)))+49, int32(7))
	l = by + g
	goto a
s:
	aK = g * 7
	if 0 < g {
		goto I
	}
	aM = 7
	aN = b + aM
	bx = base.I32_rem_s(aN+base.I32_extend8_s(k)-(z+base.I32_extend8_s(f)), aM)
	l = aK + aN - bx
	goto a
r:
	l = g
	goto a
I:
	aL = 7
	bw = base.I32_rem_s(base.I32_extend8_s(f)+(z+base.I32_extend8_s(k^-1))+aL, aL)
	l = aK + bw - 6
	goto a
v:
	aP = -1
	goto w
x:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	switch bA {
	case 0:
		goto J
	default:
		V = w
	case 2:
		goto K
	}
h:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	D = int32(*(*int8)(unsafe.Add(a, uint32(l0)+86)))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = l6 + V
	if 86400000 <= n {
		goto L
	}
	if 0 <= n {
		G = l3
		h = d
		o = e
		t = n
		goto g
	}
	a4 = l3
	a5 = d
	a6 = e
	ae = n
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = a5 - 1
	bK = base.B2i32(base.I32_extend8_s(af) <= 0)
	if base.I32_extend8_s(af) <= 0 {
		goto N
	}
	ag = af
O:
	a7 = ae + 86400000
	a8 = a4 - bK
	bL = base.I32_rem_s(base.I32_extend8_s(a6)+5, int32(7))
	a9 = bL + 1
	if uint32(ae) < 4208567296 {
		a4 = a8
		a5 = ag
		a6 = a9
		ae = a7
		goto M
	}
	G = a8
	h = ag
	o = a9
	t = a7
g:
	ba = base.I32_extend8_s(G)
	if ba < y {
		u = -1
		goto e
	}
	bb = 1
	if y < ba {
		u = bb
		goto e
	}
	if aQ < b {
		goto P
	}
	i = b
Q:
	switch bC - 1 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	default:
		p = 0
	}
b:
	bg = base.I32_extend8_s(h)
	if bg < p {
		goto V
	}
	if p < bg {
		u = bb
		goto e
	}
	if t < aR {
		u = -1
		goto e
	}
	u = base.B2i32(aR < t)
e:
	bh = u
W:
	ah = int32(uint32(bh) >> 31)
	goto y
K:
	V = am
	goto h
J:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	V = bB
	goto h
L:
	aS = 86400000
	aT = n - aS
	bD = base.I32_div_u_s(aT, aS)
	if bD&1 == 0 {
		goto X
	}
	X = l3
	Y = d
	Z = e
	aa = n
Y:
	if uint32(aT) < 86400000 {
		G = X
		h = Y
		o = Z
		t = aa
		goto g
	}
	aW = X
	E = Y
	aX = Z
	ab = aa
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = 1
	aY = 2
	bG = base.B2i32(b < base.I32_extend8_s(E+ac))
	if b < base.I32_extend8_s(E+ac) {
		goto aa
	}
	F = E + aY
ab:
	bH = base.B2i32(b < base.I32_extend8_s(F))
	if b < base.I32_extend8_s(F) {
		goto ac
	}
	ad = F
ad:
	aZ = aW + bG + bH
	a0 = ab - 172800000
	a1 = 7
	bI = base.I32_rem_s(base.I32_extend8_s(aX), a1)
	a2 = 1
	bJ = base.I32_rem_s(base.I32_extend8_s(bI+a2), a1)
	a3 = bJ + a2
	if 259199999 < ab {
		aW = aZ
		E = ad
		aX = a3
		ab = a0
		goto Z
	}
	G = aZ
	h = ad
	o = a3
	t = a0
	goto g
X:
	aU = 1
	W = d + aU
	bE = base.B2i32(b < base.I32_extend8_s(W))
	if b < base.I32_extend8_s(W) {
		goto ae
	}
	aV = W
af:
	bF = base.I32_rem_s(e, int32(7))
	X = l3 + bE
	Y = aV
	Z = bF + 1
	aa = n - 86400000
	goto Y
ae:
	aV = aU
	goto af
aa:
	F = aY
	goto ab
ac:
	ad = ac
	goto ad
N:
	ag = al
	goto O
P:
	i = aQ
	goto Q
U:
	bP = base.I32_rem_s(base.I32_extend8_s(o)+(i-D)-base.I32_extend8_s(h)+49, int32(7))
	p = i - bP
	goto b
T:
	bO = base.I32_rem_s(base.I32_extend8_s(h)+(D-(i+base.I32_extend8_s(o)))+49, int32(7))
	p = bO + i
	goto b
S:
	bc = i * 7
	if 0 < i {
		goto ag
	}
	be = 7
	bf = b + be
	bN = base.I32_rem_s(bf+base.I32_extend8_s(o)-(D+base.I32_extend8_s(h)), be)
	p = bc + bf - bN
	goto b
R:
	p = i
	goto b
ag:
	bd = 7
	bM = base.I32_rem_s(base.I32_extend8_s(h)+(D+base.I32_extend8_s(o^-1))+bd, bd)
	p = bc + bM - 6
	goto b
V:
	bh = -1
	goto W
}
func Fn10507(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.StepsLeft
	a := m.M
	var o, H, p, d, u, v, I, q, w, b, j, r, c, J, e, s int32
	var x, y, K, z, f, k, L, A, B, C, D, l, n, g, h, E int32
	var F, N, G, t int32
	o = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < o {
		goto d
	}
	d = p >> 5
e:
	if d <= 0 {
		goto b
	}
	u = 2
	v = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(u)%32))+uint32(_consts[96])))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&u != 0 {
		goto f
	}
	q = I
g:
	w = 0
	b = w
	j = w
	r = o
	c = o
h:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if uint32(b) < uint32(d) {
		goto i
	}
	e = 65535
j:
	s = c & 65535
	x = 0
	if base.B2i32(s == e)|base.B2i32(r <= x) == x {
		goto k
	}
	f = r
l:
	if e == 39 {
		goto m
	}
	if j != 0 {
		l = b
		n = 1
		g = f
		h = c
		goto a
	}
	if 127 < uint32(e) {
		goto n
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))))
	if A != 0 {
		goto o
	}
	B = c
p:
	C = B
	D = base.B2i32(A != 0)
q:
	l = b
	n = 0
	g = D + f
	h = C
a:
	E = l + 1
	if E < d {
		b = E
		j = n
		r = g
		c = h
		goto h
	}
	if g <= 0 {
		goto b
	}
	F = h & 65535
	if uint32(F) <= 127 {
		goto r
	}
	G = -1
s:
	if v <= G {
		t = 0
		goto c
	}
b:
	t = 1
c:
	m.StepsLeft = i
	return t
d:
	d = H
	goto e
f:
	q = l0 + 6
	goto g
i:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(q+b<<1))))
	e = J
	goto j
k:
	y = 0
	if uint32(s) <= 127 {
		goto t
	}
	z = -1
u:
	if v <= z {
		t = y
		goto c
	}
	f = y
	goto l
t:
	K = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[98])))
	z = K
	goto u
m:
	k = b + 1
	if base.B2i32(d <= k)|base.B2i32(uint32(d) <= uint32(k)) != 0 {
		goto v
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(q+k<<1))))
	if L == 39 {
		l = k
		n = j
		g = f
		h = c
		goto a
	}
v:
	l = b
	n = base.B2i32(j == 0)
	g = f
	h = c
	goto a
n:
	C = c
	D = 0
	goto q
o:
	B = e
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[98])))
	G = N
	goto s
}
func Fn10567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, G, aj, x, y, H, o, p, ak, z, A, al, B, f, C, I int32
	var q, J, b, am, D, r, K, c, L, an, ao, N, ap, aq, ar, j int32
	var k, O, P, d, s, Q, R, S, as, T, at, au, E, U, V, W int32
	var av, X, aw, ax, t, g, ay, Y, az, aA, aB, l, n, Z, aa, e int32
	var u, ab, ac, ad, aC, ae, aD, aE, F, af, ag, ah, aF, ai, aG, aH int32
	var v, h, i int32
	w = 0
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if G&1 != 0 {
		i = w
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = base.I32_extend16_s(G)
	if x < 0 {
		goto o
	}
	y = x >> 5
p:
	if y == 0 {
		i = w
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H == o {
		i = w
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if z < 0 {
		goto q
	}
	A = z >> 5
r:
	if uint32(A) <= uint32(o) {
		q = 65535
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if z&2 != 0 {
		goto s
	}
	B = al
t:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(B+o<<1))))
	if f&64512 != 55296 {
		q = f
		goto h
	}
	C = o + 1
	if H <= C {
		q = f
		goto h
	}
	if C == A {
		b = f
		goto i
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(B+C<<1))))
	if I&64512 != 56320 {
		b = f
		goto i
	}
	b = f<<10 + I - 56613888
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x&2 != 0 {
		goto u
	}
	D = am
v:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if base.B2i32(y == 1)|base.B2i32(r&64512 != 55296) != 0 {
		c = r
		goto j
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(D)+2)))
	if K&64512 != 56320 {
		c = r
		goto j
	}
	c = r<<10 + K - 56613888
j:
	L = base.B2i32(c == b)
	if c == b {
		i = L
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if an&1 == 0 {
		i = L
		goto a
	}
	if uint32(b) <= 55295 {
		goto w
	}
	if uint32(b) <= 65535 {
		goto x
	}
	if 1114111 < uint32(b) {
		j = 3596
		goto d
	}
	if 919551 < uint32(b) {
		j = 13540
		goto d
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[99]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aq<<1)+uint32(_consts[100]))))
	j = b&31 + ar<<2
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[100]))))
	if k&8 == 0 {
		goto y
	}
	O = int32(uint32(k)>>3) & 8190
	P = int32(*(*int16)(unsafe.Add(a, uint32(O)+uint32(_consts[101]))))
	if 0 <= P {
		goto k
	}
	if b == 73 {
		goto z
	}
	if b != 304 {
		goto k
	}
	g = 105
b:
	if uint32(c) <= 55295 {
		goto A
	}
	if uint32(c) <= 65535 {
		goto B
	}
	if 1114111 < uint32(c) {
		l = 3596
		goto e
	}
	if 919551 < uint32(c) {
		l = 13540
		goto e
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[99]))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aA<<1)+uint32(_consts[100]))))
	l = c&31 + aB<<2
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[100]))))
	if n&8 == 0 {
		goto C
	}
	Z = int32(uint32(n)>>3) & 8190
	aa = int32(*(*int16)(unsafe.Add(a, uint32(Z)+uint32(_consts[101]))))
	if 0 <= aa {
		goto l
	}
	if c == 73 {
		goto D
	}
	if c != 304 {
		goto l
	}
	h = 105
c:
	i = base.B2i32(g == h)
a:
	return i
o:
	y = aj
	goto p
h:
	if q&63488 == 55296 {
		goto E
	}
	J = q
F:
	b = J
	goto i
q:
	A = ak
	goto r
s:
	B = p + 6
	goto t
E:
	J = -1
	goto F
u:
	D = l1 + 6
	goto v
f:
	g = t
	goto b
w:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[100]))))
	j = b&31 + ao<<2
	goto d
x:
	if uint32(b) < 56320 {
		goto G
	}
	N = 0
H:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+N)+uint32(_consts[100]))))
	j = b&31 + ap<<2
	goto d
G:
	N = 640
	goto H
y:
	if k&2 == 0 {
		t = b
		goto f
	}
	g = b + base.I32_extend16_s(k)>>7
	goto b
k:
	d = P & 65535
	if d&512 != 0 {
		t = b
		goto f
	}
	s = O + 25593970
	if d&16 != 0 {
		goto I
	}
	Q = 0
J:
	if Q == 0 {
		goto K
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[102]))))
	S = 0
	if d&256 == S {
		goto L
	}
	T = s + R<<2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	E = at<<16 | au
M:
	if d&1024 != 0 {
		goto N
	}
	U = E
O:
	g = b + U
	goto b
z:
	g = 305
	goto b
m:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(V)%32))^int64(int32(-1)))&d)+uint32(_consts[102]))))
	if d&256 == 0 {
		goto P
	}
	X = s + W<<2
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	t = aw<<16 | ax
	goto f
Q:
	if d&1 == 0 {
		t = b
		goto f
	}
	V = 0
	goto m
I:
	Q = k & 2
	goto J
K:
	if d&2 == 0 {
		goto Q
	}
	V = 1
	goto m
L:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(s+R<<1))))
	E = as
	goto M
N:
	U = S - E
	goto O
P:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(s+W<<1))))
	g = av
	goto b
g:
	h = v
	goto c
A:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[100]))))
	l = c&31 + ay<<2
	goto e
B:
	if uint32(c) < 56320 {
		goto R
	}
	Y = 0
S:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+Y)+uint32(_consts[100]))))
	l = c&31 + az<<2
	goto e
R:
	Y = 640
	goto S
C:
	if n&2 == 0 {
		v = c
		goto g
	}
	h = c + base.I32_extend16_s(n)>>7
	goto c
l:
	e = aa & 65535
	if e&512 != 0 {
		v = c
		goto g
	}
	u = Z + 25593970
	if e&16 != 0 {
		goto T
	}
	ab = 0
U:
	if ab == 0 {
		goto V
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[102]))))
	ad = 0
	if e&256 == ad {
		goto W
	}
	ae = u + ac<<2
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+2)))
	F = aD<<16 | aE
X:
	if e&1024 != 0 {
		goto Y
	}
	af = F
Z:
	h = c + af
	goto c
D:
	h = 305
	goto c
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ag)%32))^int64(int32(-1)))&e)+uint32(_consts[102]))))
	if e&256 == 0 {
		goto aa
	}
	ai = u + ah<<2
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2)))
	v = aG<<16 | aH
	goto g
ab:
	if e&1 == 0 {
		v = c
		goto g
	}
	ag = 0
	goto n
T:
	ab = n & 2
	goto U
V:
	if e&2 == 0 {
		goto ab
	}
	ag = 1
	goto n
W:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u+ac<<1))))
	F = aC
	goto X
Y:
	af = ad - F
	goto Z
aa:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(u+ah<<1))))
	h = aF
	goto c
}
func Fn10705(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, e, t, k, g, l, f, n, o, u, v, p, q, w, x int32
	var d, h, r, i, s int32
	_ = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25907752
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if j != 0 {
			e = j
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				t = *(*int32)(unsafe.Add(a, uint32(e)+64))
				*(*int32)(unsafe.Add(a, uint32(e)+64)) = t - 1
				k = *(*int32)(unsafe.Add(a, uint32(e)+8))
				if k != 0 {
					e = k
					continue
				}
				break
				break
			}
		} else {
		}
		g = *(*int32)(unsafe.Add(a, uint32(c)+8))
		l = 0
		if base.B2i32(g == l)|base.B2i32(g == 25542640) == l {
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)+16))
		n = 0
		if base.B2i32(f == 25542640)|base.B2i32(f == n)|base.B2i32(f == c+20) == n {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		o = 0
		*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
		u = *(*int32)(unsafe.Add(a, uint32(c)+96))
		if base.B2i32(c == 25542640)|base.B2i32(u != 19700503) != 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(c)+100))
			if v != 19641227 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if p != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, p)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	} else {
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if q != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, q)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	} else {
	}
	m.StepsLeft = b - 1
	w = Fn10685(m, l0+56)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if x != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if d == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)+8))
			r = 0
			if base.B2i32(h == r)|base.B2i32(h == 25542640) == r {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(d)+4))
			s = 0
			if base.B2i32(i == s)|base.B2i32(i == 25542640) == s {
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
func Fn10719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, U, V, W, i, j, A, f, B, X, C, c, D, Y, E, Z int32
	var d, aa, ab, k, q, r, ac, F, g, G, s, t, ad, ae, u, l int32
	var H, I, J, K, af, e, ag, n, v, w, ah, L, h, N, x, y int32
	var ai, aj, z, o, O, P, Q, R, S, ak int32
	var T int64
	p = 0
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p < U {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if V != 0 {
		goto a
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(W)
	i = p
	j = p
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	if A != 0 {
		goto m
	}
	if 5 < uint32(j) {
		goto a
	}
n:
	i = i + 4
	j = j + 1
	goto l
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	f = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(B)
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	C = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if C == B {
		goto p
	}
	d = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aa {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab <= 0 {
		goto r
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < af {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ag <= 0 {
		goto s
	}
b:
	if 5 < uint32(j) {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ak <= 0 {
		goto n
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	c = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Z {
		goto d
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = c
	d = c
	goto q
t:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857440
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = T
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if D < Y {
		goto d
	}
	m.StepsLeft = b - 1
	E = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	if E == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	goto d
i:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if S == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K+I<<2))) = A
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = H
	J = H + 1
	K = l
	goto j
r:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k <= -2 {
		goto e
	}
	q = k + 1
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < r {
		goto v
	}
	if 1073741824 <= r {
		goto e
	}
	F = r << 1
	if q < F {
		goto w
	}
	g = q
x:
	if 536870912 <= uint32(g) {
		goto e
	}
	G = g << 2
	s = 25542640
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == s {
		goto y
	}
	if g == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	ae = Fn1064(m, t, G)
	a = m.M
	b = m.StepsLeft
	u = ae
A:
	if u != 0 {
		l = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto c
v:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = k
	J = q
	K = ac
	goto j
w:
	g = F
	goto x
y:
	if g == 0 {
		l = s
		goto f
	}
	m.StepsLeft = b - 1
	ad = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	u = ad
	goto A
z:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	l = s
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(R+P<<2))) = f
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = O
	Q = O + 1
	R = o
	goto k
s:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n <= -2 {
		goto g
	}
	v = n + 1
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n < w {
		goto B
	}
	if 1073741824 <= w {
		goto g
	}
	L = w << 1
	if v < L {
		goto C
	}
	h = v
D:
	if 536870912 <= uint32(h) {
		goto g
	}
	N = h << 2
	x = 25542640
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == x {
		goto E
	}
	if h == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aj = Fn1064(m, y, N)
	a = m.M
	b = m.StepsLeft
	z = aj
G:
	if z != 0 {
		o = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
B:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = n
	Q = v
	R = ah
	goto k
C:
	h = L
	goto D
E:
	if h == 0 {
		o = x
		goto h
	}
	m.StepsLeft = b - 1
	ai = Fn1061(m, N)
	a = m.M
	b = m.StepsLeft
	z = ai
	goto G
F:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	o = x
	goto h
}
func Fn10768(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, G, r, H, I, J, K, L, s, N, t, O, e, f, P, g int32
	var u, Q, v, R, w, x, h, i, j, y, z, A, k, B, l, S int32
	var T, U, V, W, X, n, Y, Z, aa, o, p, q, C, D, c int32
	var E, F float64
	d = 0
	if l0 == l1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 4
	H = *(*int32)(unsafe.Add(a, uint32(G-r)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J-r)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if I != L {
		goto d
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if s&1 != 0 {
		goto e
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if t&1 != 0 {
		c = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = base.I32_extend16_s(s)
	if e < 0 {
		goto f
	}
	f = e >> 5
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.I32_extend16_s(t)
	if g < 0 {
		goto h
	}
	u = g >> 5
i:
	if f != u {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e&2 != 0 {
		goto j
	}
	v = Q
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g&2 != 0 {
		goto l
	}
	w = R
m:
	x = f << 1
	h = 0
	if x == h {
		l = h
		goto b
	}
	i = v
	j = w
	y = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z == A {
		goto o
	}
	l = z - A
b:
	if l != 0 {
		c = d
		goto a
	}
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if S != T {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if U != V {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if W != X {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if n != Y {
		c = d
		goto a
	}
	if n <= 0 {
		c = 1
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = aa
	p = Z
	q = n - 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*float64)(unsafe.Add(a, uint32(o)))
	F = *(*float64)(unsafe.Add(a, uint32(p)))
	C = base.F64_eq(E, F)
	if base.F64_ne(E, F) != 0 {
		c = C
		goto a
	}
	D = 8
	if q != 0 {
		o = o + D
		p = p + D
		q = q - 1
		goto t
	}
	c = C
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b
	return 0
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N&1 != 0 {
		goto p
	}
	m.StepsLeft = b
	return 0
f:
	f = O
	goto g
h:
	u = P
	goto i
j:
	v = l0 + 10
	goto k
l:
	w = l1 + 10
	goto m
o:
	k = 1
	B = y - k
	if B != 0 {
		i = i + k
		j = j + k
		y = B
		goto n
	}
	l = h
	goto b
q:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b
	return 0
}
func Fn10790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, r, h, s, i, f, j, t, u, v, c, d, w, e, k, p int32
	var l, q, x, n, y, z, g int32
	o = 0
	r = m.G0
	h = r - 48
	m.G0 = h
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o < s {
		g = o
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	f = Fn8485(m, h+12, l0, i, i, i)
	a = m.M
	b = m.StepsLeft
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
e:
	d = 0
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25543456
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if w != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = 0
	if base.B2i32(k == p)|base.B2i32(k == 25542640) == p {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = 0
	if base.B2i32(l == q)|base.B2i32(l == 25542640) == q {
		goto l
	}
m:
	if e == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
c:
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x <= 0 {
		goto n
	}
	n = 0
	if d == n {
		g = n
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	g = n
a:
	m.G0 = h + 48
	m.StepsLeft = b
	return g
d:
	t = *(*int32)(unsafe.Add(a, uint32(j+l2<<2)))
	m.StepsLeft = b - 1
	u = Fn9670(m, f, t, l3)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < v {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
h:
	if 3 <= uint32(l2) {
		goto b
	}
	j = 25885968
	goto d
g:
	if 3 <= uint32(l2) {
		goto b
	}
	j = 25885956
	goto d
f:
	if 3 <= uint32(l2) {
		goto b
	}
	j = 25885944
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25885352
	d = c
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	g = d
	goto a
}
func Fn10896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, n, o, p, Z, aa, q, ab, g, ac, ad, r, A, ae int32
	var af, s, t, ag, ah, B, ai, C, aj, c, D, ak, al, E, am, F int32
	var G, an, H, ao, d, ap, aq, ar, as, at, au, I, av, aw, ax, J int32
	var u, ay, az, v, aA, h, aB, aC, w, K, aD, aE, x, y, aF, aG int32
	var L, aH, N, aI, e, O, aJ, aK, P, aL, Q, R, aM, S, aN, f int32
	var aO, aP, aQ, aR, aS, aT, T, aU, aV, aW, U, V, aX, i, k, aY int32
	var z, aZ, a0, W, l int32
	_, _ = af, aE
	if l3 != 0 {
		goto e
	}
	V = 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = aX + V
	k = l2 + V
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	z = base.B2i32(aY == 0)
	if z|base.B2i32(l1 == i) != 0 {
		l = z
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	W = 1
	if aZ == a0 {
		i = i + W
		k = k + W
		goto f
	}
	l = z
a:
	m.StepsLeft = b
	return l
e:
	j = l2 + 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = base.B2i32(X == 0)
	if o|base.B2i32(l1 == n) != 0 {
		l = o
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= p {
		goto h
	}
	J = p
i:
	u = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= u {
		goto j
	}
	U = u
k:
	if J == U {
		j = j + 1
		goto g
	}
	l = o
	goto a
h:
	Z = base.AtomicLoad32_8u(m, int32(25959636), int32(0))
	if Z&1 != 0 {
		goto b
	}
	aa = 25959636
	q = 0
	ab = m.G0
	g = ab - 32
	m.G0 = g
	ac = base.AtomicLoad32_8u(m, aa, q)
	if ac == q {
		goto l
	}
	B = q
m:
	m.G0 = g + 32
	if B == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ai = Fn801(m)
	a = m.M
	b = m.StepsLeft
	C = 25946928
	aj = m.G0
	c = aj - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[4]))))
	if ak != -1 {
		goto n
	}
o:
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	E = al - 1
	am = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(E) < uint32((am-F)>>2) {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = *(*int32)(unsafe.Add(a, _consts[104]))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, I, p)
	a = m.M
	b = m.StepsLeft
	J = ax
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, g+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	ad = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto s
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if r&2 != 0 {
		goto t
	}
	t = r
u:
	if t != 1 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	ah = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto r
	}
	B = base.B2i32(t != 1)
	goto m
t:
	A = r
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = A | 4
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(ae)
	m.StepsLeft = b - 1
	af = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if s&2 != 0 {
		A = s
		goto x
	}
	t = s
	goto u
v:
	ag = 2
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(ag)
	goto w
y:
	*(*int32)(unsafe.Add(a, _consts[104])) = G
	an = 25959636
	H = 0
	ao = m.G0
	d = ao - 48
	m.G0 = d
	ap = 1
	base.AtomicStore32_8(m, an, H, ap)
	m.StepsLeft = b - 1
	aq = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aq == H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, C, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto o
A:
	m.G0 = c + 16
	goto y
p:
	G = *(*int32)(unsafe.Add(a, uint32(F+E<<2)))
	if G != 0 {
		goto A
	}
	goto q
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	as = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(as)
	m.StepsLeft = b - 1
	at = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto C
	}
	if ar&4 != 0 {
		goto D
	}
E:
	m.G0 = d + 48
	goto b
D:
	m.StepsLeft = b - 1
	au = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto B
	}
	goto E
j:
	ay = base.AtomicLoad32_8u(m, int32(25959636), int32(0))
	if ay&1 != 0 {
		goto c
	}
	az = 25959636
	v = 0
	aA = m.G0
	h = aA - 32
	m.G0 = h
	aB = base.AtomicLoad32_8u(m, az, v)
	if aB == v {
		goto F
	}
	L = v
G:
	m.G0 = h + 32
	if L == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aH = Fn801(m)
	a = m.M
	b = m.StepsLeft
	N = 25946928
	aI = m.G0
	e = aI - 16
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[4]))))
	if aJ != -1 {
		goto H
	}
I:
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	P = aK - 1
	aL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(P) < uint32((aL-Q)>>2) {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = *(*int32)(unsafe.Add(a, _consts[104]))
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, T, u)
	a = m.M
	b = m.StepsLeft
	U = aW
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, h+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	aC = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto M
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if w&2 != 0 {
		goto N
	}
	y = w
O:
	if y != 1 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	aG = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto L
	}
	L = base.B2i32(y != 1)
	goto G
N:
	K = w
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = K | 4
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(aD)
	m.StepsLeft = b - 1
	aE = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if x&2 != 0 {
		K = x
		goto R
	}
	y = x
	goto O
P:
	aF = 2
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(aF)
	goto Q
S:
	*(*int32)(unsafe.Add(a, _consts[104])) = R
	aM = 25959636
	S = 0
	aN = m.G0
	f = aN - 48
	m.G0 = f
	aO = 1
	base.AtomicStore32_8(m, aM, S, aO)
	m.StepsLeft = b - 1
	aP = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aP == S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.StepsLeft = b - 1
	Fn605(m, N, e+8, 186)
	a = m.M
	b = m.StepsLeft
	goto I
U:
	m.G0 = e + 16
	goto S
J:
	R = *(*int32)(unsafe.Add(a, uint32(Q+P<<2)))
	if R != 0 {
		goto U
	}
	goto K
V:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	aR = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(aR)
	m.StepsLeft = b - 1
	aS = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto W
	}
	if aQ&4 != 0 {
		goto X
	}
d:
	m.G0 = f + 48
	goto c
X:
	m.StepsLeft = b - 1
	aT = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto V
	}
	goto d
	goto d
}
func Fn11044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, h, q, r, s, A, f, g, i, t, c, d, e, u, j, k int32
	var v, w, x, l, n, y, z, o int32
	var B, C int64
	if l1 != 1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == l0+16 {
		c = f
		d = l2
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		c = f
		d = 1
		goto a
	}
	if 134217727 < uint32(g) {
		goto f
	}
	i = 1
	t = g << 4
	c = f
	d = g<<(uint(i)%32) | base.B2i32(7 < uint32(i<<(uint(0-base.I32_clz(t-i))%32)-t))
a:
	m.StepsLeft = a - 1
	e = Fn1061(m, d<<3)
	b = m.M
	a = m.StepsLeft
	if l0+16 == c {
		goto g
	}
	if e == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if x != 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	o = 1
d:
	m.StepsLeft = a
	return o
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = l1 + p
	if base.B2i32(uint32(h) < uint32(p))|base.B2i32(134217727 < uint32(h)) != 0 {
		o = 0
		goto d
	}
	q = 0
	r = 3
	s = (q - base.I32_clz(h<<(uint(r)%32)-1)) & 31
	if uint32(s) < uint32(r) {
		o = q
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = A
	d = int32(uint32(int32(1)<<(uint(s)%32)) >> 3)
	goto a
f:
	m.StepsLeft = a
	return 0
g:
	if e == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if u == 0 {
		goto c
	}
	j = c
	k = e
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int64)(unsafe.Add(b, uint32(j)))
	*(*int64)(unsafe.Add(b, uint32(k))) = B
	v = 8
	w = j + v
	if uint32(w) < uint32(c+u<<3) {
		j = w
		k = k + v
		goto k
	}
	goto c
j:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
i:
	l = e
	n = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int64)(unsafe.Add(b, uint32(n)))
	*(*int64)(unsafe.Add(b, uint32(l))) = C
	y = 8
	z = n + y
	if uint32(z) < uint32(c+x<<3) {
		l = l + y
		n = z
		goto l
	}
	goto b
	goto b
}
func Fn11093(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, k, v, w, l, c, F, x, G, H, e, g, y, n, I int32
	var o, p, J, K, L, N, O, P, Q, R, h, q, S, r, z, T int32
	var A, i, B, s, U, t, V, W, X, Y, Z, aa, ab, ac, j, u int32
	var C, D, E int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == l0+16 {
		e = l1
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto k
	}
	if uint32(f) <= 268435455 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&1 != 0 {
		goto m
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+74)) = uint8(H)
	m.StepsLeft = b
	return 0
a:
	if l0+16 == d {
		goto n
	}
	i = e << 2
	m.StepsLeft = b - 1
	B = Fn1064(m, d, i)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		C = B
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s&1 == 0 {
		goto o
	}
	t = s & -2
	V = *(*int32)(unsafe.Add(a, uint32(t)+112))
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+968))
	if Z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, V+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = 1
	goto a
l:
	k = 1
	v = 3
	w = f << (uint(v) % 32)
	e = f<<(uint(k)%32) | base.B2i32(uint32(v) < uint32(k<<(uint(0-base.I32_clz(w-k))%32)-w))
	goto a
m:
	c = l & -2
	if c != 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return 0
s:
	F = *(*int32)(unsafe.Add(a, uint32(c)+160))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = F + x
	m.StepsLeft = b - 1
	Fn1069(m, c, 129, 0)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = G - x
	goto t
g:
	m.StepsLeft = b
	return E
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	E = 1
	goto g
n:
	g = e << 2
	m.StepsLeft = b - 1
	y = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto u
	}
	r = y
	z = d
v:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = T << 2
	if A != 0 {
		goto w
	}
x:
	D = r
	goto h
u:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&1 == 0 {
		goto y
	}
	o = 0
	p = n & -2
	J = *(*int32)(unsafe.Add(a, uint32(p)+112))
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+112))
	O = *(*int32)(unsafe.Add(a, uint32(N)+968))
	if O != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, J+832)
	a = m.M
	b = m.StepsLeft
	switch o {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
y:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+73)) = uint8(I)
	m.StepsLeft = b
	return 0
C:
	if q == 0 {
		E = o
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = q
	z = S
	goto v
i:
	goto C
c:
	q = 0
	goto i
d:
	if h != 0 {
		q = h
		goto i
	}
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, p)
	a = m.M
	b = m.StepsLeft
	goto c
z:
	m.StepsLeft = b - 1
	R = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	h = R
	goto d
B:
	m.StepsLeft = b - 1
	Q = Fn1064(m, o, g)
	a = m.M
	b = m.StepsLeft
	h = Q
	goto d
A:
	m.StepsLeft = b - 1
	P = Fn1063(m, g, 1)
	a = m.M
	b = m.StepsLeft
	h = P
	goto d
w:
	base.MemoryCopy(m, r, z, A)
	goto x
f:
	D = C
	goto h
o:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+73)) = uint8(U)
	m.StepsLeft = b
	return 0
D:
	if u != 0 {
		C = u
		goto f
	}
	m.StepsLeft = b
	return 0
j:
	goto D
b:
	u = 0
	goto j
e:
	if j != 0 {
		u = j
		goto j
	}
	if t == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, t)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	m.StepsLeft = b - 1
	ac = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	j = ac
	goto e
r:
	m.StepsLeft = b - 1
	ab = Fn1064(m, d, i)
	a = m.M
	b = m.StepsLeft
	j = ab
	goto e
q:
	m.StepsLeft = b - 1
	aa = Fn1063(m, i, 1)
	a = m.M
	b = m.StepsLeft
	j = aa
	goto e
}
func Fn11107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, d, j, k, ab, ac, ad, w, ae, x, l, af, y, f, ag, z int32
	var A, B, i, C, n, o, D, E, F, G, H, I, J, p, q, r int32
	var K, L, s, N, ah, ai, aj, O, ak, c, al, P, Q, am, an, R int32
	var t, S, ao, T, ap, aq, ar, as, e, U, V, g int32
	var u, W, X, Y, at, h, au, av, Z, v int64
	aa = m.G0
	d = aa - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	j = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(base.B2i32(u == -506806140923))
	if u&-4294967296 != -498216206336 {
		goto e
	}
	k = base.I32_wrap_i64(u)
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if l5 == ad {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if ai&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn5044(m, l0, l4, l3, d+12)
	a = m.M
	b = m.StepsLeft
	g = aj
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
j:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = d + 12
	ak = m.G0
	c = ak - 32
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	P = al - 16
	Z = *(*int64)(unsafe.Add(a, uint32(P)))
	if Z&-4294967296 == -498216206336 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	t = Fn6416(m, l0, 1, P, 25355324)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	g = 0
	goto b
i:
	if l1 != 0 {
		goto m
	}
	w = 8637704
n:
	W = *(*int64)(unsafe.Add(a, uint32(w)))
	X = W & -4294967296
	if X == -498216206336 {
		goto f
	}
	if X == -485331304448 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	g = 1
	goto b
f:
	Y = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if Y&-4294967296 == -523986010112 {
		goto d
	}
	x = base.I32_wrap_i64(Y)
	if x == 0 {
		goto d
	}
	if l1 == 0 {
		goto j
	}
	at = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = at
	l = x + 32
	af = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if af == 0 {
		goto q
	}
	h = *(*int64)(unsafe.Add(a, uint32(d+24)))
	y = base.I32_wrap_i64(h)
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if h&-4294967296 == -485331304448 {
		goto r
	}
	z = -1640531527
	A = (base.I32_wrap_i64(int64(uint64(h)>>32)) ^ base.I32_rotl(y*z, int32(5))) * z
s:
	B = A * -1640531527
	if uint32(B) <= 1 {
		goto t
	}
	i = B & -2
u:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	n = int32(uint32(i) >> (uint(C) % 32))
	o = *(*int32)(unsafe.Add(a, uint32(f+n<<2)))
	if o == 0 {
		goto g
	}
	D = 32 - C
	if f != 0 {
		goto v
	}
	E = 0
w:
	F = f + E<<2
	if i == o&-2 {
		goto x
	}
y:
	G = -1
	H = int32(int64(G<<(uint(D)%32)) ^ int64(G))
	I = H & (n + 1)
	J = *(*int32)(unsafe.Add(a, uint32(f+I<<2)))
	if J == 0 {
		goto g
	}
	p = 2
	q = J
	r = I
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == q&-2 {
		goto A
	}
B:
	K = (p + r) & H
	L = *(*int32)(unsafe.Add(a, uint32(f+K<<2)))
	if L != 0 {
		p = p + 1
		q = L
		r = K
		goto z
	}
g:
	s = 0
h:
	N = base.B2i32(1 < uint32(s))
C:
	if N == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075519
	g = 1
	goto b
m:
	w = j
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(W))+4))
	if ae != -2 {
		goto f
	}
	goto p
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	g = 1
	goto b
q:
	N = 0
	goto C
r:
	ag = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = ag
	goto s
t:
	i = -2
	goto u
v:
	E = int32(1) << (uint(D) % 32)
	goto w
x:
	au = *(*int64)(unsafe.Add(a, uint32(F+n<<4)))
	if au == h {
		s = o
		goto h
	}
	goto y
A:
	av = *(*int64)(unsafe.Add(a, uint32(F+r<<4)))
	if av == h {
		s = q
		goto h
	}
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	S = Fn5683(m, l0, Q, c+28)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto E
	}
F:
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	if U == V {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	Q = base.I32_wrap_i64(Z)
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	R = *(*int32)(unsafe.Add(a, uint32(an)))
	if base.B2i32(R == 25515568)|base.B2i32(R == 25515592) != 0 {
		goto D
	}
	goto l
E:
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	v = *(*int64)(unsafe.Add(a, uint32(ao-8)))
	if 18446743528248705024 <= uint64(v) {
		goto G
	}
	T = 0
H:
	switch T {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto I
	case 6:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	case 12:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto F
K:
	e = 8477382
	goto a
L:
	e = 8534366
	goto a
M:
	ap = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v))))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	e = as
	goto a
N:
	e = 8411591
	goto a
P:
	e = 8479425
	goto a
O:
	e = 8493787
	goto a
I:
	e = 8480040
	goto a
J:
	e = 8529440
	goto a
G:
	T = base.I32_wrap_i64(int64(uint64(v)>>32)) & 15
	goto H
}
func Fn11128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, h, q, r, s, B, f, g, i, t, u, c, d, e, v, j int32
	var k, C, w, x, y, l, n, D, z, A, o int32
	if l1 != 1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == l0+12 {
		c = f
		d = l2
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		c = f
		d = 1
		goto a
	}
	if 268435455 < uint32(g) {
		goto f
	}
	i = 1
	t = 3
	u = g << (uint(t) % 32)
	c = f
	d = g<<(uint(i)%32) | base.B2i32(uint32(t) < uint32(i<<(uint(0-base.I32_clz(u-i))%32)-u))
a:
	m.StepsLeft = a - 1
	e = Fn1061(m, d<<2)
	b = m.M
	a = m.StepsLeft
	if l0+12 == c {
		goto g
	}
	if e == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if y != 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	o = 1
d:
	m.StepsLeft = a
	return o
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = l1 + p
	if base.B2i32(uint32(h) < uint32(p))|base.B2i32(268435455 < uint32(h)) != 0 {
		o = 0
		goto d
	}
	q = 0
	r = 2
	s = (q - base.I32_clz(h<<(uint(r)%32)-1)) & 31
	if uint32(s) < uint32(r) {
		o = q
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = B
	d = int32(uint32(int32(1)<<(uint(s)%32)) >> 2)
	goto a
f:
	m.StepsLeft = a
	return 0
g:
	if e == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if v == 0 {
		goto c
	}
	j = c
	k = e
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(k))) = C
	w = 4
	x = j + w
	if uint32(x) < uint32(c+v<<2) {
		j = x
		k = k + w
		goto k
	}
	goto c
j:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
i:
	l = e
	n = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(l))) = D
	z = 4
	A = n + z
	if uint32(A) < uint32(c+y<<2) {
		l = l + z
		n = A
		goto l
	}
	goto b
	goto b
}
