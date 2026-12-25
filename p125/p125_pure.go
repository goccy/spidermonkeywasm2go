//go:build !arm64 && !amd64

package p125

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p124"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn62(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, t, N, O, P, Q, u, R, v, i, w, x, y int64
	var S, c, z, A, B, C, g, T, n, U, V, p, q, W, X, D int32
	var j, Y, d, Z, aa, ab, ac, ad, ae, k, E, F, af, ag, r, l int32
	var G, H, ah, f, ai, aj, ak, I, e, s, J, K, L int32
	_, _ = P, Y
	h = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	z = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	A = l0
	B = z
	o = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) <= uint32(A) {
		goto c
	}
	C = 16
	g = c + C
	T = m.G0
	n = T - C
	m.G0 = n
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(V) <= uint32(U) {
		q = 0
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn33(m, g, n+8)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		q = p
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(n)+8))
	N = int64(uint64(t) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(N)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = base.I32_wrap_i64(t) & 7
	q = p
d:
	m.G0 = n + 16
	if q == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if W == 1 {
		goto f
	}
	d = c + 16
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch Z {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	case 5:
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = ae
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	E = k
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(F) < uint32(E) {
		goto l
	}
m:
	u = o
n:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = ag
	B = af
	o = u
	goto e
o:
	r = base.I32_wrap_i64(o)
	if r == 0 {
		i = h
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	if l == 0 {
		i = h
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if G == 0 {
		i = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ah = m.G0
	f = ah - 16
	m.G0 = f
	if H != 0 {
		goto p
	}
	v = 0
q:
	m.G0 = f + 16
	i = v
b:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = w
	e = c + 4
	if base.B2i32(i == w) == I {
		goto r
	}
s:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	x = base.I64_extend_i32_u(J) | base.I64_extend_i32_u(s)<<32
u:
	y = x
v:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L != 0 {
		goto w
	}
x:
	m.G0 = c + 32
	m.StepsLeft = b
	return y
c:
	goto o
f:
	X = m.G0
	D = 16
	j = X - D
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = b - 1
	Y = Fn33(m, g, j+8)
	a = m.M
	b = m.StepsLeft
	O = *(*int64)(unsafe.Add(a, uint32(j)+8))
	m.G0 = j + D
	u = O
	goto n
j:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	k = ad + 4
	goto a
i:
	m.StepsLeft = b - 1
	Q = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	k = ac + base.I32_wrap_i64(Q)
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	k = ab + 8
	goto a
g:
	m.StepsLeft = b - 1
	P = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aa
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 52
	ai = *(*int32)(unsafe.Add(a, uint32(l)+52))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(H) | -498216206336
	m.StepsLeft = b - 1
	R = Fn81(m, l, f+8)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	v = R
	goto q
r:
	m.StepsLeft = b - 1
	Fn34(m, e, 1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn35(m, e, i)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	if s == 0 {
		x = 0
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	K = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	y = 0
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto x
}
func Fn75(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, l, t, J, K, L, N, u, v, w int64
	var O, c, x, y, z, A, f, P, i, Q, R, n, o, S, T, B int32
	var g, U, d, V, W, X, Y, Z, aa, h, C, D, ab, ac, j, E int32
	var p, k, F, q, e, r, G, H, I int32
	_, _ = L, U
	s = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	x = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	y = l0
	z = x
	l = s
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(y) {
		goto b
	}
	A = 16
	f = c + A
	P = m.G0
	i = P - A
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(R) <= uint32(Q) {
		o = 0
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn33(m, f, i+8)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		o = n
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(i)+8))
	J = int64(uint64(t) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(J)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_wrap_i64(t) & 7
	o = n
c:
	m.G0 = i + 16
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if S == 1 {
		goto e
	}
	d = c + 16
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch V {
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
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = aa
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	C = h
j:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(D) < uint32(C) {
		goto k
	}
l:
	u = l
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = ac
	z = ab
	l = u
	goto d
n:
	if l == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	k = c + 4
	F = 8507687
	m.StepsLeft = b - 1
	q = Fn1018(m, F)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto p
	}
q:
	e = k
r:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	v = base.I64_extend_i32_u(G) | base.I64_extend_i32_u(r)<<32
t:
	w = v
u:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I != 0 {
		goto v
	}
w:
	m.G0 = c + 32
	m.StepsLeft = b
	return w
b:
	goto n
e:
	T = m.G0
	B = 16
	g = T - B
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	U = Fn33(m, f, g+8)
	a = m.M
	b = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + B
	u = K
	goto m
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Z + 4
	goto a
h:
	m.StepsLeft = b - 1
	N = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Y + base.I32_wrap_i64(N)
	goto a
g:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	h = X + 8
	goto a
f:
	m.StepsLeft = b - 1
	L = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	C = W
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	j = c + 4
	E = 8513311
	m.StepsLeft = b - 1
	p = Fn1018(m, E)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto x
	}
y:
	e = j
	goto r
x:
	m.StepsLeft = b - 1
	Fn34(m, j, 15, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn35(m, j, base.I64_extend_i32_u(p))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn46(m, j, E, p)
	a = m.M
	b = m.StepsLeft
	goto y
p:
	m.StepsLeft = b - 1
	Fn34(m, k, 15, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn35(m, k, base.I64_extend_i32_u(q))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn46(m, k, F, q)
	a = m.M
	b = m.StepsLeft
	goto q
s:
	if r == 0 {
		v = 0
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	w = 0
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto w
}
func Fn135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, t, c, b, u, j, v, o, w, p, x, y, z, A, k, B int32
	var C, D, E, g, F, h, G, q, H, i, r, s, I, l, J, K int32
	var L, n, N, O, P, Q, R int32
	var e int64
	_ = G
	f = 0
	t = m.G0
	c = t - 96
	m.G0 = c
	b = c + 32
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+15)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+23)) = 16777217
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	o = v | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(o)
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+37)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967297
	if w != 0 {
		p = 2
	} else {
		p = f
	}
	x = o&249 | p
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+118)))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if z == 1 {
		A = 4
		*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(A)
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if k != 0 {
		B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+48)))
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(B)
		C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+66)))
		*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(C)
	} else {
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+117)))
	if D&1 != 0 {
		E = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(E)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(g)
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	G = base.B2i32(h < g)
	if h < g {
		q = F
	} else {
		q = h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < g {
		i = H
	} else {
		i = l1
	}
	if i != 0 {
		r = q
	} else {
		r = 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	if i != 0 {
		s = i
	} else {
		s = 8637777
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+52))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	n = c + 20
	m.StepsLeft = d - 1
	N = Fn6451(m, L, b, n, c+8)
	a = m.M
	d = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if Q == 1 {
		R = *(*int32)(unsafe.Add(a, uint32(n)))
		m.StepsLeft = d - 1
		Fn1062(m, R)
		a = m.M
		d = m.StepsLeft
	} else {
	}
	m.G0 = c + 96
	m.StepsLeft = d
	return N
}
func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, o, c, p, q, Y, h, Z, A, aa, B, ab, i, ac, C, ad int32
	var D, E, ae, e, af, F, ag, d, ah, r, g, ai, aj, ak, G, H int32
	var I, j, J, s, K, L, N, t, u, al, O, am, an, ao, ap, v int32
	var aq, w, P, f, ar, k, as, l, at, x, au, av, aw, Q, R, y int32
	var z, ax, S, ay, n, T, U, V, az, aA int32
	var W int64
	_, _, _ = Z, ac, as
	X = m.G0
	o = X - 16
	m.G0 = o
	c = o + 4
	p = 256
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	q = Fn10869(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + q
	m.StepsLeft = b - 1
	Fn157(m, c, p)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	Z = base.B2i32(h < 0)
	if h < 0 {
		goto c
	}
	A = l0
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h < 0 {
		goto e
	}
	B = h
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	ac = base.B2i32(i < 0)
	if i < 0 {
		goto g
	}
	C = l1
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i < 0 {
		goto i
	}
	D = i
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	e = m.Env.Go_host_call(m, A, B, C, D, int64(0), E, ae-E)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto k
	}
l:
	ay = m.G0
	n = ay - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	T = n + 12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		goto m
	}
n:
	m.G0 = n + 16
	m.G0 = o + 16
	m.StepsLeft = b
	return base.B2i32(e != 0)
c:
	A = Y
	goto d
e:
	B = aa
	goto f
g:
	C = ab
	goto h
i:
	D = ad
	goto j
k:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(af-F) < uint32(e) {
		goto o
	}
	v = F
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aq)
	w = 1
	P = v + w
	f = e - w
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = int32(*(*int8)(unsafe.Add(a, uint32(l3)+11)))
	as = base.B2i32(k < 0)
	if k < 0 {
		goto q
	}
	l = 10
r:
	if uint32(f) <= uint32(l) {
		goto s
	}
	if uint32(f) < 2147483639 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	g = ah - r
	if uint32(g) < uint32(e) {
		goto u
	}
	if uint32(g) <= uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + r
a:
	m.G0 = d + 16
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	m.Env.Go_host_result(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	v = ap
	goto p
u:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(e) <= uint32(ai-r) {
		goto v
	}
	if e < 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	G = aj - ak
	H = G << 1
	if uint32(e) < uint32(H) {
		goto x
	}
	I = e
y:
	if 1073741823 <= uint32(G) {
		goto z
	}
	j = I
A:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(d))) = W
	if j != 0 {
		goto B
	}
	s = 0
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + s
	K = g + s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	L = e - g
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = L
	u = N
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L + N
	m.StepsLeft = b - 1
	Fn158(m, c, d)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	m.StepsLeft = b - 1
	Fn157(m, c, e-g)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	I = H
	goto y
z:
	j = 2147483647
	goto A
B:
	m.StepsLeft = b - 1
	J = Fn10869(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	s = J
	goto C
E:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(al)
	O = 1
	t = t - O
	u = u + O
	goto D
b:
	goto l
q:
	l = ar&2147483647 - w
	goto r
s:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < 0 {
		goto F
	}
	x = l3
G:
	if f != 0 {
		goto H
	}
I:
	au = int32(*(*int8)(unsafe.Add(a, uint32(l3)+11)))
	if au < 0 {
		goto J
	}
	av = f & 127
	*(*uint8)(unsafe.Add(a, uint32(l3)+11)) = uint8(av)
K:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(f+x))) = uint8(aw)
	goto b
F:
	x = at
	goto G
H:
	base.MemoryCopy(m, x, P, f)
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	goto K
t:
	Q = l << 1
	if uint32(Q) < uint32(f) {
		goto L
	}
	R = Q
M:
	if 1073741811 < uint32(l) {
		goto N
	}
	y = R&2147483640 + 8
O:
	m.StepsLeft = b - 1
	z = Fn909(m, y)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f != 0 {
		goto P
	}
Q:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(S)
	if k < S {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = y | -2147483648
	goto b
L:
	R = f
	goto M
N:
	y = 2147483640
	goto O
P:
	base.MemoryCopy(m, z, P, f)
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto S
m:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = V
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, o, d, e, h, c, p, i, j, k, f, l, q int32
	n = m.G0
	g = n - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if d < 0 {
		e = o
	} else {
		e = d
	}
	if uint32(l2) <= uint32(e) {
		h = e - l2
		if uint32(h) < uint32(l3) {
			c = h
		} else {
			c = l3
		}
		if 2147483639 <= uint32(c) {
			m.StepsLeft = b - 1
			Fn155(m, 8493326)
			a = m.M
			b = m.StepsLeft
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l1)))
			if uint32(c) <= 10 {
				*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(c)
				f = l0
			} else {
				i = 2147483640
				j = c & i
				m.StepsLeft = b - 1
				k = Fn909(m, j+8)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j - i
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				*(*int32)(unsafe.Add(a, uint32(l0))) = k
				f = k
			}
			if c != 0 {
				if d < 0 {
					l = p
				} else {
					l = l1
				}
				base.MemoryCopy(m, f, l+l2, c)
			} else {
			}
			q = 0
			*(*uint8)(unsafe.Add(a, uint32(f+c))) = uint8(q)
			m.G0 = g + 16
			m.StepsLeft = b
			return
		}
	} else {
		m.StepsLeft = b - 1
		Fn169(m, 8493326)
		a = m.M
		b = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn248(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, d, l, C, D, n, o, p, q, e, r, E int32
	var F, s, t, u, f, v, G, H, w, x, y, z, g, A, I, J int32
	var B int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h == -2147483647 {
	} else {
		c = l0 + 48
		i = *(*int32)(unsafe.Add(b, uint32(c)))
		if i == -2147483647 {
		} else {
			if i == -2147483648 {
			} else {
				j = *(*int32)(unsafe.Add(b, uint32(c)+4))
				k = *(*int32)(unsafe.Add(b, uint32(c)+8))
				if k != 0 {
					d = j
					l = k
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						C = *(*int32)(unsafe.Add(b, uint32(d)))
						if C != 0 {
							D = *(*int32)(unsafe.Add(b, uint32(d+4)))
							m.StepsLeft = a - 1
							Fn1062(m, D)
							b = m.M
							a = m.StepsLeft
						} else {
						}
						n = l - 1
						if n != 0 {
							d = d + 24
							l = n
							continue
						}
						break
						break
					}
				} else {
				}
				if i == 0 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, j)
					b = m.M
					a = m.StepsLeft
				}
			}
			o = *(*int32)(unsafe.Add(b, uint32(c)+24))
			if o == -2147483648 {
			} else {
				p = *(*int32)(unsafe.Add(b, uint32(c)+28))
				q = *(*int32)(unsafe.Add(b, uint32(c)+32))
				if q != 0 {
					e = p
					r = q
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						E = *(*int32)(unsafe.Add(b, uint32(e)))
						if E != 0 {
							F = *(*int32)(unsafe.Add(b, uint32(e+4)))
							m.StepsLeft = a - 1
							Fn1062(m, F)
							b = m.M
							a = m.StepsLeft
						} else {
						}
						s = r - 1
						if s != 0 {
							e = e + 24
							r = s
							continue
						}
						break
						break
					}
				} else {
				}
				if o == 0 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, p)
					b = m.M
					a = m.StepsLeft
				}
			}
		}
		if h == -2147483648 {
		} else {
			t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
			u = *(*int32)(unsafe.Add(b, uint32(l0)+32))
			if u != 0 {
				f = t
				v = u
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					G = *(*int32)(unsafe.Add(b, uint32(f)))
					if G != 0 {
						H = *(*int32)(unsafe.Add(b, uint32(f+4)))
						m.StepsLeft = a - 1
						Fn1062(m, H)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					w = v - 1
					if w != 0 {
						f = f + 24
						v = w
						continue
					}
					break
					break
				}
			} else {
			}
			if h == 0 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, t)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	if x == -2147483648 {
	} else {
		y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if z != 0 {
			g = y
			A = z
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				I = *(*int32)(unsafe.Add(b, uint32(g)))
				if I != 0 {
					J = *(*int32)(unsafe.Add(b, uint32(g+4)))
					m.StepsLeft = a - 1
					Fn1062(m, J)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				B = A - 1
				if B != 0 {
					g = g + 24
					A = B
					continue
				}
				break
				break
			}
		} else {
		}
		if x == 0 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, y)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn250(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, p, q, i, j, k, l, d, n, r, s, o int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == -2147483647 {
	} else {
		if e == -2147483648 {
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			if g != 0 {
				c = f
				h = g
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					p = *(*int32)(unsafe.Add(b, uint32(c)))
					if p != 0 {
						q = *(*int32)(unsafe.Add(b, uint32(c+4)))
						m.StepsLeft = a - 1
						Fn1062(m, q)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					i = h - 1
					if i != 0 {
						c = c + 24
						h = i
						continue
					}
					break
					break
				}
			} else {
			}
			if e == 0 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, f)
				b = m.M
				a = m.StepsLeft
			}
		}
		j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
		if j == -2147483648 {
		} else {
			k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
			l = *(*int32)(unsafe.Add(b, uint32(l0)+32))
			if l != 0 {
				d = k
				n = l
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					r = *(*int32)(unsafe.Add(b, uint32(d)))
					if r != 0 {
						s = *(*int32)(unsafe.Add(b, uint32(d+4)))
						m.StepsLeft = a - 1
						Fn1062(m, s)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					o = n - 1
					if o != 0 {
						d = d + 24
						n = o
						continue
					}
					break
					break
				}
			} else {
			}
			if j == 0 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, k)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn287(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, l, n, o, p, q, f, r, g, h, i, d, s, t int32
	var u, v, w, x, y, z, A, e int32
	j = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, 25124712, 12)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	f = 4
	m.StepsLeft = b - 1
	r = Fn253(m, c+8, 25124724, f, c+f, 49)
	a = m.M
	b = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	i = 1
	if h&i|base.B2i32(g != i) != 0 {
		e = g | h
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(r)))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
		if s&128 == 0 {
			t = *(*int32)(unsafe.Add(a, uint32(d)))
			u = *(*int32)(unsafe.Add(a, uint32(d)+4))
			v = *(*int32)(unsafe.Add(a, uint32(u)+12))
			m.StepsLeft = b - 1
			w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 21519902, 2)
			a = m.M
			b = m.StepsLeft
			e = w
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(d)))
			y = *(*int32)(unsafe.Add(a, uint32(d)+4))
			z = *(*int32)(unsafe.Add(a, uint32(y)+12))
			m.StepsLeft = b - 1
			A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 21519899, 1)
			a = m.M
			b = m.StepsLeft
			e = A
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e & 1
}
func Fn290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, l, n, o, p, f, q, g, h, i, d, r, s, t int32
	var u, v, w, x, y, z, e int32
	j = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 25124712, 12)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	f = 4
	m.StepsLeft = b - 1
	q = Fn253(m, c+8, 25124724, f, c+f, 50)
	a = m.M
	b = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	i = 1
	if h&i|base.B2i32(g != i) != 0 {
		e = g | h
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(q)))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
		if r&128 == 0 {
			s = *(*int32)(unsafe.Add(a, uint32(d)))
			t = *(*int32)(unsafe.Add(a, uint32(d)+4))
			u = *(*int32)(unsafe.Add(a, uint32(t)+12))
			m.StepsLeft = b - 1
			v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 21519902, 2)
			a = m.M
			b = m.StepsLeft
			e = v
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(d)))
			x = *(*int32)(unsafe.Add(a, uint32(d)+4))
			y = *(*int32)(unsafe.Add(a, uint32(x)+12))
			m.StepsLeft = b - 1
			z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 21519899, 1)
			a = m.M
			b = m.StepsLeft
			e = z
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e & 1
}
func Fn349(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, e, p, h, f, q, r, g, s, i, c, t, u int32
	var v, j, k, w int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch l - 12 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	if l0 == -1 {
		goto b
	}
	k = 1
	w = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+4)), base.Ui32(k)))
	if w != k {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		goto g
	}
h:
	if c == -1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if j != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
d:
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		goto i
	}
j:
	if f == 25338986 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25338986
	g = f - 8
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	if i != 0 {
		goto a
	}
	c = g
	goto c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		goto k
	}
l:
	if d == 25338986 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25338986
	e = d - 8
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	h = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h == 0 {
		c = e
		goto c
	}
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto l
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto j
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn380(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, e, f, o, g, h, i, p, j, d, k, l int32
	n = m.G0
	c = n - 224
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto a
	}
	f = 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != 0 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	Fn271(m, c+112, f, g)
	a = m.M
	b = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if i == -2147483648 {
		goto e
	}
	j = c + 5
	base.MemoryCopy(m, j, c+117, int32(107))
	m.StepsLeft = b - 1
	d = Fn1061(m, 112)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	base.MemoryCopy(m, d+5, j, int32(107))
	k = d
	l = 1
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 224
	m.StepsLeft = b
	return
a:
	f = e
	goto b
c:
	g = o
	goto d
f:
	m.StepsLeft = b - 1
	Fn193(m, 4, 112)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[2])))
	k = p
	l = 0
	goto g
}
func Fn656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, d, l, n, h, o, c, p, q, r, s, t, u, v, i int32
	var w, x, y, z, A, e, B, C, j, D, E, f, F int32
	_ = s
	g = 0
	k = m.G0
	d = k - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l-12)))
	h = l1 + n
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o == g {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return l0
c:
	c = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p-12)))
	r = *(*int32)(unsafe.Add(a, uint32(c+q)+24))
	if r == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn656(m, d+8, c)
	a = m.M
	b = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u-12)))
	i = *(*int32)(unsafe.Add(a, uint32(c+v)+24))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+24))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	if y != -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z-12)))
	e = c + A
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int32)(unsafe.Add(a, uint32(e)+24))
	j = B | 1 | base.B2i32(C == 0)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if D&j != 0 {
		goto e
	}
b:
	m.StepsLeft = b - 1
	Fn657(m, d+8)
	a = m.M
	b = m.StepsLeft
a:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	goto d
e:
	E = m.G0
	f = E - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 8464649
	m.StepsLeft = b - 1
	Fn624(m, 8627506, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn666(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, d, l, n, h, o, c, p, q, r, s, t, u, i, v int32
	var w, x, y, z, e, A, B, j, C, D, f, E int32
	g = 0
	k = m.G0
	d = k - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l-12)))
	h = l1 + n
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o == g {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p-12)))
	r = *(*int32)(unsafe.Add(a, uint32(c+q)+24))
	if r == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn666(m, d+8, c)
	a = m.M
	b = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t-12)))
	i = *(*int32)(unsafe.Add(a, uint32(c+u)+24))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	if x != -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y-12)))
	e = c + z
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = *(*int32)(unsafe.Add(a, uint32(e)+24))
	j = A | 1 | base.B2i32(B == 0)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	C = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if C&j != 0 {
		goto e
	}
b:
	m.StepsLeft = b - 1
	Fn657(m, d+8)
	a = m.M
	b = m.StepsLeft
a:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(E)
	goto d
e:
	D = m.G0
	f = D - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 8464649
	m.StepsLeft = b - 1
	Fn624(m, 8627506, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, e, j, k, l, f, n, g, d, o, p, q int32
	_, _ = i, q
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = b - 1
	i = Fn805(m, c, l0+28)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	j = 25946920
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[3]))))
	if k != -1 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	f = l - 1
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(f) < uint32((n-g)>>2) {
		goto d
	}
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946920, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+48))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, 25342736, 25342762, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = b
	return l1
d:
	d = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	if d != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, s, c, t, u, v, i, d, j, g, k, l, n, w, x int32
	var y, z, A, o, e, p, q, r int32
	h = l5
	f = l6
	s = m.G0
	c = s - 112
	m.G0 = c
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+110)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(h)
	u = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(u)
	if f != 0 {
		*(*uint8)(unsafe.Add(a, uint32(c)+110)) = uint8(h)
		*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(f)
	} else {
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	i = Fn942(m, c, c+108, l4, v)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		d = l1
		j = i
		g = c
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = 0
			if d == k {
				e = k
			} else {
				l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				n = *(*int32)(unsafe.Add(a, uint32(d)+24))
				w = *(*int32)(unsafe.Add(a, uint32(d)+28))
				if n != w {
					*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(l)
					x = *(*int32)(unsafe.Add(a, uint32(d)+24))
					*(*int32)(unsafe.Add(a, uint32(d)+24)) = x + 1
					e = d
				} else {
					y = *(*int32)(unsafe.Add(a, uint32(d)))
					z = *(*int32)(unsafe.Add(a, uint32(y)+52))
					m.StepsLeft = b - 1
					A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, l)
					a = m.M
					b = m.StepsLeft
					if A != -1 {
						o = d
					} else {
						o = 0
					}
					e = o
				}
			}
			p = 1
			q = j - p
			if q != 0 {
				d = e
				j = q
				g = g + p
				continue
			}
			break
			break
		}
		r = e
	} else {
		r = l1
	}
	m.G0 = c + 112
	m.StepsLeft = b
	return r
}
func Fn802(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, n, i, f, j, d, o, p, q, k, r, g, l, s, t int32
	var u, c, v int32
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25342984
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != n {
		goto b
	}
	l = e
c:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+155)))
	if s < 0 {
		goto d
	}
	c = l
e:
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return l0
b:
	i = e
	f = h
	j = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(i+f)))
	if d == 0 {
		goto a
	}
	o = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d)+4)), base.Ui32(int32(-1))))
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
a:
	k = j + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(k) < uint32((r-g)>>2) {
		i = g
		f = f + 4
		j = k
		goto h
	}
	l = g
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = u
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if l0+20 != c {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
		goto g
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(v)
	m.StepsLeft = b
	return l0
}
func Fn908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var d, u, v, k, l, e, n, o, f, g, h, c, p, i, j, w int32
	var x, y, q, r, z, s, t, A, B, C int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l5 == 0 {
		goto e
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
f:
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
		goto f
	}
	i = c
	j = h
c:
	if i-j != 0 {
		goto a
	}
b:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != x {
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(y)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 0 {
		goto g
	}
	if q == l2 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = B + 1
d:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(C)
a:
	m.StepsLeft = b
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u == v {
		goto b
	}
	goto a
g:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	if l4 != r {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if z == 1 {
		goto d
	}
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s == 2 {
		goto i
	}
	t = s
j:
	if t != 1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if A == 1 {
		goto d
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	t = l4
	goto j
}
func Fn955(m *base.Module, l0 float32) float32 {
	a := m.M
	var c int32
	var d, e, f float32
	var k, l, g, h, i, b, n, o float64
	var j, p int64
	c = int32(uint32(base.I32_reinterpret_f32(l0))>>20) & 2047
	if uint32(c) < 1067 {
		goto a
	}
	if base.F32_eq(l0, math.Float32frombits(uint32(0xff800000))) != 0 {
		f = float32(0)
		goto b
	}
	if 2040 <= uint32(c) {
		goto c
	}
	if base.F32_gt(l0, float32(88.72283)) != 0 {
		goto d
	}
	if base.F32_lt(l0, float32(-103.97208)) == 0 {
		goto a
	}
	e = float32(2.524355e-29)
	return base.F32_mul(e, e)
b:
	return f
a:
	k = *(*float64)(unsafe.Add(a, _consts[5]))
	l = *(*float64)(unsafe.Add(a, _consts[6]))
	g = base.F64_mul(l, base.F64_promote_f32(l0))
	h = *(*float64)(unsafe.Add(a, _consts[7]))
	i = base.F64_add(g, h)
	b = base.F64_sub(g, base.F64_sub(i, h))
	n = *(*float64)(unsafe.Add(a, _consts[8]))
	o = *(*float64)(unsafe.Add(a, _consts[9]))
	j = base.I64_reinterpret_f64(i)
	p = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)&31<<3)+uint32(_consts[10])))
	f = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(k, b), n), base.F64_mul(b, b)), base.F64_add(base.F64_mul(o, b), float64(1))), base.F64_reinterpret_i64(j<<47+p)))
	goto b
c:
	return base.F32_add(l0, l0)
d:
	d = float32(1.5845633e+29)
	return base.F32_mul(d, d)
}
func Fn981(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var w uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, j, x int64
	var y, z, g, A, d, k, B, l, n, o, c, p, C, q, D, r int32
	var s, t, E, u, F, G, H, v, I, J, K, L, N, h, i, O int32
	var P, Q int32
	_, _ = J, Q
	e = base.I64_extend_i32_s(l1)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if y < 0 {
		goto e
	}
	z = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(z+52)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g == A&-1073741825 {
		goto f
	}
	d = l0 + 68
	k = 0
	B = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(k), base.Ui32(g)))
	if B == k {
		goto b
	}
	l = 0
	n = g | 1073741824
	o = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(l), base.Ui32(n)))
	if o == l {
		goto b
	}
	c = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c&1073741824 == 0 {
		goto h
	}
	q = c
i:
	m.StepsLeft = b - 1
	Fn1032(m, d, 0, q)
	a = m.M
	b = m.StepsLeft
j:
	D = 0
	r = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(D), base.Ui32(n)))
	if r != 0 {
		c = r
		goto g
	}
b:
	s = 1
k:
	t = s
l:
	if 3 <= uint32(l2) {
		goto m
	}
	if l2 != 1 {
		f = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		f = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e - base.I64_extend_i32_s(u-F)
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G == H {
		goto d
	}
	v = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, v, v)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K != 0 {
		goto d
	}
a:
	if base.B2i32(t == 0) == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
e:
	t = 0
	goto l
f:
	s = 0
	goto k
h:
	p = c | 1073741824
	C = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(c), base.Ui32(p)))
	if c != C {
		goto j
	}
	q = p
	goto i
m:
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(E+40))) = 28
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	x = m.T0[L].(func(*base.Module, int32, int64, int32) int64)(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	if x < j {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N & -17
	goto a
n:
	h = l0 + 68
p:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	O = 0
	P = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(i), base.Ui32(O)))
	if i != P {
		goto p
	}
	if i&1073741824 != 0 {
		goto q
	}
r:
	goto o
q:
	Q = base.AtomicNotify(m, h, int32(0), int32(1))
	goto r
}
func Fn987(m *base.Module, l0 int32) int32 {
	var t uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, v, f, w, x, y, z, A, g, B, d, k, C, l, n int32
	var o, c, p, D, q, E, r, h, F, G, H, s, i, j, I, J int32
	var K int32
	_ = K
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= e {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != w {
		goto e
	}
	m.StepsLeft = b - 1
	y = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return y
b:
	z = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if z != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != F {
		goto h
	}
	m.StepsLeft = b - 1
	H = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	s = H
i:
	i = l0 + 68
j:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	I = 0
	J = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(j), base.Ui32(I)))
	if j != J {
		goto j
	}
	if j&1073741824 != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return s
c:
	if e == 0 {
		goto b
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u+52)+20))
	if v != e&1073741823 {
		goto b
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b
	return x
f:
	A = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(A+52)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g == B&-1073741825 {
		goto a
	}
	d = l0 + 68
	k = 0
	C = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(k), base.Ui32(g)))
	if C == k {
		goto a
	}
	l = 0
	n = g | 1073741824
	o = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(l), base.Ui32(n)))
	if o == l {
		goto a
	}
	c = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c&1073741824 == 0 {
		goto n
	}
	q = c
o:
	m.StepsLeft = b - 1
	Fn1032(m, d, 0, q)
	a = m.M
	b = m.StepsLeft
p:
	E = 0
	r = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(E), base.Ui32(n)))
	if r != 0 {
		c = r
		goto m
	}
a:
	goto g
n:
	p = c | 1073741824
	D = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(c), base.Ui32(p)))
	if c != D {
		goto p
	}
	q = p
	goto o
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = G
	goto i
k:
	K = base.AtomicNotify(m, i, int32(0), int32(1))
	goto l
}
func Fn1006(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, s, t, e, l, c, f, g, n int32
	var o, u, h, p, q, r int64
	i = 0
	o = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	u = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = u + base.I64_extend_i32_s(j-k)
	if base.B2i32(base.B2i32(o == 0) == i)&base.B2i32(o <= h) == i {
		goto b
	}
	e = j
	l = k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = h + base.I64_extend_i32_s(l-e)
	m.StepsLeft = b
	return -1
d:
	p = h + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if q == 0 {
		g = f
		goto a
	}
	r = q - p
	if base.I64_extend_i32_s(f-c) <= r {
		g = f
		goto a
	}
	g = c + base.I32_wrap_i64(r)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = p + base.I64_extend_i32_s(n-c)
	if uint32(c) <= uint32(n) {
		goto e
	}
f:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b - 1
	d = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= d {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = s
	l = t
	goto c
e:
	*(*uint8)(unsafe.Add(a, uint32(c-1))) = uint8(d)
	goto f
}
func Fn1018(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var v, e, w, f, x, k, g, y, h, b, l, n, o, p, i, q int32
	var r, s, j, t, u, z, d int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if v == 0 {
		goto c
	}
	e = l0 + 1
	if e&3 == 0 {
		b = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if w == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		b = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if x == 0 {
		d = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		b = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if y == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	b = h
a:
	l = b - 5
	n = b - 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(c, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto d
	}
	s = p
	j = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	z = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if z != 0 {
		s = u
		j = j + t
		goto e
	}
	d = u
b:
	m.StepsLeft = a
	return d - l0
c:
	m.StepsLeft = a
	return 0
}
func Fn1037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b, j, D, E, d, F, k, G, l, n, H, I, e, o, p int32
	var q, r, s, t, f, u, v, w, g int32
	var x, y, z, J, K, L, h, A, i, B int64
	C = m.G0
	b = C - 16
	m.G0 = b
	if l3 != 0 {
		goto b
	}
	B = -1
c:
	if l0&3 != 0 {
		goto d
	}
	q = 0
	r = base.AtomicWait32(m, l0, q, l1, B)
	if r == 2 {
		goto e
	}
	s = q
f:
	if r == 1 {
		goto g
	}
	t = s
h:
	f = t
i:
	u = 0 - f
	if f&-17 == -27 {
		goto j
	}
	v = 0
k:
	if f != -73 {
		goto l
	}
	w = u
m:
	g = w
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return g
b:
	j = 28
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 999999999 < uint32(D) {
		g = j
		goto a
	}
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	k = Fn918(m, F, 1, d+8)
	a = m.M
	c = m.StepsLeft
	if k != 0 {
		goto n
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	x = *(*int64)(unsafe.Add(a, uint32(d)+8))
	y = 1000000000
	z = base.I64_div_u_s(x, y)
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	J = x - z*y
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(J)
	n = l
o:
	m.G0 = d + 16
	if n != 0 {
		g = j
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	h = K - L
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = H - I
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if e < 0 {
		goto p
	}
	p = e
	i = h
q:
	if i < 0 {
		goto r
	}
	B = base.I64_extend_i32_s(p) + i*1000000000
	goto c
n:
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(G+40))) = k
	n = -1
	goto o
p:
	o = e + 1000000000
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	A = h - 1
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	p = o
	i = A
	goto q
r:
	g = 73
	goto a
d:
	f = -28
	goto i
e:
	s = -73
	goto f
g:
	t = -6
	goto h
j:
	v = u
	goto k
l:
	w = v
	goto m
}
func Fn1082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, j, k, l, n, o, p, g, e, h, f, i, q, r, s, t int32
	var c int32
	d = 1
	if l2 == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		c = d
		goto a
	}
	if l1&7 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2112))
	if n == l1 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if o == l1 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 33032
	if p&g != g {
		goto b
	}
	e = 25354144
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if h != 0 {
		goto e
	}
f:
	e = e + 8
	goto d
a:
	m.StepsLeft = b
	return c
b:
	c = 0
	goto a
e:
	if h == 97 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	if t == l1 {
		c = d
		goto a
	}
	goto f
g:
	f = 25354928
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if i != 0 {
		goto i
	}
c:
	f = f + 8
	goto h
i:
	if i == 97 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	if r == l1 {
		c = d
		goto a
	}
	goto c
	goto c
}
func Fn1093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, e, h, f, i, j, k, l, d, n, o, p, q int32
	var b int64
	c = 0
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+15)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+23)) = 16777217
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	e = g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(e)
	h = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+37)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4294967297
	if h != 0 {
		f = 2
	} else {
		f = c
	}
	i = e&249 | f
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+118)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(j)
	k = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if k == 1 {
		l = 4
		*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(l)
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(n)
		o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+66)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(o)
	} else {
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+117)))
	if p&1 != 0 {
		q = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(q)
	} else {
	}
	return l0
}
func Fn1103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, G, c, x, H, I, y, aq, e, z, J, K, ar, A, as, L int32
	var l, at, f, N, n, B, C, O, au, P, Q, o, R, S, p, av int32
	var T, aw, ax, q, U, V, ay, W, az, D, aA, X, r, aB, g, aC int32
	var i, s, Y, d, h, j, Z, E, aa, ab, ac, ad, F, ae, af, t int32
	var k, ag, u, ah, ai, v, aD, aj, aE, aF, w, ak, al, aG, am, an int32
	var aH, ao int32
	ap = m.G0
	G = 16
	c = ap - G
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if H&G == 0 {
		goto c
	}
	e = x
	z = H
d:
	J = e + 8
	K = z & 64
	if z&1024 != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K != 0 {
		goto f
	}
	D = az
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D + aA<<1
	X = c + 12
	r = c + 4
	aB = m.G0
	g = aB - 16
	m.G0 = g
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aC - i
	if 2 <= uint32(s) {
		goto h
	}
	u = 0
i:
	ah = u + 1
	m.StepsLeft = b - 1
	ai = Fn1061(m, ah)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto j
	}
	w = ai
	ak = s
k:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = int32(uint32(ak) >> 1)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	if i != 0 {
		goto l
	}
	al = 2
m:
	m.StepsLeft = b - 1
	Fn324(m, al, g+12, w, g+8)
	a = m.M
	b = m.StepsLeft
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(w+u))) = uint8(aG)
	am = w
n:
	*(*int32)(unsafe.Add(a, uint32(X))) = am
	m.G0 = g + 16
	an = X
o:
	aH = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = aH
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return ao
c:
	I = 0
	m.StepsLeft = b - 1
	y = Fn5955(m, x, l0)
	a = m.M
	b = m.StepsLeft
	if y == I {
		ao = I
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	e = y
	z = aq
	goto d
e:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K != 0 {
		goto q
	}
	A = ar
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A + as
	L = c + 12
	l = c + 4
	at = m.G0
	f = at - 16
	m.G0 = f
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	B = N - n
	if B != 0 {
		goto s
	}
	o = 0
t:
	R = o + 1
	m.StepsLeft = b - 1
	S = Fn1061(m, R)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto u
	}
	q = S
	U = B
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	if n != 0 {
		goto w
	}
	V = 1
x:
	m.StepsLeft = b - 1
	Fn317(m, V, f+12, q, f+8)
	a = m.M
	b = m.StepsLeft
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(q+o))) = uint8(ay)
	W = q
y:
	*(*int32)(unsafe.Add(a, uint32(L))) = W
	m.G0 = f + 16
	an = L
	goto o
q:
	A = J
	goto r
s:
	C = n
	O = B
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	P = O + int32(uint32(au)>>7)
	Q = C + 1
	if uint32(Q) < uint32(N) {
		C = Q
		O = P
		goto z
	}
	o = P
	goto t
u:
	p = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	T = Fn5610(m, av, p, R, p, l0)
	a = m.M
	b = m.StepsLeft
	if T == p {
		W = p
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	q = T
	U = aw - ax
	goto v
w:
	V = n
	goto x
f:
	D = J
	goto g
h:
	Y = i + s&-2
	d = i
	h = int32(uint32(s) >> 1)
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(j) < 128 {
		t = d
		k = h
		goto a
	}
	if j&63488 != 55296 {
		goto B
	}
	Z = 56320
	if j&Z != Z {
		goto C
	}
D:
	t = d
	k = h + 2
a:
	ag = t + 2
	if uint32(ag) < uint32(Y) {
		d = ag
		h = k
		goto A
	}
	u = k
	goto i
E:
	t = d
	k = h + 2
	goto a
b:
	F = int32(uint32(ac) >> 11)
	ae = ab
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = ae + 1
	if F != 0 {
		F = int32(uint32(F) >> 5)
		ae = af
		goto F
	}
	t = ad
	k = af
	goto a
B:
	ab = h
	ac = j
	ad = d
	goto b
G:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if aa&64512 != 56320 {
		goto E
	}
	ab = h - 1
	ac = j<<10 + aa - 56613888
	ad = E
	goto b
C:
	E = d + 2
	if E != Y {
		goto G
	}
	goto D
j:
	v = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	aj = Fn5610(m, aD, v, ah, v, l0)
	a = m.M
	b = m.StepsLeft
	if aj == v {
		am = v
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	w = aj
	ak = aE - aF
	goto k
l:
	al = i
	goto m
}
func Fn1113(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, f, d, i, e, g int32
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	b = l0 + 1104
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if b == h {
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
		c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = c + 3936
		f = *(*int32)(unsafe.Add(a, uint32(c)+3940))
		*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = f
		*(*int32)(unsafe.Add(a, uint32(f))) = b
		*(*int32)(unsafe.Add(a, uint32(c)+3940)) = b
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	d = l0 + 1128
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if d == i {
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
		e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = e + 3816
		g = *(*int32)(unsafe.Add(a, uint32(e)+3820))
		*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = g
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		*(*int32)(unsafe.Add(a, uint32(e)+3820)) = d
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	return
}
func Fn1165(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, j, k, g, c, d, l, e, n, o, p, q, r, s, t int32
	var u, v, w int32
	var h int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = i - 16
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j | 128
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = k + l1<<3
	h = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(h) < 18446743571198377984 {
		goto a
	}
	c = base.I32_wrap_i64(h)
	d = c & -1048576
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+32))
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	if n == 0 {
		goto a
	}
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(o)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if p == 1 {
		goto c
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, u, c, w)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(g))) = -506806140927
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+68))
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if r != t {
		goto a
	}
	goto b
	goto b
}
func Fn1253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, c, I, q, J, K, k, h, L, l, i, N, n, r, s int32
	var O, t, u, P, Q, R, d, v, S, w, x, e, y, T, U, z int32
	var V, W, A, B, C, D, E, f, F, X, Y, Z, o, aa, ab int32
	var ac, p, G, g int64
	_ = S
	j = 0
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 8
	ac = *(*int64)(unsafe.Add(a, uint32(I-q)))
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	m.StepsLeft = b - 1
	K = Fn1254(m, l0, c+28, l1, c+q)
	a = m.M
	b = m.StepsLeft
	if K == j {
		o = j
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(c)+8))
	G = p >> 63
	g = p ^ G - G
	k = 0
	if g == 0 {
		goto d
	}
	S = base.B2i32(uint64(g) < 4294967296)
	if uint64(g) < 4294967296 {
		goto e
	}
	w = 2
f:
	x = 0
	m.StepsLeft = b - 1
	e = Fn5350(m, l0, w, x, k)
	a = m.M
	b = m.StepsLeft
	if e == x {
		E = k
		goto g
	}
	y = e + 8
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(U) < 3 {
		goto h
	}
	z = T
i:
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(g)
	if uint64(g) < 4294967296 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(W) < 3 {
		goto k
	}
	A = V
l:
	B = A
	C = base.I32_wrap_i64(int64(uint64(g) >> 32))
	D = e
m:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = C
	E = D
g:
	f = E
c:
	F = 0
	if base.B2i32(f == F)|base.B2i32(0 <= p) == F {
		goto n
	}
	if f == 0 {
		o = j
		goto b
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(Z-16))) = base.I64_extend_i32_u(f) | -493921239040
	o = 1
b:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	m.G0 = c + 32
	m.StepsLeft = b
	return o
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1313)))
	if uint32(k) < uint32(L) {
		goto p
	}
	m.StepsLeft = b - 1
	R = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = R
a:
	if d == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	v = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(v))
	B = d
	C = v
	D = d
	goto m
p:
	l = h + 1424
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	r = n + 24
	if !(uint32(r) <= uint32(N)) {
		m.StepsLeft = b - 1
		Q = Fn3395(m, l0, 1, 42, 16, l)
		a = m.M
		b = m.StepsLeft
		d = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	s = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = l | s
	O = *(*int32)(unsafe.Add(a, uint32(h)+1440))
	t = O + s
	*(*int32)(unsafe.Add(a, uint32(h)+1440)) = t
	u = n + 8
	if t != 200 {
		d = u
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1432)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = l
	d = u
	goto a
q:
	f = 0
	goto c
e:
	w = 1
	goto f
h:
	z = y
	goto i
j:
	f = e
	goto c
k:
	A = y
	goto l
n:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = X | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(Y))
	goto o
}
func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, l, e, f, y, z, g, n, A, B, C, o, D, c, E, p int32
	var q, F, G, r, h, s, H, t, I, J, K, L, d, u, v, i int32
	var j, N, w, k int64
	x = m.G0
	l = 16
	e = x - l
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + l
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	n = 0
	if base.B2i32(base.B2i32(g == 25358440)|base.B2i32(g == 25358528) == n)&base.B2i32(g != 25358416) == n {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if B&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn5044(m, l0, 498, 521, e+4)
	a = m.M
	b = m.StepsLeft
	i = C
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return i
c:
	o = e + 4
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	p = E - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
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
b:
	m.G0 = c + 32
	i = 0
	goto d
e:
	N = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = N
	i = 1
	goto d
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
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto h
	}
	goto g
i:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(H-8)))
	if 18446743528248705024 <= uint64(k) {
		goto k
	}
	t = 0
l:
	switch t {
	case 0, 2:
		d = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto j
o:
	d = 8477382
	goto a
p:
	d = 8534366
	goto a
q:
	I = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = L
	goto a
r:
	d = 8411591
	goto a
t:
	d = 8479425
	goto a
s:
	d = 8493787
	goto a
m:
	d = 8480040
	goto a
n:
	d = 8529440
	goto a
k:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto l
}
func Fn1293(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, b, f, q, r, h, s, t, u, v, w, i, x, j int32
	var k, e, l, n, o, p, c int64
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(g-8)))
	k = *(*int64)(unsafe.Add(a, uint32(b+32)))
	f = base.I32_wrap_i64(k)
	if f == 0 {
		goto d
	}
	if f < 0 {
		goto e
	}
	p = k&4294967295 | -541165879296
f:
	c = p
a:
	*(*int64)(unsafe.Add(a, uint32(g-16))) = c
	m.StepsLeft = d
	return 1
d:
	e = -541165879296
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q-16))))
	if r&8 != 0 {
		c = e
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if l&-4294967296 == -515396075520 {
		c = e
		goto a
	}
	h = base.I32_wrap_i64(l)
	if h == 0 {
		c = e
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if n&8 != 0 {
		goto c
	}
	if n&16 == 0 {
		c = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if s != 0 {
		c = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	if u == 0 {
		c = e
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v-16))))
	if w&8 != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if o&-4294967296 == -515396075520 {
		goto b
	}
	i = base.I32_wrap_i64(o)
	if i == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+40))))
	if x&8 != 0 {
		j = 602
		goto g
	}
b:
	j = 605
g:
	m.StepsLeft = d - 1
	Fn1069(m, l0, j, 0)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d
	return 0
e:
	p = base.I64_reinterpret_f64(base.F64_convert_i32_u(f))
	goto f
}
func Fn1305(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, g, q, d, h, e, r, s, t, u, i, j, v, w int32
	var x, y, k, f, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if p == 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = q
	h = g << 2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	switch e & 7 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
b:
	l = 4
	n = h - l
	if n != 0 {
		d = d + l
		h = n
		goto d
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if f == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto b
f:
	j = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e ^ j
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+28))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8413418)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto g
	}
	k = 2
h:
	f = k
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, 8413418)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto i
	}
	i = 2
j:
	f = i
	goto c
i:
	i = u
	goto j
g:
	k = y | j
	goto h
}
func Fn1362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, k, e, g, y, z, A, B, C, D, l, E, c, F, n, o int32
	var G, H, p, h, q, I, r, J, K, L, N, d, s, t, i int32
	var f, u, O, v, w, j int64
	x = m.G0
	k = 16
	e = x - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + k
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(f == -506806140923))
	u = f & -4294967296
	if u != -515396075520 {
		goto e
	}
	v = f
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(v) != 0)) | -515396075520
	i = 1
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return i
d:
	l = e + 4
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	n = F - 16
	w = *(*int64)(unsafe.Add(a, uint32(n)))
	if w&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, n, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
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
b:
	m.G0 = c + 32
	i = 0
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if C&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	D = Fn5044(m, l0, 525, 528, e+4)
	a = m.M
	b = m.StepsLeft
	i = D
	goto c
e:
	if u != -498216206336 {
		goto d
	}
	g = base.I32_wrap_i64(f)
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 25358648 {
		goto i
	}
	O = int64(*(*uint32)(unsafe.Add(a, uint32(g+16))))
	v = O
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	q = Fn5683(m, l0, o, c+28)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if s == t {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	o = base.I32_wrap_i64(w)
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto j
	}
	goto h
k:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	j = *(*int64)(unsafe.Add(a, uint32(I-8)))
	if 18446743528248705024 <= uint64(j) {
		goto m
	}
	r = 0
n:
	switch r {
	case 0, 2:
		d = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	d = 8477382
	goto a
r:
	d = 8534366
	goto a
s:
	J = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto a
t:
	d = 8411591
	goto a
v:
	d = 8479425
	goto a
u:
	d = 8493787
	goto a
o:
	d = 8480040
	goto a
p:
	d = 8529440
	goto a
m:
	r = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto n
}
func Fn1373(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, f, g, h, i, j, k, l, n, o, p int32
	var q, e, r int64
	_, _ = k, p
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8500568
	q = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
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
		r = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == r {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+12))
		m.StepsLeft = c - 1
		k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, 8457654)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		o = *(*int32)(unsafe.Add(a, uint32(n)+12))
		m.StepsLeft = c - 1
		p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+24, 8457199)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn1420(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, o, p, q, c, j, k, r, d, s, l, e, f, t, g int32
	var n, u, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if q&16 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+32))
	j = *(*int32)(unsafe.Add(a, uint32(c)+2328))
	k = *(*int32)(unsafe.Add(a, uint32(c)+2332))
	if uint32(j) < uint32(k) {
		goto d
	}
	d = k << 1
	if 8192 < uint32(d) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+2324))
	l = 8
	if uint32(d) <= uint32(l) {
		goto e
	}
	e = d
f:
	m.StepsLeft = b - 1
	f = Fn1064(m, s, e<<2)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2324)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2332)) = e
	t = *(*int32)(unsafe.Add(a, uint32(c)+2328))
	g = t
	n = f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+2328)) = g + 1
	*(*int32)(unsafe.Add(a, uint32(n+g<<2))) = h
	m.StepsLeft = b
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)+576))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+2324))
	g = j
	n = r
	goto g
e:
	e = l
	goto f
}
func Fn1574(m *base.Module, l0 float64) float64 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	l := m.M
	var B, j, k, C int32
	var n, b, o, p, q, h, a, r, c, s, t, u, e, v, w, d float64
	var x, y, z, f, A, g float64
	B = m.G0
	j = B - 16
	m.G0 = j
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(k) <= 1072243195 {
		if uint32(k) < 1044816030 {
			g = float64(1)
		} else {
			n = float64(1)
			b = base.F64_mul(l0, l0)
			o = base.F64_mul(b, float64(0.5))
			p = base.F64_sub(n, o)
			q = base.F64_mul(b, b)
			g = base.F64_add(p, base.F64_add(base.F64_sub(base.F64_sub(n, p), o), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(q, q), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, float64(0)))))
		}
	} else {
		if 2146435072 <= uint32(k) {
			g = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = i - 1
			C = Fn1572(m, l0, j)
			l = m.M
			i = m.StepsLeft
			h = *(*float64)(unsafe.Add(l, uint32(j)+8))
			a = *(*float64)(unsafe.Add(l, uint32(j)))
			switch C&3 - 1 {
			case 0:
				e = base.F64_mul(a, a)
				v = base.F64_mul(a, e)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(v, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(v, float64(0.16666666666666632)))))
			case 1:
				w = float64(1)
				d = base.F64_mul(a, a)
				x = base.F64_mul(d, float64(0.5))
				y = base.F64_sub(w, x)
				z = base.F64_mul(d, d)
				g = base.F64_neg(base.F64_add(y, base.F64_add(base.F64_sub(base.F64_sub(w, y), x), base.F64_sub(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(z, z), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			case 2:
				f = base.F64_mul(a, a)
				A = base.F64_mul(a, f)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(A, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(A, float64(0.16666666666666632))))
			default:
				r = float64(1)
				c = base.F64_mul(a, a)
				s = base.F64_mul(c, float64(0.5))
				t = base.F64_sub(r, s)
				u = base.F64_mul(c, c)
				g = base.F64_add(t, base.F64_add(base.F64_sub(base.F64_sub(r, t), s), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(u, u), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			}
		}
	}
	m.G0 = j + 16
	m.StepsLeft = i
	return g
}
func Fn1581(m *base.Module, l0 float64) float64 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	l := m.M
	var x, j, k, y int32
	var d, h, a, e, n, o, b, p, q, r, f, s, t, c, u, v float64
	var w, g float64
	x = m.G0
	j = x - 16
	m.G0 = j
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(k) <= 1072243195 {
		if uint32(k) < 1045430272 {
			g = l0
		} else {
			d = base.F64_mul(l0, l0)
			g = base.F64_add(base.F64_mul(base.F64_mul(l0, d), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(base.F64_mul(d, base.F64_mul(d, d)), base.F64_add(base.F64_mul(d, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), l0)
		}
	} else {
		if 2146435072 <= uint32(k) {
			g = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = i - 1
			y = Fn1572(m, l0, j)
			l = m.M
			i = m.StepsLeft
			h = *(*float64)(unsafe.Add(l, uint32(j)+8))
			a = *(*float64)(unsafe.Add(l, uint32(j)))
			switch y&3 - 1 {
			case 0:
				o = float64(1)
				b = base.F64_mul(a, a)
				p = base.F64_mul(b, float64(0.5))
				q = base.F64_sub(o, p)
				r = base.F64_mul(b, b)
				g = base.F64_add(q, base.F64_add(base.F64_sub(base.F64_sub(o, q), p), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			case 1:
				f = base.F64_mul(a, a)
				s = base.F64_mul(a, f)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(s, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(s, float64(0.16666666666666632)))))
			case 2:
				t = float64(1)
				c = base.F64_mul(a, a)
				u = base.F64_mul(c, float64(0.5))
				v = base.F64_sub(t, u)
				w = base.F64_mul(c, c)
				g = base.F64_neg(base.F64_add(v, base.F64_add(base.F64_sub(base.F64_sub(t, v), u), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(w, w), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			default:
				e = base.F64_mul(a, a)
				n = base.F64_mul(a, e)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(n, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(n, float64(0.16666666666666632))))
			}
		}
	}
	m.G0 = j + 16
	m.StepsLeft = i
	return g
}
func Fn1590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e int64
	var l, b, n, o, f, p, g, c, h, q, i, j, k int32
	d = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if d&-4294967296 != -498216206336 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if l != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(l0)
	i = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if i == 0 {
		goto a
	}
	j = i
	k = l0 + 56
c:
	*(*int64)(unsafe.Add(a, uint32(j+48))) = base.I64_extend_i32_u(k)
a:
	return 0
b:
	b = base.I32_wrap_i64(d)
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	if n&1 != 0 {
		goto d
	}
	f = b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if p != 0 {
		goto f
	}
	g = 48
g:
	c = f + g + 16
	e = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = base.I64_extend_i32_u(c)
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = e & 4294967295
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l0)
	h = base.I32_wrap_i64(e)
	if h == 0 {
		goto a
	}
	j = h
	k = l0 + 56
	goto c
d:
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	f = o & -8
	goto e
f:
	g = 56
	goto g
}
func Fn1690(m *base.Module, l0 float64) float64 {
	Z := m.M
	var q, O, P, z, Q, aa int64
	var ab, R, ac, r, ad, ae, A, af, g, ag, S, ah, s, ai, aj, B int32
	var ak, h, al, t, T, am, an, U, ao, u, ap, aq, k, V int32
	var ar, aO, as, C, b, at, au, av, l, W, n, D, E, F, aw, d float64
	var ax, v, aP, ay, G, c, az, aA, aB, o, X, p, H, I, J, aC float64
	var e, w, a, Y, aQ, aD, aE, K, aF, L, i, aG, aH, aI, aJ, x float64
	var y, aK, N, j, aL, aM, aN, f float64
	q = base.I64_reinterpret_f64(l0)
	ab = base.I32_wrap_i64(int64(uint64(q) >> 32))
	if ab <= 1072693247 {
		goto h
	}
	if 4733283208366391296 <= uint64(q) {
		goto i
	}
	if base.I32_wrap_i64(q)|(ab-1072693248) == 0 {
		goto j
	}
	if 4611686022722355200 <= uint64(q) {
		goto k
	}
	w = base.F64_add(l0, float64(-1))
	a = base.F64_add(w, base.F64_sqrt(base.F64_add(base.F64_add(w, w), base.F64_mul(w, w))))
	Y = float64(0)
	z = base.I64_reinterpret_f64(a)
	t = base.I32_wrap_i64(int64(uint64(z) >> 32))
	if t <= 1071284857 {
		goto l
	}
	if uint64(z) < 9218868437227405312 {
		goto m
	}
	f = base.F64_add(a, a)
a:
	return f
h:
	ar = base.F64_sub(l0, l0)
	return base.F64_div(ar, ar)
i:
	if 9218868437227405312 <= uint64(q) {
		goto n
	}
	O = base.I64_reinterpret_f64(l0)
	R = base.I32_wrap_i64(int64(uint64(O) >> 32))
	if R <= 1048575 {
		goto o
	}
	C = l0
	ac = 0
	r = R
p:
	if 2146435072 <= r {
		goto q
	}
	ad = 20
	ae = 1048575
	A = r & ae
	af = A + 614244
	g = r>>(uint(ad)%32) + ac + int32(uint32(af)>>(uint(ad)%32)) - 1023
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(C)&4294967295|base.I64_extend_i32_u(af&1048576|A^1072693248)<<32), float64(-1))
	ag = 2
	if uint32((r+ag)&ae) <= uint32(ag) {
		goto r
	}
	l = base.F64_div(b, base.F64_add(b, float64(2)))
	W = base.F64_mul(l, l)
	n = base.F64_mul(W, W)
	D = base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(W, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))
	E = base.F64_convert_i32_s(g)
	if 0 < A-398458|(440401-A) {
		goto s
	}
	if g == 0 {
		goto t
	}
	aw = base.F64_sub(base.F64_mul(E, float64(0.6931471803691238)), base.F64_sub(base.F64_add(base.F64_mul(l, base.F64_sub(b, D)), base.F64_mul(E, float64(-1.9082149292705877e-10))), b))
u:
	d = aw
b:
	return base.F64_add(d, float64(0.6931471805599453))
n:
	return base.F64_add(l0, l0)
o:
	if base.I32_wrap_i64(O)|R&2147483647 == 0 {
		goto v
	}
	if O < 0 {
		goto w
	}
	as = base.F64_mul(l0, float64(1.8014398509481984e+16))
	C = as
	ac = -54
	r = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(as)) >> 32))
	goto p
v:
	aO = *(*float64)(unsafe.Add(Z, _consts[13]))
	d = base.F64_div(float64(-1.8014398509481984e+16), aO)
	goto b
w:
	d = base.F64_div(base.F64_sub(l0, l0), float64(0))
	goto b
q:
	d = base.F64_add(C, C)
	goto b
r:
	if base.F64_eq(b, float64(0)) != 0 {
		goto x
	}
	au = base.F64_mul(base.F64_mul(b, b), base.F64_add(base.F64_mul(b, float64(-0.3333333333333333)), float64(0.5)))
	if g == 0 {
		goto y
	}
	av = base.F64_convert_i32_s(g)
	d = base.F64_sub(base.F64_mul(av, float64(0.6931471803691238)), base.F64_sub(base.F64_add(au, base.F64_mul(av, float64(-1.9082149292705877e-10))), b))
	goto b
x:
	if g == 0 {
		aw = float64(0)
		goto u
	}
	at = base.F64_convert_i32_s(g)
	d = base.F64_add(base.F64_mul(at, float64(0.6931471803691238)), base.F64_mul(at, float64(1.9082149292705877e-10)))
	goto b
y:
	d = base.F64_sub(b, au)
	goto b
s:
	F = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	if g != 0 {
		d = base.F64_sub(base.F64_mul(E, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(F, base.F64_add(base.F64_mul(E, float64(1.9082149292705877e-10)), base.F64_mul(l, base.F64_add(F, D)))), b))
		goto b
	}
	d = base.F64_add(b, base.F64_sub(base.F64_mul(l, base.F64_add(F, D)), F))
	goto b
t:
	d = base.F64_sub(b, base.F64_mul(l, base.F64_sub(b, D)))
	goto b
j:
	return float64(0)
k:
	ax = float64(-1)
	v = base.F64_add(base.F64_add(l0, l0), base.F64_div(ax, base.F64_add(l0, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), ax)))))
	P = base.I64_reinterpret_f64(v)
	S = base.I32_wrap_i64(int64(uint64(P) >> 32))
	if S <= 1048575 {
		goto z
	}
	G = v
	ah = 0
	s = S
A:
	if 2146435072 <= s {
		goto B
	}
	ai = 20
	aj = 1048575
	B = s & aj
	ak = B + 614244
	h = s>>(uint(ai)%32) + ah + int32(uint32(ak)>>(uint(ai)%32)) - 1023
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(G)&4294967295|base.I64_extend_i32_u(ak&1048576|B^1072693248)<<32), float64(-1))
	al = 2
	if uint32((s+al)&aj) <= uint32(al) {
		goto C
	}
	o = base.F64_div(c, base.F64_add(c, float64(2)))
	X = base.F64_mul(o, o)
	p = base.F64_mul(X, X)
	H = base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(X, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))
	I = base.F64_convert_i32_s(h)
	if 0 < B-398458|(440401-B) {
		goto D
	}
	if h == 0 {
		goto E
	}
	aC = base.F64_sub(base.F64_mul(I, float64(0.6931471803691238)), base.F64_sub(base.F64_add(base.F64_mul(o, base.F64_sub(c, H)), base.F64_mul(I, float64(-1.9082149292705877e-10))), c))
F:
	e = aC
c:
	return e
z:
	if base.I32_wrap_i64(P)|S&2147483647 == 0 {
		goto G
	}
	if P < 0 {
		goto H
	}
	ay = base.F64_mul(v, float64(1.8014398509481984e+16))
	G = ay
	ah = -54
	s = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ay)) >> 32))
	goto A
G:
	aP = *(*float64)(unsafe.Add(Z, _consts[13]))
	e = base.F64_div(float64(-1.8014398509481984e+16), aP)
	goto c
H:
	e = base.F64_div(base.F64_sub(v, v), float64(0))
	goto c
B:
	e = base.F64_add(G, G)
	goto c
C:
	if base.F64_eq(c, float64(0)) != 0 {
		goto I
	}
	aA = base.F64_mul(base.F64_mul(c, c), base.F64_add(base.F64_mul(c, float64(-0.3333333333333333)), float64(0.5)))
	if h == 0 {
		goto J
	}
	aB = base.F64_convert_i32_s(h)
	e = base.F64_sub(base.F64_mul(aB, float64(0.6931471803691238)), base.F64_sub(base.F64_add(aA, base.F64_mul(aB, float64(-1.9082149292705877e-10))), c))
	goto c
I:
	if h == 0 {
		aC = float64(0)
		goto F
	}
	az = base.F64_convert_i32_s(h)
	e = base.F64_add(base.F64_mul(az, float64(0.6931471803691238)), base.F64_mul(az, float64(1.9082149292705877e-10)))
	goto c
J:
	e = base.F64_sub(c, aA)
	goto c
D:
	J = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	if h != 0 {
		e = base.F64_sub(base.F64_mul(I, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(J, base.F64_add(base.F64_mul(I, float64(1.9082149292705877e-10)), base.F64_mul(o, base.F64_add(J, H)))), c))
		goto c
	}
	e = base.F64_add(c, base.F64_sub(base.F64_mul(o, base.F64_add(J, H)), J))
	goto c
E:
	e = base.F64_sub(c, base.F64_mul(o, base.F64_sub(c, H)))
	goto c
d:
	f = aN
	goto a
e:
	N = base.F64_div(x, base.F64_add(x, float64(2)))
	j = base.F64_mul(N, N)
	aL = base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(0.14798198605116586)), float64(0.15313837699209373))), float64(0.1818357216161805))), float64(0.22222198432149784))), float64(0.2857142874366239))), float64(0.3999999999940942))), float64(0.6666666666666735)))
	if V == 0 {
		goto K
	}
	aM = base.F64_convert_i32_s(V)
	aN = base.F64_sub(base.F64_mul(aM, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(y, base.F64_add(base.F64_add(aK, base.F64_mul(aM, float64(1.9082149292705877e-10))), base.F64_mul(N, base.F64_add(y, aL)))), x))
	goto d
f:
	u = ao & 1048575
	if uint32(u) <= 434333 {
		goto L
	}
	ap = int32(uint32(1048576-u) >> 2)
	aq = u | 1071644672
	k = U - 1022
M:
	i = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(aq)<<32|aa&4294967295), float64(-1))
	aG = base.F64_mul(i, base.F64_mul(i, float64(0.5)))
	if ap != 0 {
		x = i
		V = k
		y = aG
		aK = L
		goto e
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto N
	}
	aI = base.F64_mul(aG, base.F64_add(base.F64_mul(i, float64(-0.6666666666666666)), float64(1)))
	if k == 0 {
		goto O
	}
	aJ = base.F64_convert_i32_s(k)
	f = base.F64_sub(base.F64_mul(aJ, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(aI, base.F64_add(L, base.F64_mul(aJ, float64(1.9082149292705877e-10)))), i))
	goto a
P:
	U = int32(uint32(t) >> 20)
	ao = t
	L = Y
	aa = z
	goto f
g:
	aE = float64(1)
	K = base.F64_add(a, aE)
	Q = base.I64_reinterpret_f64(K)
	an = base.I32_wrap_i64(Q >> 52)
	if 1023 < an {
		goto Q
	}
	aF = base.F64_sub(a, base.F64_add(K, float64(-1)))
R:
	U = an
	ao = base.I32_wrap_i64(int64(uint64(Q) >> 32))
	L = base.F64_div(aF, K)
	aa = Q
	goto f
m:
	if 4845873199050653695 < uint64(z) {
		goto P
	}
	goto g
S:
	if 3218259651 < uint32(t-1) {
		goto g
	}
	x = a
	V = 0
	y = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	aK = Y
	goto e
l:
	T = t & 2147483647
	if 1072693248 <= uint32(T) {
		goto T
	}
	if 1042284543 < uint32(T) {
		goto S
	}
	am = 0
	if base.B2i32(base.F64_gt(base.F64_add(a, float64(1.8014398509481984e+16)), float64(0)) == am)|base.B2i32(1016070144 <= uint32(T)) == am {
		goto U
	}
	f = base.F64_add(a, base.F64_mul(base.F64_mul(a, a), float64(-0.5)))
	goto a
T:
	if base.F64_eq(a, float64(-1)) == 0 {
		aD = base.F64_sub(a, a)
		f = base.F64_div(aD, aD)
		goto a
	}
	aQ = *(*float64)(unsafe.Add(Z, _consts[14]))
	f = base.F64_div(float64(-1.8014398509481984e+16), aQ)
	goto a
U:
	f = a
	goto a
Q:
	aF = base.F64_add(base.F64_sub(a, K), aE)
	goto R
L:
	ap = u
	aq = u | 1072693248
	k = U - 1023
	goto M
N:
	if k == 0 {
		aN = Y
		goto d
	}
	aH = base.F64_convert_i32_s(k)
	f = base.F64_add(base.F64_mul(aH, float64(0.6931471803691238)), base.F64_add(L, base.F64_mul(aH, float64(1.9082149292705877e-10))))
	goto a
O:
	f = base.F64_sub(i, aI)
	goto a
K:
	f = base.F64_sub(x, base.F64_sub(y, base.F64_mul(N, base.F64_add(y, aL))))
	goto a
}
func Fn1692(m *base.Module, l0 float64) float64 {
	V := m.M
	var q, j, r, x int64
	var k, f, s, y, z, t, A, g, B, C, e, u int32
	var D, l, v, E, a, w, U, F, G, n, H, o, c, I, J, K float64
	var L, h, i, N, p, d, O, P, Q, b, R, S, T float64
	q = base.I64_reinterpret_f64(l0)
	k = base.I32_wrap_i64(int64(uint64(q)>>32)) & 2147483647
	if 1072693249 <= uint32(k|base.B2i32(base.I32_wrap_i64(q) != 0)) {
		goto f
	}
	if k == 1072693248 {
		goto g
	}
	if base.B2i32(uint32(k) < 1043333120)&base.F64_gt(base.F64_add(l0, float64(1e+300)), float64(0)) != 0 {
		goto h
	}
	l = base.F64_abs(l0)
	v = base.F64_add(l, l)
	E = base.F64_sub(float64(1), l)
	if uint32(k) <= 1071644671 {
		goto i
	}
	a = base.F64_div(v, E)
j:
	w = float64(0)
	j = base.I64_reinterpret_f64(a)
	f = base.I32_wrap_i64(int64(uint64(j) >> 32))
	if f <= 1071284857 {
		goto k
	}
	if uint64(j) < 9218868437227405312 {
		goto l
	}
	b = base.F64_add(a, a)
a:
	R = base.F64_mul(b, float64(0.5))
	if q < 0 {
		goto m
	}
	S = R
n:
	T = S
o:
	return T
f:
	D = base.F64_sub(l0, l0)
	return base.F64_div(D, D)
g:
	return base.F64_div(l0, float64(0))
h:
	T = l0
	goto o
i:
	a = base.F64_add(v, base.F64_div(base.F64_mul(l, v), E))
	goto j
b:
	b = Q
	goto a
c:
	p = base.F64_div(h, base.F64_add(h, float64(2)))
	d = base.F64_mul(p, p)
	O = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.15313837699209373))), float64(0.1818357216161805))), float64(0.22222198432149784))), float64(0.2857142874366239))), float64(0.3999999999940942))), float64(0.6666666666666735)))
	if u == 0 {
		goto p
	}
	P = base.F64_convert_i32_s(u)
	Q = base.F64_sub(base.F64_mul(P, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(i, base.F64_add(base.F64_add(N, base.F64_mul(P, float64(1.9082149292705877e-10))), base.F64_mul(p, base.F64_add(i, O)))), h))
	goto b
d:
	g = A & 1048575
	if uint32(g) <= 434333 {
		goto q
	}
	B = int32(uint32(1048576-g) >> 2)
	C = g | 1071644672
	e = t - 1022
r:
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(C)<<32|x&4294967295), float64(-1))
	I = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	if B != 0 {
		h = c
		u = e
		i = I
		N = o
		goto c
	}
	if base.F64_eq(c, float64(0)) != 0 {
		goto s
	}
	K = base.F64_mul(I, base.F64_add(base.F64_mul(c, float64(-0.6666666666666666)), float64(1)))
	if e == 0 {
		goto t
	}
	L = base.F64_convert_i32_s(e)
	b = base.F64_sub(base.F64_mul(L, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(K, base.F64_add(o, base.F64_mul(L, float64(1.9082149292705877e-10)))), c))
	goto a
u:
	t = int32(uint32(f) >> 20)
	A = f
	o = w
	x = j
	goto d
e:
	G = float64(1)
	n = base.F64_add(a, G)
	r = base.I64_reinterpret_f64(n)
	z = base.I32_wrap_i64(r >> 52)
	if 1023 < z {
		goto v
	}
	H = base.F64_sub(a, base.F64_add(n, float64(-1)))
w:
	t = z
	A = base.I32_wrap_i64(int64(uint64(r) >> 32))
	o = base.F64_div(H, n)
	x = r
	goto d
l:
	if 4845873199050653695 < uint64(j) {
		goto u
	}
	goto e
x:
	if 3218259651 < uint32(f-1) {
		goto e
	}
	h = a
	u = 0
	i = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	N = w
	goto c
k:
	s = f & 2147483647
	if 1072693248 <= uint32(s) {
		goto y
	}
	if 1042284543 < uint32(s) {
		goto x
	}
	y = 0
	if base.B2i32(base.F64_gt(base.F64_add(a, float64(1.8014398509481984e+16)), float64(0)) == y)|base.B2i32(1016070144 <= uint32(s)) == y {
		goto z
	}
	b = base.F64_add(a, base.F64_mul(base.F64_mul(a, a), float64(-0.5)))
	goto a
y:
	if base.F64_eq(a, float64(-1)) == 0 {
		F = base.F64_sub(a, a)
		b = base.F64_div(F, F)
		goto a
	}
	U = *(*float64)(unsafe.Add(V, _consts[14]))
	b = base.F64_div(float64(-1.8014398509481984e+16), U)
	goto a
z:
	b = a
	goto a
v:
	H = base.F64_add(base.F64_sub(a, n), G)
	goto w
q:
	B = g
	C = g | 1072693248
	e = t - 1023
	goto r
s:
	if e == 0 {
		Q = w
		goto b
	}
	J = base.F64_convert_i32_s(e)
	b = base.F64_add(base.F64_mul(J, float64(0.6931471803691238)), base.F64_add(o, base.F64_mul(J, float64(1.9082149292705877e-10))))
	goto a
t:
	b = base.F64_sub(c, K)
	goto a
p:
	b = base.F64_sub(h, base.F64_sub(i, base.F64_mul(p, base.F64_add(i, O))))
	goto a
m:
	S = base.F64_neg(R)
	goto n
}
func Fn1737(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, d, E, i, F, q, r, f, l, s, G, H, j, c, n int32
	var k, t, o, I, J, K, L, N, O, P, Q, R, S, u, p, v int32
	var g, T, U, e, w, h, V, W, x, X, Y, Z, y, aa, ab, ac int32
	var ad, ae, af, ag, ah, z, A, B, ai, aj, ak, al, am int32
	_, _ = al, am
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25375664
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return l0
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if E == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	q = 32 - F
	r = int32(1) << (uint(q) % 32)
	f = i + r<<2
	l = i
	s = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(G) {
		goto h
	}
i:
	z = s - 1
	if z != 0 {
		f = f + 12
		l = l + 4
		s = z
		goto g
	}
	A = int32(16) << (uint(q) % 32)
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai+160)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if ak == 5 {
		goto j
	}
k:
	am = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+48)), base.Ui32(A)))
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
h:
	H = m.G0
	j = H - 16
	m.G0 = j
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c == 0 {
		goto a
	}
	n = f + 4
	k = c & -1048576
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		goto l
	}
	g = t
m:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if n == U {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1413(m, g+128, j+12)
	a = m.M
	b = m.StepsLeft
a:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	switch e & 7 {
	case 0, 4:
		goto o
	default:
	}
b:
	m.G0 = j + 16
	goto i
l:
	o = *(*int32)(unsafe.Add(a, uint32(k)+32))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if I == 0 {
		goto a
	}
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(J)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		p = c
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if K == 1 {
		goto p
	}
q:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, Q, c, S)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if u == 0 {
		goto a
	}
	p = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if v == 0 {
		goto a
	}
	g = v
	goto m
p:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if N != P {
		p = c
		goto d
	}
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = 0
	goto a
o:
	w = e & -8
	h = e & -1048576
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(w-8)))
	x = W & -4
s:
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if Y == 0 {
		goto b
	}
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(Z)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aa == 1 {
		goto t
	}
u:
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, af, w, ah)
	a = m.M
	b = m.StepsLeft
	goto b
r:
	x = h + 32
	goto s
t:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ac != ae {
		goto b
	}
	goto u
j:
	al = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+56)), base.Ui32(A)))
	goto k
}
func Fn1841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var n, d, g, h, o, i, j int32
	var e, k int64
	var l, p, f, b float64
	n = m.G0
	d = n - 16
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
	m.StepsLeft = a - 1
	o = Fn1672(m, l0, g, d+8)
	c = m.M
	a = m.StepsLeft
	if o == h {
		j = h
		goto c
	}
	p = *(*float64)(unsafe.Add(c, uint32(d)+8))
	f = p
d:
	b = base.F64_abs(f)
	i = 0
	if base.B2i32(base.F64_le(b, float64(2.147483647e+09)) == i)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807))|base.F64_ne(b, base.F64_trunc(b)) == i {
		goto e
	}
	k = base.I64_reinterpret_f64(b)
f:
	*(*int64)(unsafe.Add(c, uint32(l2))) = k
g:
	j = 1
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
a:
	*(*int64)(unsafe.Add(c, uint32(l2))) = 9221120237041090560
	goto g
b:
	if uint64(e) < 18446743528248705024 {
		goto h
	}
	l = base.F64_convert_i32_s(base.I32_wrap_i64(e))
i:
	f = l
	goto d
h:
	l = base.F64_reinterpret_i64(e)
	goto i
e:
	k = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(b)) | -541165879296
	goto f
}
func Fn1845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, o, j, c, f, p, g, q, h int32
	var d, e int64
	var k, l, r, n, s, t float64
	i = 0
	o = m.G0
	j = 16
	c = o - j
	m.G0 = c
	if l1 != 0 {
		goto b
	}
	f = 8637704
c:
	d = *(*int64)(unsafe.Add(b, uint32(f)))
	if uint64(d) <= 18446743536838639615 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn1672(m, l0, f, c+8)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		h = i
		goto a
	}
e:
	if uint32(l1) <= 1 {
		goto f
	}
	g = l2 + 24
g:
	e = *(*int64)(unsafe.Add(b, uint32(g)))
	if uint64(e) <= 18446743536838639615 {
		goto h
	}
	m.StepsLeft = a - 1
	q = Fn1672(m, l0, g, c)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		h = i
		goto a
	}
	r = *(*float64)(unsafe.Add(b, uint32(c)))
	n = r
i:
	s = *(*float64)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	t = Fn10830(m, s, n)
	b = m.M
	a = m.StepsLeft
	*(*float64)(unsafe.Add(b, uint32(l2))) = t
	h = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
b:
	f = l2 + j
	goto c
d:
	if uint64(d) < 18446743528248705024 {
		goto j
	}
	k = base.F64_convert_i32_s(base.I32_wrap_i64(d))
k:
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = k
	goto e
j:
	k = base.F64_reinterpret_i64(d)
	goto k
f:
	g = 8637704
	goto g
h:
	if uint64(e) < 18446743528248705024 {
		goto l
	}
	l = base.F64_convert_i32_s(base.I32_wrap_i64(e))
m:
	n = l
	goto i
l:
	l = base.F64_reinterpret_i64(e)
	goto m
}
func Fn1856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, c, l, n, o int32
	var g, h, p, q, f, e, i, j int64
	k = m.G0
	d = k - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if l == 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(c)+264))
	q = *(*int64)(unsafe.Add(a, uint32(c)+256))
	f = q
	e = p
b:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = e
	i = f<<23 ^ f
	j = int64(uint64(e)>>26) ^ int64(uint64(i)>>17) ^ e ^ i
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = j
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_mul(base.F64_convert_i64_u((j+e)&9007199254740991), float64(1.1102230246251565e-16))
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
c:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn943(m, d)
	a = m.M
	b = m.StepsLeft
	g = *(*int64)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn943(m, d)
	a = m.M
	b = m.StepsLeft
	h = *(*int64)(unsafe.Add(a, uint32(d)))
	if g|h == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if n != 0 {
		goto c
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(o)
	f = g
	e = h
	goto b
}
func Fn1890(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, d, h, e, q, r, s, t, i, j, u, v, w int32
	var x, k, f, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p + 4
	h = g << 3
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	switch e & 7 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	}
a:
	l = 8
	n = h - l
	if n != 0 {
		d = d + l
		h = n
		goto e
	}
	goto d
b:
	if f == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto a
g:
	j = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e ^ j
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397154)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto h
	}
	k = 2
i:
	f = k
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, 8397154)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto j
	}
	i = 2
k:
	f = i
	goto b
j:
	i = t
	goto k
h:
	k = x | j
	goto i
}
func Fn1895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, j, w, x, y, k, z, g, A, B, C, D, c, E int32
	var l, F, G, H, n, I, J, K, L, N, h, o, e, p, f, O int32
	var P, i, Q, R int32
	var q, r, s, t int64
	_ = A
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(a, uint32(v)+72))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	x = *(*int32)(unsafe.Add(a, uint32(j+56)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if y == 0 {
		goto d
	}
e:
	g = 0
	A = 8637760
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	if l == g {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	N = Fn5881(m, l0, 25515568, J, l, L, K)
	a = m.M
	b = m.StepsLeft
	h = N
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	if h != 0 {
		goto a
	}
	f = 0
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	m.G0 = c + 32
	if f == 0 {
		i = g
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f+32))) = 25430132
	i = f
c:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	m.G0 = d + 16
	m.StepsLeft = b
	return i
d:
	k = 0
	m.StepsLeft = b - 1
	z = Fn6632(m, l0, d+12, 2, 1)
	a = m.M
	b = m.StepsLeft
	if z == k {
		i = k
		goto c
	}
	goto e
a:
	o = 0
	m.StepsLeft = b - 1
	e = Fn3237(m, l0, g, 1, c+20)
	a = m.M
	b = m.StepsLeft
	if e == o {
		f = o
		goto b
	}
	q = base.I64_extend_i32_u(int32(65792))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = q | -541165879296
	if base.B2i32(q&96 == 0) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(827))
	m.StepsLeft = b - 1
	Fn1206(m, e, 1, c+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(C+2148)))
	if p != 0 {
		goto j
	}
k:
	f = e
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	G = *(*int32)(unsafe.Add(a, uint32(F)+72))
	H = *(*int32)(unsafe.Add(a, uint32(G+56)))
	n = *(*int32)(unsafe.Add(a, uint32(H+904)))
	if n == 0 {
		m.StepsLeft = b - 1
		I = Fn6768(m, l0, 0)
		a = m.M
		b = m.StepsLeft
		h = I
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	goto a
h:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e+32))) = r
	s = int64(*(*uint32)(unsafe.Add(a, _consts[16])))
	if s == r {
		goto l
	}
	t = s | -498216206336
m:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	m.StepsLeft = b - 1
	Fn1206(m, e, 1, c+24)
	a = m.M
	b = m.StepsLeft
	goto i
l:
	t = -532575944704
	goto m
j:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(p) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, e, 3, c+24)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn1925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, f, g, h, i, j, k, l, n, o, p, q int32
	var r, e, s int64
	_, _ = l, q
	d = m.G0
	b = d + -64
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8500568
		r = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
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
			s = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if e == s {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
			}
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if i != 0 {
			j = *(*int32)(unsafe.Add(a, uint32(l1)))
			k = *(*int32)(unsafe.Add(a, uint32(j)+12))
			m.StepsLeft = c - 1
			l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, 8457654)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if n == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l1)))
			p = *(*int32)(unsafe.Add(a, uint32(o)+12))
			m.StepsLeft = c - 1
			q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+24, 8457199)
			a = m.M
			c = m.StepsLeft
		}
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn1932(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, d, E, i, F, q, r, f, l, s, G, H, j, c, n int32
	var k, t, o, I, J, K, L, N, O, P, Q, R, S, u, p, v int32
	var g, T, U, e, w, h, V, W, x, X, Y, Z, y, aa, ab, ac int32
	var ad, ae, af, ag, ah, z, A, B, ai, aj, ak, al, am int32
	_, _ = al, am
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25375664
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if E == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	q = 32 - F
	r = int32(1) << (uint(q) % 32)
	f = i + r<<2
	l = i
	s = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(G) {
		goto h
	}
i:
	z = s - 1
	if z != 0 {
		f = f + 12
		l = l + 4
		s = z
		goto g
	}
	A = int32(16) << (uint(q) % 32)
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai+160)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if ak == 5 {
		goto j
	}
k:
	am = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+48)), base.Ui32(A)))
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
h:
	H = m.G0
	j = H - 16
	m.G0 = j
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c == 0 {
		goto a
	}
	n = f + 4
	k = c & -1048576
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		goto l
	}
	g = t
m:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if n == U {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1413(m, g+128, j+12)
	a = m.M
	b = m.StepsLeft
a:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	switch e & 7 {
	case 0, 4:
		goto o
	default:
	}
b:
	m.G0 = j + 16
	goto i
l:
	o = *(*int32)(unsafe.Add(a, uint32(k)+32))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if I == 0 {
		goto a
	}
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(J)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		p = c
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if K == 1 {
		goto p
	}
q:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, Q, c, S)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if u == 0 {
		goto a
	}
	p = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if v == 0 {
		goto a
	}
	g = v
	goto m
p:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if N != P {
		p = c
		goto d
	}
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = 0
	goto a
o:
	w = e & -8
	h = e & -1048576
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(w-8)))
	x = W & -4
s:
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if Y == 0 {
		goto b
	}
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(Z)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aa == 1 {
		goto t
	}
u:
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, af, w, ah)
	a = m.M
	b = m.StepsLeft
	goto b
r:
	x = h + 32
	goto s
t:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ac != ae {
		goto b
	}
	goto u
j:
	al = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+56)), base.Ui32(A)))
	goto k
}
func Fn1940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, h, g, i, o, p, q, j, k, l, c, e, r, s, t int32
	var u, v, w, x, y, z, A, B, C, n int32
	_, _, _, _, _ = q, t, w, z, C
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		h = d & 3
		if h != 0 {
			g = f
			i = h
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				o = *(*int32)(unsafe.Add(b, uint32(l1)))
				p = *(*int32)(unsafe.Add(b, uint32(o)+12))
				m.StepsLeft = a - 1
				q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, 8537757)
				b = m.M
				a = m.StepsLeft
				j = g + 12
				k = i - 1
				if k != 0 {
					g = j
					i = k
					continue
				}
				break
				break
			}
			l = j
		} else {
			l = f
		}
		if uint32((d-1)&1073741823) < 3 {
		} else {
			c = l
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				e = 8537757
				r = *(*int32)(unsafe.Add(b, uint32(l1)))
				s = *(*int32)(unsafe.Add(b, uint32(r)+12))
				m.StepsLeft = a - 1
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, e)
				b = m.M
				a = m.StepsLeft
				u = *(*int32)(unsafe.Add(b, uint32(l1)))
				v = *(*int32)(unsafe.Add(b, uint32(u)+12))
				m.StepsLeft = a - 1
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, e)
				b = m.M
				a = m.StepsLeft
				x = *(*int32)(unsafe.Add(b, uint32(l1)))
				y = *(*int32)(unsafe.Add(b, uint32(x)+12))
				m.StepsLeft = a - 1
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+24, e)
				b = m.M
				a = m.StepsLeft
				A = *(*int32)(unsafe.Add(b, uint32(l1)))
				B = *(*int32)(unsafe.Add(b, uint32(A)+12))
				m.StepsLeft = a - 1
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+36, e)
				b = m.M
				a = m.StepsLeft
				n = c + 48
				if n != f+d*12 {
					c = n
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
func Fn1946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, h, Z, c, n, d, H, i, I, aa, ab, J, r, s, t, K int32
	var ac, ad, ae, af, ag, o, e, L, j, N, ah, ai, O, u, v, w int32
	var P, aj, ak, al, am, an, p, f, Q, k, R, ao, ap, S, x, y int32
	var z, T, aq, ar, as, at, au, q, g, U, l, V, av, aw, W, A int32
	var B, C, X, ax, ay, az, aA, aB int32
	var aC, D, aD, E, aE, F, aF, G int64
	Y = m.G0
	h = Y - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	m.StepsLeft = b - 1
	c = Fn6851(m, l0, 25377616, 8637760, h)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto j
	}
k:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
j:
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(h))) = aC | -498216206336
	n = 0
	D = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = D
	if uint64(D) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D)&-1048576)))
	if d == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if H != c {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(n) < uint32(i) {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+196))
	J = ab + i
	if uint32(J) < uint32(n) {
		goto e
	}
	r = 1
	s = J
m:
	if uint32(n) < uint32(i) {
		goto n
	}
	t = i
o:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = t
	if uint32(r) < uint32(s) {
		goto p
	}
	K = r
q:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = K - t
r:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = -541165879295
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	*(*int64)(unsafe.Add(a, uint32(h))) = aD | -498216206336
	o = 2
	E = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = E
	if uint64(E) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if e == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if L != c {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(o) < uint32(j) {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+196))
	O = ai + j
	if uint32(O) < uint32(o) {
		goto f
	}
	u = 3
	v = O
t:
	if uint32(o) < uint32(j) {
		goto u
	}
	w = j
v:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = w
	if uint32(u) < uint32(v) {
		goto w
	}
	P = u
x:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = P - w
y:
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(l4))))
	*(*int64)(unsafe.Add(a, uint32(h))) = aE | -498216206336
	p = 3
	F = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = F
	if uint64(F) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F)&-1048576)))
	if f == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if Q != c {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(p) < uint32(k) {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+196))
	S = ap + k
	if uint32(S) < uint32(p) {
		goto g
	}
	x = 4
	y = S
A:
	if uint32(p) < uint32(k) {
		goto B
	}
	z = k
C:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = z
	if uint32(x) < uint32(y) {
		goto D
	}
	T = x
E:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = T - z
F:
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(h))) = aF | -498216206336
	q = 4
	G = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = G
	if uint64(G) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(G)&-1048576)))
	if g == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if U != c {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(q) < uint32(l) {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+196))
	W = aw + l
	if uint32(W) < uint32(q) {
		goto h
	}
	A = 5
	B = W
H:
	if uint32(q) < uint32(l) {
		goto I
	}
	C = l
J:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = C
	if uint32(A) < uint32(B) {
		goto K
	}
	X = A
L:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = X - C
M:
	goto k
N:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto r
e:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if ac != 1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ad != 0 {
		goto a
	}
	if H != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = c
	af = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(af) < uint32(ag) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	I = 1
	if uint32(I) < uint32(i) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+196))
	r = I
	s = aa + i
	goto m
n:
	t = n
	goto o
p:
	K = s
	goto q
O:
	m.StepsLeft = b - 1
	ae = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto N
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto y
f:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aj != 1 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ak != 0 {
		goto b
	}
	if L != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = c
	am = *(*int32)(unsafe.Add(a, uint32(e)+172))
	an = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(am) < uint32(an) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	N = 3
	if uint32(N) < uint32(j) {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+196))
	u = N
	v = ah + j
	goto t
u:
	w = o
	goto v
w:
	P = v
	goto x
R:
	m.StepsLeft = b - 1
	al = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto Q
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto F
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if aq != 1 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ar != 0 {
		goto c
	}
	if Q != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = c
	at = *(*int32)(unsafe.Add(a, uint32(f)+172))
	au = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(at) < uint32(au) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto c
z:
	R = 4
	if uint32(R) < uint32(k) {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+196))
	x = R
	y = ao + k
	goto A
B:
	z = p
	goto C
D:
	T = y
	goto E
U:
	m.StepsLeft = b - 1
	as = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto T
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto M
h:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if ax != 1 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ay != 0 {
		goto d
	}
	if U != 0 {
		goto X
	}
i:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(g)+172))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(aA) < uint32(aB) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto d
G:
	V = 5
	if uint32(V) < uint32(l) {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+196))
	A = V
	B = av + l
	goto H
I:
	C = q
	goto J
K:
	X = B
	goto L
X:
	m.StepsLeft = b - 1
	az = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto W
	}
	goto i
	goto i
}
func Fn1960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, f, X, o, c, C, D, E, F, Y, g, p, j, G, k, q int32
	var Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, d, H, h, I int32
	var ak, al, J, t, u, v, K, am, an, ao, ap, aq, l, L, n, r int32
	var ar, w, as, at, au, av, aw, ax, ay, az, aA, aB, e, N, i, O int32
	var aC, aD, P, x, y, z, Q, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, R, S, T, aN, U, A, aO, V, B int64
	W = m.G0
	f = W - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	X = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	o = f + 32
	m.StepsLeft = b - 1
	c = Fn6851(m, l0, 25377664, 8637760, o)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto h
	}
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return c
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aK
	D = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aM
	F = 16
	Y = m.G0
	g = Y - F
	m.G0 = g
	if C != 0 {
		goto j
	}
	R = -532575944704
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = R
	p = g + 8
	m.StepsLeft = b - 1
	Fn1206(m, c, 0, p)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -541165879296
	m.StepsLeft = b - 1
	Fn1206(m, c, 9, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1206(m, c, 5, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1206(m, c, 6, f+24)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto l
	}
	S = -532575944704
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	m.StepsLeft = b - 1
	Fn1206(m, c, 7, p)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto n
	}
	T = -532575944704
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = T
	m.StepsLeft = b - 1
	Fn1206(m, c, 8, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1206(m, c, 1, f+F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1206(m, c, 2, f+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + 16
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aN | -541165879296
	j = 9
	G = c + 88
	U = *(*int64)(unsafe.Add(a, uint32(G)))
	if uint64(U) < 18446743571198377984 {
		goto c
	}
	k = base.I32_wrap_i64(U)
	q = k & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if Z != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if aa == 0 {
		goto c
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ac == 1 {
		goto p
	}
q:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, k, aj)
	a = m.M
	b = m.StepsLeft
c:
	A = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(G))) = A
	if uint64(A) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&-1048576)))
	if d == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if H != c {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(j) < uint32(h) {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+196))
	J = al + h
	if uint32(J) < uint32(j) {
		goto e
	}
	t = 10
	u = J
s:
	if uint32(j) < uint32(h) {
		goto t
	}
	v = h
u:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = v
	if uint32(t) < uint32(u) {
		goto v
	}
	K = t
w:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = K - v
x:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aO
	l = 10
	L = c + 96
	V = *(*int64)(unsafe.Add(a, uint32(L)))
	if uint64(V) < 18446743571198377984 {
		goto d
	}
	n = base.I32_wrap_i64(V)
	r = n & -1048576
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if ar != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(r)+32))
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if as == 0 {
		goto d
	}
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(at)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if au == 1 {
		goto y
	}
z:
	az = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, az, n, aB)
	a = m.M
	b = m.StepsLeft
d:
	B = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(L))) = B
	if uint64(B) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(B)&-1048576)))
	if e == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if N != c {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(l) < uint32(i) {
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+196))
	P = aD + i
	if uint32(P) < uint32(l) {
		goto f
	}
	x = 11
	y = P
B:
	if uint32(l) < uint32(i) {
		goto C
	}
	z = i
D:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = z
	if uint32(x) < uint32(y) {
		goto E
	}
	Q = x
F:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = Q - z
G:
	goto i
j:
	R = base.I64_extend_i32_u(C) | -498216206336
	goto k
l:
	S = base.I64_extend_i32_u(D) | -498216206336
	goto m
n:
	T = base.I64_extend_i32_u(E) | -498216206336
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto c
	}
	goto q
H:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto x
e:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if am != 1 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if an != 0 {
		goto a
	}
	if H != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = c
	ap = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(ap) < uint32(aq) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	I = 10
	if uint32(I) < uint32(h) {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+196))
	t = I
	u = ak + h
	goto s
t:
	v = j
	goto u
v:
	K = u
	goto w
I:
	m.StepsLeft = b - 1
	ao = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto H
	}
	goto J
y:
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+68))
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax+172)))
	if aw != ay {
		goto d
	}
	goto z
K:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto G
f:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aE != 1 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if aF != 0 {
		goto b
	}
	if N != 0 {
		goto L
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = c
	aH = *(*int32)(unsafe.Add(a, uint32(e)+172))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aH) < uint32(aI) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
A:
	O = 11
	if uint32(O) < uint32(i) {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+196))
	x = O
	y = aC + i
	goto B
C:
	z = l
	goto D
E:
	Q = y
	goto F
L:
	m.StepsLeft = b - 1
	aG = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto K
	}
	goto g
	goto g
}
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, e, j, f, d, k, l, g int32
	var h int64
	i = m.G0
	b = i - 16
	m.G0 = b
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h&-4294967296 != -498216206336 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 8480858
		m.StepsLeft = c - 1
		Fn11038(m, l0, 55, b, 1)
		a = m.M
		c = m.StepsLeft
		g = 0
	} else {
		*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(h)
		e = 12
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		if l1 != 0 {
			f = l2 + 16
		} else {
			f = 8637704
		}
		m.StepsLeft = c - 1
		d = Fn1976(m, l0, b+e, f)
		a = m.M
		c = m.StepsLeft
		if d != 0 {
			*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(d) | -498216206336
		} else {
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(k))) = l
		g = base.B2i32(d != 0)
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return g
}
func Fn2001(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, d, aB, o, W, X, aC, s, t, u, v, Y, Z, f, c, g int32
	var h, aD, k, w, aE, aF, aG, aa, l, x, y, z, A, B, ab, p int32
	var ac, ad, ae, af, ag, aH, aI, q, aJ, i, C, aK, aL, aM, aN, D int32
	var n, j, e, ah, E, F, G, ai, aj, ak, H, al, I, am, J, K int32
	var L, an, ao, ap, N, aq, O, ar, P, Q, R, as, at, au, S, av int32
	var T, r, aw int32
	var U, V, ax, ay, az int64
	_, _ = aD, aJ
	aA = m.G0
	d = aA - 16
	m.G0 = d
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	o = d + 8
	if aB != 0 {
		goto g
	}
	U = 2
h:
	W = base.I32_wrap_i64(U)
	if W != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(U)
	X = d + 7
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch aC - 2 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
a:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	V = base.I64_extend_i32_u(e)
	ax = *(*int64)(unsafe.Add(a, _consts[18]))
	if V == int64(uint64(ax)>>32) {
		goto m
	}
n:
	ay = *(*int64)(unsafe.Add(a, _consts[19]))
	if V == int64(uint64(ay)>>32) {
		goto o
	}
p:
	az = *(*int64)(unsafe.Add(a, _consts[20]))
	if V == int64(uint64(az)>>32) {
		goto q
	}
r:
	r = 0
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(r == 0)
g:
	U = 3
	goto h
i:
	base.MemoryCopy(m, o, l0, W)
	goto j
b:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(j)
	goto a
l:
	x = d + 8
	y = 25381072
	z = 420
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(uint32(z) >> 1)
	B = y + A<<2
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	p = 8
	ac = 65535
	ad = (ab<<(uint(p)%32) | int32(uint32(ab)>>(uint(p)%32))) & ac
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	af = (ae<<(uint(p)%32) | int32(uint32(ae)>>(uint(p)%32))) & ac
	if ad != af {
		goto t
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	q = aH - aI
u:
	aJ = base.B2i32(q < 0)
	if q < 0 {
		goto v
	}
	i = y
w:
	if q < 0 {
		goto x
	}
	C = A
y:
	if C != 0 {
		y = i
		z = C
		goto s
	}
	if i == 25382752 {
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	if aK^aL|(aM^aN) != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i+1680)))
	if D == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn1018(m, D)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto z
	}
	if n == 0 {
		j = n
		goto b
	}
	base.MemoryCopy(m, x, D, n)
	j = n
	goto b
k:
	aw = 8
	s = d + aw
	t = 25381008
	u = aw
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(uint32(u) >> 1)
	Y = 3
	Z = t + v*Y
	f = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	c = 8
	g = 65535
	h = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	aD = base.B2i32((f<<(uint(c)%32)|int32(uint32(f)>>(uint(c)%32)))&g-(h<<(uint(c)%32)|int32(uint32(h)>>(uint(c)%32)))&g < 0)
	if (f<<(uint(c)%32)|int32(uint32(f)>>(uint(c)%32)))&g-(h<<(uint(c)%32)|int32(uint32(h)>>(uint(c)%32)))&g < 0 {
		goto B
	}
	k = t
C:
	if (f<<(uint(c)%32)|int32(uint32(f)>>(uint(c)%32)))&g-(h<<(uint(c)%32)|int32(uint32(h)>>(uint(c)%32)))&g < 0 {
		goto D
	}
	w = v
E:
	if w != 0 {
		t = k
		u = w
		goto A
	}
	if k == 25381032 {
		goto a
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aE != aF {
		goto a
	}
	aG = base.I32_div_s(k-25381008, int32(3))
	aa = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[21])))
	m.StepsLeft = b - 1
	l = Fn1018(m, aa)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto F
	}
	if l == 0 {
		j = l
		goto b
	}
	base.MemoryCopy(m, s, aa, l)
	j = l
	goto b
B:
	k = Z + Y
	goto C
D:
	w = u + (v ^ -1)
	goto E
F:
	j = 0
	goto b
t:
	if uint32(ad) < uint32(af) {
		goto G
	}
	ag = 1
H:
	q = ag
	goto u
G:
	ag = -1
	goto H
v:
	i = B + 4
	goto w
x:
	C = z + (A ^ -1)
	goto y
z:
	j = 0
	goto b
m:
	ah = base.I32_wrap_i64(ax)
	E = 0
	if e == E {
		I = E
		goto d
	}
	F = o
	G = ah
	ai = e
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aj == ak {
		goto J
	}
	I = aj - ak
d:
	if I == 0 {
		r = ah
		goto c
	}
	goto n
J:
	H = 1
	al = ai - H
	if al != 0 {
		F = F + H
		G = G + H
		ai = al
		goto I
	}
	I = E
	goto d
o:
	am = base.I32_wrap_i64(ay)
	J = 0
	if e == J {
		O = J
		goto e
	}
	K = o
	L = am
	an = e
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ao == ap {
		goto L
	}
	O = ao - ap
e:
	if O == 0 {
		r = am
		goto c
	}
	goto p
L:
	N = 1
	aq = an - N
	if aq != 0 {
		K = K + N
		L = L + N
		an = aq
		goto K
	}
	O = J
	goto e
q:
	ar = base.I32_wrap_i64(az)
	P = 0
	if e == P {
		T = P
		goto f
	}
	Q = o
	R = ar
	as = e
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if at == au {
		goto N
	}
	T = at - au
f:
	if T == 0 {
		r = ar
		goto c
	}
	goto r
N:
	S = 1
	av = as - S
	if av != 0 {
		Q = Q + S
		R = R + S
		as = av
		goto M
	}
	T = P
	goto f
}
func Fn2035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, k, u, C, c, ak, l, al, aU, aV, am, D, E, F, an, aW int32
	var aX, aY, aZ, a0, v, d, ao, n, ap, a1, a2, aq, G, H, I, ar int32
	var a3, a4, a5, a6, a7, w, e, as, o, at, a8, a9, au, J, K, L int32
	var av, ba, bb, bc, bd, be, x, f, aw, p, ax, bf, bg, ay, N, O int32
	var P, az, bh, bi, bj, bk, bl, y, g, aA, q, aB, bm, bn, aC, Q int32
	var R, S, aD, bo, bp, bq, br, bs, z, h, aE, r, aF, bt, bu, aG int32
	var T, U, V, aH, bv, bw, bx, by, bz, A, i, aI, s, aJ, bA, bB int32
	var aK, W, X, Y, aL, bC, bD, bE, bF, bG, B, j, aM, t, aN, bH int32
	var bI, aO, Z, aa, ab, aP, bJ, bK, bL, bM, bN int32
	var aQ, ac, ad, ae, af, aR, ag, aS, ah, ai, aj int64
	aT = m.G0
	k = aT - 16
	m.G0 = k
	if l1 != 0 {
		goto r
	}
	aQ = -532575944704
s:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aQ
	u = 0
	C = k + 8
	ac = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = ac
	if uint64(ac) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac)&-1048576)))
	if c == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ak != l0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(u) < uint32(l) {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+196))
	am = aV + l
	if uint32(am) < uint32(u) {
		goto i
	}
	D = 1
	E = am
u:
	if uint32(u) < uint32(l) {
		goto v
	}
	F = l
w:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = F
	if uint32(D) < uint32(E) {
		goto x
	}
	an = D
y:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = an - F
z:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = -541165879296
	v = 9
	ad = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = ad
	if uint64(ad) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad)&-1048576)))
	if d == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ao != l0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(v) < uint32(n) {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aq = a2 + n
	if uint32(aq) < uint32(v) {
		goto j
	}
	G = 10
	H = aq
B:
	if uint32(v) < uint32(n) {
		goto C
	}
	I = n
D:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = I
	if uint32(G) < uint32(H) {
		goto E
	}
	ar = G
F:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ar - I
G:
	w = 5
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = ae
	if uint64(ae) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ae)&-1048576)))
	if e == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if as != l0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(w) < uint32(o) {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	au = a9 + o
	if uint32(au) < uint32(w) {
		goto k
	}
	J = 6
	K = au
I:
	if uint32(w) < uint32(o) {
		goto J
	}
	L = o
K:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = L
	if uint32(J) < uint32(K) {
		goto L
	}
	av = J
M:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = av - L
N:
	x = 6
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = af
	if uint64(af) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(af)&-1048576)))
	if f == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aw != l0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(x) < uint32(p) {
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ay = bg + p
	if uint32(ay) < uint32(x) {
		goto l
	}
	N = 7
	O = ay
P:
	if uint32(x) < uint32(p) {
		goto Q
	}
	P = p
R:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = P
	if uint32(N) < uint32(O) {
		goto S
	}
	az = N
T:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = az - P
U:
	if l4 != 0 {
		goto V
	}
	aR = -532575944704
W:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aR
	y = 7
	ag = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ag
	if uint64(ag) < 18446743571198377984 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ag)&-1048576)))
	if g == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if aA != l0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(y) < uint32(q) {
		goto X
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aC = bn + q
	if uint32(aC) < uint32(y) {
		goto m
	}
	Q = 8
	R = aC
Y:
	if uint32(y) < uint32(q) {
		goto Z
	}
	S = q
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = S
	if uint32(Q) < uint32(R) {
		goto ab
	}
	aD = Q
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = aD - S
ad:
	if l5 != 0 {
		goto ae
	}
	aS = -532575944704
af:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aS
	z = 8
	ah = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = ah
	if uint64(ah) < 18446743571198377984 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ah)&-1048576)))
	if h == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if aE != l0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(z) < uint32(r) {
		goto ag
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aG = bu + r
	if uint32(aG) < uint32(z) {
		goto n
	}
	T = 9
	U = aG
ah:
	if uint32(z) < uint32(r) {
		goto ai
	}
	V = r
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = V
	if uint32(T) < uint32(U) {
		goto ak
	}
	aH = T
al:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = aH - V
am:
	A = 1
	ai = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = ai
	if uint64(ai) < 18446743571198377984 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ai)&-1048576)))
	if i == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if aI != l0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(A) < uint32(s) {
		goto an
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aK = bB + s
	if uint32(aK) < uint32(A) {
		goto o
	}
	W = 2
	X = aK
ao:
	if uint32(A) < uint32(s) {
		goto ap
	}
	Y = s
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = Y
	if uint32(W) < uint32(X) {
		goto ar
	}
	aL = W
as:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = aL - Y
at:
	B = 2
	aj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = aj
	if uint64(aj) < 18446743571198377984 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aj)&-1048576)))
	if j == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if aM != l0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(B) < uint32(t) {
		goto au
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)+196))
	aO = bI + t
	if uint32(aO) < uint32(B) {
		goto p
	}
	Z = 3
	aa = aO
av:
	if uint32(B) < uint32(t) {
		goto aw
	}
	ab = t
ax:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ab
	if uint32(Z) < uint32(aa) {
		goto ay
	}
	aP = Z
az:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = aP - ab
aA:
	m.G0 = k + 16
	m.StepsLeft = b
	return
r:
	aQ = base.I64_extend_i32_u(l1) | -498216206336
	goto s
aB:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto z
i:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aW != 1 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if aX != 0 {
		goto a
	}
	if ak != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = l0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aZ) < uint32(a0) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	al = 1
	if uint32(al) < uint32(l) {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+196))
	D = al
	E = aU + l
	goto u
v:
	F = u
	goto w
x:
	an = E
	goto y
aC:
	m.StepsLeft = b - 1
	aY = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto aB
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto G
j:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if a3 != 1 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if a4 != 0 {
		goto b
	}
	if ao != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = l0
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(a6) < uint32(a7) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto b
A:
	ap = 10
	if uint32(ap) < uint32(n) {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	G = ap
	H = a1 + n
	goto B
C:
	I = v
	goto D
E:
	ar = H
	goto F
aF:
	m.StepsLeft = b - 1
	a5 = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto aE
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto N
k:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if ba != 1 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if bb != 0 {
		goto c
	}
	if as != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = l0
	bd = *(*int32)(unsafe.Add(a, uint32(e)+172))
	be = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bd) < uint32(be) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	at = 6
	if uint32(at) < uint32(o) {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	J = at
	K = a8 + o
	goto I
J:
	L = w
	goto K
L:
	av = K
	goto M
aI:
	m.StepsLeft = b - 1
	bc = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto aH
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto U
l:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bh != 1 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if bi != 0 {
		goto d
	}
	if aw != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = l0
	bk = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bk) < uint32(bl) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto d
O:
	ax = 7
	if uint32(ax) < uint32(p) {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+196))
	N = ax
	O = bf + p
	goto P
Q:
	P = x
	goto R
S:
	az = O
	goto T
aL:
	m.StepsLeft = b - 1
	bj = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		goto aK
	}
	goto aM
V:
	aR = base.I64_extend_i32_u(l4) | -498216206336
	goto W
aN:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto ad
m:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if bo != 1 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if bp != 0 {
		goto e
	}
	if aA != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = l0
	br = *(*int32)(unsafe.Add(a, uint32(g)+172))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(br) < uint32(bs) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto e
X:
	aB = 8
	if uint32(aB) < uint32(q) {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+196))
	Q = aB
	R = bm + q
	goto Y
Z:
	S = y
	goto aa
ab:
	aD = R
	goto ac
aO:
	m.StepsLeft = b - 1
	bq = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto aN
	}
	goto aP
ae:
	aS = base.I64_extend_i32_u(l5) | -498216206336
	goto af
aQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto am
n:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if bv != 1 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if bw != 0 {
		goto f
	}
	if aE != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = l0
	by = *(*int32)(unsafe.Add(a, uint32(h)+172))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(by) < uint32(bz) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto f
ag:
	aF = 9
	if uint32(aF) < uint32(r) {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)+196))
	T = aF
	U = bt + r
	goto ah
ai:
	V = z
	goto aj
ak:
	aH = U
	goto al
aR:
	m.StepsLeft = b - 1
	bx = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto aQ
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto at
o:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if bC != 1 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if bD != 0 {
		goto g
	}
	if aI != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = l0
	bF = *(*int32)(unsafe.Add(a, uint32(i)+172))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(bF) < uint32(bG) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto g
an:
	aJ = 2
	if uint32(aJ) < uint32(s) {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+196))
	W = aJ
	X = bA + s
	goto ao
ap:
	Y = A
	goto aq
ar:
	aL = X
	goto as
aU:
	m.StepsLeft = b - 1
	bE = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto aT
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto aA
p:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if bJ != 1 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if bK != 0 {
		goto h
	}
	if aM != 0 {
		goto aX
	}
q:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = l0
	bM = *(*int32)(unsafe.Add(a, uint32(j)+172))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(bM) < uint32(bN) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto h
au:
	aN = 3
	if uint32(aN) < uint32(t) {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)+196))
	Z = aN
	aa = bH + t
	goto av
aw:
	ab = B
	goto ax
ay:
	aP = aa
	goto az
aX:
	m.StepsLeft = b - 1
	bL = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto aW
	}
	goto q
	goto q
}
func Fn2132(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, c, l, d, n, o, p, q, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if f != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if g != 28 {
		m.StepsLeft = a - 1
		Fn1062(m, g)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if h != 28 {
		m.StepsLeft = a - 1
		Fn1062(m, h)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if i != 28 {
		m.StepsLeft = a - 1
		Fn1062(m, i)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 28 {
		m.StepsLeft = a - 1
		Fn1062(m, j)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k != 28 {
		m.StepsLeft = a - 1
		Fn1062(m, k)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l != 0 {
		d = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			n = 8
			o = *(*int32)(unsafe.Add(b, uint32(d+n)))
			if o != n {
				m.StepsLeft = a - 1
				Fn1062(m, o)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			p = d + 24
			if uint32(p) < uint32(c+l*24) {
				d = p
				continue
			}
			break
			break
		}
		q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		e = q
	} else {
		e = c
	}
	if e != 24 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn2212(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, h, c, i, j, g, n, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == l0+12 {
		c = 21
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		c = 1
		goto a
	}
	if 89478485 < uint32(e) {
		goto b
	}
	f = 1
	h = e * 24
	c = e<<(uint(f)%32) | base.B2i32(11 < uint32(f<<(uint(0-base.I32_clz(h-f))%32)-h))
a:
	i = 12
	j = c * i
	if l0+i == d {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn1064(m, d, j)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
e:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	g = Fn1061(m, j)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = n * 12
	if k != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	goto e
f:
	m.StepsLeft = a
	return 0
g:
	base.MemoryCopy(m, g, d, k)
	goto h
d:
	m.StepsLeft = a
	return 0
}
func Fn2248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, B, i, C, r, o, D, E, F, e, s, f, t, j, G, u int32
	var H, I, J, k, p, K, L, N, v, q, O, c, w, P, g, x int32
	var Q, R, S, y, z, d, T, U, A, V, W, h int32
	var l, X, Y, Z int64
	n = 0
	B = m.G0
	i = B - 16
	m.G0 = i
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < C {
		h = n
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if r != 0 {
		k = r
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	D = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[22])))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[23]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[24]))))
	m.StepsLeft = b - 1
	e = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return h
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	h = n
	goto a
b:
	p = 0
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p < K {
		h = p
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+228))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32, int32))(m, i+8, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = *(*int64)(unsafe.Add(a, uint32(i)+8))
	v = 1
	q = 0
	O = m.G0
	c = O - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8576807
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	X = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = X
	w = 1
	m.StepsLeft = b - 1
	Fn361(m, c+72, c+48, l1, c+40, w, k)
	a = m.M
	b = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if P != w {
		d = q
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if g == 0 {
		d = q
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn365(m, g)
	a = m.M
	b = m.StepsLeft
	if x == v {
		goto f
	}
	if v < x {
		goto g
	}
	m.StepsLeft = b - 1
	Q = Fn364(m, g)
	a = m.M
	b = m.StepsLeft
	if Q != 13 {
		z = q
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = base.I32_wrap_i64(int64(uint64(l) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = base.I32_wrap_i64(l)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8576855
	Y = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	m.StepsLeft = b - 1
	Fn361(m, c+72, c+16, l1, c+8, 1, k)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(c)+72))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if S != 0 {
		goto i
	}
	y = 0
j:
	z = y
h:
	m.StepsLeft = b - 1
	Fn358(m, g)
	a = m.M
	b = m.StepsLeft
	d = z
c:
	m.G0 = c + 80
	if d == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	T = Fn357(m, d)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = 1
	V = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(U))), base.Ui32(A)))
	if V == A {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	h = T
	goto a
n:
	if f == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = f
	if j == 0 {
		k = f
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	u = 1
	H = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G))), base.Ui32(u)))
	if H == u {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	k = J
	goto b
q:
	t = 4
	m.StepsLeft = b - 1
	Fn193(m, t, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	s = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	m.StepsLeft = b - 1
	f = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if f == s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn349(m, I)
	a = m.M
	b = m.StepsLeft
	goto p
f:
	d = g
	goto c
i:
	y = R
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	h = p
	goto a
l:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn349(m, W)
	a = m.M
	b = m.StepsLeft
	goto m
}
func Fn2341(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, d, h, e, q, r, s, t, i, j, u, v, w int32
	var x, k, f, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p
	h = g << 2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	switch e & 7 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	}
a:
	l = 4
	n = h - l
	if n != 0 {
		d = d + l
		h = n
		goto e
	}
	goto d
b:
	if f == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto a
g:
	j = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e ^ j
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8413418)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto h
	}
	k = 2
i:
	f = k
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, 8413418)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto j
	}
	i = 2
k:
	f = i
	goto b
j:
	i = t
	goto k
h:
	k = x | j
	goto i
}
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, k, e, g, y, z, A, B, C, D, E, l, F, c, G, n int32
	var o, H, I, p, h, q, J, r, K, L, N, O, d, s, t, i int32
	var f, u, P, v, w, j int64
	x = m.G0
	k = 16
	e = x - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + k
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(f == -506806140923))
	u = f & -4294967296
	if u != -485331304448 {
		goto e
	}
	v = f
f:
	m.StepsLeft = b - 1
	B = Fn6031(m, l0, base.I32_wrap_i64(v), l2)
	a = m.M
	b = m.StepsLeft
	i = B
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return i
d:
	l = e + 4
	F = m.G0
	c = F - 32
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	n = G - 16
	w = *(*int64)(unsafe.Add(a, uint32(n)))
	if w&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, n, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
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
b:
	m.G0 = c + 32
	i = 0
	goto c
i:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if D&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	E = Fn5044(m, l0, 1296, 1298, e+4)
	a = m.M
	b = m.StepsLeft
	i = E
	goto c
e:
	if u != -498216206336 {
		goto d
	}
	g = base.I32_wrap_i64(f)
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 25394840 {
		goto i
	}
	P = *(*int64)(unsafe.Add(a, uint32(g+16)))
	v = P
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	q = Fn5683(m, l0, o, c+28)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if s == t {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	o = base.I32_wrap_i64(w)
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto j
	}
	goto h
k:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	j = *(*int64)(unsafe.Add(a, uint32(J-8)))
	if 18446743528248705024 <= uint64(j) {
		goto m
	}
	r = 0
n:
	switch r {
	case 0, 2:
		d = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	d = 8477382
	goto a
r:
	d = 8534366
	goto a
s:
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	d = O
	goto a
t:
	d = 8411591
	goto a
v:
	d = 8479425
	goto a
u:
	d = 8493787
	goto a
o:
	d = 8480040
	goto a
p:
	d = 8529440
	goto a
m:
	r = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto n
}
func Fn2429(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, c, h, q, r, i, j, s, e, k, l, t, u, d, v int32
	var n, o, w, f, x, y, z int32
	var A int64
	_ = z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if p != 1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		A = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = A + 256
		c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(a, uint32(c)+24))
		q = *(*int32)(unsafe.Add(a, uint32(c)+20))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		i = 32 - r
		j = int32(1) << (uint(i) % 32)
		s = *(*int32)(unsafe.Add(a, uint32(c)+16))
		if s != 0 {
			e = j
		} else {
			e = 0
		}
		if uint32(h+q) < uint32(int32(uint32(e*3)>>2)) {
		} else {
			k = 2
			if uint32(h) < uint32(int32(uint32(e)>>(uint(k)%32))) {
				l = k << (uint(i) % 32)
			} else {
				l = j
			}
			m.StepsLeft = b - 1
			t = Fn2367(m, c, l)
			a = m.M
			b = m.StepsLeft
			if t != 2 {
			} else {
				m.StepsLeft = b - 1
				Fn2442(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if u != 1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		v = *(*int32)(unsafe.Add(a, uint32(d)+20))
		n = v << 2
		if 12 <= uint32(n) {
			o = 1
			w = base.I32_div_u_s(n|2, int32(3))
			f = o << (uint(0-base.I32_clz(w-o)) % 32)
		} else {
			f = 4
		}
		x = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if x == 0 {
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			if int32(uint32(f)>>(uint(32-y)%32)) != 0 {
			} else {
				m.StepsLeft = b - 1
				z = Fn2367(m, d, f)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn2525(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, c, h, q, r, i, j, s, e, k, l, t, u, d, v int32
	var n, o, w, f, x, y, z int32
	var A int64
	_ = z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if p != 1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		A = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = A + 256
		c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(a, uint32(c)+24))
		q = *(*int32)(unsafe.Add(a, uint32(c)+20))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		i = 32 - r
		j = int32(1) << (uint(i) % 32)
		s = *(*int32)(unsafe.Add(a, uint32(c)+16))
		if s != 0 {
			e = j
		} else {
			e = 0
		}
		if uint32(h+q) < uint32(int32(uint32(e*3)>>2)) {
		} else {
			k = 2
			if uint32(h) < uint32(int32(uint32(e)>>(uint(k)%32))) {
				l = k << (uint(i) % 32)
			} else {
				l = j
			}
			m.StepsLeft = b - 1
			t = Fn2497(m, c, l, 0)
			a = m.M
			b = m.StepsLeft
			if t != 2 {
			} else {
				m.StepsLeft = b - 1
				Fn2534(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if u != 1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		v = *(*int32)(unsafe.Add(a, uint32(d)+20))
		n = v << 2
		if 12 <= uint32(n) {
			o = 1
			w = base.I32_div_u_s(n|2, int32(3))
			f = o << (uint(0-base.I32_clz(w-o)) % 32)
		} else {
			f = 4
		}
		x = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if x == 0 {
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			if int32(uint32(f)>>(uint(32-y)%32)) != 0 {
			} else {
				m.StepsLeft = b - 1
				z = Fn2497(m, d, f, 0)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn2545(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, c, h, q, r, i, j, s, e, k, l, t, u, d, v int32
	var n, o, w, f, x, y, z int32
	var A int64
	_ = z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if p != 1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		A = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = A + 256
		c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(a, uint32(c)+24))
		q = *(*int32)(unsafe.Add(a, uint32(c)+20))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		i = 32 - r
		j = int32(1) << (uint(i) % 32)
		s = *(*int32)(unsafe.Add(a, uint32(c)+16))
		if s != 0 {
			e = j
		} else {
			e = 0
		}
		if uint32(h+q) < uint32(int32(uint32(e*3)>>2)) {
		} else {
			k = 2
			if uint32(h) < uint32(int32(uint32(e)>>(uint(k)%32))) {
				l = k << (uint(i) % 32)
			} else {
				l = j
			}
			m.StepsLeft = b - 1
			t = Fn2503(m, c, l, 0)
			a = m.M
			b = m.StepsLeft
			if t != 2 {
			} else {
				m.StepsLeft = b - 1
				Fn2583(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if u != 1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		v = *(*int32)(unsafe.Add(a, uint32(d)+20))
		n = v << 2
		if 12 <= uint32(n) {
			o = 1
			w = base.I32_div_u_s(n|2, int32(3))
			f = o << (uint(0-base.I32_clz(w-o)) % 32)
		} else {
			f = 4
		}
		x = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if x == 0 {
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			if int32(uint32(f)>>(uint(32-y)%32)) != 0 {
			} else {
				m.StepsLeft = b - 1
				z = Fn2503(m, d, f, 0)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn2557(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, c, h, q, r, i, j, s, e, k, l, t, u, d, v int32
	var n, o, w, f, x, y, z int32
	var A int64
	_ = z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if p != 1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		A = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = A + 256
		c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(a, uint32(c)+24))
		q = *(*int32)(unsafe.Add(a, uint32(c)+20))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		i = 32 - r
		j = int32(1) << (uint(i) % 32)
		s = *(*int32)(unsafe.Add(a, uint32(c)+16))
		if s != 0 {
			e = j
		} else {
			e = 0
		}
		if uint32(h+q) < uint32(int32(uint32(e*3)>>2)) {
		} else {
			k = 2
			if uint32(h) < uint32(int32(uint32(e)>>(uint(k)%32))) {
				l = k << (uint(i) % 32)
			} else {
				l = j
			}
			m.StepsLeft = b - 1
			t = Fn2567(m, c, l)
			a = m.M
			b = m.StepsLeft
			if t != 2 {
			} else {
				m.StepsLeft = b - 1
				Fn2534(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if u != 1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		v = *(*int32)(unsafe.Add(a, uint32(d)+20))
		n = v << 2
		if 12 <= uint32(n) {
			o = 1
			w = base.I32_div_u_s(n|2, int32(3))
			f = o << (uint(0-base.I32_clz(w-o)) % 32)
		} else {
			f = 4
		}
		x = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if x == 0 {
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			if int32(uint32(f)>>(uint(32-y)%32)) != 0 {
			} else {
				m.StepsLeft = b - 1
				z = Fn2567(m, d, f)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn2589(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, k, e, i, f, l, n, o, g, p, q, c, r, s, j int32
	var t, u, b, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = h & -4
	switch h & 3 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = u
a:
	v = *(*int32)(unsafe.Add(a, uint32(b&-1048576)+32))
	return v
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)+60))
	i = e & 3
	if 2 <= uint32(i) {
		goto d
	}
	g = e & -4
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if p&1 != 0 {
		goto e
	}
	c = g
f:
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	if r&1 != 0 {
		goto g
	}
	j = c
h:
	t = *(*int32)(unsafe.Add(a, uint32(j+32)))
	b = t
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = k
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if i == 3 {
		goto i
	}
	f = e & -4
	l = 0
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if n&1 == l {
		b = f
		goto a
	}
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	b = o & -8
	goto a
e:
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	c = q & -8
	goto f
g:
	s = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	j = s & -8
	goto h
}
func Fn2602(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, g, c, h, d, i, r, s, e, j, t, u, v, w, k int32
	var l, n int32
	var o, p int64
	_ = w
	f = 0
	q = m.G0
	g = 16
	c = q - g
	m.G0 = c
	o = *(*int64)(unsafe.Add(a, uint32(l1+g)))
	h = base.I32_wrap_i64(o)
	if o&-4294967296 != -523986010112 {
		d = h
	} else {
		d = f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if d == 0 {
	} else {
		i = 0
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		if r == i {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
			e = l0
			j = s
		} else {
			e = i
			j = f
		}
		m.StepsLeft = b - 1
		t = Fn3523(m, l0, l1, h)
		a = m.M
		b = m.StepsLeft
		if t != 0 {
			u = *(*int32)(unsafe.Add(a, uint32(l0)))
			v = *(*int32)(unsafe.Add(a, uint32(u)+12))
			m.StepsLeft = b - 1
			w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8412017)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if e != 0 {
			*(*int32)(unsafe.Add(a, uint32(e)+104)) = j
		} else {
		}
		k = *(*int32)(unsafe.Add(a, uint32(c)+12))
		l = l1 + 16
		p = *(*int64)(unsafe.Add(a, uint32(l)))
		if p&-4294967296 != -523986010112 {
			n = base.I32_wrap_i64(p)
		} else {
			n = 0
		}
		if k == n {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(k)
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn2623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, e, h, i, j, k, l, n, f, o int32
	d = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = b + 20
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = c - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, b+8)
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
		Fn6544(m, n, e, 0, l2, b+16)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if f != 0 {
		m.StepsLeft = c - 1
		Fn1062(m, f)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if 3 <= uint32(o) {
		*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = b + 48
		m.StepsLeft = c
		return
	}
}
func Fn2689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j int64
	var d, k, l, e, f, g, h, n, o, i, p, q, b, r, s, t int32
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(k) <= 27 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 28
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(n) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	o = Fn2611(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = o
d:
	if i != 0 {
		b = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(q)
	m.StepsLeft = c
	return 0
b:
	r = 1054
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	t = s & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_extend_i32_u(l1) | j<<32
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	l = Fn2612(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = l
	goto d
}
func Fn2691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, k, l, e, f, g, h, n, o, i, p, q, b, r, s int32
	var t int32
	var u int64
	j = l4
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(k) <= 27 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 28
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(n) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	o = Fn2611(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = o
d:
	if i != 0 {
		b = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(q)
	m.StepsLeft = c
	return 0
b:
	u = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	r = 1050
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	t = s & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_extend_i32_u(l1) | u<<32
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	l = Fn2612(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = l
	goto d
}
func Fn2698(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, k, l, e, f, g, h, n, o, i, p, q, b, r, s, t int32
	var j int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(k) <= 31 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 32
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(n) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	o = Fn2611(m, d, 32)
	a = m.M
	c = m.StepsLeft
	i = o
d:
	if i != 0 {
		b = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(q)
	m.StepsLeft = c
	return 0
b:
	r = 1105
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(r)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 16
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	t = s & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(l1+1)<<32
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	l = Fn2612(m, d, 32)
	a = m.M
	c = m.StepsLeft
	i = l
	goto d
}
func Fn2703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, k, l, e, f, g, h, n, o, i, p, q, b, r, s int32
	var t int32
	var u int64
	j = l3
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(k) <= 27 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 28
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(n) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	o = Fn2611(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = o
d:
	if i != 0 {
		b = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(q)
	m.StepsLeft = c
	return 0
b:
	r = 1104
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	t = s & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(t)
	u = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = u
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	l = Fn2612(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = l
	goto d
}
func Fn2733(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, k, e, f, g, h, l, n, i, o, p, b, q, r, s int32
	var t int32
	var u int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(j) <= 27 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 28
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(l) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	n = Fn2611(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = n
d:
	if i != 0 {
		b = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+73)) = uint8(p)
	m.StepsLeft = c
	return 0
b:
	q = 1047
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	s = r & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(s)
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = u
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	k = Fn2612(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = k
	goto d
}
func Fn2749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j int64
	var d, k, l, e, f, g, h, n, o, i, p, q, c, r, s, t int32
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(k) <= 19 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 20
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(n) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		c = g
		goto b
	}
a:
	m.StepsLeft = b - 1
	o = Fn2611(m, d, 20)
	a = m.M
	b = m.StepsLeft
	i = o
d:
	if i != 0 {
		c = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(q)
	m.StepsLeft = b
	return 0
b:
	r = 1002
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t = s & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_extend_i32_u(l2)<<32 | j
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b - 1
	l = Fn2612(m, d, 20)
	a = m.M
	b = m.StepsLeft
	i = l
	goto d
}
func Fn2750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, g, i, j, k, l, q, c, r, s, h, t, d, u, v int32
	var n, w, o, x, y, f int32
	p = m.G0
	e = p - 16
	m.G0 = e
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	i = g - 1015
	if i != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(o)+33)))
	y = x & 65023
	*(*uint16)(unsafe.Add(a, uint32(o)+33)) = uint16(y)
a:
	f = 1
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
c:
	if i == 15 {
		goto d
	}
	if uint32((g-1014)&65535) < 4 {
		goto a
	}
	if g == 1028 {
		goto e
	}
	n = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, l2, 165, n)
	a = m.M
	b = m.StepsLeft
	f = n
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j == 536871040 {
		goto f
	}
	if j != 536870925 {
		goto a
	}
	k = 8432773
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	l = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	m.StepsLeft = b - 1
	r = Fn2739(m, l0, c+4, 171, c+12)
	a = m.M
	b = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 3 <= uint32(s) {
		goto h
	}
	m.G0 = c + 16
	if r != 0 {
		goto a
	}
	f = l
	goto b
f:
	k = 8482065
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(h)
	m.StepsLeft = b - 1
	u = Fn2739(m, l0, d+4, 165, d+12)
	a = m.M
	b = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if 3 <= uint32(v) {
		goto i
	}
	m.G0 = d + 16
	if u != 0 {
		goto a
	}
	f = h
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2760(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, k, l, e, f, g, h, n, o, i, p, q, b, r, s, t int32
	var u, j int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(k) <= 31 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 32
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(n) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	o = Fn2611(m, d, 32)
	a = m.M
	c = m.StepsLeft
	i = o
d:
	if i != 0 {
		b = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(q)
	m.StepsLeft = c
	return 0
b:
	r = 1029
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	t = s & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(t)
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = u
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	l = Fn2612(m, d, 32)
	a = m.M
	c = m.StepsLeft
	i = l
	goto d
}
func Fn2761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k int64
	var d, l, n, e, f, g, h, o, p, i, q, r, b, s, j, t int32
	var u int32
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(l) <= 27 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 28
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(o) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	p = Fn2611(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = p
d:
	if i != 0 {
		b = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(r)
	m.StepsLeft = c
	return 0
b:
	s = 1063
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l4 != 0 {
		goto e
	}
	j = -125
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(j)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	u = t & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_extend_i32_u(l1) | k<<32
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	n = Fn2612(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = n
	goto d
e:
	j = -122
	goto f
}
func Fn2769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, k, e, f, g, h, l, n, i, o, p, b, q, r, s int32
	var t int32
	var u, v int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(j) <= 27 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 28
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(l) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	n = Fn2611(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = n
d:
	if i != 0 {
		b = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+73)) = uint8(p)
	m.StepsLeft = c
	return 0
b:
	u = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	q = 1110
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(q)
	r = 135
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	t = s & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = u | v<<32
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	k = Fn2612(m, d, 28)
	a = m.M
	c = m.StepsLeft
	i = k
	goto d
}
func Fn2952(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, p, g, h, i, c, q, j, d, e, k, r, l, n int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25396200
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(o)+80))
	p = *(*int32)(unsafe.Add(a, uint32(f)+840))
	*(*int32)(unsafe.Add(a, uint32(f)+840)) = p - 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	*(*int32)(unsafe.Add(a, uint32(l0)+780)) = 0
	if g != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 0
	if h != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if i != l0+104 {
		m.StepsLeft = b - 1
		Fn1062(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c != 0 {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
		j = int32(1) << (uint(32-q) % 32)
		d = c
		e = j<<2 + c + 8
		k = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			r = *(*int32)(unsafe.Add(a, uint32(d)))
			if uint32(r) < 2 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(e)))
				if l == 5 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, l)
					a = m.M
					b = m.StepsLeft
				}
			}
			n = k - 1
			if n != 0 {
				d = d + 4
				e = e + 20
				k = n
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn2964(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, aP, L, N, O, P, Q, R, x, S, y, T, U, V, aQ int32
	var z, g, W, aR, aS, aT, aU, X, k, A, Y, B, l, Z, aV, aW int32
	var aX, aY, aa, ab, aZ, C, p, w, a0, ac, D, E, ad, a1, n, ae int32
	var a2, a3, a4, a5, af, ag, F, G, o, e, ah, a6, a7, a8, a9, ba int32
	var ai, bb, aj, ak, bc, bd, d, be, q, bf, r, al, am, an, bg, ao int32
	var bh, bi, bj, bk, s, t, ap, aq, ar, bl, as, bm, bn, bo, bp, u int32
	var v, at, au, av, bq, aw, br, bs, bt, h, ax, i, ay, j, az, c int32
	var H, aA, bu, bv, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, I, aL int32
	var bw, bx, J, aM, aN, aO int32
	_, _, _, _, _, _ = a7, a8, a9, ba, bb, bc
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if f == 0 {
		goto h
	}
	K = 1
	aP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(K)))
	if aP != K {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if L != 4 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if N != 28 {
		goto o
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if O != 28 {
		goto q
	}
r:
	P = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if P != 28 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if Q != 28 {
		goto u
	}
v:
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if R != 28 {
		goto w
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if S != 0 {
		goto y
	}
	z = x
z:
	if z != 24 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if g == 0 {
		goto a
	}
	switch g&3 - 1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto a
	default:
	}
	W = 1
	aR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(W)))
	if aR&2147483647 != W {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aS == 0 {
		o = g
		goto b
	}
	aT = 0
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if aU < aT {
		o = g
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X != 0 {
		F = X
		G = g
		goto c
	}
	o = g
b:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e == 0 {
		goto d
	}
	ah = 1
	a6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(ah)))
	if a6 != ah {
		goto d
	}
	m.StepsLeft = b - 1
	a7 = Fn5928(m, e+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a8 = Fn5928(m, e+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a9 = Fn5928(m, e+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ba = Fn5928(m, e+60)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ai != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	aj = Fn932(m, e+20)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto G
	}
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(bd+40))) = aj
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	y = x
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 8
	U = *(*int32)(unsafe.Add(a, uint32(y+T)))
	if U != T {
		goto I
	}
J:
	V = y + 24
	if uint32(V) < uint32(x+S*24) {
		y = V
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = aQ
	goto z
I:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto J
A:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto B
c:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	o = G
	goto b
D:
	p = g & -4
	if p == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if w == 0 {
		o = p
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ac = int32(1) << (uint(32-a0) % 32)
	D = w
	E = ac<<2 + w + 4
	ad = ac
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(a1) < 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	if n == 0 {
		goto e
	}
	ae = 1
	a2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(ae)))
	if a2&2147483647 != ae {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a3 == 0 {
		goto f
	}
	a4 = 0
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if a5 < a4 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if af == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
e:
	ag = ad - 1
	if ag != 0 {
		D = D + 4
		E = E + 8
		ad = ag
		goto K
	}
	F = w
	G = p
	goto c
C:
	k = g & -4
	if k == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Y != 0 {
		goto L
	}
	C = A
M:
	if C != 4 {
		F = C
		G = k
		goto c
	}
	o = k
	goto b
L:
	B = A
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	if l == 0 {
		goto i
	}
	Z = 1
	aV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(Z)))
	if aV&2147483647 != Z {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aW == 0 {
		goto g
	}
	aX = 0
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if aY < aX {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aa == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
i:
	ab = B + 4
	if uint32(ab) < uint32(A+Y<<2) {
		B = ab
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	C = aZ
	goto M
d:
	d = l0 + 20
	be = m.G0
	q = be - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf != 0 {
		goto j
	}
O:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bk != 0 {
		goto P
	}
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bp != 0 {
		goto R
	}
S:
	m.G0 = q + 16
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	if h != 0 {
		goto T
	}
U:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	if i != 0 {
		goto V
	}
W:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if j != 0 {
		goto X
	}
Y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	if c != 0 {
		goto Z
	}
aa:
	m.StepsLeft = b
	return l0
ab:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
E:
	if uint32(ai) <= 2 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	goto F
ac:
	m.StepsLeft = b - 1
	bb = Fn5928(m, e+48)
	a = m.M
	b = m.StepsLeft
	goto ad
G:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if 8 <= uint32(ak) {
		goto ae
	}
	m.StepsLeft = b - 1
	bc = Fn5928(m, e+8)
	a = m.M
	b = m.StepsLeft
af:
	goto ab
ae:
	if uint32(ak) < 11 {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if an != 0 {
		goto ag
	}
	ao = am
ah:
	if ao == 0 {
		goto ai
	}
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bh + (r - bi)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, r)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bj != 0 {
		goto j
	}
	goto O
ag:
	m.StepsLeft = b - 1
	Fn2133(m, an)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = bg
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto aj
P:
	s = l0 + 28
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if ar != 0 {
		goto al
	}
	as = aq
am:
	if as == 0 {
		goto an
	}
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bm + (t - bn)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, t)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bo != 0 {
		goto ak
	}
	goto Q
al:
	m.StepsLeft = b - 1
	Fn2133(m, ar)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	as = bl
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto ao
R:
	u = l0 + 36
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if av != 0 {
		goto aq
	}
	aw = au
ar:
	if aw == 0 {
		goto as
	}
at:
	br = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = br + (v - bs)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, v)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bt != 0 {
		goto ap
	}
	goto S
aq:
	m.StepsLeft = b - 1
	Fn2133(m, av)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	aw = bq
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto at
T:
	if h != 0 {
		goto au
	}
av:
	goto U
au:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if ax != 0 {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2133(m, ax)
	a = m.M
	b = m.StepsLeft
	goto ax
V:
	if i != 0 {
		goto ay
	}
az:
	goto W
ay:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 16
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if ay != 0 {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2133(m, ay)
	a = m.M
	b = m.StepsLeft
	goto aB
X:
	if j != 0 {
		goto aC
	}
aD:
	goto Y
aC:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 16
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if az != 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2133(m, az)
	a = m.M
	b = m.StepsLeft
	goto aF
Z:
	H = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if H == 0 {
		goto k
	}
	aA = 1
	bu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(H))), base.Ui32(aA)))
	if bu != aA {
		goto k
	}
	m.StepsLeft = b - 1
	bv = Fn2132(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
k:
	m.StepsLeft = b - 1
	Fn3245(m, c+288)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if aB != 4 {
		goto aG
	}
aH:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if aC != 0 {
		goto aI
	}
aJ:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if aD != 16 {
		goto aK
	}
aL:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if aE != 16 {
		goto aM
	}
aN:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if aF != 8 {
		goto aO
	}
aP:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if aG != c+196 {
		goto aQ
	}
aR:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if aH != c+164 {
		goto aS
	}
aT:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aI != c+120 {
		goto aU
	}
aV:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aJ != 36 {
		goto aW
	}
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aK != c+76 {
		goto aY
	}
aZ:
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if I == 0 {
		goto l
	}
	aL = 1
	bw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I))), base.Ui32(aL)))
	if bw != aL {
		goto l
	}
	m.StepsLeft = b - 1
	bx = Fn1119(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
l:
	J = c + 8
	m.StepsLeft = b - 1
	Fn2610(m, J)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if aM != 0 {
		goto a0
	}
a1:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if aN != 0 {
		goto a2
	}
a3:
	aO = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	if aO != 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto aa
aG:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2133(m, aM)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2133(m, aN)
	a = m.M
	b = m.StepsLeft
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn2133(m, aO)
	a = m.M
	b = m.StepsLeft
	goto a5
}
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, k, l, n, o, e, p, f, g, d, q, r, s int32
	var t, u int32
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 424
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	m.StepsLeft = c - 1
	o = Fn3071(m, l0, i, l2, b)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		e = 0
		m.StepsLeft = c - 1
		p = Fn3149(m, b, e, e)
		a = m.M
		c = m.StepsLeft
		f = p
	} else {
		f = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		q = *(*int32)(unsafe.Add(a, uint32(d)+140))
		r = *(*int32)(unsafe.Add(a, uint32(d)+144))
		*(*int32)(unsafe.Add(a, uint32(q+r<<2))) = g
		s = *(*int32)(unsafe.Add(a, uint32(d)+144))
		*(*int32)(unsafe.Add(a, uint32(d)+144)) = s + 1
	} else {
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	m.G0 = b + 32
	m.StepsLeft = c
	return f
}
func Fn3049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, v, w, x, y, c, h, f, p, z, A, B, C, D, q, i int32
	var E, F, G, j, r, H, k, g, I, J, l, K, n, L, N, o int32
	var s, O, P, Q, R, S, t, T, U, u, V, d int32
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if w != 0 {
		goto d
	}
e:
	if v == 1 {
		goto f
	}
	c = 117
g:
	h = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = f + 3
	if p < h {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(B-f) <= 2 {
		goto i
	}
	q = p
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	i = c << 3
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[25]))))
	if E&1 != 0 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = G + f
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c)
	r = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))))
	if 0 <= r {
		g = r
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(H+f)+1)))
	if 3 <= uint32(c-131) {
		goto m
	}
	g = k + 3
b:
	I = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	l = I + (J - g)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l
	K = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(K) < uint32(l) {
		goto n
	}
o:
	n = 1
c:
	if n == 0 {
		d = e
		goto a
	}
	if l2 == 1 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = o + 2
	if s < 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(Q-o) <= 1 {
		goto s
	}
	t = s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = 102
	*(*uint16)(unsafe.Add(a, uint32(T+o))) = uint16(U)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(V) < uint32(u) {
		goto u
	}
v:
	d = 1
a:
	m.StepsLeft = b
	return d
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn2985(m, l0, x)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		d = e
		goto a
	}
	goto e
f:
	c = 118
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+74)) = uint8(A)
	n = 0
	goto c
i:
	m.StepsLeft = b - 1
	C = Fn2959(m, l0+12, 3)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		q = D + 3
		goto j
	}
	n = 0
	goto c
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = F + 1
	goto l
m:
	if c == 227 {
		g = k
		goto b
	}
	g = k + 2
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l
	goto o
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	N = Fn3050(m, l0, L)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		d = e
		goto a
	}
	goto q
r:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+74)) = uint8(P)
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	R = Fn11124(m, l0+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		d = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = S + 2
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	goto v
}
func Fn3107(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, c, f, H, I, v, J, j, K, L, N, ax, k, l, O, P int32
	var Q, ay, w, g, R, S, x, T, n, U, V, W, az, o, p, X int32
	var Y, Z, aA, y, aa, ab, z, ac, q, aB, ad, ae, af, aC, A, ag int32
	var ah, ai, aj, ak, B, al, d, aD, am, aE, aF, an, h, C, ao, r int32
	var s, aG, aH, ap, aI, D, aJ, aK, aL, aM, aq, aN, E, aO, ar, e int32
	var aP, as, aQ, aR, at, i, F, au, t, u, aS, aT, av, aU, G, aV int32
	var aW, aX, aY int32
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if aw != 1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		if c == 0 {
		} else {
			f = c + 560
			H = *(*int32)(unsafe.Add(a, uint32(f)))
			I = *(*int32)(unsafe.Add(a, uint32(f)+4))
			if I != 0 {
				v = H
				J = I << 2
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					j = *(*int32)(unsafe.Add(a, uint32(v)))
					if j != 0 {
						K = *(*int32)(unsafe.Add(a, uint32(j)))
						if K != j+12 {
							m.StepsLeft = b - 1
							Fn1062(m, K)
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
					L = 4
					N = J - L
					if N != 0 {
						v = v + L
						J = N
						continue
					}
					break
					break
				}
				ax = *(*int32)(unsafe.Add(a, uint32(f)))
				k = ax
			} else {
				k = H
			}
			*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
			l = c + 572
			if l != k {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(f)+8)) = 32
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				O = l
			} else {
				O = k
			}
			*(*int32)(unsafe.Add(a, uint32(f)+144)) = 0
			P = *(*int32)(unsafe.Add(a, uint32(f)+140))
			Q = c + 712
			if P != Q {
				m.StepsLeft = b - 1
				Fn1062(m, P)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(f)+148)) = 32
				*(*int32)(unsafe.Add(a, uint32(f)+140)) = Q
				ay = *(*int32)(unsafe.Add(a, uint32(f)))
				w = ay
			} else {
				w = O
			}
			if w != l {
				m.StepsLeft = b - 1
				Fn1062(m, w)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			g = c + 280
			R = *(*int32)(unsafe.Add(a, uint32(g)))
			S = *(*int32)(unsafe.Add(a, uint32(g)+4))
			if S != 0 {
				x = R
				T = S << 2
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					n = *(*int32)(unsafe.Add(a, uint32(x)))
					if n != 0 {
						U = *(*int32)(unsafe.Add(a, uint32(n)))
						if U != n+12 {
							m.StepsLeft = b - 1
							Fn1062(m, U)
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
					V = 4
					W = T - V
					if W != 0 {
						x = x + V
						T = W
						continue
					}
					break
					break
				}
				az = *(*int32)(unsafe.Add(a, uint32(g)))
				o = az
			} else {
				o = R
			}
			*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
			p = c + 292
			if p != o {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(g)+8)) = 32
				*(*int32)(unsafe.Add(a, uint32(g))) = p
				X = p
			} else {
				X = o
			}
			*(*int32)(unsafe.Add(a, uint32(g)+144)) = 0
			Y = *(*int32)(unsafe.Add(a, uint32(g)+140))
			Z = c + 432
			if Y != Z {
				m.StepsLeft = b - 1
				Fn1062(m, Y)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(g)+148)) = 32
				*(*int32)(unsafe.Add(a, uint32(g)+140)) = Z
				aA = *(*int32)(unsafe.Add(a, uint32(g)))
				y = aA
			} else {
				y = X
			}
			if y != p {
				m.StepsLeft = b - 1
				Fn1062(m, y)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			aa = *(*int32)(unsafe.Add(a, uint32(c)))
			ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if ab != 0 {
				z = aa
				ac = ab << 2
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					q = *(*int32)(unsafe.Add(a, uint32(z)))
					if q != 0 {
						aB = int32(*(*uint8)(unsafe.Add(a, uint32(q)+392)))
						if aB == 0 {
						} else {
							ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
							if ad == 0 {
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, ad)
								a = m.M
								b = m.StepsLeft
							}
						}
						m.StepsLeft = b - 1
						Fn1062(m, q)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					ae = 4
					af = ac - ae
					if af != 0 {
						z = z + ae
						ac = af
						continue
					}
					break
					break
				}
				aC = *(*int32)(unsafe.Add(a, uint32(c)))
				A = aC
			} else {
				A = aa
			}
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
			ag = c + 12
			if ag != A {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = 32
				*(*int32)(unsafe.Add(a, uint32(c))) = ag
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
			ah = *(*int32)(unsafe.Add(a, uint32(c)+140))
			ai = c + 152
			if ah != ai {
				m.StepsLeft = b - 1
				Fn1062(m, ah)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(c)+148)) = 32
				*(*int32)(unsafe.Add(a, uint32(c)+140)) = ai
			} else {
			}
			aj = *(*int32)(unsafe.Add(a, uint32(c)+140))
			if aj != c+152 {
				m.StepsLeft = b - 1
				Fn1062(m, aj)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			ak = *(*int32)(unsafe.Add(a, uint32(c)))
			if ak != c+12 {
				m.StepsLeft = b - 1
				Fn1062(m, ak)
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if al != 0 {
		d = B
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
			if aD&4 == 0 {
			} else {
				am = *(*int32)(unsafe.Add(a, uint32(d)+32))
				if am == 0 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, am)
					a = m.M
					b = m.StepsLeft
					aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
					aF = aE & 251
					*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(aF)
				}
			}
			an = 0
			*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
			h = *(*int32)(unsafe.Add(a, uint32(d)+44))
			*(*int32)(unsafe.Add(a, uint32(d)+44)) = an
			if h != 0 {
				C = *(*int32)(unsafe.Add(a, uint32(h)))
				ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
				if ao != 0 {
					r = C
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						s = *(*int32)(unsafe.Add(a, uint32(r)))
						*(*int32)(unsafe.Add(a, uint32(r))) = 0
						if s != 0 {
							aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+28)))
							if aG&1 != 0 {
								aH = *(*int32)(unsafe.Add(a, uint32(s)))
								m.StepsLeft = b - 1
								Fn1062(m, aH)
								a = m.M
								b = m.StepsLeft
							} else {
							}
							m.StepsLeft = b - 1
							Fn1062(m, s)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						ap = r + 4
						if uint32(ap) < uint32(C+ao<<2) {
							r = ap
							continue
						}
						break
						break
					}
					aI = *(*int32)(unsafe.Add(a, uint32(h)))
					D = aI
				} else {
					D = C
				}
				if h+12 != D {
					m.StepsLeft = b - 1
					Fn1062(m, D)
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
			aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
			if aJ&1 != 0 {
				aK = *(*int32)(unsafe.Add(a, uint32(d)))
				m.StepsLeft = b - 1
				Fn1062(m, aK)
				a = m.M
				b = m.StepsLeft
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
				aM = aL & 254
				*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aM)
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(d))) = 0
			aq = d + 52
			if uint32(aq) < uint32(B+al*52) {
				d = aq
				continue
			}
			break
			break
		}
		aN = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		E = aN
	} else {
		E = B
	}
	if E != 52 {
		m.StepsLeft = b - 1
		Fn1062(m, E)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aO != 0 {
		ar = 4
		e = l0 + ar
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
		if aP&ar == 0 {
		} else {
			as = *(*int32)(unsafe.Add(a, uint32(e)+32))
			if as == 0 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, as)
				a = m.M
				b = m.StepsLeft
				aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
				aR = aQ & 251
				*(*uint8)(unsafe.Add(a, uint32(e)+50)) = uint8(aR)
			}
		}
		at = 0
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = at
		i = *(*int32)(unsafe.Add(a, uint32(e)+44))
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = at
		if i != 0 {
			F = *(*int32)(unsafe.Add(a, uint32(i)))
			au = *(*int32)(unsafe.Add(a, uint32(i)+4))
			if au != 0 {
				t = F
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					u = *(*int32)(unsafe.Add(a, uint32(t)))
					*(*int32)(unsafe.Add(a, uint32(t))) = 0
					if u != 0 {
						aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
						if aS&1 != 0 {
							aT = *(*int32)(unsafe.Add(a, uint32(u)))
							m.StepsLeft = b - 1
							Fn1062(m, aT)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						m.StepsLeft = b - 1
						Fn1062(m, u)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					av = t + 4
					if uint32(av) < uint32(F+au<<2) {
						t = av
						continue
					}
					break
					break
				}
				aU = *(*int32)(unsafe.Add(a, uint32(i)))
				G = aU
			} else {
				G = F
			}
			if i+12 != G {
				m.StepsLeft = b - 1
				Fn1062(m, G)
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
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
		if aV&1 != 0 {
			aW = *(*int32)(unsafe.Add(a, uint32(e)))
			m.StepsLeft = b - 1
			Fn1062(m, aW)
			a = m.M
			b = m.StepsLeft
			aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
			aY = aX & 254
			*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aY)
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn3108(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, f, j, c, k, l, n, r, d, e, o, p, q, s, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i != 0 {
		f = h
		j = i << 2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			c = *(*int32)(unsafe.Add(b, uint32(f)))
			if c != 0 {
				k = *(*int32)(unsafe.Add(b, uint32(c)))
				if k != c+12 {
					m.StepsLeft = a - 1
					Fn1062(m, k)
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
			l = 4
			n = j - l
			if n != 0 {
				f = f + l
				j = n
				continue
			}
			break
			break
		}
		r = *(*int32)(unsafe.Add(b, uint32(l0)))
		d = r
	} else {
		d = h
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	e = l0 + 12
	if e != d {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 32
		*(*int32)(unsafe.Add(b, uint32(l0))) = e
		o = e
	} else {
		o = d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+144)) = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	q = l0 + 152
	if p != q {
		m.StepsLeft = a - 1
		Fn1062(m, p)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+148)) = 32
		*(*int32)(unsafe.Add(b, uint32(l0)+140)) = q
		s = *(*int32)(unsafe.Add(b, uint32(l0)))
		g = s
	} else {
		g = o
	}
	if g != e {
		m.StepsLeft = a - 1
		Fn1062(m, g)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3125(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, f, c, g, k, l, h, e, n, o, p, q, r, s int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if i != 0 {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
		if j == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			f = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
			if d == f {
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(d)+12))
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
				if c != 0 {
					g = *(*int32)(unsafe.Add(a, uint32(c)+32))
					if g != c+44 {
						m.StepsLeft = b - 1
						Fn1062(m, g)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					k = *(*int32)(unsafe.Add(a, uint32(c)))
					l = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(k))) = l
					m.StepsLeft = b - 1
					Fn1062(m, c)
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
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if h != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			n = *(*int32)(unsafe.Add(a, uint32(e)+140))
			o = *(*int32)(unsafe.Add(a, uint32(e)+144))
			*(*int32)(unsafe.Add(a, uint32(n+o<<2))) = h
			p = *(*int32)(unsafe.Add(a, uint32(e)+144))
			*(*int32)(unsafe.Add(a, uint32(e)+144)) = p + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		} else {
		}
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		s = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(s)
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn3132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, i, a, d, j, k, f, g, h int32
	e = 0
	i = m.G0
	a = i - 544
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+428)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	*(*uint8)(unsafe.Add(b, uint32(a)+540)) = uint8(e)
	*(*int64)(unsafe.Add(b, uint32(a)+532)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+444)) = 343597383680
	*(*int32)(unsafe.Add(b, uint32(a)+436)) = 25954156
	*(*int32)(unsafe.Add(b, uint32(a)+432)) = l0
	d = a + 452
	*(*int32)(unsafe.Add(b, uint32(a)+440)) = d
	m.StepsLeft = c - 1
	j = Fn3133(m, a+8, l2)
	b = m.M
	c = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(a)+532))
	switch k - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	m.G0 = a + 544
	m.StepsLeft = c
	return j
b:
	m.StepsLeft = c - 1
	Fn1062(m, h)
	b = m.M
	c = m.StepsLeft
	goto a
d:
	g = *(*int32)(unsafe.Add(b, uint32(a)+440))
	if g == d {
		goto a
	}
	h = g
	goto b
c:
	f = *(*int32)(unsafe.Add(b, uint32(a)+440))
	if f != d {
		h = f
		goto b
	}
	goto a
	goto a
}
func Fn3147(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, J, K, t, g, u, L, N, O, v, P, Q, R, i, S, T int32
	var w, x, U, V, j, W, f, k, y, X, Y, Z, z, aa, ab, ac int32
	var l, ad, n, A, ae, af, ag, B, ah, ai, aj, o, ak, al, C, h int32
	var D, am, an, ao, E, ap, aq, ar, p, as, at, F, G, q, au, av int32
	var e, d, r, H, aw, ax, ay, az, aA, I, aB, aC, aD, s, aE int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if W != 0 {
		goto f
	}
	f = 2
g:
	if f|0 == 0 {
		goto h
	}
	if base.B2i32(f != 1)|1 == 0 {
		goto i
	}
	if 16777215 < uint32(f) {
		goto j
	}
	al = int32(uint32(f) >> 16)
	C = 1
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = h + 4
	if D < 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(am-h) <= 3 {
		goto l
	}
	E = D
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = 230
	*(*uint8)(unsafe.Add(a, uint32(ap+h))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+184))
	p = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	as = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(as) < uint32(p) {
		goto n
	}
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = at + h
	*(*uint16)(unsafe.Add(a, uint32(F)+1)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(F+3))) = uint8(al)
	G = C - 1
	if G != 0 {
		C = G
		goto k
	}
c:
	e = 1
a:
	if e == 0 {
		m.StepsLeft = c
		return 0
	}
p:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	H = r + 1
	if H < 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r == ay {
		goto r
	}
	I = H
s:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = 113
	*(*uint8)(unsafe.Add(a, uint32(aB+r))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(d)+184))
	s = aD - 1
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = s
	aE = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(aE) < uint32(s) {
		goto t
	}
u:
	m.StepsLeft = c
	return 1
e:
	J = 3
	K = 0
	t = 1
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = g + 4
	if u < 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(L-g) <= 3 {
		goto x
	}
	v = u
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = 230
	*(*uint8)(unsafe.Add(a, uint32(P+g))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	i = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	S = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(S) < uint32(i) {
		goto z
	}
A:
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = T + g
	*(*uint16)(unsafe.Add(a, uint32(w)+1)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(w+3))) = uint8(K)
	x = t - 1
	if x != 0 {
		t = x
		goto v
	}
	j = 1
d:
	if j != 0 {
		goto p
	}
	m.StepsLeft = c
	return 0
w:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+74)) = uint8(V)
	j = 0
	goto d
x:
	m.StepsLeft = c - 1
	N = Fn2959(m, b+12, 4)
	a = m.M
	c = m.StepsLeft
	if N != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+20))
		v = O + 4
		goto y
	}
	j = 0
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	goto A
f:
	f = 3
	goto g
b:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+74)) = uint8(av)
	e = 0
	goto a
j:
	q = 0
	m.StepsLeft = c - 1
	Fn2962(m, b, q, 293, q)
	a = m.M
	c = m.StepsLeft
	e = q
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = k + 1
	if y < 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k == X {
		goto B
	}
	z = y
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = 228
	*(*uint8)(unsafe.Add(a, uint32(aa+k))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+184))
	l = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l
	ad = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(l) <= uint32(ad) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	e = 1
	goto a
B:
	m.StepsLeft = c - 1
	Y = Fn2959(m, b+12, 1)
	a = m.M
	c = m.StepsLeft
	if Y != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
		z = Z + 1
		goto C
	}
	e = 0
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = n + 1
	if A < 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n == ae {
		goto D
	}
	B = A
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = 229
	*(*uint8)(unsafe.Add(a, uint32(ah+n))) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	o = aj + 2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	ak = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(o) <= uint32(ak) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	e = 1
	goto a
D:
	m.StepsLeft = c - 1
	af = Fn2959(m, b+12, 1)
	a = m.M
	c = m.StepsLeft
	if af != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
		B = ag + 1
		goto E
	}
	e = 0
	goto a
l:
	m.StepsLeft = c - 1
	an = Fn2959(m, b+12, 4)
	a = m.M
	c = m.StepsLeft
	if an != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
		E = ao + 4
		goto m
	}
	e = 0
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p
	goto o
q:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw)+74)) = uint8(ax)
	m.StepsLeft = c
	return 0
r:
	m.StepsLeft = c - 1
	az = Fn11124(m, d+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if az != 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
		I = aA + 1
		goto s
	}
	m.StepsLeft = c
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = s
	goto u
}
func Fn3148(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var G, j, c, k, r, H, I, J, K, L, s, N, O, P, l, Q int32
	var t, b, R, u, e, v, S, T, U, V, W, w, X, Y, Z, aa int32
	var n, x, y, ab, z, ac, ad, A, ae, af, o, ag, p, B, q, f int32
	var C, g, D, ah, ai, aj, ak, al, am, E, an, ao, F, ap, aq, h int32
	var i int32
	_ = ab
	G = m.G0
	j = G - 16
	m.G0 = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = k + 1
	if r < 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k == J {
		goto f
	}
	s = r
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = 52
	*(*uint8)(unsafe.Add(a, uint32(N+k))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(c)+184))
	l = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = l
	Q = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(Q) < uint32(l) {
		goto h
	}
i:
	t = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = 155
	u = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = e + 5
	if v < t {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(U-e) <= 4 {
		goto k
	}
	w = v
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	X = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if X&1 != 0 {
		goto m
	}
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(Z+e))) = uint8(R)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	if n != -1 {
		goto o
	}
	y = 0
p:
	*(*int32)(unsafe.Add(a, uint32(e+aa)+1)) = y
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	ab = 25498200
	z = int32(*(*int8)(unsafe.Add(a, _consts[29])))
	if 0 <= z {
		A = z
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac+e)+1)))
	A = ad + 2
q:
	ae = int32(*(*int8)(unsafe.Add(a, _consts[30])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+184))
	o = ae + (af - A)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	ag = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(ag) < uint32(o) {
		goto r
	}
s:
	p = 1
c:
	if p == 0 {
		i = t
		goto a
	}
	B = j + 12
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if f == -1 {
		goto d
	}
	C = f + 5
	if C < f {
		goto t
	}
	if q != C {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	h = 1
b:
	i = h
a:
	m.G0 = j + 16
	m.StepsLeft = d
	return i
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+74)) = uint8(I)
	i = 0
	goto a
f:
	m.StepsLeft = d - 1
	K = Fn11124(m, c+12, 1, 128)
	a = m.M
	d = m.StepsLeft
	if K == 0 {
		i = 0
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = L + 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = l
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+74)) = uint8(T)
	p = 0
	goto c
k:
	m.StepsLeft = d - 1
	V = Fn2959(m, b+12, 5)
	a = m.M
	d = m.StepsLeft
	if V != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(b)+20))
		w = W + 5
		goto l
	}
	p = 0
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Y + 1
	goto n
u:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
o:
	x = n - e
	if base.B2i32(x < n) != base.B2i32(0 < e) {
		goto u
	}
	y = x
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = g + 5
	if D < 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ak-g) <= 4 {
		goto w
	}
	E = D
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = 151
	*(*uint8)(unsafe.Add(a, uint32(an+g))) = uint8(ao)
	F = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(ap) < uint32(F) {
		goto y
	}
z:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aq+g)+1)) = aj
	h = 1
	goto b
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+74)) = uint8(ai)
	h = 0
	goto b
w:
	m.StepsLeft = d - 1
	al = Fn2959(m, b+12, 5)
	a = m.M
	d = m.StepsLeft
	if al != 0 {
		am = *(*int32)(unsafe.Add(a, uint32(b)+20))
		E = am + 5
		goto x
	}
	h = 0
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	goto z
}
func Fn3154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, e, h, i, j, k, l, c, n, o, p, q, r, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if d != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		f = *(*int32)(unsafe.Add(a, uint32(r+d<<2-4)))
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = d - 1
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
		m.StepsLeft = b
		return f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = g + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < uint32(e) {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(j) < uint32(e) {
		goto e
	}
a:
	m.StepsLeft = b - 1
	c = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(n+o<<2))) = c
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p + 1
		m.StepsLeft = b
		return c
	}
b:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(q)
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	i = Fn11123(m, l0, 1, 64)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	l = Fn11123(m, l0+140, e-k, 64)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, v, w, j, c, n, d, x, g, o, k, y, z, p, q, h int32
	var r, l, A, B, s, t, i, e int32
	var u int64
	f = 0
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if v != w {
		e = f
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	j = base.I32_wrap_i64(int64(uint64(u) >> 32))
	c = base.I32_wrap_i64(u)
	n = l1 + 12
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if x&1 != 0 {
		goto c
	}
	if d == 0 {
		i = c
		goto b
	}
	h = c
	r = d
	l = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j) <= uint32(h) {
		e = f
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if A != B {
		e = f
		goto a
	}
	s = 1
	t = r - s
	if t != 0 {
		h = h + 2
		r = t
		l = l + s
		goto d
	}
	i = c + d<<1
b:
	e = base.B2i32(uint32(j) <= uint32(i))
a:
	m.StepsLeft = a
	return e
c:
	if d == 0 {
		i = c
		goto b
	}
	g = c
	o = d
	k = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j) <= uint32(g) {
		e = f
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	z = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if y != z {
		e = f
		goto a
	}
	p = 2
	q = o - 1
	if q != 0 {
		g = g + p
		o = q
		k = k + p
		goto e
	}
	i = c + d<<1
	goto b
}
func Fn3299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, d, n, o, z, A, B, C, p, h, D, E, b, F, G, H int32
	var f, q, i, I, J, K, L, e, N, O, P, r, g, j, k, s int32
	var t, l, Q, R, u, S, T, v, w, U, V, W, X, Y, Z, x int32
	y = m.G0
	d = y - 32
	m.G0 = d
	if l2 == 2 {
		goto c
	}
	n = 8506024
d:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = n
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(o)
	z = 30768
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1&15)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+30)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1&240)>>4))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(o)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(C)
	if l3 == 2 {
		goto e
	}
	p = 8452466
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(h)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 27
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 25
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 23
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	f = l0 - 952
	q = b + 48
	i = F + (H - G)
	m.StepsLeft = c - 1
	I = Fn3282(m, l0, q, i)
	a = m.M
	c = m.StepsLeft
	if I == h {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if J != K {
		goto a
	}
	m.StepsLeft = c - 1
	L = Fn3264(m, l0, q, i)
	a = m.M
	c = m.StepsLeft
	if L == 0 {
		goto g
	}
a:
	m.StepsLeft = c - 1
	e = Fn1061(m, 16)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	P = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	r = l2
	g = b + 15
	j = P
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = 1
	s = j + k
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = g + 5
	Q = 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Q)
	R = 30768
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(R)
	u = 4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(u)%32)))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(T)
	v = r - k
	if v&255 != 0 {
		r = v
		g = l
		j = s
		goto i
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	m.StepsLeft = c - 1
	Fn3280(m, l0, i, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(f)+36))
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Y = Fn1116(m, e, V, U, W, X, 338, b)
	a = m.M
	c = m.StepsLeft
	if Y == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = c - 1
	Fn6544(m, Z, b+48, e, 335, b+76)
	a = m.M
	c = m.StepsLeft
b:
	m.StepsLeft = c - 1
	Fn3297(m, b+44)
	a = m.M
	c = m.StepsLeft
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if x != 0 {
		goto j
	}
k:
	m.G0 = b + 80
	m.G0 = d + 32
	m.StepsLeft = c
	return
c:
	n = 8449531
	goto d
e:
	p = 8637602
	goto f
h:
	N = *(*int32)(unsafe.Add(a, uint32(f)+24))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+73)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto b
j:
	m.StepsLeft = c - 1
	Fn1062(m, x)
	a = m.M
	c = m.StepsLeft
	goto k
}
func Fn3307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, d, n, o, z, A, B, C, p, h, D, E, b, F, G, H int32
	var f, q, i, I, J, K, L, e, N, O, P, r, g, j, k, s int32
	var t, l, Q, R, u, S, T, v, w, U, V, W, X, Y, Z, x int32
	y = m.G0
	d = y - 32
	m.G0 = d
	if l2 == 2 {
		goto c
	}
	n = 8506024
d:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = n
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(o)
	z = 30768
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1&15)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+30)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1&240)>>4))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(o)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(C)
	if l3 == 2 {
		goto e
	}
	p = 8452466
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(h)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 27
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 25
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 23
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	f = l0 - 940
	q = b + 48
	i = F + (H - G)
	m.StepsLeft = c - 1
	I = Fn3290(m, l0, q, i)
	a = m.M
	c = m.StepsLeft
	if I == h {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if J != K {
		goto a
	}
	m.StepsLeft = c - 1
	L = Fn3264(m, l0, q, i)
	a = m.M
	c = m.StepsLeft
	if L == 0 {
		goto g
	}
a:
	m.StepsLeft = c - 1
	e = Fn1061(m, 16)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	P = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	r = l2
	g = b + 15
	j = P
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = 1
	s = j + k
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = g + 5
	Q = 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Q)
	R = 30768
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(R)
	u = 4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(u)%32)))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(T)
	v = r - k
	if v&255 != 0 {
		r = v
		g = l
		j = s
		goto i
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	m.StepsLeft = c - 1
	Fn3289(m, l0, i, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(f)+36))
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Y = Fn1116(m, e, V, U, W, X, 338, b)
	a = m.M
	c = m.StepsLeft
	if Y == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = c - 1
	Fn6544(m, Z, b+48, e, 335, b+76)
	a = m.M
	c = m.StepsLeft
b:
	m.StepsLeft = c - 1
	Fn3297(m, b+44)
	a = m.M
	c = m.StepsLeft
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if x != 0 {
		goto j
	}
k:
	m.G0 = b + 80
	m.G0 = d + 32
	m.StepsLeft = c
	return
c:
	n = 8449531
	goto d
e:
	p = 8637602
	goto f
h:
	N = *(*int32)(unsafe.Add(a, uint32(f)+24))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+73)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto b
j:
	m.StepsLeft = c - 1
	Fn1062(m, x)
	a = m.M
	c = m.StepsLeft
	goto k
}
func Fn3372(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, h, i, c, j, g, n, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == l0+12 {
		c = 2
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		c = 1
		goto a
	}
	if 268435455 < uint32(e) {
		goto b
	}
	f = 1
	h = 3
	i = e << (uint(h) % 32)
	c = e<<(uint(f)%32) | base.B2i32(uint32(h) < uint32(f<<(uint(0-base.I32_clz(i-f))%32)-i))
a:
	j = c << 2
	if l0+12 == d {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn1064(m, d, j)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
e:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	g = Fn1061(m, j)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = n << 2
	if k != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	goto e
f:
	m.StepsLeft = a
	return 0
g:
	base.MemoryCopy(m, g, d, k)
	goto h
d:
	m.StepsLeft = a
	return 0
}
func Fn3377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, h, b, i, s, E, F, G, t, H, I, J, j, K, k, u int32
	var L, N, O, v, P, Q, R, l, S, T, w, g, x, U, V, W int32
	var y, X, Y, Z, n, aa, ab, z, A, o, ac, ad, e, d, p, B int32
	var ae, af, ag, ah, ai, C, aj, D, ak, al, am, q, an, ao, ap, r int32
	f = l2
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f|1 == h {
		goto e
	}
	if base.B2i32(f != 1)|0 == 0 {
		goto f
	}
	if 16777215 < uint32(f) {
		goto g
	}
	T = int32(uint32(f) >> 16)
	w = 2
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = g + 4
	if x < 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(U-g) <= 3 {
		goto i
	}
	y = x
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = 230
	*(*uint8)(unsafe.Add(a, uint32(X+g))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+184))
	n = Z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n
	aa = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(aa) < uint32(n) {
		goto k
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = ab + g
	*(*uint16)(unsafe.Add(a, uint32(z)+1)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(z+3))) = uint8(T)
	A = w - 1
	if A != 0 {
		w = A
		goto h
	}
c:
	e = 1
a:
	if e == 0 {
		r = h
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	B = p + 1
	if B < 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if p == ag {
		goto n
	}
	C = B
o:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	aj = *(*int32)(unsafe.Add(a, uint32(d)+300))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = aj + D
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = 77
	*(*uint8)(unsafe.Add(a, uint32(ak+p))) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(d)+184))
	q = am - D
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = q
	an = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(an) < uint32(q) {
		goto p
	}
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	ap = Fn3011(m, ao, 76, l1)
	a = m.M
	c = m.StepsLeft
	r = ap
d:
	m.StepsLeft = c
	return r
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+74)) = uint8(ad)
	e = 0
	goto a
g:
	o = 0
	m.StepsLeft = c - 1
	Fn2962(m, b, o, 293, o)
	a = m.M
	c = m.StepsLeft
	e = o
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = i + 1
	if s < 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == E {
		goto r
	}
	t = s
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = 228
	*(*uint8)(unsafe.Add(a, uint32(H+i))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(b)+184))
	j = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	K = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(j) <= uint32(K) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	e = 1
	goto a
r:
	m.StepsLeft = c - 1
	F = Fn2959(m, b+12, 1)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+20))
		t = G + 1
		goto s
	}
	e = 0
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = k + 1
	if u < 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k == L {
		goto t
	}
	v = u
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = 229
	*(*uint8)(unsafe.Add(a, uint32(P+k))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	l = R + 2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l
	S = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(l) <= uint32(S) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	e = 1
	goto a
t:
	m.StepsLeft = c - 1
	N = Fn2959(m, b+12, 1)
	a = m.M
	c = m.StepsLeft
	if N != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+20))
		v = O + 1
		goto u
	}
	e = 0
	goto a
i:
	m.StepsLeft = c - 1
	V = Fn2959(m, b+12, 4)
	a = m.M
	c = m.StepsLeft
	if V != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(b)+20))
		y = W + 4
		goto j
	}
	e = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+74)) = uint8(af)
	m.StepsLeft = c
	return 0
n:
	m.StepsLeft = c - 1
	ah = Fn11124(m, d+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if ah == 0 {
		r = h
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = ai + 1
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = q
	goto q
}
func Fn3381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, H, f, I, J, j, g, t, K, L, N, c, n, O, P, i int32
	var Q, d, R, S, T, u, U, o, h, v, V, W, X, p, w, x int32
	var q, y, z, A, B, C, Y, D, Z, e, k, E, aa, ab, ac, ad int32
	var ae, F, af, ag, G, ah, l, r int32
	if l1 != 0 {
		goto d
	}
e:
	r = 1
b:
	m.StepsLeft = b
	return r
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	f = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(f))) = s
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if j != 0 {
		goto h
	}
	c = f
i:
	n = 0
	if c == n {
		r = n
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O&-3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(q)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == 0 {
		e = q
		goto c
	}
	A = q
	B = z
	C = y
k:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = 1
	if uint32(D) < uint32(Y-D) {
		e = A
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = base.I64_extend_i32_u(C) | 4294967296
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	e = Z
c:
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	E = k + 1
	if E < 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if k == ac {
		goto m
	}
	F = E
n:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = 172
	*(*uint8)(unsafe.Add(a, uint32(af+k))) = uint8(ag)
	G = *(*int32)(unsafe.Add(a, uint32(e)+184))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(ah) < uint32(G) {
		goto o
	}
p:
	l = 1
a:
	if l == 0 {
		r = n
		goto b
	}
	goto e
f:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+73)) = uint8(J)
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	if g != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = N
	goto i
q:
	t = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if t != g+44 {
		goto s
	}
t:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto t
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	d = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 416
	T = *(*int32)(unsafe.Add(a, uint32(i)+416))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+416)) = d
	if uint32(P-1) < 2 {
		goto v
	}
	u = 6
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(u)
	U = *(*int32)(unsafe.Add(a, uint32(i)+420))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = -1
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 44
x:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if h != 0 {
		goto y
	}
	p = d
z:
	if p == 0 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	A = w
	B = p
	C = x
	goto k
u:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+73)) = uint8(S)
	goto x
v:
	u = 7
	goto w
y:
	v = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if v != h+44 {
		goto B
	}
C:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = X
	goto z
B:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto C
A:
	l = 0
	goto a
l:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+74)) = uint8(ab)
	l = 0
	goto a
m:
	m.StepsLeft = b - 1
	ad = Fn2959(m, e+12, 1)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
		F = ae + 1
		goto n
	}
	l = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = G
	goto p
}
func Fn3388(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, t, E, F, c, u, G, H, I, J, K, l, v, L, N, O int32
	var n, P, Q, o, w, x, d, R, y, p, q, h, S, e, r, T int32
	var i, f, z, s, U, V, A, g, j, B, W, C, X, Y, Z, k int32
	var aa int32
	_, _ = F, P
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if D == 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	u = *(*int32)(unsafe.Add(a, uint32(c)+144))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+968))
	if H == 3 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if I != 99 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = K - 1
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(v) <= uint32(l) {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L+l<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = N - -1048576
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	n = *(*int32)(unsafe.Add(a, uint32(O)+68))
	P = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(n)+1260)), base.Ui32(int32(1))))
	Q = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+1276)), uint32(Q))
	o = *(*int32)(unsafe.Add(a, uint32(n)+112))
	w = o + 24168
	m.StepsLeft = b - 1
	x = Fn1044(m, w)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto g
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(X+40))) = x
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(t)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	F = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(E)+2284)), base.Ui32(t)))
	goto e
f:
	Z = m.G0
	k = Z - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	m.StepsLeft = b - 1
	aa = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = aa
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
h:
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y+40))) = C
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[34]))))
	if d != 0 {
		goto i
	}
	y = 0
j:
	p = y << 2
	q = d + p
	h = q + p
	if d == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(S) {
		i = d
		f = q
		goto b
	}
	e = d + 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = e + p
	if uint32(h) <= uint32(r) {
		i = e
		f = r
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(T) < 2 {
		e = e + 4
		goto l
	}
	i = e
	f = r
b:
	if f != h {
		goto m
	}
c:
	m.StepsLeft = b - 1
	C = Fn1046(m, w)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto h
	}
	goto a
i:
	y = int32(1) << (uint(32-R) % 32)
	goto j
k:
	i = 0
	f = q
	goto b
m:
	z = i
	s = f
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	V = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U)+28)), uint32(V))
	A = 4
	g = s + A
	j = z + A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(g) {
		goto p
	}
	B = 4
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(W) < 2 {
		g = g + B
		j = j + B
		goto o
	}
p:
	if g != h {
		z = j
		s = g
		goto n
	}
	goto c
	goto c
}
func Fn3532(m *base.Module, l0 int32, l1 int32) {
	var n uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, g, d, p, q, r, s, h, i, c, j, k, t, l, e int32
	var u, v, w, x int32
	_, _ = q, v
	f = l1 & -1048576
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		goto a
	}
	g = int32(1) << (uint(int32(uint32(l1)>>3)) % 32)
	d = f + int32(uint32(l1)>>6)&16380 - 192
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if g&p != 0 {
		goto a
	}
	q = 0
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	s = int32(int64(r) | int64(g))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(s))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h&16 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, l1)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
b:
	if h&32 == 0 {
		goto a
	}
	i = l1
c:
	n++
	if n&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j&16 == 0 {
		goto a
	}
	k = c & -1048576
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if t != 0 {
		goto a
	}
	l = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	e = k + int32(uint32(c)>>6)&16380 - 192
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if l&u != 0 {
		goto a
	}
	v = 0
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	x = int32(int64(w) | int64(l))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(x))
	if j&32 != 0 {
		i = c
		goto c
	}
	goto a
	goto a
}
func Fn3567(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, i, r, s, t, e, j, u, k, l, f, g, h int32
	var v, w, n, x, y, z, d, A int32
	_ = y
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o&8 == 0 {
		goto a
	}
	c = l0 & -1048576
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	i = q & -4
c:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if int32(1)<<(uint(s)%32)&28 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(t)+3752))
	if e == 0 {
		goto a
	}
	j = int32(uint32(l0) >> 3)
	u = *(*int32)(unsafe.Add(a, uint32(l0&-4096)+16))
	k = 5
	l = j&511 + u<<(uint(k)%32)
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(f<<(uint(k)%32)) <= uint32(l+1) {
		goto a
	}
	g = int32(uint32(l) >> 5)
	if uint32(f) <= uint32(g) {
		goto d
	}
	h = int32(1) << (uint(j) % 32)
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	if h&w == 0 {
		goto a
	}
	n = c + int32(uint32(l0)>>6)&16380 - 192
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if x&h != 0 {
		goto a
	}
	y = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(h)))
a:
	m.StepsLeft = b
	return
d:
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = b - 1
	A = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = A
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = c + 32
	goto c
}
func Fn3686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, G, H, I, c, n, o, J, K, p, q, L, r, s, d, g int32
	var N, O, e, t, u, v, f, j, w, x, y, z, A, B, P, k int32
	var C, Q, R, h, S, D, T, E, l, i int32
	_, _ = Q, R
	F = *(*int32)(unsafe.Add(b, uint32(l2&-1048576)))
	if F == 0 {
		goto e
	}
	if l3&1048575 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	I = Fn3412(m, l1+996, l3, l5, 1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return I
e:
	m.StepsLeft = a - 1
	G = Fn3412(m, l1+996, l3, l5, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return G
h:
	if uint32(l5) < uint32(l4) {
		goto i
	}
	c = (l5 + 7) & -8
	if 1024 < uint32(c) {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = n + c
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(J) < uint32(o) {
		goto j
	}
	r = n
	s = o
k:
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	i = r
l:
	if i == 0 {
		goto m
	}
	if l4 != 0 {
		goto n
	}
o:
	m.StepsLeft = a
	return i
f:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l3&-1048576)+8)))
	if H != 2 {
		goto h
	}
	goto g
i:
	m.StepsLeft = a
	return l3
a:
	d = l1 + 996
	g = 1
	if 1044481 <= uint32(c) {
		goto p
	}
	if uint32(c) <= 4080 {
		goto q
	}
	e = (c + 4095) & 2093056
	t = 28 - base.I32_clz(e-1)
	m.StepsLeft = a - 1
	u = Fn3409(m, d, e, t, 16, g)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto r
	}
	f = u
s:
	j = f & -1048576
	w = int32(uint32(f)>>15) & 28
	x = j | w
	y = 1
	z = 12
	A = int32(uint32(f) >> (uint(z) % 32))
	B = y << (uint(A) % 32)
	P = *(*int32)(unsafe.Add(b, uint32(x)+52))
	*(*int32)(unsafe.Add(b, uint32(x)+52)) = int32(int64(B) | int64(P))
	k = A&255 + int32(uint32(e)>>(uint(z)%32)) - y
	C = int32(uint32(k) >> 5)
	if uint32(k) < 256 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn10874(m, C, 8)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = a - 1
	K = Fn3680(m, l0)
	b = m.M
	a = m.StepsLeft
	if K != 99 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = p + c
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(L) < uint32(q) {
		goto a
	}
	r = p
	s = q
	goto k
b:
	i = l
	goto l
p:
	m.StepsLeft = a - 1
	N = Fn3407(m, d, c, g, 0)
	b = m.M
	a = m.StepsLeft
	l = N
	goto b
q:
	m.StepsLeft = a - 1
	O = Fn3408(m, d, c, g, 0)
	b = m.M
	a = m.StepsLeft
	l = O
	goto b
c:
	l = E
	goto b
r:
	m.StepsLeft = a - 1
	v = Fn3410(m, d, e, t, g)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		E = 0
		goto c
	}
	f = v
	goto s
d:
	E = f
	goto c
t:
	Q = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(b, uint32(j+C<<2)+84)), base.Ui32(int32(1)<<(uint(k)%32))))
	R = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(b, uint32(j+w)+116)), base.Ui32(B)))
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	S = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[35])))
	D = S + e
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[35]))) = D
	T = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[36])))
	if uint32(D) <= uint32(T<<3) {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3683(m, h+4992)
	b = m.M
	a = m.StepsLeft
	goto d
m:
	m.StepsLeft = a
	return 0
n:
	base.MemoryCopy(m, i, l3, l4)
	goto o
}
func Fn3797(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, e, z, d, A, j, B, k, l, C, D, E, F, G, H, f int32
	var I, n, J, K, c, o, L, p, g, q, N, h, r, O, s, t int32
	var u, P, i, v, Q, w, x, R, S, T, U, V int32
	y = m.G0
	e = y - 16
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if d == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d&-1048576)+8)))
	if A != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j&1 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 25377512 {
		goto e
	}
	m.StepsLeft = b - 1
	H = Fn3784(m, l1, d)
	a = m.M
	b = m.StepsLeft
	f = H
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(J&-1048576)))
	if K == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	o = e + 12
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	if L != 1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q != 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if u != 0 {
		goto h
	}
i:
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if R != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if uint32(U) < uint32(V) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c+6864, 20)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	B = 0
	k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	l = k & -8
	C = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if C == B {
		f = l
		goto b
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+83)) = uint8(D)
	f = l
	goto b
e:
	m.StepsLeft = b - 1
	G = Fn3783(m, l1, d)
	a = m.M
	b = m.StepsLeft
	f = G
	goto b
k:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = N
	r = q << 2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(p-O) <= 1048575 {
		goto a
	}
	s = 4
	t = r - s
	if t != 0 {
		h = h + s
		r = t
		goto l
	}
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(g)+80))
	i = P
	v = u << 2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(p-Q) <= 1048575 {
		goto a
	}
	w = 4
	x = v - w
	if x != 0 {
		i = i + w
		v = x
		goto m
	}
	goto i
j:
	m.StepsLeft = b - 1
	S = Fn1535(m, c+6992, c+7020)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto k
	}
	goto c
	goto c
}
func Fn3831(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, e, i, f, j, k, u, v, l, n, o, c, p, w int32
	var x, q, y, z, r, A, B, s, C, D, t int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		h = g << 2
		e = h - 4
		i = 12
		if e&i != i {
			f = d
			j = 0 - (int32(uint32(e)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				k = *(*int32)(unsafe.Add(b, uint32(f)))
				u = *(*int32)(unsafe.Add(b, uint32(k)))
				v = *(*int32)(unsafe.Add(b, uint32(u)+12))
				m.StepsLeft = a - 1
				m.T0[v].(func(*base.Module, int32))(m, k)
				b = m.M
				a = m.StepsLeft
				l = f + 4
				n = j + 1
				if n != 0 {
					f = l
					j = n
					continue
				}
				break
				break
			}
			o = l
		} else {
			o = d
		}
		if uint32(e) < 12 {
		} else {
			c = o
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				p = *(*int32)(unsafe.Add(b, uint32(c)))
				w = *(*int32)(unsafe.Add(b, uint32(p)))
				x = *(*int32)(unsafe.Add(b, uint32(w)+12))
				m.StepsLeft = a - 1
				m.T0[x].(func(*base.Module, int32))(m, p)
				b = m.M
				a = m.StepsLeft
				q = *(*int32)(unsafe.Add(b, uint32(c+4)))
				y = *(*int32)(unsafe.Add(b, uint32(q)))
				z = *(*int32)(unsafe.Add(b, uint32(y)+12))
				m.StepsLeft = a - 1
				m.T0[z].(func(*base.Module, int32))(m, q)
				b = m.M
				a = m.StepsLeft
				r = *(*int32)(unsafe.Add(b, uint32(c+8)))
				A = *(*int32)(unsafe.Add(b, uint32(r)))
				B = *(*int32)(unsafe.Add(b, uint32(A)+12))
				m.StepsLeft = a - 1
				m.T0[B].(func(*base.Module, int32))(m, r)
				b = m.M
				a = m.StepsLeft
				s = *(*int32)(unsafe.Add(b, uint32(c+12)))
				C = *(*int32)(unsafe.Add(b, uint32(s)))
				D = *(*int32)(unsafe.Add(b, uint32(C)+12))
				m.StepsLeft = a - 1
				m.T0[D].(func(*base.Module, int32))(m, s)
				b = m.M
				a = m.StepsLeft
				t = c + 16
				if t != d+h {
					c = t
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
func Fn3859(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, c, h, q, r, i, j, s, e, k, l, t, u, d, v int32
	var n, o, w, f, x, y, z int32
	var A int64
	_ = z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if p != 1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		A = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = A + 256
		c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(a, uint32(c)+24))
		q = *(*int32)(unsafe.Add(a, uint32(c)+20))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		i = 32 - r
		j = int32(1) << (uint(i) % 32)
		s = *(*int32)(unsafe.Add(a, uint32(c)+16))
		if s != 0 {
			e = j
		} else {
			e = 0
		}
		if uint32(h+q) < uint32(int32(uint32(e*3)>>2)) {
		} else {
			k = 2
			if uint32(h) < uint32(int32(uint32(e)>>(uint(k)%32))) {
				l = k << (uint(i) % 32)
			} else {
				l = j
			}
			m.StepsLeft = b - 1
			t = Fn3862(m, c, l)
			a = m.M
			b = m.StepsLeft
			if t != 2 {
			} else {
				m.StepsLeft = b - 1
				Fn3866(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if u != 1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		v = *(*int32)(unsafe.Add(a, uint32(d)+20))
		n = v << 2
		if 12 <= uint32(n) {
			o = 1
			w = base.I32_div_u_s(n|2, int32(3))
			f = o << (uint(0-base.I32_clz(w-o)) % 32)
		} else {
			f = 4
		}
		x = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if x == 0 {
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			if int32(uint32(f)>>(uint(32-y)%32)) != 0 {
			} else {
				m.StepsLeft = b - 1
				z = Fn3862(m, d, f)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn3894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, f, r, s, g, i, j, k, t, u, l, e, p, v, c int32
	var n, w, x, d, o, y int32
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	if l1 == h {
		e = h
		goto a
	}
	if l1 < 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(r) < uint32(l1) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = (0-i)&7 + i
	k = j + l1
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(t) < uint32(k))|base.B2i32(uint32(k) < uint32(i)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	if j != 0 {
		e = j
		goto a
	}
b:
	m.StepsLeft = b - 1
	u = Fn2611(m, f, l1)
	a = m.M
	b = m.StepsLeft
	l = u
e:
	if l == 0 {
		goto f
	}
	e = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	p = l2 + e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1 + e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	m.StepsLeft = b
	return l0
f:
	x = m.G0
	d = x - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8398187
	o = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, o, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	y = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, y, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = o
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = m.G0
	c = v - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8398187
	n = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, n, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, w, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = n
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	s = Fn2612(m, f, l1)
	a = m.M
	b = m.StepsLeft
	l = s
	goto e
}
func Fn3976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, k, e, n, s, t, o, p, u, q, v, l int32
	var w, r, x, y, z, A, f, g int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	j = m.G0
	k = j - 256
	if uint32(j) < uint32(k) {
		f = d
		g = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	s = base.B2i32(uint32(n) <= uint32(i))
	if s == 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if o != 0 {
		goto f
	}
b:
	l = 1
c:
	if uint32(n) <= uint32(i) {
		f = d
		g = h
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+92+l<<2)))
	if uint32(k) <= uint32(w) {
		f = d
		g = h
		goto a
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, r, l0, 0)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f = A - 1
	g = z
a:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	m.G0 = j
	m.StepsLeft = b
	return g
d:
	t = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if uint32(t) < uint32(k) {
		goto g
	}
	goto e
f:
	p = 2
	u = *(*int32)(unsafe.Add(a, uint32(e)+112))
	q = *(*int32)(unsafe.Add(a, uint32(u)+568))
	if q == 0 {
		l = p
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+296))
	if v != q {
		l = p
		goto c
	}
	goto b
	goto b
}
func Fn3979(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p int64
	var e, f, s, t, g, h, i, j, u, v, k, l, q, r, w, x int32
	var c, n, y, z, d, o, A int32
	p = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(p)>>32)) != 0 {
		goto a
	}
	e = base.I32_wrap_i64(p)
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(s) < uint32(e) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = (0-h)&7 + h
	j = i + e
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(u) < uint32(j))|base.B2i32(uint32(j) < uint32(h)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	if i != 0 {
		l = i
		goto e
	}
b:
	m.StepsLeft = b - 1
	v = Fn2611(m, f, e)
	a = m.M
	b = m.StepsLeft
	k = v
f:
	if k == 0 {
		goto g
	}
	l = k
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q <= 0 {
		goto c
	}
	r = q * 12
	if r == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, l, w, r)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	m.StepsLeft = b
	return
g:
	z = m.G0
	d = z - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8398187
	o = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, o, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, A, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = o
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G0
	c = x - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8398187
	n = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, n, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	y = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, y, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = n
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	t = Fn2612(m, f, e)
	a = m.M
	b = m.StepsLeft
	k = t
	goto f
}
func Fn3988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, f, g, h, i, r, s, j, d, t, k, l, u, o int32
	var v, c, n, w int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(p) <= 11 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = (0-g)&7 + g
	i = h + 12
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(r) < uint32(i))|base.B2i32(uint32(i) < uint32(g)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	if h != 0 {
		d = h
		goto c
	}
a:
	m.StepsLeft = b - 1
	s = Fn2611(m, e, 12)
	a = m.M
	b = m.StepsLeft
	j = s
d:
	if j == 0 {
		goto e
	}
	d = j
c:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l < k {
		goto f
	}
	o = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b
	return d
e:
	v = m.G0
	c = v - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8402548
	n = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, n, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, w, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = n
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	q = Fn2612(m, e, 12)
	a = m.M
	b = m.StepsLeft
	j = q
	goto d
f:
	m.StepsLeft = b - 1
	u = Fn11164(m, t, k, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	o = u
	goto g
}
func Fn3993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, f, g, h, i, r, s, j, d, t, k, l, u, o int32
	var v, c, n, w int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(p) <= 11 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = (0-g)&7 + g
	i = h + 12
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(r) < uint32(i))|base.B2i32(uint32(i) < uint32(g)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	if h != 0 {
		d = h
		goto c
	}
a:
	m.StepsLeft = b - 1
	s = Fn2611(m, e, 12)
	a = m.M
	b = m.StepsLeft
	j = s
d:
	if j == 0 {
		goto e
	}
	d = j
c:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l < k {
		goto f
	}
	o = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b
	return d
e:
	v = m.G0
	c = v - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8402548
	n = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, n, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, w, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = n
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	q = Fn2612(m, e, 12)
	a = m.M
	b = m.StepsLeft
	j = q
	goto d
f:
	m.StepsLeft = b - 1
	u = Fn11164(m, t, k, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	o = u
	goto g
}
func Fn4036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, r, s, g, h, i, j, t, u, k, l, p, q, v, w int32
	var c, n, x, y, d, o, z int32
	e = l1 << 1
	if 0 <= e|l1 {
		goto c
	}
	w = m.G0
	c = w - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8398187
	n = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, n, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, x, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = n
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G0
	d = y - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8398187
	o = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, o, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, z, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = o
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(r) < uint32(e) {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = (0-h)&7 + h
	j = i + e
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(t) < uint32(j))|base.B2i32(uint32(j) < uint32(h)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	if i != 0 {
		l = i
		goto f
	}
a:
	m.StepsLeft = b - 1
	u = Fn2611(m, f, e)
	a = m.M
	b = m.StepsLeft
	k = u
g:
	if k == 0 {
		goto d
	}
	l = k
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p <= 0 {
		goto b
	}
	q = p << 1
	if q == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, l, v, q)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	s = Fn2612(m, f, e)
	a = m.M
	b = m.StepsLeft
	k = s
	goto g
}
func Fn4053(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, G, f, H, I, J, z, r, k, R, S, K, T, o, s, U int32
	var t, b, V, d, u, A, W, X, j, B, Y, p, Z, aa, L, g int32
	var ab, ac, l, C, v, ad, ae, N, O, h, D, af, q, ag, ah, P int32
	var i, ai, aj, n, E, w, ak, al, Q, am, an, e, ao, x, y, ap int32
	var aq, ar, as, at, au, av int64
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == 0 {
		goto e
	}
	f = F
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(l1) < uint32(H) {
		goto f
	}
	if uint32(l1) <= uint32(H) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J != 0 {
		f = J
		goto b
	}
	z = f
	r = f + 4
c:
	m.StepsLeft = c - 1
	k = Fn1061(m, 24)
	a = m.M
	c = m.StepsLeft
	if k != 0 {
		goto h
	}
	an = m.G0
	e = an + -64
	m.G0 = e
	ao = int32(*(*uint16)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(ao)
	aq = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = as
	at = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = at
	au = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	av = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(e))) = av
	x = 24
	y = 32
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(e+y))) = uint8(ap)
	if uint32(x) < 16 {
		goto j
	}
	if 17 < uint32(y) {
		x = int32(uint32(x) >> 4)
		y = y - 1
		goto i
	}
j:
	m.StepsLeft = c - 1
	Fn10871(m, e)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = l0 + 4
	z = G
	r = G
	goto c
f:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I != 0 {
		f = I
		goto b
	}
	z = f
	r = f
	goto c
g:
	m.StepsLeft = c
	return
h:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(S)))
	if K != 0 {
		goto k
	}
	o = k
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = base.B2i32(s == o)
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(U)
	if s == o {
		goto a
	}
	t = o
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(t)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if V != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == b {
		goto n
	}
	if u == 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if ae != 0 {
		goto d
	}
	N = u
o:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(base.B2i32(s == d))
	*(*uint8)(unsafe.Add(a, uint32(N)+12)) = uint8(O)
	if d != s {
		t = d
		goto m
	}
a:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al + Q
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am + Q
	m.StepsLeft = c
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	o = T
	goto l
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != t {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto r
	}
	q = d
s:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if ag == b {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
u:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = h
	i = ah
v:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+12)) = uint8(ai)
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(aj)
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	if E != 0 {
		goto w
	}
x:
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak == i {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
z:
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	goto a
d:
	goto p
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A == 0 {
		goto A
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if W == 0 {
		N = A
		goto o
	}
A:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X == t {
		goto B
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	if B != 0 {
		goto C
	}
	p = d
D:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z == b {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
F:
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = j
	g = aa
G:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+12)) = uint8(ab)
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ac)
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto H
	}
I:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if ad == g {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
K:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	goto a
B:
	L = b
	g = d
	goto G
C:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = Y
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = g
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	goto K
q:
	P = b
	i = d
	goto v
r:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = af
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	goto z
}
func Fn4099(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, o, e, p, q, f, g, h, i, r, s, j, t, d, k, u int32
	var b, v, l int32
	n = l1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(p) <= 47 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = (0-g)&7 + g
	i = h + 48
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
	s = Fn2611(m, e, 48)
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
	u = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = c - 1
	Fn973(m, u, 8631474, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = k
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+17)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 25407280
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	q = Fn2612(m, e, 48)
	a = m.M
	c = m.StepsLeft
	j = q
	goto d
}
func Fn4201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, e, l, h, a, n, i, o, j, f, p, g, q, k, r, s int32
	_ = q
	d = l1
	e = l2
	l = m.G0
	h = 32
	a = l - h
	m.G0 = a
	*(*uint16)(unsafe.Add(b, uint32(a)+26)) = uint16(d)
	*(*uint16)(unsafe.Add(b, uint32(a)+20)) = uint16(e)
	if uint32((d-h)&65535) <= 94 {
		n = 41
		*(*uint16)(unsafe.Add(b, uint32(a)+30)) = uint16(n)
		*(*uint8)(unsafe.Add(b, uint32(a)+29)) = uint8(d)
		i = 40
	} else {
		i = 0
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+28)) = uint8(i)
	if uint32((e-32)&65535) <= 94 {
		o = 41
		*(*uint16)(unsafe.Add(b, uint32(a)+24)) = uint16(o)
		*(*uint8)(unsafe.Add(b, uint32(a)+23)) = uint8(e)
		j = 40
	} else {
		j = 0
	}
	f = 16
	*(*int32)(unsafe.Add(b, uint32(a+f))) = l3
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	*(*uint8)(unsafe.Add(b, uint32(a)+22)) = uint8(j)
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 22
	p = m.G0
	g = p - f
	m.G0 = g
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = a
	m.StepsLeft = c - 1
	q = Fn1052(m, 25926168, 8633339, a)
	b = m.M
	c = m.StepsLeft
	m.G0 = g + f
	k = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(b, uint32(k)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+80))
	m.StepsLeft = c - 1
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, k, d, e, l3)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + 32
	m.StepsLeft = c
	return
}
func Fn4202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, e, l, h, a, n, i, o, j, f, p, g, q, k, r, s int32
	_ = q
	d = l1
	e = l2
	l = m.G0
	h = 32
	a = l - h
	m.G0 = a
	*(*uint16)(unsafe.Add(b, uint32(a)+26)) = uint16(d)
	*(*uint16)(unsafe.Add(b, uint32(a)+20)) = uint16(e)
	if uint32((d-h)&65535) <= 94 {
		n = 41
		*(*uint16)(unsafe.Add(b, uint32(a)+30)) = uint16(n)
		*(*uint8)(unsafe.Add(b, uint32(a)+29)) = uint8(d)
		i = 40
	} else {
		i = 0
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+28)) = uint8(i)
	if uint32((e-32)&65535) <= 94 {
		o = 41
		*(*uint16)(unsafe.Add(b, uint32(a)+24)) = uint16(o)
		*(*uint8)(unsafe.Add(b, uint32(a)+23)) = uint8(e)
		j = 40
	} else {
		j = 0
	}
	f = 16
	*(*int32)(unsafe.Add(b, uint32(a+f))) = l3
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	*(*uint8)(unsafe.Add(b, uint32(a)+22)) = uint8(j)
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 22
	p = m.G0
	g = p - f
	m.G0 = g
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = a
	m.StepsLeft = c - 1
	q = Fn1052(m, 25926168, 8633584, a)
	b = m.M
	c = m.StepsLeft
	m.G0 = g + f
	k = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(b, uint32(k)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+84))
	m.StepsLeft = c - 1
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, k, d, e, l3)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + 32
	m.StepsLeft = c
	return
}
func Fn4208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, i, b, j, g, e, k, f, l, h, n, o int32
	_ = l
	d = l3
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(d)
	if uint32((d-32)&65535) <= 94 {
		j = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+46)) = uint16(j)
		*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(d)
		g = 40
	} else {
		g = 0
	}
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l7
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	k = m.G0
	f = k - e
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	m.StepsLeft = c - 1
	l = Fn1052(m, 25926168, 8631502, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = f + e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+108))
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, h, l1, l2, d, l4, l5, l6, l7)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 48
	m.StepsLeft = c
	return
}
func Fn4246(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, j, k, d, l, e, f, g, h, n, o, p int32
	i = m.G0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b < c {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
b:
	return
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(i) < uint32(j)) {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(n+b))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
		return
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if k != 0 {
		goto b
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(d)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	f = -1
	if 65535 < uint32(e) {
		goto c
	}
	g = f
d:
	if e == 2097152 {
		goto e
	}
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + b
	return
c:
	g = -2
	goto d
e:
	h = f
	goto f
}
func Fn4250(m *base.Module, l0 int32) {
	a := m.M
	var j, d, b, c, k, l, e, n, f, g, h, i, o, p, q int32
	j = m.G0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b < c {
		goto a
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
b:
	return
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(j) < uint32(k)) {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(o+b))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 2
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
		return
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if l != 0 {
		goto b
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(e)
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	g = -1
	if 65535 < uint32(f) {
		goto c
	}
	h = g
d:
	if f == 2097152 {
		goto e
	}
	i = h
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + b
	return
c:
	h = -2
	goto d
e:
	i = g
	goto f
}
func Fn4320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var l, t, n, h, o, p, c, q, d, i, e, f, u, g, j, k int32
	var r, s int32
	_ = u
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if l != 0 {
		goto a
	}
	n = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(h)+84))
	p = o - 108
	if 4 <= uint32(p) {
		goto c
	}
	s = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	m.StepsLeft = b
	return
a:
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = t + 33
	goto b
c:
	c = l2 - n
	q = int32(uint32(p) >> 2)
	d = 0
	i = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(uint32(i-d)>>1) + d
	f = *(*int32)(unsafe.Add(a, uint32(o+h+e*20+12)))
	if f == c {
		goto f
	}
	u = base.B2i32(uint32(c) < uint32(f))
	if uint32(c) < uint32(f) {
		goto g
	}
	g = i
h:
	if uint32(c) < uint32(f) {
		goto i
	}
	j = e + 1
j:
	if g != j {
		d = j
		i = g
		goto e
	}
	k = g
k:
	if uint32(k) < uint32(q) {
		goto l
	}
	r = 0
m:
	s = r
	goto d
f:
	k = e
	goto k
g:
	g = e
	goto h
i:
	j = d
	goto j
l:
	r = h + k<<2 + 108
	goto m
}
func Fn4359(m *base.Module, l0 int32) {
	var Q uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, f, s, S, t, T, g, u, v, w, x, U, V, W, h, c int32
	var y, X, z, A, d, Y, B, C, D, E, i, j, k, Z, l, aa int32
	var n, e, ab, o, p, ac, F, G, ad, ae, H, af, ag, I, ah, ai int32
	var aj, ak, q, al, am, J, an, ao, K, L, ap, aq, N, ar, as, O int32
	var at, au, av, aw, r, ax, ay, P, az int32
	_, _, _, _, _, _ = W, ab, al, an, ax, az
	R = m.G0
	f = R - 16
	m.G0 = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if S == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn964(m, T)
	a = m.M
	b = m.StepsLeft
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	if u == g {
		goto c
	}
	v = u
f:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	w = Fn1044(m, 25953488)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto g
	}
	ac = m.G1
	F = 40
	*(*int32)(unsafe.Add(a, uint32(ac+F))) = w
	G = 8530256
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+F)))
	m.StepsLeft = b - 1
	H = Fn927(m, ae)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, _consts[50]))
	if af < 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	I = ag
i:
	ah = *(*int32)(unsafe.Add(a, _consts[51]))
	ai = *(*int32)(unsafe.Add(a, _consts[52]))
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if aj == 0 {
		goto j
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
j:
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
	*(*int32)(unsafe.Add(a, _consts[52])) = ai
	*(*int32)(unsafe.Add(a, _consts[51])) = ah
	if base.B2i32(I == 0) == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	v = s
	goto f
m:
	ao = m.G1
	K = 40
	*(*int32)(unsafe.Add(a, uint32(ao+K))) = p
	L = 8530192
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap+K)))
	m.StepsLeft = b - 1
	N = Fn927(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, _consts[50]))
	if ar < 0 {
		goto n
	}
	m.StepsLeft = b - 1
	as = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	O = as
o:
	at = *(*int32)(unsafe.Add(a, _consts[51]))
	au = *(*int32)(unsafe.Add(a, _consts[52]))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if av == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aw = Fn1018(m, L)
	a = m.M
	b = m.StepsLeft
	r = 25925896
	m.StepsLeft = b - 1
	ax = Fn985(m, L, aw, 1, r)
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
p:
	m.StepsLeft = b - 1
	ay = Fn1018(m, N)
	a = m.M
	b = m.StepsLeft
	P = 25925896
	m.StepsLeft = b - 1
	az = Fn985(m, N, ay, 1, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[52])) = au
	*(*int32)(unsafe.Add(a, _consts[51])) = at
	if base.B2i32(O == 0) == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = 15
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32, int32))(m, l0, f+x)
	a = m.M
	b = m.StepsLeft
	W = 25953488
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[55]))
	y = c & 128
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	z = c & x
	if z == h {
		j = h
		k = h
		goto a
	}
	A = m.G1
	d = A + 52
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	B = *(*int32)(unsafe.Add(a, _consts[57]))
	if Y != B&1073741823 {
		o = 63
		goto b
	}
	if c&3 != 1 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[58]))
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = C - 1
	p = 0
s:
	if p != 0 {
		goto m
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return
b:
	p = o
	goto s
a:
	Z = 25953492
t:
	Q++
	if Q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, _consts[57]))
	aa = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[57])), base.Ui32(l), base.Ui32(j)))
	if l != aa {
		goto t
	}
	n = 0
	if base.B2i32(z == n)|base.B2i32(y == n) == n {
		goto u
	}
v:
	e = 0
	if base.B2i32(X == e)&base.B2i32(e <= l) != 0 {
		o = e
		goto b
	}
	ab = base.AtomicNotify(m, Z, int32(0), int32(1))
	o = e
	goto b
d:
	if y != 0 {
		goto w
	}
x:
	D = B << 1 & (c << 29) >> 31 & 2147483647
	E = *(*int32)(unsafe.Add(a, _consts[59]))
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	if i == A+124 {
		j = D
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i-4))) = E
	j = D
	k = d
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25953504
	goto x
u:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 0
	goto v
h:
	I = 0
	goto i
k:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto l
n:
	O = 0
	goto o
q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn4425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, q, y, z, l, A, r, s, B, f, C, d int32
	var g, i, D, n, E, F, G, H, I, J, K, L, N, O, o, P int32
	var h, Q, R, S, j, T int32
	var k, e, p int64
	var t float64
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(v) < uint32(w) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G0
	j = S - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	m.StepsLeft = b - 1
	T = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = T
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
	if uint64(k) <= 18446743536838639615 {
		goto f
	}
	q = 0
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(q^base.B2i32(y == 28)) | -515396075520
	z = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	l = z - 1
	A = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(s) <= uint32(l) {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	f = B + l<<3
	C = m.G0
	d = C - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if E == 0 {
		goto b
	}
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(F)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if G == 1 {
		goto h
	}
i:
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, L, g, O)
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
		goto j
	}
k:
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
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint64(k) < 18446743528248705024 {
		goto l
	}
	t = base.F64_convert_i32_s(base.I32_wrap_i64(k))
m:
	q = base.F64_eq(base.F64_convert_i32_s(x), t)
	goto g
l:
	t = base.F64_reinterpret_i64(k)
	goto m
h:
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+68))
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J+172)))
	if I != K {
		goto b
	}
	goto i
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if Q != 1 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == R {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	P = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if P != 0 {
		goto a
	}
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, z, A, n, B, r, s, C, f, D, d, g, i int32
	var E, o, F, G, H, I, J, K, L, N, O, P, p, Q, h, R int32
	var S, T, j, U int32
	var k, e, q int64
	var t, u, l, v float64
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(x) < uint32(y) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G0
	j = T - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = b - 1
	U = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = U
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616914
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
	if uint64(k) < 18446743528248705024 {
		goto g
	}
	t = base.F64_convert_i32_s(base.I32_wrap_i64(k))
h:
	u = base.F64_sqrt(t)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if z != 0 {
		goto i
	}
	l = u
j:
	if base.F64_ne(l, l) != 0 {
		goto k
	}
	v = l
l:
	*(*float64)(unsafe.Add(a, uint32(c))) = v
	A = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = A - 1
	B = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(s) <= uint32(n) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	f = C + n<<3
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
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if F == 0 {
		goto b
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(G)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if H == 1 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, N, g, P)
	a = m.M
	b = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	if uint64(q) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if p == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, p, p, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
g:
	t = base.F64_reinterpret_i64(k)
	goto h
i:
	l = base.F64_promote_f32(base.F32_demote_f64(u))
	goto j
k:
	v = math.Float64frombits(uint64(0x7ff8000000000000))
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
func Fn4452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, l, z, r, s, A, f, B, d, g, i, C int32
	var n, D, E, F, G, H, I, J, K, L, N, o, O, h, P, Q int32
	var R, j, S int32
	var k, e, p int64
	var t, u float64
	var q float32
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(w) < uint32(x) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G0
	j = R - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	m.StepsLeft = b - 1
	S = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = S
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616914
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
	if uint64(k) < 18446743528248705024 {
		goto g
	}
	t = base.F64_convert_i32_s(base.I32_wrap_i64(k))
h:
	q = base.F32_demote_f64(t)
	if base.F32_eq(q, q) != 0 {
		goto i
	}
	u = math.Float64frombits(uint64(0x7ff8000000000000))
j:
	*(*float64)(unsafe.Add(a, uint32(c))) = u
	y = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	l = y - 1
	z = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(s) <= uint32(l) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	f = A + l<<3
	B = m.G0
	d = B - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if D == 0 {
		goto b
	}
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(E)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if F == 1 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, K, g, N)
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
		goto m
	}
n:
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
	t = base.F64_reinterpret_i64(k)
	goto h
i:
	u = base.F64_promote_f32(q)
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+68))
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I+172)))
	if H != J {
		goto b
	}
	goto l
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if P != 1 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == Q {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	O = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if O != 0 {
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, S, i, d, j, y, z, A, s, B, C, D, E, e int32
	var F, f, G, H, I, J, K, T, t, U, L, N, V, k, W, g int32
	var l, o, X, u, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, v, ai int32
	var n, aj, ak, al, p, am int32
	var q, r, h, w int64
	var O, x, P float64
	Q = m.G0
	c = Q - 16
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(R) < uint32(S) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G0
	p = al - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	m.StepsLeft = b - 1
	am = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = am
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(q) {
		goto g
	}
	if uint64(q) < 18446743528248705024 {
		goto h
	}
	O = base.F64_convert_i32_s(base.I32_wrap_i64(q))
i:
	r = base.I64_reinterpret_f64(O)
	i = base.I32_wrap_i64(int64(uint64(r)>>48)) & 32768
	d = base.I32_wrap_i64(int64(uint64(r) >> 32))
	j = d & 2147483647
	if 2146435072 <= uint32(j) {
		goto j
	}
	if 1089470464 <= uint32(j) {
		goto k
	}
	z = base.I32_wrap_i64(r)
	if 1058013184 <= uint32(j) {
		goto l
	}
	if uint32(j) < 1046478848 {
		e = i
		goto c
	}
	s = d&1048575 | 1048576
	B = int32(uint32(j) >> 20)
	C = 1018 - B
	D = int32(uint32(s) >> (uint(1019-B) % 32))
	E = -1
	e = int32(uint32(s)>>(uint(C)%32))&(D|base.B2i32(s&int32(int64(E<<(uint(C)%32))^int64(E))|z != 0))&1 + (i | D)
c:
	F = e << 16 & -2147483648
	f = e & 32767
	if f != 0 {
		goto m
	}
	K = F
n:
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(K) << 32)
	if base.F64_ne(x, x) != 0 {
		goto o
	}
	P = x
p:
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	T = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	t = T - 1
	U = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	L = *(*int32)(unsafe.Add(a, uint32(U)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(N) <= uint32(t) {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(L)))
	k = V + t<<3
	W = m.G0
	g = W - 16
	m.G0 = g
	h = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(h) < 18446743571198377984 {
		goto b
	}
	l = base.I32_wrap_i64(h)
	o = l & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if X != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+32))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if Y == 0 {
		goto b
	}
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(Z)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if aa == 1 {
		goto q
	}
r:
	af = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, af, l, ah)
	a = m.M
	b = m.StepsLeft
b:
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = w
	if uint64(w) < 18446743571198377984 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if v == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(h) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	m.StepsLeft = b - 1
	Fn1422(m, v, v, g+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g + 16
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
h:
	O = base.F64_reinterpret_i64(q)
	goto i
j:
	if r&4503599627370495 == 0 {
		goto u
	}
	y = int32(uint32(d)>>10)&511 | 512
v:
	e = i | y | 31744
	goto c
u:
	y = 0
	goto v
k:
	e = i | 31744
	goto c
l:
	A = int32(uint32(d) >> 10)
	e = (A|base.B2i32(d&511|z != 0))&int32(uint32(d)>>9)&1 + (A&2097151 - 1032192 | i)
	goto c
m:
	G = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(f)))%32)) | int64(F))
	if uint32(f) <= 1023 {
		goto w
	}
	I = f
	J = G
x:
	K = J + I<<10
	goto n
w:
	H = base.I32_clz(f) - 21
	I = f << (uint(H) % 32)
	J = G - H<<20
	goto x
o:
	P = math.Float64frombits(uint64(0x7ff8000000000000))
	goto p
q:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ac != ae {
		goto b
	}
	goto r
d:
	if uint64(h) < 18446743571198377984 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if k == ak {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1413(m, n, g+12)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	ai = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if ai != 0 {
		goto a
	}
	goto t
y:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
	goto a
}
func Fn4468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, k, w, p, q, x, f, y, d, g, i, z int32
	var l, A, B, C, D, E, F, G, H, I, J, n, K, h, L, N int32
	var O, j, P int32
	var r, Q, e, o int64
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(t) < uint32(u) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G0
	j = O - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.StepsLeft = b - 1
	P = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = P
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if r&-4294967296 != -498216206336 {
		goto f
	}
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)+24))))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q | -498216206336
	v = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	k = v - 1
	w = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	p = *(*int32)(unsafe.Add(a, uint32(w)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(q) <= uint32(k) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	f = x + k<<3
	y = m.G0
	d = y - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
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
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, H, g, J)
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
		goto i
	}
j:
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
g:
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+68))
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if E != G {
		goto b
	}
	goto h
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if L != 1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == N {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if K != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4734(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, k, l, n, f, o, p, q, g, r, s, c, t, u, v int32
	var h, w, i, x, y, z, j int32
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == k {
		goto a
	}
	f = e
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = 56
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	c = g
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == c {
		goto d
	}
	h = c
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(h+w))) = uint8(i)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + i
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z + j
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = s
	goto c
a:
	m.StepsLeft = b - 1
	l = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = n
	goto b
h:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	goto f
d:
	m.StepsLeft = b - 1
	u = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = v
	goto e
}
func Fn4738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, n, g, o, p, q, h, r, s, c, t, u, v int32
	var i, w, x, y, z, A, j, d int32
	e = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == k {
		goto a
	}
	g = f
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = 101
	*(*uint8)(unsafe.Add(a, uint32(g+o))) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	c = h
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == c {
		goto d
	}
	i = c
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(i+w))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A + j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d + j
	m.StepsLeft = b - 1
	Fn4706(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l1), 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
g:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = s
	goto c
a:
	m.StepsLeft = b - 1
	l = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = n
	goto b
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(z)
	goto f
d:
	m.StepsLeft = b - 1
	u = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = v
	goto e
}
func Fn4740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, j, k, y, z, A, l, B, C, D, n, E, F int32
	var d, G, H, I, o, J, K, L, N, O, p, e, q, P, Q, R int32
	var S, r, T, U, V, f, g, W, X, Y, s, Z, t, aa, h, i int32
	var ab, ac, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	w = Fn4767(m, l0, l2, l3, l4, c+12)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, l5, Q)
	a = m.M
	b = m.StepsLeft
	if l1 != l2 {
		goto d
	}
	h = l5
e:
	i = int32(uint32(l4) >> 8)
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	u = int32(uint32(ac)>>6) & 31
	if uint32(i) < uint32(u) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn11169(m, l0, h, (i-u)<<3, 0, 1, 7)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if l1 == l2 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, l5, x, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	j = l0 + 16
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == y {
		goto h
	}
	l = k
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = 101
	*(*uint8)(unsafe.Add(a, uint32(l+B))) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	d = n
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G == d {
		goto k
	}
	o = d
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(o+J))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L + 1
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = O + p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e + p
	m.StepsLeft = b - 1
	Fn4706(m, l0, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), 5)
	a = m.M
	b = m.StepsLeft
	q = e
n:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4768(m, l0, l2, q, l4, P)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	m.StepsLeft = b - 1
	Fn11169(m, l0, l5, l1, 6, 0, 56)
	a = m.M
	b = m.StepsLeft
	q = l5
	goto n
o:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = F
	goto j
h:
	m.StepsLeft = b - 1
	z = Fn1773(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = A
	goto i
p:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(N)
	goto m
k:
	m.StepsLeft = b - 1
	H = Fn1773(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = I
	goto l
d:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	r = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if r == l2 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if U&64 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4764(m, l0, l5)
	a = m.M
	b = m.StepsLeft
	f = r
	g = V
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, g, W)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	s = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	m.StepsLeft = b - 1
	Z = Fn4764(m, l0, g)
	a = m.M
	b = m.StepsLeft
	if s != l2 {
		f = s
		g = Z
		goto q
	}
b:
	m.StepsLeft = b - 1
	t = Fn4738(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, t, aa)
	a = m.M
	b = m.StepsLeft
	h = t
	goto e
f:
	m.StepsLeft = b - 1
	Fn11169(m, l0, h, i<<3+16, 0, 1, 4)
	a = m.M
	b = m.StepsLeft
	goto a
	goto a
}
func Fn4744(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, k, f, l, n, o, g, p, q, c, r, s, t int32
	var h, u, v, w, x, y, z int32
	if l1&-4294967296 != -541165879296 {
		m.StepsLeft = b - 1
		z = Fn11177(m, l0, l2, 0, 14)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return z
	}
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == i {
		goto a
	}
	f = e
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 11
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	c = g
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == c {
		goto d
	}
	h = c
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l2
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = q
	goto c
a:
	m.StepsLeft = b - 1
	j = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = k
	goto b
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	goto f
d:
	m.StepsLeft = b - 1
	s = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t
	goto e
}
func Fn4746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, l, n, o, g, p, q, r, h, s, t, c, u, v, w int32
	var i, x, j, y, z, A, k, d int32
	e = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == l {
		goto a
	}
	g = f
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 36
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	c = h
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == c {
		goto d
	}
	i = c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(j)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + j
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A + k
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d + k
	m.StepsLeft = b - 1
	Fn4706(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
g:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = t
	goto c
a:
	m.StepsLeft = b - 1
	n = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o
	goto b
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(z)
	goto f
d:
	m.StepsLeft = b - 1
	v = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = w
	goto e
}
func Fn4756(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, k, f, l, n, o, g, p, q, c, r, s, t int32
	var h, u, v, w, x, y int32
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == i {
		goto a
	}
	f = e
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 75
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	c = g
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == c {
		goto d
	}
	h = c
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = q
	goto c
a:
	m.StepsLeft = b - 1
	j = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = k
	goto b
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	goto f
d:
	m.StepsLeft = b - 1
	s = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t
	goto e
}
func Fn4762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, k, f, l, n, o, g, p, q, c, r, s, t int32
	var h, u, v, w, x, y int32
	var z int64
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == i {
		goto a
	}
	f = e
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 81
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	c = g
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == c {
		goto d
	}
	h = c
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), 0)
	a = m.M
	b = m.StepsLeft
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn4707(m, l0, z, 14)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = q
	goto c
a:
	m.StepsLeft = b - 1
	j = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = k
	goto b
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	goto f
d:
	m.StepsLeft = b - 1
	s = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t
	goto e
}
func Fn4797(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, i, v, w, x, j, y, z, A, k, B, C, e, D, E int32
	var F, l, G, H, I, J, K, n, L, N, O, o, P, Q, p, R int32
	var S, f, T, U, V, q, W, X, Y, r, Z, aa, g, ab, ac, ad int32
	var s, ae, af, ag, t, ah, ai, h, aj, ak, al, u, am, an, ao, ap int32
	d = l2
	b = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == v {
		goto a
	}
	j = i
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = 62
	*(*uint8)(unsafe.Add(a, uint32(j+y))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = A + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	e = k
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D == e {
		goto d
	}
	l = e
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l+G))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I + 1
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = K + 1
	m.StepsLeft = c - 1
	Fn4706(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == L {
		goto g
	}
	o = n
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(o+P))) = uint8(d)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	f = p
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T == f {
		goto j
	}
	q = f
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(q+W))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	g = r
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab == g {
		goto m
	}
	s = g
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(s+ae))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = ag + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	h = t
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == h {
		goto p
	}
	u = h
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(u+am))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 1
r:
	m.StepsLeft = c
	return
s:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = C
	goto c
a:
	m.StepsLeft = c - 1
	w = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if w == 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = x
	goto b
t:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	goto f
d:
	m.StepsLeft = c - 1
	E = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if E == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = F
	goto e
u:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = S
	goto i
g:
	m.StepsLeft = c - 1
	N = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if N == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = O
	goto h
v:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = aa
	goto l
j:
	m.StepsLeft = c - 1
	U = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = V
	goto k
w:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = ai
	goto o
m:
	m.StepsLeft = c - 1
	ac = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = ad
	goto n
x:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ap)
	goto r
p:
	m.StepsLeft = c - 1
	ak = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ak == 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = al
	goto q
}
func Fn4815(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, l, n, o, g, p, q, r, h, s, t, c, u, v, w int32
	var i, x, j, y, z, A, k, d int32
	e = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == l {
		goto a
	}
	g = f
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 66
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	c = h
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == c {
		goto d
	}
	i = c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(j)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + j
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A + k
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_reinterpret_f64(l1), 16)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d + k
	m.StepsLeft = b - 1
	Fn4706(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
g:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = t
	goto c
a:
	m.StepsLeft = b - 1
	n = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o
	goto b
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(z)
	goto f
d:
	m.StepsLeft = b - 1
	v = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = w
	goto e
}
func Fn4829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, j, x, y, z, k, A, B, C, l, D, E, e, F, G int32
	var H, n, I, o, J, K, L, p, N, O, P, q, Q, R, r, S int32
	var T, f, U, V, W, s, X, Y, Z, t, aa, ab, g, ac, ad, ae int32
	var u, af, ag, ah, v, ai, aj, h, ak, al, am, w, an, ao, ap, aq int32
	var i int32
	d = l2
	b = l0 + 16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == x {
		goto a
	}
	k = j
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = 28
	*(*uint8)(unsafe.Add(a, uint32(k+A))) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	e = l
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F == e {
		goto d
	}
	n = e
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n+I))) = uint8(o)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J + o
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L + 1
	m.StepsLeft = c - 1
	Fn4706(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == N {
		goto g
	}
	q = p
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(q+Q))) = uint8(d)
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = r
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U == f {
		goto j
	}
	s = f
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(s+X))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = Z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	g = t
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac == g {
		goto m
	}
	u = g
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(u+af))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = ah + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	h = v
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak == h {
		goto p
	}
	w = h
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(w+an))) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 1
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i + 1
	m.StepsLeft = c - 1
	Fn4706(m, l0, i)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return i
s:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = E
	goto c
a:
	m.StepsLeft = c - 1
	y = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = z
	goto b
t:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(K)
	goto f
d:
	m.StepsLeft = c - 1
	G = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if G == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = H
	goto e
u:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = T
	goto i
g:
	m.StepsLeft = c - 1
	O = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if O == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = P
	goto h
v:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = ab
	goto l
j:
	m.StepsLeft = c - 1
	V = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = W
	goto k
w:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = aj
	goto o
m:
	m.StepsLeft = c - 1
	ad = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ad == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = ae
	goto n
x:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aq)
	goto r
p:
	m.StepsLeft = c - 1
	al = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if al == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = am
	goto q
}
func Fn4838(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, l, n, o, g, p, q, r, h, s, t, c, u, v, w int32
	var i, x, j, y, z, A, k, d int32
	e = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == l {
		goto a
	}
	g = f
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 69
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	c = h
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == c {
		goto d
	}
	i = c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(j)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + j
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A + k
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l1), 8)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d + k
	m.StepsLeft = b - 1
	Fn4706(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
g:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = t
	goto c
a:
	m.StepsLeft = b - 1
	n = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o
	goto b
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(z)
	goto f
d:
	m.StepsLeft = b - 1
	v = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = w
	goto e
}
func Fn4853(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, V, e, W, i, X, Y, w, x, y, j, z, o, A, k, Z int32
	var B, l, C, p, aa, ab, ac, ad, D, E, F, g, n, G, ae, af int32
	var ag, H, I, J, ah, q, ai, f, c, K, L, aj, ak, al, N, am int32
	var an, ao, O, ap, aq, r, ar, as, at, P, au, av, aw, ax, ay, d int32
	var s, Q, az, aA, aB, R, aC, aD, aE, S, aF, aG, t, aH, aI, aJ int32
	var T, aK, aL, aM, aN, aO int32
	var aP, u, v, U int64
	h = 4
	V = m.G0
	e = V - 32
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	w = *(*int32)(unsafe.Add(a, uint32(Y)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if x == 3 {
		goto e
	}
	if w != 25455664 {
		goto c
	}
	y = i + 16
	j = 0
f:
	u = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if u&4294967294 == 0 {
		g = h
		n = j
		goto b
	}
	if j != 0 {
		goto g
	}
	z = -3
h:
	o = z + h
	A = base.I32_wrap_i64(u) >> 1
	if uint32(o) < uint32(A) {
		p = o
		U = u
		goto d
	}
	D = o
	E = A
	F = j
i:
	g = D - E + 3
	n = F
b:
	switch x - 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if L == aj {
		goto m
	}
	N = L
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = 11
	*(*uint8)(unsafe.Add(a, uint32(N+am))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	r = O
o:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ar == r {
		goto p
	}
	P = r
q:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(P+au))) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw + 1
r:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ay + 1
	m.StepsLeft = b - 1
	Fn4706(m, c, f)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = d + 16
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Q == az {
		goto s
	}
	R = Q
t:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = 62
	*(*uint8)(unsafe.Add(a, uint32(R+aC))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = aE + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	t = S
u:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aH == t {
		goto v
	}
	T = t
w:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(T+aK))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM + 1
x:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aO + 1
	m.StepsLeft = b - 1
	Fn4706(m, d, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4709(m, s, 10)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return f
a:
	m.G0 = e + 32
	goto l
d:
	if U&4294967288 == 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	ad = Fn4829(m, ac, l1, p)
	a = m.M
	b = m.StepsLeft
	f = ad
	goto a
c:
	k = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = *(*int32)(unsafe.Add(a, uint32(Z)))
	if B == k {
		g = h
		n = k
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(B+24)))
	if v&4294967294 == 0 {
		g = h
		n = k
		goto b
	}
	l = 1
	C = base.I32_wrap_i64(v) >> (uint(l) % 32)
	if uint32(C) <= uint32(l) {
		D = l
		E = C
		F = k
		goto i
	}
	p = l
	U = v
	goto d
e:
	if w != 25455664 {
		goto c
	}
	aP = *(*int64)(unsafe.Add(a, uint32(i+24)))
	y = i + 16
	j = base.B2i32(aP&4294967294 != 0)
	goto f
g:
	z = -2
	goto h
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	ab = Fn4759(m, aa, l1, p<<3+40)
	a = m.M
	b = m.StepsLeft
	f = ab
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto z
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	m.StepsLeft = b - 1
	ai = Fn4830(m, I, g&255, H-q, e+16)
	a = m.M
	b = m.StepsLeft
	f = ai
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	m.StepsLeft = b - 1
	ag = Fn4830(m, af, g&255, ae, e+8)
	a = m.M
	b = m.StepsLeft
	f = ag
	goto a
z:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	m.StepsLeft = b - 1
	ah = Fn4830(m, I, g&255, H, e+12)
	a = m.M
	b = m.StepsLeft
	f = ah
	goto a
A:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = aq
	goto o
m:
	m.StepsLeft = b - 1
	ak = Fn11088(m, K, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = al
	goto n
B:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ax)
	goto r
p:
	m.StepsLeft = b - 1
	as = Fn11088(m, K, 1, 64)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = at
	goto q
C:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = aG
	goto u
s:
	m.StepsLeft = b - 1
	aA = Fn1773(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = aB
	goto t
D:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aN)
	goto x
v:
	m.StepsLeft = b - 1
	aI = Fn1773(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = aJ
	goto w
}
func Fn4904(m *base.Module, l0 int32, l1 int32, l2 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, e, c, l, H, n, f, o, I, h, p, J, q, r, s, K int32
	var i, t, L, u, v, N, O, P, Q, R, d, w, S, x, g, y int32
	var T, j, z, U, A, B, C, V, k, D, W, E, F, X, Y, Z int32
	var aa, ab int32
	G = m.G0
	e = G - 16
	m.G0 = e
	switch l0 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 17:
		goto e
	case 13, 16:
		goto f
	case 14:
		goto g
	case 15:
		goto h
	default:
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l1))) = l2
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599835
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l1))) = l2
	if uint64(l2) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l2)&-1048576)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	w = e + 12
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if S != 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+256))
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != 0 {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if C != 0 {
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if X != 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(aa) < uint32(ab) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 19)
	a = m.M
	b = m.StepsLeft
b:
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = l2
	if uint64(l2) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l2)&-1048576)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	l = e + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if H != 1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+256))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if s != 0 {
		goto p
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if N != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(Q) < uint32(R) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 19)
	a = m.M
	b = m.StepsLeft
c:
	goto a
t:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = I
	p = o << 2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(n-J) <= 1048575 {
		goto c
	}
	q = 4
	r = p - q
	if r != 0 {
		h = h + q
		p = r
		goto u
	}
	goto o
p:
	K = *(*int32)(unsafe.Add(a, uint32(f)+80))
	i = K
	t = s << 2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(n-L) <= 1048575 {
		goto c
	}
	u = 4
	v = t - u
	if v != 0 {
		i = i + u
		t = v
		goto v
	}
	goto q
r:
	m.StepsLeft = b - 1
	O = Fn1535(m, c, c+28)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto t
	}
	goto s
w:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = T
	z = y << 2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(x-U) <= 1048575 {
		goto b
	}
	A = 4
	B = z - A
	if B != 0 {
		j = j + A
		z = B
		goto x
	}
	goto j
k:
	V = *(*int32)(unsafe.Add(a, uint32(g)+80))
	k = V
	D = C << 2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(x-W) <= 1048575 {
		goto b
	}
	E = 4
	F = D - E
	if F != 0 {
		k = k + E
		D = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Y = Fn1535(m, d, d+28)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto w
	}
	goto d
	goto d
}
func Fn4926(m *base.Module, l0 int32, l1 int32) {
	var Y uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, v, Z, w, x, g, aa, y, z, A, B, i, j, k int32
	var l, n, ab, o, h, ac, p, q, ad, r, C, ae, af, ag, ah, D int32
	var ai, E, F, aj, s, G, ak, d, H, I, J, K, L, al, N, am int32
	var an, ao, ap, O, P, aq, ar, Q, as, at, R, au, av, aw, ax, t int32
	var ay, az, S, aA, aB, T, U, aC, aD, V, aE, aF, W, aG, aH, aI int32
	var aJ, u, aK, aL, X, aM int32
	_, _, _, _, _, _ = ac, ao, ay, aA, aK, aM
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	v = f & 128
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = f & 15
	if w == e {
		j = e
		k = e
		goto a
	}
	x = m.G1
	g = x + 52
	aa = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aa != y&1073741823 {
		p = 63
		goto b
	}
	if f&3 != 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z - 1
	q = 0
d:
	if q == 0 {
		goto e
	}
	ap = m.G1
	O = 40
	*(*int32)(unsafe.Add(a, uint32(ap+O))) = q
	P = 8530192
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq+O)))
	m.StepsLeft = b - 1
	Q = Fn927(m, ar)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, _consts[50]))
	if as < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	at = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	R = at
g:
	au = *(*int32)(unsafe.Add(a, _consts[51]))
	av = *(*int32)(unsafe.Add(a, _consts[52]))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if aw == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ax = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	t = 25925896
	m.StepsLeft = b - 1
	ay = Fn985(m, P, ax, 1, t)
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
h:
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
	*(*int32)(unsafe.Add(a, _consts[52])) = av
	*(*int32)(unsafe.Add(a, _consts[51])) = au
	if base.B2i32(R == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aB = m.G1
	T = 40
	*(*int32)(unsafe.Add(a, uint32(aB+T))) = N
	U = 8530256
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC+T)))
	m.StepsLeft = b - 1
	V = Fn927(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, _consts[50]))
	if aE < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aF = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	W = aF
m:
	aG = *(*int32)(unsafe.Add(a, _consts[51]))
	aH = *(*int32)(unsafe.Add(a, _consts[52]))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if aI == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aJ = Fn1018(m, U)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	aK = Fn985(m, U, aJ, 1, u)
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
n:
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
	*(*int32)(unsafe.Add(a, _consts[52])) = aH
	*(*int32)(unsafe.Add(a, _consts[51])) = aG
	if base.B2i32(W == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = p
	goto d
a:
	l = c + 4
q:
	Y++
	if Y&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(n), base.Ui32(j)))
	if n != ab {
		goto q
	}
	o = 0
	if base.B2i32(w == o)|base.B2i32(v == o) == o {
		goto r
	}
s:
	h = 0
	if base.B2i32(Z == h)&base.B2i32(h <= n) != 0 {
		p = h
		goto b
	}
	ac = base.AtomicNotify(m, l, int32(0), int32(1))
	p = h
	goto b
c:
	if v != 0 {
		goto t
	}
u:
	A = y << 1 & (f << 29) >> 31 & 2147483647
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	if i == x+124 {
		j = A
		k = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i-4))) = B
	j = A
	k = g
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = c + 16
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 0
	goto s
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	E = l0 + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F != 0 {
		goto x
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	N = Fn1044(m, al)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
v:
	r = 0
	C = e
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+r)))
	ag = *(*int32)(unsafe.Add(a, _consts[61]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+324))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	D = C + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(D) < uint32(ai) {
		r = r + 4
		C = D
		goto z
	}
	goto w
x:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	s = aj
	G = F << 2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	d = Fn4915(m, ak)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto B
	}
C:
	K = 4
	L = G - K
	if L != 0 {
		s = s + K
		G = L
		goto A
	}
	goto y
B:
	m.StepsLeft = b - 1
	Fn2610(m, d)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if H != 0 {
		goto D
	}
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	if I != 0 {
		goto F
	}
G:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if J != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn2133(m, H)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	m.StepsLeft = b - 1
	Fn2133(m, I)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn2133(m, J)
	a = m.M
	b = m.StepsLeft
	goto I
f:
	R = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	W = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn4958(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	_, _ = q, t
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	d = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32))(m, d, l1, l0+108, 8537855)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if i == f {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+204))
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+48))
		m.StepsLeft = b - 1
		m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, d, l1, l0+204, 8537855)
		a = m.M
		b = m.StepsLeft
		n = *(*int32)(unsafe.Add(a, uint32(l0)+204))
		if j != n {
			*(*int32)(unsafe.Add(a, _consts[12])) = 8591038
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l1)))
			p = *(*int32)(unsafe.Add(a, uint32(o)+12))
			m.StepsLeft = b - 1
			q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+224, 8538593)
			a = m.M
			b = m.StepsLeft
			r = *(*int32)(unsafe.Add(a, uint32(l1)))
			s = *(*int32)(unsafe.Add(a, uint32(r)+16))
			m.StepsLeft = b - 1
			t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+240, 8537789)
			a = m.M
			b = m.StepsLeft
			m.G0 = c + 16
			m.StepsLeft = b
			return
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[12])) = 8591038
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn4960(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, f, l, n, o, p, c, g, q, e, h, i, r, s, t int32
	var u, v, j int32
	k = m.G0
	d = k - 272
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if uint32(n) <= uint32(l) {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	m.StepsLeft = b - 1
	c = Fn4957(m, d, p, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4946(m, c)
	a = m.M
	b = m.StepsLeft
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+244))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	h = 4
	if base.B2i32(uint32(e-76) < uint32(h))|base.B2i32(uint32(e-201) < uint32(h)) == g {
		goto b
	}
	i = g
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25432296
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+268)))
	if 3 <= uint32(r) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	j = i
e:
	m.G0 = d + 272
	m.StepsLeft = b
	return j
d:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = base.B2i32(v&3 == 1)
	goto e
b:
	i = base.B2i32(uint32((e+125)&255) < 5)
	goto c
}
func Fn5012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, f, k, e, l, g, n, o, p, h, q, r, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(e == 25515568)|base.B2i32(e == 25515592) != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if l&48 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if q == 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	r = Fn5977(m, l1, 8393903, 33, 0)
	a = m.M
	b = m.StepsLeft
	i = r
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(c))) = 8471581
	m.StepsLeft = b - 1
	Fn11038(m, l1, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto d
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+132))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, c, v, d, f, w, k, x, l, g, y, z, n, o, A int32
	var B, p, C, q, r, D, E, h, F, G, e, H, I, J, s, K int32
	var L, N, O, i, P, t, Q int32
	var R int64
	u = m.G0
	j = 16
	c = u - j
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(v+j)))
	if d == 0 {
		goto a
	}
	f = d & -1048576
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != 0 {
		goto a
	}
	k = f - -64
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(d)>>6)&16380-256)))))
	l = int32(uint32(d) >> 3)
	if int32(uint32(x)>>(uint(l)%32))&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if y != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C == 1 {
		goto a
	}
	q = 1
	r = l&131071 + q
	D = 0
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(r)>>3)&32764-256)))))
	if int32(uint32(E)>>(uint(r)%32))&q == D {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(e)+792))
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(J+16)))
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(R)
	s = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + s
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	m.StepsLeft = b - 1
	L = Fn6845(m, l1, c+s, l3)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h
	if h != 0 {
		goto c
	}
	t = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = t
	if i != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return L
b:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = 7
	o = d & n
	if o == n {
		goto g
	}
	p = o
h:
	m.StepsLeft = b - 1
	Fn3508(m, z, d&-8, p)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[11])))
	p = B
	goto h
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = P
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+792))
	*(*int32)(unsafe.Add(a, uint32(i)+792)) = Q - 1
	goto f
}
func Fn5080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, f, g, h, i, j, k, l, n, o, p, q int32
	var r, e, s int64
	_, _, _ = h, k, q
	d = m.G0
	b = d + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = c - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	c = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = c - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	r = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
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
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		s = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == s {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn5104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, j, b, o, d, e, f, k, p, q, r, s, t, u, l, g int32
	var h, i int32
	n = m.G0
	j = 16
	b = n - j
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(o+j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
c:
	g = 1
	h = f
	i = e
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	m.G0 = b + 16
	m.StepsLeft = c
	return g
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 25358736 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if r&48 == 0 {
		goto e
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	g = l
	h = f
	i = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto c
e:
	m.StepsLeft = c - 1
	s = Fn5065(m, l1, b+12, l3)
	a = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = s
	h = u
	i = t
	goto a
}
func Fn5118(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, A, k, B, l, f, C, D, n, o, E, F, p, G, q int32
	var r, H, I, g, J, d, K, s, h, t, u, v, i, L, N, w int32
	var O, P, x, Q, R, S, T, y, j, U, V, W, z int32
	_ = U
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == 0 {
		goto a
	}
	e = c & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A != 0 {
		goto a
	}
	k = e - -64
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(c)>>6)&16380-256)))))
	l = int32(uint32(c) >> 3)
	if int32(uint32(B)>>(uint(l)%32))&1 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+32))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	if C != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G == 1 {
		goto a
	}
	q = 1
	r = l&131071 + q
	H = 0
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(r)>>3)&32764-256)))))
	if int32(uint32(I)>>(uint(r)%32))&q == H {
		goto a
	}
	g = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g)
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if s != 0 {
		goto d
	}
	v = g
e:
	i = c & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c&-8-8)))
	w = N & -4
g:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P != 1 {
		goto h
	}
	y = v
i:
	if y == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto b
	}
	U = 8
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	W = V - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(W))
b:
	m.G0 = d + 16
a:
	m.StepsLeft = b
	return c
c:
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = 7
	o = c & n
	if o == n {
		goto j
	}
	p = o
k:
	m.StepsLeft = b - 1
	Fn3508(m, D, c&-8, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return c
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[11])))
	p = F
	goto k
d:
	h = *(*int32)(unsafe.Add(a, uint32(s)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	if h != 0 {
		goto l
	}
m:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(u)
	v = u
	goto e
l:
	t = 0
	m.StepsLeft = b - 1
	Fn1154(m, h, 8495374, t, d+8, 31, t)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	z = 0
	m.StepsLeft = b - 1
	Fn10874(m, z, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = i + 32
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+3444))
	if Q == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+3440))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn3524(m, S, c)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	y = T
	goto i
}
func Fn5133(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, r, b, s, d, e, k, l, n, f, o, p, h, t, u, i int32
	var j int32
	var q int64
	g = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25437588
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	m.StepsLeft = c - 1
	s = Fn10906(m, b+12, l0, l1)
	a = m.M
	c = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s == g {
		i = d
		j = g
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = k - d
	if uint32(e-l) <= 1 {
		goto b
	}
	p = k
c:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(h)
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 1
	i = h
	j = t
a:
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return j
b:
	n = e + 32
	m.StepsLeft = c - 1
	f = Fn1061(m, n)
	a = m.M
	c = m.StepsLeft
	if f == 0 {
		i = d
		j = g
		goto a
	}
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
	o = f + l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = o
	goto c
d:
	base.MemoryCopy(m, f, d, e)
	goto e
}
func Fn5153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, i, p, f, q, j, r, s, t, u, k, v, g, l int32
	var h, e int32
	var n int64
	o = m.G0
	c = o - 16
	m.G0 = c
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	if n&-4294967296 != -498216206336 {
		goto b
	}
	d = base.I32_wrap_i64(n)
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.B2i32(f == 25515568)|base.B2i32(f == 25515592) != 0 {
		e = d
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if q&48 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if v != 0 {
		e = d
		goto a
	}
b:
	g = 0
	if l2 < g {
		goto d
	}
	l = l2 ^ -1
e:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, l, l1, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn11038(m, l0, 12, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	e = g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+132))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, j, d)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = u
	goto a
d:
	l = 1
	goto e
}
func Fn5163(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, x, b, f, y, k, z, g, A, d, h, B, C, D, E, F int32
	var l, e, n, G, H, o, p, q, I, r, J, K, L, s, t, u int32
	var v, N, O, i int32
	var w int64
	j = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	if w&-38654705664 != -532575944704 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(w)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	g = b + 20
	A = m.G0
	d = A - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if h == k {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	D = *(*int32)(unsafe.Add(a, uint32(C+56)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if h != E {
		goto a
	}
	m.StepsLeft = c - 1
	F = Fn5435(m, l0, g)
	a = m.M
	c = m.StepsLeft
	v = F
d:
	m.G0 = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	i = v
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return i
c:
	m.StepsLeft = c - 1
	f = Fn6416(m, l0, -1, l1, 25355324)
	a = m.M
	c = m.StepsLeft
	if f == 0 {
		i = j
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	m.StepsLeft = c - 1
	Fn11038(m, l0, 83, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, f)
	a = m.M
	c = m.StepsLeft
	i = j
	goto b
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l == 45 {
		goto f
	}
	e = l
g:
	if base.B2i32(28 <= uint32(e))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(e)%32))&1 == 0) != 0 {
		goto e
	}
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[62])))
	m.StepsLeft = c - 1
	o = Fn5881(m, l0, 25377512, G, h, H, n)
	a = m.M
	c = m.StepsLeft
	p = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	if o != 0 {
		goto h
	}
	s = n
	t = q
	u = p
i:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	v = s
	goto d
f:
	e = 2
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 0
	m.StepsLeft = c - 1
	J = Fn1633(m, l0, e, base.B2i32(I != r), d+12, r)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = J
	t = L
	u = K
	goto i
}
func Fn5268(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, p, b, q, g, h, i, j, k, l, r, d, s, n, t, o int32
	var u, v, w, e int32
	var x int64
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if q == f {
		e = f
	} else {
		g = l1 + 24
		h = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
		i = 1
		j = *(*int32)(unsafe.Add(a, uint32(h)+8))
		if uint32(j) <= uint32(i) {
			k = i
		} else {
			k = j
		}
		l = k<<3 + 16
		m.StepsLeft = c - 1
		r = Fn3700(m, b+12, l0, l)
		a = m.M
		c = m.StepsLeft
		if r != 0 {
			x = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
			*(*int64)(unsafe.Add(a, uint32(l0+24))) = x
			d = l
		} else {
			d = f
		}
		s = *(*int32)(unsafe.Add(a, uint32(g)))
		n = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
		if n == 0 {
			e = d
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			o = int32(uint32(int32(uint32(t)>>5)+31)>>3) & 33554428
			m.StepsLeft = c - 1
			u = Fn3700(m, b+8, l0, o)
			a = m.M
			c = m.StepsLeft
			if u == 0 {
				e = d
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(l0+24)))
				w = *(*int32)(unsafe.Add(a, uint32(b)+8))
				*(*int32)(unsafe.Add(a, uint32(v))) = w
				e = o + d
			}
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return e
}
func Fn5295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, k, e, l, y, z, f, n, A, B, C, D, o, E, c, F int32
	var p, q, G, H, r, g, s, I, t, J, K, L, N, d, u, v int32
	var h int32
	var i, w, j int64
	x = m.G0
	k = 16
	e = x - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + k
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	l = base.I32_wrap_i64(i)
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	n = 0
	if base.B2i32(base.B2i32(f == 25454080)|base.B2i32(f == 25454032) == n)&base.B2i32(f != 25454056) == n {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if C&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn5044(m, l0, 2963, 2973, e+4)
	a = m.M
	b = m.StepsLeft
	h = D
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
c:
	o = e + 4
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	p = F - 16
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
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	h = 0
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn5292(m, l0, e+4)
	a = m.M
	b = m.StepsLeft
	h = A
	goto d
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
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto h
	}
	goto g
i:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	j = *(*int64)(unsafe.Add(a, uint32(I-8)))
	if 18446743528248705024 <= uint64(j) {
		goto k
	}
	t = 0
l:
	switch t {
	case 0, 2:
		d = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto j
o:
	d = 8477382
	goto a
p:
	d = 8534366
	goto a
q:
	J = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto a
r:
	d = 8411591
	goto a
t:
	d = 8479425
	goto a
s:
	d = 8493787
	goto a
m:
	d = 8480040
	goto a
n:
	d = 8529440
	goto a
k:
	t = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto l
}
func Fn5320(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, s, c, t, u, h, v, w, x, y, b, i, z, A, j int32
	var B, C, D, E, F, G, H, I, J, d, k, l, n, e, K, o int32
	var p, L, N int32
	var q, r int64
	f = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if f != 0 {
		goto c
	}
	c = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t-16))))
	if u&8 != 0 {
		b = c
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if q&-4294967296 == -515396075520 {
		b = c
		goto a
	}
	h = base.I32_wrap_i64(q)
	if h == 0 {
		b = c
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if base.B2i32(r&8 == 0) == 0 {
		goto d
	}
	if r&16 == 0 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if v != 0 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if w != 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if x != 0 {
		b = 1
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	b = base.B2i32(y != 0)
a:
	i = b
e:
	if i != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z-16))))
	if A&8 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 25489056 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j+16)))
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	H = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(d) < 25493792)|base.B2i32(25494656 <= uint32(d)) != 0 {
		goto g
	}
	k = 25494368
	if uint32(d) < uint32(k) {
		goto h
	}
	l = k
i:
	if uint32(d) < 25494080 {
		goto j
	}
	n = l
k:
	e = base.I32_div_s(d-n, int32(24))
	if base.B2i32(14 < uint32(e))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(e)%32))&1 == 0) != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[63])))
	o = K
m:
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(p)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(p)
	N = base.I32_div_u_s(G-H, o)
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	return
c:
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(g)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(g)
	return
d:
	i = 1
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
l:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = 1
	goto m
h:
	l = 25494080
	goto i
j:
	n = 25493792
	goto k
}
func Fn5427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, c, n, l, d, o, f, p, q, r, g, s, t, u int32
	var v, h, w, x, i, y int32
	var z, A int64
	_, _ = r, u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l1) < uint32(e) {
		if uint32(e) <= uint32(l2) {
			x = m.G0
			i = x - 16
			m.G0 = i
			*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
			*(*int32)(unsafe.Add(a, uint32(i))) = l2
			m.StepsLeft = b - 1
			y = Fn10873(m, 8584077, i)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, _consts[12])) = y
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)))
			k = 4
			c = j + l1<<(uint(k)%32)
			n = *(*int32)(unsafe.Add(a, uint32(c)))
			l = 0
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			d = j + l2<<(uint(k)%32)
			o = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = l
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			z = *(*int64)(unsafe.Add(a, uint32(c)+8))
			if f != 0 {
				p = *(*int32)(unsafe.Add(a, uint32(f)))
				q = *(*int32)(unsafe.Add(a, uint32(p)))
				m.StepsLeft = b - 1
				r = m.T0[q].(func(*base.Module, int32) int32)(m, f)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			A = *(*int64)(unsafe.Add(a, uint32(d)+8))
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
			g = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = n
			if g != 0 {
				s = *(*int32)(unsafe.Add(a, uint32(g)))
				t = *(*int32)(unsafe.Add(a, uint32(s)))
				m.StepsLeft = b - 1
				u = m.T0[t].(func(*base.Module, int32) int32)(m, g)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
			m.StepsLeft = b
			return
		}
	} else {
		v = m.G0
		h = v - 16
		m.G0 = h
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(h))) = l1
		m.StepsLeft = b - 1
		w = Fn10873(m, 8584077, h)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[12])) = w
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn5434(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c := m.M
	var a, b, f, h, g, i, e int32
	switch l1 - 2 {
	case 0:
		a = 876
		b = 0
		goto a
	default:
	case 3:
		goto b
	case 7:
		goto c
	case 11:
		goto d
	case 15:
		goto e
	case 19:
		goto f
	case 23:
		goto g
	}
	*(*int32)(unsafe.Add(c, _consts[12])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = *(*int32)(unsafe.Add(c, uint32(l0)+88))
	h = *(*int32)(unsafe.Add(c, uint32(f)+72))
	g = *(*int32)(unsafe.Add(c, uint32(h+56)))
	i = *(*int32)(unsafe.Add(c, uint32(g)+12))
	m.StepsLeft = d - 1
	e = Fn5881(m, l0, 25377512, f, i, b, 0)
	c = m.M
	d = m.StepsLeft
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = d
	return e
g:
	a = 900
	b = 16
	goto a
f:
	a = 896
	b = 12
	goto a
e:
	a = 892
	b = 8
	goto a
d:
	a = 888
	b = 6
	goto a
c:
	a = 884
	b = 4
	goto a
b:
	a = 880
	b = 2
	goto a
h:
	*(*int32)(unsafe.Add(c, uint32(g+a))) = e
	goto i
}
func Fn5483(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, l, c, d, E, F, G, H, n, e, o, p, q, I, f, h int32
	var J, r, s, t, u, i, v, j, w, x, g, y, K, z, A, k int32
	var L, B, C int32
	D = m.G0
	l = 32
	c = D - l
	m.G0 = c
	if uint32((l1-l)&65535) <= 94 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 254 < uint32((l1-1)&65535) {
		B = n
		goto a
	}
	e = n
b:
	o = 25455824
	p = 19
	q = l1 & 255
	I = int32(*(*uint8)(unsafe.Add(b, _consts[64])))
	if base.B2i32(q == I)|0 == 0 {
		goto e
	}
	v = o
	j = p
f:
	if j == 0 {
		goto g
	}
	w = v
	x = j
h:
	g = w
	y = x
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if l1&255 == K {
		goto j
	}
	z = 1
	A = y - z
	if A != 0 {
		g = g + z
		y = A
		goto i
	}
g:
	k = 0
k:
	if k == 0 {
		B = e
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(b, uint32(k)+1)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = L
	m.StepsLeft = a - 1
	Fn5445(m, e, 8534728, c+16)
	b = m.M
	a = m.StepsLeft
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if uint32(l1) < 256 {
		goto l
	}
	C = 8541750
m:
	m.StepsLeft = a - 1
	Fn5445(m, B, C, c)
	b = m.M
	a = m.StepsLeft
	goto c
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l1 == 92 {
		e = d
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	F = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	if l1 == F&65535 {
		e = d
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)))
	H = *(*int32)(unsafe.Add(b, uint32(G)+12))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, d, base.I32_extend8_s(l1))
	b = m.M
	a = m.StepsLeft
	goto c
e:
	f = o
	h = p
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)))
	r = J ^ q*16843009
	s = -2139062144
	if (16843008-r|r)&s != s {
		w = f
		x = h
		goto h
	}
	t = 4
	u = f + t
	i = h - t
	if 3 < uint32(i) {
		f = u
		h = i
		goto n
	}
	v = u
	j = i
	goto f
j:
	k = g
	goto k
l:
	C = 8541764
	goto m
}
func Fn5614(m *base.Module, l0 int32) {
	var af uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, E, F, ak, al, o, c, h, G, am, H, I, i int32
	var an, J, K, L, N, p, q, r, s, t, ao, u, j, ap, v, w int32
	var x, O, P, d, aq, Q, y, z, k, ar, e, A, as, l, f, R int32
	var B, at, au, S, g, n, T, av, U, aw, ax, ay, V, W, az, aA int32
	var X, aB, aC, Y, aD, aE, aF, aG, C, aH, aI, Z, aJ, aK, aa, ab int32
	var aL, aM, ac, aN, aO, ad, aP, aQ, aR, aS, D, aT, aU, ae, aV int32
	_, _, _, _, _, _ = ah, ap, aH, aJ, aT, aV
	ag = 0
	ah = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(l0)+1260)), base.Ui32(int32(8))))
	ai = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1276)), uint32(ai))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[65]))))
	m.StepsLeft = b - 1
	E = Fn1044(m, aj)
	a = m.M
	b = m.StepsLeft
	if E == ag {
		goto e
	}
	ay = m.G1
	V = 40
	*(*int32)(unsafe.Add(a, uint32(ay+V))) = E
	W = 8530256
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az+V)))
	m.StepsLeft = b - 1
	X = Fn927(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, _consts[50]))
	if aB < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aC = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	Y = aC
g:
	aD = *(*int32)(unsafe.Add(a, _consts[51]))
	aE = *(*int32)(unsafe.Add(a, _consts[52]))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if aF == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aG = Fn1018(m, W)
	a = m.M
	b = m.StepsLeft
	C = 25925896
	m.StepsLeft = b - 1
	aH = Fn985(m, W, aG, 1, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, C)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	aI = Fn1018(m, X)
	a = m.M
	b = m.StepsLeft
	Z = 25925896
	m.StepsLeft = b - 1
	aJ = Fn985(m, X, aI, 1, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[52])) = aE
	*(*int32)(unsafe.Add(a, _consts[51])) = aD
	if base.B2i32(Y == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = m.G1
	aa = 40
	*(*int32)(unsafe.Add(a, uint32(aK+aa))) = w
	ab = 8530192
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL+aa)))
	m.StepsLeft = b - 1
	ac = Fn927(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, _consts[50]))
	if aN < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aO = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ad = aO
m:
	aP = *(*int32)(unsafe.Add(a, _consts[51]))
	aQ = *(*int32)(unsafe.Add(a, _consts[52]))
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if aR == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aS = Fn1018(m, ab)
	a = m.M
	b = m.StepsLeft
	D = 25925896
	m.StepsLeft = b - 1
	aT = Fn985(m, ab, aS, 1, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, D)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	aU = Fn1018(m, ac)
	a = m.M
	b = m.StepsLeft
	ae = 25925896
	m.StepsLeft = b - 1
	aV = Fn985(m, ac, aU, 1, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[52])) = aQ
	*(*int32)(unsafe.Add(a, _consts[51])) = aP
	if base.B2i32(ad == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+1268))
	if base.B2i32(F == 2)|base.B2i32(uint32(F-4) < 4294967293) == 0 {
		goto r
	}
s:
	o = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[65]))))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	G = h & 128
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = h & 15
	if H == o {
		q = o
		r = o
		goto a
	}
	I = m.G1
	i = I + 52
	an = *(*int32)(unsafe.Add(a, uint32(i)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if an != J&1073741823 {
		v = 63
		goto b
	}
	if h&3 != 1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if K == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K - 1
	w = 0
t:
	if w != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = x + 24168
	m.StepsLeft = b - 1
	P = Fn1044(m, O)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto u
	}
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(aw+40))) = P
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+1268)) = 2
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+1264))
	m.StepsLeft = b - 1
	al = Fn11036(m, ak, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto q
	}
	goto s
b:
	w = v
	goto t
a:
	s = c + 4
v:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(t), base.Ui32(q)))
	if t != ao {
		goto v
	}
	u = 0
	if base.B2i32(H == u)|base.B2i32(G == u) == u {
		goto w
	}
x:
	j = 0
	if base.B2i32(am == j)&base.B2i32(j <= t) != 0 {
		v = j
		goto b
	}
	ap = base.AtomicNotify(m, s, int32(0), int32(1))
	v = j
	goto b
d:
	if G != 0 {
		goto y
	}
z:
	L = J << 1 & (h << 29) >> 31 & 2147483647
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	if p == I+124 {
		q = L
		r = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p-4))) = N
	q = L
	r = i
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = c + 16
	goto z
w:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = 0
	goto x
A:
	m.StepsLeft = b
	return
B:
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax+40))) = U
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
u:
	d = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[34]))))
	if d != 0 {
		goto C
	}
	Q = 0
D:
	y = Q << 2
	z = d + y
	k = z + y
	if d == 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(ar) {
		l = d
		f = z
		goto c
	}
	e = d + 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = e + y
	if uint32(k) <= uint32(A) {
		l = e
		f = A
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(as) < 2 {
		e = e + 4
		goto F
	}
	l = e
	f = A
c:
	if f != k {
		goto G
	}
H:
	m.StepsLeft = b - 1
	U = Fn1046(m, O)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto B
	}
	goto A
C:
	Q = int32(1) << (uint(32-aq) % 32)
	goto D
E:
	l = 0
	f = z
	goto c
G:
	R = l
	B = f
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	au = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(at)+28)), uint32(au))
	S = 4
	g = B + S
	n = R + S
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(g) {
		goto K
	}
	T = 4
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(av) < 2 {
		g = g + T
		n = n + T
		goto J
	}
K:
	if g != k {
		R = n
		B = g
		goto I
	}
	goto H
f:
	Y = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	ad = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn5647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, d, h, n, o, i, p, q, b, r, s, t, j, u, v, w int32
	var e, x, y, z, A, B, k, f, C, D, E, g int32
	_, _, _ = v, y, C
	l = m.G0
	d = l - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if 1 < o {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if i == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+56)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	g = 1
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return g
d:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if b != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	k = Fn5648(m, l0, l1, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		g = k
		goto b
	}
	C = 8
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	E = D - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(E))
	g = k
	goto b
e:
	r = 8485822
	s = 0
	t = d + 12
	j = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)+8))))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(u) <= uint32(j) {
		goto g
	}
h:
	v = 4
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)+4))))
	e = w + j*40
	x = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(r))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(s))
	y = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(t))
	z = 851969
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(x))
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)+8))))
	B = A + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b)+8)), uint32(B))
	goto f
g:
	m.StepsLeft = c - 1
	Fn5250(m, b)
	a = m.M
	c = m.StepsLeft
	goto h
}
func Fn5755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, f, c, g, k, l, h, n, o, p, q, i, r, d int32
	var e int64
	_ = r
	j = m.G0
	f = 16
	c = j - f
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + f
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(e == -506806140923))
	if e&-4294967296 != -498216206336 {
		goto a
	}
	g = base.I32_wrap_i64(e)
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.B2i32(uint32(h) < 25493792)|base.B2i32(25494656 <= uint32(h)) == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if p&48 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn5044(m, l0, 3186, 2819, c+4)
	a = m.M
	b = m.StepsLeft
	d = q
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	i = 0
	m.StepsLeft = b - 1
	r = Fn5682(m, l0, l2+8, i)
	a = m.M
	b = m.StepsLeft
	d = i
	goto b
c:
	m.StepsLeft = b - 1
	n = Fn5680(m, l0, c+4)
	a = m.M
	b = m.StepsLeft
	d = n
	goto b
}
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, d, h, e, f, i, j, k, l int32
	var n, o int64
	g = m.G0
	b = g - 32
	m.G0 = b
	if l1 != 0 {
		n = *(*int64)(unsafe.Add(a, uint32(l2)+16))
		*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(n)
		d = l0 + 12
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		e = b + 20
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
		if uint32(l1) <= 2 {
			*(*int32)(unsafe.Add(a, _consts[12])) = 8607433
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			o = *(*int64)(unsafe.Add(a, uint32(l2)+32))
			*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(o)
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
			m.StepsLeft = c - 1
			f = Fn1823(m, l0, b+28, l2+24, b+16)
			a = m.M
			c = m.StepsLeft
			if f != 0 {
				*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(b)+8))
			j = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(i))) = j
			k = *(*int32)(unsafe.Add(a, uint32(b)+20))
			l = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(k))) = l
			m.G0 = b + 32
			m.StepsLeft = c
			return f
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[12])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn5798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, g, k, e, l, n, o, h, p, q, r, i, s, b int32
	var j int64
	if l1 != 0 {
		f = 0
		j = *(*int64)(unsafe.Add(a, uint32(l2)+16))
		if j&-4294967296 != -498216206336 {
			b = f
		} else {
			d = base.I32_wrap_i64(j)
			g = *(*int32)(unsafe.Add(a, uint32(d)))
			k = *(*int32)(unsafe.Add(a, uint32(g)))
			e = *(*int32)(unsafe.Add(a, uint32(k)))
			if base.B2i32(e != 25515568)&base.B2i32(e != 25515592) == 0 {
				l = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
				b = l & 1
			} else {
				if e == 25455664 {
					n = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
					b = n & 1
				} else {
					o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
					if o&48 == 0 {
						h = *(*int32)(unsafe.Add(a, uint32(d)+8))
						p = *(*int32)(unsafe.Add(a, uint32(h)))
						q = *(*int32)(unsafe.Add(a, uint32(p)+136))
						m.StepsLeft = c - 1
						r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, h, d)
						a = m.M
						c = m.StepsLeft
						b = r
					} else {
						i = *(*int32)(unsafe.Add(a, uint32(e)+8))
						if i == 0 {
							b = f
						} else {
							s = *(*int32)(unsafe.Add(a, uint32(i)+32))
							b = base.B2i32(s != 0)
						}
					}
				}
			}
		}
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(b) | -515396075520
		m.StepsLeft = c
		return 1
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, c int64
	var d, g, h, f, i, a int32
	if l1 != 0 {
		e = -515396075520
		d = *(*int32)(unsafe.Add(b, uint32(l2)+16))
		g = *(*int32)(unsafe.Add(b, uint32(d)))
		h = *(*int32)(unsafe.Add(b, uint32(g)))
		f = *(*int32)(unsafe.Add(b, uint32(h)))
		if base.B2i32(f != 25515568)&base.B2i32(f != 25515592) != 0 {
			c = e
		} else {
			i = int32(*(*uint8)(unsafe.Add(b, uint32(d+16))))
			if i&96 != 0 {
				c = e
			} else {
				a = *(*int32)(unsafe.Add(b, uint32(d+24)))
				c = base.I64_extend_i32_u(base.B2i32(a == 2789)|(base.B2i32(a == 2778)|base.B2i32(a == 2779)|base.B2i32(a == 2780)|base.B2i32(a == 2781)|base.B2i32(a == 2782)|base.B2i32(a == 2783)|base.B2i32(a == 2784)|base.B2i32(a == 2785)|base.B2i32(a == 2786)|base.B2i32(a == 2787)|base.B2i32(a == 2788))) | -515396075520
			}
		}
		*(*int64)(unsafe.Add(b, uint32(l2))) = c
		return 1
	}
	*(*int32)(unsafe.Add(b, _consts[12])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, u, g, d, l, v, n, w, x, y, z, A, B, c, h int32
	var C, o, D, p, q, E, F, r, s, G, H, f, e, I, J, i int32
	var j int32
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(25493792 <= uint32(g))&base.B2i32(uint32(g) < 25494656) != 0 {
		j = g
		goto c
	}
	d = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if v&48 != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if w != 25437567 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+672))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if y == A {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if B != 0 {
		f = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if c == 0 {
		f = c
		goto a
	}
	h = c & -1048576
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C != 0 {
		f = c
		goto a
	}
	o = h - -64
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(c)>>6)&16380-256)))))
	p = int32(uint32(c) >> 3)
	if int32(uint32(D)>>(uint(p)%32))&1 != 0 {
		f = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+32))
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if E != 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if F == 1 {
		f = c
		goto a
	}
	r = 1
	s = p&131071 + r
	G = 0
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(s)>>3)&32764-256)))))
	if int32(uint32(H)>>(uint(s)%32))&r == G {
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
		goto j
	}
k:
	if e != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(uint32(j) < 25494368)&base.B2i32(25494080 <= uint32(j))) | -515396075520
	m.StepsLeft = b
	return 1
f:
	e = d
	goto b
g:
	e = d
	goto b
h:
	e = d
	goto b
i:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	e = c
	goto b
j:
	if d != e {
		d = e
		goto e
	}
	goto k
l:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(25493792 <= uint32(i))&base.B2i32(uint32(i) < 25494656) != 0 {
		j = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, g, h, k, d, e int32
	var f, i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[12])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = l2 + 16
	f = *(*int64)(unsafe.Add(b, uint32(g)))
	i = f & -4294967296
	if i == -498216206336 {
		goto c
	}
	if f&-17179869184 == -532575944704 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn6871(m, l0, g)
	b = m.M
	a = m.StepsLeft
	d = k
e:
	if d == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(l2))) = base.I64_extend_i32_u(d) | -498216206336
	e = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	d = base.I32_wrap_i64(f)
	goto e
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8428180
	if i == -532575944704 {
		goto g
	}
	h = 8529440
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	Fn11038(m, l0, 16, c, 1)
	b = m.M
	a = m.StepsLeft
	e = 0
	goto a
g:
	h = 8480040
	goto h
f:
	e = 0
	goto a
}
func Fn5916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, k, e, l, x, y, f, z, A, B, n, C, c, D, o, p int32
	var E, F, q, g, r, G, s, H, I, J, K, d, t, u, h int32
	var i, v, j int64
	w = m.G0
	k = 16
	e = w - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + k
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	l = base.I32_wrap_i64(i)
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	if base.B2i32(f != 25489032)&base.B2i32(f != 25489056) == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if A&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn5044(m, l0, 3423, 3426, e+4)
	a = m.M
	b = m.StepsLeft
	h = B
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
c:
	n = e + 4
	C = m.G0
	c = C - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	o = D - 16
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
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	h = 0
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(f == 25489056)) | -515396075520
	h = 1
	goto d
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
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	p = base.I32_wrap_i64(v)
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	q = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.B2i32(q == 25515568)|base.B2i32(q == 25515592) != 0 {
		goto h
	}
	goto g
i:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	j = *(*int64)(unsafe.Add(a, uint32(G-8)))
	if 18446743528248705024 <= uint64(j) {
		goto k
	}
	s = 0
l:
	switch s {
	case 0, 2:
		d = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto j
o:
	d = 8477382
	goto a
p:
	d = 8534366
	goto a
q:
	H = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	d = K
	goto a
r:
	d = 8411591
	goto a
t:
	d = 8479425
	goto a
s:
	d = 8493787
	goto a
m:
	d = 8480040
	goto a
n:
	d = 8529440
	goto a
k:
	s = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto l
}
func Fn5965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	h := m.M
	var a, u, e, p, v, q, r, f, b, i, j, w, s, k, l, g int32
	var n, t, o, c int32
	a = 0
	u = int32(*(*uint8)(unsafe.Add(h, uint32(l0))))
	e = (u - 48) & 255
	if e != 0 {
		goto d
	}
	if l1 != 1 {
		c = a
		goto a
	}
	o = 0
b:
	*(*int32)(unsafe.Add(h, uint32(l2))) = o
	c = 1
a:
	m.StepsLeft = d
	return c
d:
	if 2 <= uint32(l1) {
		goto e
	}
	if l1 == 1 {
		o = e
		goto b
	}
	c = a
	goto a
e:
	p = l0 + l1
	v = int32(*(*uint8)(unsafe.Add(h, uint32(l0)+1)))
	q = v - 48
	if 9 < uint32(q&255) {
		goto f
	}
	r = q
	f = e
	b = l0 + 2
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	i = r & 255
	j = i + f*10
	if uint32(p) <= uint32(b) {
		k = b
		l = j
		g = f
		n = i
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	s = w - 48
	if uint32(s&255) <= 9 {
		r = s
		f = j
		b = b + 1
		goto g
	}
	k = b
	l = j
	g = f
	n = i
c:
	if k != p {
		c = a
		goto a
	}
	t = 429496729
	if base.B2i32(g == t)&base.B2i32(uint32(n) < 5)|base.B2i32(uint32(g) < uint32(t)) != 0 {
		o = l
		goto b
	}
	c = a
	goto a
f:
	k = l0 + 1
	l = e
	g = a
	n = a
	goto c
}
func Fn5966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	h := m.M
	var a, u, e, p, q, r, f, b, i, j, s, k, l, g, n, t int32
	var o, c int32
	a = 0
	u = int32(*(*uint8)(unsafe.Add(h, uint32(l0))))
	e = (u - 48) & 255
	if e != 0 {
		goto d
	}
	if l1 != 1 {
		c = a
		goto a
	}
	o = 0
b:
	*(*int32)(unsafe.Add(h, uint32(l2))) = o
	c = 1
a:
	m.StepsLeft = d
	return c
d:
	if 2 <= uint32(l1) {
		goto e
	}
	if l1 == 1 {
		o = e
		goto b
	}
	c = a
	goto a
e:
	p = l0 + l1<<1
	q = int32(*(*uint16)(unsafe.Add(h, uint32(l0)+2)))
	if 9 < uint32((q-48)&65535) {
		goto f
	}
	r = q
	f = e
	b = l0 + 4
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	i = r & 15
	j = i + f*10
	if uint32(p) <= uint32(b) {
		k = b
		l = j
		g = f
		n = i
		goto c
	}
	s = int32(*(*uint16)(unsafe.Add(h, uint32(b))))
	if uint32((s-48)&65535) <= 9 {
		r = s
		f = j
		b = b + 2
		goto g
	}
	k = b
	l = j
	g = f
	n = i
c:
	if k != p {
		c = a
		goto a
	}
	t = 429496729
	if base.B2i32(g == t)&base.B2i32(uint32(n) < 5)|base.B2i32(uint32(g) < uint32(t)) != 0 {
		o = l
		goto b
	}
	c = a
	goto a
f:
	k = l0 + 2
	l = e
	g = a
	n = a
	goto c
}
func Fn5967(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var r, h, b, d, s, i, j, f, t, k, l, u, n, o, g, v int32
	var p, q, e int32
	r = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(c, uint32(l0)))
	if h&64 != 0 {
		b = l0 + 8
	} else {
		b = r
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if h&1024 != 0 {
		s = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
		i = (s - 48) & 255
		if uint32(d) < 2 {
			e = i
		} else {
			j = i
			f = b + 1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				t = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
				k = j*10 + (t-48)&255
				l = f + 1
				if uint32(l) < uint32(b+d) {
					j = k
					f = l
					continue
				}
				break
				break
			}
			e = k
		}
	} else {
		u = int32(*(*uint16)(unsafe.Add(c, uint32(b))))
		n = (u + 208) & 255
		if uint32(d) < 2 {
			e = n
		} else {
			o = n
			g = b + 2
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				v = int32(*(*uint16)(unsafe.Add(c, uint32(g))))
				p = o*10 + (v+208)&255
				q = g + 2
				if uint32(q) < uint32(b+d<<1) {
					o = p
					g = q
					continue
				}
				break
				break
			}
			e = p
		}
	}
	m.StepsLeft = a
	return e
}
func Fn6021(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, A, k, B, l, f, C, D, n, o, E, F, p, G, H int32
	var q, r, I, J, g, K, d, L, s, h, t, u, v, i, N, O int32
	var w, P, Q, x, R, S, T, U, y, j, V, W, X, z, Y int32
	_ = V
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	e = c & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A != 0 {
		goto a
	}
	k = e - -64
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(c)>>6)&16380-256)))))
	l = int32(uint32(c) >> 3)
	if int32(uint32(B)>>(uint(l)%32))&1 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+32))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	if C != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if H == 1 {
		goto a
	}
	q = 1
	r = l&131071 + q
	I = 0
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(r)>>3)&32764-256)))))
	if int32(uint32(J)>>(uint(r)%32))&q == I {
		goto a
	}
	g = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g)
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L+172)))
	if s != 0 {
		goto d
	}
	v = g
e:
	i = c & -1048576
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c&-8-8)))
	w = O & -4
g:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if Q != 1 {
		goto h
	}
	y = v
i:
	if y == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto b
	}
	V = 8
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	X = W - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(X))
b:
	m.G0 = d + 16
a:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Y
c:
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = 7
	o = c & n
	if o == n {
		goto j
	}
	p = o
k:
	m.StepsLeft = b - 1
	Fn3508(m, D, c&-8, p)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[11])))
	p = F
	goto k
d:
	h = *(*int32)(unsafe.Add(a, uint32(s)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	if h != 0 {
		goto l
	}
m:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(u)
	v = u
	goto e
l:
	t = 0
	m.StepsLeft = b - 1
	Fn1154(m, h, 8495374, t, d+8, 31, t)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	z = 0
	m.StepsLeft = b - 1
	Fn10874(m, z, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = i + 32
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = *(*int32)(unsafe.Add(a, uint32(x)+3444))
	if R == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)+3440))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn3524(m, T, c)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	y = U
	goto i
}
func Fn6125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, r int64
	var d, j, s, k, t, u, v, w, x, y, c, g, z, l, A, n int32
	var o, B, C, p, q, D, E, f, e, F, G, h, H, I, J int32
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	d = base.I32_wrap_i64(i)
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if s&48 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if t != 25437567 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+672))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if v == x {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if y != 0 {
		f = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if c == 0 {
		f = c
		goto a
	}
	g = c & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z != 0 {
		f = c
		goto a
	}
	l = g - -64
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(c)>>6)&16380-256)))))
	n = int32(uint32(c) >> 3)
	if int32(uint32(A)>>(uint(n)%32))&1 != 0 {
		f = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+32))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if B != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if C == 1 {
		f = c
		goto a
	}
	p = 1
	q = n&131071 + p
	D = 0
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(q)>>3)&32764-256)))))
	if int32(uint32(E)>>(uint(q)%32))&p == D {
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
		goto i
	}
j:
	if e == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(25493792 <= uint32(h))&base.B2i32(uint32(h) < 25494656) == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	J = *(*int32)(unsafe.Add(a, uint32(h+4)))
	r = int64(*(*uint32)(unsafe.Add(a, uint32(I+int32(uint32(J)>>23)&508)+2144)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = r | -489626271744
	m.StepsLeft = b
	return 1
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	m.StepsLeft = b
	return 1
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
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	e = c
	goto b
i:
	if e != d {
		d = e
		goto d
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
l:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	m.StepsLeft = b
	return 1
}
func Fn6423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var W, z, A, B, n, h, C, o, X, Y, Z, aa, ab, ac, ad, ae int32
	var i, p, af, D, g, d, q, e, r, s, ag, E, c, F, j, k int32
	var G, H, I, J, K, L, t, N, O, f, u, l, ah, P, ai, Q int32
	var aj, ak, v, w, R, x, y, S, al, T, U, am, V int32
	W = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	A = W - z
	B = 1
	n = int32(uint32(A) >> (uint(B) % 32))
	h = n + B
	m.StepsLeft = a - 1
	C = Fn1061(m, h)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto g
	}
	g = A
	d = C
	q = z
h:
	if q != 0 {
		goto i
	}
	e = 2
j:
	if uint32(g) <= 31 {
		goto k
	}
	c = int32(uint32(g) >> 1)
	if uint32(c) <= uint32(n) {
		goto l
	}
	m.StepsLeft = a - 1
	Fn197(m, 21522060, 97, 21522380)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = V
	m.StepsLeft = a
	return
g:
	o = 0
	X = *(*int32)(unsafe.Add(b, uint32(l1)+112))
	Y = m.G1
	Z = *(*int32)(unsafe.Add(b, uint32(Y+172)))
	aa = *(*int32)(unsafe.Add(b, uint32(Z)+112))
	ab = *(*int32)(unsafe.Add(b, uint32(aa)+968))
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3511(m, X+832)
	b = m.M
	a = m.StepsLeft
	switch o {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(b, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if p == 0 {
		V = o
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(b, uint32(l2)))
	g = af - D
	d = p
	q = D
	goto h
e:
	goto p
a:
	p = 0
	goto e
b:
	if i != 0 {
		p = i
		goto e
	}
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6684(m, l1)
	b = m.M
	a = m.StepsLeft
	goto a
m:
	m.StepsLeft = a - 1
	ae = Fn1061(m, h)
	b = m.M
	a = m.StepsLeft
	i = ae
	goto b
o:
	m.StepsLeft = a - 1
	ad = Fn1064(m, o, h)
	b = m.M
	a = m.StepsLeft
	i = ad
	goto b
n:
	m.StepsLeft = a - 1
	ac = Fn1063(m, h, 1)
	b = m.M
	a = m.StepsLeft
	i = ac
	goto b
i:
	e = q
	goto j
c:
	am = 0
	*(*uint8)(unsafe.Add(b, uint32(d+n))) = uint8(am)
	V = d
	goto d
k:
	if uint32(g) < 2 {
		goto c
	}
	r = e
	s = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(ag)
	E = r + 2
	if uint32(E) < uint32(e+g&30) {
		r = E
		s = s + 1
		goto q
	}
	goto c
l:
	F = int32(uint32(c) >> 5)
	if F != 0 {
		goto r
	}
s:
	if c&16 != 0 {
		goto t
	}
u:
	L = c & 15
	if L == 0 {
		goto f
	}
	t = c & 1073741808
	N = c & 3
	O = 0
	if 4 <= uint32(L) {
		goto v
	}
	w = O
w:
	R = 1
	x = e + (c<<(uint(R)%32)&2147483616 + w<<(uint(R)%32))
	y = d + (w + t)
	S = N
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(al)
	T = 1
	U = S - T
	if U != 0 {
		x = x + 2
		y = y + T
		S = U
		goto x
	}
f:
	goto c
r:
	j = e
	k = d
	G = F
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn321(m, j, k)
	b = m.M
	a = m.StepsLeft
	H = 32
	m.StepsLeft = a - 1
	Fn321(m, j+H, k+16)
	b = m.M
	a = m.StepsLeft
	I = G - 1
	if I != 0 {
		j = j - -64
		k = k + H
		G = I
		goto y
	}
	goto s
t:
	J = 4
	K = int32(uint32(c)>>(uint(J)%32)) & 67108862
	m.StepsLeft = a - 1
	Fn321(m, e+K<<5, d+K<<(uint(J)%32))
	b = m.M
	a = m.StepsLeft
	goto u
v:
	f = e + t<<1
	u = O
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = u + (d + t)
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(ah)
	P = 2
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(f+P))))
	*(*uint8)(unsafe.Add(b, uint32(l+1))) = uint8(ai)
	Q = 4
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(f+Q))))
	*(*uint8)(unsafe.Add(b, uint32(l+P))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(f+6))))
	*(*uint8)(unsafe.Add(b, uint32(l+3))) = uint8(ak)
	v = u + Q
	if c&12 != v {
		f = f + 8
		u = v
		goto z
	}
	if N == 0 {
		goto f
	}
	w = v
	goto w
}
func Fn6424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, n, d, i, j, o, w, p, q, e, f, r, k, x, y int32
	var z, A, B, C, D, E, g, l, F, G, h, s, t, H, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	i = n - d
	if i != 0 {
		goto d
	}
	e = 0
e:
	f = e + 1
	m.StepsLeft = a - 1
	r = Fn1061(m, f)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto f
	}
	h = r
	s = i
g:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if d != 0 {
		goto h
	}
	t = 1
i:
	m.StepsLeft = a - 1
	Fn317(m, t, c+12, h, c+8)
	b = m.M
	a = m.StepsLeft
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(h+e))) = uint8(H)
	u = h
j:
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	j = d
	o = i
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	p = o + int32(uint32(w)>>7)
	q = j + 1
	if uint32(q) < uint32(n) {
		j = q
		o = p
		goto k
	}
	e = p
	goto e
f:
	k = 0
	x = *(*int32)(unsafe.Add(b, uint32(l1)+112))
	y = m.G1
	z = *(*int32)(unsafe.Add(b, uint32(y+172)))
	A = *(*int32)(unsafe.Add(b, uint32(z)+112))
	B = *(*int32)(unsafe.Add(b, uint32(A)+968))
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3511(m, x+832)
	b = m.M
	a = m.StepsLeft
	switch k {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(b, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if l == 0 {
		u = k
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	G = *(*int32)(unsafe.Add(b, uint32(l2)))
	h = l
	s = F - G
	goto g
c:
	goto o
a:
	l = 0
	goto c
b:
	if g != 0 {
		l = g
		goto c
	}
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6684(m, l1)
	b = m.M
	a = m.StepsLeft
	goto a
l:
	m.StepsLeft = a - 1
	E = Fn1061(m, f)
	b = m.M
	a = m.StepsLeft
	g = E
	goto b
n:
	m.StepsLeft = a - 1
	D = Fn1064(m, k, f)
	b = m.M
	a = m.StepsLeft
	g = D
	goto b
m:
	m.StepsLeft = a - 1
	C = Fn1063(m, f, 1)
	b = m.M
	a = m.StepsLeft
	g = C
	goto b
h:
	t = d
	goto i
}
func Fn6468(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var j, a, k, l, f int32
	var g, h, d, i, e, n, o int64
	j = m.G0
	a = j - 32
	m.G0 = a
	g = 1000
	h = base.I64_div_s(l1, g)
	d = (l1-h*g)>>63 + h
	if d < -8640000000000 {
		i = -8639999913600
	} else {
		i = d
	}
	if 8640000000000 < d {
		e = 8640000000000
	} else {
		e = i
	}
	if l2 == 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = 658
		n = *(*int64)(unsafe.Add(b, uint32(a)+24))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
		m.StepsLeft = c - 1
		k = Fn6465(m, l0, l0+88, e, a+8)
		b = m.M
		c = m.StepsLeft
		f = k
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = 657
		o = *(*int64)(unsafe.Add(b, uint32(a)+24))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
		m.StepsLeft = c - 1
		l = Fn6465(m, l0, l0+48, e, a+16)
		b = m.M
		c = m.StepsLeft
		f = l
	}
	m.G0 = a + 32
	m.StepsLeft = c
	return f
}
func Fn6537(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, k, l, n, o, e, p, q, r, s, t, u, f, g, h int32
	var i, j, v, w int32
	d = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if k == 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(s-c) <= 1 {
		goto b
	}
	f = c
c:
	g = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	if uint32(c) <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) < uint32(c+2) {
		goto e
	}
	e = c
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(e+p))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 2
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b - 1
	n = Fn1105(m, d, 2)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		e = o
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	t = Fn1106(m, d, 2)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = u
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto g
	}
	i = 2
h:
	j = c<<1 + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(w)
	m.StepsLeft = b
	return 1
g:
	i = h
	goto h
}
func Fn6559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, b, j, A, q, B, C, D, c, g, r, s, E, F, h, k int32
	var t, l, G, e, n, u, v, H, o, I, w, J, p, K, x, y int32
	var L, i, N, O, P, Q, R, S int32
	var T, f int64
	z = m.G0
	b = z - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j&7 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8590025
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 24
	T = *(*int64)(unsafe.Add(a, uint32(A+q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = m.G0
	c = D - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = g & 7
	if r == 0 {
		goto d
	}
	s = 1
	if g&s != 0 {
		f = base.I64_extend_i32_u(int32(uint32(g)>>(uint(s)%32))) | -541165879296
		goto a
	}
	if r != 4 {
		f = -523986010112
		goto a
	}
	f = base.I64_extend_i32_u(g&-8) | -485331304448
a:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	if f&-4294967296 == -489626271744 {
		h = base.I32_wrap_i64(f)
		goto e
	}
	m.StepsLeft = d - 1
	F = Fn5996(m, l0, c+8)
	a = m.M
	d = m.StepsLeft
	h = F
e:
	k = 0
	if h == k {
		i = k
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t&16 == 0 {
		goto f
	}
	e = h
	n = t
g:
	u = e + 8
	v = n & 64
	if n&1024 != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto i
	}
	p = J
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p + K<<1
	x = c + 28
	m.StepsLeft = d - 1
	Fn6418(m, x, l0, c+20)
	a = m.M
	d = m.StepsLeft
	y = x
k:
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	i = L
b:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	m.G0 = c + 32
	if i != 0 {
		goto l
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	m.G0 = b + 32
	m.StepsLeft = d
	return 0
d:
	f = base.I64_extend_i32_u(g) | -489626271744
	goto a
f:
	m.StepsLeft = d - 1
	l = Fn5955(m, h, l0)
	a = m.M
	d = m.StepsLeft
	if l == 0 {
		i = k
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	e = l
	n = G
	goto g
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto n
	}
	o = H
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o + I
	w = c + 28
	m.StepsLeft = d - 1
	Fn6424(m, w, l0, c+20)
	a = m.M
	d = m.StepsLeft
	y = w
	goto k
n:
	o = u
	goto o
i:
	p = u
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = d - 1
	Fn11038(m, l0, base.I32_wrap_i64(T), b, 3)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn1062(m, i)
	a = m.M
	d = m.StepsLeft
	goto m
}
func Fn6560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, b, j, A, q, B, C, D, c, g, r, s, E, F, h, k int32
	var t, l, G, e, n, u, v, H, o, I, w, J, p, K, x, y int32
	var L, i, N, O, P, Q, R, S int32
	var T, f int64
	z = m.G0
	b = z - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j&7 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8590025
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 24
	T = *(*int64)(unsafe.Add(a, uint32(A+q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = m.G0
	c = D - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = g & 7
	if r == 0 {
		goto d
	}
	s = 1
	if g&s != 0 {
		f = base.I64_extend_i32_u(int32(uint32(g)>>(uint(s)%32))) | -541165879296
		goto a
	}
	if r != 4 {
		f = -523986010112
		goto a
	}
	f = base.I64_extend_i32_u(g&-8) | -485331304448
a:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	if f&-4294967296 == -489626271744 {
		h = base.I32_wrap_i64(f)
		goto e
	}
	m.StepsLeft = d - 1
	F = Fn5996(m, l0, c+8)
	a = m.M
	d = m.StepsLeft
	h = F
e:
	k = 0
	if h == k {
		i = k
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t&16 == 0 {
		goto f
	}
	e = h
	n = t
g:
	u = e + 8
	v = n & 64
	if n&1024 != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto i
	}
	p = J
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p + K<<1
	x = c + 28
	m.StepsLeft = d - 1
	Fn6418(m, x, l0, c+20)
	a = m.M
	d = m.StepsLeft
	y = x
k:
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	i = L
b:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	m.G0 = c + 32
	if i != 0 {
		goto l
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	m.G0 = b + 32
	m.StepsLeft = d
	return 0
d:
	f = base.I64_extend_i32_u(g) | -489626271744
	goto a
f:
	m.StepsLeft = d - 1
	l = Fn5955(m, h, l0)
	a = m.M
	d = m.StepsLeft
	if l == 0 {
		i = k
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	e = l
	n = G
	goto g
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto n
	}
	o = H
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o + I
	w = c + 28
	m.StepsLeft = d - 1
	Fn6424(m, w, l0, c+20)
	a = m.M
	d = m.StepsLeft
	y = w
	goto k
n:
	o = u
	goto o
i:
	p = u
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = d - 1
	Fn11038(m, l0, base.I32_wrap_i64(T), b, 3)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn1062(m, i)
	a = m.M
	d = m.StepsLeft
	goto m
}
func Fn6561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, b, j, A, q, B, C, D, c, g, r, s, E, F, h, k int32
	var t, l, G, e, n, u, v, H, o, I, w, J, p, K, x, y int32
	var L, i, N, O, P, Q, R, S int32
	var T, f int64
	z = m.G0
	b = z - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j&7 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8590025
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 24
	T = *(*int64)(unsafe.Add(a, uint32(A+q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = m.G0
	c = D - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = g & 7
	if r == 0 {
		goto d
	}
	s = 1
	if g&s != 0 {
		f = base.I64_extend_i32_u(int32(uint32(g)>>(uint(s)%32))) | -541165879296
		goto a
	}
	if r != 4 {
		f = -523986010112
		goto a
	}
	f = base.I64_extend_i32_u(g&-8) | -485331304448
a:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	if f&-4294967296 == -489626271744 {
		h = base.I32_wrap_i64(f)
		goto e
	}
	m.StepsLeft = d - 1
	F = Fn5996(m, l0, c+8)
	a = m.M
	d = m.StepsLeft
	h = F
e:
	k = 0
	if h == k {
		i = k
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t&16 == 0 {
		goto f
	}
	e = h
	n = t
g:
	u = e + 8
	v = n & 64
	if n&1024 != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto i
	}
	p = J
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p + K<<1
	x = c + 28
	m.StepsLeft = d - 1
	Fn6418(m, x, l0, c+20)
	a = m.M
	d = m.StepsLeft
	y = x
k:
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	i = L
b:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	m.G0 = c + 32
	if i != 0 {
		goto l
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	m.G0 = b + 32
	m.StepsLeft = d
	return 0
d:
	f = base.I64_extend_i32_u(g) | -489626271744
	goto a
f:
	m.StepsLeft = d - 1
	l = Fn5955(m, h, l0)
	a = m.M
	d = m.StepsLeft
	if l == 0 {
		i = k
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	e = l
	n = G
	goto g
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto n
	}
	o = H
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o + I
	w = c + 28
	m.StepsLeft = d - 1
	Fn6424(m, w, l0, c+20)
	a = m.M
	d = m.StepsLeft
	y = w
	goto k
n:
	o = u
	goto o
i:
	p = u
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = d - 1
	Fn11038(m, l0, base.I32_wrap_i64(T), b, 3)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn1062(m, i)
	a = m.M
	d = m.StepsLeft
	goto m
}
func Fn6562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, b, j, A, q, B, C, D, c, g, r, s, E, F, h, k int32
	var t, l, G, e, n, u, v, H, o, I, w, J, p, K, x, y int32
	var L, i, N, O, P, Q, R, S int32
	var T, f int64
	z = m.G0
	b = z - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j&7 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8590025
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 24
	T = *(*int64)(unsafe.Add(a, uint32(A+q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = m.G0
	c = D - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = g & 7
	if r == 0 {
		goto d
	}
	s = 1
	if g&s != 0 {
		f = base.I64_extend_i32_u(int32(uint32(g)>>(uint(s)%32))) | -541165879296
		goto a
	}
	if r != 4 {
		f = -523986010112
		goto a
	}
	f = base.I64_extend_i32_u(g&-8) | -485331304448
a:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	if f&-4294967296 == -489626271744 {
		h = base.I32_wrap_i64(f)
		goto e
	}
	m.StepsLeft = d - 1
	F = Fn5996(m, l0, c+8)
	a = m.M
	d = m.StepsLeft
	h = F
e:
	k = 0
	if h == k {
		i = k
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t&16 == 0 {
		goto f
	}
	e = h
	n = t
g:
	u = e + 8
	v = n & 64
	if n&1024 != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto i
	}
	p = J
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p + K<<1
	x = c + 28
	m.StepsLeft = d - 1
	Fn6418(m, x, l0, c+20)
	a = m.M
	d = m.StepsLeft
	y = x
k:
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	i = L
b:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	m.G0 = c + 32
	if i != 0 {
		goto l
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	m.G0 = b + 32
	m.StepsLeft = d
	return 0
d:
	f = base.I64_extend_i32_u(g) | -489626271744
	goto a
f:
	m.StepsLeft = d - 1
	l = Fn5955(m, h, l0)
	a = m.M
	d = m.StepsLeft
	if l == 0 {
		i = k
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	e = l
	n = G
	goto g
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto n
	}
	o = H
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o + I
	w = c + 28
	m.StepsLeft = d - 1
	Fn6424(m, w, l0, c+20)
	a = m.M
	d = m.StepsLeft
	y = w
	goto k
n:
	o = u
	goto o
i:
	p = u
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = d - 1
	Fn11038(m, l0, base.I32_wrap_i64(T), b, 3)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn1062(m, i)
	a = m.M
	d = m.StepsLeft
	goto m
}
func Fn6600(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, e, h, i, j, k, l, n, o, p, q, d int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch g - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return d
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(o)+44))
	q = *(*int32)(unsafe.Add(a, uint32(p-16)))
	d = q
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if h == 1 {
		goto e
	}
	if e != 1 {
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d = l & -4
	goto a
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	d = n
	goto a
e:
	switch e {
	case 0, 7:
	case 1:
		goto f
	default:
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 44
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	m.StepsLeft = c - 1
	j = Fn4959(m, l0+120, b)
	a = m.M
	c = m.StepsLeft
	d = j
	goto a
}
func Fn6687(m *base.Module, l0 int32) {
	a := m.M
	var h, b, i, c, f, d, j, e, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= h {
		*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
		b = l0 + 1104
		i = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
		if b == i {
			*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
			c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = c + 3936
			f = *(*int32)(unsafe.Add(a, uint32(c)+3940))
			*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = f
			*(*int32)(unsafe.Add(a, uint32(f))) = b
			*(*int32)(unsafe.Add(a, uint32(c)+3940)) = b
		} else {
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
		d = l0 + 1128
		j = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
		if d == j {
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
			e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = e + 3816
			g = *(*int32)(unsafe.Add(a, uint32(e)+3820))
			*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = g
			*(*int32)(unsafe.Add(a, uint32(g))) = d
			*(*int32)(unsafe.Add(a, uint32(e)+3820)) = d
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	} else {
	}
	return
}
func Fn6712(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, l, e, i, f, n, o, g, p, q, r, j, s, t, h, u int32
	var v, k, w, x, y, z, A, b int32
	c = 0
	l = m.G0
	e = l - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n != 25358736 {
		b = c
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		g = o - 16
		p = *(*int32)(unsafe.Add(a, uint32(g)+4))
		q = *(*int32)(unsafe.Add(a, uint32(g)+12))
		if p != q {
			b = c
		} else {
			r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			if r&128 != 0 {
				b = c
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(f)+4))
				s = *(*int32)(unsafe.Add(a, uint32(j)+968))
				if s != 0 {
					b = c
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(j)+72))
					h = *(*int32)(unsafe.Add(a, uint32(t+56)))
					u = *(*int32)(unsafe.Add(a, uint32(h)+872))
					if i == u {
						b = 1
					} else {
						v = *(*int32)(unsafe.Add(a, uint32(h)+32))
						if v == 0 {
							b = c
						} else {
							k = *(*int32)(unsafe.Add(a, uint32(h)+36))
							if k == 0 {
								b = c
							} else {
								w = *(*int32)(unsafe.Add(a, uint32(f)+8))
								if w != k {
									b = c
								} else {
									x = *(*int32)(unsafe.Add(a, uint32(l1)+112))
									y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
									z = *(*int32)(unsafe.Add(a, uint32(y)+4))
									m.StepsLeft = d - 1
									Fn6986(m, e+8, l0, z|4)
									a = m.M
									d = m.StepsLeft
									A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
									b = base.B2i32(A == 0)
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = e + 16
	m.StepsLeft = d
	return b
}
func Fn6730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, c, f, i, d, j, e, g int32
	var k int64
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 2
	b = l0 + 1104
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if b == h {
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
		c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = c + 3936
		f = *(*int32)(unsafe.Add(a, uint32(c)+3940))
		*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = f
		*(*int32)(unsafe.Add(a, uint32(f))) = b
		*(*int32)(unsafe.Add(a, uint32(c)+3940)) = b
	} else {
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = k
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = l0 + 1128
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if d == j {
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
		e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = e + 3816
		g = *(*int32)(unsafe.Add(a, uint32(e)+3820))
		*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = g
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		*(*int32)(unsafe.Add(a, uint32(e)+3820)) = d
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = i
	return
}
func Fn6763(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var J, p, d, K, c, q, g, e, r, L, f, s, t, h, u, i int32
	var k, v, w, l, N, x, y, z, A, n, j, o, O, B, C, D int32
	var E, F, P, Q, G, H, R, S, T int32
	var I, U int64
	J = m.G0
	p = 16
	d = J - p
	m.G0 = d
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p))))
	if K&8 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = d + 4
	q = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+4))
	I = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	if I&-4294967296 == -489626271744 {
		goto g
	}
	g = 0
h:
	e = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if r != 0 {
		e = r
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+396))
	if L == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+392))
	s = -2
	t = g * -480352335
	if uint32(t) <= 1 {
		goto j
	}
	h = t & s
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+384)))
	i = int32(uint32(h) >> (uint(u) % 32))
	k = *(*int32)(unsafe.Add(a, uint32(f+i<<2)))
	if k == 0 {
		goto a
	}
	v = 32 - u
	if f != 0 {
		goto l
	}
	w = 0
m:
	l = f + w<<2
	if h == k&-2 {
		goto n
	}
o:
	x = -1
	y = int32(int64(x<<(uint(v)%32)) ^ int64(x))
	z = y & (i + 1)
	A = *(*int32)(unsafe.Add(a, uint32(f+z<<2)))
	if A == 0 {
		goto a
	}
	n = 2
	j = z
	o = A
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == o&-2 {
		goto q
	}
b:
	B = (n + j) & y
	C = *(*int32)(unsafe.Add(a, uint32(f+B<<2)))
	if C != 0 {
		n = n + 1
		j = B
		o = C
		goto p
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if Q == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(q)+376))
	R = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if uint32(R) <= uint32(G) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+88))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+G*36)+1)))
	m.G0 = d + 16
	m.StepsLeft = b
	return int32(uint32(T) >> 7)
g:
	g = base.I32_wrap_i64(I)
	goto h
j:
	h = s
	goto k
l:
	w = int32(1) << (uint(v) % 32)
	goto m
c:
	if uint32(E) < 2 {
		goto a
	}
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(F)
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(F)
	U = *(*int64)(unsafe.Add(a, uint32(l+D*12)+4))
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	goto r
n:
	N = *(*int32)(unsafe.Add(a, uint32(l+i*12)))
	if N == g {
		D = i
		E = k
		goto c
	}
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l+j*12)))
	if O == g {
		D = j
		E = o
		goto c
	}
	goto b
	goto b
}
func Fn6773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, t, an, ao, d, ap, aq, ar, as, L, N, z, at, au, av, aw int32
	var ax, O, ay, az, aA, aB, aC, aD, aE, aF, u, aG, aH, A, aI, aJ int32
	var aK, aL, B, aM, P, aN, g, aO, e, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, Q, aX, R, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var h, o, p, ba, c, C, S, bb, bc, bd, be, T, U, bf, V, v int32
	var bg, bh, bi, bj, W, X, Y, bk, bl, bm, Z, bn, l, bo, aa, ab int32
	var ac, w, q, r, ad, s, x, bp, D, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, f, ae, n, af, bA, bB, ag, E, F, G, ah, bC, bD int32
	var bE, bF, bG, ai, H int32
	var I, aj, y, ak, bH, i, J, bI, j, k, al, K, bJ int64
	am = m.G0
	t = am - 16
	m.G0 = t
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	aj = I & -4294967296
	if aj == -485331304448 {
		goto n
	}
	if l3 == 0 {
		goto o
	}
	if aj == -489626271744 {
		goto p
	}
	aO = m.G0
	e = aO - 16
	m.G0 = e
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	if J&-4294967296 == -498216206336 {
		goto q
	}
	j = J
r:
	k = j & -4294967296
	if k != -541165879296 {
		goto s
	}
	m.StepsLeft = b - 1
	aT = Fn1778(m, l0, base.I32_wrap_i64(j), 0)
	a = m.M
	b = m.StepsLeft
	h = aT
b:
	m.G0 = e + 16
	o = h
t:
	if o == 0 {
		H = 0
		goto h
	}
	p = 0
	ba = m.G0
	c = ba - 128
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25954156
	C = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	S = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | S
	if l3 == S {
		goto u
	}
	m.StepsLeft = b - 1
	bc = Fn1158(m, c+12, 8628268)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		l = p
		goto d
	}
v:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bd&16 == 0 {
		goto w
	}
	U = o
x:
	m.StepsLeft = b - 1
	bf = Fn1104(m, c+12, U)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		l = p
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if V == v {
		goto y
	}
	W = V - v
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if bk == 1 {
		goto z
	}
	m.StepsLeft = b - 1
	bm = Fn6721(m, Y, X+v<<1, W)
	a = m.M
	b = m.StepsLeft
	Z = bm
A:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bn
	l = Z
d:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+116))
	switch bo - 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
f:
	m.G0 = c + 128
	w = l
i:
	if w == 0 {
		H = 0
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(w) | -489626271744
	r = 3
	ad = q + 40
	al = *(*int64)(unsafe.Add(a, uint32(ad)))
	if uint64(al) < 18446743571198377984 {
		goto e
	}
	s = base.I32_wrap_i64(al)
	x = s & -1048576
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if bp != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if bq == 0 {
		goto e
	}
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(br)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if bs == 1 {
		goto D
	}
E:
	bx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, bx, s, bz)
	a = m.M
	b = m.StepsLeft
e:
	K = *(*int64)(unsafe.Add(a, uint32(t+8)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = K
	if uint64(K) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K)&-1048576)))
	if f == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if ae != q {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(r) < uint32(n) {
		goto F
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ag = bB + n
	if uint32(ag) < uint32(r) {
		goto g
	}
	E = 4
	F = ag
G:
	if uint32(r) < uint32(n) {
		goto H
	}
	G = n
I:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = G
	if uint32(E) < uint32(F) {
		goto J
	}
	ah = E
K:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ah - G
L:
	ai = q + 16
	bJ = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = bJ&4294965247 | -541165877248
	H = 1
h:
	m.G0 = t + 16
	m.StepsLeft = b
	return H
n:
	m.StepsLeft = b - 1
	an = Fn6772(m, l0, base.I32_wrap_i64(I), l3)
	a = m.M
	b = m.StepsLeft
	w = an
	goto i
o:
	ao = m.G0
	d = ao - 16
	m.G0 = d
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	ak = y & -4294967296
	if ak != -489626271744 {
		goto M
	}
	B = base.I32_wrap_i64(y)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aM&8 != 0 {
		g = B
		goto a
	}
	P = B
N:
	m.StepsLeft = b - 1
	aN = Fn6706(m, l0, P)
	a = m.M
	b = m.StepsLeft
	g = aN
a:
	m.G0 = d + 16
	w = g
	goto i
M:
	if ak == -498216206336 {
		goto O
	}
	i = y
P:
	L = 0
	if 18446743528248705024 <= uint64(i) {
		goto Q
	}
	N = L
R:
	switch N {
	case 0:
		goto S
	default:
	case 2:
		goto T
	case 4:
		goto U
	case 6:
		goto V
	case 8:
		goto W
	case 13:
		goto X
	case 14:
		goto Y
	case 15:
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	g = 0
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	m.StepsLeft = b - 1
	aq = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto aa
	}
	bH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	i = bH
	goto P
X:
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF
	m.StepsLeft = b - 1
	u = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto ab
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aG&8 != 0 {
		A = u
		goto j
	}
	m.StepsLeft = b - 1
	aH = Fn6706(m, l0, u)
	a = m.M
	b = m.StepsLeft
	A = aH
j:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	g = A
	goto a
Z:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, 0)
	a = m.M
	b = m.StepsLeft
	g = L
	goto a
V:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[15])))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+2112))
	g = aE
	goto a
U:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[15])))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+1300))
	g = aB
	goto a
W:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[15])))
	if base.I32_wrap_i64(i) != 0 {
		goto ac
	}
	O = 544
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(ax+O)))
	g = ay
	goto a
S:
	m.StepsLeft = b - 1
	av = Fn1794(m, l0, base.F64_reinterpret_i64(i))
	a = m.M
	b = m.StepsLeft
	g = av
	goto a
T:
	m.StepsLeft = b - 1
	au = Fn1780(m, l0, base.I32_wrap_i64(i))
	a = m.M
	b = m.StepsLeft
	g = au
	goto a
Y:
	z = base.I32_wrap_i64(i)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if at&8 == 0 {
		P = z
		goto N
	}
	g = z
	goto a
Q:
	N = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto R
ac:
	O = 1876
	goto ad
ab:
	A = 0
	goto j
p:
	o = base.I32_wrap_i64(I)
	goto t
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[15])))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+1300))
	h = a9
	goto b
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	h = 0
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aP
	m.StepsLeft = b - 1
	aQ = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto af
	}
	bI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	j = bI
	goto r
ag:
	if uint64(j) <= 18446743528248705023 {
		goto ah
	}
	if k <= -493921239041 {
		goto ai
	}
	if k != -493921239040 {
		goto aj
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aY
	m.StepsLeft = b - 1
	aZ = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	h = aZ
	goto b
s:
	if k != -489626271744 {
		goto ag
	}
	h = base.I32_wrap_i64(j)
	goto b
ah:
	m.StepsLeft = b - 1
	aU = Fn1790(m, l0, base.F64_reinterpret_i64(j), 10)
	a = m.M
	b = m.StepsLeft
	h = aU
	goto b
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[15])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+2112))
	h = a4
	goto b
ai:
	if k == -532575944704 {
		goto ae
	}
	if k != -515396075520 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	if base.I32_wrap_i64(j) != 0 {
		goto ak
	}
	Q = 544
al:
	aX = *(*int32)(unsafe.Add(a, uint32(aW+Q)))
	h = aX
	goto b
ak:
	Q = 1876
	goto al
aj:
	if k != -485331304448 {
		goto k
	}
	R = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, R)
	a = m.M
	b = m.StepsLeft
	h = R
	goto b
u:
	m.StepsLeft = b - 1
	bb = Fn1158(m, c+12, 8628273)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		goto v
	}
	l = p
	goto d
w:
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	T = Fn5955(m, o, be)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		l = p
		goto d
	}
	U = T
	goto x
y:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[15])))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+448))
	l = bj
	goto d
z:
	m.StepsLeft = b - 1
	bl = Fn6720(m, Y, v+X, W)
	a = m.M
	b = m.StepsLeft
	Z = bl
	goto A
l:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto f
C:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ab == C {
		goto f
	}
	ac = ab
	goto l
B:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa != C {
		ac = aa
		goto l
	}
	goto f
D:
	bt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv+172)))
	if bu != bw {
		goto e
	}
	goto E
am:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto L
g:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bC != 1 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if bD != 0 {
		goto c
	}
	if ae != 0 {
		goto an
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = q
	bF = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bF) < uint32(bG) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto c
F:
	af = 4
	if uint32(af) < uint32(n) {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+196))
	E = af
	F = bA + n
	goto G
H:
	G = r
	goto I
J:
	ah = F
	goto K
an:
	m.StepsLeft = b - 1
	bE = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto am
	}
	goto m
	goto m
}
func Fn6790(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, c, d, f, l, n, o, g, p, q, r, s, t, u int32
	var h, v, i, j int64
	_, _ = o, u
	k = m.G0
	e = 16
	c = k - e
	m.G0 = c
	h = *(*int64)(unsafe.Add(a, uint32(l1+e)))
	if h&32 == 0 {
		i = h
	} else {
		d = l1 + 32
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		if f == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)))
			n = *(*int32)(unsafe.Add(a, uint32(l)+16))
			m.StepsLeft = b - 1
			o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+8, 8409486)
			a = m.M
			b = m.StepsLeft
			g = *(*int32)(unsafe.Add(a, uint32(c)+8))
			p = *(*int32)(unsafe.Add(a, uint32(d)))
			if g == p {
			} else {
				*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(g)
			}
		}
		v = *(*int64)(unsafe.Add(a, uint32(l1+16)))
		i = v
	}
	if i&7 != 6 {
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(l1+56)))
		if j&-4294967296 == -523986010112 {
		} else {
			q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
			if q == 2 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))+92))
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
				s = *(*int32)(unsafe.Add(a, uint32(l0)))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				m.StepsLeft = b - 1
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8520670)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn6803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, j, e, k, y, z, l, n, A, B, C, D, o, E, c, F int32
	var p, q, G, H, r, g, s, I, t, J, K, L, N, d, u, v int32
	var f int32
	var h, w, i int64
	x = m.G0
	j = 16
	e = x - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + j
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(h == -506806140923))
	if h&-4294967296 != -498216206336 {
		goto d
	}
	k = base.I32_wrap_i64(h)
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.B2i32(l != 25515568)&base.B2i32(l != 25515592) == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if C&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	D = Fn5044(m, l0, 3731, 3735, e+4)
	a = m.M
	b = m.StepsLeft
	f = D
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
d:
	o = e + 4
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	p = F - 16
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
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	f = 0
	goto b
e:
	n = 0
	m.StepsLeft = b - 1
	A = Fn6802(m, l0, e+4)
	a = m.M
	b = m.StepsLeft
	if A == n {
		f = n
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	f = 1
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
	q = base.I32_wrap_i64(w)
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto h
	}
	goto g
i:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	i = *(*int64)(unsafe.Add(a, uint32(I-8)))
	if 18446743528248705024 <= uint64(i) {
		goto k
	}
	t = 0
l:
	switch t {
	case 0, 2:
		d = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto j
o:
	d = 8477382
	goto a
p:
	d = 8534366
	goto a
q:
	J = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto a
r:
	d = 8411591
	goto a
t:
	d = 8479425
	goto a
s:
	d = 8493787
	goto a
m:
	d = 8480040
	goto a
n:
	d = 8529440
	goto a
k:
	t = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto l
}
func Fn6809(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, e, c, r, s, ad, ae, af, t, u, v, w, g int32
	var h, x, y, ag, ah, ai, z, A, B, C, i, j, D, E, f, F int32
	var d, G, H, aj, ak, al, I, J, K, L, k, l, N, O, am, an int32
	var ao, P, Q, R, S, n, o, T, U, V, W, X, Y, ap, p, q int32
	var aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25515372
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+1288))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	*(*uint8)(unsafe.Add(a, uint32(aa)+4)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(ac)+1384))
	c = l0 + 24
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, r)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, s)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t == 56 {
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 56
		u = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if u == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(c)+4))
			w = 56
			g = v
			h = w
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				as = *(*int64)(unsafe.Add(a, uint32(g)+48))
				*(*int64)(unsafe.Add(a, uint32(h)+48)) = as
				at = *(*int64)(unsafe.Add(a, uint32(g)+40))
				*(*int64)(unsafe.Add(a, uint32(h)+40)) = at
				au = *(*int64)(unsafe.Add(a, uint32(g)+32))
				*(*int64)(unsafe.Add(a, uint32(h)+32)) = au
				av = *(*int64)(unsafe.Add(a, uint32(g)+24))
				*(*int64)(unsafe.Add(a, uint32(h)+24)) = av
				aw = *(*int64)(unsafe.Add(a, uint32(g)+16))
				*(*int64)(unsafe.Add(a, uint32(h)+16)) = aw
				ax = *(*int64)(unsafe.Add(a, uint32(g)+8))
				*(*int64)(unsafe.Add(a, uint32(h)+8)) = ax
				ay = *(*int64)(unsafe.Add(a, uint32(g)))
				*(*int64)(unsafe.Add(a, uint32(h))) = ay
				x = 56
				y = g + x
				if uint32(y) < uint32(v+u*w) {
					g = y
					h = h + x
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		*(*int64)(unsafe.Add(a, uint32(c)+4)) = 56
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ai
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z == 56 {
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = 56
		A = *(*int32)(unsafe.Add(a, uint32(c)+24))
		if A == 0 {
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(c)+20))
			C = 56
			i = B
			j = C
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				az = *(*int64)(unsafe.Add(a, uint32(i)+48))
				*(*int64)(unsafe.Add(a, uint32(j)+48)) = az
				aA = *(*int64)(unsafe.Add(a, uint32(i)+40))
				*(*int64)(unsafe.Add(a, uint32(j)+40)) = aA
				aB = *(*int64)(unsafe.Add(a, uint32(i)+32))
				*(*int64)(unsafe.Add(a, uint32(j)+32)) = aB
				aC = *(*int64)(unsafe.Add(a, uint32(i)+24))
				*(*int64)(unsafe.Add(a, uint32(j)+24)) = aC
				aD = *(*int64)(unsafe.Add(a, uint32(i)+16))
				*(*int64)(unsafe.Add(a, uint32(j)+16)) = aD
				aE = *(*int64)(unsafe.Add(a, uint32(i)+8))
				*(*int64)(unsafe.Add(a, uint32(j)+8)) = aE
				aF = *(*int64)(unsafe.Add(a, uint32(i)))
				*(*int64)(unsafe.Add(a, uint32(j))) = aF
				D = 56
				E = i + D
				if uint32(E) < uint32(B+A*C) {
					i = E
					j = j + D
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = 56
	}
	f = e + 32
	F = 56
	d = l0 + F
	G = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if G != F {
		m.StepsLeft = b - 1
		Fn1062(m, G)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, H)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I == 56 {
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = 56
		J = *(*int32)(unsafe.Add(a, uint32(d)+8))
		if J == 0 {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(d)+4))
			L = 56
			k = K
			l = L
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aG = *(*int64)(unsafe.Add(a, uint32(k)+48))
				*(*int64)(unsafe.Add(a, uint32(l)+48)) = aG
				aH = *(*int64)(unsafe.Add(a, uint32(k)+40))
				*(*int64)(unsafe.Add(a, uint32(l)+40)) = aH
				aI = *(*int64)(unsafe.Add(a, uint32(k)+32))
				*(*int64)(unsafe.Add(a, uint32(l)+32)) = aI
				aJ = *(*int64)(unsafe.Add(a, uint32(k)+24))
				*(*int64)(unsafe.Add(a, uint32(l)+24)) = aJ
				aK = *(*int64)(unsafe.Add(a, uint32(k)+16))
				*(*int64)(unsafe.Add(a, uint32(l)+16)) = aK
				aL = *(*int64)(unsafe.Add(a, uint32(k)+8))
				*(*int64)(unsafe.Add(a, uint32(l)+8)) = aL
				aM = *(*int64)(unsafe.Add(a, uint32(k)))
				*(*int64)(unsafe.Add(a, uint32(l))) = aM
				N = 56
				O = k + N
				if uint32(O) < uint32(K+J*L) {
					k = O
					l = l + N
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
		*(*int64)(unsafe.Add(a, uint32(d)+4)) = 56
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ao
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if P == 56 {
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = 56
		Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
		if Q == 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(d)+20))
			S = 56
			n = R
			o = S
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aN = *(*int64)(unsafe.Add(a, uint32(n)+48))
				*(*int64)(unsafe.Add(a, uint32(o)+48)) = aN
				aO = *(*int64)(unsafe.Add(a, uint32(n)+40))
				*(*int64)(unsafe.Add(a, uint32(o)+40)) = aO
				aP = *(*int64)(unsafe.Add(a, uint32(n)+32))
				*(*int64)(unsafe.Add(a, uint32(o)+32)) = aP
				aQ = *(*int64)(unsafe.Add(a, uint32(n)+24))
				*(*int64)(unsafe.Add(a, uint32(o)+24)) = aQ
				aR = *(*int64)(unsafe.Add(a, uint32(n)+16))
				*(*int64)(unsafe.Add(a, uint32(o)+16)) = aR
				aS = *(*int64)(unsafe.Add(a, uint32(n)+8))
				*(*int64)(unsafe.Add(a, uint32(o)+8)) = aS
				aT = *(*int64)(unsafe.Add(a, uint32(n)))
				*(*int64)(unsafe.Add(a, uint32(o))) = aT
				T = 56
				U = n + T
				if uint32(U) < uint32(R+Q*S) {
					n = U
					o = o + T
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(d)+20)) = 56
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25515388
	V = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if V != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, V)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if W != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, W)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if X != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, X)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != 56 {
		m.StepsLeft = b - 1
		Fn1062(m, Y)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ap != 0 {
	} else {
		p = l0 + 12
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		if q == p {
		} else {
			aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			*(*int32)(unsafe.Add(a, uint32(aq))) = q
			ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			*(*int32)(unsafe.Add(a, uint32(q)+4)) = ar
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, D, E, F, G, p, q, H, I, J, r, K, L, s, t, N int32
	var e, u, d, f, O, k, P, Q, R, S, T, U, V, W, X, Y int32
	var c, v, g, Z, aa, w, l, x, y, z, ab, ac, ad, ae, af, n int32
	var A, ag, h, ah, B, ai, i, aj int32
	var C, o int64
	j = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	m.StepsLeft = b - 1
	p = Fn1191(m, D, E, F, base.B2i32(G == 1))
	a = m.M
	b = m.StepsLeft
	if p == j {
		n = j
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(p) | -498216206336
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if q == H {
		goto f
	}
	r = q
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(K+r<<2))) = l3
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = L + 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if t == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	e = *(*int32)(unsafe.Add(a, uint32(N+t<<2-4)))
	u = e + 24
	C = *(*int64)(unsafe.Add(a, uint32(u)))
	if uint64(C) < 18446743571198377984 {
		goto b
	}
	d = base.I32_wrap_i64(C)
	f = d & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+32))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if P == 0 {
		goto b
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(Q)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if R == 1 {
		goto j
	}
k:
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, W, d, Y)
	a = m.M
	b = m.StepsLeft
b:
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(u))) = o
	if uint64(o) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if v != e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 2 <= uint32(g) {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+196))
	w = aa + g
	if w == 0 {
		goto c
	}
	l = w
m:
	x = base.B2i32(g != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = x
	y = 2
	if uint32(l) <= uint32(y) {
		goto n
	}
	z = l
o:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = z - x
p:
	n = 1
d:
	m.StepsLeft = b
	return n
i:
	B = 0
	ai = m.G0
	i = ai - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	m.StepsLeft = b - 1
	aj = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = aj
	base.Wasm_trap_unreachable()
	for {
	}
h:
	A = 0
	ag = m.G0
	h = ag - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	m.StepsLeft = b - 1
	ah = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = ah
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	I = Fn11117(m, l0+40, 8, 32)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		n = j
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = J
	goto g
j:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+68))
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if T != V {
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ab != 1 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if ac != 0 {
		goto a
	}
	if v != 0 {
		goto r
	}
e:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(c)+172))
	af = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(ae) < uint32(af) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	if g != 2 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+196))
	l = Z + 2
	goto m
n:
	z = y
	goto o
r:
	m.StepsLeft = b - 1
	ad = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto q
	}
	goto e
	goto e
}
func Fn6862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, p, b, q, r, j, e, f, s, t, k, u, l, v, w, n int32
	var g, x, y, o, h, i int32
	d = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(d)
	m.StepsLeft = c - 1
	q = Fn6859(m, l0, l1, l2, b+12, b)
	a = m.M
	c = m.StepsLeft
	if q == d {
		i = d
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch r {
	case 0:
		h = d
		goto b
	case 1:
		goto d
	default:
		i = d
	}
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	i = 1
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j&8 == 0 {
		goto a
	}
	e = int32(uint32(j) >> 8)
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k = int32(uint32(t)>>6) & 31
	if uint32(e) < uint32(k) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v+(e-k)<<3)))
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	if n == 0 {
		goto a
	}
	g = n
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	o = *(*int32)(unsafe.Add(a, uint32(y)))
	if base.B2i32(o == 25515568)|base.B2i32(o == 25515592) != 0 {
		h = g
		goto b
	}
a:
	h = 0
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(f+e<<3+16)))
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	if l != 0 {
		g = l
		goto f
	}
	goto a
	goto a
}
func Fn6919(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, q, j, c, g, k, r, h, l, f, n, o, s, i, p int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(d)+16))
		if e != 0 {
			q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
			j = int32(1) << (uint(32-q) % 32)
			c = e + j<<2
			g = e
			k = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				r = *(*int32)(unsafe.Add(b, uint32(g)))
				if uint32(r) < 2 {
				} else {
					h = *(*int32)(unsafe.Add(b, uint32(c)+8))
					l = *(*int32)(unsafe.Add(b, uint32(c)+12))
					if l != 0 {
						f = h
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							n = *(*int32)(unsafe.Add(b, uint32(f)))
							*(*int32)(unsafe.Add(b, uint32(f))) = 0
							if n != 0 {
								m.StepsLeft = a - 1
								Fn1062(m, n)
								b = m.M
								a = m.StepsLeft
							} else {
							}
							o = f + 4
							if uint32(o) < uint32(h+l<<2) {
								f = o
								continue
							}
							break
							break
						}
						s = *(*int32)(unsafe.Add(b, uint32(c)+8))
						i = s
					} else {
						i = h
					}
					if i == 4 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, i)
						b = m.M
						a = m.StepsLeft
					}
				}
				p = k + 1
				if p != j {
					c = c + 20
					g = g + 4
					k = p
					continue
				}
				break
				break
			}
			m.StepsLeft = a - 1
			Fn1062(m, e)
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
	m.StepsLeft = a
	return
}
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, c, j, d, p, e, q, f, k, g, r, l, n, o int32
	var h int64
	if 268435453 < uint32(l1) {
		goto a
	}
	i = int32(uint32(l1) >> 3)
	if uint32(i) <= uint32(l2) {
		goto c
	}
	c = i - l2
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = j - 16
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(p) < uint32(c) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if q&128 == 0 {
		goto d
	}
	if e == 0 {
		goto a
	}
	f = j
	k = e
	g = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int64)(unsafe.Add(b, uint32(f)))
	r = base.B2i32(h&-4294967296 == -506806140928)
	if r&base.B2i32(base.I32_wrap_i64(h) != 1) != 0 {
		goto f
	}
	if h&-4294967296 == -506806140928 {
		n = g
		goto b
	}
	l = g - 1
	if l != 0 {
		n = l
		goto b
	}
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, _consts[12])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a
	return base.B2i32(uint32(e) < uint32(c))
a:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a
	return 0
b:
	o = k - 1
	if o != 0 {
		f = f + 8
		k = o
		g = n
		goto e
	}
	goto a
	goto a
}
func Fn7035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var s, c, t, k, u, l, v, n, o, g, w, b, h, i, x, p int32
	var q, y, z, r, A, B, C, D, E, F, G, e, H, I, J, K int32
	var L, N, f, O, j, P int64
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(t+56)))
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(L)
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = c + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int64)(unsafe.Add(a, uint32(v+48)))
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(N)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	n = 16
	o = c + n
	if l1 != 0 {
		g = l2 + n
	} else {
		g = 8637704
	}
	w = m.G0
	b = w - 96
	m.G0 = b
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if base.I32_wrap_i64(f)&h != 0 {
		e = h
	} else {
		if base.B2i32(f&8 == 0) == 0 {
			if f&16 != 0 {
				e = h
			} else {
				*(*int64)(unsafe.Add(a, uint32(i+16))) = f&4294967278 | -541165879280
				m.StepsLeft = d - 1
				x = Fn1950(m, l0, o, g, 2, 25355320)
				a = m.M
				d = m.StepsLeft
				e = x
			}
		} else {
			p = 32
			O = *(*int64)(unsafe.Add(a, uint32(i+p)))
			q = l0 + 52
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
			y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
			j = -523986010112
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
			z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362028
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
			r = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(r)
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
			P = *(*int64)(unsafe.Add(a, uint32(g)))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
			m.StepsLeft = d - 1
			A = Fn5157(m, l0, b+p, 8637704, b+40, b+16, r)
			a = m.M
			d = m.StepsLeft
			B = *(*int32)(unsafe.Add(a, uint32(b)+60))
			C = *(*int32)(unsafe.Add(a, uint32(b)+64))
			*(*int32)(unsafe.Add(a, uint32(B))) = C
			D = *(*int32)(unsafe.Add(a, uint32(b)+8))
			E = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(D))) = E
			F = *(*int32)(unsafe.Add(a, uint32(b)+24))
			G = *(*int32)(unsafe.Add(a, uint32(b)+28))
			*(*int32)(unsafe.Add(a, uint32(F))) = G
			e = A
		}
	}
	m.G0 = b + 96
	if e != 0 {
		*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	} else {
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	m.G0 = c + 32
	m.StepsLeft = d
	return e
}
func Fn7041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, s, o, j, k, g, t, d, l, u, e, h, n, p, v, w int32
	var x, q, i, f, r, y int32
	_ = x
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if c != 0 {
		goto c
	}
	o = 0
d:
	j = o << 2
	k = c + j
	g = k + j
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1 < uint32(t) {
		e = k
		h = c
		goto a
	}
	d = c + 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = d + j
	if uint32(g) <= uint32(l) {
		e = l
		h = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(u) < 2 {
		d = d + 4
		goto f
	}
	e = l
	h = d
a:
	if e != g {
		goto g
	}
b:
	m.StepsLeft = a
	return
c:
	o = int32(1) << (uint(32-s) % 32)
	goto d
e:
	e = k
	h = 0
	goto a
g:
	n = e
	p = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l1, n, 8413402)
	b = m.M
	a = m.StepsLeft
	q = 4
	i = p + q
	f = n + q
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(f) {
		goto j
	}
	r = 4
	y = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(y) < 2 {
		i = i + r
		f = f + r
		goto i
	}
j:
	if f != g {
		n = f
		p = i
		goto h
	}
	goto b
	goto b
}
func Fn7111(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, d, f, j, k, l, n, g, o, p, q, r, h, e int32
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto a
	}
	f = 1
	switch d&(d<<(uint(f)%32)^-1)&3 - f {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = c - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, l2)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		goto d
	}
	g = 0
e:
	e = g
f:
	if d == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d & -4
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+12, l2)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto g
	}
	h = 0
h:
	e = h
	goto f
c:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = n
	goto e
g:
	h = r | 2
	goto h
}
func Fn7169(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, f, n, o, p, q, r, s, t, u, h, v, w int32
	var d, e, i, x, j, y int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == l {
		goto a
	}
	f = g
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	if n == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, f, 8487296)
	a = m.M
	b = m.StepsLeft
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(t)
	if s != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = u + h
	e = v + h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if uint32(w) <= uint32(d) {
		goto e
	}
	i = 4
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(x) < 2 {
		d = d + i
		e = e + i
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn7169(m, l0)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != y {
		f = j
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(p)
	m.StepsLeft = b
	return
}
func Fn7171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, e, d, i, f, j, k, l, n, o, g, p, q, r int32
	var s int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2 + e
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(base.B2i32(s == -506806140923))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	f = *(*int32)(unsafe.Add(a, uint32(d+56)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	if j&128 == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(d+32)))
		g = int32(uint32(k) >> 1)
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(d+32)))
		n = *(*int32)(unsafe.Add(a, uint32(f)+96))
		o = *(*int32)(unsafe.Add(a, uint32(n)+372))
		g = (l - o) >> 2
	}
	m.StepsLeft = c - 1
	p = Fn7176(m, f, l0, g, b+20)
	a = m.M
	c = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	m.G0 = b + 32
	m.StepsLeft = c
	return p
}
func Fn7187(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, c, f, g, h, i, j, k, e int32
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	f = c + 8
	m.StepsLeft = b - 1
	g = Fn6707(m, l0, 8523187, 4, f)
	a = m.M
	b = m.StepsLeft
	if g == d {
		e = d
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		m.StepsLeft = b - 1
		h = Fn6707(m, l0, 8514814, 5, f)
		a = m.M
		b = m.StepsLeft
		if h == 0 {
			e = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
			m.StepsLeft = b - 1
			i = Fn6707(m, l0, 8396298, 6, f)
			a = m.M
			b = m.StepsLeft
			if i == 0 {
				e = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
				*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
				m.StepsLeft = b - 1
				j = Fn6707(m, l0, 8497014, 3, f)
				a = m.M
				b = m.StepsLeft
				if j == 0 {
					e = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j
					*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
					m.StepsLeft = b - 1
					k = Fn6707(m, l0, 8508224, 4, f)
					a = m.M
					b = m.StepsLeft
					if k == 0 {
						e = d
					} else {
						*(*int32)(unsafe.Add(a, uint32(l1)+56)) = k
						e = 1
					}
				}
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn7298(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, l, n, o, r, e, g, s, t, d, p, u, v int32
	var w, x, y, q, z, A, f, h, B, C int32
	_ = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25519956
	c = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(c))) = 25519988
	i = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if i != 24 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if j != 4 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if k != 4 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l != 4 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n != 4 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != 4 {
		goto n
	}
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if r != 0 {
		goto a
	}
	e = l0 + 40
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == e {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto b
	}
	p = 1
	u = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+4)), base.Ui32(p)))
	if u != p {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25455728
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y == 1 {
		goto p
	}
q:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if A != 0 {
		goto c
	}
	f = l0 + 12
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == f {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
c:
	m.StepsLeft = b
	return l0
d:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto e
f:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto o
r:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
p:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(q)+88))
	if z == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5417(m, l0, q+88)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn7299(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, c, d, l, n int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25519988
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e != 24 {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if k != 0 {
	} else {
		c = l0 + 4
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if d == c {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(l))) = d
			n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn7300(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, k, l, n, q, e, f, r, s, d, o, t, u int32
	var v, w, x, p, y, z, g, A, B int32
	_ = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25519956
	c = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(c))) = 25519988
	h = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if h != 24 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if i != 4 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if j != 4 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if k != 4 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l != 4 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 4 {
		goto n
	}
o:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if q != 0 {
		goto a
	}
	e = l0 + 40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == e {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto b
	}
	o = 1
	t = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+4)), base.Ui32(o)))
	if t != o {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25455728
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if x == 1 {
		goto p
	}
q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if z != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == l0+12 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
c:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
f:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto o
r:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if y == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5417(m, l0, p+88)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, c, u, k, l, v, n, o, p, g, w, b, h, i, x, q int32
	var r, y, z, s, A, B, C, D, E, F, G, e, H, I, J, K int32
	var L, f, N, j, O int64
	t = m.G0
	c = t - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(u+48)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = c + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	L = *(*int64)(unsafe.Add(a, uint32(k+24)))
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	o = 16
	p = c + o
	if l1 != 0 {
		g = l2 + o
	} else {
		g = 8637704
	}
	w = m.G0
	b = w - 96
	m.G0 = b
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if base.I32_wrap_i64(f)&h != 0 {
		e = h
	} else {
		if base.B2i32(f&8 == 0) == 0 {
			if f&16 != 0 {
				e = h
			} else {
				*(*int64)(unsafe.Add(a, uint32(i+16))) = f&4294967278 | -541165879280
				m.StepsLeft = d - 1
				x = Fn1950(m, l0, p, g, 2, 25355320)
				a = m.M
				d = m.StepsLeft
				e = x
			}
		} else {
			q = 32
			N = *(*int64)(unsafe.Add(a, uint32(i+q)))
			r = l0 + 52
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
			y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
			j = -523986010112
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
			z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362028
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
			s = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(s)
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
			O = *(*int64)(unsafe.Add(a, uint32(g)))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
			m.StepsLeft = d - 1
			A = Fn5157(m, l0, b+q, 8637704, b+40, b+16, s)
			a = m.M
			d = m.StepsLeft
			B = *(*int32)(unsafe.Add(a, uint32(b)+60))
			C = *(*int32)(unsafe.Add(a, uint32(b)+64))
			*(*int32)(unsafe.Add(a, uint32(B))) = C
			D = *(*int32)(unsafe.Add(a, uint32(b)+8))
			E = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(D))) = E
			F = *(*int32)(unsafe.Add(a, uint32(b)+24))
			G = *(*int32)(unsafe.Add(a, uint32(b)+28))
			*(*int32)(unsafe.Add(a, uint32(F))) = G
			e = A
		}
	}
	m.G0 = b + 96
	if e != 0 {
		*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	} else {
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	m.G0 = c + 32
	m.StepsLeft = d
	return e
}
func Fn7369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, j, f, i, c, d, k, g, l, n, o, p, q, r, s, t int32
	var u, v, w, e, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(l1) < uint32(h) {
		goto c
	}
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	m.StepsLeft = b - 1
	x = Fn10873(m, 8584077, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = x
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = j + l1<<3
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if c == 0 {
		goto a
	}
	d = c & -1048576
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+32))
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if l == 0 {
		goto a
	}
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(n)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if o == 1 {
		goto d
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	v = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, t, c, v)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+68))
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if q != s {
		goto a
	}
	goto b
	goto b
}
func Fn7373(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, f, n, o, p, q, r, s, t, u, h, v, w int32
	var d, e, i, x, j, y int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == l {
		goto a
	}
	f = g
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	if n == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, f, 8487296)
	a = m.M
	b = m.StepsLeft
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(t)
	if s != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = u + h
	e = v + h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if uint32(w) <= uint32(d) {
		goto e
	}
	i = 4
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(x) < 2 {
		d = d + i
		e = e + i
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn7373(m, l0)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != y {
		f = j
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(p)
	m.StepsLeft = b
	return
}
func Fn7389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, S, u, c, f, T, d, v, i, U, w, V, W, X, Y, Z int32
	var aa, x, y, ab, ac, j, z, ad, ae, af, A, ag, k, B, ah, e int32
	var C, l, ai, D, aj, ak, al, am, an, ao, E, F, ap, aq, n, G int32
	var ar, as, at, H, au, o, I, av, aw, p, J, ax, ay, az, K, aA int32
	var L, aB, r, aC, g, N, aD, q, aE int32
	var O, aF, s, P, Q, aG, t, R int64
	h = 0
	S = m.G0
	u = 32
	c = S - u
	m.G0 = c
	O = 252
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 510
	f = c + 24
	T = m.G0
	d = T - u
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if v != 0 {
		goto h
	}
f:
	B = 0
	m.StepsLeft = b - 1
	Fn10874(m, B, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = 0
	aD = m.G0
	q = aD - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	m.StepsLeft = b - 1
	aE = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = aE
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
j:
	if k == 0 {
		g = h
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 510
	ah = m.G0
	e = ah - 32
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if C != 0 {
		goto k
	}
g:
	I = 0
	m.StepsLeft = b - 1
	Fn10874(m, I, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto j
c:
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	if s&510 == 256 {
		k = 1
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(c+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if z == 0 {
		goto l
	}
	A = z
m:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	m.StepsLeft = b - 1
	ag = Fn7388(m, j, ac, A, d+8, d)
	a = m.M
	b = m.StepsLeft
	k = ag
	goto b
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	w = U + v<<4
	V = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if i == V {
		goto n
	}
	if i == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int64)(unsafe.Add(a, uint32(aa+i<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aF
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x - 1
	goto c
o:
	if i != 0 {
		goto p
	}
	y = 8485692
q:
	m.StepsLeft = b - 1
	ab = Fn7124(m, l0, y)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto c
	}
	k = 0
	goto b
n:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w-4))))
	if W != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 256
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Y+1) <= uint32(X) {
		goto c
	}
	m.StepsLeft = b - 1
	Z = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto c
	}
	k = 0
	goto b
p:
	y = 8484990
	goto q
l:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	A = ad + ae - af
	goto m
r:
	if o == 0 {
		g = h
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn7409(m, l0, l3, l1)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		g = h
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l3 != aw {
		goto s
	}
t:
	L = 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = aB + L
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	if r == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(aC+r<<3-8))) = 254
	g = L
	goto a
d:
	m.G0 = e + 32
	goto r
e:
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	if t&510 == 256 {
		o = 1
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if G == 0 {
		goto u
	}
	H = G
v:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = R
	m.StepsLeft = b - 1
	au = Fn7388(m, n, aq, H, e+8, e)
	a = m.M
	b = m.StepsLeft
	o = au
	goto d
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	D = ai + C<<4
	aj = *(*int32)(unsafe.Add(a, uint32(D-8)))
	if l == aj {
		goto w
	}
	if l == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int64)(unsafe.Add(a, uint32(ao+l<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aG
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E - 1
	goto e
x:
	if l != 0 {
		goto y
	}
	F = 8485692
z:
	m.StepsLeft = b - 1
	ap = Fn7124(m, l0, F)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto e
	}
	o = 0
	goto d
w:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D-4))))
	if ak != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 256
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(am+1) <= uint32(al) {
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto e
	}
	o = 0
	goto d
y:
	F = 8484990
	goto z
u:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	H = ar + as - at
	goto v
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if J != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+8))
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	K = ax + ay - az
B:
	m.StepsLeft = b - 1
	aA = Fn7050(m, p, K, 8412920)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		g = h
		goto a
	}
	goto t
A:
	K = J
	goto B
}
func Fn7393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, R, v, c, f, S, d, w, j, T, x, U, V, W, X, Y int32
	var Z, y, z, aa, ab, k, A, ac, ad, ae, B, af, l, C, ag, e int32
	var D, n, ah, E, ai, aj, ak, al, am, an, F, G, ao, ap, o, H int32
	var aq, ar, as, I, at, p, J, au, av, q, K, aw, ax, ay, L, az int32
	var N, aA, s, aB, g, O, aC, r, aD int32
	var h, aE, t, P, aF, u, Q int64
	i = 0
	R = m.G0
	v = 32
	c = R - v
	m.G0 = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 510
	f = c + 24
	S = m.G0
	d = S - v
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if w != 0 {
		goto h
	}
f:
	C = 0
	m.StepsLeft = b - 1
	Fn10874(m, C, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	O = 0
	aC = m.G0
	r = aC - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	m.StepsLeft = b - 1
	aD = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = aD
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
j:
	if l == 0 {
		g = i
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 510
	ag = m.G0
	e = ag - 32
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if D != 0 {
		goto k
	}
g:
	J = 0
	m.StepsLeft = b - 1
	Fn10874(m, J, J)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto j
c:
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	if t&510 == 256 {
		l = 1
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(c+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if A == 0 {
		goto l
	}
	B = A
m:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	m.StepsLeft = b - 1
	af = Fn7388(m, k, ab, B, d+8, d)
	a = m.M
	b = m.StepsLeft
	l = af
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	x = T + w<<4
	U = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if j == U {
		goto n
	}
	if j == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int64)(unsafe.Add(a, uint32(Z+j<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aE
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y - 1
	goto c
o:
	if j != 0 {
		goto p
	}
	z = 8485692
q:
	m.StepsLeft = b - 1
	aa = Fn7124(m, l0, z)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto c
	}
	l = 0
	goto b
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x-4))))
	if V != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 256
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(X+1) <= uint32(W) {
		goto c
	}
	m.StepsLeft = b - 1
	Y = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto c
	}
	l = 0
	goto b
p:
	z = 8484990
	goto q
l:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	B = ac + ad - ae
	goto m
r:
	if p == 0 {
		g = i
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn7409(m, l0, l3, l1)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		g = i
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l3 != av {
		goto s
	}
t:
	N = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = aA + N
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	if s == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(aB+s<<3-8))) = h
	g = N
	goto a
d:
	m.G0 = e + 32
	goto r
e:
	u = *(*int64)(unsafe.Add(a, uint32(f)))
	if u&510 == 256 {
		p = 1
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if H == 0 {
		goto u
	}
	I = H
v:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	m.StepsLeft = b - 1
	at = Fn7388(m, o, ap, I, e+8, e)
	a = m.M
	b = m.StepsLeft
	p = at
	goto d
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	E = ah + D<<4
	ai = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if n == ai {
		goto w
	}
	if n == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int64)(unsafe.Add(a, uint32(an+n<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aF
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F - 1
	goto e
x:
	if n != 0 {
		goto y
	}
	G = 8485692
z:
	m.StepsLeft = b - 1
	ao = Fn7124(m, l0, G)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto e
	}
	p = 0
	goto d
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E-4))))
	if aj != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 256
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(al+1) <= uint32(ak) {
		goto e
	}
	m.StepsLeft = b - 1
	am = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto e
	}
	p = 0
	goto d
y:
	G = 8484990
	goto z
u:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+8))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	I = aq + ar - as
	goto v
s:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if K != 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	L = aw + ax - ay
B:
	m.StepsLeft = b - 1
	az = Fn7050(m, q, L, 8412920)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		g = i
		goto a
	}
	goto t
A:
	L = K
	goto B
}
func Fn7423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, o, p, g, e, q, r, s, h, c, t, u, i, j, k int32
	var v, l, w, d, x int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == n {
		goto b
	}
	g = f
c:
	e = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if e != 0 {
		goto d
	}
	l = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	x = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = x
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	o = Fn7069(m, l0)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = p
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 20
	c = s + e*h
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c-16))) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c-12))) = u
	i = c - h
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(c-4))) = r
	*(*int32)(unsafe.Add(a, uint32(c-8))) = q
	m.StepsLeft = b
	return 1
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, int32(1), v, k)
	goto a
}
func Fn7482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, S, T, U, V, W, X, Y, Z, g, t, aa, ab, u int32
	var v, k, w, x, y, z, ac, h, i, j, A, l, ad, d, e, B int32
	var C, n, ae, D, af, o, E, ag, F, p, ah, G, H, I, J, q int32
	var ai, K, aj, L, N, O, f, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, r, P, s int32
	_ = as
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	g = Fn10791(m, S, U, W, X, Y, Z, c+12)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 15 {
		goto g
	}
	r = t
h:
	if r == 7 {
		goto i
	}
	P = 5
j:
	if 0 < r {
		s = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	s = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(g) <= uint32(aa) {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = g - ab
	if u != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == l0+16 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto n
	}
	if 536870911 < uint32(i) {
		goto b
	}
	j = 1
	A = i << 2
	d = i<<(uint(j)%32) | base.B2i32(uint32(j) < uint32(j<<(uint(0-base.I32_clz(A-j))%32)-A))
	e = h
c:
	if l0+16 == e {
		goto o
	}
	H = 1
	I = d << (uint(H) % 32)
	m.StepsLeft = b - 1
	J = Fn1064(m, e, I)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		N = J
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 == 0 {
		goto p
	}
	K = q & -2
	aj = *(*int32)(unsafe.Add(a, uint32(K)+112))
	m.StepsLeft = b - 1
	L = Fn5610(m, aj, 2, I, e, K)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		N = L
		goto e
	}
	f = 0
a:
	if f == 0 {
		s = 3
		goto d
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	as = Fn10791(m, al, an, ap, aq, ar, g, c+12)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = at
	goto h
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&1 != 0 {
		goto q
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+74)) = uint8(ad)
	f = 0
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = v + u
	if base.B2i32(uint32(k) < uint32(v))|base.B2i32(536870911 < uint32(k)) != 0 {
		goto b
	}
	w = 0
	x = 1
	y = (w - base.I32_clz(k<<(uint(x)%32)-x)) & 31
	if y == w {
		goto b
	}
	z = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = int32(uint32(z<<(uint(y)%32)) >> (uint(z) % 32))
	e = ac
	goto c
m:
	d = 64
	e = h
	goto c
n:
	d = 1
	e = h
	goto c
q:
	m.StepsLeft = b - 1
	Fn6732(m, l&-2)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto a
f:
	f = O
	goto a
o:
	B = d << 1
	m.StepsLeft = b - 1
	C = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto r
	}
	F = e
	p = C
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = ah << 1
	if G != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	f = 1
	goto a
r:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&1 == 0 {
		goto v
	}
	D = n & -2
	af = *(*int32)(unsafe.Add(a, uint32(D)+112))
	o = 0
	m.StepsLeft = b - 1
	E = Fn5610(m, af, o, B, o, D)
	a = m.M
	b = m.StepsLeft
	if E == o {
		O = 0
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = ag
	p = E
	goto s
v:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+73)) = uint8(ae)
	f = 0
	goto a
t:
	base.MemoryCopy(m, p, F, G)
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	O = H
	goto f
p:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(ai)
	f = 0
	goto a
i:
	P = 3
	goto j
}
func Fn7509(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, i, b, j, k, f, l, n, g, o, p, q, h, r, e, s int32
	var t int32
	var u int64
	var v float64
	d = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int64)(unsafe.Add(a, uint32(j-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(u)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	f = b + 28
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n != 0 {
		g = l
	} else {
		g = 8637704
	}
	m.StepsLeft = c - 1
	o = Fn7507(m, l0, 8517445, f, g, b)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		e = d
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.StepsLeft = c - 1
		h = Fn7460(m, l0, f, q)
		a = m.M
		c = m.StepsLeft
		if h == 0 {
			e = d
		} else {
			v = *(*float64)(unsafe.Add(a, uint32(b)))
			m.StepsLeft = c - 1
			r = Fn7508(m, l0, h, v, 0, p-16)
			a = m.M
			c = m.StepsLeft
			e = r
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	m.G0 = b + 32
	m.StepsLeft = c
	return e
}
func Fn7517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, X, F, Y, e, f, r, G, s, Z, g, t, h, u int32
	var aa, i, H, ab, I, ac, v, j, J, k, l, K, L, w, ad, n int32
	var N, ae, O, af, x, y, ag, o, p, P, Q, R, ah, S, z, A int32
	var c, ai, T, U, B, aj, V, C, W, ak, q, al int32
	var am, an, ao, ap int64
	if l4&255 == 0 {
		goto g
	}
	switch l3 {
	case 0:
		goto h
	case 1:
		D = 8422652
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8585609
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b
	return 1
c:
	d = 0
	m.StepsLeft = b - 1
	E = Fn5977(m, l0, D, 7, d)
	a = m.M
	b = m.StepsLeft
	if E == d {
		C = d
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if F == Y {
		goto i
	}
	T = F
j:
	U = 1
	B = T + U
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	if B == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = aj + B<<4
	*(*int32)(unsafe.Add(a, uint32(V-8))) = X
	*(*int64)(unsafe.Add(a, uint32(V-16))) = base.I64_extend_i32_u(E) | -489626271744
	C = U
d:
	m.StepsLeft = b
	return C
h:
	D = 8534085
	goto c
k:
	W = 0
	ak = m.G0
	q = ak - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	m.StepsLeft = b - 1
	al = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = al
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == l1+24 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto m
	}
	if uint32(f) <= 67108863 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s&1 != 0 {
		goto o
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+74)) = uint8(Z)
	c = 0
a:
	if c == 0 {
		C = d
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = ai
	goto j
b:
	t = g << 4
	m.StepsLeft = b - 1
	h = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	if l1+24 == e {
		goto p
	}
	if h == 0 {
		goto q
	}
	x = e
	y = h
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag == 0 {
		goto s
	}
	o = y
	p = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ap
	P = 16
	Q = p + P
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(Q) < uint32(R+ah<<4) {
		o = o + P
		p = Q
		goto t
	}
	S = R
u:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	z = y
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	A = 1
f:
	c = A
	goto a
l:
	g = 16
	goto b
m:
	g = 1
	goto b
n:
	r = 1
	G = f << 5
	g = f<<(uint(r)%32) | base.B2i32(15 < uint32(r<<(uint(0-base.I32_clz(G-r))%32)-G))
	goto b
o:
	m.StepsLeft = b - 1
	Fn6732(m, s&-2)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
p:
	if h == 0 {
		goto v
	}
	v = e
	j = h
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		z = j
		goto e
	}
	k = j
	l = v
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = an
	K = 16
	L = l + K
	if uint32(L) < uint32(v+J<<4) {
		k = k + K
		l = L
		goto x
	}
	z = j
	goto e
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u&1 == 0 {
		goto y
	}
	i = 0
	H = u & -2
	ab = *(*int32)(unsafe.Add(a, uint32(H)+112))
	m.StepsLeft = b - 1
	I = Fn5610(m, ab, i, t, i, H)
	a = m.M
	b = m.StepsLeft
	if I == i {
		A = i
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = ac
	j = I
	goto w
y:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+73)) = uint8(aa)
	c = 0
	goto a
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w&1 == 0 {
		goto z
	}
	n = 0
	N = w & -2
	ae = *(*int32)(unsafe.Add(a, uint32(N)+112))
	m.StepsLeft = b - 1
	O = Fn5610(m, ae, n, t, n, N)
	a = m.M
	b = m.StepsLeft
	if O == n {
		A = n
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = af
	y = O
	goto r
z:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+73)) = uint8(ad)
	c = 0
	goto a
s:
	S = x
	goto u
}
func Fn7601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, G, s, t, e, H, k, I, d, J, u, v, h, K, l int32
	var w, L, f, i, N, n, O, P, Q, R, S, T, U, V, W, x int32
	var X, y, Y, o, p, q, r, z, Z, aa, A, B, C, D, ab, j int32
	var ac, ad, E int32
	var F int64
	g = m.G0
	c = g + -64
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + -56
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25380808
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | 1
	s = g + -32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if l1 != 0 {
		goto c
	}
	t = 8637704
d:
	e = g + -48
	m.StepsLeft = b - 1
	H = Fn7583(m, l0, t, e)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto e
	}
	j = 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25380808
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s != E {
		goto g
	}
h:
	if j != 0 {
		goto i
	}
j:
	m.G0 = c - -64
	m.StepsLeft = b
	return base.B2i32(j != 0)
c:
	t = l2 + 16
	goto d
e:
	k = 0
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	d = Fn1181(m, l0, I, k, k)
	a = m.M
	b = m.StepsLeft
	if d == k {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = J - 16
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(h) < uint32(v) {
		goto k
	}
	y = u
l:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y == 0 {
		goto b
	}
	o = 0
	p = o
	q = o
	r = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(z-16)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aa+p)))
	*(*int64)(unsafe.Add(a, uint32(z+q))) = base.I64_extend_i32_u(A) | -489626271744
	B = *(*int32)(unsafe.Add(a, uint32(A&-1048576)))
	if B != 0 {
		goto n
	}
o:
	D = r + 1
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(D) < uint32(ab) {
		p = p + 4
		q = q + 8
		r = D
		goto m
	}
b:
	j = d
	goto f
k:
	K = m.G1
	l = h << 3
	w = v - h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int64)(unsafe.Add(a, uint32(L+l)))
	if uint64(F) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(F)
	i = f & -1048576
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if O == 0 {
		goto a
	}
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(P)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if Q == 1 {
		goto q
	}
r:
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, U, f, W)
	a = m.M
	b = m.StepsLeft
a:
	x = w - 1
	if x != 0 {
		l = l + 8
		w = x
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = X - 16
	goto l
q:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	T = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if S != T {
		goto a
	}
	goto r
n:
	C = 1
	m.StepsLeft = b - 1
	Fn1174(m, B, d, C, r+int32(uint32(Z)>>21), C)
	a = m.M
	b = m.StepsLeft
	goto o
g:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(j) | -498216206336
	goto j
}
func Fn7748(m *base.Module, l0 int32, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v int64
	var d, w, i, e, f, x, y, j, k, l, n, o, z, A, B, p int32
	var C, g, c, h, D, I, q, r, s, E, F, G, t, H, u, J int32
	var K, L int32
	v = int64(uint64(l1) >> 32)
	d = base.I32_wrap_i64(v)
	w = base.I32_wrap_i64(l1)
	i = 45
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(uint32(i) >> 1)
	x = f<<2 + e
	y = *(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[67])))
	m.StepsLeft = a - 1
	j = Fn1018(m, y)
	b = m.M
	a = m.StepsLeft
	if uint32(d) < uint32(j) {
		goto g
	}
	k = j
h:
	l = 0
	if k == l {
		g = l
		goto a
	}
	n = y
	o = w
	z = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if A == B {
		goto j
	}
	g = A - B
a:
	if g == 0 {
		goto k
	}
	if g < 0 {
		goto b
	}
	c = e
	h = f
c:
	if h != 0 {
		i = h
		e = c
		goto f
	}
	if c == 180 {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[67])))
	m.StepsLeft = a - 1
	I = Fn1018(m, D)
	b = m.M
	a = m.StepsLeft
	if I != d {
		goto d
	}
	q = 0
	if d == q {
		u = q
		goto e
	}
	r = w
	s = D
	E = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if F == G {
		goto m
	}
	u = F - G
e:
	if u == 0 {
		goto n
	}
d:
	J = 0
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(J)
	m.StepsLeft = a
	return
b:
	c = x + 4
	h = i + (f ^ -1)
	goto c
g:
	k = d
	goto h
j:
	p = 1
	C = z - p
	if C != 0 {
		n = n + p
		o = o + p
		z = C
		goto i
	}
	g = l
	goto a
k:
	if uint64(base.I64_extend_i32_u(j)) < uint64(v) {
		goto b
	}
	c = e
	h = f
	goto c
n:
	K = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(K)
	L = int32(uint32(c) >> 2)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(L)
	m.StepsLeft = a
	return
m:
	t = 1
	H = E - t
	if H != 0 {
		r = r + t
		s = s + t
		E = H
		goto l
	}
	u = q
	goto e
}
func Fn7858(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var h, b, e, i, j, c, k int64
	var f, o, g, l, n int32
	if base.B2i32(l3 <= -104249991375)|base.B2i32(104249991375 <= l3) != 0 {
		goto b
	}
	h = l3 * 86400
	b = l1 + h
	f = base.B2i32(h < 0) ^ base.B2i32(b < l1)
	if 1000000000 <= l2 {
		goto c
	}
	if f != 0 {
		goto a
	}
	g = l2
	c = b
d:
	k = -9007199254740992
	if c == k {
		goto e
	}
	l = base.B2i32(k < c)
f:
	if l != 0 {
		goto g
	}
	n = 0
h:
	if n != 0 {
		*(*int32)(unsafe.Add(d, uint32(l4)+8)) = g
		*(*int64)(unsafe.Add(d, uint32(l4))) = c
		m.StepsLeft = a
		return 1
	}
b:
	m.StepsLeft = a - 1
	Fn11038(m, l0, 739, 0, 1)
	d = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(d, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = b + 1
	o = base.B2i32(e < b)
	if f|o != 0 {
		goto a
	}
	if e < b {
		goto i
	}
	i = e
j:
	if f != 0 {
		goto k
	}
	j = i
l:
	g = l2 - 1000000000
	c = j
	goto d
i:
	i = 0
	goto j
k:
	j = 1
	goto l
e:
	l = g
	goto f
g:
	n = base.B2i32(c <= 9007199254740991)
	goto h
}
func Fn7864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, f, g, h, i, j, k, l, n int32
	var o, e, p int64
	_, _ = h, n
	d = m.G0
	b = d + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = c - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, 8425647)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8500635
	o = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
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
		p = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == p {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = c - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+48, 8425669)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn7908(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, k, c int32
	var d, f, g, h, i int64
	var a, j float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = *(*int32)(unsafe.Add(b, uint32(e-8)))
	d = *(*int64)(unsafe.Add(b, uint32(k - -64)))
	if uint64(d) < 18446743528248705024 {
		a = base.F64_reinterpret_i64(d)
	} else {
		a = base.F64_convert_i32_s(base.I32_wrap_i64(d))
	}
	f = base.I64_reinterpret_f64(a)
	g = f & 9223372036854775807
	h = 9218868437227405312
	c = 0
	if base.B2i32(f == int64(-9223372036854775807-1))|base.B2i32(g == h)|base.B2i32(uint64(h) < uint64(g))|base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == c)|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == c)|base.F64_ne(a, base.F64_trunc(a))) == c {
		i = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a)) | -541165879296
	} else {
		if base.F64_ne(a, a) != 0 {
			j = math.Float64frombits(uint64(0x7ff8000000000000))
		} else {
			j = a
		}
		i = base.I64_reinterpret_f64(j)
	}
	*(*int64)(unsafe.Add(b, uint32(e-16))) = i
	return 1
}
func Fn7923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var i, p, a, j, q, k, d, l, n, e, o, f int32
	var g, h int64
	i = 0
	p = m.G0
	a = p - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 0
	if l1 != 0 {
		j = l2 + 16
	} else {
		j = 8637704
	}
	m.StepsLeft = c - 1
	q = Fn7920(m, l0, j, a+16)
	b = m.M
	c = m.StepsLeft
	if q == 0 {
		f = i
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 0
		*(*int64)(unsafe.Add(b, uint32(a))) = 0
		if uint32(l1) <= 1 {
			k = 8637704
		} else {
			k = l2 + 24
		}
		m.StepsLeft = c - 1
		d = Fn7920(m, l0, k, a)
		b = m.M
		c = m.StepsLeft
		if d == 0 {
			f = d
		} else {
			l = *(*int32)(unsafe.Add(b, uint32(a)+24))
			n = *(*int32)(unsafe.Add(b, uint32(a)+8))
			g = *(*int64)(unsafe.Add(b, uint32(a)+16))
			h = *(*int64)(unsafe.Add(b, uint32(a)))
			if g == h {
				e = base.B2i32(n < l) - base.B2i32(l < n)
			} else {
				e = base.B2i32(h < g) - base.B2i32(g < h)
			}
			o = 0
			*(*int64)(unsafe.Add(b, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(o < e)-base.B2i32(e < o)) | -541165879296
			f = d
		}
	}
	m.G0 = a + 32
	m.StepsLeft = c
	return f
}
func Fn7952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, t, b, u, l, n, d, v, w, e, f, o, p, q, x, y int32
	var i, z, g, A, B, C, r, h, j, D, E int32
	var s, F int64
	k = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if l1 != 0 {
		goto e
	}
	l = 8637704
f:
	if uint32(l1) <= 1 {
		goto g
	}
	n = l2 + 24
h:
	d = b + 24
	m.StepsLeft = c - 1
	v = Fn7953(m, l0, l, n, d)
	a = m.M
	c = m.StepsLeft
	if v == 0 {
		j = k
		goto c
	}
	w = m.G0
	e = w - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(f+271820) < 547580 {
		goto a
	}
	if f < 0 {
		goto i
	}
	if f != 275760 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p == 9 {
		goto j
	}
	q = base.B2i32(p < 10)
k:
	if q != 0 {
		goto a
	}
b:
	r = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 753, r)
	a = m.M
	c = m.StepsLeft
	h = r
d:
	m.G0 = e + 16
	if h == 0 {
		j = k
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h) | -498216206336
	j = 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	m.G0 = b + 48
	m.StepsLeft = c
	return j
e:
	l = l2 + 16
	goto f
g:
	n = 8637704
	goto h
a:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = c - 1
	g = Fn6851(m, l0, 25536320, 8637760, e)
	a = m.M
	c = m.StepsLeft
	if g == i {
		h = i
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g+16))) = base.I64_extend_i32_u(A|(B<<8|C<<12)) | -541165879296
	F = *(*int64)(unsafe.Add(a, uint32(b+40)))
	*(*int64)(unsafe.Add(a, uint32(g+24))) = F
	h = g
	goto d
j:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 14 <= y {
		goto b
	}
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x <= 18 {
		goto b
	}
	goto a
i:
	if f != -271821 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == 4 {
		goto l
	}
	q = base.B2i32(3 < o)
	goto k
}
func Fn8100(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, b, u, k, l, v, n, i, o, c, w, e, g, p, q, r int32
	var x, y, j, z, h, A, B, C, s, f, D, E, F int32
	var G, H int64
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 8
	l = *(*int32)(unsafe.Add(a, uint32(u-k)))
	G = *(*int64)(unsafe.Add(a, uint32(l+32)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	n = 16
	i = *(*int32)(unsafe.Add(a, uint32(l+n)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i & 255
	o = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(i)>>(uint(k)%32)) & 15
	c = b + o
	w = m.G0
	e = w - n
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(g+271820) < 547580 {
		goto a
	}
	if g < 0 {
		goto d
	}
	if g != 275760 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 9 {
		goto e
	}
	r = base.B2i32(q < 10)
f:
	if r != 0 {
		goto a
	}
b:
	s = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 753, s)
	a = m.M
	d = m.StepsLeft
	f = s
c:
	m.G0 = e + 16
	if f != 0 {
		goto g
	}
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	m.G0 = b + 48
	m.StepsLeft = d
	return base.B2i32(f != 0)
a:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d - 1
	h = Fn6851(m, l0, 25536320, 8637760, e)
	a = m.M
	d = m.StepsLeft
	if h == j {
		f = j
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = base.I64_extend_i32_u(A|(B<<8|C<<12)) | -541165879296
	H = *(*int64)(unsafe.Add(a, uint32(b+40)))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = H
	f = h
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 14 <= y {
		goto b
	}
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x <= 18 {
		goto b
	}
	goto a
d:
	if g != -271821 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p == 4 {
		goto i
	}
	r = base.B2i32(3 < p)
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(D-16))) = base.I64_extend_i32_u(f) | -498216206336
	goto h
}
func Fn8242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, j, c, o, b, y, z, A, e, h, k, p, q, r, B, C int32
	var D, E, F, G, s, H, t, l, I, f, J, K, L, g, N, O int32
	var u int32
	var i, P, Q, R, S, T, U, v, w, V int64
	var x float64
	n = 0
	j = m.G0
	c = j + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	if l1 != 0 {
		goto d
	}
	o = 8637704
e:
	b = j + -40
	m.StepsLeft = d - 1
	y = Fn8243(m, l0, o, b)
	a = m.M
	d = m.StepsLeft
	if y != 0 {
		goto f
	}
	u = n
g:
	m.G0 = c - -64
	m.StepsLeft = d
	return u
d:
	o = l2 + 16
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c | 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(c))) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	A = m.G0
	e = A - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(h+271820) < 547580 {
		goto a
	}
	if h < 0 {
		goto h
	}
	if h != 275760 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 9 {
		goto i
	}
	if s < 10 {
		goto a
	}
b:
	t = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 755, t)
	a = m.M
	d = m.StepsLeft
	g = t
c:
	m.G0 = e + 16
	if g != 0 {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	u = base.B2i32(g != 0)
	goto g
a:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	I = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d - 1
	f = Fn6851(m, l0, 25540488, 8637760, e)
	a = m.M
	d = m.StepsLeft
	if f == l {
		g = l
		goto c
	}
	P = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	Q = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	R = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	S = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = base.I64_extend_i32_u(J|(K<<8|L<<12)) | -541165879296
	v = P | (T<<36 | U<<42 | S<<30 | R<<20 | Q<<10)
	x = base.F64_reinterpret_i64(v)
	if base.F64_ne(x, x) != 0 {
		goto l
	}
	w = v
m:
	*(*int64)(unsafe.Add(a, uint32(f+24))) = w
	V = *(*int64)(unsafe.Add(a, uint32(j+-48)))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = V
	g = f
	goto c
h:
	if h != -271821 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(k == 4)&base.B2i32(p == 19) == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if G != 0 {
		goto a
	}
	goto b
n:
	q = 4
	if k == q {
		goto o
	}
	r = base.B2i32(q < k)
p:
	if r != 0 {
		goto a
	}
	goto b
o:
	r = base.B2i32(19 < p)
	goto p
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 14 <= H {
		goto b
	}
	goto a
l:
	w = 9221120237041090560
	goto m
j:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -498216206336
	goto k
}
func Fn8245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, j, b, n, d, t, u, v, e, g, o, p, q, w, x, k int32
	var y, h, z, A, B, r, f, C, D, s int32
	var i, E int64
	l = 0
	j = m.G0
	b = j + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	if l1 != 0 {
		goto d
	}
	n = 8637704
e:
	d = j + -40
	m.StepsLeft = c - 1
	t = Fn8243(m, l0, n, d)
	a = m.M
	c = m.StepsLeft
	if t != 0 {
		goto f
	}
	s = l
g:
	m.G0 = b - -64
	m.StepsLeft = c
	return s
d:
	n = l2 + 16
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | 4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b))) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = m.G0
	e = v - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(g+271820) < 547580 {
		goto a
	}
	if g < 0 {
		goto h
	}
	if g != 275760 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p == 9 {
		goto i
	}
	q = base.B2i32(p < 10)
j:
	if q != 0 {
		goto a
	}
b:
	r = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 753, r)
	a = m.M
	c = m.StepsLeft
	f = r
c:
	m.G0 = e + 16
	if f != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	s = base.B2i32(f != 0)
	goto g
a:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	y = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = c - 1
	h = Fn6851(m, l0, 25536320, 8637760, e)
	a = m.M
	c = m.StepsLeft
	if h == k {
		f = k
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = base.I64_extend_i32_u(z|(A<<8|B<<12)) | -541165879296
	E = *(*int64)(unsafe.Add(a, uint32(j+-48)))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = E
	f = h
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 14 <= x {
		goto b
	}
	goto a
m:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w <= 18 {
		goto b
	}
	goto a
h:
	if g != -271821 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == 4 {
		goto m
	}
	q = base.B2i32(3 < o)
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(f) | -498216206336
	goto l
}
func Fn8269(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, e, z, n, A, d, B, C, D, h, i, E, F, G, o, H int32
	var p, q, r, f, X, b, j, s, Y, I, J, K, Z, aa, L, t int32
	var g, N, O, ab, u, P, Q, ac, v, R, w, ad, S int32
	var T, k, U, l, ae, af, ag, V float64
	var x, y int64
	W = m.G0
	e = W - 16
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(n) <= uint32(z) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	if A != 0 {
		goto g
	}
	d = 2
h:
	B = d + (z-n)<<1
	C = 10
	D = e + 12
	T = float64(0)
	if uint32(B) <= uint32(d) {
		goto i
	}
	h = d
	k = T
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	E = i - 48
	F = 65535
	G = E & F
	if base.B2i32(uint32(G) < 10)|base.B2i32(uint32((i&-33-65)&F) < 26) == 0 {
		goto k
	}
	if uint32(G) <= 9 {
		o = E
		goto a
	}
	if uint32((i-65)&65535) <= 25 {
		goto l
	}
	o = i - 87
a:
	H = o & 255
	if C <= H {
		q = h
		l = k
		goto b
	}
	U = base.F64_add(base.F64_mul(k, base.F64_convert_i32_u(C)), base.F64_convert_i32_u(H))
	p = h + 2
	if uint32(p) < uint32(B) {
		h = p
		k = U
		goto j
	}
	q = p
	l = U
b:
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*float64)(unsafe.Add(a, uint32(e))) = l
	if base.F64_lt(l, float64(9.007199254740992e+15)) != 0 {
		r = 1
		goto c
	}
	r = 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r == 0 {
		goto m
	}
n:
	if d == f {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad + (f-d)>>1
	ag = *(*float64)(unsafe.Add(a, uint32(e)))
	V = ag
	S = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = e + 16
	m.StepsLeft = c
	return
g:
	d = A + n<<1
	goto h
q:
	*(*float64)(unsafe.Add(a, uint32(e))) = T
	r = 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	goto q
k:
	q = h
	l = k
	goto b
l:
	o = i - 55
	goto a
m:
	X = m.G0
	b = X - 96
	m.G0 = b
	j = (f - d) >> 1
	if d == f {
		goto d
	}
	s = d
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if Y != 95 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 137438953472
	J = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = 0
	if 33 <= uint32(j) {
		goto t
	}
	L = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + j
	if uint32(d) < uint32(f) {
		goto v
	}
	Q = K
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	m.StepsLeft = c - 1
	ae = Fn10893(m, b+56, ac, Q, b+52)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(e))) = ae
x:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R == J {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
e:
	m.G0 = b + 96
	goto n
y:
	m.StepsLeft = c - 1
	Fn10874(m, g, O)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	m.StepsLeft = c - 1
	af = Fn10900(m, b+8, d, j, b+56)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(e))) = af
	goto e
s:
	I = s + 2
	if f != I {
		s = I
		goto r
	}
	goto d
t:
	m.StepsLeft = c - 1
	Z = Fn1773(m, b+8, j)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = aa
	goto u
v:
	t = d
	g = K
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if N != 95 {
		goto A
	}
	u = g
B:
	P = t + 2
	if uint32(P) < uint32(f) {
		t = P
		g = u
		goto z
	}
	Q = u
	goto w
A:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(O) <= uint32(g) {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(ab+g))) = uint8(N)
	u = g + 1
	goto B
o:
	V = float64(0)
	S = 786
	goto p
}
func Fn8468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, H, g, w, b, I, i, x, J, K, y, d, z, A, B, L int32
	var f, j, h, e, k, l, n, N, O, C, D, o, p, q, P, Q int32
	var E, F, r, s, R, S, T, U, G, t, V, u int32
	v = 0
	H = m.G0
	g = H - 16
	m.G0 = g
	if base.B2i32(l1 <= l4)&base.B2i32(v < l1) == v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x = I + (i ^ -1)
	if l1 <= x {
		goto l
	}
	y = 1
	d = l1 + i + y
	z = l2 + i + y
	A = g + 12
	B = 0
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if B < L {
		r = B
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d <= f {
		r = 1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = j + 1
	if z != 0 {
		goto m
	}
	e = d + f
n:
	if base.B2i32(e <= d)|base.B2i32(e <= 0) != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	k = Fn1061(m, e)
	a = m.M
	c = m.StepsLeft
	if k == 0 {
		goto b
	}
	if j < 0 {
		goto c
	}
	if h < f {
		goto o
	}
	l = f
p:
	if l < e {
		goto q
	}
	n = e
r:
	if n == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, k, N, n)
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if O == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, C)
	a = m.M
	c = m.StepsLeft
d:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	s = D
e:
	if s != 0 {
		goto s
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
	t = G
f:
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if V <= 0 {
		u = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	u = l3
g:
	m.G0 = g + 16
	m.StepsLeft = c
	return u
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	u = w
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = x
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = J + K
	goto f
a:
	s = r
	goto e
b:
	if d <= 0 {
		goto h
	}
	m.StepsLeft = c - 1
	o = Fn1061(m, d)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		goto h
	}
	if j < 0 {
		goto i
	}
	if h < f {
		goto t
	}
	p = f
u:
	if p < d {
		goto v
	}
	q = d
w:
	if q == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, o, P, q)
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Q == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, E)
	a = m.M
	c = m.StepsLeft
j:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	s = F
	goto e
m:
	e = z
	goto n
o:
	l = h
	goto p
q:
	n = l
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(A))) = 7
	r = 0
	goto a
t:
	p = h
	goto u
v:
	q = p
	goto w
s:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l5))) = R + (S ^ -1)
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = T + U
	goto f
}
func Fn8526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, i, j int32
	var e, k, l, n int64
	f = m.G0
	b = f - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < g {
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e
		d = 8637602
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = 8522472
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e
	} else {
		m.StepsLeft = c - 1
		h = Fn1018(m, l2)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
		m.StepsLeft = c - 1
		i = Fn1018(m, l3)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
		m.StepsLeft = c - 1
		j = Fn1018(m, l4)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
		k = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(b))) = n
		m.StepsLeft = c - 1
		Fn8525(m, l0, l1, b+16, b+8, b, l5)
		a = m.M
		c = m.StepsLeft
	}
	m.G0 = b + 48
	m.StepsLeft = c
	return
}
func Fn8527(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, h, i, q, j, r, s, v, e, k, l, f, J, w, x, y int32
	var z, d, A, t, B, C, K, D, g, E, n, c, o, p, L, N int32
	var O, F, G, H, P, I int32
	u = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == u {
		goto f
	}
	i = h + 1
	q = 42
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= r {
		goto g
	}
	if 16 <= uint32(j) {
		goto h
	}
	B = j
	C = i
i:
	m.StepsLeft = b - 1
	K = Fn8530(m, l0, C, B, q)
	a = m.M
	b = m.StepsLeft
	n = K
b:
	switch n - 1 {
	case 0:
		I = u
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	I = -1
j:
	m.StepsLeft = b
	return I
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	p = int32(uint32(o) >> 1)
	if uint32(o) <= 161 {
		goto m
	}
	if uint32(o) <= 215 {
		goto n
	}
	if uint32(o) <= 251 {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if p == 126 {
		goto p
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b
	return P | (G<<16 | H<<24 | F<<8)
l:
	m.StepsLeft = b
	return 1
f:
	n = 0
	goto b
e:
	n = E&1 ^ 3
	goto b
a:
	n = g
	goto b
c:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	g = D
	goto a
g:
	if j != q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r - s
	if r != 0 {
		g = s
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(v) < 32 {
		g = s
		goto a
	}
	E = v
	goto e
h:
	e = j
	k = h
	l = i
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e & 255
	if uint32(f) <= 31 {
		goto r
	}
	if e&1 != 0 {
		goto c
	}
	if uint32(f) < 162 {
		d = l
		goto d
	}
	if uint32(f) <= 215 {
		d = k + 2
		goto d
	}
	if uint32(f) <= 251 {
		d = k + 3
		goto d
	}
	z = 1
	d = l + int32(uint32(e)>>(uint(z)%32))&z + 3
d:
	A = d + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 16 <= uint32(t) {
		e = t
		k = d
		l = A
		goto q
	}
	B = t
	C = A
	goto i
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if q != J {
		goto c
	}
	w = k + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e - 17
	x = 1
	if f != 16 {
		g = x
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32(y) < 32 {
		g = x
		goto a
	}
	E = y
	goto e
m:
	m.StepsLeft = b
	return p - 16
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b
	return L | p<<8 - 20736
o:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b
	return N | (p<<16 | O<<8) - 7077888
p:
	m.StepsLeft = b
	return G<<8 | H<<16 | F
}
func Fn8543(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, e, c, k, h, f, g, l, i int32
	d = *(*int32)(unsafe.Add(a, _consts[68]))
	if d == 0 {
	} else {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if j == 0 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = e
	*(*int32)(unsafe.Add(a, _consts[68])) = e
	c = *(*int32)(unsafe.Add(a, _consts[70]))
	if c == e {
	} else {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		if k == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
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
	f = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = f
	*(*int32)(unsafe.Add(a, _consts[70])) = f
	g = *(*int32)(unsafe.Add(a, _consts[72]))
	if g == f {
	} else {
		l = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
		if l&1 == 0 {
		} else {
			if g != 25542640 {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = 0
			*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(i)
			*(*int32)(unsafe.Add(a, _consts[72])) = i
		}
	}
	m.StepsLeft = b
	return 1
}
func Fn8602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, c, d, o, f, v, w, x, g, h, i, j, p, q, r, k int32
	var s, t, u, l, e int32
	n = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == d {
		goto b
	}
	o = 0
	if base.B2i32(c == o)|base.B2i32(d == o) != 0 {
		e = n
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f != v {
		e = n
		goto a
	}
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	g = x
	h = w
	i = f - 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((j-65)&255) < 26 {
		goto e
	}
	p = j
f:
	q = 255
	r = p & q
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((k-65)&q) < 26 {
		goto g
	}
	s = k
h:
	t = s & 255
	u = base.B2i32(r == t)
	if t != r {
		e = u
		goto a
	}
	l = 1
	if i != 0 {
		g = g + l
		h = h + l
		i = i - l
		goto d
	}
	e = u
a:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b
	return 1
e:
	p = j | 32
	goto f
g:
	s = k | 32
	goto h
}
func Fn8641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, D, c, E, F, G, p, e, H, I, i, J, q, h, K, L int32
	var N, r, O, j, k, s, t, u, l, v, w, f, n, P, Q, x int32
	var o, R, y, S, z, T, U, V, W, X, A, B, g int32
	var C, Y, Z, aa int64
	d = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		g = d
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E == 0 {
		g = d
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F == 0 {
		g = d
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	C = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(p)<<32
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	Y = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	e = c + 36
	m.StepsLeft = b - 1
	H = Fn8646(m)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	i = Fn8593(m, I, c+8)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	q = Fn8593(m, J, c)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if h == 0 {
		goto a
	}
	if h&1 != 0 {
		goto g
	}
h:
	if h&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	j = O
	k = 0
	s = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t != 45 {
		goto j
	}
	if 5 < uint32(k-3) {
		goto c
	}
	l = 0
k:
	v = 1
	w = s - v
	if w != 0 {
		j = j + v
		k = l
		s = w
		goto i
	}
	if uint32(l-3) < 6 {
		goto d
	}
c:
	if h&4 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(f == 1)|base.B2i32(uint32((P&223-91)&255) < 230) != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if uint32((Q&223-91)&255) < 230 {
		goto a
	}
	x = 2
	if f == x {
		goto a
	}
	o = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	if R&223 != 90 {
		goto a
	}
	y = o + 1
	if f != y {
		o = y
		goto l
	}
	if f != 6 {
		goto a
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
m:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(S)
n:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if T == 1 {
		goto o
	}
	m.StepsLeft = b - 1
	V = Fn10992(m, l1, p, 5, 3)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		B = l1
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if X&1 != 0 {
		goto p
	}
	A = 0
q:
	g = A
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return g
a:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(z)
	goto n
f:
	Z = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = Z
	goto m
g:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	N = Fn8651(m, K, L)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto d
	}
	goto h
j:
	u = base.B2i32(uint32((t&223-65)&255) < 26)
	if u == 0 {
		goto c
	}
	l = k + u
	goto k
e:
	g = B
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	B = U
	goto e
p:
	A = W
	goto q
}
func Fn8679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, c, j, q, k, w, x, y, l, z, d, e, r, A, s int32
	var f, t, n, B, g, h, u, i, v int32
	_ = B
	o = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if p == o {
		goto b
	}
	k = p
c:
	w = *(*int32)(unsafe.Add(b, uint32(k)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+8))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, k, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return y
d:
	if l1 <= 1114111 {
		goto e
	}
	v = 0
f:
	m.StepsLeft = a
	return v
b:
	c = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if j == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)+28))
	if q == 0 {
		c = j + 4
		goto g
	}
	k = q
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	z = *(*int32)(unsafe.Add(b, uint32(l)))
	if l1 < z {
		i = o
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = d - 1
	r = 2
	if base.B2i32(d == r)|base.B2i32(d < r) != 0 {
		i = e
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l+d<<2-8)))
	if A <= l1 {
		i = e
		goto a
	}
	s = 0
	f = int32(uint32(e) >> 1)
	t = e
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l+f<<2)))
	B = base.B2i32(l1 < n)
	if l1 < n {
		goto i
	}
	g = f
j:
	if l1 < n {
		goto k
	}
	h = t
l:
	u = int32(uint32(g+h) >> 1)
	if g != u {
		s = g
		f = u
		t = h
		goto h
	}
	i = h
a:
	v = i & 1
	goto f
i:
	g = s
	goto j
k:
	h = f
	goto l
}
func Fn8698(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, k, l, e, n, o, p, q, f, g, r, s, d int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h|i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if j&1 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn8667(m, l0, o+1)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = q << 2
	if f != 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + 1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto a
	}
	if d != 25542640 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	m.StepsLeft = b
	return l0
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = l<<2 - 4
	if e != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n - 1
	goto e
h:
	base.MemoryCopy(m, c, c+4, e)
	goto i
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, g+4, g, f)
	goto d
f:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn8723(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, i, g, h int32
	var f int64
	d = *(*int32)(unsafe.Add(a, _consts[75]))
	if d == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(d)))
		if c == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)+20))
			if e != 0 {
				if e != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, e)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
			} else {
			}
			i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
			if i != 0 {
				if c == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, c)
					a = m.M
					b = m.StepsLeft
				}
			} else {
				f = 0
				*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
				*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
				*(*int64)(unsafe.Add(a, uint32(c))) = f
				*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
			}
		}
		g = *(*int32)(unsafe.Add(a, uint32(d)+4))
		if g != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, g)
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
	h = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = h
	*(*int32)(unsafe.Add(a, _consts[75])) = h
	m.StepsLeft = b
	return 1
}
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, d, l, f, g, h, n, o, e, i, p, c, j int32
	k = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto b
	}
	f = -1
	g = base.B2i32(l3 == f)
	h = 0
	if g&base.B2i32(l1 == h)|base.B2i32(l3 < f) == h {
		goto c
	}
d:
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return l0
b:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(l)
	m.StepsLeft = b
	return l0
a:
	if c <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	j = 65512
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + base.B2i32(l1 != 0)
	m.StepsLeft = b
	return l0
g:
	if l3 != -1 {
		c = l3
		goto a
	}
	e = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = e + 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d+e))))
	if p != 0 {
		e = i
		goto h
	}
	c = (i - 2) >> 1
	goto a
c:
	if g|base.B2i32(l1 == 0) != 0 {
		goto g
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d+l3<<1))))
	if n == 0 {
		c = l3
		goto a
	}
	goto d
e:
	j = c<<5 | 8
	goto f
}
func Fn8763(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, e, n, f, c, g, h, i, o, p, q, r int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if j&4 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = k - 4
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = l - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = n - 4
	if f == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
a:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c)
	g = base.I32_extend16_s(c)
	if c&2 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	if g < 0 {
		goto d
	}
e:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
b:
	m.StepsLeft = b
	return l0
c:
	if l0 == l1 {
		goto b
	}
	h = g >> 5 << 1
	if h == 0 {
		goto b
	}
	i = 6
	base.MemoryCopy(m, l0+i, l1+i, h)
	m.StepsLeft = b
	return l0
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	goto e
}
func Fn8768(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var k, d, e, l, f, g, a, h, i, j, b int32
	k = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	d = int32(*(*int16)(unsafe.Add(c, uint32(l0)+4)))
	if d < 0 {
		goto b
	}
	e = d >> 5
c:
	if uint32(e) <= uint32(l1) {
		b = 65535
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if d&2 != 0 {
		goto d
	}
	f = l
e:
	g = f + l1<<1
	a = int32(*(*uint16)(unsafe.Add(c, uint32(g))))
	if a&63488 != 55296 {
		b = a
		goto a
	}
	if a&1024 == 0 {
		goto f
	}
	if l1 <= 0 {
		b = a
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(c, uint32(g-2))))
	if j&64512 != 55296 {
		b = a
		goto a
	}
	b = a + j<<10 - 56613888
a:
	return b
b:
	e = k
	goto c
d:
	f = l0 + 6
	goto e
f:
	h = l1 + 1
	if h == e {
		b = a
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(c, uint32(f+h<<1))))
	if i&64512 != 56320 {
		b = a
		goto a
	}
	return a<<10 + i - 56613888
}
func Fn8775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, C, f, k, d, D, l, n, g, o, p, q, r, s, E int32
	var t, u, F, v, e, w, x, h, i, y, z, A, B, G int32
	_ = G
	j = 0
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if j <= l1 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if b < 0 {
			f = C
		} else {
			f = b >> 5
		}
		if l1 < f {
			k = l1
		} else {
			k = f
		}
		d = k
	} else {
		d = j
	}
	if l2 < 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = b >> 5
		q = D
		r = 0
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = b >> 5
		if b < 0 {
			g = l
		} else {
			g = n
		}
		if l2 < g {
			o = l2
		} else {
			o = g
		}
		p = n
		q = l
		r = o
	}
	s = 0
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if t < s {
		u = E
	} else {
		u = t >> 5
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b&2 != 0 {
		v = l0 + 6
	} else {
		v = F
	}
	if b < 0 {
		e = q
	} else {
		e = p
	}
	if d < e {
		w = d
	} else {
		w = e
	}
	x = 0
	if x <= d {
		h = w
	} else {
		h = x
	}
	i = r - d
	y = e - h
	if i < y {
		z = i
	} else {
		z = y
	}
	A = 0
	if A <= i {
		B = z
	} else {
		B = A
	}
	m.StepsLeft = c - 1
	G = Fn8759(m, l3, s, u, v, h, B)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn8778(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, k, r, d, b, s, l, n, o, e, t, u, g, p, v int32
	var w, x, q, h, y, f int32
	i = 0
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if j&17 != 0 {
		f = i
		goto a
	}
	k = l0 + 6
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = base.I32_extend16_s(j)
	if d < 0 {
		goto d
	}
	b = d >> 5
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = d & 2
	if l != 0 {
		goto f
	}
	n = s
g:
	if b < n {
		goto h
	}
	if b == 2147483647 {
		f = i
		goto a
	}
b:
	g = 0
	p = 1
	m.StepsLeft = c - 1
	v = Fn8754(m, l0, b+p, -1, p, g, g)
	a = m.M
	c = m.StepsLeft
	if v == g {
		f = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if x&2 != 0 {
		goto i
	}
	q = w
j:
	h = q
c:
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(h+b<<1))) = uint16(y)
	f = h
a:
	m.StepsLeft = c
	return f
d:
	b = r
	goto e
f:
	n = 29
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto k
	}
	e = o
l:
	if d&8 != 0 {
		goto m
	}
	if d&4 == 0 {
		h = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if u != 1 {
		goto b
	}
	h = e
	goto c
k:
	e = k
	goto l
m:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e+b<<1))))
	if t != 0 {
		goto b
	}
	f = e
	goto a
i:
	q = k
	goto j
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, b, j, k, e, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c <= 2 {
		if uint32(l1) <= 55295 {
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[77]))))
			b = l1&31 + f<<2
		} else {
			if uint32(l1) <= 65535 {
				if uint32(l1) < 56320 {
					d = 640
				} else {
					d = 0
				}
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+d)+uint32(_consts[77]))))
				b = l1&31 + g<<2
			} else {
				if 1114111 < uint32(l1) {
					b = 6052
				} else {
					h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[78]))))
					i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+h<<1)+uint32(_consts[77]))))
					b = l1&31 + i<<2
				}
			}
		}
		j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[77]))))
		k = *(*int32)(unsafe.Add(a, uint32(c<<2+j<<2)+uint32(_consts[79])))
		e = k
	} else {
		e = 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	return base.B2i32(e&l != 0)
}
func Fn8807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l1) <= 159 {
		return base.B2i32(l1 == 9) | base.B2i32(l1 == 32)
	}
	if uint32(l1) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[80]))))
		b = l1&31 + d<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[80]))))
			b = l1&31 + e<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 4756
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[81]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+f<<1)+uint32(_consts[80]))))
				b = l1&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[80]))))
	return base.B2i32(h&31 == 12)
}
func Fn8814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, a int32
	if l1 < 8706 {
		a = 0
		goto a
	}
	b = 1
	if l1 <= 120596 {
		goto c
	}
	if l1 <= 120686 {
		goto d
	}
	if l1 <= 120744 {
		goto e
	}
	if base.B2i32(l1 == 120745)|base.B2i32(l1 == 120771) != 0 {
		a = b
		goto a
	}
b:
	a = 0
a:
	return a
c:
	if l1 <= 120512 {
		goto f
	}
	if base.B2i32(l1 == 120513)|base.B2i32(l1 == 120539) != 0 {
		a = b
		goto a
	}
	if l1 != 120571 {
		goto b
	}
	a = b
	goto a
f:
	c = l1 - 8706
	if base.B2i32(28 < uint32(c))|base.B2i32(int32(1)<<(uint(c)%32)&268435489 == 0) != 0 {
		goto b
	}
	a = b
	goto a
d:
	if base.B2i32(l1 == 120597)|base.B2i32(l1 == 120629) != 0 {
		a = b
		goto a
	}
	if l1 != 120655 {
		goto b
	}
	a = b
	goto a
e:
	if l1 == 120687 {
		a = b
		goto a
	}
	if l1 != 120713 {
		goto b
	}
	a = b
	goto a
}
func Fn8822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, b, j, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c <= 2 {
		if uint32(l1) <= 55295 {
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[77]))))
			b = l1&31 + f<<2
		} else {
			if uint32(l1) <= 65535 {
				if uint32(l1) < 56320 {
					d = 640
				} else {
					d = 0
				}
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+d)+uint32(_consts[77]))))
				b = l1&31 + g<<2
			} else {
				if 1114111 < uint32(l1) {
					b = 6052
				} else {
					h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[78]))))
					i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+h<<1)+uint32(_consts[77]))))
					b = l1&31 + i<<2
				}
			}
		}
		j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[77]))))
		k = *(*int32)(unsafe.Add(a, uint32(c<<2+j<<2)+uint32(_consts[79])))
		e = k
	} else {
		e = 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return e & l >> (uint(n) % 32)
}
func Fn8827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, e, h, i, j, b, c, f, d int32
	if uint32(l1) <= 55295 {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[80]))))
		b = l1&31 + g<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				e = 640
			} else {
				e = 0
			}
			h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+e)+uint32(_consts[80]))))
			b = l1&31 + h<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 4756
			} else {
				i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[81]))))
				j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+i<<1)+uint32(_consts[80]))))
				b = l1&31 + j<<2
			}
		}
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[80]))))
	if uint32(c) < 64 {
		d = 0
	} else {
		if uint32(c) < 704 {
			d = 1
		} else {
			if uint32(c) < 1344 {
				f = 2
			} else {
				f = 3
			}
			d = f
		}
	}
	return d
}
func Fn8828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, j, b, k, l, g, h, c, n, i int32
	if 1114111 < uint32(l1) {
		goto b
	}
	d = int32(uint32(l1) >> 4)
	e = d & 268435454
	if uint32(l1) <= 55295 {
		b = e + 25701952
		goto a
	}
	if uint32(l1) < 56320 {
		goto c
	}
	f = 0
d:
	if uint32(l1) <= 65535 {
		b = f + e + 25701952
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[78]))))
	b = d&126 + j<<1 + 25701952
a:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<3+l1&31<<1)+uint32(_consts[77]))))
	g = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[79])))
	h = g & 1023
	c = g & 4095
	if 1024 <= uint32(c) {
		goto e
	}
	i = h
f:
	return i
b:
	return -1
c:
	f = 640
	goto d
e:
	if uint32(c) < 2048 {
		goto g
	}
	if uint32(c) < 3072 {
		goto h
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[82]))))
	i = n
	goto f
g:
	return 0
h:
	return 1
}
func Fn8836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h, i int32
	if uint32(l1) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[77]))))
		b = l1&31 + d<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[77]))))
			b = l1&31 + e<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 6052
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[78]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+f<<1)+uint32(_consts[77]))))
				b = l1&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[77]))))
	i = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[83])))
	return base.B2i32(4026531839 < uint32(i))
}
func Fn8840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, P, Q, j, R, u, v, e, c, aE, S, T, w, U, V int32
	var x, W, X, Y, y, Z, f, h, k, aa, ab, ac, z, ad, ae, A int32
	var l, af, B, n, o, C, ag, ah, ai, aj, aF, aG, p, D, d, aH int32
	var ak, al, am, E, an, ao, ap, F, aq, G, ar, H, as, at, g, i int32
	var q, au, av, aw, I, ax, ay, J, r, az, K, s, t, L, aA, aB int32
	var aC, aD int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 0 {
		goto h
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(P)
	Q = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	j = Q
	R = P
i:
	u = R + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = u
	if u < 63 {
		D = j
		goto e
	}
	v = u + 1
	e = l0 + 20
	if e == j {
		goto j
	}
	if j == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	aG = Fn1064(m, j, v)
	a = m.M
	b = m.StepsLeft
	p = aG
l:
	if p == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	D = p
e:
	d = D + N
	if (l1^d)&3 != 0 {
		goto n
	}
	if l1&3 == 0 {
		g = l1
		i = d
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ak)
	if ak == 0 {
		goto a
	}
	al = 1
	am = d + al
	E = l1 + al
	if E&3 == 0 {
		goto o
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an == 0 {
		goto a
	}
	ao = 2
	ap = d + ao
	F = l1 + ao
	if F&3 == 0 {
		goto p
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aq)
	if aq == 0 {
		goto a
	}
	G = 3
	ar = d + G
	H = l1 + G
	if H&G == 0 {
		goto q
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(as)
	if as == 0 {
		goto a
	}
	at = 4
	g = l1 + at
	i = d + at
c:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	au = -2139062144
	if (16843008-q|q)&au != au {
		K = g
		s = q
		t = i
		goto f
	}
	av = g
	aw = q
	I = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw
	ax = 4
	ay = I + ax
	J = av + ax
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	az = -2139062144
	if (16843008-r|r)&az == az {
		av = J
		aw = r
		I = ay
		goto r
	}
	K = J
	s = r
	t = ay
f:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(s)
	if s&255 == 0 {
		goto a
	}
	L = K + 1
	aA = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	aC = aA + aB
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
	if aD != 0 {
		L = L + aB
		aA = aC
		goto s
	}
a:
	m.StepsLeft = b
	return
h:
	j = O
	R = N
	goto i
j:
	m.StepsLeft = b - 1
	c = Fn1061(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if c == 0 {
		goto t
	}
	if (e^c)&3 != 0 {
		goto u
	}
	if e&3 == 0 {
		f = e
		h = c
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(S)
	if S == 0 {
		goto b
	}
	T = c + 1
	w = l0 + 21
	if w&3 == 0 {
		goto v
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	if U == 0 {
		goto b
	}
	V = c + 2
	x = l0 + 22
	if x&3 == 0 {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	if W == 0 {
		goto b
	}
	X = 3
	Y = c + X
	y = l0 + 23
	if y&X == 0 {
		goto x
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	if Z == 0 {
		goto b
	}
	f = l0 + 24
	h = c + 4
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = -2139062144
	if (16843008-k|k)&aa != aa {
		B = f
		n = k
		o = h
		goto g
	}
	ab = f
	ac = k
	z = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	ad = 4
	ae = z + ad
	A = ab + ad
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	af = -2139062144
	if (16843008-l|l)&af == af {
		ab = A
		ac = l
		z = ae
		goto y
	}
	B = A
	n = l
	o = ae
g:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(n)
	if n&255 == 0 {
		goto b
	}
	C = B + 1
	ag = o
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	ai = ag + ah
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
	if aj != 0 {
		C = C + ah
		ag = ai
		goto z
	}
b:
	D = c
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
u:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = e
	n = aE
	o = c
	goto g
v:
	f = w
	h = T
	goto d
w:
	f = x
	h = V
	goto d
x:
	f = y
	h = Y
	goto d
k:
	m.StepsLeft = b - 1
	aF = Fn1061(m, v)
	a = m.M
	b = m.StepsLeft
	p = aF
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
n:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	K = l1
	s = aH
	t = d
	goto f
o:
	g = E
	i = am
	goto c
p:
	g = F
	i = ap
	goto c
q:
	g = H
	i = ar
	goto c
}
func Fn8871(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, v, k, h, l, e, n, o, w, p, x, q, f, y int32
	var r, i, s, g, t, u, z, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if j != 0 {
		d = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			v = *(*int32)(unsafe.Add(a, uint32(d)+64))
			*(*int32)(unsafe.Add(a, uint32(d)+64)) = v - 1
			k = *(*int32)(unsafe.Add(a, uint32(d)+8))
			if k != 0 {
				d = k
				continue
			}
			break
			break
		}
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+120))
	l = 0
	if base.B2i32(h == l)|base.B2i32(h == 25542640) == l {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+128))
	n = 0
	if base.B2i32(e == 25542640)|base.B2i32(e == n)|base.B2i32(e == c+132) == n {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = o
	w = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if w != 19700503 {
	} else {
		p = c + 112
		if p == 25542640 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(c)+212))
			if x != 19641227 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if c == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if q != 0 {
			f = q
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				y = *(*int32)(unsafe.Add(a, uint32(f)+64))
				*(*int32)(unsafe.Add(a, uint32(f)+64)) = y - 1
				r = *(*int32)(unsafe.Add(a, uint32(f)+8))
				if r != 0 {
					f = r
					continue
				}
				break
				break
			}
		} else {
		}
		i = *(*int32)(unsafe.Add(a, uint32(c)+8))
		s = 0
		if base.B2i32(i == s)|base.B2i32(i == 25542640) == s {
			m.StepsLeft = b - 1
			Fn1062(m, i)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		g = *(*int32)(unsafe.Add(a, uint32(c)+16))
		t = 0
		if base.B2i32(g == 25542640)|base.B2i32(g == t)|base.B2i32(g == c+20) == t {
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		u = 0
		*(*int32)(unsafe.Add(a, uint32(c)+84)) = u
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
		z = *(*int32)(unsafe.Add(a, uint32(c)+96))
		if base.B2i32(c == 25542640)|base.B2i32(z != 19700503) != 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(c)+100))
			if A != 19641227 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if c != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, c)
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
func Fn8922(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var j, g, s, d, k, h, t, l, i, n, b, o, e, u, p, q int32
	var r, f int32
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	g = base.I32_extend16_s(j)
	if j&17 != 0 {
		d = 0
		goto b
	}
	if g&2 != 0 {
		d = l0 + 6
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = s
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = d + k<<1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < 0 {
		goto c
	}
	l = g >> 5
d:
	i = l - k
	if i <= 0 {
		f = h
		goto a
	}
	n = 1
	b = h
	o = i + n
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(e) <= 255 {
		goto f
	}
	p = 65535
	if base.B2i32(uint32((e-8234)&p) < 65508)|base.B2i32(uint32((e-8208)&p) < 24) != 0 {
		f = b
		goto a
	}
g:
	q = 1
	r = o - q
	if q < r {
		b = b + 2
		o = r
		goto e
	}
	f = h + i<<(uint(n)%32)
a:
	m.StepsLeft = c
	return (f - d) >> 1
c:
	l = t
	goto d
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[84]))))
	if u&4 != 0 {
		goto g
	}
	f = b
	goto a
}
func Fn8937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, q, c, e, r, k, f, g, s, l, t, u, n, v, o, w int32
	var h, i, x, p, d int32
	j = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if r != 0 {
		goto b
	}
	o = -1
	if e <= 0 {
		d = o
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = w
	i = j
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	if x == l1 {
		goto d
	}
	p = i + 1
	if e != p {
		h = h + 4
		i = p
		goto c
	}
	d = o
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	k = -1
	if e <= 0 {
		d = k
		goto a
	}
	f = 0
	g = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(b, uint32(s+f)))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	b = m.M
	a = m.StepsLeft
	if u != 0 {
		goto f
	}
	n = g + 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n < v {
		f = f + 4
		g = n
		goto e
	}
	d = k
	goto a
f:
	d = g
	goto a
d:
	d = i
	goto a
}
func Fn8953(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, d, l, e, n, o, f, p, g, q, h int32
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25863076
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if i&4 == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		c = j - 4
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		d = k - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			e = l - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25862516
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n&4 == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		f = o - 4
		p = *(*int32)(unsafe.Add(a, uint32(f)))
		g = p - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			h = q - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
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
func Fn8964(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var h, d, e, i, b, j, k int32
	var f, g, c float64
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= 0 {
		goto b
	}
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
b:
	f = float64(1.838821689216e+17)
	if base.F64_gt(l1, f) != 0 {
		goto e
	}
	g = float64(-1.84303902528e+17)
	if base.F64_lt(l1, g) != 0 {
		goto f
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	c = l1
	b = i
a:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = c
	j = b&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(j)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	k = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(k)
	goto c
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if d&16 != 0 {
		c = f
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
f:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if e&16 != 0 {
		c = g
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
}
func Fn8968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, p, q, f, r, g, h, i, j, s, k, t, u, l int32
	var v, w, x, n, y, z, c int32
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < o {
		c = d
		goto a
	}
	if 24 <= uint32(l1) {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if e&1 == 0 {
		goto d
	}
	k = e
e:
	if k&2 == 0 {
		goto f
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4))
	c = z
a:
	m.StepsLeft = b
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+124))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	f = 0
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < r {
		c = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&20 == 4 {
		goto g
	}
	h = -12
h:
	i = h&g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(i)
	j = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < s {
		c = j
		goto a
	}
	k = i
	goto e
g:
	h = -10
	goto h
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < v {
		c = l
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	x = w | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(x)
	n = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < y {
		c = n
		goto a
	}
	goto b
	goto b
}
func Fn9071(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, n, i, f, j, e, k, l, o, p, g, q, r int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25863168
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if h != 0 {
			d = h
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				n = *(*int32)(unsafe.Add(a, uint32(d)+64))
				*(*int32)(unsafe.Add(a, uint32(d)+64)) = n - 1
				i = *(*int32)(unsafe.Add(a, uint32(d)+8))
				if i != 0 {
					d = i
					continue
				}
				break
				break
			}
		} else {
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)+8))
		j = 0
		if base.B2i32(f == j)|base.B2i32(f == 25542640) == j {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		e = *(*int32)(unsafe.Add(a, uint32(c)+16))
		k = 0
		if base.B2i32(e == 25542640)|base.B2i32(e == k)|base.B2i32(e == c+20) == k {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		l = 0
		*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
		o = *(*int32)(unsafe.Add(a, uint32(c)+96))
		if base.B2i32(c == 25542640)|base.B2i32(o != 19700503) != 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(c)+100))
			if p != 19641227 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(g)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+4))
		m.StepsLeft = b - 1
		m.T0[r].(func(*base.Module, int32))(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn9090(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, d, n, o, e, p, f, q, g, r, s, h, t, i int32
	var u, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25863468
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+4))
		m.StepsLeft = b - 1
		m.T0[l].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25837860
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if n&4 == d {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		e = o - 4
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		f = p - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			g = q - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25862516
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if r&4 == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		h = s - 4
		t = *(*int32)(unsafe.Add(a, uint32(h)))
		i = t - 1
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if i != 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			j = u - 4
			if j == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, h, i, c, p, q, j, r, k, l, s, d, e, n, f int32
	var b int64
	g = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < o {
		f = g
		goto b
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0+100+base.B2i32(c < i)))))
	if p <= h {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = k - 1
	s = base.B2i32(0 < c)
	if s&base.B2i32(k <= l) != 0 {
		goto a
	}
	if 0 < c {
		goto d
	}
	b = 0
e:
	if 4294967295 < uint64(b+2147483648) {
		goto a
	}
	if i <= 0 {
		goto f
	}
	d = r
g:
	e = d + base.I32_wrap_i64(b)
	if base.B2i32(e < d)^base.B2i32(b < 0) != 0 {
		goto a
	}
	n = e - 2637
	if n < e {
		f = n
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	f = 0
b:
	return f
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h <= 0 {
		goto h
	}
	j = q
i:
	return j
h:
	j = 1
	goto i
d:
	b = base.I64_extend_i32_s(l) * 60
	goto e
f:
	d = 1
	goto g
}
func Fn9207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, c, l, n, h, f, o, p, q, r, d, s, t, i int32
	var g, u, v, w, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+92))
		m.StepsLeft = b - 1
		m.T0[k].(func(*base.Module, int32, int32))(m, e, l1)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+48))
		m.StepsLeft = b - 1
		h = m.T0[n].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		b = m.StepsLeft
		if h == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+136))
			if f != 0 {
				o = *(*int32)(unsafe.Add(a, uint32(f)))
				p = *(*int32)(unsafe.Add(a, uint32(o)+4))
				m.StepsLeft = b - 1
				m.T0[p].(func(*base.Module, int32))(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(c)+136)) = h
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
			r = q & 253
			*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(r)
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(s)+48))
		m.StepsLeft = b - 1
		i = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		b = m.StepsLeft
		if i == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(d)+136))
			if g != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(g)))
				v = *(*int32)(unsafe.Add(a, uint32(u)+4))
				m.StepsLeft = b - 1
				m.T0[v].(func(*base.Module, int32))(m, g)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(d)+136)) = i
			w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
			x = w & 253
			*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(x)
		}
	}
	m.StepsLeft = b
	return
}
func Fn9208(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, c, l, n, h, f, o, p, q, r, d, s, t, i int32
	var g, u, v, w, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+96))
		m.StepsLeft = b - 1
		m.T0[k].(func(*base.Module, int32, int32))(m, e, l1)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+48))
		m.StepsLeft = b - 1
		h = m.T0[n].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		b = m.StepsLeft
		if h == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+136))
			if f != 0 {
				o = *(*int32)(unsafe.Add(a, uint32(f)))
				p = *(*int32)(unsafe.Add(a, uint32(o)+4))
				m.StepsLeft = b - 1
				m.T0[p].(func(*base.Module, int32))(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(c)+136)) = h
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
			r = q & 253
			*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(r)
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(s)+48))
		m.StepsLeft = b - 1
		i = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		b = m.StepsLeft
		if i == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(d)+136))
			if g != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(g)))
				v = *(*int32)(unsafe.Add(a, uint32(u)+4))
				m.StepsLeft = b - 1
				m.T0[v].(func(*base.Module, int32))(m, g)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(d)+136)) = i
			w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
			x = w & 253
			*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(x)
		}
	}
	m.StepsLeft = b
	return
}
func Fn9221(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, n, g, o, h, p, c, d, i, e, j int32
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25868164
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if k&4 == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		f = l - 4
		n = *(*int32)(unsafe.Add(a, uint32(f)))
		g = n - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25868564
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if p != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)+8))
			i = 0
			if base.B2i32(d == i)|base.B2i32(d == 25542640) == i {
				m.StepsLeft = b - 1
				Fn1062(m, d)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			e = *(*int32)(unsafe.Add(a, uint32(c)+4))
			j = 0
			if base.B2i32(e == j)|base.B2i32(e == 25542640) == j {
				m.StepsLeft = b - 1
				Fn1062(m, e)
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
	m.StepsLeft = b
	return l0
}
func Fn9235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, c, l, g, f, n, o, h, p, i, q, j, r, s, t int32
	var e int32
	d = 0
	k = m.G0
	c = k + -64
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < l {
		e = d
	} else {
		m.StepsLeft = b - 1
		g = Fn1061(m, 360)
		a = m.M
		b = m.StepsLeft
		if g == 0 {
			*(*int32)(unsafe.Add(a, uint32(l2))) = 7
			e = d
		} else {
			m.StepsLeft = b - 1
			Fn9234(m, c, l1, l0, l2)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			f = Fn10466(m, g, c, l1, l2)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
			n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
			if n&4 == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+16))
				h = o - 4
				p = *(*int32)(unsafe.Add(a, uint32(h)))
				i = p - 1
				*(*int32)(unsafe.Add(a, uint32(h))) = i
				if i != 0 {
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(c)+16))
					j = q - 4
					if j == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, j)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			r = *(*int32)(unsafe.Add(a, uint32(l2)))
			if r <= 0 {
				e = f
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(f)))
				t = *(*int32)(unsafe.Add(a, uint32(s)+4))
				m.StepsLeft = b - 1
				m.T0[t].(func(*base.Module, int32))(m, f)
				a = m.M
				b = m.StepsLeft
				e = d
			}
		}
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return e
}
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var p, g, b, h, i, q, j, k, d, e, r, s, l, n, t, f int32
	var o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if g < 0 {
		goto b
	}
	b = g >> 5
c:
	if l2 < b {
		goto d
	}
	o = 3
e:
	m.StepsLeft = c
	return o
b:
	b = p
	goto c
d:
	h = 1
	if uint32(b) <= uint32(l2) {
		f = h
		goto a
	}
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g&2 != 0 {
		goto f
	}
	j = q
g:
	k = l2<<(uint(i)%32) + j
	d = 0
	e = k
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d == b-l2 {
		goto i
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if 25 < uint32((r&65503-65)&65535) {
		goto j
	}
	if uint32(d+(l2+i)) < uint32(b) {
		goto k
	}
	l = 65535
l:
	n = d + 1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if t == l&65535 {
		d = n
		e = e + 2
		goto h
	}
	f = n
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	o = h
	goto e
f:
	j = l1 + 6
	goto g
i:
	f = 1
	goto a
j:
	f = 1
	goto a
k:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e+2))))
	l = s
	goto l
}
func Fn9299(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, e, p, f, q, g, d, r, s, t, u, h int32
	var v, i, w, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25870796
	c = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if c != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+4))
		m.StepsLeft = b - 1
		m.T0[l].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 25837860
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if n&4 == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		e = o - 4
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		f = p - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			g = q - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		s = *(*int32)(unsafe.Add(a, uint32(r)+4))
		m.StepsLeft = b - 1
		m.T0[s].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t&4 == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		h = u - 4
		v = *(*int32)(unsafe.Add(a, uint32(h)))
		i = v - 1
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if i != 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			j = w - 4
			if j == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9362(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, h, f, i, j, k, l, n, o, p, q, r, e, s, t, u int32
	var v, w, x, g, y, z, A, B, b int32
	var C, D float64
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	i = *(*int32)(unsafe.Add(a, uint32(h-f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k-f)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j != n {
		b = c
	} else {
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
		if 15 < uint32(o^p) {
			b = c
		} else {
			q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
			r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
			e = q ^ r
			if e&127|e&1920 != 0 {
				b = c
			} else {
				s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
				t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+143)))
				if e&30720|base.B2i32(s != t) != 0 {
					b = c
				} else {
					u = *(*int32)(unsafe.Add(a, uint32(l0)+144))
					v = *(*int32)(unsafe.Add(a, uint32(l1)+144))
					if u != v {
						b = c
					} else {
						w = *(*int32)(unsafe.Add(a, uint32(l0)+148))
						x = *(*int32)(unsafe.Add(a, uint32(l1)+148))
						if w != x {
							b = c
						} else {
							g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
							y = *(*int32)(unsafe.Add(a, uint32(l1)+136))
							z = *(*int32)(unsafe.Add(a, uint32(g)))
							A = *(*int32)(unsafe.Add(a, uint32(z)+12))
							m.StepsLeft = d - 1
							B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, y)
							a = m.M
							d = m.StepsLeft
							if B == 0 {
								b = c
							} else {
								C = *(*float64)(unsafe.Add(a, uint32(l0)+232))
								D = *(*float64)(unsafe.Add(a, uint32(l1)+232))
								b = base.F64_eq(C, D)
							}
						}
					}
				}
			}
		}
	}
	m.StepsLeft = d
	return b
}
func Fn9371(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, f, l, g, n, o, p, q, r, s int32
	var t, u int32
	var v float64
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
	v = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	u = base.I32_div_s(s+t, int32(1000))
	m.StepsLeft = b
	return base.F64_floor(base.F64_div(base.F64_add(base.F64_div(v, float64(1000)), base.F64_convert_i32_s(u)), float64(86400)))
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
func Fn9383(m *base.Module, l0 int32, l1 int32) int64 {
	s := m.M
	var a, d, e, f, k int64
	var g, l, n, b, o, h, p, q, r, i, c, j int32
	a = base.I64_extend_i32_s(l0) - 1
	d = a * 365
	if 0 < l0 {
		g = base.I32_wrap_i64(a)
		l = base.I32_div_u_s(g, int32(400))
		n = base.I32_div_u_s(g, int32(100))
		e = base.I64_extend_i32_u(l) + (d + int64(uint64(a)>>2)&1073741823) + 1721423
		f = base.I64_extend_i32_u(n)
	} else {
		b = 0 - l0
		o = base.I32_div_u_s(b, int32(400))
		h = -1
		p = base.I32_div_u_s(b, int32(100))
		e = base.I64_extend_i32_s(1721422-int32(uint32(b)>>2)) + base.I64_extend_i32_s(o^h) + d
		f = base.I64_extend_i32_s(p ^ h)
	}
	if l0&3 != 0 {
		c = 0
	} else {
		q = base.I32_rem_s(l0, int32(100))
		if q != 0 {
			c = 12
		} else {
			r = base.I32_rem_s(l0, int32(400))
			if r != 0 {
				i = 0
			} else {
				i = 12
			}
			c = i
		}
	}
	j = 1
	k = int64(*(*int16)(unsafe.Add(s, uint32(c<<(uint(j)%32)+l1<<(uint(j)%32))+uint32(_consts[85]))))
	return k + (e - f) - 2440585
}
func Fn9403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, e, s, t, f, u, g, h, i, j, v, k, w, x, l int32
	var y, z, A, n, B, c int32
	var C, o, p, q int64
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < r {
		c = d
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if e&1 == 0 {
		goto b
	}
	k = e
c:
	if k&2 == 0 {
		goto d
	}
e:
	C = int64(*(*int32)(unsafe.Add(a, uint32(l0)+80)))
	o = 12
	p = base.I64_rem_s(C*o+17, int64(19))
	if p < 0 {
		goto f
	}
	q = o
g:
	c = base.B2i32(q <= p)
a:
	m.StepsLeft = b
	return c
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+124))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	f = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < u {
		c = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&20 == 4 {
		goto h
	}
	h = -12
i:
	i = h&g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(i)
	j = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < v {
		c = j
		goto a
	}
	k = i
	goto c
h:
	h = -10
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+128))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < y {
		c = l
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	A = z | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(A)
	n = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < B {
		c = n
		goto a
	}
	goto e
f:
	q = -7
	goto g
}
func Fn9434(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bv, d, F, G, H, I, J, K, L, bw, bx, by, N, bz, O, bA int32
	var b, e, bB, P, Q, R, f, S, T, U, V, g, W, X, Y, Z int32
	var h, aa, ab, ac, ad, i, ae, af, ag, ah, j, ai, aj, ak, al, k int32
	var am, an, ao, ap, l, aq, ar, as, at, n, au, av, aw, ax, o, ay int32
	var az, aA, aB, p, aC, aD, aE, aF, q, aG, aH, aI, aJ, r, aK, aL int32
	var aM, aN, s, aO, aP, aQ, aR, t, aS, aT, aU, aV, u, aW, aX, aY int32
	var aZ, v, a0, a1, a2, a3, w, a4, a5, a6, a7, x, a8, a9, ba, bb int32
	var y, bc, bd, be, bf, z, bg, bh, bi, bj, A, bk, bl, bm, bn, B int32
	var bo, C, bC, bp, bq, br, D, bs, bt, bu, bD, bE, bF, E, bG, bH int32
	var bI int32
	bv = m.G0
	d = bv - 16
	m.G0 = d
	if 1977 <= l1 {
		goto b
	}
	I = 1976 - l1
	J = 65
	K = base.I32_div_u_s(I, J)
	L = base.B2i32(uint32(I-K*J) < 33) - K<<1 - 2
c:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bw&8 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1 + L - 579
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if N == 127 {
		goto f
	}
	E = N
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(E)
	bG = E + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bI = bH & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bI)
	m.G0 = d + 16
	m.StepsLeft = c
	return
b:
	F = l1 - 1977
	G = 65
	H = base.I32_div_u_s(F, G)
	L = H<<1 | base.B2i32(31 < uint32(F-H*G))
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+128))
	m.StepsLeft = c - 1
	m.T0[by].(func(*base.Module, int32, int32))(m, l0, d+12)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bz)
	O = 24
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	b = base.I32_extend8_s(bA)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	bB = base.B2i32(base.I32_extend8_s(e) <= b)
	P = 127
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	R = base.I32_extend8_s(Q)
	if base.I32_extend8_s(e) <= b {
		goto i
	}
	f = e
j:
	S = base.B2i32(b < R) & base.B2i32(R < base.I32_extend8_s(f))
	if S != 0 {
		goto k
	}
	T = 0 - (bB | base.B2i32(e == P))
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	V = base.I32_extend8_s(U)
	if S != 0 {
		goto m
	}
	g = f
n:
	W = base.B2i32(b < V) & base.B2i32(V < base.I32_extend8_s(g))
	if W != 0 {
		goto o
	}
	X = T
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	Z = base.I32_extend8_s(Y)
	if W != 0 {
		goto q
	}
	h = g
r:
	aa = base.B2i32(b < Z) & base.B2i32(Z < base.I32_extend8_s(h))
	if aa != 0 {
		goto s
	}
	ab = X
t:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	ad = base.I32_extend8_s(ac)
	if aa != 0 {
		goto u
	}
	i = h
v:
	ae = base.B2i32(b < ad) & base.B2i32(ad < base.I32_extend8_s(i))
	if ae != 0 {
		goto w
	}
	af = ab
x:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	ah = base.I32_extend8_s(ag)
	if ae != 0 {
		goto y
	}
	j = i
z:
	ai = base.B2i32(b < ah) & base.B2i32(ah < base.I32_extend8_s(j))
	if ai != 0 {
		goto A
	}
	aj = af
B:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	al = base.I32_extend8_s(ak)
	if ai != 0 {
		goto C
	}
	k = j
D:
	am = base.B2i32(b < al) & base.B2i32(al < base.I32_extend8_s(k))
	if am != 0 {
		goto E
	}
	an = aj
F:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	ap = base.I32_extend8_s(ao)
	if am != 0 {
		goto G
	}
	l = k
H:
	aq = base.B2i32(b < ap) & base.B2i32(ap < base.I32_extend8_s(l))
	if aq != 0 {
		goto I
	}
	ar = an
J:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	at = base.I32_extend8_s(as)
	if aq != 0 {
		goto K
	}
	n = l
L:
	au = base.B2i32(b < at) & base.B2i32(at < base.I32_extend8_s(n))
	if au != 0 {
		goto M
	}
	av = ar
N:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	ax = base.I32_extend8_s(aw)
	if au != 0 {
		goto O
	}
	o = n
P:
	ay = base.B2i32(b < ax) & base.B2i32(ax < base.I32_extend8_s(o))
	if ay != 0 {
		goto Q
	}
	az = av
R:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	aB = base.I32_extend8_s(aA)
	if ay != 0 {
		goto S
	}
	p = o
T:
	aC = base.B2i32(b < aB) & base.B2i32(aB < base.I32_extend8_s(p))
	if aC != 0 {
		goto U
	}
	aD = az
V:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	aF = base.I32_extend8_s(aE)
	if aC != 0 {
		goto W
	}
	q = p
X:
	aG = base.B2i32(b < aF) & base.B2i32(aF < base.I32_extend8_s(q))
	if aG != 0 {
		goto Y
	}
	aH = aD
Z:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	aJ = base.I32_extend8_s(aI)
	if aG != 0 {
		goto aa
	}
	r = q
ab:
	aK = base.B2i32(b < aJ) & base.B2i32(aJ < base.I32_extend8_s(r))
	if aK != 0 {
		goto ac
	}
	aL = aH
ad:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	aN = base.I32_extend8_s(aM)
	if aK != 0 {
		goto ae
	}
	s = r
af:
	aO = base.B2i32(b < aN) & base.B2i32(aN < base.I32_extend8_s(s))
	if aO != 0 {
		goto ag
	}
	aP = aL
ah:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	aR = base.I32_extend8_s(aQ)
	if aO != 0 {
		goto ai
	}
	t = s
aj:
	aS = base.B2i32(b < aR) & base.B2i32(aR < base.I32_extend8_s(t))
	if aS != 0 {
		goto ak
	}
	aT = aP
al:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	aV = base.I32_extend8_s(aU)
	if aS != 0 {
		goto am
	}
	u = t
an:
	aW = base.B2i32(b < aV) & base.B2i32(aV < base.I32_extend8_s(u))
	if aW != 0 {
		goto ao
	}
	aX = aT
ap:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	aZ = base.I32_extend8_s(aY)
	if aW != 0 {
		goto aq
	}
	v = u
ar:
	a0 = base.B2i32(b < aZ) & base.B2i32(aZ < base.I32_extend8_s(v))
	if a0 != 0 {
		goto as
	}
	a1 = aX
at:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	a3 = base.I32_extend8_s(a2)
	if a0 != 0 {
		goto au
	}
	w = v
av:
	a4 = base.B2i32(b < a3) & base.B2i32(a3 < base.I32_extend8_s(w))
	if a4 != 0 {
		goto aw
	}
	a5 = a1
ax:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	a7 = base.I32_extend8_s(a6)
	if a4 != 0 {
		goto ay
	}
	x = w
az:
	a8 = base.B2i32(b < a7) & base.B2i32(a7 < base.I32_extend8_s(x))
	if a8 != 0 {
		goto aA
	}
	a9 = a5
aB:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	bb = base.I32_extend8_s(ba)
	if a8 != 0 {
		goto aC
	}
	y = x
aD:
	bc = base.B2i32(b < bb) & base.B2i32(bb < base.I32_extend8_s(y))
	if bc != 0 {
		goto aE
	}
	bd = a9
aF:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	bf = base.I32_extend8_s(be)
	if bc != 0 {
		goto aG
	}
	z = y
aH:
	bg = base.B2i32(b < bf) & base.B2i32(bf < base.I32_extend8_s(z))
	if bg != 0 {
		goto aI
	}
	bh = bd
aJ:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	bj = base.I32_extend8_s(bi)
	if bg != 0 {
		goto aK
	}
	A = z
aL:
	bk = base.B2i32(b < bj) & base.B2i32(bj < base.I32_extend8_s(A))
	if bk != 0 {
		goto aM
	}
	bl = bh
aN:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	bn = base.I32_extend8_s(bm)
	if bk != 0 {
		goto aO
	}
	B = A
aP:
	bo = base.B2i32(b < bn) & base.B2i32(bn < base.I32_extend8_s(B))
	if bo != 0 {
		goto aQ
	}
	C = bl
aR:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	bp = base.I32_extend8_s(bC)
	if bo != 0 {
		goto aS
	}
	bq = B
aT:
	if bp < base.I32_extend8_s(bq) {
		goto aU
	}
	br = C
aV:
	if b < bp {
		goto aW
	}
	D = C
aX:
	if 0 <= D {
		goto aY
	}
a:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bE = bD + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	E = bF
	goto g
i:
	f = P
	goto j
k:
	T = 1
	goto l
m:
	g = Q
	goto n
o:
	X = 2
	goto p
q:
	h = U
	goto r
s:
	ab = 3
	goto t
u:
	i = Y
	goto v
w:
	af = 4
	goto x
y:
	j = ac
	goto z
A:
	aj = 5
	goto B
C:
	k = ag
	goto D
E:
	an = 6
	goto F
G:
	l = ak
	goto H
I:
	ar = 7
	goto J
K:
	n = ao
	goto L
M:
	av = 8
	goto N
O:
	o = as
	goto P
Q:
	az = 9
	goto R
S:
	p = aw
	goto T
U:
	aD = 10
	goto V
W:
	q = aA
	goto X
Y:
	aH = 11
	goto Z
aa:
	r = aE
	goto ab
ac:
	aL = 12
	goto ad
ae:
	s = aI
	goto af
ag:
	aP = 13
	goto ah
ai:
	t = aM
	goto aj
ak:
	aT = 14
	goto al
am:
	u = aQ
	goto an
ao:
	aX = 15
	goto ap
aq:
	v = aU
	goto ar
as:
	a1 = 16
	goto at
au:
	w = aY
	goto av
aw:
	a5 = 17
	goto ax
ay:
	x = a2
	goto az
aA:
	a9 = 18
	goto aB
aC:
	y = a6
	goto aD
aE:
	bd = 19
	goto aF
aG:
	z = ba
	goto aH
aI:
	bh = 20
	goto aJ
aK:
	A = be
	goto aL
aM:
	bl = 21
	goto aN
aO:
	B = bi
	goto aP
aQ:
	C = 22
	goto aR
aS:
	bq = bm
	goto aT
aU:
	br = 23
	goto aV
aW:
	D = br
	goto aX
aY:
	bs = 1
	bt = b + bs
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(D+(l0+100)))) = uint8(bt)
	bu = O - bs
	if bu != 0 {
		O = bu
		goto h
	}
	goto a
	goto a
}
func Fn9470(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, i, c, A, S, B, T, j, C, U, s, t, V, g, u, D int32
	var v, E, W, X, F, Y, k, G, Z, w, x, aa, h, y, H, z int32
	var I, ab, l, ac, d, n, ad, ae, f, o, J, p, K, q, L, r int32
	var N, af, e, O, P, ag, Q int32
	var ah float64
	var ai int64
	R = m.G0
	i = R - 16
	m.G0 = i
	m.StepsLeft = b - 1
	c = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		A = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25543456
		*(*int32)(unsafe.Add(a, uint32(c)+136)) = A
		*(*int64)(unsafe.Add(a, uint32(c)+128)) = 0
		S = 2
		*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(S)
		*(*int32)(unsafe.Add(a, uint32(c))) = 25857564
		B = c + 160
		T = m.G0
		j = T - 32
		m.G0 = j
		C = *(*int32)(unsafe.Add(a, _consts[86]))
		if C == 0 {
			*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
			m.StepsLeft = b - 1
			U = Fn8475(m, j+28)
			a = m.M
			b = m.StepsLeft
			s = U
		} else {
			s = C
		}
		if B == s {
		} else {
			t = c + 164
			V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			if V != 2 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(B)+28))
				if g == 0 {
				} else {
					u = *(*int32)(unsafe.Add(a, uint32(g)+8))
					D = 0
					if base.B2i32(u == D)|base.B2i32(u == 25542640) == D {
						m.StepsLeft = b - 1
						Fn1062(m, u)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					v = *(*int32)(unsafe.Add(a, uint32(g)+4))
					E = 0
					if base.B2i32(v == E)|base.B2i32(v == 25542640) == E {
						m.StepsLeft = b - 1
						Fn1062(m, v)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if g == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, g)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			W = 0
			*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(W)
			m.StepsLeft = b - 1
			Fn8478(m, t, s+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = j + 32
		X = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(X)
		*(*int32)(unsafe.Add(a, uint32(c)+196)) = 25543456
		F = c + 196
		Y = m.G0
		k = Y - 32
		m.G0 = k
		G = *(*int32)(unsafe.Add(a, _consts[86]))
		if G == 0 {
			*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
			m.StepsLeft = b - 1
			Z = Fn8475(m, k+28)
			a = m.M
			b = m.StepsLeft
			w = Z
		} else {
			w = G
		}
		if F == w {
		} else {
			x = c + 200
			aa = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
			if aa != 2 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(F)+28))
				if h == 0 {
				} else {
					y = *(*int32)(unsafe.Add(a, uint32(h)+8))
					H = 0
					if base.B2i32(y == H)|base.B2i32(y == 25542640) == H {
						m.StepsLeft = b - 1
						Fn1062(m, y)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					z = *(*int32)(unsafe.Add(a, uint32(h)+4))
					I = 0
					if base.B2i32(z == I)|base.B2i32(z == 25542640) == I {
						m.StepsLeft = b - 1
						Fn1062(m, z)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if h == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, h)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			ab = 0
			*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ab)
			m.StepsLeft = b - 1
			Fn8478(m, x, w+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = k + 32
		m.StepsLeft = b - 1
		l = Fn8960(m, c, l0)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l))) = 25879316
		ah = *(*float64)(unsafe.Add(a, uint32(l0)+232))
		*(*float64)(unsafe.Add(a, uint32(l)+232)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(l0)+240))
		*(*int64)(unsafe.Add(a, uint32(l)+240)) = ai
		ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+248)))
		*(*uint16)(unsafe.Add(a, uint32(l)+248)) = uint16(ac)
		d = 0
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
		n = i + 12
		ad = *(*int32)(unsafe.Add(a, uint32(n)))
		if d < ad {
		} else {
			ae = *(*int32)(unsafe.Add(a, _consts[87]))
			if ae == 0 {
				*(*int32)(unsafe.Add(a, _consts[87])) = 1
				m.StepsLeft = b - 1
				f = Fn926(m, 8572600)
				a = m.M
				b = m.StepsLeft
				if f == 0 {
					e = d
				} else {
					o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
					if uint32((o-65)&255) < 26 {
						J = o | 32
					} else {
						J = o
					}
					if base.B2i32(o == 0)|base.B2i32(J != 116) != 0 {
						e = d
					} else {
						p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
						if uint32((p-65)&255) < 26 {
							K = p | 32
						} else {
							K = p
						}
						if base.B2i32(p == 0)|base.B2i32(K != 114) != 0 {
							e = d
						} else {
							q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
							if uint32((q-65)&255) < 26 {
								L = q | 32
							} else {
								L = q
							}
							if base.B2i32(q == 0)|base.B2i32(L != 117) != 0 {
								e = d
							} else {
								r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
								if uint32((r-65)&255) < 26 {
									N = r | 32
								} else {
									N = r
								}
								if base.B2i32(r == 0)|base.B2i32(N != 101) != 0 {
									e = d
								} else {
									af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
									if af != 0 {
										e = d
									} else {
										e = 1
									}
								}
							}
						}
					}
				}
				m.StepsLeft = b - 1
				O = Fn9481(m, 8505271, e, n)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, _consts[88])) = O
				P = *(*int32)(unsafe.Add(a, uint32(n)))
				if P <= 0 {
					ag = *(*int32)(unsafe.Add(a, uint32(O)+16))
					*(*int32)(unsafe.Add(a, _consts[89])) = ag
				} else {
				}
				*(*int32)(unsafe.Add(a, _consts[90])) = P
			} else {
				Q = *(*int32)(unsafe.Add(a, _consts[90]))
				if Q <= 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(n))) = Q
				}
			}
		}
		*(*int32)(unsafe.Add(a, _consts[91])) = 5440
		*(*int32)(unsafe.Add(a, _consts[92])) = 1363
	} else {
	}
	m.G0 = i + 16
	m.StepsLeft = b
	return c
}
func Fn9476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, aA, N, i, O, P, Q, R, o, S, p, T, U, V, W, X int32
	var aB, Y, Z, aa, h, aC, ab, aD, aE, ac, aF, ad, aG, ae, af, j int32
	var e, q, r, k, ag, aH, ah, f, d, aI, aJ, aK, s, t, l, aL int32
	var aM, c, n, aN, u, v, aO, ai, w, x, aj, ak, al, y, z, aP int32
	var am, A, B, C, aQ, an, ao, D, E, ap, aq, ar, as, F, G, aR int32
	var at, au, H, aS, av, I, aT, aU, g, aV, J, aw, ax, aW, aX, K int32
	var L, ay, aY int32
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az <= 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, _consts[88]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+140))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	s = aK + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aL <= l {
		goto k
	}
	av = -1
l:
	g = av
c:
	if uint32(g) < 2 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aV {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[88]))
	aw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if g < aw {
		goto g
	}
	ax = g - aw
	aW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aW <= ax {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(aX+ax<<2)))
	if K != 0 {
		goto m
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if l1 < aA {
		goto n
	}
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+158)))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+157)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l0)+156)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if h != aC {
		j = aa
		e = h
		q = Z
		r = Y
		goto h
	}
	if 0 < h {
		goto o
	}
	ac = 0 - h
	aF = base.I32_div_u_s(ac, int32(100))
	ad = -1
	aG = base.I32_div_u_s(ac, int32(400))
	ae = aF ^ ad
	af = aG ^ ad
p:
	j = aa
	e = h
	q = Z
	r = af + Y - ae + 2
h:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	ag = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(ag)
	aH = base.B2i32(0 < e)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH
	if 0 < e {
		goto q
	}
	ah = k - e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
	goto j
n:
	N = l1 - 1721424
	i = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i32_s(N), float64(4)), float64(1464)), float64(1461))))
	O = i - 1
	P = 2
	Q = 0
	if Q < i {
		goto s
	}
	R = int32(uint32(Q-i)>>(uint(P)%32)) ^ -1
t:
	o = N - R + O*-365
	S = o + 1
	p = i & 3
	if p != 0 {
		goto u
	}
	T = 25873440
v:
	if p != 0 {
		goto w
	}
	U = 1
x:
	if p != 0 {
		goto y
	}
	V = 60
z:
	if V <= o {
		goto A
	}
	W = 0
B:
	X = base.I32_div_s((W+o)*12+6, int32(367))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(T+X<<1))))
	j = X
	e = i
	q = S - aB
	r = S
	goto h
s:
	R = int32(uint32(O) >> (uint(P) % 32))
	goto t
u:
	T = 25873472
	goto v
w:
	U = 2
	goto x
y:
	V = 59
	goto z
A:
	W = U
	goto B
o:
	ab = h - 1
	aD = base.I32_div_u_s(ab, int32(100))
	aE = base.I32_div_u_s(ab, int32(400))
	ae = aD
	af = aE
	goto p
q:
	ah = e
	goto r
d:
	m.StepsLeft = b
	return
a:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = aU
	goto c
e:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = aT + I
	goto c
k:
	if base.B2i32(4294967264 < uint32(t-32))&base.B2i32(4294967284 <= uint32(s-13)) == 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(aM < 2)|base.B2i32(c <= 0) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(n+c<<2-4)))
	if aN != -2147483391 {
		goto b
	}
	if d <= -32769 {
		goto D
	}
	if d <= 32767 {
		goto E
	}
	y = n
	z = l
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if aP != 0 {
		I = z
		goto e
	}
	am = z + 1
	if c != am {
		y = y + 4
		z = am
		goto F
	}
b:
	if c <= 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if d <= -32769 {
		goto G
	}
	if d <= 32767 {
		goto H
	}
	F = c<<2 + A - 4
	G = c + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if aR != 0 {
		goto J
	}
	at = 1
	au = G - at
	if uint32(at) < uint32(au) {
		F = F - 4
		G = au
		goto I
	}
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	g = -1
	goto c
D:
	u = n
	v = l
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if aO == -2147483391 {
		I = v
		goto e
	}
	ai = v + 1
	if c != ai {
		u = u + 4
		v = ai
		goto K
	}
	goto b
E:
	w = n
	x = l
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj <= s<<8|d<<16|t {
		goto M
	}
	ak = 0
N:
	if ak != 0 {
		I = x
		goto e
	}
	al = x + 1
	if c != al {
		w = w + 4
		x = al
		goto L
	}
	goto b
M:
	ak = aj
	goto N
f:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = H + aS
	goto l
O:
	H = E - 2
	goto f
J:
	H = G - 2
	goto f
P:
	H = C - 2
	goto f
G:
	B = c<<2 + A - 4
	C = c + 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ == -2147483391 {
		goto P
	}
	an = 1
	ao = C - an
	if uint32(an) < uint32(ao) {
		B = B - 4
		C = ao
		goto Q
	}
	goto a
H:
	D = c<<2 + A - 4
	E = c + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if ap <= s<<8|d<<16|t {
		goto S
	}
	aq = 0
T:
	if aq != 0 {
		goto O
	}
	ar = 1
	as = E - ar
	if uint32(ar) < uint32(as) {
		D = D - 4
		E = as
		goto R
	}
	goto a
S:
	aq = ap
	goto T
m:
	if K == -2147483391 {
		goto U
	}
	L = 1 - K>>16
V:
	ay = L + d
	if base.B2i32(L < 0) != base.B2i32(ay < d) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	aY = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	goto d
U:
	L = 2
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
}
func Fn9478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, n, g, c, h, d, i, j, o, p, e, k, q, b int32
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1<<4+l2<<2)+uint32(_consts[93])))
	b = q
a:
	return b
c:
	g = 1
	if uint32(g) < uint32(l2-3) {
		b = g
		goto a
	}
	c = -2147338964
	h = *(*int32)(unsafe.Add(a, _consts[89]))
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h < i {
		b = c
		goto a
	}
	j = h - i
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o <= j {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(p+j<<2)))
	if e == 0 {
		b = c
		goto a
	}
	if e == -2147483391 {
		goto d
	}
	k = 144683 - e>>16
e:
	return k
b:
	if uint32(l2) < 2 {
		b = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[88]))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	return l + n - 1
d:
	k = 144684
	goto e
}
func Fn9506(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, e, j, k, p, f, l, q, g, n, r, o int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25879776
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c)+52))
		h = 0
		if base.B2i32(d == h)|base.B2i32(d == 25542640) == h {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		i = *(*int32)(unsafe.Add(b, uint32(c)+4))
		if 0 < i {
			e = 0
			j = i
			k = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				p = *(*int32)(unsafe.Add(b, uint32(c)+8))
				f = *(*int32)(unsafe.Add(b, uint32(p+e)))
				l = 0
				if base.B2i32(f == l)|base.B2i32(f == 25542640) == l {
					m.StepsLeft = a - 1
					Fn1062(m, f)
					b = m.M
					a = m.StepsLeft
					q = *(*int32)(unsafe.Add(b, uint32(c)+4))
					g = q
				} else {
					g = j
				}
				n = k + 1
				if n < g {
					e = e + 4
					j = g
					k = n
					continue
				}
				break
				break
			}
		} else {
		}
		r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
		if r == 0 {
		} else {
			o = *(*int32)(unsafe.Add(b, uint32(c)+8))
			if o == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, o)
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
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn9574(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Q, o, R, S, h, y, T, U, j, c, p, d, V, z, A int32
	var W, e, q, k, B, X, C, Y, Z, r, aa, ab, ac, ad, ae, D int32
	var E, af, ag, ah, ai, F, aj, ak, s, G, H, t, al, i, n, u int32
	var f, am, I, J, an, g, v, l, K, ao, L, ap, aq, w, ar, as int32
	var at, au, av, N, O, aw, ax, ay, az, P, aA, aB, aC, aD, aE int32
	_, _, _, _ = aa, ad, ar, au
	x = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x < Q {
		goto c
	}
	o = base.I32_wrap_i64(l1) - 51200
	if 0 <= o {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
h:
	S = *(*int32)(unsafe.Add(a, _consts[95]))
	h = *(*int32)(unsafe.Add(a, uint32(S+o<<2)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = y
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(y)
	if h != 0 {
		goto i
	}
	j = x
j:
	c = l0 + 28
	p = m.G0
	d = p + -64
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < V {
		goto a
	}
	z = 0
	if h|base.B2i32(j == z) != 0 {
		goto k
	}
	A = z
l:
	if A == 0 {
		goto m
	}
	if j < 0 {
		goto n
	}
	e = j
o:
	if e <= 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	B = q + k
	if B == h {
		goto p
	}
	if base.B2i32(uint32(h) < uint32(q))|base.B2i32(uint32(B) <= uint32(h)) != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e < Z-k {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p + -47
	m.StepsLeft = b - 1
	aa = Fn8440(m, p+-56, h, e, l2)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	ad = Fn8440(m, c, ab, ac, l2)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae == r {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d - -64
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s < G {
		goto q
	}
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aC {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	goto c
f:
	R = *(*int32)(unsafe.Add(a, _consts[94]))
	if o < R {
		goto h
	}
	goto g
i:
	m.StepsLeft = b - 1
	U = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	j = U
	goto j
k:
	A = base.B2i32(-1 <= j)
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
n:
	m.StepsLeft = b - 1
	W = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	e = W
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(X-k <= e) {
		C = e + k
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = C
		Y = 0
		*(*uint8)(unsafe.Add(a, uint32(C+q))) = uint8(Y)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto a
d:
	E = 0
	m.StepsLeft = b - 1
	af = Fn8438(m, c, e+k+1, E, l2)
	a = m.M
	b = m.StepsLeft
	if af == E {
		goto a
	}
	if e != 0 {
		goto s
	}
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	F = ai + e
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+F))) = uint8(ak)
	goto a
s:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, ag+ah, h, e)
	goto t
q:
	H = 0
	if H < s {
		goto u
	}
	t = H
v:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = t + al
	n = G - t
	u = m.G0
	f = u + -64
	m.G0 = f
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < am {
		goto b
	}
	I = 0
	if i|base.B2i32(n == I) != 0 {
		goto w
	}
	J = I
x:
	if J == 0 {
		goto y
	}
	if n < 0 {
		goto z
	}
	g = n
A:
	if g <= 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+52))
	K = v + l
	if K == i {
		goto B
	}
	if base.B2i32(uint32(i) < uint32(v))|base.B2i32(uint32(K) <= uint32(i)) != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g < aq-l {
		goto e
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u + -47
	m.StepsLeft = b - 1
	ar = Fn8440(m, u+-56, i, g, l2)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	au = Fn8440(m, c, as, at, l2)
	a = m.M
	b = m.StepsLeft
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if av == w {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if N == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f - -64
	goto r
u:
	t = s
	goto v
w:
	J = base.B2i32(-1 <= n)
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
z:
	m.StepsLeft = b - 1
	an = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	g = an
	goto A
B:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(ao-l <= g) {
		L = g + l
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = L
		ap = 0
		*(*uint8)(unsafe.Add(a, uint32(L+v))) = uint8(ap)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto b
e:
	O = 0
	m.StepsLeft = b - 1
	aw = Fn8438(m, c, g+l+1, O, l2)
	a = m.M
	b = m.StepsLeft
	if aw == O {
		goto b
	}
	if g != 0 {
		goto C
	}
D:
	az = *(*int32)(unsafe.Add(a, uint32(c)+52))
	P = az + g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(aA+P))) = uint8(aB)
	goto b
C:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, ax+ay, i, g)
	goto D
}
func Fn9579(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, G, g int64
	var H, d, I, c, o, p, q, r, J, h, s, K, L, N, t, u int32
	var v, O, e, f, P, w, x, Q, R, i, y, z, A, B, j, C int32
	var S, k, D, T, l, E, U, F int32
	n = 0
	H = m.G0
	d = H + -64
	m.G0 = d
	I = m.G0
	c = I - 96
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto h
	}
	p = -1
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	if q < 0 {
		h = p
		goto a
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if r < 0 {
		h = p
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[96])))
	h = J + r
a:
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[97])))
	m.StepsLeft = b - 1
	K = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < L {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[98]))
	if N != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 1
	m.StepsLeft = b - 1
	Fn9562(m, l1)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[99])) = u
	if u <= 0 {
		goto b
	}
k:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	e = 25883410
c:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 45
	m.StepsLeft = b - 1
	Fn9570(m, d, c+8, l1)
	a = m.M
	b = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if P == f {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if w == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = c + 96
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Q {
		g = n
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(R) {
		goto l
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)+56))
	g = G
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+52))
	y = 0
	if base.B2i32(i == y)|base.B2i32(i == 25542640) == y {
		goto m
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < z {
		goto o
	}
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if U == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = d - -64
	m.StepsLeft = b
	return g
h:
	m.StepsLeft = b - 1
	Fn9505(m, d, o, l1)
	a = m.M
	b = m.StepsLeft
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	e = 25883410
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	O = *(*int32)(unsafe.Add(a, _consts[100]))
	e = O
	goto c
j:
	t = *(*int32)(unsafe.Add(a, _consts[99]))
	if t <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	g = n
	goto f
m:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	A = 0
	B = A
	j = A
	C = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(S+j)))
	D = 0
	if base.B2i32(k == D)|base.B2i32(k == 25542640) == D {
		goto r
	}
	l = C
s:
	E = B + 1
	if E < l {
		B = E
		j = j + 4
		C = l
		goto q
	}
	goto p
r:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = T
	goto s
}
func Fn9594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var h, i, j, b, k, t, f, u, v, l, d, n, o, p, q, e int32
	var g, r, s, w, x int32
	h = 3
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(j+l1<<(uint(h)%32))))
	if 0 <= b {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f+(b^-1)))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f-b))))
	l = f
	d = u<<8 | v
b:
	n = l3 + 1
	if n < d {
		goto c
	}
	o = n
d:
	p = l + 2
	q = b >> 31
	e = l3
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = e + 1
	if d <= g {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(j+l2<<(uint(h)%32))))
	s = r >> 31
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+(p+(b^q-q))))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p+(r^s-s+e)))))
	if w == x {
		e = g
		goto e
	}
	m.StepsLeft = c
	return g
a:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k+b))))
	l = k
	d = t
	goto b
c:
	o = d
	goto d
f:
	m.StepsLeft = c
	return o
}
func Fn9601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, h, f, i, e, j, o, g, k, l, p int32
	n = l1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c != 0 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a
	return o
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = h
	*(*uint8)(unsafe.Add(b, uint32(l+(k-h)))) = uint8(n)
	p = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a
	return p
b:
	if d != 0 {
		goto e
	}
f:
	if c != 25542640 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = g
	k = e
	l = g
	goto a
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = d + 1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d < f {
		goto i
	}
	i = f
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = i << 1
	if e <= h {
		i = e
		goto j
	}
	if i == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	j = Fn1061(m, e)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		g = j
		goto b
	}
	if c != 25542640 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 0
	goto d
i:
	k = f
	l = c
	goto a
k:
	g = 25542640
	goto b
l:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto m
e:
	base.MemoryCopy(m, g+(e-d), c+(f-d), d)
	goto f
g:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto h
}
func Fn9619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, q, g, r, s, t, u, v, w, x, h, i, d, e, j, y int32
	var z, k, l, A, n, B, o, C, D, p, c int32
	f = 0
	if l0 == l1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	r = *(*int32)(unsafe.Add(a, uint32(q-g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t-g)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if s != v {
		c = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != x {
		c = f
		goto a
	}
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i <= 0 {
		c = h
		goto a
	}
	d = 60
	e = f
	j = i
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0+d))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1+d))))
	if y != z {
		goto b
	}
	k = l0 + e
	l = 40
	A = *(*int32)(unsafe.Add(a, uint32(k+l)))
	n = l1 + e
	B = *(*int32)(unsafe.Add(a, uint32(n+l)))
	if A != B {
		goto b
	}
	o = 16
	C = *(*int32)(unsafe.Add(a, uint32(k+o)))
	D = *(*int32)(unsafe.Add(a, uint32(n+o)))
	if C != D {
		goto b
	}
	p = j - 1
	if p != 0 {
		d = d + 2
		e = e + 4
		j = p
		goto d
	}
	c = h
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
e:
	c = 0
	goto a
b:
	goto e
}
func Fn9657(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, d, e, h, f, g, q, i, r, j, s, k, t, l int32
	var n int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25884888
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25884864
	c = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if c != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		p = *(*int32)(unsafe.Add(a, uint32(o)+4))
		m.StepsLeft = b - 1
		m.T0[p].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b - 1
	Fn9547(m, l0+24)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
	} else {
		e = d - 4
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		if h != 0 {
			f = h << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				g = f + d
				*(*int32)(unsafe.Add(a, uint32(g+-64))) = 25837860
				q = int32(*(*uint8)(unsafe.Add(a, uint32(g-60))))
				if q&4 == 0 {
				} else {
					i = g - 48
					r = *(*int32)(unsafe.Add(a, uint32(i)))
					j = r - 4
					s = *(*int32)(unsafe.Add(a, uint32(j)))
					k = s - 1
					*(*int32)(unsafe.Add(a, uint32(j))) = k
					if k != 0 {
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(i)))
						l = t - 4
						if l == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, l)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				n = f + -64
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
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9668(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, l, n, d, o, e, p, f, q, r, g, s, h, t int32
	var i int32
	if l0 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		if c != 0 {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			m.StepsLeft = b - 1
			m.T0[k].(func(*base.Module, int32))(m, c)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25837860
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
		if l&4 == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			d = n - 4
			o = *(*int32)(unsafe.Add(a, uint32(d)))
			e = o - 1
			*(*int32)(unsafe.Add(a, uint32(d))) = e
			if e != 0 {
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
				f = p - 4
				if f == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, f)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
		if q&4 == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			g = r - 4
			s = *(*int32)(unsafe.Add(a, uint32(g)))
			h = s - 1
			*(*int32)(unsafe.Add(a, uint32(g))) = h
			if h != 0 {
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				i = t - 4
				if i == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, i)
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
func Fn9671(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, f, b, l, d, e, n, h, o, i, j, c int32
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if f < g {
		goto c
	}
	b = f >> 5
d:
	if b == 0 {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f&2 != 0 {
		goto e
	}
	d = l
f:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if e != 104 {
		goto g
	}
	if b < 2 {
		goto b
	}
h:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if n|32 != 105 {
		goto b
	}
	h = 1
	if b == 2 {
		c = h
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	i = o - 65
	j = (i<<14 | int32(uint32(i&65532)>>2)) & 65535
	if base.B2i32(9 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&771 == 0) != 0 {
		c = h
		goto a
	}
b:
	c = base.B2i32(e == 73)
a:
	return c
c:
	b = k
	goto d
e:
	d = l0 + 6
	goto f
g:
	if base.B2i32(e == 72)&base.B2i32(2 <= b) != 0 {
		goto h
	}
	if e != 105 {
		goto b
	}
	c = 1
	goto a
}
func Fn9672(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, g, b, f, j, d, e, k, l, n, c int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if g < h {
		goto d
	}
	b = g >> 5
e:
	if b == 0 {
		c = h
		goto a
	}
	f = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g&2 != 0 {
		goto f
	}
	d = j
g:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch e - 104 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto i
	case 7:
		c = f
		goto a
	default:
	}
	if base.B2i32(e == 56)|base.B2i32(e == 79) != 0 {
		c = f
		goto a
	}
i:
	if base.B2i32(e == 72)&base.B2i32(2 <= b) != 0 {
		goto c
	}
	if base.B2i32(e != 49)|base.B2i32(b < 2) != 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if k != 49 {
		goto b
	}
	if b == 2 {
		c = f
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if l == 32 {
		c = f
		goto a
	}
b:
	return 0
a:
	return c
d:
	b = i
	goto e
c:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	c = base.B2i32((n-79)&65503 == 0)
	goto a
h:
	if b < 2 {
		goto b
	}
	goto c
f:
	d = l0 + 6
	goto g
}
func Fn9722(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, k, f, p, g, l, e, n, o, q, h, r, s, i, t int32
	var u, j, v, w int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25886280
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	d = -1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 12
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(f)+28))
	g = d*k + k
	l = d
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = l + 1
	if p <= e {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	o = g + 12
	q = *(*int32)(unsafe.Add(b, uint32(n+g)))
	if q < 0 {
		g = o
		l = e
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(o+n-8)))
	if h == 0 {
		d = e
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(h)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+4))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	d = e
	goto b
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j != 0 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 0
	m.StepsLeft = a
	return l0
d:
	m.StepsLeft = a - 1
	Fn8591(m, f)
	b = m.M
	a = m.StepsLeft
	if c == 25542640 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
e:
	t = *(*int32)(unsafe.Add(b, uint32(i)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+4))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	goto f
g:
	v = *(*int32)(unsafe.Add(b, uint32(j)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+4))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	goto h
}
func Fn9749(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, o, y, p, z, f, g, A, h, q, B, r, C, s, t int32
	var i, j, k, u, v, w, l, x, n, D, E, F, G, e int32
	c = 0
	m.StepsLeft = b - 1
	d = Fn899(m, l1, 25886592, 25886676, c)
	a = m.M
	b = m.StepsLeft
	if d == c {
		e = c
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if o&1 != 0 {
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if p&1 != 0 {
		e = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = base.I32_extend16_s(o)
	if f < 0 {
		goto d
	}
	g = f >> 5
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = base.I32_extend16_s(p)
	if h < 0 {
		goto f
	}
	q = h >> 5
g:
	if g != q {
		e = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f&2 != 0 {
		goto h
	}
	r = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h&2 != 0 {
		goto j
	}
	s = C
k:
	t = g << 1
	i = 0
	if t == i {
		n = i
		goto b
	}
	j = r
	k = s
	u = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if v == w {
		goto m
	}
	n = v - w
b:
	if n != 0 {
		e = c
		goto a
	}
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	if D != E {
		e = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	e = base.B2i32(F == G)
a:
	m.StepsLeft = b
	return e
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y&1 != 0 {
		goto n
	}
	e = c
	goto a
d:
	g = z
	goto e
f:
	q = A
	goto g
h:
	r = l0 + 10
	goto i
j:
	s = d + 10
	goto k
m:
	l = 1
	x = u - l
	if x != 0 {
		j = j + l
		k = k + l
		u = x
		goto l
	}
	n = i
	goto b
}
func Fn9750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ah, f, g, ai, d, aj, v, ak, al, am, an, C, ao, D, ap int32
	var n, aq, o, p, ar, as, E, at, au, av, F, aw, ax, ay, G, az int32
	var aA, aB, H, aC, I, w, j, aD, aE, h, J, c, aF, aG, K, aH int32
	var aI, aJ, aK, L, aL, aM, N, aN, O, P, q, x, aO, aP, Q, R int32
	var aQ, y, S, aR, aS, T, U, aT, V, aU, aV, W, aW, X, aX, Y int32
	var z, k, i, r, aY, e, aZ, A, a0, a1, a2, a3, Z, a4, aa, a5 int32
	var s, a6, t, u, a7, a8, ab, a9, ba, bb, ac, bc, bd, be, ad, bf int32
	var bg, bh, ae, bi, af, B, ag int32
	_ = aM
	l = 0
	ah = m.G0
	f = ah + -64
	m.G0 = f
	g = l0 + 4
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l < ai {
		w = l
		goto c
	}
	if l1 == g {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if d == 0 {
		w = l
		goto c
	}
	if l2 != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	v = aj - d
	if v < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = v
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = ak + d
	n = v
e:
	if d <= 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aq {
		goto f
	}
	o = 0
	p = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if as != 0 {
		goto m
	}
	E = l1 + 4
n:
	at = *(*int32)(unsafe.Add(a, uint32(g)+124))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if av != 0 {
		goto o
	}
	F = l0 + 8
p:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1+F+p))))
	*(*uint16)(unsafe.Add(a, uint32(E+n<<1+p))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ay != 0 {
		goto q
	}
	G = l1 + 84
r:
	az = *(*int32)(unsafe.Add(a, uint32(g)+124))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+84))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aB != 0 {
		goto s
	}
	H = l0 + 88
t:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(az+H+o))))
	*(*uint8)(unsafe.Add(a, uint32(G+n+o))) = uint8(aC)
	I = o + 1
	if d != I {
		o = I
		p = p + 2
		goto l
	}
f:
	w = d
c:
	j = w
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if aD == 1 {
		goto v
	}
	z = j
w:
	k = l3 + z
	i = l0 + 136
	r = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r < aY {
		B = r
		goto g
	}
	if l1 == i {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if e == 0 {
		B = r
		goto g
	}
	if k != 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	A = aZ - e
	if A < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = A
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = a0 + e
	s = A
i:
	if e <= 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a6 {
		goto j
	}
	t = 0
	u = r
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a8 != 0 {
		goto z
	}
	ab = l1 + 4
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+124))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bb != 0 {
		goto B
	}
	ac = l0 + 140
C:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1+ac+u))))
	*(*uint16)(unsafe.Add(a, uint32(ab+s<<1+u))) = uint16(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if be != 0 {
		goto D
	}
	ad = l1 + 84
E:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+124))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+84))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bh != 0 {
		goto F
	}
	ae = l0 + 220
G:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bf+ae+t))))
	*(*uint8)(unsafe.Add(a, uint32(ad+s+t))) = uint8(bi)
	af = t + 1
	if e != af {
		t = af
		u = u + 2
		goto y
	}
j:
	B = e
g:
	ag = B
H:
	m.G0 = f - -64
	m.StepsLeft = b
	return ag + z
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = 0
	goto u
d:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l2 != al {
		goto I
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if an != 0 {
		goto J
	}
	C = 40
K:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	D = ao + l2
	if !(C-D < d) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = l2 + d
		n = D
		goto e
	}
I:
	m.StepsLeft = b - 1
	ap = Fn9499(m, l1, l2, d, l4)
	a = m.M
	b = m.StepsLeft
	n = ap
	goto e
J:
	C = am
	goto K
m:
	E = ar
	goto n
o:
	F = au
	goto p
q:
	G = ax
	goto r
s:
	H = aA
	goto t
v:
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	h = l2 + j
	J = 0
	c = J + (h - (l3 + j))
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if J < aF {
		goto a
	}
	if 0 < c {
		goto L
	}
	N = 0 - c
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	O = aN + h
	P = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	q = h - c
	x = (P - q) << 1
	if x != 0 {
		goto M
	}
	y = P
N:
	if q != y {
		goto O
	}
	V = q
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = V + c
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aU&4 == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = aV - 4
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aW - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = aX - 4
	if Y == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
b:
	z = c + j
	goto w
L:
	if h != 0 {
		goto Q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	K = aG - c
	if !(K < 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+124)) = K
		aH = *(*int32)(unsafe.Add(a, uint32(l1)+128))
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = aH + c
		goto a
	}
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if h != aI {
		goto R
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aK != 0 {
		goto S
	}
	L = 40
T:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if !(L-(aL+h) < c) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = h + c
		goto a
	}
R:
	m.StepsLeft = b - 1
	aM = Fn9499(m, l1, h, c, l4)
	a = m.M
	b = m.StepsLeft
	goto a
S:
	L = aJ
	goto T
M:
	if x != 0 {
		goto U
	}
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	y = aQ
	goto N
U:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aP != 0 {
		goto W
	}
	Q = l1 + 4
X:
	R = O<<1 + Q
	base.MemoryCopy(m, R, R+N<<1, x)
	goto V
W:
	Q = aO
	goto X
O:
	S = y - q
	if S != 0 {
		goto Y
	}
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	V = aT
	goto P
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aS != 0 {
		goto aa
	}
	T = l1 + 84
ab:
	U = T + O
	base.MemoryCopy(m, U, U+N, S)
	goto Z
aa:
	T = aR
	goto ab
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	ag = 0
	goto H
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if k != a1 {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a3 != 0 {
		goto ad
	}
	Z = 40
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aa = a4 + k
	if !(Z-aa < e) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = k + e
		s = aa
		goto i
	}
ac:
	m.StepsLeft = b - 1
	a5 = Fn9499(m, l1, k, e, l4)
	a = m.M
	b = m.StepsLeft
	s = a5
	goto i
ad:
	Z = a2
	goto ae
z:
	ab = a7
	goto A
B:
	ac = ba
	goto C
D:
	ad = bd
	goto E
F:
	ae = bg
	goto G
}
func Fn9754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, p, q, r, g, h, c, s, i, j, k, t, u, v, l, d int32
	var e, w, n, o int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if f <= 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if r != 0 {
		goto c
	}
	g = l0 + 88
d:
	h = f
	c = p + g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if s != l1&255 {
		goto f
	}
	m.StepsLeft = a
	return 1
a:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	if k <= 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+260))
	u = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if v != 0 {
		goto h
	}
	l = l0 + 220
i:
	d = k - 1
	e = t + l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	n = base.B2i32(l1&255 == w)
	if n == 0 {
		goto k
	}
b:
	m.StepsLeft = a
	return n
c:
	g = q
	goto d
f:
	i = 1
	j = h - i
	if j != 0 {
		h = j
		c = c + i
		goto e
	}
	goto a
g:
	m.StepsLeft = a
	return 0
h:
	l = u
	goto i
k:
	o = 1
	if d != 0 {
		d = d - o
		e = e + o
		goto j
	}
	goto b
	goto b
}
func Fn9776(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, i, j, f, k, l, v, g, n, w, h, o, x, p int32
	var y, q, r, z, s, A, t, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25887292
	d = l0 + 352
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879776
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c)+52))
		i = 0
		if base.B2i32(e == i)|base.B2i32(e == 25542640) == i {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		j = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if 0 < j {
			f = 0
			k = j
			l = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				v = *(*int32)(unsafe.Add(a, uint32(c)+8))
				g = *(*int32)(unsafe.Add(a, uint32(v+f)))
				n = 0
				if base.B2i32(g == n)|base.B2i32(g == 25542640) == n {
					m.StepsLeft = b - 1
					Fn1062(m, g)
					a = m.M
					b = m.StepsLeft
					w = *(*int32)(unsafe.Add(a, uint32(c)+4))
					h = w
				} else {
					h = k
				}
				o = l + 1
				if o < h {
					f = f + 4
					k = h
					l = o
					continue
				}
				break
				break
			}
		} else {
		}
		x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		if x == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(c)+8))
			if p == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, p)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 25882208
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+344)))
	if y == 1 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		if q != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, q)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		r = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+344)) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = r
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879664
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if z == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		if s == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, s)
			a = m.M
			b = m.StepsLeft
		}
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if A != 1 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if t != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, t)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		if u == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, u)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9777(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, i, j, f, k, l, v, g, n, w, h, o, x, p int32
	var y, q, r, z, s, A, t, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25887292
	d = l0 + 352
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879776
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c)+52))
		i = 0
		if base.B2i32(e == i)|base.B2i32(e == 25542640) == i {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		j = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if 0 < j {
			f = 0
			k = j
			l = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				v = *(*int32)(unsafe.Add(a, uint32(c)+8))
				g = *(*int32)(unsafe.Add(a, uint32(v+f)))
				n = 0
				if base.B2i32(g == n)|base.B2i32(g == 25542640) == n {
					m.StepsLeft = b - 1
					Fn1062(m, g)
					a = m.M
					b = m.StepsLeft
					w = *(*int32)(unsafe.Add(a, uint32(c)+4))
					h = w
				} else {
					h = k
				}
				o = l + 1
				if o < h {
					f = f + 4
					k = h
					l = o
					continue
				}
				break
				break
			}
		} else {
		}
		x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		if x == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(c)+8))
			if p == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, p)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 25882208
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+344)))
	if y == 1 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		if q != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, q)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		r = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+344)) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = r
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879664
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if z == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		if s == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, s)
			a = m.M
			b = m.StepsLeft
		}
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if A != 1 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if t != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, t)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		if u == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, u)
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
func Fn9828(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, k, e, f, l, n, g, o, h, p, i int32
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25888192
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+344)))
	if j == 1 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		if c != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+344)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = d
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 25882208
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if k == 1 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		if e != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+184)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = f
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l&4 == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		g = n - 4
		o = *(*int32)(unsafe.Add(a, uint32(g)))
		h = o - 1
		*(*int32)(unsafe.Add(a, uint32(g))) = h
		if h != 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			i = p - 4
			if i == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, f, k, l, c, n, o, p, g, q, r, s, t, d int32
	var u, h, v, w int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = i + j
	f = e - 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l2, f)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o + c
		p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		*(*int32)(unsafe.Add(a, uint32(l1)+32)) = p + c
	} else {
	}
	m.StepsLeft = b - 1
	Fn9841(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		m.StepsLeft = b
		return c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < q {
		m.StepsLeft = b
		return c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g+r-1 == c+f {
		m.StepsLeft = b
		return c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	d = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l2, e)
	a = m.M
	b = m.StepsLeft
	if c == d {
		m.StepsLeft = b
		return c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u != 0 {
		h = d - c
		v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h + v
		w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		*(*int32)(unsafe.Add(a, uint32(l1)+32)) = w + h
	} else {
	}
	m.StepsLeft = b - 1
	Fn9841(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
}
func Fn9856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var n, b, d, o, p, e, q, f, r, g, s, h, t, u, i, j int32
	var v, k, w, l int32
	_, _, _, _, _ = o, q, s, u, w
	n = m.G0
	b = n - 16
	m.G0 = b
	if l0|l1 == 0 {
		d = 25889956
		m.StepsLeft = a - 1
		o = Fn8749(m, l2, d, 0, -1)
		c = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	} else {
		p = 46
		*(*uint16)(unsafe.Add(c, uint32(b)+12)) = uint16(p)
		e = 0
		m.StepsLeft = a - 1
		q = Fn8749(m, l2, b+12, e, 1)
		c = m.M
		a = m.StepsLeft
		if e < l0 {
			f = l0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				r = 48
				*(*uint16)(unsafe.Add(c, uint32(b)+12)) = uint16(r)
				g = 1
				m.StepsLeft = a - 1
				s = Fn8749(m, l2, b+12, 0, g)
				c = m.M
				a = m.StepsLeft
				h = f - g
				if h != 0 {
					f = h
					continue
				}
				break
				break
			}
		} else {
		}
		if l1 == -1 {
			t = 42
			*(*uint16)(unsafe.Add(c, uint32(b)+12)) = uint16(t)
			m.StepsLeft = a - 1
			u = Fn8749(m, l2, b+12, 0, 1)
			c = m.M
			a = m.StepsLeft
		} else {
			i = l1 - l0
			if i <= 0 {
			} else {
				j = i
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					v = 35
					*(*uint16)(unsafe.Add(c, uint32(b)+12)) = uint16(v)
					k = 1
					m.StepsLeft = a - 1
					w = Fn8749(m, l2, b+12, 0, k)
					c = m.M
					a = m.StepsLeft
					l = j - k
					if l != 0 {
						j = l
						continue
					}
					break
					break
				}
			}
		}
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn9869(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, q, h, r, s, t, u, v, w, x, i, y, z, A, e, B int32
	var C, D, j, E, f, g, k, l, n, o, p, b int32
	c = 0
	if l0 == l1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 4
	r = *(*int32)(unsafe.Add(a, uint32(q-h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t-h)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if s != v {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != x {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if i != y {
		b = c
		goto a
	}
	if i != 0 {
		goto d
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e != B {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if C != D {
		b = c
		goto a
	}
	if e <= 0 {
		b = 1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = j
	g = E
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	n = base.B2i32(k == l)
	if k != l {
		b = n
		goto a
	}
	o = 2
	p = f + o
	if uint32(p) < uint32(j+e<<1) {
		f = p
		g = g + o
		goto e
	}
	b = n
a:
	m.StepsLeft = d
	return b
c:
	m.StepsLeft = d
	return 1
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z != A {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn9890(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, g, I, J, K, j, ay, e, k, L, N, O, l, P, Q int32
	var az, n, R, aA, o, S, aB, T, aC, p, U, aD, V, W, X, q int32
	var Y, aE, h, c, r, s, t, Z, u, aa, ab, v, ac, ad, aF, w int32
	var ae, aG, x, af, aH, ag, y, ah, ai, aj, z, ak, al, aI, A, am int32
	var aJ, B, an, aK, ao, aL, C, ap, aM, aq, D, f, E, ar, as, F int32
	var at, au, aN, G, av, aO, H, aw, aP, ax int32
	i = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25891248
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d == i {
	} else {
		g = d + 52
		I = 0
		J = *(*int32)(unsafe.Add(b, uint32(g)))
		if I < J {
			K = J
			j = I
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				ay = *(*int32)(unsafe.Add(b, uint32(g)+4))
				e = *(*int32)(unsafe.Add(b, uint32(ay+j<<2)))
				if e != 0 {
					k = *(*int32)(unsafe.Add(b, uint32(e)+60))
					L = 0
					if base.B2i32(k == L)|base.B2i32(k == 25542640) == L {
						m.StepsLeft = a - 1
						Fn1062(m, k)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					N = *(*int32)(unsafe.Add(b, uint32(e)+12))
					if 0 < N {
						O = 0
						l = O
						P = N
						Q = O
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							az = *(*int32)(unsafe.Add(b, uint32(e)+16))
							n = *(*int32)(unsafe.Add(b, uint32(az+l)))
							R = 0
							if base.B2i32(n == R)|base.B2i32(n == 25542640) == R {
								m.StepsLeft = a - 1
								Fn1062(m, n)
								b = m.M
								a = m.StepsLeft
								aA = *(*int32)(unsafe.Add(b, uint32(e)+12))
								o = aA
							} else {
								o = P
							}
							S = Q + 1
							if S < o {
								l = l + 4
								P = o
								Q = S
								continue
							}
							break
							break
						}
					} else {
					}
					aB = int32(*(*uint8)(unsafe.Add(b, uint32(e)+24)))
					if aB == 0 {
					} else {
						T = *(*int32)(unsafe.Add(b, uint32(e)+16))
						if T == 25542640 {
						} else {
							m.StepsLeft = a - 1
							Fn1062(m, T)
							b = m.M
							a = m.StepsLeft
						}
					}
					if e != 25542640 {
						m.StepsLeft = a - 1
						Fn1062(m, e)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					aC = *(*int32)(unsafe.Add(b, uint32(g)))
					p = aC
				} else {
					p = K
				}
				U = j + 1
				if U < p {
					K = p
					j = U
					continue
				}
				break
				break
			}
		} else {
		}
		aD = int32(*(*uint8)(unsafe.Add(b, uint32(g)+12)))
		if aD == 0 {
		} else {
			V = *(*int32)(unsafe.Add(b, uint32(g)+4))
			if V == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, V)
				b = m.M
				a = m.StepsLeft
			}
		}
		W = *(*int32)(unsafe.Add(b, uint32(d)+4))
		if 0 < W {
			X = W
			q = i
			Y = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				aE = *(*int32)(unsafe.Add(b, uint32(d)+8))
				h = *(*int32)(unsafe.Add(b, uint32(aE+q)))
				if h != 0 {
					c = h + 8
					r = 0
					s = *(*int32)(unsafe.Add(b, uint32(c)+140))
					if base.B2i32(s == r)|base.B2i32(s == 25542640) == r {
						m.StepsLeft = a - 1
						Fn1062(m, s)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					t = *(*int32)(unsafe.Add(b, uint32(c)+136))
					Z = 0
					if base.B2i32(t == Z)|base.B2i32(t == 25542640) == Z {
						m.StepsLeft = a - 1
						Fn1062(m, t)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					u = *(*int32)(unsafe.Add(b, uint32(c)+124))
					aa = 0
					if base.B2i32(u == aa)|base.B2i32(u == 25542640) == aa {
						m.StepsLeft = a - 1
						Fn1062(m, u)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					ab = *(*int32)(unsafe.Add(b, uint32(c)+76))
					if 0 < ab {
						v = 0
						ac = ab
						ad = r
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							aF = *(*int32)(unsafe.Add(b, uint32(c)+80))
							w = *(*int32)(unsafe.Add(b, uint32(aF+v)))
							ae = 0
							if base.B2i32(w == ae)|base.B2i32(w == 25542640) == ae {
								m.StepsLeft = a - 1
								Fn1062(m, w)
								b = m.M
								a = m.StepsLeft
								aG = *(*int32)(unsafe.Add(b, uint32(c)+76))
								x = aG
							} else {
								x = ac
							}
							af = ad + 1
							if af < x {
								v = v + 4
								ac = x
								ad = af
								continue
							}
							break
							break
						}
					} else {
					}
					aH = int32(*(*uint8)(unsafe.Add(b, uint32(c)+88)))
					if aH == 0 {
					} else {
						ag = *(*int32)(unsafe.Add(b, uint32(c)+80))
						if ag == 25542640 {
						} else {
							m.StepsLeft = a - 1
							Fn1062(m, ag)
							b = m.M
							a = m.StepsLeft
						}
					}
					y = *(*int32)(unsafe.Add(b, uint32(c)+60))
					ah = 0
					if base.B2i32(y == ah)|base.B2i32(y == 25542640) == ah {
						m.StepsLeft = a - 1
						Fn1062(m, y)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					ai = *(*int32)(unsafe.Add(b, uint32(c)+12))
					if 0 < ai {
						aj = 0
						z = aj
						ak = ai
						al = aj
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							aI = *(*int32)(unsafe.Add(b, uint32(c)+16))
							A = *(*int32)(unsafe.Add(b, uint32(aI+z)))
							am = 0
							if base.B2i32(A == am)|base.B2i32(A == 25542640) == am {
								m.StepsLeft = a - 1
								Fn1062(m, A)
								b = m.M
								a = m.StepsLeft
								aJ = *(*int32)(unsafe.Add(b, uint32(c)+12))
								B = aJ
							} else {
								B = ak
							}
							an = al + 1
							if an < B {
								z = z + 4
								ak = B
								al = an
								continue
							}
							break
							break
						}
					} else {
					}
					aK = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
					if aK == 0 {
					} else {
						ao = *(*int32)(unsafe.Add(b, uint32(c)+16))
						if ao == 25542640 {
						} else {
							m.StepsLeft = a - 1
							Fn1062(m, ao)
							b = m.M
							a = m.StepsLeft
						}
					}
					if h != 25542640 {
						m.StepsLeft = a - 1
						Fn1062(m, h)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					aL = *(*int32)(unsafe.Add(b, uint32(d)+4))
					C = aL
				} else {
					C = X
				}
				ap = Y + 1
				if ap < C {
					X = C
					q = q + 4
					Y = ap
					continue
				}
				break
				break
			}
		} else {
		}
		aM = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
		if aM == 0 {
		} else {
			aq = *(*int32)(unsafe.Add(b, uint32(d)+8))
			if aq == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, aq)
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
	D = l0 + 4
	*(*int32)(unsafe.Add(b, uint32(D))) = 25879776
	f = *(*int32)(unsafe.Add(b, uint32(D)+4))
	if f != 0 {
		E = *(*int32)(unsafe.Add(b, uint32(f)+52))
		ar = 0
		if base.B2i32(E == ar)|base.B2i32(E == 25542640) == ar {
			m.StepsLeft = a - 1
			Fn1062(m, E)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		as = *(*int32)(unsafe.Add(b, uint32(f)+4))
		if 0 < as {
			F = 0
			at = as
			au = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				aN = *(*int32)(unsafe.Add(b, uint32(f)+8))
				G = *(*int32)(unsafe.Add(b, uint32(aN+F)))
				av = 0
				if base.B2i32(G == av)|base.B2i32(G == 25542640) == av {
					m.StepsLeft = a - 1
					Fn1062(m, G)
					b = m.M
					a = m.StepsLeft
					aO = *(*int32)(unsafe.Add(b, uint32(f)+4))
					H = aO
				} else {
					H = at
				}
				aw = au + 1
				if aw < H {
					F = F + 4
					at = H
					au = aw
					continue
				}
				break
				break
			}
		} else {
		}
		aP = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
		if aP == 0 {
		} else {
			ax = *(*int32)(unsafe.Add(b, uint32(f)+8))
			if ax == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, ax)
				b = m.M
				a = m.StepsLeft
			}
		}
		if f != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, f)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(D)+4)) = 0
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
func Fn9892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, K, k, d, o, l, y, e, am, z, p, L, an, N, ao int32
	var ap, A, aq, ar, as, at, au, O, P, av, aw, ax, ay, Q, az, aA int32
	var aB, q, c, B, f, aC, R, S, aD, g, C, r, T, aE, U, aF int32
	var aG, D, aH, aI, aJ, aK, aL, V, W, aM, aN, aO, aP, X, aQ, aR int32
	var s, n, E, h, aS, F, t, Y, aT, Z, aU, aV, G, aW, aX, aY int32
	var aZ, a0, aa, ab, a1, a2, a3, a4, ac, a5, a6, a7, u, H, i, a8 int32
	var ad, ae, a9, j, I, v, af, ba, ag, bb, bc, J, bd, be, bf, bg int32
	var bh, ah, ai, bi, bj, bk, bl, aj, bm, bn, bo, bp, bq, ak, br, al int32
	_, _, _, _, _, _, _, _ = aq, at, aH, aK, aW, aZ, bd, bg
	w = 0
	x = m.G0
	K = -64
	k = x + K
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x + -47
	d = x + -56
	o = 8579026
	l = 15
	y = m.G0
	e = y + K
	m.G0 = e
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w < am {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+52))
	L = z + p
	if L == o {
		goto j
	}
	if base.B2i32(uint32(o) < uint32(z))|base.B2i32(uint32(L) <= uint32(o)) != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l < ap-p {
		goto e
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y + -47
	m.StepsLeft = b - 1
	aq = Fn8440(m, y+-56, o, l, l3)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+60))
	m.StepsLeft = b - 1
	at = Fn8440(m, d, ar, as, l3)
	a = m.M
	b = m.StepsLeft
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if au == A {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = e - -64
	if l1 != 0 {
		goto k
	}
	q = w
l:
	c = x + -56
	B = m.G0
	f = B + -64
	m.G0 = f
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aC {
		goto a
	}
	R = 0
	if l1|base.B2i32(q == R) != 0 {
		goto m
	}
	S = R
n:
	if S == 0 {
		goto o
	}
	if q < 0 {
		goto p
	}
	g = q
q:
	if g <= 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	T = C + r
	if T == l1 {
		goto r
	}
	if base.B2i32(uint32(l1) < uint32(C))|base.B2i32(uint32(T) <= uint32(l1)) != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g < aG-r {
		goto f
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B + -47
	m.StepsLeft = b - 1
	aH = Fn8440(m, B+-56, l1, g, l3)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	aK = Fn8440(m, c, aI, aJ, l3)
	a = m.M
	b = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aL == D {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if V == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f - -64
	s = 8579049
	n = 10
	E = m.G0
	h = E + -64
	m.G0 = h
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aS {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Y = F + t
	if Y == s {
		goto s
	}
	if base.B2i32(uint32(s) < uint32(F))|base.B2i32(uint32(Y) <= uint32(s)) != 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n < aV-t {
		goto g
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E + -47
	m.StepsLeft = b - 1
	aW = Fn8440(m, E+-56, s, n, l3)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	aZ = Fn8440(m, c, aX, aY, l3)
	a = m.M
	b = m.StepsLeft
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if a0 == G {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aa == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = h - -64
	if l2 != 0 {
		goto t
	}
	u = 0
u:
	H = m.G0
	i = H + -64
	m.G0 = i
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a8 {
		goto b
	}
	ad = 0
	if l2|base.B2i32(u == ad) != 0 {
		goto v
	}
	ae = ad
w:
	if ae == 0 {
		goto x
	}
	if u < 0 {
		goto y
	}
	j = u
z:
	if j <= 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	af = I + v
	if af == l2 {
		goto A
	}
	if base.B2i32(uint32(l2) < uint32(I))|base.B2i32(uint32(af) <= uint32(l2)) != 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j < bc-v {
		goto h
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H + -47
	m.StepsLeft = b - 1
	bd = Fn8440(m, H+-56, l2, j, l3)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	bg = Fn8440(m, c, be, bf, l3)
	a = m.M
	b = m.StepsLeft
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bh == J {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ah == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = i - -64
	bo = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bo <= 0 {
		goto B
	}
	ak = 25891414
C:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if br == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if al == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = k - -64
	m.StepsLeft = b
	return ak
j:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(an-p <= l) {
		N = l + p
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = N
		ao = 0
		*(*uint8)(unsafe.Add(a, uint32(N+z))) = uint8(ao)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto c
e:
	P = 0
	m.StepsLeft = b - 1
	av = Fn8438(m, d, p+16, P, l3)
	a = m.M
	b = m.StepsLeft
	if av == P {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, aw+ax, o, l)
	ay = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Q = ay + l
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Q
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(az+Q))) = uint8(aA)
	goto c
k:
	m.StepsLeft = b - 1
	aB = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	q = aB
	goto l
m:
	S = base.B2i32(-1 <= q)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
p:
	m.StepsLeft = b - 1
	aD = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	g = aD
	goto q
r:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(aE-r <= g) {
		U = g + r
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = U
		aF = 0
		*(*uint8)(unsafe.Add(a, uint32(U+C))) = uint8(aF)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto a
f:
	W = 0
	m.StepsLeft = b - 1
	aM = Fn8438(m, c, g+r+1, W, l3)
	a = m.M
	b = m.StepsLeft
	if aM == W {
		goto a
	}
	if g != 0 {
		goto D
	}
E:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	X = aP + g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+X))) = uint8(aR)
	goto a
D:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, aN+aO, l1, g)
	goto E
s:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(aT-t <= n) {
		Z = n + t
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
		aU = 0
		*(*uint8)(unsafe.Add(a, uint32(Z+F))) = uint8(aU)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto d
g:
	ab = 0
	m.StepsLeft = b - 1
	a1 = Fn8438(m, c, t+11, ab, l3)
	a = m.M
	b = m.StepsLeft
	if a1 == ab {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, a2+a3, s, n)
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ac = a4 + n
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ac
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(a5+ac))) = uint8(a6)
	goto d
t:
	m.StepsLeft = b - 1
	a7 = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	u = a7
	goto u
v:
	ae = base.B2i32(-1 <= u)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
y:
	m.StepsLeft = b - 1
	a9 = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	j = a9
	goto z
A:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(ba-v <= j) {
		ag = j + v
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = ag
		bb = 0
		*(*uint8)(unsafe.Add(a, uint32(ag+I))) = uint8(bb)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
h:
	ai = 0
	m.StepsLeft = b - 1
	bi = Fn8438(m, c, j+v+1, ai, l3)
	a = m.M
	b = m.StepsLeft
	if bi == ai {
		goto b
	}
	if j != 0 {
		goto F
	}
G:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aj = bl + j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aj
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+aj))) = uint8(bn)
	goto b
F:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, bj+bk, l2, j)
	goto G
B:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	bq = Fn8849(m, l0, bp, 0, l4)
	a = m.M
	b = m.StepsLeft
	ak = bq
	goto C
}
func Fn9924(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, o, z, A, B, C, D, p, q, E, e, f, F, g, r int32
	var G, s, H, t, u, h, i, j, v, w, x, k, y, l, I, J int32
	var K, c int32
	d = 0
	if l0 == l1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 4
	z = *(*int32)(unsafe.Add(a, uint32(n-o)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B-o)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if A != D {
		c = d
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if p&1 == 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if I&1 == 0 {
		c = d
		goto a
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(n)+44))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = base.B2i32(K != 0)
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if q&1 != 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = base.I32_extend16_s(p)
	if e < 0 {
		goto f
	}
	f = e >> 5
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.I32_extend16_s(q)
	if g < 0 {
		goto h
	}
	r = g >> 5
i:
	if f != r {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e&2 != 0 {
		goto j
	}
	s = G
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g&2 != 0 {
		goto l
	}
	t = H
m:
	u = f << 1
	h = 0
	if u == h {
		l = h
		goto b
	}
	i = s
	j = t
	v = u
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w == x {
		goto o
	}
	l = w - x
b:
	if l == 0 {
		goto e
	}
	c = d
	goto a
f:
	f = E
	goto g
h:
	r = F
	goto i
j:
	s = l0 + 10
	goto k
l:
	t = l1 + 10
	goto m
o:
	k = 1
	y = v - k
	if y != 0 {
		i = i + k
		j = j + k
		v = y
		goto n
	}
	l = h
	goto b
}
func Fn9974(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, p, c, j, e, q, k, r, s, f, t, l, g, h, u int32
	var n, v, i int32
	m.StepsLeft = b - 1
	d = Fn11024(m, l0, l1, 25893756)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < o {
		i = 0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	c = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25893048
	m.StepsLeft = b - 1
	e = Fn9963(m, c, p)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < q {
		f = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k <= 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
d:
	f = 0
b:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = t - 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if l != 0 {
		i = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto e
	}
	h = d
f:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if g != 0 {
		goto g
	}
	n = 4
h:
	v = *(*int32)(unsafe.Add(a, uint32(u+n)))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	i = f
a:
	m.StepsLeft = b
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto d
e:
	h = g
	goto f
g:
	n = 12
	goto h
}
func Fn9975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, q, c, j, e, r, k, s, t, f, u, l, g, h int32
	var v, n, w, i int32
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn11024(m, l0, l2, 25893756)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		i = 0
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	c = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto d
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25893048
	m.StepsLeft = b - 1
	e = Fn9963(m, c, q)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < r {
		f = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k <= 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
e:
	f = 0
b:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = u - 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if l != 0 {
		i = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto f
	}
	h = d
g:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if g != 0 {
		goto h
	}
	n = 4
i:
	w = *(*int32)(unsafe.Add(a, uint32(v+n)))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	i = f
a:
	m.StepsLeft = b
	return i
c:
	m.StepsLeft = b - 1
	o = Fn9970(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return o
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto e
f:
	h = g
	goto g
h:
	n = 12
	goto i
}
func Fn10025(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, g, o, p, h, d, q, r, s, t, u, i, e int32
	var v, w, x, y, z, j, k int32
	var A float64
	f = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if n == f {
		goto a
	}
b:
	m.StepsLeft = b - 1
	p = Fn10022(m, l0, l1, l2, c+16, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto c
	}
	j = 0
d:
	k = j
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b - 1
	Fn10008(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	g = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g < o {
		k = g
		goto e
	}
	goto b
c:
	A = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = A
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if d != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = u
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if e != 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = z
	j = 1
	goto d
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn10026(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, g, o, p, h, d, q, r, s, t, u, i, e int32
	var v, w, x, y, z, j, k int32
	var A float64
	f = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if n == f {
		goto a
	}
b:
	m.StepsLeft = b - 1
	p = Fn10027(m, l0, l1, l2, c+16, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto c
	}
	j = 0
d:
	k = j
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b - 1
	Fn10008(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	g = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g < o {
		k = g
		goto e
	}
	goto b
c:
	A = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = A
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if d != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = u
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if e != 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = z
	j = 1
	goto d
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn10092(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, c, n, z, o, A, e, f, B, g, p, C, q, D, r int32
	var s, h, i, j, t, u, v, k, w, l, x, E int32
	_ = E
	y = m.G0
	d = y - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if n&1 != 0 {
		goto d
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+468)))
	if o&1 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_extend16_s(n)
	if e < 0 {
		goto e
	}
	f = e >> 5
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+472))
	g = base.I32_extend16_s(o)
	if g < 0 {
		goto g
	}
	p = g >> 5
h:
	if f != p {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto i
	}
	q = C
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if g&2 != 0 {
		goto k
	}
	r = D
l:
	s = f << 1
	h = 0
	if s == h {
		l = h
		goto c
	}
	i = q
	j = r
	t = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto n
	}
	l = u - v
c:
	if l == 0 {
		goto a
	}
b:
	x = 0
	m.StepsLeft = b - 1
	E = Fn8750(m, c+464, l1, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	m.StepsLeft = b - 1
	Fn10059(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+468)))
	if z&1 == 0 {
		goto b
	}
	goto a
e:
	f = A
	goto f
g:
	p = B
	goto h
i:
	q = l1 + 6
	goto j
k:
	r = c + 470
	goto l
n:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto m
	}
	l = h
	goto c
}
func Fn10093(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, c, n, z, o, A, e, f, B, g, p, C, q, D, r int32
	var s, h, i, j, t, u, v, k, w, l, x, E int32
	_ = E
	y = m.G0
	d = y - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if n&1 != 0 {
		goto d
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if o&1 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_extend16_s(n)
	if e < 0 {
		goto e
	}
	f = e >> 5
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+124))
	g = base.I32_extend16_s(o)
	if g < 0 {
		goto g
	}
	p = g >> 5
h:
	if f != p {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto i
	}
	q = C
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if g&2 != 0 {
		goto k
	}
	r = D
l:
	s = f << 1
	h = 0
	if s == h {
		l = h
		goto c
	}
	i = q
	j = r
	t = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto n
	}
	l = u - v
c:
	if l == 0 {
		goto a
	}
b:
	x = 0
	m.StepsLeft = b - 1
	E = Fn8750(m, c+116, l1, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	m.StepsLeft = b - 1
	Fn10059(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if z&1 == 0 {
		goto b
	}
	goto a
e:
	f = A
	goto f
g:
	p = B
	goto h
i:
	q = l1 + 6
	goto j
k:
	r = c + 122
	goto l
n:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto m
	}
	l = h
	goto c
}
func Fn10094(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, c, n, z, o, A, e, f, B, g, p, C, q, D, r int32
	var s, h, i, j, t, u, v, k, w, l, x, E int32
	_ = E
	y = m.G0
	d = y - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if n&1 != 0 {
		goto d
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+596)))
	if o&1 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_extend16_s(n)
	if e < 0 {
		goto e
	}
	f = e >> 5
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+600))
	g = base.I32_extend16_s(o)
	if g < 0 {
		goto g
	}
	p = g >> 5
h:
	if f != p {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto i
	}
	q = C
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)+608))
	if g&2 != 0 {
		goto k
	}
	r = D
l:
	s = f << 1
	h = 0
	if s == h {
		l = h
		goto c
	}
	i = q
	j = r
	t = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto n
	}
	l = u - v
c:
	if l == 0 {
		goto a
	}
b:
	x = 0
	m.StepsLeft = b - 1
	E = Fn8750(m, c+592, l1, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	m.StepsLeft = b - 1
	Fn10059(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+596)))
	if z&1 == 0 {
		goto b
	}
	goto a
e:
	f = A
	goto f
g:
	p = B
	goto h
i:
	q = l1 + 6
	goto j
k:
	r = c + 598
	goto l
n:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto m
	}
	l = h
	goto c
}
func Fn10095(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, c, n, z, o, A, e, f, B, g, p, C, q, D, r int32
	var s, h, i, j, t, u, v, k, w, l, x, E int32
	_ = E
	y = m.G0
	d = y - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if n&1 != 0 {
		goto d
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+248)))
	if o&1 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_extend16_s(n)
	if e < 0 {
		goto e
	}
	f = e >> 5
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+252))
	g = base.I32_extend16_s(o)
	if g < 0 {
		goto g
	}
	p = g >> 5
h:
	if f != p {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto i
	}
	q = C
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if g&2 != 0 {
		goto k
	}
	r = D
l:
	s = f << 1
	h = 0
	if s == h {
		l = h
		goto c
	}
	i = q
	j = r
	t = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto n
	}
	l = u - v
c:
	if l == 0 {
		goto a
	}
b:
	x = 0
	m.StepsLeft = b - 1
	E = Fn8750(m, c+244, l1, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	m.StepsLeft = b - 1
	Fn10059(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if z&1 == 0 {
		goto b
	}
	goto a
e:
	f = A
	goto f
g:
	p = B
	goto h
i:
	q = l1 + 6
	goto j
k:
	r = c + 250
	goto l
n:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto m
	}
	l = h
	goto c
}
func Fn10181(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, l, x, n, y, o, z, c, f, p, g, q, A, d, h int32
	var r, i, s, B, e, j, t, k, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25896136
	m.StepsLeft = b - 1
	Fn10180(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 25837860
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if v&4 == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		l = w - 4
		x = *(*int32)(unsafe.Add(a, uint32(l)))
		n = x - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+212))
			o = y - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 25543456
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if z != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+8))
			p = 0
			if base.B2i32(f == p)|base.B2i32(f == 25542640) == p {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			g = *(*int32)(unsafe.Add(a, uint32(c)+4))
			q = 0
			if base.B2i32(g == q)|base.B2i32(g == 25542640) == q {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if A != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if B != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(e)+8))
			t = 0
			if base.B2i32(j == t)|base.B2i32(j == 25542640) == t {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			k = *(*int32)(unsafe.Add(a, uint32(e)+4))
			u = 0
			if base.B2i32(k == u)|base.B2i32(k == 25542640) == u {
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
func Fn10191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, y, z, k, c, l, n, o, A, f, e, B, p, q, r int32
	var g, C, D, i, s, E, F, G, t, j, H, h, I, J, K, L int32
	var N, O, P, u, Q, v, R, w, S int32
	x = m.G0
	d = x + -64
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if y != 0 {
		goto e
	}
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
a:
	m.G0 = d - -64
	m.StepsLeft = b
	return
e:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	k = 0
	m.StepsLeft = b - 1
	c = Fn8750(m, d, l2, k)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if n&17 != 0 {
		h = k
		goto b
	}
	o = c + 6
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = base.I32_extend16_s(n)
	if f < 0 {
		goto f
	}
	e = f >> 5
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = f & 2
	if p != 0 {
		goto h
	}
	q = B
i:
	if e < q {
		goto j
	}
	if e == 2147483647 {
		h = k
		goto b
	}
c:
	i = 0
	s = 1
	m.StepsLeft = b - 1
	E = Fn8754(m, c, e+s, -1, s, i, i)
	a = m.M
	b = m.StepsLeft
	if E == i {
		h = i
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&2 != 0 {
		goto k
	}
	t = F
l:
	j = t
d:
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(j+e<<1))) = uint16(H)
	h = j
b:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l, h)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+168))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, K, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&4 == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = P - 4
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Q - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = R - 4
	if w == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	e = A
	goto g
h:
	q = 29
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p != 0 {
		goto m
	}
	g = r
n:
	if f&8 != 0 {
		goto o
	}
	if f&4 == 0 {
		j = g
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(r-4)))
	if D != 1 {
		goto c
	}
	j = g
	goto d
m:
	g = o
	goto n
o:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(g+e<<1))))
	if C != 0 {
		goto c
	}
	h = g
	goto b
k:
	t = o
	goto l
}
func Fn10219(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, d, n, o, p, h, e, q, r, g, s, t, i, u, v int32
	var j, w, k, x, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+80))
		d = *(*int32)(unsafe.Add(a, uint32(b)+84))
		if f != d {
			if d != 0 {
				n = *(*int32)(unsafe.Add(a, uint32(d)))
				o = *(*int32)(unsafe.Add(a, uint32(n)+4))
				m.StepsLeft = c - 1
				m.T0[o].(func(*base.Module, int32))(m, d)
				a = m.M
				c = m.StepsLeft
				p = *(*int32)(unsafe.Add(a, uint32(b)+80))
				h = p
			} else {
				h = f
			}
			*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
			e = h
		} else {
			e = f
		}
		if e != 0 {
			q = *(*int32)(unsafe.Add(a, uint32(e)))
			r = *(*int32)(unsafe.Add(a, uint32(q)+4))
			m.StepsLeft = c - 1
			m.T0[r].(func(*base.Module, int32))(m, e)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
		g = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if g != 0 {
			s = *(*int32)(unsafe.Add(a, uint32(g)))
			t = *(*int32)(unsafe.Add(a, uint32(s)+4))
			m.StepsLeft = c - 1
			m.T0[t].(func(*base.Module, int32))(m, g)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
		i = 0
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
		u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
		if u&4 == i {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(b)+32))
			j = v - 4
			w = *(*int32)(unsafe.Add(a, uint32(j)))
			k = w - 1
			*(*int32)(unsafe.Add(a, uint32(j))) = k
			if k != 0 {
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(b)+32))
				l = x - 4
				if l == 25542640 {
				} else {
					m.StepsLeft = c - 1
					Fn1062(m, l)
					a = m.M
					c = m.StepsLeft
				}
			}
		}
		if b == 25542640 {
		} else {
			m.StepsLeft = c - 1
			Fn1062(m, b)
			a = m.M
			c = m.StepsLeft
		}
	}
	m.StepsLeft = c
	return
}
func Fn10283(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, D, j, E, F, c, d, G, r, e, H, s, I, J, t int32
	var K, u, L, v, N, f, k, w, l, x, O, g, n, y, o, z int32
	var P, h, p, A, q, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25897712
	i = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if i != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		D = *(*int32)(unsafe.Add(a, uint32(C)+4))
		m.StepsLeft = b - 1
		m.T0[D].(func(*base.Module, int32))(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 25897768
	j = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if j != 0 {
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		F = *(*int32)(unsafe.Add(a, uint32(E)+4))
		m.StepsLeft = b - 1
		m.T0[F].(func(*base.Module, int32))(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = l0 + 112
	*(*int32)(unsafe.Add(a, uint32(c))) = 25897936
	d = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if d == 0 {
	} else {
		G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
		if G == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(d)))
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
		if d == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if e == 0 {
	} else {
		H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
		if H == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(e)))
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
		if e == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if I&4 == 0 {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(c)+24))
		t = J - 4
		K = *(*int32)(unsafe.Add(a, uint32(t)))
		u = K - 1
		*(*int32)(unsafe.Add(a, uint32(t))) = u
		if u != 0 {
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(c)+24))
			v = L - 4
			if v == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, v)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25543456
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if N != 2 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if f == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)+8))
			w = 0
			if base.B2i32(k == w)|base.B2i32(k == 25542640) == w {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			l = *(*int32)(unsafe.Add(a, uint32(f)+4))
			x = 0
			if base.B2i32(l == x)|base.B2i32(l == 25542640) == x {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if O != 2 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if g == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(g)+8))
			y = 0
			if base.B2i32(n == y)|base.B2i32(n == 25542640) == y {
				m.StepsLeft = b - 1
				Fn1062(m, n)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			o = *(*int32)(unsafe.Add(a, uint32(g)+4))
			z = 0
			if base.B2i32(o == z)|base.B2i32(o == 25542640) == z {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if P != 2 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if h == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(h)+8))
			A = 0
			if base.B2i32(p == A)|base.B2i32(p == 25542640) == A {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			q = *(*int32)(unsafe.Add(a, uint32(h)+4))
			B = 0
			if base.B2i32(q == B)|base.B2i32(q == 25542640) == B {
				m.StepsLeft = b - 1
				Fn1062(m, q)
				a = m.M
				b = m.StepsLeft
			} else {
			}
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
func Fn10284(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, D, j, E, F, c, d, G, r, e, H, s, I, J, t int32
	var K, u, L, v, N, f, k, w, l, x, O, g, n, y, o, z int32
	var P, h, p, A, q, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25897712
	i = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if i != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		D = *(*int32)(unsafe.Add(a, uint32(C)+4))
		m.StepsLeft = b - 1
		m.T0[D].(func(*base.Module, int32))(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 25897768
	j = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if j != 0 {
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		F = *(*int32)(unsafe.Add(a, uint32(E)+4))
		m.StepsLeft = b - 1
		m.T0[F].(func(*base.Module, int32))(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = l0 + 112
	*(*int32)(unsafe.Add(a, uint32(c))) = 25897936
	d = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if d == 0 {
	} else {
		G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
		if G == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(d)))
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
		if d == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if e == 0 {
	} else {
		H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
		if H == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(e)))
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
		if e == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if I&4 == 0 {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(c)+24))
		t = J - 4
		K = *(*int32)(unsafe.Add(a, uint32(t)))
		u = K - 1
		*(*int32)(unsafe.Add(a, uint32(t))) = u
		if u != 0 {
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(c)+24))
			v = L - 4
			if v == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, v)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25543456
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if N != 2 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if f == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)+8))
			w = 0
			if base.B2i32(k == w)|base.B2i32(k == 25542640) == w {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			l = *(*int32)(unsafe.Add(a, uint32(f)+4))
			x = 0
			if base.B2i32(l == x)|base.B2i32(l == 25542640) == x {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if O != 2 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if g == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(g)+8))
			y = 0
			if base.B2i32(n == y)|base.B2i32(n == 25542640) == y {
				m.StepsLeft = b - 1
				Fn1062(m, n)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			o = *(*int32)(unsafe.Add(a, uint32(g)+4))
			z = 0
			if base.B2i32(o == z)|base.B2i32(o == 25542640) == z {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if P != 2 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if h == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(h)+8))
			A = 0
			if base.B2i32(p == A)|base.B2i32(p == 25542640) == A {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			q = *(*int32)(unsafe.Add(a, uint32(h)+4))
			B = 0
			if base.B2i32(q == B)|base.B2i32(q == 25542640) == B {
				m.StepsLeft = b - 1
				Fn1062(m, q)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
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
func Fn10297(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, e, d, k, f, l, n, g, o, h, p, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25897936
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c == 0 {
	} else {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		if j == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)))
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d == 0 {
	} else {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
		if k == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			if f == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			}
		}
		if d == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if l&4 == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		g = n - 4
		o = *(*int32)(unsafe.Add(a, uint32(g)))
		h = o - 1
		*(*int32)(unsafe.Add(a, uint32(g))) = h
		if h != 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			i = p - 4
			if i == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var j, g, r, d, h, s, k, i, l, a, n, e, t, o, p, q int32
	var f int32
	j = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+12)))
	g = base.I32_extend16_s(j)
	if j&17 != 0 {
		d = 0
		goto b
	}
	if g&2 != 0 {
		d = l0 + 14
		goto b
	}
	r = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	d = r
b:
	h = d + l1<<1
	s = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if g < 0 {
		goto c
	}
	k = g >> 5
d:
	i = k - l1
	if i <= 0 {
		f = h
		goto a
	}
	l = 1
	a = h
	n = i + l
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint16)(unsafe.Add(c, uint32(a))))
	if uint32(e) <= 255 {
		goto f
	}
	o = 65535
	if base.B2i32(uint32((e-8234)&o) < 65508)|base.B2i32(uint32((e-8208)&o) < 24) != 0 {
		f = a
		goto a
	}
g:
	p = 1
	q = n - p
	if p < q {
		a = a + 2
		n = q
		goto e
	}
	f = h + i<<(uint(l)%32)
a:
	m.StepsLeft = b
	return (f - d) >> 1
c:
	k = s
	goto d
f:
	t = int32(*(*uint8)(unsafe.Add(c, uint32(e)+uint32(_consts[84]))))
	if t&4 != 0 {
		goto g
	}
	f = a
	goto a
}
func Fn10502(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, af, e, o, G, p, H, ag, f, q, I, r, J, ah, ai, K int32
	var aj, L, ak, N, al, g, s, O, t, P, am, an, Q, ao, R, ap int32
	var S, d, aq, ar, T, as, k, U, at, u, v, au, h, w, V, x int32
	var W, av, aw, ax, X, ay, l, Y, az, y, z, aA, i, A, Z, B int32
	var aa, aB, aC, ab, aD, n, ac, aE, C, D, aF, j, E, ad, F, ae int32
	var aG int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if c == 0 {
	} else {
		m.StepsLeft = b - 1
		Fn10398(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+528)) = 25543456
		af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+532)))
		if af != 2 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)+556))
			if e == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(e)+8))
				G = 0
				if base.B2i32(o == G)|base.B2i32(o == 25542640) == G {
					m.StepsLeft = b - 1
					Fn1062(m, o)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				p = *(*int32)(unsafe.Add(a, uint32(e)+4))
				H = 0
				if base.B2i32(p == H)|base.B2i32(p == 25542640) == H {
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
		*(*int32)(unsafe.Add(a, uint32(c)+492)) = 25543456
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+496)))
		if ag != 2 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+520))
			if f == 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(f)+8))
				I = 0
				if base.B2i32(q == I)|base.B2i32(q == 25542640) == I {
					m.StepsLeft = b - 1
					Fn1062(m, q)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				r = *(*int32)(unsafe.Add(a, uint32(f)+4))
				J = 0
				if base.B2i32(r == J)|base.B2i32(r == 25542640) == J {
					m.StepsLeft = b - 1
					Fn1062(m, r)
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
		*(*int32)(unsafe.Add(a, uint32(c)+352)) = 25837860
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+356)))
		if ah&4 == 0 {
		} else {
			ai = *(*int32)(unsafe.Add(a, uint32(c)+368))
			K = ai - 4
			aj = *(*int32)(unsafe.Add(a, uint32(K)))
			L = aj - 1
			*(*int32)(unsafe.Add(a, uint32(K))) = L
			if L != 0 {
			} else {
				ak = *(*int32)(unsafe.Add(a, uint32(c)+368))
				N = ak - 4
				if N == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, N)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c)+316)) = 25543456
		al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
		if al != 2 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)+344))
			if g == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(g)+8))
				O = 0
				if base.B2i32(s == O)|base.B2i32(s == 25542640) == O {
					m.StepsLeft = b - 1
					Fn1062(m, s)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				t = *(*int32)(unsafe.Add(a, uint32(g)+4))
				P = 0
				if base.B2i32(t == P)|base.B2i32(t == 25542640) == P {
					m.StepsLeft = b - 1
					Fn1062(m, t)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if g == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, g)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c)+164)) = 25837860
		am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
		if am&4 == 0 {
		} else {
			an = *(*int32)(unsafe.Add(a, uint32(c)+180))
			Q = an - 4
			ao = *(*int32)(unsafe.Add(a, uint32(Q)))
			R = ao - 1
			*(*int32)(unsafe.Add(a, uint32(Q))) = R
			if R != 0 {
			} else {
				ap = *(*int32)(unsafe.Add(a, uint32(c)+180))
				S = ap - 4
				if S == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, S)
					a = m.M
					b = m.StepsLeft
				}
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
	m.StepsLeft = b - 1
	d = Fn1061(m, 564)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		aq = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(aq)
		*(*int32)(unsafe.Add(a, uint32(d)+316)) = 25543456
		ar = 2
		*(*uint16)(unsafe.Add(a, uint32(d)+168)) = uint16(ar)
		*(*int32)(unsafe.Add(a, uint32(d)+164)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(d))) = 25901288
		T = d + 316
		as = m.G0
		k = as - 32
		m.G0 = k
		U = *(*int32)(unsafe.Add(a, _consts[86]))
		if U == 0 {
			*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
			m.StepsLeft = b - 1
			at = Fn8475(m, k+28)
			a = m.M
			b = m.StepsLeft
			u = at
		} else {
			u = U
		}
		if T == u {
		} else {
			v = d + 320
			au = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
			if au != 2 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(T)+28))
				if h == 0 {
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(h)+8))
					V = 0
					if base.B2i32(w == V)|base.B2i32(w == 25542640) == V {
						m.StepsLeft = b - 1
						Fn1062(m, w)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					x = *(*int32)(unsafe.Add(a, uint32(h)+4))
					W = 0
					if base.B2i32(x == W)|base.B2i32(x == 25542640) == W {
						m.StepsLeft = b - 1
						Fn1062(m, x)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if h == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, h)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			av = 0
			*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(av)
			m.StepsLeft = b - 1
			Fn8478(m, v, u+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = k + 32
		aw = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+496)) = uint8(aw)
		*(*int32)(unsafe.Add(a, uint32(d)+492)) = 25543456
		ax = 2
		*(*uint16)(unsafe.Add(a, uint32(d)+356)) = uint16(ax)
		*(*int32)(unsafe.Add(a, uint32(d)+352)) = 25837860
		X = d + 492
		ay = m.G0
		l = ay - 32
		m.G0 = l
		Y = *(*int32)(unsafe.Add(a, _consts[86]))
		if Y == 0 {
			*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
			m.StepsLeft = b - 1
			az = Fn8475(m, l+28)
			a = m.M
			b = m.StepsLeft
			y = az
		} else {
			y = Y
		}
		if X == y {
		} else {
			z = d + 496
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
			if aA != 2 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(X)+28))
				if i == 0 {
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(i)+8))
					Z = 0
					if base.B2i32(A == Z)|base.B2i32(A == 25542640) == Z {
						m.StepsLeft = b - 1
						Fn1062(m, A)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					B = *(*int32)(unsafe.Add(a, uint32(i)+4))
					aa = 0
					if base.B2i32(B == aa)|base.B2i32(B == 25542640) == aa {
						m.StepsLeft = b - 1
						Fn1062(m, B)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if i == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, i)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			aB = 0
			*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aB)
			m.StepsLeft = b - 1
			Fn8478(m, z, y+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = l + 32
		aC = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+532)) = uint8(aC)
		*(*int32)(unsafe.Add(a, uint32(d)+528)) = 25543456
		ab = d + 528
		aD = m.G0
		n = aD - 32
		m.G0 = n
		ac = *(*int32)(unsafe.Add(a, _consts[86]))
		if ac == 0 {
			*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
			m.StepsLeft = b - 1
			aE = Fn8475(m, n+28)
			a = m.M
			b = m.StepsLeft
			C = aE
		} else {
			C = ac
		}
		if ab == C {
		} else {
			D = d + 532
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
			if aF != 2 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(ab)+28))
				if j == 0 {
				} else {
					E = *(*int32)(unsafe.Add(a, uint32(j)+8))
					ad = 0
					if base.B2i32(E == ad)|base.B2i32(E == 25542640) == ad {
						m.StepsLeft = b - 1
						Fn1062(m, E)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					F = *(*int32)(unsafe.Add(a, uint32(j)+4))
					ae = 0
					if base.B2i32(F == ae)|base.B2i32(F == 25542640) == ae {
						m.StepsLeft = b - 1
						Fn1062(m, F)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if j == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, j)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			aG = 0
			*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aG)
			m.StepsLeft = b - 1
			Fn8478(m, D, C+4)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = n + 32
		m.StepsLeft = b - 1
		Fn10404(m, d, l1)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = d
	m.StepsLeft = b
	return
}
func Fn10651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, d, e, p, f, g, q, r, h, i, j, s, t, u, k int32
	var v, l, w, n, x int32
	_ = s
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if uint32(o) <= 31 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn10648(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto d
	}
c:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+4)))
	if t&4 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	k = u - 4
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	l = v - 1
	*(*int32)(unsafe.Add(b, uint32(k))) = l
	if l != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	n = w - 4
	if n == 25542640 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1062(m, n)
	b = m.M
	a = m.StepsLeft
a:
	x = 1
	*(*uint16)(unsafe.Add(b, uint32(l2)+4)) = uint16(x)
	*(*int64)(unsafe.Add(b, uint32(l2)+12)) = 0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	s = Fn8759(m, l2, 0, j, c, 0, (e-2)>>(uint(f)%32))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
e:
	r = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	h = base.I32_extend16_s(g)
	if h < 0 {
		goto f
	}
	i = h >> 5
g:
	j = i
	goto b
d:
	d = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d + 2
	p = int32(*(*uint16)(unsafe.Add(b, uint32(c+d))))
	if p != 0 {
		d = e
		goto h
	}
	f = 1
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+4)))
	if g&f == 0 {
		goto e
	}
	q = 2
	*(*uint16)(unsafe.Add(b, uint32(l2)+4)) = uint16(q)
	j = 0
	goto b
f:
	i = r
	goto g
}
func Fn10679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, j, k, l, n, d, e, o, p, q, r, s, t, u, v int32
	var f, w, g, x, h int32
	_, _, _ = l, q, t
	i = m.G0
	b = i - 128
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+40))
	m.StepsLeft = c - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l4)
	a = m.M
	c = m.StepsLeft
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(n) {
	} else {
		d = 0
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(d)
		e = 25837860
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		p = *(*int32)(unsafe.Add(a, uint32(o)+28))
		m.StepsLeft = c - 1
		q = m.T0[p].(func(*base.Module, int32, int32, float64, int32) int32)(m, l0, l1, l3, b)
		a = m.M
		c = m.StepsLeft
		r = *(*int32)(unsafe.Add(a, uint32(l0)))
		s = *(*int32)(unsafe.Add(a, uint32(r)+36))
		m.StepsLeft = c - 1
		t = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, l2, l4)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		if u&4 == d {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(b)+16))
			f = v - 4
			w = *(*int32)(unsafe.Add(a, uint32(f)))
			g = w - 1
			*(*int32)(unsafe.Add(a, uint32(f))) = g
			if g != 0 {
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(b)+16))
				h = x - 4
				if h == 25542640 {
				} else {
					m.StepsLeft = c - 1
					Fn1062(m, h)
					a = m.M
					c = m.StepsLeft
				}
			}
		}
	}
	m.G0 = b + 128
	m.StepsLeft = c
	return l4
}
func Fn10688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, c, y, P, z, Q, d, R, S, h, l, n, T, A, f int32
	var B, o, p, U, V, q, i, C, D, E, F, W, e, X, j, r int32
	var s, Y, G, g, H, t, u, Z, aa, v, k, I, J, K, L, N int32
	var O int64
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x == w {
		goto k
	}
	d = x
l:
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < R {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if S <= 0 {
		goto m
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < W {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if X <= 0 {
		goto n
	}
c:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	c = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	d = c
	goto l
o:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857440
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = O
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if y < P {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if z != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(F+D<<2))) = l1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = C
	E = C + 1
	F = i
	goto i
m:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h <= -2 {
		goto d
	}
	l = h + 1
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h < n {
		goto r
	}
	if 1073741824 <= n {
		goto d
	}
	A = n << 1
	if l < A {
		goto s
	}
	f = l
t:
	if 536870912 <= uint32(f) {
		goto d
	}
	B = f << 2
	o = 25542640
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == o {
		goto u
	}
	if f == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	V = Fn1064(m, p, B)
	a = m.M
	b = m.StepsLeft
	q = V
w:
	if q != 0 {
		i = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = h
	E = l
	F = T
	goto i
s:
	f = A
	goto t
u:
	if f == 0 {
		i = o
		goto e
	}
	m.StepsLeft = b - 1
	U = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	q = U
	goto w
v:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	i = o
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(L+J<<2))) = l2
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = I
	K = I + 1
	L = k
	goto j
n:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j <= -2 {
		goto f
	}
	r = j + 1
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j < s {
		goto x
	}
	if 1073741824 <= s {
		goto f
	}
	G = s << 1
	if r < G {
		goto y
	}
	g = r
z:
	if 536870912 <= uint32(g) {
		goto f
	}
	H = g << 2
	t = 25542640
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == t {
		goto A
	}
	if g == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aa = Fn1064(m, u, H)
	a = m.M
	b = m.StepsLeft
	v = aa
C:
	if v != 0 {
		k = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
x:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = j
	K = r
	L = Y
	goto j
y:
	g = G
	goto z
A:
	if g == 0 {
		k = t
		goto g
	}
	m.StepsLeft = b - 1
	Z = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	v = Z
	goto C
B:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	k = t
	goto g
p:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn10743(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, y, n, z, A, B, C, D, o, E, p, F, e, f, G, g int32
	var q, H, r, I, s, t, h, i, j, u, v, w, k, x, l, J int32
	var K, L, N, b int32
	c = 0
	if l0 == l1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 4
	z = *(*int32)(unsafe.Add(a, uint32(y-n)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B-n)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if A != D {
		b = c
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if o&1 != 0 {
		goto d
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if p&1 != 0 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = base.I32_extend16_s(o)
	if e < 0 {
		goto e
	}
	f = e >> 5
f:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.I32_extend16_s(p)
	if g < 0 {
		goto g
	}
	q = g >> 5
h:
	if f != q {
		b = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e&2 != 0 {
		goto i
	}
	r = H
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g&2 != 0 {
		goto k
	}
	s = I
l:
	t = f << 1
	h = 0
	if t == h {
		l = h
		goto b
	}
	i = r
	j = s
	u = t
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v == w {
		goto n
	}
	l = v - w
b:
	if l != 0 {
		b = c
		goto a
	}
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if J != K {
		b = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	b = base.B2i32(L == N)
a:
	m.StepsLeft = d
	return b
c:
	m.StepsLeft = d
	return 1
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if E&1 != 0 {
		goto o
	}
	b = c
	goto a
e:
	f = F
	goto f
g:
	q = G
	goto h
i:
	r = l0 + 10
	goto j
k:
	s = l1 + 10
	goto l
n:
	k = 1
	x = u - k
	if x != 0 {
		i = i + k
		j = j + k
		u = x
		goto m
	}
	l = h
	goto b
}
func Fn10754(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, g, f, h, c, e, i, j, k, l, n, o, p int32
	var q, r int64
	_ = h
	m.StepsLeft = d - 1
	b = Fn1061(m, 88)
	a = m.M
	d = m.StepsLeft
	if b != 0 {
		g = 2
		*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(b))) = 25908572
		f = 4
		m.StepsLeft = d - 1
		h = Fn8750(m, b+f, l0+f, 0)
		a = m.M
		d = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b))) = 25908676
		q = *(*int64)(unsafe.Add(a, uint32(l0)+68))
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = q
		m.StepsLeft = d - 1
		c = Fn1061(m, 32)
		a = m.M
		d = m.StepsLeft
		if c != 0 {
			*(*int32)(unsafe.Add(a, uint32(c))) = 25892036
			e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			i = *(*int32)(unsafe.Add(a, uint32(e)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
			j = *(*int32)(unsafe.Add(a, uint32(e)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
			k = *(*int32)(unsafe.Add(a, uint32(e)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
			l = *(*int32)(unsafe.Add(a, uint32(e)+16))
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
			n = *(*int32)(unsafe.Add(a, uint32(e)+20))
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
			o = *(*int32)(unsafe.Add(a, uint32(e)+24))
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
			p = *(*int32)(unsafe.Add(a, uint32(e)+28))
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
		r = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	} else {
	}
	m.StepsLeft = d
	return b
}
func Fn10760(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var x, ce, d, aq, ar, cf, h, as, cg, at, ch, y, k, ci, au, cj int32
	var l, n, ck, av, cl, z, o, cm, aw, cn, p, ax, ay, az, aA, aB int32
	var b, co, cp, cq, cr, A, cs, ct, e, B, cu, aC, cv, cw, C, cx int32
	var aD, cy, cz, cA, aE, D, aF, E, F, aG, cB, cC, G, cD, aH, cE int32
	var aI, aJ, cF, cG, aK, H, aL, aM, cH, cI, aN, I, aO, cJ, cK, J int32
	var cL, aP, cM, aQ, cN, cO, aR, K, aS, aT, aU, cP, cQ, aV, q, aW int32
	var cR, cS, L, cT, aX, cU, aY, cV, cW, aZ, N, a0, r, O, a1, a2 int32
	var cX, a3, cY, cZ, a4, a5, a6, P, a7, a8, a9, c0, Q, c1, c2, c3 int32
	var c4, i, ba, c, bb, c5, c6, f, R, c7, bc, c8, c9, S, da, bd int32
	var db, dc, dd, be, T, bf, U, V, bg, de, df, W, dg, bh, dh, bi int32
	var bj, di, dj, bk, X, bl, bm, dk, dl, bn, Y, bo, dm, dn, Z, do int32
	var bp, dp, bq, dq, dr, br, aa, bs, bt, bu, ds, dt, bv, s, bw, du int32
	var dv, ab, dw, bx, dx, by, dy, dz, bz, ac, bA, t, ad, bB, bC, dA int32
	var bD, dB, dC, bE, bF, bG, ae, bH, bI, bJ, dD, af, dE, dF, dG, dH int32
	var j, u int32
	var ag, v, bK, bL, bM, ah, w, bN, bO, bP float64
	var ai, bQ, dI, bR, bS, dJ, aj, bT, bU, bV, dK, ak, bW, dL, bX, bY int64
	var dM, al, bZ, b0, b1, dN, am, b2, dO, b3, b4, dP, an, b5, b6, b7 int64
	var dQ, ao, b8, dR, b9, ca, dS, ap, cb, cc, cd, dT int64
	x = 0
	ce = m.G0
	d = ce - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	ag = base.F64_floor(base.F64_div(l1, float64(8.64e+07)))
	if base.F64_gt(ag, float64(2.147483647e+09))|base.F64_lt(ag, float64(-2.147483648e+09)) == x {
		goto r
	}
	b = x
s:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b < co {
		goto t
	}
	A = 0
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b < cs {
		i = A
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ct < b {
		i = A
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	B = *(*int32)(unsafe.Add(a, uint32(e)+24))
	switch B {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(B != 3)|base.B2i32(aT != 1)|base.B2i32(aU != 29) != 0 {
		q = aU
		goto c
	}
	if b&3 != 0 {
		goto w
	}
	cP = base.I32_rem_s(b, int32(100))
	if cP != 0 {
		goto x
	}
	cQ = base.I32_rem_s(b, int32(400))
	if cQ != 0 {
		goto y
	}
	aV = 29
z:
	q = aV
c:
	al = base.I64_extend_i32_s(b) - 1
	bZ = al * 365
	if 0 < b {
		goto A
	}
	L = 0 - b
	cT = base.I32_div_u_s(L, int32(400))
	aX = -1
	cU = base.I32_div_u_s(L, int32(100))
	b0 = base.I64_extend_i32_s(1721422-int32(uint32(L)>>2)) + base.I64_extend_i32_s(cT^aX) + bZ
	b1 = base.I64_extend_i32_s(cU ^ aX)
B:
	aY = 3
	if b&aY != 0 {
		N = 0
		goto f
	}
	cV = base.I32_rem_s(b, int32(100))
	if cV != 0 {
		N = 12
		goto f
	}
	cW = base.I32_rem_s(b, int32(400))
	if cW != 0 {
		goto C
	}
	aZ = 12
D:
	N = aZ
f:
	a0 = 1
	dN = int64(*(*int16)(unsafe.Add(a, uint32(N<<(uint(a0)%32)+aT<<(uint(a0)%32))+uint32(_consts[85]))))
	r = base.B2i32(B == aY)
	v = base.F64_convert_i64_s(dN + (base.I64_extend_i32_s(q) + b0 - b1) - 2440586)
g:
	O = base.I32_trunc_sat_f64_s(v)
	a1 = O + 5
	if r != 0 {
		goto E
	}
	a2 = 7
F:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = 7
	cY = base.I32_div_u_s(a1, a3)
	cZ = base.I32_div_u_s(-6-O, a3)
	if -5 <= O {
		goto G
	}
	a4 = cZ ^ -1
H:
	a5 = a4*-7 + a1
	if a5 != 0 {
		goto I
	}
	a6 = 7
J:
	P = cX - a6
	a7 = 0
	if r != 0 {
		goto K
	}
	a8 = base.B2i32(P < a7)
L:
	if a8 != 0 {
		goto M
	}
	a9 = 0
N:
	bK = base.F64_add(v, base.F64_convert_i32_s(a9+P))
O:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bL = base.F64_add(base.F64_mul(bK, float64(8.64e+07)), base.F64_convert_i32_s(c0))
	*(*float64)(unsafe.Add(a, uint32(d))) = bL
	Q = 1
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+28))
	if c2 == 2 {
		i = Q
		goto a
	}
	bM = base.F64_sub(bL, base.F64_convert_i32_s(l2))
	*(*float64)(unsafe.Add(a, uint32(d))) = bM
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+28))
	if c4 != 0 {
		i = Q
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_sub(bM, base.F64_convert_i32_s(l3))
	i = Q
a:
	if i == 0 {
		u = A
		goto d
	}
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	if l4|base.F64_ne(l1, ah) != 0 {
		goto P
	}
	ba = 1
Q:
	if ba != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(l5))) = ah
	u = 1
d:
	m.G0 = d + 16
	m.StepsLeft = g
	return u
r:
	aq = base.I32_trunc_sat_f64_s(ag)
	ar = d + 8
	cf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cf <= 0 {
		goto S
	}
	aA = 0
T:
	aB = aA
U:
	b = aB
	goto s
S:
	h = aq + 719162
	if h < aq {
		goto V
	}
	as = 146097
	cg = base.I32_div_u_s(h, as)
	at = -1
	ch = base.I32_div_u_s(h^at, as)
	if 0 <= h {
		goto W
	}
	y = ch ^ at
X:
	k = y*-146097 + h
	if 0 <= k {
		goto Y
	}
	au = -1
	cj = base.I32_div_u_s(k^au, int32(36524))
	l = cj ^ au
Z:
	n = l*-36524 + k
	if 0 <= n {
		goto aa
	}
	av = -1
	cl = base.I32_div_u_s(n^av, int32(1461))
	z = cl ^ av
ab:
	o = z*-1461 + n
	if 0 <= o {
		goto ac
	}
	aw = -1
	cn = base.I32_div_u_s(o^aw, int32(365))
	p = cn ^ aw
ad:
	ax = 4
	ay = base.B2i32(l != ax) & base.B2i32(p != ax)
	if ay != 0 {
		goto ae
	}
	az = 366
af:
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(az)
	aA = l*100 + y*400 + z<<2 + p + ay
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	aB = 0
	goto U
W:
	y = cg
	goto X
Y:
	ci = base.I32_div_u_s(k, int32(36524))
	l = ci
	goto Z
aa:
	ck = base.I32_div_u_s(n, int32(1461))
	z = ck
	goto ab
ac:
	cm = base.I32_div_u_s(o, int32(365))
	p = cm
	goto ad
ae:
	az = p*65171 + o + 1
	goto af
t:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	m.StepsLeft = g - 1
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, l5)
	a = m.M
	g = m.StepsLeft
	u = cr
	goto d
v:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 0 < F {
		goto ag
	}
	ak = base.I64_extend_i32_s(b) - 1
	bW = ak * 365
	aM = b & 3
	if aM != 0 {
		I = 0
		goto h
	}
	cH = base.I32_rem_s(b, int32(100))
	if cH != 0 {
		I = 12
		goto h
	}
	cI = base.I32_rem_s(b, int32(400))
	if cI != 0 {
		goto ah
	}
	aN = 12
ai:
	I = aN
h:
	dL = int64(*(*int8)(unsafe.Add(a, uint32(I+E)+uint32(_consts[101]))))
	if 0 < b {
		goto aj
	}
	J = 0 - b
	cL = base.I32_div_u_s(J, int32(400))
	aP = -1
	cM = base.I32_div_u_s(J, int32(100))
	bX = base.I64_extend_i32_s(1721422-int32(uint32(J)>>2)) + base.I64_extend_i32_s(cL^aP) + bW
	bY = base.I64_extend_i32_s(cM ^ aP)
ak:
	aQ = 7
	if aM != 0 {
		K = 0
		goto i
	}
	cN = base.I32_rem_s(b, int32(100))
	if cN != 0 {
		K = 12
		goto i
	}
	cO = base.I32_rem_s(b, int32(400))
	if cO != 0 {
		goto al
	}
	aR = 12
am:
	K = aR
i:
	aS = 1
	dM = int64(*(*int16)(unsafe.Add(a, uint32(K<<(uint(aS)%32)+E<<(uint(aS)%32))+uint32(_consts[85]))))
	r = 1
	v = base.F64_add(base.F64_convert_i32_s(F*aQ+aQ), base.F64_convert_i64_s(dM+(bX+dL-bY)-2440586))
	goto g
u:
	ai = base.I64_extend_i32_s(b) - 1
	bQ = ai * 365
	dI = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < b {
		goto an
	}
	C = 0 - b
	cx = base.I32_div_u_s(C, int32(400))
	aD = -1
	cy = base.I32_div_u_s(C, int32(100))
	bR = base.I64_extend_i32_s(1721422-int32(uint32(C)>>2)) + base.I64_extend_i32_s(cx^aD) + bQ
	bS = base.I64_extend_i32_s(cy ^ aD)
ao:
	if b&3 != 0 {
		D = 0
		goto j
	}
	cz = base.I32_rem_s(b, int32(100))
	if cz != 0 {
		D = 12
		goto j
	}
	cA = base.I32_rem_s(b, int32(400))
	if cA != 0 {
		goto ap
	}
	aE = 12
aq:
	D = aE
j:
	aF = 1
	dJ = int64(*(*int16)(unsafe.Add(a, uint32(D<<(uint(aF)%32)+cu<<(uint(aF)%32))+uint32(_consts[85]))))
	bK = base.F64_convert_i64_s(dJ + (bR + dI - bS) - 2440586)
	goto O
an:
	aC = base.I32_wrap_i64(ai)
	cv = base.I32_div_u_s(aC, int32(400))
	cw = base.I32_div_u_s(aC, int32(100))
	bR = base.I64_extend_i32_u(cv) + (bQ + int64(uint64(ai)>>2)&1073741823) + 1721423
	bS = base.I64_extend_i32_u(cw)
	goto ao
ap:
	aE = 0
	goto aq
ag:
	aj = base.I64_extend_i32_s(b) - 1
	bT = aj * 365
	if 0 < b {
		goto ar
	}
	G = 0 - b
	cD = base.I32_div_u_s(G, int32(400))
	aH = -1
	cE = base.I32_div_u_s(G, int32(100))
	bU = base.I64_extend_i32_s(1721422-int32(uint32(G)>>2)) + base.I64_extend_i32_s(cD^aH) + bT
	bV = base.I64_extend_i32_s(cE ^ aH)
as:
	aI = 0
	aJ = 7
	if b&3 != 0 {
		H = aI
		goto k
	}
	cF = base.I32_rem_s(b, int32(100))
	if cF != 0 {
		H = 12
		goto k
	}
	cG = base.I32_rem_s(b, int32(400))
	if cG != 0 {
		goto at
	}
	aK = 12
au:
	H = aK
k:
	aL = 1
	dK = int64(*(*int16)(unsafe.Add(a, uint32(H<<(uint(aL)%32)+E<<(uint(aL)%32))+uint32(_consts[85]))))
	r = aI
	v = base.F64_add(base.F64_convert_i32_u(F*aJ-aJ), base.F64_convert_i64_s(dK+(bU-bV)-2440585))
	goto g
ar:
	aG = base.I32_wrap_i64(aj)
	cB = base.I32_div_u_s(aG, int32(400))
	cC = base.I32_div_u_s(aG, int32(100))
	bU = base.I64_extend_i32_u(cB) + (bT + int64(uint64(aj)>>2)&1073741823) + 1721423
	bV = base.I64_extend_i32_u(cC)
	goto as
at:
	aK = 0
	goto au
ah:
	aN = 0
	goto ai
aj:
	aO = base.I32_wrap_i64(ak)
	cJ = base.I32_div_u_s(aO, int32(400))
	cK = base.I32_div_u_s(aO, int32(100))
	bX = base.I64_extend_i32_u(cJ) + (bW + int64(uint64(ak)>>2)&1073741823) + 1721423
	bY = base.I64_extend_i32_u(cK)
	goto ak
al:
	aR = 0
	goto am
w:
	q = 28
	goto c
x:
	q = 29
	goto c
y:
	aV = 28
	goto z
A:
	aW = base.I32_wrap_i64(al)
	cR = base.I32_div_u_s(aW, int32(400))
	cS = base.I32_div_u_s(aW, int32(100))
	b0 = base.I64_extend_i32_u(cR) + (bZ + int64(uint64(al)>>2)&1073741823) + 1721423
	b1 = base.I64_extend_i32_u(cS)
	goto B
C:
	aZ = 0
	goto D
E:
	a2 = -7
	goto F
G:
	a4 = cY
	goto H
I:
	a6 = a5
	goto J
K:
	a8 = base.B2i32(a7 < P)
	goto L
M:
	a9 = a2
	goto N
P:
	ba = base.F64_lt(ah, l1)
	goto Q
R:
	c = b + 1
	bb = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c < c5 {
		j = bb
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c6 < c {
		j = bb
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = *(*int32)(unsafe.Add(a, uint32(f)+24))
	switch R {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(R != 3)|base.B2i32(bt != 1)|base.B2i32(bu != 29) != 0 {
		s = bu
		goto e
	}
	if c&3 != 0 {
		goto ax
	}
	ds = base.I32_rem_s(c, int32(100))
	if ds != 0 {
		goto ay
	}
	dt = base.I32_rem_s(c, int32(400))
	if dt != 0 {
		goto az
	}
	bv = 29
aA:
	s = bv
e:
	ap = base.I64_extend_i32_s(c) - 1
	cb = ap * 365
	if 0 < c {
		goto aB
	}
	ab = 0 - c
	dw = base.I32_div_u_s(ab, int32(400))
	bx = -1
	dx = base.I32_div_u_s(ab, int32(100))
	cc = base.I64_extend_i32_s(1721422-int32(uint32(ab)>>2)) + base.I64_extend_i32_s(dw^bx) + cb
	cd = base.I64_extend_i32_s(dx ^ bx)
aC:
	by = 3
	if c&by != 0 {
		ac = 0
		goto l
	}
	dy = base.I32_rem_s(c, int32(100))
	if dy != 0 {
		ac = 12
		goto l
	}
	dz = base.I32_rem_s(c, int32(400))
	if dz != 0 {
		goto aD
	}
	bz = 12
aE:
	ac = bz
l:
	bA = 1
	dT = int64(*(*int16)(unsafe.Add(a, uint32(ac<<(uint(bA)%32)+bt<<(uint(bA)%32))+uint32(_consts[85]))))
	t = base.B2i32(R == by)
	w = base.F64_convert_i64_s(dT + (base.I64_extend_i32_s(s) + cc - cd) - 2440586)
m:
	ad = base.I32_trunc_sat_f64_s(w)
	bB = ad + 5
	if t != 0 {
		goto aF
	}
	bC = 7
aG:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = 7
	dB = base.I32_div_u_s(bB, bD)
	dC = base.I32_div_u_s(-6-ad, bD)
	if -5 <= ad {
		goto aH
	}
	bE = dC ^ -1
aI:
	bF = bE*-7 + bB
	if bF != 0 {
		goto aJ
	}
	bG = 7
aK:
	ae = dA - bG
	bH = 0
	if t != 0 {
		goto aL
	}
	bI = base.B2i32(ae < bH)
aM:
	if bI != 0 {
		goto aN
	}
	bJ = 0
aO:
	bN = base.F64_add(w, base.F64_convert_i32_s(bJ+ae))
aP:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bO = base.F64_add(base.F64_mul(bN, float64(8.64e+07)), base.F64_convert_i32_s(dD))
	*(*float64)(unsafe.Add(a, uint32(l5))) = bO
	af = 1
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+28))
	if dF == 2 {
		j = af
		goto b
	}
	bP = base.F64_sub(bO, base.F64_convert_i32_s(l2))
	*(*float64)(unsafe.Add(a, uint32(l5))) = bP
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+28))
	if dH != 0 {
		j = af
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_sub(bP, base.F64_convert_i32_s(l3))
	j = af
b:
	u = j
	goto d
aw:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 0 < V {
		goto aQ
	}
	ao = base.I64_extend_i32_s(c) - 1
	b8 = ao * 365
	bm = c & 3
	if bm != 0 {
		Y = 0
		goto n
	}
	dk = base.I32_rem_s(c, int32(100))
	if dk != 0 {
		Y = 12
		goto n
	}
	dl = base.I32_rem_s(c, int32(400))
	if dl != 0 {
		goto aR
	}
	bn = 12
aS:
	Y = bn
n:
	dR = int64(*(*int8)(unsafe.Add(a, uint32(Y+U)+uint32(_consts[101]))))
	if 0 < c {
		goto aT
	}
	Z = 0 - c
	do = base.I32_div_u_s(Z, int32(400))
	bp = -1
	dp = base.I32_div_u_s(Z, int32(100))
	b9 = base.I64_extend_i32_s(1721422-int32(uint32(Z)>>2)) + base.I64_extend_i32_s(do^bp) + b8
	ca = base.I64_extend_i32_s(dp ^ bp)
aU:
	bq = 7
	if bm != 0 {
		aa = 0
		goto o
	}
	dq = base.I32_rem_s(c, int32(100))
	if dq != 0 {
		aa = 12
		goto o
	}
	dr = base.I32_rem_s(c, int32(400))
	if dr != 0 {
		goto aV
	}
	br = 12
aW:
	aa = br
o:
	bs = 1
	dS = int64(*(*int16)(unsafe.Add(a, uint32(aa<<(uint(bs)%32)+U<<(uint(bs)%32))+uint32(_consts[85]))))
	t = 1
	w = base.F64_add(base.F64_convert_i32_s(V*bq+bq), base.F64_convert_i64_s(dS+(b9+dR-ca)-2440586))
	goto m
av:
	am = base.I64_extend_i32_s(c) - 1
	b2 = am * 365
	dO = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < c {
		goto aX
	}
	S = 0 - c
	da = base.I32_div_u_s(S, int32(400))
	bd = -1
	db = base.I32_div_u_s(S, int32(100))
	b3 = base.I64_extend_i32_s(1721422-int32(uint32(S)>>2)) + base.I64_extend_i32_s(da^bd) + b2
	b4 = base.I64_extend_i32_s(db ^ bd)
aY:
	if c&3 != 0 {
		T = 0
		goto p
	}
	dc = base.I32_rem_s(c, int32(100))
	if dc != 0 {
		T = 12
		goto p
	}
	dd = base.I32_rem_s(c, int32(400))
	if dd != 0 {
		goto aZ
	}
	be = 12
a0:
	T = be
p:
	bf = 1
	dP = int64(*(*int16)(unsafe.Add(a, uint32(T<<(uint(bf)%32)+c7<<(uint(bf)%32))+uint32(_consts[85]))))
	bN = base.F64_convert_i64_s(dP + (b3 + dO - b4) - 2440586)
	goto aP
aX:
	bc = base.I32_wrap_i64(am)
	c8 = base.I32_div_u_s(bc, int32(400))
	c9 = base.I32_div_u_s(bc, int32(100))
	b3 = base.I64_extend_i32_u(c8) + (b2 + int64(uint64(am)>>2)&1073741823) + 1721423
	b4 = base.I64_extend_i32_u(c9)
	goto aY
aZ:
	be = 0
	goto a0
aQ:
	an = base.I64_extend_i32_s(c) - 1
	b5 = an * 365
	if 0 < c {
		goto a1
	}
	W = 0 - c
	dg = base.I32_div_u_s(W, int32(400))
	bh = -1
	dh = base.I32_div_u_s(W, int32(100))
	b6 = base.I64_extend_i32_s(1721422-int32(uint32(W)>>2)) + base.I64_extend_i32_s(dg^bh) + b5
	b7 = base.I64_extend_i32_s(dh ^ bh)
a2:
	bi = 0
	bj = 7
	if c&3 != 0 {
		X = bi
		goto q
	}
	di = base.I32_rem_s(c, int32(100))
	if di != 0 {
		X = 12
		goto q
	}
	dj = base.I32_rem_s(c, int32(400))
	if dj != 0 {
		goto a3
	}
	bk = 12
a4:
	X = bk
q:
	bl = 1
	dQ = int64(*(*int16)(unsafe.Add(a, uint32(X<<(uint(bl)%32)+U<<(uint(bl)%32))+uint32(_consts[85]))))
	t = bi
	w = base.F64_add(base.F64_convert_i32_u(V*bj-bj), base.F64_convert_i64_s(dQ+(b6-b7)-2440585))
	goto m
a1:
	bg = base.I32_wrap_i64(an)
	de = base.I32_div_u_s(bg, int32(400))
	df = base.I32_div_u_s(bg, int32(100))
	b6 = base.I64_extend_i32_u(de) + (b5 + int64(uint64(an)>>2)&1073741823) + 1721423
	b7 = base.I64_extend_i32_u(df)
	goto a2
a3:
	bk = 0
	goto a4
aR:
	bn = 0
	goto aS
aT:
	bo = base.I32_wrap_i64(ao)
	dm = base.I32_div_u_s(bo, int32(400))
	dn = base.I32_div_u_s(bo, int32(100))
	b9 = base.I64_extend_i32_u(dm) + (b8 + int64(uint64(ao)>>2)&1073741823) + 1721423
	ca = base.I64_extend_i32_u(dn)
	goto aU
aV:
	br = 0
	goto aW
ax:
	s = 28
	goto e
ay:
	s = 29
	goto e
az:
	bv = 28
	goto aA
aB:
	bw = base.I32_wrap_i64(ap)
	du = base.I32_div_u_s(bw, int32(400))
	dv = base.I32_div_u_s(bw, int32(100))
	cc = base.I64_extend_i32_u(du) + (cb + int64(uint64(ap)>>2)&1073741823) + 1721423
	cd = base.I64_extend_i32_u(dv)
	goto aC
aD:
	bz = 0
	goto aE
aF:
	bC = -7
	goto aG
aH:
	bE = dB
	goto aI
aJ:
	bG = bF
	goto aK
aL:
	bI = base.B2i32(bH < ae)
	goto aM
aN:
	bJ = bC
	goto aO
}
func Fn10761(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var x, ce, d, aq, ar, cf, h, as, cg, at, ch, y, k, ci, au, cj int32
	var l, n, ck, av, cl, z, o, cm, aw, cn, p, ax, ay, az, aA, aB int32
	var b, co, cp, cq, cr, A, cs, ct, e, B, cu, aC, cv, cw, C, cx int32
	var aD, cy, cz, cA, aE, D, aF, E, F, aG, cB, cC, G, cD, aH, cE int32
	var aI, aJ, cF, cG, aK, H, aL, aM, cH, cI, aN, I, aO, cJ, cK, J int32
	var cL, aP, cM, aQ, cN, cO, aR, K, aS, aT, aU, cP, cQ, aV, q, aW int32
	var cR, cS, L, cT, aX, cU, aY, cV, cW, aZ, N, a0, r, O, a1, a2 int32
	var cX, a3, cY, cZ, a4, a5, a6, P, a7, a8, a9, c0, Q, c1, c2, c3 int32
	var c4, i, ba, c, bb, c5, c6, f, R, c7, bc, c8, c9, S, da, bd int32
	var db, dc, dd, be, T, bf, U, V, bg, de, df, W, dg, bh, dh, bi int32
	var bj, di, dj, bk, X, bl, bm, dk, dl, bn, Y, bo, dm, dn, Z, do int32
	var bp, dp, bq, dq, dr, br, aa, bs, bt, bu, ds, dt, bv, s, bw, du int32
	var dv, ab, dw, bx, dx, by, dy, dz, bz, ac, bA, t, ad, bB, bC, dA int32
	var bD, dB, dC, bE, bF, bG, ae, bH, bI, bJ, dD, af, dE, dF, dG, dH int32
	var j, u int32
	var ag, v, bK, bL, bM, ah, w, bN, bO, bP float64
	var ai, bQ, dI, bR, bS, dJ, aj, bT, bU, bV, dK, ak, bW, dL, bX, bY int64
	var dM, al, bZ, b0, b1, dN, am, b2, dO, b3, b4, dP, an, b5, b6, b7 int64
	var dQ, ao, b8, dR, b9, ca, dS, ap, cb, cc, cd, dT int64
	x = 0
	ce = m.G0
	d = ce - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	ag = base.F64_floor(base.F64_div(l1, float64(8.64e+07)))
	if base.F64_gt(ag, float64(2.147483647e+09))|base.F64_lt(ag, float64(-2.147483648e+09)) == x {
		goto r
	}
	b = x
s:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if co < b {
		goto t
	}
	A = 0
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b < cs {
		i = A
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ct < b {
		i = A
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	B = *(*int32)(unsafe.Add(a, uint32(e)+24))
	switch B {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(B != 3)|base.B2i32(aT != 1)|base.B2i32(aU != 29) != 0 {
		q = aU
		goto c
	}
	if b&3 != 0 {
		goto w
	}
	cP = base.I32_rem_s(b, int32(100))
	if cP != 0 {
		goto x
	}
	cQ = base.I32_rem_s(b, int32(400))
	if cQ != 0 {
		goto y
	}
	aV = 29
z:
	q = aV
c:
	al = base.I64_extend_i32_s(b) - 1
	bZ = al * 365
	if 0 < b {
		goto A
	}
	L = 0 - b
	cT = base.I32_div_u_s(L, int32(400))
	aX = -1
	cU = base.I32_div_u_s(L, int32(100))
	b0 = base.I64_extend_i32_s(1721422-int32(uint32(L)>>2)) + base.I64_extend_i32_s(cT^aX) + bZ
	b1 = base.I64_extend_i32_s(cU ^ aX)
B:
	aY = 3
	if b&aY != 0 {
		N = 0
		goto f
	}
	cV = base.I32_rem_s(b, int32(100))
	if cV != 0 {
		N = 12
		goto f
	}
	cW = base.I32_rem_s(b, int32(400))
	if cW != 0 {
		goto C
	}
	aZ = 12
D:
	N = aZ
f:
	a0 = 1
	dN = int64(*(*int16)(unsafe.Add(a, uint32(N<<(uint(a0)%32)+aT<<(uint(a0)%32))+uint32(_consts[85]))))
	r = base.B2i32(B == aY)
	v = base.F64_convert_i64_s(dN + (base.I64_extend_i32_s(q) + b0 - b1) - 2440586)
g:
	O = base.I32_trunc_sat_f64_s(v)
	a1 = O + 5
	if r != 0 {
		goto E
	}
	a2 = 7
F:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = 7
	cY = base.I32_div_u_s(a1, a3)
	cZ = base.I32_div_u_s(-6-O, a3)
	if -5 <= O {
		goto G
	}
	a4 = cZ ^ -1
H:
	a5 = a4*-7 + a1
	if a5 != 0 {
		goto I
	}
	a6 = 7
J:
	P = cX - a6
	a7 = 0
	if r != 0 {
		goto K
	}
	a8 = base.B2i32(P < a7)
L:
	if a8 != 0 {
		goto M
	}
	a9 = 0
N:
	bK = base.F64_add(v, base.F64_convert_i32_s(a9+P))
O:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bL = base.F64_add(base.F64_mul(bK, float64(8.64e+07)), base.F64_convert_i32_s(c0))
	*(*float64)(unsafe.Add(a, uint32(d))) = bL
	Q = 1
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+28))
	if c2 == 2 {
		i = Q
		goto a
	}
	bM = base.F64_sub(bL, base.F64_convert_i32_s(l2))
	*(*float64)(unsafe.Add(a, uint32(d))) = bM
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+28))
	if c4 != 0 {
		i = Q
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_sub(bM, base.F64_convert_i32_s(l3))
	i = Q
a:
	if i == 0 {
		u = A
		goto d
	}
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	if l4|base.F64_ne(l1, ah) != 0 {
		goto P
	}
	ba = 1
Q:
	if ba != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(l5))) = ah
	u = 1
d:
	m.G0 = d + 16
	m.StepsLeft = g
	return u
r:
	aq = base.I32_trunc_sat_f64_s(ag)
	ar = d + 8
	cf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cf <= 0 {
		goto S
	}
	aA = 0
T:
	aB = aA
U:
	b = aB
	goto s
S:
	h = aq + 719162
	if h < aq {
		goto V
	}
	as = 146097
	cg = base.I32_div_u_s(h, as)
	at = -1
	ch = base.I32_div_u_s(h^at, as)
	if 0 <= h {
		goto W
	}
	y = ch ^ at
X:
	k = y*-146097 + h
	if 0 <= k {
		goto Y
	}
	au = -1
	cj = base.I32_div_u_s(k^au, int32(36524))
	l = cj ^ au
Z:
	n = l*-36524 + k
	if 0 <= n {
		goto aa
	}
	av = -1
	cl = base.I32_div_u_s(n^av, int32(1461))
	z = cl ^ av
ab:
	o = z*-1461 + n
	if 0 <= o {
		goto ac
	}
	aw = -1
	cn = base.I32_div_u_s(o^aw, int32(365))
	p = cn ^ aw
ad:
	ax = 4
	ay = base.B2i32(l != ax) & base.B2i32(p != ax)
	if ay != 0 {
		goto ae
	}
	az = 366
af:
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(az)
	aA = l*100 + y*400 + z<<2 + p + ay
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	aB = 0
	goto U
W:
	y = cg
	goto X
Y:
	ci = base.I32_div_u_s(k, int32(36524))
	l = ci
	goto Z
aa:
	ck = base.I32_div_u_s(n, int32(1461))
	z = ck
	goto ab
ac:
	cm = base.I32_div_u_s(o, int32(365))
	p = cm
	goto ad
ae:
	az = p*65171 + o + 1
	goto af
t:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+32))
	m.StepsLeft = g - 1
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, l5)
	a = m.M
	g = m.StepsLeft
	u = cr
	goto d
v:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 0 < F {
		goto ag
	}
	ak = base.I64_extend_i32_s(b) - 1
	bW = ak * 365
	aM = b & 3
	if aM != 0 {
		I = 0
		goto h
	}
	cH = base.I32_rem_s(b, int32(100))
	if cH != 0 {
		I = 12
		goto h
	}
	cI = base.I32_rem_s(b, int32(400))
	if cI != 0 {
		goto ah
	}
	aN = 12
ai:
	I = aN
h:
	dL = int64(*(*int8)(unsafe.Add(a, uint32(I+E)+uint32(_consts[101]))))
	if 0 < b {
		goto aj
	}
	J = 0 - b
	cL = base.I32_div_u_s(J, int32(400))
	aP = -1
	cM = base.I32_div_u_s(J, int32(100))
	bX = base.I64_extend_i32_s(1721422-int32(uint32(J)>>2)) + base.I64_extend_i32_s(cL^aP) + bW
	bY = base.I64_extend_i32_s(cM ^ aP)
ak:
	aQ = 7
	if aM != 0 {
		K = 0
		goto i
	}
	cN = base.I32_rem_s(b, int32(100))
	if cN != 0 {
		K = 12
		goto i
	}
	cO = base.I32_rem_s(b, int32(400))
	if cO != 0 {
		goto al
	}
	aR = 12
am:
	K = aR
i:
	aS = 1
	dM = int64(*(*int16)(unsafe.Add(a, uint32(K<<(uint(aS)%32)+E<<(uint(aS)%32))+uint32(_consts[85]))))
	r = 1
	v = base.F64_add(base.F64_convert_i32_s(F*aQ+aQ), base.F64_convert_i64_s(dM+(bX+dL-bY)-2440586))
	goto g
u:
	ai = base.I64_extend_i32_s(b) - 1
	bQ = ai * 365
	dI = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < b {
		goto an
	}
	C = 0 - b
	cx = base.I32_div_u_s(C, int32(400))
	aD = -1
	cy = base.I32_div_u_s(C, int32(100))
	bR = base.I64_extend_i32_s(1721422-int32(uint32(C)>>2)) + base.I64_extend_i32_s(cx^aD) + bQ
	bS = base.I64_extend_i32_s(cy ^ aD)
ao:
	if b&3 != 0 {
		D = 0
		goto j
	}
	cz = base.I32_rem_s(b, int32(100))
	if cz != 0 {
		D = 12
		goto j
	}
	cA = base.I32_rem_s(b, int32(400))
	if cA != 0 {
		goto ap
	}
	aE = 12
aq:
	D = aE
j:
	aF = 1
	dJ = int64(*(*int16)(unsafe.Add(a, uint32(D<<(uint(aF)%32)+cu<<(uint(aF)%32))+uint32(_consts[85]))))
	bK = base.F64_convert_i64_s(dJ + (bR + dI - bS) - 2440586)
	goto O
an:
	aC = base.I32_wrap_i64(ai)
	cv = base.I32_div_u_s(aC, int32(400))
	cw = base.I32_div_u_s(aC, int32(100))
	bR = base.I64_extend_i32_u(cv) + (bQ + int64(uint64(ai)>>2)&1073741823) + 1721423
	bS = base.I64_extend_i32_u(cw)
	goto ao
ap:
	aE = 0
	goto aq
ag:
	aj = base.I64_extend_i32_s(b) - 1
	bT = aj * 365
	if 0 < b {
		goto ar
	}
	G = 0 - b
	cD = base.I32_div_u_s(G, int32(400))
	aH = -1
	cE = base.I32_div_u_s(G, int32(100))
	bU = base.I64_extend_i32_s(1721422-int32(uint32(G)>>2)) + base.I64_extend_i32_s(cD^aH) + bT
	bV = base.I64_extend_i32_s(cE ^ aH)
as:
	aI = 0
	aJ = 7
	if b&3 != 0 {
		H = aI
		goto k
	}
	cF = base.I32_rem_s(b, int32(100))
	if cF != 0 {
		H = 12
		goto k
	}
	cG = base.I32_rem_s(b, int32(400))
	if cG != 0 {
		goto at
	}
	aK = 12
au:
	H = aK
k:
	aL = 1
	dK = int64(*(*int16)(unsafe.Add(a, uint32(H<<(uint(aL)%32)+E<<(uint(aL)%32))+uint32(_consts[85]))))
	r = aI
	v = base.F64_add(base.F64_convert_i32_u(F*aJ-aJ), base.F64_convert_i64_s(dK+(bU-bV)-2440585))
	goto g
ar:
	aG = base.I32_wrap_i64(aj)
	cB = base.I32_div_u_s(aG, int32(400))
	cC = base.I32_div_u_s(aG, int32(100))
	bU = base.I64_extend_i32_u(cB) + (bT + int64(uint64(aj)>>2)&1073741823) + 1721423
	bV = base.I64_extend_i32_u(cC)
	goto as
at:
	aK = 0
	goto au
ah:
	aN = 0
	goto ai
aj:
	aO = base.I32_wrap_i64(ak)
	cJ = base.I32_div_u_s(aO, int32(400))
	cK = base.I32_div_u_s(aO, int32(100))
	bX = base.I64_extend_i32_u(cJ) + (bW + int64(uint64(ak)>>2)&1073741823) + 1721423
	bY = base.I64_extend_i32_u(cK)
	goto ak
al:
	aR = 0
	goto am
w:
	q = 28
	goto c
x:
	q = 29
	goto c
y:
	aV = 28
	goto z
A:
	aW = base.I32_wrap_i64(al)
	cR = base.I32_div_u_s(aW, int32(400))
	cS = base.I32_div_u_s(aW, int32(100))
	b0 = base.I64_extend_i32_u(cR) + (bZ + int64(uint64(al)>>2)&1073741823) + 1721423
	b1 = base.I64_extend_i32_u(cS)
	goto B
C:
	aZ = 0
	goto D
E:
	a2 = -7
	goto F
G:
	a4 = cY
	goto H
I:
	a6 = a5
	goto J
K:
	a8 = base.B2i32(a7 < P)
	goto L
M:
	a9 = a2
	goto N
P:
	ba = base.F64_gt(ah, l1)
	goto Q
R:
	c = b - 1
	bb = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c < c5 {
		j = bb
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c6 < c {
		j = bb
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = *(*int32)(unsafe.Add(a, uint32(f)+24))
	switch R {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(R != 3)|base.B2i32(bt != 1)|base.B2i32(bu != 29) != 0 {
		s = bu
		goto e
	}
	if c&3 != 0 {
		goto ax
	}
	ds = base.I32_rem_s(c, int32(100))
	if ds != 0 {
		goto ay
	}
	dt = base.I32_rem_s(c, int32(400))
	if dt != 0 {
		goto az
	}
	bv = 29
aA:
	s = bv
e:
	ap = base.I64_extend_i32_s(c) - 1
	cb = ap * 365
	if 0 < c {
		goto aB
	}
	ab = 0 - c
	dw = base.I32_div_u_s(ab, int32(400))
	bx = -1
	dx = base.I32_div_u_s(ab, int32(100))
	cc = base.I64_extend_i32_s(1721422-int32(uint32(ab)>>2)) + base.I64_extend_i32_s(dw^bx) + cb
	cd = base.I64_extend_i32_s(dx ^ bx)
aC:
	by = 3
	if c&by != 0 {
		ac = 0
		goto l
	}
	dy = base.I32_rem_s(c, int32(100))
	if dy != 0 {
		ac = 12
		goto l
	}
	dz = base.I32_rem_s(c, int32(400))
	if dz != 0 {
		goto aD
	}
	bz = 12
aE:
	ac = bz
l:
	bA = 1
	dT = int64(*(*int16)(unsafe.Add(a, uint32(ac<<(uint(bA)%32)+bt<<(uint(bA)%32))+uint32(_consts[85]))))
	t = base.B2i32(R == by)
	w = base.F64_convert_i64_s(dT + (base.I64_extend_i32_s(s) + cc - cd) - 2440586)
m:
	ad = base.I32_trunc_sat_f64_s(w)
	bB = ad + 5
	if t != 0 {
		goto aF
	}
	bC = 7
aG:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = 7
	dB = base.I32_div_u_s(bB, bD)
	dC = base.I32_div_u_s(-6-ad, bD)
	if -5 <= ad {
		goto aH
	}
	bE = dC ^ -1
aI:
	bF = bE*-7 + bB
	if bF != 0 {
		goto aJ
	}
	bG = 7
aK:
	ae = dA - bG
	bH = 0
	if t != 0 {
		goto aL
	}
	bI = base.B2i32(ae < bH)
aM:
	if bI != 0 {
		goto aN
	}
	bJ = 0
aO:
	bN = base.F64_add(w, base.F64_convert_i32_s(bJ+ae))
aP:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bO = base.F64_add(base.F64_mul(bN, float64(8.64e+07)), base.F64_convert_i32_s(dD))
	*(*float64)(unsafe.Add(a, uint32(l5))) = bO
	af = 1
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+28))
	if dF == 2 {
		j = af
		goto b
	}
	bP = base.F64_sub(bO, base.F64_convert_i32_s(l2))
	*(*float64)(unsafe.Add(a, uint32(l5))) = bP
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+28))
	if dH != 0 {
		j = af
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_sub(bP, base.F64_convert_i32_s(l3))
	j = af
b:
	u = j
	goto d
aw:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 0 < V {
		goto aQ
	}
	ao = base.I64_extend_i32_s(c) - 1
	b8 = ao * 365
	bm = c & 3
	if bm != 0 {
		Y = 0
		goto n
	}
	dk = base.I32_rem_s(c, int32(100))
	if dk != 0 {
		Y = 12
		goto n
	}
	dl = base.I32_rem_s(c, int32(400))
	if dl != 0 {
		goto aR
	}
	bn = 12
aS:
	Y = bn
n:
	dR = int64(*(*int8)(unsafe.Add(a, uint32(Y+U)+uint32(_consts[101]))))
	if 0 < c {
		goto aT
	}
	Z = 0 - c
	do = base.I32_div_u_s(Z, int32(400))
	bp = -1
	dp = base.I32_div_u_s(Z, int32(100))
	b9 = base.I64_extend_i32_s(1721422-int32(uint32(Z)>>2)) + base.I64_extend_i32_s(do^bp) + b8
	ca = base.I64_extend_i32_s(dp ^ bp)
aU:
	bq = 7
	if bm != 0 {
		aa = 0
		goto o
	}
	dq = base.I32_rem_s(c, int32(100))
	if dq != 0 {
		aa = 12
		goto o
	}
	dr = base.I32_rem_s(c, int32(400))
	if dr != 0 {
		goto aV
	}
	br = 12
aW:
	aa = br
o:
	bs = 1
	dS = int64(*(*int16)(unsafe.Add(a, uint32(aa<<(uint(bs)%32)+U<<(uint(bs)%32))+uint32(_consts[85]))))
	t = 1
	w = base.F64_add(base.F64_convert_i32_s(V*bq+bq), base.F64_convert_i64_s(dS+(b9+dR-ca)-2440586))
	goto m
av:
	am = base.I64_extend_i32_s(c) - 1
	b2 = am * 365
	dO = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < c {
		goto aX
	}
	S = 0 - c
	da = base.I32_div_u_s(S, int32(400))
	bd = -1
	db = base.I32_div_u_s(S, int32(100))
	b3 = base.I64_extend_i32_s(1721422-int32(uint32(S)>>2)) + base.I64_extend_i32_s(da^bd) + b2
	b4 = base.I64_extend_i32_s(db ^ bd)
aY:
	if c&3 != 0 {
		T = 0
		goto p
	}
	dc = base.I32_rem_s(c, int32(100))
	if dc != 0 {
		T = 12
		goto p
	}
	dd = base.I32_rem_s(c, int32(400))
	if dd != 0 {
		goto aZ
	}
	be = 12
a0:
	T = be
p:
	bf = 1
	dP = int64(*(*int16)(unsafe.Add(a, uint32(T<<(uint(bf)%32)+c7<<(uint(bf)%32))+uint32(_consts[85]))))
	bN = base.F64_convert_i64_s(dP + (b3 + dO - b4) - 2440586)
	goto aP
aX:
	bc = base.I32_wrap_i64(am)
	c8 = base.I32_div_u_s(bc, int32(400))
	c9 = base.I32_div_u_s(bc, int32(100))
	b3 = base.I64_extend_i32_u(c8) + (b2 + int64(uint64(am)>>2)&1073741823) + 1721423
	b4 = base.I64_extend_i32_u(c9)
	goto aY
aZ:
	be = 0
	goto a0
aQ:
	an = base.I64_extend_i32_s(c) - 1
	b5 = an * 365
	if 0 < c {
		goto a1
	}
	W = 0 - c
	dg = base.I32_div_u_s(W, int32(400))
	bh = -1
	dh = base.I32_div_u_s(W, int32(100))
	b6 = base.I64_extend_i32_s(1721422-int32(uint32(W)>>2)) + base.I64_extend_i32_s(dg^bh) + b5
	b7 = base.I64_extend_i32_s(dh ^ bh)
a2:
	bi = 0
	bj = 7
	if c&3 != 0 {
		X = bi
		goto q
	}
	di = base.I32_rem_s(c, int32(100))
	if di != 0 {
		X = 12
		goto q
	}
	dj = base.I32_rem_s(c, int32(400))
	if dj != 0 {
		goto a3
	}
	bk = 12
a4:
	X = bk
q:
	bl = 1
	dQ = int64(*(*int16)(unsafe.Add(a, uint32(X<<(uint(bl)%32)+U<<(uint(bl)%32))+uint32(_consts[85]))))
	t = bi
	w = base.F64_add(base.F64_convert_i32_u(V*bj-bj), base.F64_convert_i64_s(dQ+(b6-b7)-2440585))
	goto m
a1:
	bg = base.I32_wrap_i64(an)
	de = base.I32_div_u_s(bg, int32(400))
	df = base.I32_div_u_s(bg, int32(100))
	b6 = base.I64_extend_i32_u(de) + (b5 + int64(uint64(an)>>2)&1073741823) + 1721423
	b7 = base.I64_extend_i32_u(df)
	goto a2
a3:
	bk = 0
	goto a4
aR:
	bn = 0
	goto aS
aT:
	bo = base.I32_wrap_i64(ao)
	dm = base.I32_div_u_s(bo, int32(400))
	dn = base.I32_div_u_s(bo, int32(100))
	b9 = base.I64_extend_i32_u(dm) + (b8 + int64(uint64(ao)>>2)&1073741823) + 1721423
	ca = base.I64_extend_i32_u(dn)
	goto aU
aV:
	br = 0
	goto aW
ax:
	s = 28
	goto e
ay:
	s = 29
	goto e
az:
	bv = 28
	goto aA
aB:
	bw = base.I32_wrap_i64(ap)
	du = base.I32_div_u_s(bw, int32(400))
	dv = base.I32_div_u_s(bw, int32(100))
	cc = base.I64_extend_i32_u(du) + (cb + int64(uint64(ap)>>2)&1073741823) + 1721423
	cd = base.I64_extend_i32_u(dv)
	goto aC
aD:
	bz = 0
	goto aE
aF:
	bC = -7
	goto aG
aH:
	bE = dB
	goto aI
aJ:
	bG = bF
	goto aK
aL:
	bI = base.B2i32(bH < ae)
	goto aM
aN:
	bJ = bC
	goto aO
}
func Fn10793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, p, c, q, g, r, s, t, h, i, d, e, u, j, v int32
	var k, w, x, l, n int32
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn8607(m, o, p, 4, 6551, l2, f, l3)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c <= f {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < q {
		goto a
	}
	g = l0 + 4
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	t = Fn10795(m, g, l1, s+8, l2, l3)
	a = m.M
	b = m.StepsLeft
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(t == h)&base.B2i32(i <= h) != 0 {
		goto b
	}
	if base.B2i32(c == 1)|base.B2i32(0 < i) != 0 {
		goto a
	}
	d = 0
	e = c - 2
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = u + d
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 8
	w = *(*int32)(unsafe.Add(a, uint32(j+4)))
	m.StepsLeft = b - 1
	x = Fn10795(m, g, v+k, w+k, l2, l3)
	a = m.M
	b = m.StepsLeft
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(x == l)&base.B2i32(n <= l) != 0 {
		goto b
	}
	if 0 < n {
		goto a
	}
	if e != 0 {
		d = d + 4
		e = e - 1
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
}
func Fn10894(m *base.Module, l0 int32) int32 {
	var b, a int32
	if 128 <= l0 {
		goto c
	}
	if 33 <= uint32(l0) {
		a = 0
		goto a
	}
	a = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(l0)) % 64)))
a:
	return a & 1
c:
	b = 1
	if l0 <= 8191 {
		goto d
	}
	switch l0 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		a = b
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto b
	default:
	}
	if base.B2i32(l0 == 12288)|base.B2i32(l0 == 65279) != 0 {
		a = b
		goto a
	}
b:
	a = 0
	goto a
d:
	if base.B2i32(l0 == 160)|base.B2i32(l0 == 5760) != 0 {
		a = b
		goto a
	}
	if l0 != 6158 {
		goto b
	}
	a = b
	goto a
}
func Fn10895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, i, Q, g, R, S, j, r, T, U, k, l, V, W, s int32
	var X, t, Y, c, u, Z, aa, v, ab, w, x, ac, y, ad, d, ae int32
	var af, ag, ah, ai, aj, z, ak, al, am, A, B, an, ao, n, ap, h int32
	var aq, ar, o, C, as, at, p, q, au, av, D, aw, E, ax, e, F int32
	var ay, az, G, aA, H, I, aB, J, aC, f, aD, aE, aF, aG, aH, aI int32
	var K, aJ, aK, aL, L, N int32
	_, _ = U, at
	if l2 == 0 {
		N = 255
		m.StepsLeft = b
		return base.B2i32(l0&N == l1&N)
	}
	if 0 <= l0 {
		goto d
	}
	A = l0
e:
	B = base.I32_extend8_s(l1)
	if 0 <= B {
		goto f
	}
	L = l1
g:
	m.StepsLeft = b
	return base.B2i32(A&255 == L&255)
d:
	O = base.AtomicLoad32_8u(m, int32(25959636), int32(0))
	if O&1 != 0 {
		goto a
	}
	P = 25959636
	i = 0
	Q = m.G0
	g = Q - 32
	m.G0 = g
	R = base.AtomicLoad32_8u(m, P, i)
	if R == i {
		goto h
	}
	s = i
i:
	m.G0 = g + 32
	if s == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn801(m)
	a = m.M
	b = m.StepsLeft
	t = 25946928
	Y = m.G0
	c = Y - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[104]))))
	if Z != -1 {
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, _consts[105]))
	v = aa - 1
	ab = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(v) < uint32((ab-w)>>2) {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = *(*int32)(unsafe.Add(a, _consts[102]))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, z, l0)
	a = m.M
	b = m.StepsLeft
	A = am
	goto e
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
h:
	m.StepsLeft = b - 1
	S = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto o
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if j&2 != 0 {
		goto p
	}
	l = j
q:
	if l != 1 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	W = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto n
	}
	s = base.B2i32(l != 1)
	goto i
p:
	r = j
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = r | 4
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(T)
	m.StepsLeft = b - 1
	U = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	k = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if k&2 != 0 {
		r = k
		goto t
	}
	l = k
	goto q
r:
	V = 2
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(V)
	goto s
u:
	*(*int32)(unsafe.Add(a, _consts[102])) = x
	ac = 25959636
	y = 0
	ad = m.G0
	d = ad - 48
	m.G0 = d
	ae = 1
	base.AtomicStore32_8(m, ac, y, ae)
	m.StepsLeft = b - 1
	af = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if af == y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, t, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto k
w:
	m.G0 = c + 16
	goto u
l:
	x = *(*int32)(unsafe.Add(a, uint32(w+v<<2)))
	if x != 0 {
		goto w
	}
	goto m
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	ah = 1
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(ah)
	m.StepsLeft = b - 1
	ai = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto y
	}
	if ag&4 != 0 {
		goto z
	}
A:
	m.G0 = d + 48
	goto a
z:
	m.StepsLeft = b - 1
	aj = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto x
	}
	goto A
f:
	an = base.AtomicLoad32_8u(m, int32(25959636), int32(0))
	if an&1 != 0 {
		goto b
	}
	ao = 25959636
	n = 0
	ap = m.G0
	h = ap - 32
	m.G0 = h
	aq = base.AtomicLoad32_8u(m, ao, n)
	if aq == n {
		goto B
	}
	D = n
C:
	m.G0 = h + 32
	if D == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aw = Fn801(m)
	a = m.M
	b = m.StepsLeft
	E = 25946928
	ax = m.G0
	e = ax - 16
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[104]))))
	if ay != -1 {
		goto D
	}
E:
	az = *(*int32)(unsafe.Add(a, _consts[105]))
	G = az - 1
	aA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(G) < uint32((aA-H)>>2) {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = *(*int32)(unsafe.Add(a, _consts[102]))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, K, B)
	a = m.M
	b = m.StepsLeft
	L = aL
	goto g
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
B:
	m.StepsLeft = b - 1
	ar = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto I
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if o&2 != 0 {
		goto J
	}
	q = o
K:
	if q != 1 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	av = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto H
	}
	D = base.B2i32(q != 1)
	goto C
J:
	C = o
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = C | 4
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(as)
	m.StepsLeft = b - 1
	at = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	p = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if p&2 != 0 {
		C = p
		goto N
	}
	q = p
	goto K
L:
	au = 2
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(au)
	goto M
O:
	*(*int32)(unsafe.Add(a, _consts[102])) = I
	aB = 25959636
	J = 0
	aC = m.G0
	f = aC - 48
	m.G0 = f
	aD = 1
	base.AtomicStore32_8(m, aB, J, aD)
	m.StepsLeft = b - 1
	aE = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aE == J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.StepsLeft = b - 1
	Fn605(m, E, e+8, 186)
	a = m.M
	b = m.StepsLeft
	goto E
Q:
	m.G0 = e + 16
	goto O
F:
	I = *(*int32)(unsafe.Add(a, uint32(H+G<<2)))
	if I != 0 {
		goto Q
	}
	goto G
R:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	aG = 1
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(aG)
	m.StepsLeft = b - 1
	aH = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto S
	}
	if aF&4 != 0 {
		goto T
	}
c:
	m.G0 = f + 48
	goto b
T:
	m.StepsLeft = b - 1
	aI = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto R
	}
	goto c
	goto c
}
func Fn10901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, P, Q, i, R, g, S, T, j, v, U, V, k, l, W, X int32
	var w, Y, x, Z, c, y, aa, ab, z, ac, A, B, ad, C, ae, d int32
	var af, ag, ah, ai, aj, ak, D, al, am, an, n, E, ao, ap, o, aq int32
	var h, ar, as, p, F, at, au, q, r, av, aw, G, ax, H, ay, e int32
	var I, az, aA, J, aB, K, L, aC, N, aD, f, aE, aF, aG, aH, aI int32
	var aJ, O, aK, aL, aM, s, t int32
	_, _ = V, au
	u = l1 & 255
	if l2 == 0 {
		s = l0
		t = u
		goto a
	}
	if uint32(l0) <= 127 {
		goto e
	}
	n = l0
f:
	E = base.I32_extend8_s(l1)
	if E < 0 {
		s = n
		t = u
		goto a
	}
	ao = base.AtomicLoad32_8u(m, int32(25959636), int32(0))
	if ao&1 != 0 {
		goto b
	}
	ap = 25959636
	o = 0
	aq = m.G0
	h = aq - 32
	m.G0 = h
	ar = base.AtomicLoad32_8u(m, ap, o)
	if ar == o {
		goto g
	}
	G = o
h:
	m.G0 = h + 32
	if G == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn801(m)
	a = m.M
	b = m.StepsLeft
	H = 25946928
	ay = m.G0
	e = ay - 16
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[104]))))
	if az != -1 {
		goto i
	}
j:
	aA = *(*int32)(unsafe.Add(a, _consts[105]))
	J = aA - 1
	aB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(J) < uint32((aB-K)>>2) {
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
a:
	m.StepsLeft = b
	return base.B2i32(s == t)
e:
	P = base.AtomicLoad32_8u(m, int32(25959636), int32(0))
	if P&1 != 0 {
		goto c
	}
	Q = 25959636
	i = 0
	R = m.G0
	g = R - 32
	m.G0 = g
	S = base.AtomicLoad32_8u(m, Q, i)
	if S == i {
		goto m
	}
	w = i
n:
	m.G0 = g + 32
	if w == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Y = Fn801(m)
	a = m.M
	b = m.StepsLeft
	x = 25946928
	Z = m.G0
	c = Z - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[104]))))
	if aa != -1 {
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, _consts[105]))
	z = ab - 1
	ac = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(z) < uint32((ac-A)>>2) {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = *(*int32)(unsafe.Add(a, _consts[102]))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+20))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, D, base.I32_extend8_s(l0))
	a = m.M
	b = m.StepsLeft
	n = an & 255
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, g+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	T = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto t
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if j&2 != 0 {
		goto u
	}
	l = j
v:
	if l != 1 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	X = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto s
	}
	w = base.B2i32(l != 1)
	goto n
u:
	v = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = v | 4
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(U)
	m.StepsLeft = b - 1
	V = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	k = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if k&2 != 0 {
		v = k
		goto y
	}
	l = k
	goto v
w:
	W = 2
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(W)
	goto x
z:
	*(*int32)(unsafe.Add(a, _consts[102])) = B
	ad = 25959636
	C = 0
	ae = m.G0
	d = ae - 48
	m.G0 = d
	af = 1
	base.AtomicStore32_8(m, ad, C, af)
	m.StepsLeft = b - 1
	ag = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ag == C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, x, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto p
B:
	m.G0 = c + 16
	goto z
q:
	B = *(*int32)(unsafe.Add(a, uint32(A+z<<2)))
	if B != 0 {
		goto B
	}
	goto r
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	ai = 1
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(ai)
	m.StepsLeft = b - 1
	aj = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto D
	}
	if ah&4 != 0 {
		goto E
	}
F:
	m.G0 = d + 48
	goto c
E:
	m.StepsLeft = b - 1
	ak = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto C
	}
	goto F
b:
	O = *(*int32)(unsafe.Add(a, _consts[102]))
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, O, E)
	a = m.M
	b = m.StepsLeft
	s = n
	t = aM & 255
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, h+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	as = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto H
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if p&2 != 0 {
		goto I
	}
	r = p
J:
	if r != 1 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	aw = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto G
	}
	G = base.B2i32(r != 1)
	goto h
I:
	F = p
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = F | 4
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(at)
	m.StepsLeft = b - 1
	au = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if q&2 != 0 {
		F = q
		goto M
	}
	r = q
	goto J
K:
	av = 2
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(av)
	goto L
N:
	*(*int32)(unsafe.Add(a, _consts[102])) = L
	aC = 25959636
	N = 0
	aD = m.G0
	f = aD - 48
	m.G0 = f
	aE = 1
	base.AtomicStore32_8(m, aC, N, aE)
	m.StepsLeft = b - 1
	aF = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aF == N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.StepsLeft = b - 1
	Fn605(m, H, e+8, 186)
	a = m.M
	b = m.StepsLeft
	goto j
P:
	m.G0 = e + 16
	goto N
k:
	L = *(*int32)(unsafe.Add(a, uint32(K+J<<2)))
	if L != 0 {
		goto P
	}
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	aH = 1
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(aH)
	m.StepsLeft = b - 1
	aI = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto R
	}
	if aG&4 != 0 {
		goto S
	}
d:
	m.G0 = f + 48
	goto b
S:
	m.StepsLeft = b - 1
	aJ = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto Q
	}
	goto d
	goto d
}
func Fn10940(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, k, c int32
	var d, f, g, h, i int64
	var a, j float64
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(e-8)))
	d = *(*int64)(unsafe.Add(b, uint32(k+l1)))
	if uint64(d) < 18446743528248705024 {
		a = base.F64_reinterpret_i64(d)
	} else {
		a = base.F64_convert_i32_s(base.I32_wrap_i64(d))
	}
	f = base.I64_reinterpret_f64(a)
	g = f & 9223372036854775807
	h = 9218868437227405312
	c = 0
	if base.B2i32(f == int64(-9223372036854775807-1))|base.B2i32(g == h)|base.B2i32(uint64(h) < uint64(g))|base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == c)|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == c)|base.F64_ne(a, base.F64_trunc(a))) == c {
		i = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a)) | -541165879296
	} else {
		if base.F64_ne(a, a) != 0 {
			j = math.Float64frombits(uint64(0x7ff8000000000000))
		} else {
			j = a
		}
		i = base.I64_reinterpret_f64(j)
	}
	*(*int64)(unsafe.Add(b, uint32(e-16))) = i
	return 1
}
func Fn10962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, q, r, af, e, f, ag, d, g, s, ah, c, ai, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, aj, G, h, H int32
	var ak, I, J, K, i, j, L, N, O, al, k, P, Q, R, S, T int32
	var U, V, am, l, an, W, n, X, ao, Y, o, Z, p, aa, ab, ap int32
	var aq int32
	var ar, as, ac int64
	ad = m.G0
	b = ad - 48
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 8
	r = *(*int32)(unsafe.Add(a, uint32(ae-q)))
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(l2+r))))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + e | 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	f = *(*int32)(unsafe.Add(a, uint32(r+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f & 255
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(f)>>(uint(q)%32)) & 15
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar == 0 {
		goto e
	}
	ac = -523986010112
f:
	*(*int64)(unsafe.Add(a, uint32(ag-e))) = ac
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	m.G0 = b + 48
	return 1
e:
	d = b + 40
	g = b + 4
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = base.I32_rem_s(c, int32(100))
	if ai != 0 {
		goto g
	}
	t = 15
h:
	u = t & c
	if u != 0 {
		goto i
	}
	v = 25534708
j:
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(ah<<2+v-w)))
	y = c - 1601
	z = 400
	A = base.I32_div_s(y, z)
	B = c * 365
	C = A + B
	D = c - 1969
	E = base.I32_div_s(D, w)
	F = c - 1901
	aj = base.I32_div_s(F, int32(-100))
	G = E + aj
	h = 31
	H = (y - A*z) >> (uint(h) % 32)
	ak = base.I32_rem_s(F, int32(100))
	I = int32(uint32(ak) >> (uint(h) % 32))
	J = (D - E<<2) >> (uint(h) % 32)
	K = 7
	i = base.I32_rem_s(s+(C+(x+G))+H+I+J-719047, K)
	if i < 0 {
		goto k
	}
	j = i
l:
	if j != 0 {
		goto m
	}
	L = 7
n:
	N = s + x - L
	O = N + 10
	al = base.I32_div_s(O, int32(7))
	if uint32(N+16) <= 12 {
		goto o
	}
	if 6 < uint32(O-371) {
		goto a
	}
	Z = 7
	p = base.I32_rem_s(C+G+H+I+J-719046, Z)
	if p < 0 {
		goto p
	}
	aa = p
q:
	switch aa - 3 {
	case 0:
		goto r
	case 1:
		goto a
	default:
	}
s:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d))) = c + ab
b:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	ac = as | -541165879296
	goto f
g:
	t = 3
	goto h
i:
	v = 25534656
	goto j
k:
	j = i + K
	goto l
m:
	L = j
	goto n
o:
	k = c - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	P = 52
	Q = c - 1970
	R = base.I32_div_s(Q, int32(4))
	S = c - 1602
	T = 400
	U = base.I32_div_s(S, T)
	V = c - 1902
	am = base.I32_div_s(V, int32(-100))
	l = 31
	an = base.I32_rem_s(V, int32(100))
	W = 7
	n = base.I32_rem_s(R+(B+U+am)+(S-U*T)>>(uint(l)%32)+int32(uint32(an)>>(uint(l)%32))+(Q-R<<2)>>(uint(l)%32)-719411, W)
	if n < 0 {
		goto t
	}
	X = n
u:
	switch X - 3 {
	case 0:
		goto v
	case 1:
		goto c
	default:
		o = P
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	goto b
c:
	o = 53
	goto d
v:
	ao = base.I32_rem_s(k, int32(100))
	if ao != 0 {
		goto w
	}
	Y = 15
x:
	if Y&k != 0 {
		o = P
		goto d
	}
	goto c
t:
	X = n + W
	goto u
w:
	Y = 3
	goto x
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto b
r:
	if u == 0 {
		goto a
	}
	goto s
p:
	aa = p + Z
	goto q
}
func Fn10964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, q, r, af, e, f, ag, d, g, s, ah, c, ai, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, aj, G, h, H int32
	var ak, I, J, K, i, j, L, N, O, al, k, P, Q, R, S, T int32
	var U, V, am, l, an, W, n, X, ao, Y, o, Z, p, aa, ab, ap int32
	var aq int32
	var ar, as, ac int64
	ad = m.G0
	b = ad - 48
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 8
	r = *(*int32)(unsafe.Add(a, uint32(ae-q)))
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(l2+r))))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + e | 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	f = *(*int32)(unsafe.Add(a, uint32(r+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f & 255
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(f)>>(uint(q)%32)) & 15
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar == 0 {
		goto e
	}
	ac = -523986010112
f:
	*(*int64)(unsafe.Add(a, uint32(ag-e))) = ac
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	m.G0 = b + 48
	return 1
e:
	d = b + 40
	g = b + 4
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = base.I32_rem_s(c, int32(100))
	if ai != 0 {
		goto g
	}
	t = 15
h:
	u = t & c
	if u != 0 {
		goto i
	}
	v = 25534708
j:
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(ah<<2+v-w)))
	y = c - 1601
	z = 400
	A = base.I32_div_s(y, z)
	B = c * 365
	C = A + B
	D = c - 1969
	E = base.I32_div_s(D, w)
	F = c - 1901
	aj = base.I32_div_s(F, int32(-100))
	G = E + aj
	h = 31
	H = (y - A*z) >> (uint(h) % 32)
	ak = base.I32_rem_s(F, int32(100))
	I = int32(uint32(ak) >> (uint(h) % 32))
	J = (D - E<<2) >> (uint(h) % 32)
	K = 7
	i = base.I32_rem_s(s+(C+(x+G))+H+I+J-719047, K)
	if i < 0 {
		goto k
	}
	j = i
l:
	if j != 0 {
		goto m
	}
	L = 7
n:
	N = s + x - L
	O = N + 10
	al = base.I32_div_s(O, int32(7))
	if uint32(N+16) <= 12 {
		goto o
	}
	if 6 < uint32(O-371) {
		goto a
	}
	Z = 7
	p = base.I32_rem_s(C+G+H+I+J-719046, Z)
	if p < 0 {
		goto p
	}
	aa = p
q:
	switch aa - 3 {
	case 0:
		goto r
	case 1:
		goto a
	default:
	}
s:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d))) = c + ab
b:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	ac = as | -541165879296
	goto f
g:
	t = 3
	goto h
i:
	v = 25534656
	goto j
k:
	j = i + K
	goto l
m:
	L = j
	goto n
o:
	k = c - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	P = 52
	Q = c - 1970
	R = base.I32_div_s(Q, int32(4))
	S = c - 1602
	T = 400
	U = base.I32_div_s(S, T)
	V = c - 1902
	am = base.I32_div_s(V, int32(-100))
	l = 31
	an = base.I32_rem_s(V, int32(100))
	W = 7
	n = base.I32_rem_s(R+(B+U+am)+(S-U*T)>>(uint(l)%32)+int32(uint32(an)>>(uint(l)%32))+(Q-R<<2)>>(uint(l)%32)-719411, W)
	if n < 0 {
		goto t
	}
	X = n
u:
	switch X - 3 {
	case 0:
		goto v
	case 1:
		goto c
	default:
		o = P
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	goto b
c:
	o = 53
	goto d
v:
	ao = base.I32_rem_s(k, int32(100))
	if ao != 0 {
		goto w
	}
	Y = 15
x:
	if Y&k != 0 {
		o = P
		goto d
	}
	goto c
t:
	X = n + W
	goto u
w:
	Y = 3
	goto x
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto b
r:
	if u == 0 {
		goto a
	}
	goto s
p:
	aa = p + Z
	goto q
}
func Fn11001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, p, q, f, r, g, h, i, j, s, k, t, u, l int32
	var v, w, x, n, y, z, A, c int32
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < o {
		c = d
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if e&1 == 0 {
		goto c
	}
	k = e
d:
	if k&2 == 0 {
		goto e
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z<<2+l2)))
	c = A
a:
	m.StepsLeft = b
	return c
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+124))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	f = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < r {
		c = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&20 == 4 {
		goto f
	}
	h = -12
g:
	i = h&g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(i)
	j = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < s {
		c = j
		goto a
	}
	k = i
	goto d
f:
	h = -10
	goto g
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < v {
		c = l
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	x = w | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(x)
	n = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < y {
		c = n
		goto a
	}
	goto b
	goto b
}
func Fn11053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, k, e, g, y, z, A, B, C, D, l, E, c, F, n, o int32
	var G, H, p, h, q, I, r, J, K, L, N, d, s, t, i int32
	var f, u, O, v, w, j int64
	x = m.G0
	k = 16
	e = x - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + k
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(f == -506806140923))
	u = f & -4294967296
	if l5 != u {
		goto e
	}
	v = f
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = l5 | v&4294967295
	i = 1
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return i
d:
	l = e + 4
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	n = F - 16
	w = *(*int64)(unsafe.Add(a, uint32(n)))
	if w&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, n, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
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
b:
	m.G0 = c + 32
	i = 0
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if C&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	D = Fn5044(m, l0, l4, l3, e+4)
	a = m.M
	b = m.StepsLeft
	i = D
	goto c
e:
	if u != -498216206336 {
		goto d
	}
	g = base.I32_wrap_i64(f)
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != l6 {
		goto i
	}
	O = int64(*(*uint32)(unsafe.Add(a, uint32(g+16))))
	v = O
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	q = Fn5683(m, l0, o, c+28)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if s == t {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	o = base.I32_wrap_i64(w)
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto j
	}
	goto h
k:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	j = *(*int64)(unsafe.Add(a, uint32(I-8)))
	if 18446743528248705024 <= uint64(j) {
		goto m
	}
	r = 0
n:
	switch r {
	case 0, 2:
		d = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	d = 8477382
	goto a
r:
	d = 8534366
	goto a
s:
	J = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto a
t:
	d = 8411591
	goto a
v:
	d = 8479425
	goto a
u:
	d = 8493787
	goto a
o:
	d = 8480040
	goto a
p:
	d = 8529440
	goto a
m:
	r = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto n
}
func Fn11066(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, b, e, g, h, o, p, q, i, j, k int32
	var l, n, r int64
	f = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	e = 16
	g = f
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		h = l0 + e
		l = *(*int64)(unsafe.Add(a, uint32(h)))
		if 18446743571198377984 <= uint64(l) {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
			o = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(o)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
			m.StepsLeft = c - 1
			Fn3522(m, d+-40, d+-16, d+-52)
			a = m.M
			c = m.StepsLeft
			p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if p == 0 {
			} else {
				n = *(*int64)(unsafe.Add(a, uint32(b)+24))
				r = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if n == r {
				} else {
					*(*int64)(unsafe.Add(a, uint32(h))) = n
				}
			}
			q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			i = q
		} else {
			i = g
		}
		j = i + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
		k = e + 8
		if k != l2 {
			e = k
			g = j
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn11115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, i, g, e, d int32
	h = m.G0
	c = h - 48
	m.G0 = c
	f = l0 - l1
	i = *(*int32)(unsafe.Add(b, uint32(f)+752))
	g = f + i<<5
	e = int32(*(*uint8)(unsafe.Add(b, uint32(g)+648)))
	if e == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(g+624)+20))
		switch e - 1 {
		case 0:
			*(*int32)(unsafe.Add(b, uint32(c))) = 8482838
			m.StepsLeft = a - 1
			Fn2623(m, l0, d, 243, c)
			b = m.M
			a = m.StepsLeft
		case 1:
			*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8518779
			m.StepsLeft = a - 1
			Fn2623(m, l0, d, 243, c+16)
			b = m.M
			a = m.StepsLeft
		case 2:
			*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8520197
			m.StepsLeft = a - 1
			Fn2623(m, l0, d, 573, c+32)
			b = m.M
			a = m.StepsLeft
		case 3:
			m.StepsLeft = a - 1
			Fn2623(m, l0, d, 209, 0)
			b = m.M
			a = m.StepsLeft
		case 4:
			m.StepsLeft = a - 1
			Fn2623(m, l0, d, 210, 0)
			b = m.M
			a = m.StepsLeft
		default:
		}
	}
	m.G0 = c + 48
	m.StepsLeft = a
	return base.B2i32(e == 0)
}
func Fn11119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, k, l, e, f, g, h, n, o, i, p, q, b, r, s int32
	var t, u int64
	j = l3
	t = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	u = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(k) <= 23 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = (0-f)&7 + f
	h = g + 24
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(uint32(n) < uint32(h))|base.B2i32(uint32(h) < uint32(f)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	if g != 0 {
		b = g
		goto b
	}
a:
	m.StepsLeft = c - 1
	o = Fn2611(m, d, 24)
	a = m.M
	c = m.StepsLeft
	i = o
d:
	if i != 0 {
		b = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(q)
	m.StepsLeft = c
	return 0
b:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	s = r & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = t<<32 | u
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	l = Fn2612(m, d, 24)
	a = m.M
	c = m.StepsLeft
	i = l
	goto d
}
func Fn11130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, g, J, h, K, i, L, k, N, l, x, n, r, y int32
	var z, o, s, O, t, p, u, v, e, j, P, A, Q, B, w, C int32
	var D, E, F, R, S, G, H, I, T, q, U int32
	_ = O
	f = l0 - l5
	d = *(*int32)(unsafe.Add(a, uint32(f)+532))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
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
	j = l0 - l4
	P = *(*int32)(unsafe.Add(a, uint32(j)+616))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + P
	A = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if uint32(e) < uint32(A) {
		goto d
	}
	T = m.G0
	q = T - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	m.StepsLeft = b - 1
	U = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = U
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn10874(m, o, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn10874(m, k, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	Fn10874(m, i, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn10874(m, h, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(g+d<<2)))
	if uint32(J) <= uint32(l1) {
		goto i
	}
	l = 0
j:
	x = c - 2
	if uint32(x) <= uint32(l) {
		goto k
	}
	n = l
	r = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = int32(uint32(r-n)>>(uint(y)%32)) + n
	o = z + y
	if uint32(c) <= uint32(o) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(g+o<<2)))
	O = base.B2i32(uint32(l1) < uint32(s))
	if uint32(l1) < uint32(s) {
		goto m
	}
	t = r
n:
	if uint32(l1) < uint32(s) {
		goto o
	}
	p = o
p:
	if uint32(p) < uint32(t) {
		n = p
		r = t
		goto l
	}
	u = p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = u
	v = u
b:
	e = v
	goto a
i:
	h = d + 1
	if uint32(c) <= uint32(h) {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(g+h<<2)))
	if uint32(l1) < uint32(K) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = h
	i = d + 2
	if uint32(c) <= uint32(i) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g+i<<2)))
	if uint32(l1) < uint32(L) {
		v = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = i
	k = d + 3
	if uint32(c) <= uint32(k) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(g+k<<2)))
	if uint32(l1) < uint32(N) {
		v = i
		goto b
	}
	l = k
	goto j
r:
	e = d
	goto a
k:
	u = l
	goto q
m:
	t = z
	goto n
o:
	p = n
	goto p
d:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+92))
	B = *(*int32)(unsafe.Add(a, uint32(Q+e<<2)))
	m.StepsLeft = b - 1
	w = Fn3281(m, j+24, e, l1, B, l1-B, l0+88)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto s
	}
	if 3221225472 <= uint32(w-1073741823) {
		goto t
	}
	I = 1073741823
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	m.StepsLeft = b
	return
s:
	C = 1073741823
	D = w + 1
	if uint32(C) <= uint32(D) {
		goto v
	}
	E = D
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	m.StepsLeft = b
	return
v:
	E = C
	goto w
t:
	F = 1073741823
	R = *(*int32)(unsafe.Add(a, uint32(j)+28))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	G = S + w
	if uint32(F) <= uint32(G) {
		goto x
	}
	H = G
y:
	I = H
	goto u
x:
	H = F
	goto y
}
func Fn11131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, W, g, X, u, Y, v, Z, aa, c, ab, ac, ad, F, ae, G int32
	var H, I, af, ag, ah, ai, aj, ak, al, w, x, j, h, e, d, k int32
	var am, l, an, n, ao, o, ap, p, J, q, y, K, L, r, z, aq int32
	var A, s, B, C, f, ar, N, as, O, D, P, Q, R, S, T, at int32
	var au, U, V, E, av, t, aw int32
	_ = aq
	i = l0 - l4
	W = m.G0
	g = W - 400
	m.G0 = g
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+760)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(X)
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u != 0 {
		w = u
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(Y)+100))
	if v == 0 {
		w = u
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+296))
	m.StepsLeft = b - 1
	c = Fn6592(m, g+8, v, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6603(m, c)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ac = Fn6597(m, c)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ad = Fn6597(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	F = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	m.StepsLeft = b - 1
	ae = Fn6598(m, c, g+4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ae
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if H < G {
		goto f
	}
	I = H
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25432296
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+388)))
	if 3 <= uint32(af) {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	x = G
i:
	m.G0 = g + 400
	if x != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return x
l:
	av = m.G0
	t = av - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	m.StepsLeft = b - 1
	aw = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = aw
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	x = 1
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25432296
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+388)))
	if 3 <= uint32(ai) {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = al
	goto a
f:
	I = F
	goto g
j:
	j = l0 - l3
	h = j + 88
	e = *(*int32)(unsafe.Add(a, uint32(h)+532))
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(e) < uint32(d) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10874(m, e, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+616))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f + ar
	N = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if uint32(N) <= uint32(f) {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+92))
	O = *(*int32)(unsafe.Add(a, uint32(as+f<<2)))
	m.StepsLeft = b - 1
	D = Fn3281(m, i, f, l2, O, l2-O, l0+88)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto o
	}
	S = 1073741823
	if uint32(D-S) < 3221225472 {
		E = S
		goto d
	}
	T = 1073741823
	at = *(*int32)(unsafe.Add(a, uint32(j)+28))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	U = au + D
	if uint32(T) <= uint32(U) {
		goto p
	}
	V = U
q:
	E = V
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto k
r:
	m.StepsLeft = b - 1
	Fn10874(m, r, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn10874(m, n, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn10874(m, l, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(k+e<<2)))
	if uint32(am) <= uint32(l2) {
		goto v
	}
	p = 0
w:
	J = d - 2
	if uint32(J) <= uint32(p) {
		goto x
	}
	q = p
	y = J
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = int32(uint32(y-q)>>(uint(K)%32)) + q
	r = L + K
	if uint32(d) <= uint32(r) {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(k+r<<2)))
	aq = base.B2i32(uint32(l2) < uint32(z))
	if uint32(l2) < uint32(z) {
		goto z
	}
	A = y
A:
	if uint32(l2) < uint32(z) {
		goto B
	}
	s = r
C:
	if uint32(s) < uint32(A) {
		q = s
		y = A
		goto y
	}
	B = s
D:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = B
	C = B
e:
	f = C
	goto c
v:
	l = e + 1
	if uint32(d) <= uint32(l) {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	if uint32(l2) < uint32(an) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = l
	n = e + 2
	if uint32(d) <= uint32(n) {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	if uint32(l2) < uint32(ao) {
		C = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = n
	o = e + 3
	if uint32(d) <= uint32(o) {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+o<<2)))
	if uint32(l2) < uint32(ap) {
		C = n
		goto e
	}
	p = o
	goto w
E:
	f = e
	goto c
x:
	B = p
	goto D
z:
	A = L
	goto A
B:
	s = q
	goto C
o:
	P = 1073741823
	Q = D + 1
	if uint32(P) <= uint32(Q) {
		goto F
	}
	R = Q
G:
	E = R
	goto d
F:
	R = P
	goto G
p:
	V = T
	goto q
}
func Fn11132(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, p, q, r, s, l, t, g, h, i, u, d, v, w, x, n int32
	var y, e, j, z, A, B, o, C, D, k, E, F, f, G int32
	b = l0 - l1
	p = *(*int32)(unsafe.Add(a, uint32(b)+768))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = q + (r - s)
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = l
	t = *(*int32)(unsafe.Add(a, uint32(b)+760))
	g = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = g
	if g == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+616))
	e = g - y
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e == j-1 {
		goto b
	}
c:
	m.StepsLeft = c
	return 1
a:
	h = b + 24
	i = 0
	u = m.G0
	d = u - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+760)))
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = c - 1
	Fn6544(m, x, d+4, i, 313, d)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n != 0 {
		goto d
	}
e:
	m.G0 = d + 32
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn1062(m, n)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	F = m.G0
	f = F - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	m.StepsLeft = c - 1
	G = Fn10873(m, 8584077, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = G
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == j {
		goto g
	}
	o = j
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(C+o<<2))) = -1
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	k = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	if uint32(k) <= uint32(e) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(E+e<<2))) = l
	goto c
g:
	m.StepsLeft = c - 1
	A = Fn11093(m, b+88, 256)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+96))
		o = B
		goto h
	}
	m.StepsLeft = c
	return 0
}
func Fn11134(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, q, r, l, g, s, t, u, n, h, i, v, d, w, x, y int32
	var o, z, e, j, A, B, C, p, D, E, k, F, G, f, H int32
	b = l0 - l1
	q = *(*int32)(unsafe.Add(a, uint32(b)+768))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)+760))
	l = 1
	g = r + l
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = s + int32(uint32(t-u)>>(uint(l)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = n
	if g == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+616))
	e = g - z
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e == j-1 {
		goto b
	}
c:
	m.StepsLeft = c
	return 1
a:
	h = b + 24
	i = 0
	v = m.G0
	d = v - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+760)))
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = c - 1
	Fn6544(m, y, d+4, i, 313, d)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o != 0 {
		goto d
	}
e:
	m.G0 = d + 32
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	G = m.G0
	f = G - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	m.StepsLeft = c - 1
	H = Fn10873(m, 8584077, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = H
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == j {
		goto g
	}
	p = j
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(D+p<<2))) = -1
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	k = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	if uint32(k) <= uint32(e) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(F+e<<2))) = n
	goto c
g:
	m.StepsLeft = c - 1
	B = Fn11093(m, b+88, 256)
	a = m.M
	c = m.StepsLeft
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+96))
		p = C
		goto h
	}
	m.StepsLeft = c
	return 0
}
func Fn11160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, l, n, o, p, q, e, b, d, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	b = Fn1061(m, 96)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		m.StepsLeft = c - 1
		Fn193(m, 4, 96)
		a = m.M
		c = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = 17179869184
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		if e != 0 {
			f = q
		} else {
			f = d
		}
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
		if p != 0 {
			g = l0 + 60
		} else {
			g = o
		}
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
		if e != 0 {
			h = e
		} else {
			h = l2
		}
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
		if l != 0 {
			i = l0 + 8
		} else {
			i = k
		}
		if n != 0 {
			j = i
		} else {
			j = 0
		}
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
		m.StepsLeft = c
		return b
	}
}
func Fn11169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, e, k, l, n, f, o, p, g, q, r, c, s, t int32
	var u, h, v, w, x, y int32
	i = l4
	j = l5
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == k {
		goto a
	}
	f = e
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(j)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	c = g
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == c {
		goto d
	}
	h = c
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(h+v))) = uint8(i)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = r
	goto c
a:
	m.StepsLeft = b - 1
	l = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = n
	goto b
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	goto f
d:
	m.StepsLeft = b - 1
	t = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = u
	goto e
}
func Fn11170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, l, f, n, o, g, p, q, c, r, s, t int32
	var h, u, v, w, x, y int32
	i = l4
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == j {
		goto a
	}
	f = e
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(i)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	c = g
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == c {
		goto d
	}
	h = c
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = q
	goto c
a:
	m.StepsLeft = b - 1
	k = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = l
	goto b
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	goto f
d:
	m.StepsLeft = b - 1
	s = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t
	goto e
}
func Fn11174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, l, f, n, o, g, p, q, c, r, s, t int32
	var h, u, v, w, x, y int32
	i = l2
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == j {
		goto a
	}
	f = e
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(i)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	c = g
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == c {
		goto d
	}
	h = c
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l1
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = q
	goto c
a:
	m.StepsLeft = b - 1
	k = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = l
	goto b
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	goto f
d:
	m.StepsLeft = b - 1
	s = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t
	goto e
}
func Fn11176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, l, f, n, o, g, p, q, c, r, s, t int32
	var h, u, v, w, x, y int32
	i = l5
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == j {
		goto a
	}
	f = e
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(i)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	c = g
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == c {
		goto d
	}
	h = c
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l3), 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = q
	goto c
a:
	m.StepsLeft = b - 1
	k = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = l
	goto b
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	goto f
d:
	m.StepsLeft = b - 1
	s = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t
	goto e
}
func Fn11177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, f, n, o, p, g, q, r, h, s, t, c, u, v int32
	var w, i, x, y, z, A, j, d int32
	k = l2
	l = l3
	e = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == n {
		goto a
	}
	g = f
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(l)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	c = h
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == c {
		goto d
	}
	i = c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(k)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A + j
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d + j
	m.StepsLeft = b - 1
	Fn4706(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
g:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = t
	goto c
a:
	m.StepsLeft = b - 1
	o = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = p
	goto b
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(z)
	goto f
d:
	m.StepsLeft = b - 1
	v = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = w
	goto e
}
func Fn11178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, e, k, l, n, f, o, p, g, q, r, c, s, t int32
	var u, h, v, w, x, y int32
	i = l2
	j = l3
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == k {
		goto a
	}
	f = e
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(j)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	c = g
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == c {
		goto d
	}
	h = c
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(h+v))) = uint8(i)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = r
	goto c
a:
	m.StepsLeft = b - 1
	l = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = n
	goto b
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	goto f
d:
	m.StepsLeft = b - 1
	t = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = u
	goto e
}
func Fn11179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, f, n, o, p, g, q, r, h, s, t, c, u, v, w int32
	var i, x, j, y, z, A, k, d int32
	l = l1
	e = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == n {
		goto a
	}
	g = f
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(l)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	c = h
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == c {
		goto d
	}
	i = c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(j)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + j
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A + k
	m.StepsLeft = b - 1
	Fn4707(m, l0, 0, 0)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d + k
	m.StepsLeft = b - 1
	Fn4706(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
g:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = t
	goto c
a:
	m.StepsLeft = b - 1
	o = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = p
	goto b
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(z)
	goto f
d:
	m.StepsLeft = b - 1
	v = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = w
	goto e
}
func Fn11180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, e, k, l, n, f, o, p, g, q, r, c, s, t int32
	var u, h, v, w, x, y int32
	i = l3
	j = l4
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == k {
		goto a
	}
	f = e
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(j)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	c = g
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == c {
		goto d
	}
	h = c
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(h+v))) = uint8(i)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = r
	goto c
a:
	m.StepsLeft = b - 1
	l = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = n
	goto b
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	goto f
d:
	m.StepsLeft = b - 1
	t = Fn11088(m, d, 1, 64)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = u
	goto e
}
func Fn11184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, l, e, f, y, z, g, n, A, B, C, o, D, c, E, p int32
	var q, F, G, r, h, s, H, t, I, J, K, L, d, u, v, i int32
	var j, N, w, k int64
	x = m.G0
	l = 16
	e = x - l
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + l
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	n = 0
	if base.B2i32(base.B2i32(g == 25454080)|base.B2i32(g == 25454032) == n)&base.B2i32(g != 25454056) == n {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if B&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn5044(m, l0, 2963, l3, e+4)
	a = m.M
	b = m.StepsLeft
	i = C
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return i
c:
	o = e + 4
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	p = E - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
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
b:
	m.G0 = c + 32
	i = 0
	goto d
e:
	N = *(*int64)(unsafe.Add(a, uint32(f+40)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(uint64(N)>>(uint(l4)%64))&1 | -515396075520
	i = 1
	goto d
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
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto h
	}
	goto g
i:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(H-8)))
	if 18446743528248705024 <= uint64(k) {
		goto k
	}
	t = 0
l:
	switch t {
	case 0, 2:
		d = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto j
o:
	d = 8477382
	goto a
p:
	d = 8534366
	goto a
q:
	I = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = L
	goto a
r:
	d = 8411591
	goto a
t:
	d = 8479425
	goto a
s:
	d = 8493787
	goto a
m:
	d = 8480040
	goto a
n:
	d = 8529440
	goto a
k:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto l
}
func Fn11199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k int32
	var l, n int64
	d = m.G0
	b = d - 32
	m.G0 = b
	if l1 != 0 {
		l = *(*int64)(unsafe.Add(a, uint32(l2)+16))
		*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(l)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		if l1 == 1 {
			*(*int32)(unsafe.Add(a, _consts[12])) = 8607433
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			n = *(*int64)(unsafe.Add(a, uint32(l2)+24))
			*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(n)
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 24
			f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
			m.StepsLeft = c - 1
			g = Fn2322(m, l0, b+28, b+16, l3, l2)
			a = m.M
			c = m.StepsLeft
			h = *(*int32)(unsafe.Add(a, uint32(b)+8))
			i = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(h))) = i
			j = *(*int32)(unsafe.Add(a, uint32(b)+20))
			k = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(j))) = k
			m.G0 = b + 32
			m.StepsLeft = c
			return g
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[12])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
