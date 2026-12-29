//go:build !arm64 && !amd64

package p109

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p108"
	"sync/atomic"
	"unsafe"
)

func Fn60(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, p, z, aa, ab, ac, ad, A, B, C int64
	var ae, c, D, E, F, G, i, af, l, ag, ah, q, r, ai, aj, H int32
	var j, ak, d, al, am, an, ao, ap, aq, k, I, J, ar, as, K, n int32
	var at, h, au, L, o, av, N, s, O, t, P, u, Q, aw, R, S int32
	var T, U, e, ax, f, ay, az, aA, aB, aC, aD, aE, V, aF, v, aG int32
	var w, aH, W, g, x, X, Y, Z int32
	_, _, _, _ = ac, ak, av, aF
	y = 0
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	D = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	E = l0
	F = D
	p = y
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(E) {
		goto b
	}
	G = 16
	i = c + G
	af = m.G0
	l = af - G
	m.G0 = l
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(ah) <= uint32(ag) {
		r = 0
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn33(m, i, l+8)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		r = q
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aa = int64(uint64(z) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(i)+8)) = uint32(aa)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = base.I32_wrap_i64(z) & 7
	r = q
c:
	m.G0 = l + 16
	if r == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ai == 1 {
		goto g
	}
	d = c + 16
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch al {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	case 5:
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aq
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	I = k
l:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(J) < uint32(I) {
		goto m
	}
n:
	A = p
o:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = as
	F = ar
	p = A
	goto f
p:
	K = base.I32_wrap_i64(p)
	if K == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	if n == 0 {
		goto d
	}
	at = m.G0
	h = at - 48
	m.G0 = h
	au = *(*int32)(unsafe.Add(a, uint32(n)+112))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+3668)) = uint8(L)
	o = *(*int32)(unsafe.Add(a, uint32(n)+112))
	av = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+4020)), base.Ui32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+944))
	if N == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+940))
	O = N << 2
	t = O - 4
	P = 28
	if t&P != P {
		goto q
	}
	U = s
r:
	if uint32(t) < 28 {
		goto e
	}
	e = U
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+2316)) = uint8(f)
	ay = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+2316)) = uint8(f)
	az = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(az)+2316)) = uint8(f)
	aA = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+2316)) = uint8(f)
	aB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(aB)+2316)) = uint8(f)
	aC = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(aC)+2316)) = uint8(f)
	aD = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(aD)+2316)) = uint8(f)
	aE = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(aE)+2316)) = uint8(f)
	V = e + 32
	if V != s+O {
		e = V
		goto s
	}
e:
	aF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+4020)), base.Ui32(int32(1))))
	v = *(*int32)(unsafe.Add(a, uint32(n)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4092))
	if aG == 0 {
		goto t
	}
u:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = w
	aH = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(h))) = 9223372036854775807
	m.StepsLeft = b - 1
	Fn3488(m, v+832, 1, h, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 48
d:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	g = c + 4
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if X == W {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	B = base.I64_extend_i32_u(X) | base.I64_extend_i32_u(x)<<32
w:
	C = B
x:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z != 0 {
		goto y
	}
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return C
b:
	goto p
g:
	aj = m.G0
	H = 16
	j = aj - H
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = b - 1
	ak = Fn33(m, i, j+8)
	a = m.M
	b = m.StepsLeft
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	m.G0 = j + H
	A = ab
	goto o
k:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	k = ap + 4
	goto a
j:
	m.StepsLeft = b - 1
	ad = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	k = ao + base.I32_wrap_i64(ad)
	goto a
i:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	k = an + 8
	goto a
h:
	m.StepsLeft = b - 1
	ac = Fn28(m, d)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	I = am
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	goto n
q:
	u = s
	Q = 0 - (int32(uint32(t)>>2)+1)&7
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(aw)+2316)) = uint8(R)
	S = u + 4
	T = Q + R
	if T != 0 {
		u = S
		Q = T
		goto A
	}
	U = S
	goto r
t:
	*(*int64)(unsafe.Add(a, uint32(v)+4076)) = 4294967296
	goto u
v:
	if x == 0 {
		B = 0
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	C = 0
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto z
}
func Fn272(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, f, g, h, d, n, o, p, e, q, r, s, t, u, v int32
	var w, x, y, z, A, i, B, j, k, C, D int32
	var E, F, G, H, I, J, K, L, N int64
	l = m.G0
	b = l - 144
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	m.StepsLeft = c - 1
	Fn275(m, b+16, 21664052, 717, b+52, f)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n == 1 {
		goto e
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(p)
	E = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	m.StepsLeft = c - 1
	Fn276(m, b+52, 22688724, b+112)
	a = m.M
	c = m.StepsLeft
	e = b + 85
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	m.StepsLeft = c - 1
	Fn275(m, b+8, 21664052, 717, b+112, f)
	a = m.M
	c = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 1 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if u != 117 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if v != 110 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+86)))
	if w != 100 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if x != 128 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	if y != 128 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	if z != 128 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	if A == 128 {
		goto b
	}
a:
	m.StepsLeft = c - 1
	Fn277(m, b+52)
	a = m.M
	c = m.StepsLeft
	goto f
c:
	m.G0 = b + 144
	m.StepsLeft = c
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+33)) = N
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(C)
	D = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_extend_i32_u(j<<2+21664772) << 32
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = o
	k = 128
	goto d
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = -1707154016990043020
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(B)
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	j = r
	k = t
	goto d
	goto b
}
func Fn491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, g, d, W, X, Y, Z, j, aa, ab, o, ac, y, z, h, i int32
	var ad, A, p, B, C, D, E, ae, F, q, G, H, r, af, ag, I int32
	var e, J, ah, f, ai, s, k, K, aj, t, u, L, N, O, P, ak int32
	var Q, v, al, w, l, R, x, am, an, S, ao, ap, T, U, V, n int32
	switch l1 - 65 {
	case 0, 4, 8, 14, 20, 32, 36, 40, 46, 52:
		goto d
	default:
		c = l1
		g = l2
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c) <= 65535 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(c) < uint32(ab) {
		goto g
	}
	e = j - 2
a:
	if uint32(e) < uint32(j) {
		goto h
	}
	J = d + 44
i:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	f = ah
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(uint32(f)>>4) & 4095
	k = f & 15
	if uint32(s+k) <= uint32(ai) {
		goto k
	}
	if 0 <= base.I32_extend16_s(f) {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = s & 2047
	if uint32(Q+k) <= uint32(ak) {
		goto m
	}
	if uint32(f&65535) <= 54950 {
		goto n
	}
	V = l2 - 4449
	if 21 <= uint32(V) {
		n = 1114112
		goto b
	}
	m.StepsLeft = b
	return V*28 + (f+10585)&65535 + 44032
d:
	c = l2
	g = l1
	goto e
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X+int32(uint32(c)>>5)&134217726))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(W+(Y+c&63)<<1))))
	f = Z
	goto j
c:
	e = I + c&15
	goto a
g:
	o = j - 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if ac != 0 {
		goto o
	}
	y = 1020
p:
	z = int32(uint32(c)>>14) + y
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(h) <= uint32(z) {
		e = o
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(i+z<<1))))
	A = ad + int32(uint32(c)>>9)&31
	if uint32(h) <= uint32(A) {
		e = o
		goto a
	}
	p = int32(uint32(c) >> 4)
	B = p & 31
	C = int32(*(*int16)(unsafe.Add(a, uint32(i+A<<1))))
	D = C & 65535
	if 0 <= C {
		goto q
	}
	F = j - 1
	q = D&32767 + (p&24 | int32(uint32(B)>>3))
	if uint32(h) <= uint32(q) {
		e = F
		goto a
	}
	G = p & 7
	H = G + q + 1
	if uint32(h) <= uint32(H) {
		e = F
		goto a
	}
	r = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(i+H<<(uint(r)%32)))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(i+q<<(uint(r)%32)))))
	I = af | ag<<(uint(G<<(uint(r)%32)+2)%32)&196608
	goto c
o:
	y = 64
	goto p
q:
	E = D + B
	if uint32(h) <= uint32(E) {
		e = o
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(i+E<<1))))
	I = ae
	goto c
h:
	J = aa + e<<1
	goto i
k:
	K = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = aj + s<<(uint(K)%32)
	u = k << (uint(K) % 32)
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto s
	}
	L = 4
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if g != N&65535 {
		t = t + L
		u = u - L
		goto r
	}
	O = int32(uint32(N) >> 16)
	if uint32(O^-1058816) < 4293855232 {
		goto t
	}
	P = O
u:
	m.StepsLeft = b
	return P
s:
	m.StepsLeft = b
	return 1114112
t:
	P = 65533
	goto u
l:
	m.StepsLeft = b
	return 1114112
b:
	m.StepsLeft = b
	return n
m:
	v = 6
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = k * v
	l = al + Q*v - v
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto w
	}
	R = 1114112
	x = l + 6
	am = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	S = am | an<<16
	if S == R {
		n = R
		goto b
	}
	if S != g {
		w = w - 6
		l = x
		goto v
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(x)+3)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l+11))))
	m.StepsLeft = b
	return ao | ap<<16
w:
	m.StepsLeft = b
	return 1114112
n:
	if 27 <= uint32(g-4520) {
		n = 1114112
		goto b
	}
	T = c + g - 4519
	if 55296 <= uint32(T) {
		goto x
	}
	U = T
y:
	n = U
	goto b
x:
	U = 1114112
	goto y
}
func Fn545(m *base.Module, l0 int32, l1 int32) int32 {
	var ax uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, e, az, N, aA, O, u, aB, c, f, d, v, aC, w, k, aD int32
	var aE, aF, P, Q, R, x, S, T, U, y, V, z, W, A, X, Y int32
	var g, i, l, Z, aa, ab, B, ac, ad, C, n, ae, D, o, p, E int32
	var af, ag, ah, ai, aG, F, aH, aI, q, aJ, aK, aj, r, ak, aL, h int32
	var G, al, am, aM, an, H, I, aN, aO, aP, aQ, aR, aS, j, ao, ap int32
	var aq, s, J, ar, as, at, aT, au, aU, aV, av, K, aw, L int32
	var aW, t int64
	_ = aK
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	O = 512
	m.StepsLeft = b - 1
	u = Fn1061(m, O)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn193(m, 1, 512)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if base.B2i32(s != -2147483648)|base.B2i32(t&255 != 3) == 0 {
		goto n
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(az)+12))
	m.StepsLeft = b - 1
	aU = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, N, 25335616, 17)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto p
	}
d:
	av = 1
	if 0 < s {
		aw = av
		goto e
	}
	L = av
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return L
g:
	aW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	s = aq
	t = aW
	goto c
q:
	if j == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ao = Fn1064(m, c, j)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		ap = ao
		goto h
	}
	m.StepsLeft = b - 1
	Fn193(m, 1, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 512
	aB = m.G1
	c = u
	f = O
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1029(m, 25948552)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aE = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	if uint32(aE+1) <= uint32(f) {
		goto u
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(aG+40))) = 68
v:
	F = 0
i:
	aH = 25948552
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 <= aI {
		goto j
	}
w:
	ax++
	if ax&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[1])), base.Ui32(q), base.Ui32(q+2147483647)))
	if q != aJ {
		goto w
	}
	if q == -2147483647 {
		goto j
	}
	aK = base.AtomicNotify(m, aH, int32(0), int32(1))
j:
	if F != 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aB+40)))
	if aj == 68 {
		goto y
	}
	if f != 0 {
		goto z
	}
A:
	s = -2147483648
	t = base.I64_extend_i32_u(aj) << 32
	goto c
x:
	m.StepsLeft = b - 1
	j = Fn1018(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	if uint32(j) < uint32(f) {
		goto q
	}
	aq = f
	goto g
t:
	v = 0
	m.StepsLeft = b - 1
	aC = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	w = aC + 1
	m.StepsLeft = b - 1
	k = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(k == v)|base.B2i32(w == v) == v {
		goto B
	}
C:
	if k != 0 {
		F = k
		goto i
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD+40))) = 48
	goto v
B:
	base.MemoryCopy(m, k, d, w)
	goto C
u:
	if (d^c)&3 != 0 {
		goto D
	}
	if d&3 == 0 {
		g = d
		i = c
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(P)
	if P == 0 {
		goto a
	}
	Q = 1
	R = c + Q
	x = d + Q
	if x&3 == 0 {
		goto E
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
	if S == 0 {
		goto a
	}
	T = 2
	U = c + T
	y = d + T
	if y&3 == 0 {
		goto F
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
	if V == 0 {
		goto a
	}
	z = 3
	W = c + z
	A = d + z
	if A&z == 0 {
		goto G
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(X)
	if X == 0 {
		goto a
	}
	Y = 4
	g = d + Y
	i = c + Y
b:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = -2139062144
	if (16843008-l|l)&Z != Z {
		D = g
		o = l
		p = i
		goto k
	}
	aa = g
	ab = l
	B = i
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab
	ac = 4
	ad = B + ac
	C = aa + ac
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = -2139062144
	if (16843008-n|n)&ae == ae {
		aa = C
		ab = n
		B = ad
		goto H
	}
	D = C
	o = n
	p = ad
k:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
	if o&255 == 0 {
		goto a
	}
	E = D + 1
	af = p
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	ah = af + ag
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai != 0 {
		E = E + ag
		af = ah
		goto I
	}
a:
	F = c
	goto i
D:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	D = d
	o = aF
	p = c
	goto k
E:
	g = x
	i = R
	goto b
F:
	g = y
	i = U
	goto b
G:
	g = A
	i = W
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	r = e + 4
	ak = 1
	aL = m.G0
	h = aL - 16
	m.G0 = h
	G = f + ak
	if uint32(G) < uint32(ak) {
		goto J
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	an = am << 1
	if uint32(an) < uint32(G) {
		goto K
	}
	H = an
L:
	if uint32(H) <= 8 {
		goto M
	}
	I = H
N:
	m.StepsLeft = b - 1
	Fn196(m, h+4, am, aM, I)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aN == 1 {
		goto O
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aQ
	m.G0 = h + 16
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aR
	f = aS
	goto s
J:
	al = 0
	m.StepsLeft = b - 1
	Fn191(m, al, al)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	H = G
	goto L
M:
	I = 8
	goto N
O:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn191(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto A
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	aq = j
	goto g
r:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	ap = 1
	goto h
n:
	J = base.I32_wrap_i64(int64(uint64(t) >> 32))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	as = *(*int32)(unsafe.Add(a, uint32(J+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		goto P
	}
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if aT != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto o
P:
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, ar)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto S
e:
	m.StepsLeft = b - 1
	Fn1062(m, base.I32_wrap_i64(t))
	a = m.M
	b = m.StepsLeft
	L = aw
	goto f
l:
	K = 0
	if s <= K {
		L = K
		goto f
	}
	aw = K
	goto e
p:
	if aA&1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aV = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, N, 25335633, 88)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto l
	}
	goto d
	goto d
}
func Fn624(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	_ = f
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	m.StepsLeft = a - 1
	f = Fn1052(m, e, l0, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10871(m, 8630079)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ai, k, C, aj, ak, D, E, t, al, am, F, G, an, u, ao, H int32
	var I, J, ap, K, l, aq, L, n, ar, N, O, o, as, c, d, h int32
	var P, at, p, v, au, Q, R, S, T, w, U, x, e, f, q, V int32
	var av, W, X, y, Y, r, g, s, z, Z, A, aa, aw, ab, i, ax int32
	var ac, ay, ad, az, ae, af, B, aA, ag, ah, aB, j int32
	if l0 == l5 {
		goto g
	}
	if l0 != l6 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	F = int32(*(*int8)(unsafe.Add(a, uint32(l7)+11)))
	if F < 0 {
		goto h
	}
	G = F
i:
	if G == 0 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if an != 1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 159 < u-l8 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l10)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	*(*int32)(unsafe.Add(a, uint32(l9))) = u + 4
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l10))) = H
	m.StepsLeft = b
	return H
a:
	m.StepsLeft = b
	return j
g:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ai != 1 {
		goto l
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k)
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = C + 1
	aj = 46
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	D = int32(*(*int8)(unsafe.Add(a, uint32(l7)+11)))
	if D < k {
		goto m
	}
	E = D
n:
	if E == 0 {
		j = k
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 159 < t-l8 {
		j = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = t + 4
	al = *(*int32)(unsafe.Add(a, uint32(l10)))
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return -1
m:
	E = ak
	goto n
e:
	I = 28
	J = 0
	if base.B2i32(l11&3 == J)|0 == J {
		goto o
	}
	c = l11
	d = I
	h = 1
c:
	if h == 0 {
		goto f
	}
	P = l0 & 255
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(P == at)|base.B2i32(uint32(d) < 4) == 0 {
		goto p
	}
	U = c
	x = d
q:
	if x == 0 {
		goto f
	}
	e = U
	f = x
b:
	q = e
	V = f
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if l0&255 == av {
		goto s
	}
	W = 1
	X = V - W
	if X != 0 {
		q = q + W
		V = X
		goto r
	}
f:
	y = 0
t:
	if y != 0 {
		goto u
	}
	Y = l11 + 28
v:
	r = Y - l11
	if 27 < r {
		goto w
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[3]))))
	switch r&-2 - 22 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
	if uint32(g-97) < 26 {
		goto z
	}
	i = g
A:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if i != ax {
		goto d
	}
	if uint32(i-65) < 26 {
		goto B
	}
	ac = i
C:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ac)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ay != 1 {
		goto d
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ad)
	az = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l7)+11)))
	if ae < ad {
		goto D
	}
	af = ae
E:
	if af == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 159 < B-l8 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = B + 4
	aA = *(*int32)(unsafe.Add(a, uint32(l10)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
d:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag + 1
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(g)
	ah = 0
	if 21 < r {
		j = ah
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l10)))
	*(*int32)(unsafe.Add(a, uint32(l10))) = aB + 1
	j = ah
	goto a
h:
	G = am
	goto i
j:
	m.StepsLeft = b
	return -1
k:
	m.StepsLeft = b
	return 0
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l11))))
	if ap == l0&255 {
		goto F
	}
	K = 27
	l = l11 + 1
	if base.B2i32(l&3 == 0)|0 != 0 {
		c = l
		d = K
		h = 1
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aq == l0&255 {
		e = l
		f = K
		goto b
	}
	L = 26
	n = l11 + 2
	if base.B2i32(n&3 == 0)|0 != 0 {
		c = n
		d = L
		h = 1
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ar == l0&255 {
		e = n
		f = L
		goto b
	}
	N = 3
	O = 25
	o = l11 + N
	if base.B2i32(o&N == 0)|0 != 0 {
		c = o
		d = O
		h = 1
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if as == l0&255 {
		e = o
		f = O
		goto b
	}
	c = l11 + 4
	d = 24
	h = 1
	goto c
F:
	e = l11
	f = I
	goto b
p:
	p = c
	v = d
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = au ^ P*16843009
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		e = p
		f = v
		goto b
	}
	S = 4
	T = p + S
	w = v - S
	if 3 < uint32(w) {
		p = T
		v = w
		goto G
	}
	U = T
	x = w
	goto q
s:
	y = q
	goto t
u:
	Y = y
	goto v
w:
	m.StepsLeft = b
	return -1
x:
	aw = 80
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aw)
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab + 1
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(g)
	m.StepsLeft = b
	return 0
y:
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l3 != s {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s + 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(g)
	m.StepsLeft = b
	return 0
H:
	z = int32(*(*int8)(unsafe.Add(a, uint32(s-1))))
	if uint32(z-97) < 26 {
		goto J
	}
	Z = z
K:
	A = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if uint32(A-97) < 26 {
		goto L
	}
	aa = A
M:
	if Z != aa {
		j = -1
		goto a
	}
	goto I
J:
	Z = z & 95
	goto K
L:
	aa = A & 95
	goto M
z:
	i = g & 95
	goto A
B:
	ac = i | 32
	goto C
D:
	af = az
	goto E
}
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, e, E, q, F, r, G, s, H, n, f, i, t, u int32
	var I, J, v, g, w, x, j, o, y, z, A, k, K, B, C, L int32
	var l, p, N, D, O, P, Q int32
	_, _, _ = E, F, N
	c = m.G0
	d = c + -64
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = h & 74
	E = base.B2i32(e == 8)
	if e == 8 {
		goto f
	}
	q = 10
g:
	F = base.B2i32(e == 64)
	if l4 < 0 {
		goto h
	}
	s = c + -13
	if base.B2i32(h&2048 == 0)|base.B2i32(e == 8) != 0 {
		n = s
		goto e
	}
	if e == 64 {
		f = s
		i = l4
		goto a
	}
	H = 43
	*(*uint8)(unsafe.Add(a, uint32(d)+51)) = uint8(H)
	n = c + -12
e:
	f = n
	i = l4
a:
	if e == 64 {
		goto i
	}
	t = q
j:
	u = 0
	if base.B2i32(l4 == u)|base.B2i32(h&512 == u) != 0 {
		g = f
		goto b
	}
	if e == 64 {
		goto k
	}
	if e != 8 {
		g = f
		goto b
	}
	J = 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(J)
	if h&16384 != 0 {
		goto l
	}
	v = 120
m:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(v)
	g = f + 2
b:
	m.StepsLeft = b - 1
	Fn732(m, c+-24, g, d - -64, i, t)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(d)+40))
	x = 16392
	if base.B2i32(g == w)|base.B2i32(h&x != x) == 0 {
		goto n
	}
	k = w
o:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = K&176 - 16
	if B != 0 {
		goto p
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	switch C - 43 {
	case 0, 2:
		goto q
	default:
	}
	if base.B2i32(C != 48)|base.B2i32(k-(c+-13) < 2) != 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if L|32 != 120 {
		goto c
	}
	l = c + -11
d:
	p = c + -60
	m.StepsLeft = b - 1
	N = Fn805(m, p, l2+28)
	a = m.M
	b = m.StepsLeft
	D = c + -48
	m.StepsLeft = b - 1
	Fn733(m, c+-13, l, k, D, c+-52, c+-56, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, p)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Q = Fn734(m, l1, D, O, P, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.G0 = d - -64
	m.StepsLeft = b
	return Q
f:
	q = 16
	goto g
h:
	r = c + -13
	if e == 8 {
		n = r
		goto e
	}
	if e == 64 {
		f = r
		i = l4
		goto a
	}
	G = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+51)) = uint8(G)
	f = c + -12
	i = 0 - l4
	goto a
i:
	t = 8
	goto j
k:
	I = 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(I)
	g = f + 1
	goto b
l:
	v = 88
	goto m
n:
	j = g
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((o-97)&255) < 6 {
		goto s
	}
	y = o
t:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(y)
	z = j + 1
	A = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if z != A {
		j = z
		goto r
	}
	k = A
	goto o
s:
	y = o - 32
	goto t
c:
	l = c + -13
	goto d
p:
	if B != 16 {
		goto c
	}
	l = k
	goto d
q:
	l = c + -12
	goto d
}
func Fn958(m *base.Module, l0 float32) float32 {
	var h, c, n, i, b, o int32
	var p, f, g, q, a, j, r, e, s, t, u, d, v, w, k, x float32
	var y, z, A, l float32
	h = base.I32_reinterpret_f32(l0)
	c = h & 2147483647
	if 1100331076 <= uint32(c) {
		goto d
	}
	if uint32(c) < 1051816473 {
		goto e
	}
	if 1065686417 < uint32(c) {
		goto a
	}
	if 0 <= h {
		goto f
	}
	i = -1
	f = float32(-9.058001e-06)
	g = base.F32_add(l0, float32(0.6931381))
b:
	q = base.F32_sub(g, f)
	a = q
	b = i
	j = base.F32_sub(base.F32_sub(g, q), f)
g:
	r = base.F32_mul(a, float32(0.5))
	e = base.F32_mul(a, r)
	s = base.F32_add(base.F32_mul(e, base.F32_add(base.F32_mul(e, float32(0.001580717)), float32(-0.033333212))), float32(1))
	t = base.F32_sub(float32(3), base.F32_mul(s, r))
	u = base.F32_mul(e, base.F32_div(base.F32_sub(s, t), base.F32_sub(float32(6), base.F32_mul(a, t))))
	if b == 0 {
		goto h
	}
	d = base.F32_sub(base.F32_sub(base.F32_mul(a, base.F32_sub(u, j)), j), e)
	switch b + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	o = b << 23
	w = base.F32_reinterpret_i32(o + 1065353216)
	if 57 <= uint32(b) {
		goto k
	}
	y = float32(1)
	z = base.F32_reinterpret_i32(1065353216 - o)
	if uint32(b) <= 22 {
		goto l
	}
	A = base.F32_add(base.F32_sub(a, base.F32_add(d, z)), y)
m:
	l = base.F32_mul(A, w)
c:
	return l
e:
	if uint32(c) < 855638016 {
		l = l0
		goto c
	}
	a = l0
	b = 0
	j = float32(0)
	goto g
a:
	n = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(l0, float32(1.442695)), base.F32_copysign(float32(0.5), l0)))
	p = base.F32_convert_i32_s(n)
	i = n
	f = base.F32_mul(p, float32(9.058001e-06))
	g = base.F32_add(l0, base.F32_mul(p, float32(-0.6931381)))
	goto b
d:
	if 2139095040 < uint32(c) {
		l = l0
		goto c
	}
	if h < 0 {
		goto n
	}
	if uint32(c) < 1118925336 {
		goto a
	}
	return base.F32_mul(l0, float32(1.7014118e+38))
n:
	return float32(-1)
f:
	i = 1
	f = float32(9.058001e-06)
	g = base.F32_add(l0, float32(-0.6931381))
	goto b
h:
	return base.F32_sub(a, base.F32_sub(base.F32_mul(a, u), e))
j:
	if base.F32_lt(a, float32(-0.25)) != 0 {
		goto o
	}
	v = base.F32_sub(a, d)
	return base.F32_add(base.F32_add(v, v), float32(1))
i:
	return base.F32_add(base.F32_mul(base.F32_sub(a, d), float32(0.5)), float32(-0.5))
o:
	return base.F32_mul(base.F32_sub(d, base.F32_add(a, float32(0.5))), float32(-2))
k:
	k = base.F32_add(base.F32_sub(a, d), float32(1))
	if b == 128 {
		goto p
	}
	x = base.F32_mul(k, w)
q:
	return base.F32_add(x, float32(-1))
p:
	x = base.F32_mul(base.F32_add(k, k), float32(1.7014118e+38))
	goto q
l:
	A = base.F32_add(base.F32_sub(y, z), base.F32_sub(a, d))
	goto m
}
func Fn1029(m *base.Module, l0 int32) {
	var A uint32
	b := m.StepsLeft
	a := m.M
	var F, B, e, K, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, L, C, G, N, c, O, d, H, P int32
	var D, Q, R, E, S, I, T, U, V, z, J int32
	_, _, _ = Q, S, U
	F = int32(*(*int8)(unsafe.Add(a, _consts[4])))
	if F == 0 {
		goto a
	}
	B = 0
	e = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(B), base.Ui32(int32(-2147483647))))
	if F < B {
		goto d
	}
e:
	if e == B {
		goto a
	}
	if e < 0 {
		goto f
	}
	f = e
g:
	g = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(f), base.Ui32(f-2147483647)))
	if g == f {
		goto a
	}
	if g < 0 {
		goto h
	}
	h = g
i:
	i = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(h), base.Ui32(h-2147483647)))
	if i == h {
		goto a
	}
	if i < 0 {
		goto j
	}
	j = i
k:
	k = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(j), base.Ui32(j-2147483647)))
	if k == j {
		goto a
	}
	if k < 0 {
		goto l
	}
	l = k
m:
	n = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(l), base.Ui32(l-2147483647)))
	if n == l {
		goto a
	}
	if n < 0 {
		goto n
	}
	o = n
o:
	p = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(o), base.Ui32(o-2147483647)))
	if p == o {
		goto a
	}
	if p < 0 {
		goto p
	}
	q = p
q:
	r = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(q), base.Ui32(q-2147483647)))
	if r == q {
		goto a
	}
	if r < 0 {
		goto r
	}
	s = r
s:
	t = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(s), base.Ui32(s-2147483647)))
	if t == s {
		goto a
	}
	if t < 0 {
		goto t
	}
	u = t
u:
	v = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(u), base.Ui32(u-2147483647)))
	if v == u {
		goto a
	}
	if v < 0 {
		goto v
	}
	w = v
w:
	x = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(w), base.Ui32(w-2147483647)))
	if x == w {
		goto a
	}
	if x < 0 {
		goto x
	}
	y = x
y:
	L = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(y), base.Ui32(y-2147483647)))
	if L == y {
		goto a
	}
z:
	A++
	if A&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = C + 1
	N = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(C), base.Ui32(G)))
	if C != N {
		goto z
	}
	c = G
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c < 0 {
		goto B
	}
	z = c
C:
	J = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(z), base.Ui32(z|-2147483648)))
	if z != J {
		c = J
		goto A
	}
a:
	m.StepsLeft = b
	return
d:
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(K)
	goto e
f:
	f = e + 2147483647
	goto g
h:
	h = g + 2147483647
	goto i
j:
	j = i + 2147483647
	goto k
l:
	l = k + 2147483647
	goto m
n:
	o = n + 2147483647
	goto o
p:
	q = p + 2147483647
	goto q
r:
	s = r + 2147483647
	goto s
t:
	u = t + 2147483647
	goto u
v:
	w = v + 2147483647
	goto w
x:
	y = x + 2147483647
	goto y
B:
	O = m.G0
	d = O - 16
	m.G0 = d
	H = -100
D:
	A++
	if A&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P != c {
		goto b
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	Q = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d)+12)), base.Ui32(D), base.Ui32(D)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != c {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	S = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d)+12)), base.Ui32(E), base.Ui32(E)))
	I = H + 2
	if I != 0 {
		H = I
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == T {
		goto c
	}
b:
	m.G0 = d + 16
	z = c + 2147483647
	goto C
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0&3 == 0 {
		goto E
	}
F:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == c {
		goto c
	}
	goto b
E:
	U = base.AtomicWait32(m, l0, int32(0), c, int64(-1))
	goto F
}
func Fn1173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, T, p, g, i, B, C, U, V, j, W, k, X, Y, Z, aa int32
	var q, ab, D, ac, E, ad, r, s, F, ae, G, t, af, h, l, ag int32
	var u, ah, ai, aj, ak, al, am, an, ao, ap, H, aq, I, ar, as, J int32
	var K, at, L, N, au, v, c, n, e, O, w, f, P, av, aw, Q int32
	var x, y, z, R, ax, ay, az, aA, aB, o int32
	var S, A int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = T - 16
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = g + 1
	B = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(B) < uint32(i) {
		goto h
	}
	r = p
	s = d
i:
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(i) < uint32(F) {
		goto j
	}
	I = r
k:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	J = 16
	K = as - J
	at = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = at
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	au = *(*int32)(unsafe.Add(a, uint32(N-J)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(N+g<<3))) = A
	v = 1
	if uint64(A) < 18446743571198377984 {
		o = v
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&-1048576)))
	if c == 0 {
		o = v
		goto c
	}
	n = 1
	e = int32(uint32(au)>>21) + g
	O = *(*int32)(unsafe.Add(a, uint32(c)+188))
	w = L | n
	if O != w {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(f) {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+196))
	Q = aw + f
	if uint32(Q) < uint32(e) {
		goto d
	}
	x = e + n
	y = Q
m:
	if uint32(e) < uint32(f) {
		goto n
	}
	z = f
o:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = z
	if uint32(x) < uint32(y) {
		goto p
	}
	R = x
q:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = R - z
r:
	o = v
c:
	m.StepsLeft = b
	return o
h:
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if U&64 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	j = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = *(*int32)(unsafe.Add(a, uint32(j)+72))
	k = *(*int32)(unsafe.Add(a, uint32(W+56)))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if X != d {
		goto s
	}
	q = j + 1140
f:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ab != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, d)
	a = m.M
	b = m.StepsLeft
b:
	D = 0
	m.StepsLeft = b - 1
	ac = Fn6989(m, d, l0, i)
	a = m.M
	b = m.StepsLeft
	if ac == D {
		o = D
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = ad - 16
	s = E
	goto i
t:
	q = j + 1148
	goto f
s:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if Y != 0 {
		goto u
	}
v:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if d != aa {
		goto b
	}
	q = j + 1156
	goto f
u:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if d == Z {
		goto t
	}
	goto v
j:
	ae = m.G1
	G = g ^ -1 + F
	t = g<<3 + 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	S = *(*int64)(unsafe.Add(a, uint32(af+t)))
	if uint64(S) < 18446743571198377984 {
		goto a
	}
	h = base.I32_wrap_i64(S)
	l = h & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if ag != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if ah == 0 {
		goto a
	}
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ai)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if aj == 1 {
		goto x
	}
y:
	an = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, an, h, ap)
	a = m.M
	b = m.StepsLeft
a:
	H = G - 1
	if H != 0 {
		G = H
		t = t + 8
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	I = aq - 16
	goto k
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	am = *(*int32)(unsafe.Add(a, uint32(ae+172)))
	if al != am {
		goto a
	}
	goto y
d:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ax != 1 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if ay != 0 {
		goto e
	}
	if O != 0 {
		goto z
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = w
	aA = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aA) < uint32(aB) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
e:
	goto r
l:
	P = e + n
	if uint32(P) < uint32(f) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+196))
	x = P
	y = av + f
	goto m
n:
	z = e
	goto o
p:
	R = y
	goto q
A:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	az = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto A
	}
	goto g
	goto g
}
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, f, H, I, J, r, K, L, N, h, O, P, Q, R, S int32
	var s, j, T, U, V, W, t, u, v, X, k, Y, w, Z, aa, l int32
	var ab, ac, ad, ae, af, ag, ah, ai, d, aj, x, y, ak, al, z, n int32
	var A, am, B, an, ao, ap, aq, e, C, D, o, p, ar, as, at int32
	var i, E, au, F, av, G, q int64
	_, _, _ = L, P, ar
	g = m.G0
	b = g + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	s = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(i == -506806140923))
	E = i & -4294967296
	if E != -498216206336 {
		goto h
	}
	j = base.I32_wrap_i64(i)
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 25358672 {
		goto i
	}
	au = *(*int64)(unsafe.Add(a, uint32(j+16)))
	F = au
j:
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(F)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g + -36
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	if l1 != 0 {
		goto k
	}
	t = 8637704
l:
	if uint32(l1) <= 1 {
		goto m
	}
	u = l2 + 24
n:
	m.StepsLeft = c - 1
	v = Fn7691(m, l0, t, u)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + -48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	k = 0
	if v == k {
		l = k
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + -24 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25531660
	av = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av | -493921239040
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	m.StepsLeft = c - 1
	w = Fn7697(m, l0, g+-40, g+-8)
	a = m.M
	c = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if w == 0 {
		l = k
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(w) | -489626271744
	l = 1
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	o = l
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto o
	}
p:
	m.G0 = b - -64
	m.StepsLeft = c
	return o
f:
	H = 8506434
	I = 8494337
	J = g + -52
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(K) <= uint32(r) {
		goto q
	}
r:
	L = 4
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	h = N + r*40
	O = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+4)), uint32(I))
	P = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+8)), uint32(J))
	Q = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+32)), uint32(Q))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+24)), uint32(O))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	S = R + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(S))
	goto g
q:
	m.StepsLeft = c - 1
	Fn5250(m, f)
	a = m.M
	c = m.StepsLeft
	goto r
e:
	ai = m.G0
	d = ai - 32
	m.G0 = d
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	x = aj - 16
	G = *(*int64)(unsafe.Add(a, uint32(x)))
	if G&-4294967296 == -498216206336 {
		goto s
	}
t:
	m.StepsLeft = c - 1
	n = Fn6416(m, l0, 1, x, 25355324)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, n)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	o = 0
	goto d
i:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if ag&48 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ah = Fn5044(m, l0, 492, 495, b)
	a = m.M
	c = m.StepsLeft
	o = ah
	goto d
h:
	if E == -493921239040 {
		F = i
		goto j
	}
	goto e
k:
	t = s
	goto l
m:
	u = 8637704
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	A = Fn5683(m, l0, y, d+28)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto v
	}
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	if C == D {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, C)
	a = m.M
	c = m.StepsLeft
	goto b
s:
	y = base.I32_wrap_i64(G)
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	if base.B2i32(z == 25515568)|base.B2i32(z == 25515592) != 0 {
		goto u
	}
	goto t
v:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int64)(unsafe.Add(a, uint32(am-8)))
	if 18446743528248705024 <= uint64(q) {
		goto x
	}
	B = 0
y:
	switch B {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto z
	case 6:
		goto A
	case 8:
		goto B
	case 10:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	case 15:
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto w
B:
	e = 8477382
	goto a
C:
	e = 8534366
	goto a
D:
	an = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q))))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
	goto a
E:
	e = 8411591
	goto a
G:
	e = 8479425
	goto a
F:
	e = 8493787
	goto a
z:
	e = 8480040
	goto a
A:
	e = 8529440
	goto a
x:
	B = base.I32_wrap_i64(int64(uint64(q)>>32)) & 15
	goto y
o:
	ar = 8
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	at = as - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+8)), uint32(at))
	goto p
}
func Fn1466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, X, b, i, j, Y, e, k, l, n, Z, o, p, q, aa, r int32
	var s, c, ab, t, d, u, v, w, ac, x, y, z, A, B, ad, C int32
	var D, E, F, ae, G, H, I, J, af, K, ag, L, N, O, f, P int32
	var Q, R, g, ah, S, T, U, V, ai, W, aj int32
	if l1 < 0 {
		goto b
	}
	b = l1
c:
	if uint32(b) <= 9999 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + 1
	if uint32(b) <= 99999 {
		goto e
	}
	r = 100000
	s = base.I32_div_u_s(b, r)
	c = 48
	ab = s + c
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ab)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = t + d
	u = b - s*r
	v = 10000
	w = base.I32_div_u_s(u, v)
	ac = w | c
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ac)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x + d
	y = u - w*v
	z = 65535
	A = 1000
	B = base.I32_div_u_s(y&z, A)
	ad = B + c
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ad)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C + d
	D = y - B*A
	E = 100
	F = base.I32_div_u_s(D&z, E)
	ae = F | c
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ae)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = G + d
	H = D - F*E
	I = 10
	J = base.I32_div_u_s(H&255, I)
	af = J | c
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(af)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = K + d
	ag = H - J*I | c
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ag)
	return l0
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h + 1
	X = 45
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(X)
	b = 0 - l1
	goto c
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = O + f
	P = L - N*1000
	Q = 100
	R = base.I32_div_u_s(P&65535, Q)
	g = 48
	ah = R | g
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ah)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = S + f
	T = P - R*Q
	U = 10
	V = base.I32_div_u_s(T&255, U)
	ai = V | g
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ai)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = W + f
	aj = T - V*U | g
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aj)
	return l0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i + 1
	j = base.I32_div_u_s(b&65535, int32(1000))
	Y = j + 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Y)
	L = b
	N = j
	goto a
e:
	k = 10000
	l = base.I32_div_u_s(b, k)
	n = 48
	Z = l | n
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Z)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o + 1
	p = b - l*k
	q = base.I32_div_u_s(p&65535, int32(1000))
	aa = q + n
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aa)
	L = p
	N = q
	goto a
}
func Fn1474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, h, k, p, H, I, J, K, L, e, q, N, r, O, P, Q int32
	var R, S, T, c, l, U, s, V, t, u, W, X, v, w, Y, Z int32
	var g, d, x, aa, ab, ac, y, z, ad, ae, af, ag, f, A, B, C int32
	var D, E, n int32
	var j, ah, i, ai, F int64
	var o float64
	G = m.G0
	h = G - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j&-4294967296 != -498216206336 {
		i = j
		goto d
	}
	k = base.I32_wrap_i64(j)
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 25361976 {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if J&48 != 0 {
		i = j
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 25437567 {
		i = j
		goto d
	}
	e = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if N&48 != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if O != 25437567 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+672))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if Q == S {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if T != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	l = c & -1048576
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U != 0 {
		g = c
		goto b
	}
	s = l - -64
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(c)>>6)&16380-256)))))
	t = int32(uint32(c) >> 3)
	if int32(uint32(V)>>(uint(t)%32))&1 != 0 {
		g = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if W != 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if X == 1 {
		g = c
		goto b
	}
	v = 1
	w = t&131071 + v
	Y = 0
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(w)>>3)&32764-256)))))
	if int32(uint32(Z)>>(uint(w)%32))&v == Y {
		g = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
b:
	d = g
c:
	if d != 0 {
		goto m
	}
n:
	if d == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 25361976 {
		A = d
		goto f
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = ah
d:
	y = 0
	if 18446743528248705024 <= uint64(i) {
		goto p
	}
	z = y
q:
	switch z {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto r
	case 6:
		goto s
	case 8:
		goto t
	case 10:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return n
f:
	o = *(*float64)(unsafe.Add(a, uint32(A+16)))
	if base.F64_ne(o, o) != 0 {
		goto z
	}
	ai = base.I64_div_u_s(base.I64_trunc_sat_f64_s(o)+46387767571200000, int64(86400000))
	B = 3
	C = base.I32_wrap_i64(ai)<<2 | B
	D = 146097
	E = base.I32_div_u_s(C, D)
	F = base.I64_extend_i32_u(C-E*D|B) * 2939745
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(E*100+base.I32_wrap_i64(int64(uint64(F)>>32))+base.B2i32(3598247879 < uint32(base.I32_wrap_i64(F)))-1468000) | -541165879296
A:
	n = 1
	goto e
g:
	A = k
	goto f
i:
	d = e
	goto c
j:
	d = e
	goto c
k:
	d = e
	goto c
l:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto c
m:
	if e != d {
		e = d
		goto h
	}
	goto n
o:
	x = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, x, 1)
	a = m.M
	b = m.StepsLeft
	n = x
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8464862
	*(*int32)(unsafe.Add(a, uint32(h))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, h, 2)
	a = m.M
	b = m.StepsLeft
	n = y
	goto e
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	ad = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	f = ag
	goto a
w:
	f = 8411591
	goto a
y:
	f = 8479425
	goto a
x:
	f = 8493787
	goto a
r:
	f = 8480040
	goto a
s:
	f = 8529440
	goto a
p:
	z = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto q
z:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto A
}
func Fn1476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, h, k, p, G, H, I, J, K, e, q, L, r, N, O, P int32
	var Q, R, S, c, l, T, s, U, t, u, V, W, v, w, X, Y int32
	var g, d, x, Z, aa, ab, y, z, ac, ad, ae, af, f, A, B, ag int32
	var C, ah, D, E, n int32
	var j, ai, i, aj int64
	var o float64
	F = m.G0
	h = F - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j&-4294967296 != -498216206336 {
		i = j
		goto d
	}
	k = base.I32_wrap_i64(j)
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 25361976 {
		goto g
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if I&48 != 0 {
		i = j
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 25437567 {
		i = j
		goto d
	}
	e = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if L&48 != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if N != 25437567 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+672))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if P == R {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if S != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	l = c & -1048576
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T != 0 {
		g = c
		goto b
	}
	s = l - -64
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(c)>>6)&16380-256)))))
	t = int32(uint32(c) >> 3)
	if int32(uint32(U)>>(uint(t)%32))&1 != 0 {
		g = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if V != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if W == 1 {
		g = c
		goto b
	}
	v = 1
	w = t&131071 + v
	X = 0
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(w)>>3)&32764-256)))))
	if int32(uint32(Y)>>(uint(w)%32))&v == X {
		g = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
b:
	d = g
c:
	if d != 0 {
		goto m
	}
n:
	if d == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 25361976 {
		A = d
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = ai
d:
	y = 0
	if 18446743528248705024 <= uint64(i) {
		goto p
	}
	z = y
q:
	switch z {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto r
	case 6:
		goto s
	case 8:
		goto t
	case 10:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return n
f:
	o = *(*float64)(unsafe.Add(a, uint32(A+16)))
	if base.F64_ne(o, o) != 0 {
		goto z
	}
	aj = base.I64_div_u_s(base.I64_trunc_sat_f64_s(o)+46387767571200000, int64(86400000))
	B = 3
	ag = base.I32_rem_u_s(base.I32_wrap_i64(aj)<<2|B, int32(146097))
	C = (ag | B) * 2939745
	ah = base.I32_div_u_s(C, int32(11758980))
	D = int32(uint32(ah*2141+132377) >> 16)
	if 3598247879 < uint32(C) {
		goto A
	}
	E = D
B:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(E) | -541165879296
C:
	n = 1
	goto e
g:
	A = k
	goto f
i:
	d = e
	goto c
j:
	d = e
	goto c
k:
	d = e
	goto c
l:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto c
m:
	if e != d {
		e = d
		goto h
	}
	goto n
o:
	x = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, x, 1)
	a = m.M
	b = m.StepsLeft
	n = x
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8488436
	*(*int32)(unsafe.Add(a, uint32(h))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, h, 2)
	a = m.M
	b = m.StepsLeft
	n = y
	goto e
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	ac = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	f = af
	goto a
w:
	f = 8411591
	goto a
y:
	f = 8479425
	goto a
x:
	f = 8493787
	goto a
r:
	f = 8480040
	goto a
s:
	f = 8529440
	goto a
p:
	z = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto q
z:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto C
A:
	E = D - 12
	goto B
}
func Fn1478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, h, k, p, F, G, H, I, J, e, q, K, r, L, N, O int32
	var P, Q, R, c, n, S, s, T, t, u, U, V, v, w, W, X int32
	var g, d, x, Y, Z, aa, y, z, ab, ac, ad, ae, f, A, B, C int32
	var af, ag, D, ah, l int32
	var j, ai, i, aj int64
	var o float64
	E = m.G0
	h = E - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j&-4294967296 != -498216206336 {
		i = j
		goto e
	}
	k = base.I32_wrap_i64(j)
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 25361976 {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if H&48 != 0 {
		i = j
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J != 25437567 {
		i = j
		goto e
	}
	e = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if K&48 != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if L != 25437567 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+672))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if O == Q {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if R != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	n = c & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S != 0 {
		g = c
		goto b
	}
	s = n - -64
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(c)>>6)&16380-256)))))
	t = int32(uint32(c) >> 3)
	if int32(uint32(T)>>(uint(t)%32))&1 != 0 {
		g = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+32))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if U != 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if V == 1 {
		g = c
		goto b
	}
	v = 1
	w = t&131071 + v
	W = 0
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(w)>>3)&32764-256)))))
	if int32(uint32(X)>>(uint(w)%32))&v == W {
		g = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
b:
	d = g
c:
	if d != 0 {
		goto m
	}
n:
	if d == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 25361976 {
		A = d
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = ai
e:
	y = 0
	if 18446743528248705024 <= uint64(i) {
		goto p
	}
	z = y
q:
	switch z {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto r
	case 6:
		goto s
	case 8:
		goto t
	case 10:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return l
f:
	o = *(*float64)(unsafe.Add(a, uint32(A+16)))
	if base.F64_ne(o, o) != 0 {
		goto z
	}
	B = 1
	aj = base.I64_div_u_s(base.I64_trunc_sat_f64_s(o)+46387767571200000, int64(86400000))
	C = 3
	af = base.I32_rem_u_s(base.I32_wrap_i64(aj)<<2|C, int32(146097))
	ag = base.I32_div_u_s((af|C)*2939745, int32(11758980))
	D = 2141
	ah = base.I32_div_u_s((ag*D+1305)&65535, D)
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ah+B) | -541165879296
	l = B
	goto d
g:
	A = k
	goto f
i:
	d = e
	goto c
j:
	d = e
	goto c
k:
	d = e
	goto c
l:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto c
m:
	if e != d {
		e = d
		goto h
	}
	goto n
o:
	x = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, x, 1)
	a = m.M
	b = m.StepsLeft
	l = x
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8503616
	*(*int32)(unsafe.Add(a, uint32(h))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, h, 2)
	a = m.M
	b = m.StepsLeft
	l = y
	goto d
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	ab = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	f = ae
	goto a
w:
	f = 8411591
	goto a
y:
	f = 8479425
	goto a
x:
	f = 8493787
	goto a
r:
	f = 8480040
	goto a
s:
	f = 8529440
	goto a
p:
	z = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto q
z:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	l = 1
	goto d
}
func Fn1595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, f, s, g, h, t, u, v, w, i, x, y, z, A, B int32
	var C, D, j, E, F, k, l, G, H, I, J, K, L, d, n, N int32
	var O, o, p, P, e, Q, R, q, S, T, U, V int32
	var W, X int64
	_ = K
	r = m.G0
	b = r - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	f = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	h = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	w = *(*int32)(unsafe.Add(a, uint32(v)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	i = b + 56
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	m.StepsLeft = c - 1
	x = Fn6978(m, l0, l2, b - -64, b+28, b+40)
	a = m.M
	c = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if x != 0 {
		goto b
	}
	q = 0
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	m.G0 = b + 96
	m.StepsLeft = c
	return q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	j = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C | j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i | j
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	F = 119
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	k = b + 16
	l = b + 52
	m.StepsLeft = c - 1
	G = Fn7000(m, l0, l2, k, b+72, l)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if G != 0 {
		goto d
	}
e:
	e = 0
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	q = e
	goto c
f:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n&16384 != 0 {
		e = 1
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = 31
	m.StepsLeft = c - 1
	P = Fn5878(m, l0, l2, n|16384, O, int32(uint32(o)>>6)&(o<<27>>(uint(p)%32))&p)
	a = m.M
	c = m.StepsLeft
	e = P
	goto a
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	K = Fn1070(m, l, l0, l2, k)
	a = m.M
	c = m.StepsLeft
	goto e
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, y, N, O, P, Q, p, R, S, T, U, V, W, e, q int64
	var X, r, Y, Z, aa, ab, s, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, j, a9, t int64
	var au, ba, av, z, bb, aw, A, ax, bc, ay, az, bd, be, B, bf, bg int32
	var k, bh, aA, C, l, aB, g, aC, aD, aE, D, aF, aG, aH, bi, bj int32
	var aI, aJ, E, aK, aL, aM, aN, aO, bk, aP, u, h, aQ, aR, bl, F int32
	var G, v, aS, aT, bm, bn, aU, aV, aW, aX, aY, H, bo, n, bp, bq int32
	var aZ, a0, w, a1, x, a2, o, i, br, bs, bt, bu, bv, I, a3, bw int32
	var J, a4, K, a5, L, bx, by, a6, a7, a8 int32
	var f float64
	_ = bv
	d = *(*int64)(unsafe.Add(a, uint32(l2)))
	if d&-4294967296 == -489626271744 {
		goto j
	}
	if 18446743528248705023 < uint64(d) {
		c = d
		goto a
	}
	f = base.F64_reinterpret_i64(d)
	z = 0
	if base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == z)|base.B2i32(9218868437227405311 < uint64(d&9223372036854775807))|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == z)|base.F64_ne(f, base.F64_trunc(f))) == z {
		goto k
	}
	if base.F64_eq(f, f) != 0 {
		c = d
		goto a
	}
	c = 9221120237041090560
a:
	y = -523986010112
	bb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bb == 0 {
		t = y
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	N = *(*int64)(unsafe.Add(a, uint32(aw)))
	O = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	A = 0
	P = int64(uint64(c+498216206336) >> 32)
	if uint64(P) <= 3 {
		goto l
	}
	aM = -1640531527
	n = (base.I32_wrap_i64(int64(uint64(c)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(c)*aM, int32(5))) * aM
b:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aZ = *(*int32)(unsafe.Add(a, uint32(bp+int32(uint32(n*-1640531527)>>(uint(bq)%32))<<2)))
	if aZ == 0 {
		t = y
		goto d
	}
	if 18446743528248705024 <= uint64(c) {
		goto m
	}
	a0 = 0
n:
	w = base.I32_wrap_i64(c)
	a1 = w + 8
	x = aZ
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int64)(unsafe.Add(a, uint32(x)))
	if j == c {
		goto e
	}
	if 18446743528248705024 <= uint64(j) {
		goto p
	}
	a2 = 0
q:
	if base.B2i32(a2 != a0)|base.B2i32(j&-4294967296 != -493921239040) != 0 {
		goto c
	}
	o = base.I32_wrap_i64(j)
	if o == w {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if i != br {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if (bs^bt)&8 != 0 {
		goto c
	}
	if i == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bv = base.B2i32(uint32(i) < 3)
	if uint32(i) < 3 {
		goto r
	}
	I = bu
s:
	if I != 0 {
		goto t
	}
	a3 = 4
u:
	bw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(i) < 3 {
		goto v
	}
	J = bw
w:
	if J != 0 {
		goto x
	}
	a4 = 4
y:
	K = a3
	a5 = i
	L = a4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	if bx != by {
		goto c
	}
	a6 = 4
	a7 = a5 - 1
	if a7 != 0 {
		K = K + a6
		a5 = a7
		L = L + a6
		goto z
	}
e:
	a9 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	t = a9
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = t
	m.StepsLeft = b
	return 1
j:
	au = base.I32_wrap_i64(d)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ba&8 != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn6706(m, l1, au)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		c = base.I64_extend_i32_u(av) | -489626271744
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	c = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(f)) | -541165879296
	goto a
f:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	n = (int32(uint32(bo)>>3)&1 ^ base.I32_rotl(H, int32(5))) * -1640531527
	goto b
g:
	if uint32(g) <= uint32(h) {
		H = u
		goto f
	}
	aQ = 1
	aR = h + aQ
	if h&aQ != 0 {
		goto A
	}
	F = h
	G = u
B:
	if aR == g {
		H = G
		goto f
	}
	v = F + l
	aS = G
	aT = F - g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aU = 5
	aV = -1640531527
	aW = (bm ^ base.I32_rotl((bn^base.I32_rotl(aS, aU))*aV, aU)) * aV
	aX = 2
	aY = aT + aX
	if aY != 0 {
		v = v + aX
		aS = aW
		aT = aY
		goto C
	}
	H = aW
	goto f
h:
	u = aP
	h = (g-1)&-4 + 4
	goto g
i:
	bk = *(*int32)(unsafe.Add(a, uint32(aN+l)))
	aP = (bk ^ base.I32_rotl(aO, int32(5))) * -1640531527
	goto h
D:
	if aE&aD == 0 {
		aP = E
		goto h
	}
	aN = aK
	aO = E
	goto i
l:
	switch base.I32_wrap_i64(P) - 1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	Q = O ^ 7237128888997146477
	p = 13
	R = Q + (N ^ 8317987319222330741)
	S = base.I64_rotl(Q, p) ^ R
	T = c & 4294967295
	U = T ^ O ^ 8387220255154660723
	V = U + (N ^ 7816392313619706465)
	W = S + V
	e = 32
	q = 16
	X = V ^ base.I64_rotl(U, q)
	r = 21
	Y = X + base.I64_rotl(R, e)
	Z = base.I64_rotl(X, r) ^ Y
	aa = base.I64_rotl(W, e) ^ 255 + Z
	ab = aa ^ base.I64_rotl(Z, q)
	s = 17
	ac = W ^ base.I64_rotl(S, s)
	ad = ac + (Y ^ T)
	ae = ab + base.I64_rotl(ad, e)
	af = base.I64_rotl(ab, r) ^ ae
	ag = base.I64_rotl(ac, p) ^ ad
	ah = aa + ag
	ai = af + base.I64_rotl(ah, e)
	aj = ah ^ base.I64_rotl(ag, s)
	ak = aj + ae
	al = base.I64_rotl(aj, p) ^ ak
	am = ai + al
	an = am ^ base.I64_rotl(al, s)
	ao = base.I64_rotl(af, q) ^ ai
	ap = ao + base.I64_rotl(ak, e)
	aq = base.I64_rotl(an, p) ^ (an + ap)
	ar = base.I64_rotl(ao, r) ^ ap
	as = ar + base.I64_rotl(am, e)
	at = as + aq
	n = base.I32_wrap_i64(base.I64_rotl(aq, s) ^ int64(uint64(at)>>(uint(e)%64)) ^ base.I64_rotl(base.I64_rotl(ar, q)^as, r) ^ at)
	goto b
E:
	B = base.I32_wrap_i64(c)
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if bf&1 != 0 {
		goto H
	}
	k = B
I:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(aA) < 3 {
		goto J
	}
	C = bh
K:
	if C != 0 {
		goto L
	}
	l = 4
M:
	aB = 0
	g = aA << 2
	if g == aB {
		u = A
		h = aB
		goto g
	}
	aC = int32(uint32(g-1) >> 2)
	if aC == 0 {
		goto N
	}
	aD = 1
	aE = aC + aD
	D = 0
	aF = A
	aG = aE & 2147483646
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = D + l
	bi = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = 5
	aJ = -1640531527
	E = (bi ^ base.I32_rotl((bj^base.I32_rotl(aF, aI))*aJ, aI)) * aJ
	aK = D + 8
	aL = aG - 2
	if aL != 0 {
		D = aK
		aF = E
		aG = aL
		goto O
	}
	goto D
G:
	be = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c))+8))
	n = be
	goto b
F:
	ax = base.I32_wrap_i64(c)
	bc = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = 192
	if bc&ay == ay {
		goto P
	}
	az = 20
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(ax+az)))
	n = bd
	goto b
P:
	az = 28
	goto Q
H:
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	k = bg & -8
	goto I
J:
	C = k + 8
	goto K
L:
	l = C
	goto M
N:
	aN = 0
	aO = A
	goto i
A:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h+l))))
	F = aR
	G = (bl ^ base.I32_rotl(u, int32(5))) * -1640531527
	goto B
m:
	a0 = base.I32_wrap_i64(int64(uint64(c)>>32)) & 15
	goto n
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if a8 != 0 {
		x = a8
		goto o
	}
	t = y
	goto d
p:
	a2 = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto q
r:
	I = o + 8
	goto s
t:
	a3 = I
	goto u
v:
	J = a1
	goto w
x:
	a4 = J
	goto y
}
func Fn1604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, ba, P, y, bb, Q, z, R, bc, S, T, bd, be, A, bf int32
	var bg, k, bh, U, B, l, V, h, W, X, Y, C, Z, aa, ab, bi int32
	var bj, ac, ad, D, ae, af, ag, ah, ai, bk, aj, q, i, ak, al, bl int32
	var E, F, r, am, an, bm, bn, ao, ap, aq, ar, as, G, bo, n, bp int32
	var bq, at, au, s, av, H, t, aw, o, j, br, bs, bt, bu, bv, I int32
	var ax, bw, J, ay, K, az, L, bx, by, aA, aB, aC, e int32
	var d, c, aD, aE, aF, aG, u, aH, aI, aJ, aK, aL, aM, f, v, aN int64
	var w, aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, p int64
	var g float64
	_ = bv
	N = 0
	d = *(*int64)(unsafe.Add(a, uint32(l2)))
	if d&-4294967296 == -489626271744 {
		goto i
	}
	if 18446743528248705023 < uint64(d) {
		c = d
		goto b
	}
	g = base.F64_reinterpret_i64(d)
	y = 0
	if base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == y)|base.B2i32(9218868437227405311 < uint64(d&9223372036854775807))|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == y)|base.F64_ne(g, base.F64_trunc(g))) == y {
		goto j
	}
	if base.F64_eq(g, g) != 0 {
		c = d
		goto b
	}
	c = 9221120237041090560
b:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bb == 0 {
		e = N
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	aD = *(*int64)(unsafe.Add(a, uint32(Q)))
	aE = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	z = 0
	aF = int64(uint64(c+498216206336) >> 32)
	if uint64(aF) <= 3 {
		goto k
	}
	ag = -1640531527
	n = (base.I32_wrap_i64(int64(uint64(c)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(c)*ag, int32(5))) * ag
c:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	at = *(*int32)(unsafe.Add(a, uint32(bp+int32(uint32(n*-1640531527)>>(uint(bq)%32))<<2)))
	if at == 0 {
		e = N
		goto a
	}
	if 18446743528248705024 <= uint64(c) {
		goto l
	}
	au = 0
m:
	s = base.I32_wrap_i64(c)
	av = s + 8
	H = at
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	p = *(*int64)(unsafe.Add(a, uint32(H)))
	if p == c {
		e = t
		goto a
	}
	if 18446743528248705024 <= uint64(p) {
		goto o
	}
	aw = 0
p:
	if base.B2i32(aw != au)|base.B2i32(p&-4294967296 != -493921239040) != 0 {
		goto d
	}
	o = base.I32_wrap_i64(p)
	if o == s {
		e = t
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if j != br {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if (bs^bt)&8 != 0 {
		goto d
	}
	if j == 0 {
		e = t
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bv = base.B2i32(uint32(j) < 3)
	if uint32(j) < 3 {
		goto q
	}
	I = bu
r:
	if I != 0 {
		goto s
	}
	ax = 4
t:
	bw = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(j) < 3 {
		goto u
	}
	J = bw
v:
	if J != 0 {
		goto w
	}
	ay = 4
x:
	K = ax
	az = j
	L = ay
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	if bx != by {
		goto d
	}
	aA = 4
	aB = az - 1
	if aB != 0 {
		K = K + aA
		az = aB
		L = L + aA
		goto y
	}
	e = t
a:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	m.StepsLeft = b
	return 1
i:
	O = base.I32_wrap_i64(d)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ba&8 != 0 {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn6706(m, l1, O)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		c = base.I64_extend_i32_u(P) | -489626271744
		goto b
	}
	m.StepsLeft = b
	return 0
j:
	c = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(g)) | -541165879296
	goto b
e:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	n = (int32(uint32(bo)>>3)&1 ^ base.I32_rotl(G, int32(5))) * -1640531527
	goto c
f:
	if uint32(h) <= uint32(i) {
		G = q
		goto e
	}
	ak = 1
	al = i + ak
	if i&ak != 0 {
		goto z
	}
	E = i
	F = q
A:
	if al == h {
		G = F
		goto e
	}
	r = E + l
	am = F
	an = E - h
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = 5
	ap = -1640531527
	aq = (bm ^ base.I32_rotl((bn^base.I32_rotl(am, ao))*ap, ao)) * ap
	ar = 2
	as = an + ar
	if as != 0 {
		r = r + ar
		am = aq
		an = as
		goto B
	}
	G = aq
	goto e
g:
	q = aj
	i = (h-1)&-4 + 4
	goto f
h:
	bk = *(*int32)(unsafe.Add(a, uint32(ah+l)))
	aj = (bk ^ base.I32_rotl(ai, int32(5))) * -1640531527
	goto g
C:
	if Y&X == 0 {
		aj = D
		goto g
	}
	ah = ae
	ai = D
	goto h
k:
	switch base.I32_wrap_i64(aF) - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	aG = aE ^ 7237128888997146477
	u = 13
	aH = aG + (aD ^ 8317987319222330741)
	aI = base.I64_rotl(aG, u) ^ aH
	aJ = c & 4294967295
	aK = aJ ^ aE ^ 8387220255154660723
	aL = aK + (aD ^ 7816392313619706465)
	aM = aI + aL
	f = 32
	v = 16
	aN = aL ^ base.I64_rotl(aK, v)
	w = 21
	aO = aN + base.I64_rotl(aH, f)
	aP = base.I64_rotl(aN, w) ^ aO
	aQ = base.I64_rotl(aM, f) ^ 255 + aP
	aR = aQ ^ base.I64_rotl(aP, v)
	x = 17
	aS = aM ^ base.I64_rotl(aI, x)
	aT = aS + (aO ^ aJ)
	aU = aR + base.I64_rotl(aT, f)
	aV = base.I64_rotl(aR, w) ^ aU
	aW = base.I64_rotl(aS, u) ^ aT
	aX = aQ + aW
	aY = aV + base.I64_rotl(aX, f)
	aZ = aX ^ base.I64_rotl(aW, x)
	a0 = aZ + aU
	a1 = base.I64_rotl(aZ, u) ^ a0
	a2 = aY + a1
	a3 = a2 ^ base.I64_rotl(a1, x)
	a4 = base.I64_rotl(aV, v) ^ aY
	a5 = a4 + base.I64_rotl(a0, f)
	a6 = base.I64_rotl(a3, u) ^ (a3 + a5)
	a7 = base.I64_rotl(a4, w) ^ a5
	a8 = a7 + base.I64_rotl(a2, f)
	a9 = a8 + a6
	n = base.I32_wrap_i64(base.I64_rotl(a6, x) ^ int64(uint64(a9)>>(uint(f)%64)) ^ base.I64_rotl(base.I64_rotl(a7, v)^a8, w) ^ a9)
	goto c
D:
	A = base.I32_wrap_i64(c)
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if bf&1 != 0 {
		goto G
	}
	k = A
H:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(U) < 3 {
		goto I
	}
	B = bh
J:
	if B != 0 {
		goto K
	}
	l = 4
L:
	V = 0
	h = U << 2
	if h == V {
		q = z
		i = V
		goto f
	}
	W = int32(uint32(h-1) >> 2)
	if W == 0 {
		goto M
	}
	X = 1
	Y = W + X
	C = 0
	Z = z
	aa = Y & 2147483646
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = C + l
	bi = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 5
	ad = -1640531527
	D = (bi ^ base.I32_rotl((bj^base.I32_rotl(Z, ac))*ad, ac)) * ad
	ae = C + 8
	af = aa - 2
	if af != 0 {
		C = ae
		Z = D
		aa = af
		goto N
	}
	goto C
F:
	be = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c))+8))
	n = be
	goto c
E:
	R = base.I32_wrap_i64(c)
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	S = 192
	if bc&S == S {
		goto O
	}
	T = 20
P:
	bd = *(*int32)(unsafe.Add(a, uint32(R+T)))
	n = bd
	goto c
O:
	T = 28
	goto P
G:
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	k = bg & -8
	goto H
I:
	B = k + 8
	goto J
K:
	l = B
	goto L
M:
	ah = 0
	ai = z
	goto h
z:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	E = al
	F = (bl ^ base.I32_rotl(q, int32(5))) * -1640531527
	goto A
l:
	au = base.I32_wrap_i64(int64(uint64(c)>>32)) & 15
	goto m
Q:
	e = 0
	goto a
d:
	aC = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if aC != 0 {
		H = aC
		goto n
	}
	goto Q
o:
	aw = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto p
q:
	I = o + 8
	goto r
s:
	ax = I
	goto t
u:
	J = av
	goto v
w:
	ay = J
	goto x
}
func Fn1644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, ba, P, y, bb, Q, z, R, bc, S, T, bd, be, A, bf int32
	var bg, k, bh, U, B, l, V, h, W, X, Y, C, Z, aa, ab, bi int32
	var bj, ac, ad, D, ae, af, ag, ah, ai, bk, aj, q, i, ak, al, bl int32
	var E, F, r, am, an, bm, bn, ao, ap, aq, ar, as, G, bo, n, bp int32
	var bq, at, au, s, av, H, t, aw, o, j, br, bs, bt, bu, bv, I int32
	var ax, bw, J, ay, K, az, L, bx, by, aA, aB, aC, e int32
	var d, c, aD, aE, aF, aG, u, aH, aI, aJ, aK, aL, aM, f, v, aN int64
	var w, aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, p int64
	var g float64
	_ = bv
	N = 0
	d = *(*int64)(unsafe.Add(a, uint32(l2)))
	if d&-4294967296 == -489626271744 {
		goto i
	}
	if 18446743528248705023 < uint64(d) {
		c = d
		goto b
	}
	g = base.F64_reinterpret_i64(d)
	y = 0
	if base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == y)|base.B2i32(9218868437227405311 < uint64(d&9223372036854775807))|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == y)|base.F64_ne(g, base.F64_trunc(g))) == y {
		goto j
	}
	if base.F64_eq(g, g) != 0 {
		c = d
		goto b
	}
	c = 9221120237041090560
b:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bb == 0 {
		e = N
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	aD = *(*int64)(unsafe.Add(a, uint32(Q)))
	aE = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	z = 0
	aF = int64(uint64(c+498216206336) >> 32)
	if uint64(aF) <= 3 {
		goto k
	}
	ag = -1640531527
	n = (base.I32_wrap_i64(int64(uint64(c)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(c)*ag, int32(5))) * ag
c:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	at = *(*int32)(unsafe.Add(a, uint32(bp+int32(uint32(n*-1640531527)>>(uint(bq)%32))<<2)))
	if at == 0 {
		e = N
		goto a
	}
	if 18446743528248705024 <= uint64(c) {
		goto l
	}
	au = 0
m:
	s = base.I32_wrap_i64(c)
	av = s + 8
	H = at
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	p = *(*int64)(unsafe.Add(a, uint32(H)))
	if p == c {
		e = t
		goto a
	}
	if 18446743528248705024 <= uint64(p) {
		goto o
	}
	aw = 0
p:
	if base.B2i32(aw != au)|base.B2i32(p&-4294967296 != -493921239040) != 0 {
		goto d
	}
	o = base.I32_wrap_i64(p)
	if o == s {
		e = t
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if j != br {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if (bs^bt)&8 != 0 {
		goto d
	}
	if j == 0 {
		e = t
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bv = base.B2i32(uint32(j) < 3)
	if uint32(j) < 3 {
		goto q
	}
	I = bu
r:
	if I != 0 {
		goto s
	}
	ax = 4
t:
	bw = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(j) < 3 {
		goto u
	}
	J = bw
v:
	if J != 0 {
		goto w
	}
	ay = 4
x:
	K = ax
	az = j
	L = ay
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	if bx != by {
		goto d
	}
	aA = 4
	aB = az - 1
	if aB != 0 {
		K = K + aA
		az = aB
		L = L + aA
		goto y
	}
	e = t
a:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	m.StepsLeft = b
	return 1
i:
	O = base.I32_wrap_i64(d)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ba&8 != 0 {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn6706(m, l1, O)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		c = base.I64_extend_i32_u(P) | -489626271744
		goto b
	}
	m.StepsLeft = b
	return 0
j:
	c = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(g)) | -541165879296
	goto b
e:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	n = (int32(uint32(bo)>>3)&1 ^ base.I32_rotl(G, int32(5))) * -1640531527
	goto c
f:
	if uint32(h) <= uint32(i) {
		G = q
		goto e
	}
	ak = 1
	al = i + ak
	if i&ak != 0 {
		goto z
	}
	E = i
	F = q
A:
	if al == h {
		G = F
		goto e
	}
	r = E + l
	am = F
	an = E - h
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = 5
	ap = -1640531527
	aq = (bm ^ base.I32_rotl((bn^base.I32_rotl(am, ao))*ap, ao)) * ap
	ar = 2
	as = an + ar
	if as != 0 {
		r = r + ar
		am = aq
		an = as
		goto B
	}
	G = aq
	goto e
g:
	q = aj
	i = (h-1)&-4 + 4
	goto f
h:
	bk = *(*int32)(unsafe.Add(a, uint32(ah+l)))
	aj = (bk ^ base.I32_rotl(ai, int32(5))) * -1640531527
	goto g
C:
	if Y&X == 0 {
		aj = D
		goto g
	}
	ah = ae
	ai = D
	goto h
k:
	switch base.I32_wrap_i64(aF) - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	aG = aE ^ 7237128888997146477
	u = 13
	aH = aG + (aD ^ 8317987319222330741)
	aI = base.I64_rotl(aG, u) ^ aH
	aJ = c & 4294967295
	aK = aJ ^ aE ^ 8387220255154660723
	aL = aK + (aD ^ 7816392313619706465)
	aM = aI + aL
	f = 32
	v = 16
	aN = aL ^ base.I64_rotl(aK, v)
	w = 21
	aO = aN + base.I64_rotl(aH, f)
	aP = base.I64_rotl(aN, w) ^ aO
	aQ = base.I64_rotl(aM, f) ^ 255 + aP
	aR = aQ ^ base.I64_rotl(aP, v)
	x = 17
	aS = aM ^ base.I64_rotl(aI, x)
	aT = aS + (aO ^ aJ)
	aU = aR + base.I64_rotl(aT, f)
	aV = base.I64_rotl(aR, w) ^ aU
	aW = base.I64_rotl(aS, u) ^ aT
	aX = aQ + aW
	aY = aV + base.I64_rotl(aX, f)
	aZ = aX ^ base.I64_rotl(aW, x)
	a0 = aZ + aU
	a1 = base.I64_rotl(aZ, u) ^ a0
	a2 = aY + a1
	a3 = a2 ^ base.I64_rotl(a1, x)
	a4 = base.I64_rotl(aV, v) ^ aY
	a5 = a4 + base.I64_rotl(a0, f)
	a6 = base.I64_rotl(a3, u) ^ (a3 + a5)
	a7 = base.I64_rotl(a4, w) ^ a5
	a8 = a7 + base.I64_rotl(a2, f)
	a9 = a8 + a6
	n = base.I32_wrap_i64(base.I64_rotl(a6, x) ^ int64(uint64(a9)>>(uint(f)%64)) ^ base.I64_rotl(base.I64_rotl(a7, v)^a8, w) ^ a9)
	goto c
D:
	A = base.I32_wrap_i64(c)
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if bf&1 != 0 {
		goto G
	}
	k = A
H:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(U) < 3 {
		goto I
	}
	B = bh
J:
	if B != 0 {
		goto K
	}
	l = 4
L:
	V = 0
	h = U << 2
	if h == V {
		q = z
		i = V
		goto f
	}
	W = int32(uint32(h-1) >> 2)
	if W == 0 {
		goto M
	}
	X = 1
	Y = W + X
	C = 0
	Z = z
	aa = Y & 2147483646
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = C + l
	bi = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 5
	ad = -1640531527
	D = (bi ^ base.I32_rotl((bj^base.I32_rotl(Z, ac))*ad, ac)) * ad
	ae = C + 8
	af = aa - 2
	if af != 0 {
		C = ae
		Z = D
		aa = af
		goto N
	}
	goto C
F:
	be = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c))+8))
	n = be
	goto c
E:
	R = base.I32_wrap_i64(c)
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	S = 192
	if bc&S == S {
		goto O
	}
	T = 20
P:
	bd = *(*int32)(unsafe.Add(a, uint32(R+T)))
	n = bd
	goto c
O:
	T = 28
	goto P
G:
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	k = bg & -8
	goto H
I:
	B = k + 8
	goto J
K:
	l = B
	goto L
M:
	ah = 0
	ai = z
	goto h
z:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	E = al
	F = (bl ^ base.I32_rotl(q, int32(5))) * -1640531527
	goto A
l:
	au = base.I32_wrap_i64(int64(uint64(c)>>32)) & 15
	goto m
Q:
	e = 0
	goto a
d:
	aC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aC != 0 {
		H = aC
		goto n
	}
	goto Q
o:
	aw = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto p
q:
	I = o + 8
	goto r
s:
	ax = I
	goto t
u:
	J = av
	goto v
w:
	ay = J
	goto x
}
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aj, C, g, D, ak, al, h, r, E, F, am, f, G, k, l int32
	var H, I, J, an, ao, K, s, ap, aq, ar, L, N, O, P, as, Q int32
	var at, au, av, p, aw, ax, ay, R, S, e, T, c, U, az, aA, aB int32
	var t, V, W, aC, aD, aE, aF, aG, aH, X, aI, aJ, i, Y, aK, aL int32
	var aM, aN, aO, u, Z, aP, aQ, aR, v, aS, aT, aa, d, ab, q, aU int32
	var aV, ac, w, ad, ae, af, aW, aX, aY, aZ, a0, a1, ag, a2, a3, j int32
	var ah, a4, a5, a6, a7, a8, x, ai, a9, ba, bb, y, bc, bd, be, n int32
	var z, bf, bg, o, A, bh int32
	_, _, _, _ = aJ, aS, a3, bc
	B = 0
	aj = m.G0
	C = 16
	g = aj - C
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	D = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ak = 25372704
	al = m.G0
	h = al - C
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E == D {
		goto k
	}
	f = E
l:
	switch f {
	case 0, 9, 10, 11:
		goto m
	case 1:
		goto n
	case 2, 3, 4:
		k = 0
		l = f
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
		G = f
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bg = m.G0
	o = bg - 1056
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8579281
	A = o + 32
	m.StepsLeft = b - 1
	Fn3720(m, A, 8452071, o+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, bh, 8631474, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = A
	base.Wasm_trap_unreachable()
	for {
	}
t:
	be = m.G0
	n = be - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8579281
	z = n + 32
	m.StepsLeft = b - 1
	Fn3720(m, z, 8452071, n+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, bf, 8631474, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
u:
	if e == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = base.I64_extend_i32_u(T) | -498216206336
	c = *(*int32)(unsafe.Add(a, uint32(T&-1048576)))
	if c == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if U != e {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+192))
	switch az {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aC != 1 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if aD != 0 {
		goto c
	}
	if U != 0 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	aF = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aF) < uint32(aG) {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if aH == 0 {
		goto A
	}
B:
	i = *(*int32)(unsafe.Add(a, uint32(c)+256))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+144))
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+968))
	if aL == 3 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+204))
	if aM != 99 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	u = aO - 1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(Z) <= uint32(u) {
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+u<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ - -1048576
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	aS = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(v)+1260)), base.Ui32(int32(1))))
	aT = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+1276)), uint32(aT))
	m.StepsLeft = b - 1
	Fn7353(m, v)
	a = m.M
	b = m.StepsLeft
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = base.I64_extend_i32_u(aa) | -489626271744
	d = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if d == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ab != e {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if 2 <= uint32(q) {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ac = aV + q
	if ac == 0 {
		goto d
	}
	w = ac
E:
	ad = base.B2i32(q != 0)
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ad
	ae = 2
	if uint32(w) <= uint32(ae) {
		goto F
	}
	af = w
G:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = af - ad
	goto b
a:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	if I == H {
		s = H
		goto g
	}
	J = 0
	an = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if an == J {
		s = J
		goto g
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if ao&128 != 0 {
		goto H
	}
	K = 1
I:
	s = K
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	L = Fn5881(m, l0, ak, ap, aq, k, ar)
	a = m.M
	b = m.StepsLeft
	N = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	if L != 0 {
		goto J
	}
	R = O
	S = N
	e = B
K:
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	m.G0 = h + 16
	goto u
o:
	k = 2
	l = f
	goto a
f:
	k = 16
	l = G
	goto a
k:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if 16 < uint32(F) {
		G = 25
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[13]))))
	f = am
	goto l
r:
	k = 12
	l = f
	goto a
q:
	k = 8
	l = f
	goto a
n:
	k = 7
	l = f
	goto a
p:
	k = 6
	l = f
	goto a
m:
	k = 4
	l = f
	goto a
H:
	K = 2
	goto I
J:
	P = 1
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if as != 0 {
		p = P
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	if Q == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if at == 0 {
		goto h
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if au&16 == 0 {
		p = P
		goto e
	}
h:
	if r == 0 {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	p = av & 1
e:
	m.StepsLeft = b - 1
	aw = Fn1633(m, l0, (l+s)&255, p, h+12, r)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = ay
	S = ax
	e = aw
	goto K
L:
	p = 0
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	V = 1
	if uint32(t) <= uint32(V) {
		goto M
	}
	W = t
N:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = W
	goto c
w:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+196))
	t = aB
	goto i
x:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+196))
	t = aA + 1
	goto i
M:
	W = V
	goto N
y:
	m.StepsLeft = b - 1
	aE = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto t
	}
	goto z
A:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(X)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+252))
	aJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aI)+2284)), base.Ui32(X)))
	goto B
C:
	m.StepsLeft = b - 1
	Fn10874(m, u, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aW != 1 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if aX != 0 {
		goto b
	}
	if ab != 0 {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = e
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aZ) < uint32(a0) {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if a1 == 0 {
		goto Q
	}
R:
	j = *(*int32)(unsafe.Add(a, uint32(d)+256))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+144))
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+968))
	if a5 == 3 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+204))
	if a6 != 99 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	x = a8 - 1
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(ai) <= uint32(x) {
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+x<<2)))
	*(*int32)(unsafe.Add(a, uint32(j)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(j))) = ba - -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	y = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	bc = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(y)+1260)), base.Ui32(int32(1))))
	bd = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+1276)), uint32(bd))
	m.StepsLeft = b - 1
	Fn7353(m, y)
	a = m.M
	b = m.StepsLeft
j:
	goto b
D:
	if q != 2 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+196))
	w = aU + 2
	goto E
F:
	af = ae
	goto G
O:
	m.StepsLeft = b - 1
	aY = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto s
	}
	goto P
Q:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(ag)
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+252))
	a3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(a2)+2284)), base.Ui32(ag)))
	goto R
S:
	m.StepsLeft = b - 1
	Fn10874(m, x, ai)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y int64
	var g, p, z, S, q, d, k, T, r, U, V, W, X, Y, Z, aa int32
	var ab, ac, A, ad, s, B, ae, C, af, ag, ah, e, ai, l, aj, D int32
	var E, t, h, F, ak, al, n, c, u, o, G, v, am, an, ao, ap int32
	var aq, ar, as, at, au, av, H, w, I, i, aw, ax, f, J, j, ay int32
	var az, K, aA, aB, aC, L, aD, aE, aF, aG, aH, aI, aJ, aK, N, O int32
	var P, aL, aM, aN, aO, aP, Q, aQ, R, aR, aS, aT int32
	_, _, _, _, _, _ = ag, ah, aO, aP, aS, aT
	x = *(*int64)(unsafe.Add(a, uint32(l2+24)))
	if x&-4294967296 == -523986010112 {
		goto d
	}
	g = base.I32_wrap_i64(x)
	if g == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z != 0 {
		goto h
	}
	s = p
i:
	if s != 4 {
		goto j
	}
k:
	B = l2 & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	if ae == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
d:
	y = *(*int64)(unsafe.Add(a, uint32(l2+32)))
	if y&-4294967296 == -523986010112 {
		goto e
	}
	e = base.I32_wrap_i64(y)
	if e == 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if ai == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l == 0 {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	D = 32 - aj
	E = int32(1) << (uint(D) % 32)
	t = l
	h = l + E<<2
	F = E
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 2 <= uint32(ak) {
		goto o
	}
p:
	N = F - 1
	if N != 0 {
		t = t + 4
		h = h + 12
		F = N
		goto n
	}
	O = int32(16) << (uint(D) % 32)
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL+160)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if aN == 5 {
		goto q
	}
r:
	aP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(P)+48)), base.Ui32(O)))
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
f:
	Q = l2 & -1048576
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aQ == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b
	return
h:
	S = m.G1
	q = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
		goto b
	}
	k = d & -1048576
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+32))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if U == 0 {
		goto b
	}
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(V)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if W == 1 {
		goto v
	}
w:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aa, d, ac)
	a = m.M
	b = m.StepsLeft
b:
	A = q + 4
	if uint32(A) < uint32(p+z<<2) {
		q = A
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	s = ad
	goto i
v:
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(S+172)))
	if Y != Z {
		goto b
	}
	goto w
j:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(B)+32))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if af == 5 {
		goto x
	}
y:
	ah = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+48)), base.Ui32(int32(12))))
	goto m
x:
	ag = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+56)), base.Ui32(int32(12))))
	goto y
o:
	al = m.G0
	n = al - 16
	m.G0 = n
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c == 0 {
		goto a
	}
	u = h + 4
	o = c & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G == 0 {
		goto z
	}
	i = G
A:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if aw != 1 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if u == ax {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1413(m, i+128, n+12)
	a = m.M
	b = m.StepsLeft
a:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	switch f & 7 {
	case 0, 4:
		goto C
	default:
	}
c:
	m.G0 = n + 16
	goto p
z:
	v = *(*int32)(unsafe.Add(a, uint32(o)+32))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if am == 0 {
		goto a
	}
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(an)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		w = c
		goto g
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if ao == 1 {
		goto D
	}
E:
	at = *(*int32)(unsafe.Add(a, uint32(v)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, at, c, av)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H == 0 {
		goto a
	}
	w = H
g:
	I = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if I == 0 {
		goto a
	}
	i = I
	goto A
D:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar+172)))
	if aq != as {
		w = c
		goto g
	}
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = 0
	goto a
C:
	J = f & -8
	j = f & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if ay == 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(J-8)))
	K = az & -4
G:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+8))))
	if aB == 0 {
		goto c
	}
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(aC)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if aD == 1 {
		goto H
	}
I:
	aI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aI, J, aK)
	a = m.M
	b = m.StepsLeft
	goto c
F:
	K = j + 32
	goto G
H:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG+172)))
	if aF != aH {
		goto c
	}
	goto I
q:
	aO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(P)+56)), base.Ui32(O)))
	goto r
s:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aR == 5 {
		goto J
	}
K:
	aT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(R)+48)), base.Ui32(int32(40))))
	goto t
J:
	aS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(R)+56)), base.Ui32(int32(40))))
	goto K
}
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ah, c, x, ai, o, I, y, J, K, aj, L, ak, al, e, am int32
	var i, f, h, d, k, an, l, ao, n, ap, p, aq, q, N, r, z int32
	var O, P, s, A, ar, B, t, C, D, g, as, E, at, au, F, Q int32
	var R, S, T, U, av, aw, V, W, ax, X, G, Y, Z, aa, ab, ac int32
	var ay, az, ad, ae, j, af, ag, aA, H, aB, u, aC, aD, v, aE int32
	_ = ar
	w = 0
	ah = m.G0
	c = ah - 32
	m.G0 = c
	m.StepsLeft = b - 1
	x = Fn1755(m, l0, l2, w, l4)
	a = m.M
	b = m.StepsLeft
	if x == -1 {
		H = w
		goto b
	}
	m.StepsLeft = b - 1
	ai = Fn1756(m, l0, x, l3)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		H = w
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o&-268435456 == 268435456 {
		goto f
	}
	e = I
g:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	i = e + 88
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(i)+532))
	d = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(h) < uint32(d) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10874(m, h, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = m.G0
	v = aD - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	m.StepsLeft = b - 1
	aE = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aE
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aB = m.G0
	u = aB - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(u))) = y
	m.StepsLeft = b - 1
	aC = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aC
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return H
f:
	y = o & 268435455
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+276))
	if uint32(K) <= uint32(y) {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)+272))
	L = *(*int32)(unsafe.Add(a, uint32(aj+y<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ak | 6
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = al
	goto g
d:
	as = *(*int32)(unsafe.Add(a, uint32(e)+616))
	E = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if am == 0 {
		goto j
	}
	if uint32(E) <= uint32(g) {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+92)))
	X = *(*int32)(unsafe.Add(a, uint32(ax+g<<2)))
	m.StepsLeft = b - 1
	G = Fn3281(m, e+24, g, f, X, f-X, e+1040)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto k
	}
	ab = 1073741823
	if uint32(G-ab) < 3221225472 {
		j = ab
		goto a
	}
	ac = 1073741823
	ay = *(*int32)(unsafe.Add(a, uint32(e)+28))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+52))
	ad = az + G
	if uint32(ac) <= uint32(ad) {
		goto l
	}
	ae = ad
m:
	j = ae
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + as
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if l4 != 0 {
		goto n
	}
	af = 2
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(af)
	ag = c + 28
	m.StepsLeft = b - 1
	aA = Fn1757(m, l0+96, ag, ag, c)
	a = m.M
	b = m.StepsLeft
	H = aA
	goto b
p:
	m.StepsLeft = b - 1
	Fn10874(m, s, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn10874(m, p, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn10874(m, n, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn10874(m, l, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(k+h<<2)))
	if uint32(an) <= uint32(f) {
		goto t
	}
	q = 0
u:
	N = d - 2
	if uint32(N) <= uint32(q) {
		goto v
	}
	r = q
	z = N
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = int32(uint32(z-r)>>(uint(O)%32)) + r
	s = P + O
	if uint32(d) <= uint32(s) {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(k+s<<2)))
	ar = base.B2i32(uint32(f) < uint32(A))
	if uint32(f) < uint32(A) {
		goto x
	}
	B = z
y:
	if uint32(f) < uint32(A) {
		goto z
	}
	t = s
A:
	if uint32(t) < uint32(B) {
		r = t
		z = B
		goto w
	}
	C = t
B:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = C
	D = C
e:
	g = D
	goto d
t:
	l = h + 1
	if uint32(d) <= uint32(l) {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	if uint32(f) < uint32(ao) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = l
	n = h + 2
	if uint32(d) <= uint32(n) {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	if uint32(f) < uint32(ap) {
		D = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = n
	p = h + 3
	if uint32(d) <= uint32(p) {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k+p<<2)))
	if uint32(f) < uint32(aq) {
		D = n
		goto e
	}
	q = p
	goto u
C:
	g = h
	goto d
v:
	C = q
	goto B
x:
	B = P
	goto y
z:
	t = r
	goto A
j:
	if uint32(E) <= uint32(g) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+92))
	au = *(*int32)(unsafe.Add(a, uint32(at+g<<2)))
	F = f - au
	if g != 0 {
		goto D
	}
	T = 1073741823
	if uint32(F-T) < 3221225472 {
		j = T
		goto a
	}
	U = 1073741823
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+52))
	V = aw + F
	if uint32(U) <= uint32(V) {
		goto E
	}
	W = V
F:
	j = W
	goto a
D:
	Q = 1073741823
	R = F + 1
	if uint32(Q) <= uint32(R) {
		goto G
	}
	S = R
H:
	j = S
	goto a
G:
	S = Q
	goto H
E:
	W = U
	goto F
k:
	Y = 1073741823
	Z = G + 1
	if uint32(Y) <= uint32(Z) {
		goto I
	}
	aa = Z
J:
	j = aa
	goto a
I:
	aa = Y
	goto J
l:
	ae = ac
	goto m
n:
	af = 1
	goto o
}
func Fn2010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var K, s, c, L, t, d, u, v, g, w, N, e, O, h, x, P int32
	var Q, y, z, R, o, i, S, j, p, T, U, A, B, C, D, V int32
	var q, k, W, l, r, X, Y, E, F, G, Z, f, aa, n, H, ab int32
	var ac, I, J int32
	K = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s&64 != 0 {
		goto d
	}
	c = K
e:
	L = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	if t&64 != 0 {
		goto f
	}
	d = L
g:
	u = 1024
	v = s & u
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if t&u != 0 {
		goto h
	}
	if v != 0 {
		goto i
	}
	G = 1
	Z = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	f = d + l2<<(uint(G)%32)
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if Z == aa {
		goto k
	}
b:
	I = f - 2
	if uint32(d) <= uint32(I) {
		f = I
		goto j
	}
a:
	m.StepsLeft = a
	return -1
d:
	c = l1 + 8
	goto e
f:
	d = l0 + 8
	goto g
c:
	m.StepsLeft = a
	return (J - d) >> 1
h:
	w = l2 + d
	if v != 0 {
		goto l
	}
	z = 1
	R = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	o = l2 + d + z
	i = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if S == R {
		goto n
	}
o:
	A = 1
	B = i - A
	if uint32(d) <= uint32(B) {
		o = o - A
		i = B
		goto m
	}
	goto a
l:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	e = w
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if N == O {
		goto q
	}
r:
	y = e - 1
	if uint32(d) <= uint32(y) {
		e = y
		goto p
	}
	goto a
q:
	h = 1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = h + c
	if uint32(g+c) <= uint32(x) {
		goto t
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(h+e))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if P == Q {
		h = h + 1
		goto s
	}
	goto r
t:
	m.StepsLeft = a
	return e - d
n:
	j = c + 2
	p = o
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c+g<<(uint(z)%32)) <= uint32(j) {
		goto v
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	U = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if T == U {
		j = j + 2
		p = p + 1
		goto u
	}
	goto o
v:
	m.StepsLeft = a
	return i - d
i:
	C = 1
	D = d + l2<<(uint(C)%32)
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	q = D + 2
	k = D
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	if V == W {
		goto x
	}
y:
	E = 2
	F = k - E
	if uint32(d) <= uint32(F) {
		q = q - E
		k = F
		goto w
	}
	goto a
x:
	l = c + C
	r = q
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g+c) <= uint32(l) {
		J = k
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	Y = int32(*(*uint16)(unsafe.Add(b, uint32(r))))
	if X == Y {
		l = l + 1
		r = r + 2
		goto z
	}
	goto y
k:
	n = 2
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = n + c
	if uint32(c+g<<(uint(G)%32)) <= uint32(H) {
		J = f
		goto c
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(n+f))))
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(H))))
	if ab == ac {
		n = n + 2
		goto A
	}
	goto b
	goto b
}
func Fn2205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, T, U, w, j, g, V, W, x, k, e, y, f, l, z, A int32
	var X, Y, B, n, o, C, p, c, Z, D, q, E, aa, F, r, G int32
	var H, h, I, ab, s, t, J, ac, K, L, u, N, O, P, i, ad int32
	var ae, Q, R, v, S int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d != 0 {
		base.MemoryCopy(m, l1, l0+1, d)
	} else {
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T != 0 {
		U = 45
		*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(U)
		w = d + 1
		j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
		if j != 0 {
			base.MemoryCopy(m, l1+w, l0+10, j)
		} else {
		}
		g = w + j
	} else {
		g = d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if V != 0 {
		W = 45
		*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(W)
		x = g + 1
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
		if k != 0 {
			base.MemoryCopy(m, l1+x, l0+15, k)
		} else {
		}
		e = x + k
	} else {
		e = g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		h = e
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		l = 9
		z = y * l
		A = z - l
		X = base.I32_div_u_s(A, l)
		if X&1 != 0 {
			o = e
			C = f
		} else {
			Y = 45
			*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(Y)
			B = e + 1
			n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			if n != 0 {
				base.MemoryCopy(m, l1+B, f+1, n)
			} else {
			}
			o = n + B
			C = f + 9
		}
		if uint32(A) < 9 {
			h = o
		} else {
			p = o
			c = C
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				Z = 45
				*(*uint8)(unsafe.Add(a, uint32(l1+p))) = uint8(Z)
				D = p + 1
				q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				if q != 0 {
					base.MemoryCopy(m, l1+D, c+1, q)
				} else {
				}
				E = q + D
				aa = 45
				*(*uint8)(unsafe.Add(a, uint32(l1+E))) = uint8(aa)
				F = E + 1
				r = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
				if r != 0 {
					base.MemoryCopy(m, l1+F, c+10, r)
				} else {
				}
				G = r + F
				H = c + 18
				if H != f+z {
					p = G
					c = H
					continue
				}
				break
				break
			}
			h = G
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if I != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		s = h
		t = ab
		J = I << 2
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ac = 45
			*(*uint8)(unsafe.Add(a, uint32(l1+s))) = uint8(ac)
			K = s + 1
			L = *(*int32)(unsafe.Add(a, uint32(t)))
			m.StepsLeft = b - 1
			u = Fn1018(m, L)
			a = m.M
			b = m.StepsLeft
			if u != 0 {
				base.MemoryCopy(m, l1+K, L, u)
			} else {
			}
			N = 4
			O = K + u
			P = J - N
			if P != 0 {
				s = O
				t = t + N
				J = P
				continue
			}
			break
			break
		}
		i = O
	} else {
		i = h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ad != 0 {
		ae = 45
		*(*uint8)(unsafe.Add(a, uint32(l1+i))) = uint8(ae)
		Q = i + 1
		R = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		m.StepsLeft = b - 1
		v = Fn1018(m, R)
		a = m.M
		b = m.StepsLeft
		if v != 0 {
			base.MemoryCopy(m, l1+Q, R, v)
		} else {
		}
		S = v + Q
	} else {
		S = i
	}
	m.StepsLeft = b
	return S
}
func Fn2250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, ah, r, ai, aj, ak, al, am, h int64
	var i, e, an, A, w, ao, ap, aq, g, B, p, C, s, ar, D, as int32
	var at, au, j, av, aw, ax, ay, E, t, az, F, G, H, aA, aB, aC int32
	var aD, d, u, aE, c, I, J, K, aF, f, L, N, O, aG, P, Q int32
	var R, v, aH, aI, aJ, x, aK, S, T, aL, aM, U, V, W, k, l int32
	var q, n, aN, aO, aP, X, aQ, aR, aS, Y, Z, aa, aT, ab, ac, ad int32
	var ae, af, ag, aU, y, aV int32
	_, _, _ = az, aG, aK
	o = 0
	i = m.G0
	e = i + -64
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < an {
		h = o
		goto a
	}
	if 12 <= uint32(l2) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if A != 0 {
		j = A
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	ao = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[14])))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[15]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))))
	m.StepsLeft = b - 1
	g = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return h
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	h = o
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	h = o
	goto a
c:
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < av {
		h = o
		goto a
	}
	if l3 != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+228))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32, int32, int32))(m, i+-40, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = *(*int64)(unsafe.Add(a, uint32(e)+24))
	d = l2 + 1
	u = 0
	aE = m.G0
	c = aE - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 3
	I = 12
	if I <= d {
		goto i
	}
	J = d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = J<<2 + 8576803
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ai
	K = 1
	m.StepsLeft = b - 1
	Fn361(m, c+72, c+48, l1, c+40, K, j)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if aF != K {
		k = u
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if f == 0 {
		k = u
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn365(m, f)
	a = m.M
	b = m.StepsLeft
	if L == d {
		goto k
	}
	N = base.I32_wrap_i64(int64(uint64(r) >> 32))
	O = base.I32_wrap_i64(r)
	if d < L {
		goto l
	}
	m.StepsLeft = b - 1
	aJ = Fn364(m, f)
	a = m.M
	b = m.StepsLeft
	if aJ != 13 {
		V = f
		W = u
		goto m
	}
	x = f
d:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	aK = base.B2i32(1 < d)
	if 1 < d {
		goto n
	}
	S = 3
o:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	if 1 < d {
		goto p
	}
	T = 48
q:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d<<2 + T + 8576803
	al = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	m.StepsLeft = b - 1
	Fn361(m, c+72, c+16, l1, c+8, 1, j)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if aM != 0 {
		goto r
	}
	U = 0
s:
	V = x
	W = U
m:
	m.StepsLeft = b - 1
	Fn358(m, V)
	a = m.M
	b = m.StepsLeft
	k = W
b:
	m.G0 = c + 80
	l = k
t:
	if l != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	h = o
	goto a
w:
	if p == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = p
	if s == 0 {
		j = p
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	D = 1
	as = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ar))), base.Ui32(D)))
	if as == D {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	j = au
	goto c
z:
	C = 4
	m.StepsLeft = b - 1
	Fn193(m, C, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ao
	B = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	m.StepsLeft = b - 1
	p = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if p == B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	goto w
x:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn349(m, at)
	a = m.M
	b = m.StepsLeft
	goto y
u:
	m.StepsLeft = b - 1
	q = Fn366(m, l)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if q != 0 {
		goto A
	}
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+16))
	X = 1
	aQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aP))), base.Ui32(X)))
	if aQ == X {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	aS = base.I32_rem_s(n, int32(100))
	if aS != 0 {
		goto E
	}
	Y = 15
F:
	if Y&n != 0 {
		goto G
	}
	Z = 25390916
H:
	aa = 4
	aT = *(*int32)(unsafe.Add(a, uint32(aN<<2+Z-aa)))
	ab = n - 1969
	ac = base.I32_div_s(ab, aa)
	ad = n - 1601
	ae = 400
	af = base.I32_div_s(ad, ae)
	ag = n - 1901
	aU = base.I32_div_s(ag, int32(-100))
	y = 31
	aV = base.I32_rem_s(ag, int32(100))
	h = base.I64_extend_i32_s(aT + (aO + (ac + (af + n*365 + aU)) + (ad-af*ae)>>(uint(y)%32) + int32(uint32(aV)>>(uint(y)%32)) + (ab-ac<<2)>>(uint(y)%32)) + 1721536)
	goto a
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+228))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32, int32))(m, i+-32, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if aw != 0 {
		goto I
	}
	E = 0
J:
	t = l2 + E + 1
	az = base.B2i32(13 < uint32(t))
	if 13 < uint32(t) {
		goto K
	}
	F = 3
L:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = F
	G = t << 2
	if 13 < uint32(t) {
		goto M
	}
	H = G
N:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = H + 8576803
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = z
	ah = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ah
	m.StepsLeft = b - 1
	Fn361(m, i+-8, i+-48, l1, i+-56, 1, j)
	a = m.M
	b = m.StepsLeft
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	if aA == 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+56))
	l = aB
	goto t
I:
	E = 13
	goto J
K:
	F = 4
	goto L
M:
	H = G - 52
	goto N
i:
	J = I
	goto j
k:
	k = f
	goto b
l:
	if d < 3 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	aG = base.B2i32(14 < uint32(d))
	if 14 < uint32(d) {
		goto P
	}
	P = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P
	if 14 < uint32(d) {
		goto R
	}
	Q = -4
S:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d<<2 + Q + 8576803
	aj = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak
	R = 1
	m.StepsLeft = b - 1
	Fn361(m, c+72, c+32, l1, c+24, R, j)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	m.StepsLeft = b - 1
	Fn358(m, f)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(v == 0)|base.B2i32(aH != R) != 0 {
		k = u
		goto b
	}
	m.StepsLeft = b - 1
	aI = Fn365(m, v)
	a = m.M
	b = m.StepsLeft
	if aI != d {
		x = v
		goto d
	}
	k = v
	goto b
O:
	x = f
	goto d
P:
	P = 4
	goto Q
R:
	Q = -56
	goto S
n:
	S = 4
	goto o
p:
	T = -4
	goto q
r:
	U = aL
	goto s
A:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	Fn349(m, aR)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	Y = 3
	goto F
G:
	Z = 25390864
	goto H
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, T, U, V, W, u, i, X, Y, Z, e, v, f, w, g int32
	var aa, x, ab, ac, ad, j, ae, y, af, d, ag, k, l, z, n, o int32
	var ah, ai, aj, A, p, ak, B, h, C, al, am, an, D, E, ao, F int32
	var ap, G, aq, q, ar, as, r, s, H, I, J, t, at, K, L, N int32
	var O, P, au, Q, av, aw int32
	var R int64
	S = m.G0
	c = S - 48
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < T {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+156)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+157)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if u != 0 {
		j = u
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	X = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[14])))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))))
	m.StepsLeft = b - 1
	e = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag <= 0 {
		goto h
	}
i:
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = 1
	av = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(au))), base.Ui32(Q)))
	if av == Q {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto a
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ae {
		goto a
	}
	y = 1
	m.StepsLeft = b - 1
	Fn362(m, c+4, W, (U+y)&255, V, j)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af != y {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto g
	}
	goto c
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = f
	if g == 0 {
		j = f
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	x = 1
	ab = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa))), base.Ui32(x)))
	if ab == x {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	j = ad
	goto b
o:
	w = 4
	m.StepsLeft = b - 1
	Fn193(m, w, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	m.StepsLeft = b - 1
	f = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if f == v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn349(m, ac)
	a = m.M
	b = m.StepsLeft
	goto n
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	R = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = R
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1178
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1179
	l = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	m.StepsLeft = b - 1
	Fn363(m, d, c+4)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = int32(*(*int8)(unsafe.Add(a, uint32(c)+43)))
	if n < k {
		goto p
	}
	o = l
q:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if n < 0 {
		goto r
	}
	A = n
s:
	m.StepsLeft = b - 1
	p = Fn11149(m, d, 20)
	a = m.M
	b = m.StepsLeft
	ak = m.G0
	B = 16
	h = ak - B
	m.G0 = h
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C+9))))
	m.StepsLeft = b - 1
	Fn347(m, h+3, al, am, d)
	a = m.M
	b = m.StepsLeft
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	m.G0 = h + B
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if E != ao {
		goto d
	}
	F = 9
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D+F))))
	G = int32(1) << (uint(E) % 32)
	if G&63669 != 0 {
		q = F
		goto e
	}
	if G&1610 != 0 {
		goto t
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ap != aq {
		goto d
	}
	q = 13
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	m.StepsLeft = b - 1
	as = Fn355(m, d)
	a = m.M
	b = m.StepsLeft
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = p
	s = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = an - r
	*(*uint16)(unsafe.Add(a, uint32(l0)+122)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = as
	H = 48
	I = 255
	if 3 < uint32(A) {
		goto u
	}
	J = 0
v:
	t = (ai-H)&I*10 + (ah-H)&I + J
	at = base.B2i32(13 < uint32(t))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = at
	if 13 < uint32(t) {
		goto w
	}
	K = -1
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K + t
	L = p + 2636
	N = 60
	O = base.I32_div_s(L, N)
	P = (L-O*N)>>31 + O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + P*-60 + 2637
	goto i
p:
	o = z
	goto q
r:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	A = aj
	goto s
d:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525204)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	q = 13
	goto e
u:
	J = 13
	goto v
w:
	K = -14
	goto x
j:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn349(m, aw)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn2318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, x, b, y, z, l, A, d, h, n, o, p, q, i, r, f int32
	var s, B, t, C, D, u, E, F, G, j, v, H, I, J, K int32
	var L, N, g, O, e, w, P int64
	k = 0
	x = m.G0
	b = x - 144
	m.G0 = b
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(L)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if l1 == 1 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(N)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 24
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	if uint32(l1) <= 2 {
		goto b
	}
	l = b + 12
	g = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if g&-4294967296 == -541165879296 {
		goto f
	}
	if 18446743528248705024 <= uint64(g) {
		goto g
	}
	e = g
h:
	d = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	if base.B2i32(uint32(d) < 1023)|base.B2i32(1106 < uint32(d)) != 0 {
		f = k
		goto a
	}
	h = (d - 1023) & 65535
	n = 52
	if 1076 <= uint32(d) {
		goto i
	}
	w = int64(uint64(e) >> (uint(base.I64_extend_i32_u(n-h)) % 64))
j:
	o = base.I32_wrap_i64(w)
	p = 1
	q = p << (uint(h) % 32)
	if uint32(d) < 1055 {
		goto k
	}
	i = o
l:
	if e < 0 {
		goto m
	}
	r = i
n:
	f = r
a:
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	s = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	m.StepsLeft = c - 1
	B = Fn2319(m, l0, b+24, l, f, b+40)
	a = m.M
	c = m.StepsLeft
	switch B + 1 {
	case 0:
		j = 0
		goto c
	case 1:
		goto o
	default:
	}
	t = 36
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + t
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = 40
	P = *(*int64)(unsafe.Add(a, uint32(D+u)))
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b + 28
	m.StepsLeft = c - 1
	E = Fn2278(m, l0, b+t, l, b+u, l2)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	j = E
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s != v {
		goto p
	}
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	m.G0 = b + 144
	m.StepsLeft = c
	return j
b:
	goto e
f:
	f = base.I32_wrap_i64(g)
	goto a
g:
	m.StepsLeft = c - 1
	A = Fn1672(m, l0, l2+32, b+40)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		f = k
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+40))
	e = O
	goto h
i:
	w = e << (uint(base.I64_extend_i32_u(h-n)) % 64)
	goto j
k:
	i = int32(int64(o&(q-p)) + int64(q))
	goto l
m:
	r = 0 - i
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -532575944704
	j = 1
	goto c
p:
	m.StepsLeft = c - 1
	Fn1062(m, v)
	a = m.M
	c = m.StepsLeft
	goto q
}
func Fn2424(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, i, j, A, ag, B, ah, k, p, C, D, e, ai, E, aj, f int32
	var ak, F, al, d, q, l, G, r, am, an, ao, ap, aq, ar, as, at int32
	var au, av, H, s, I, g, aw, ax, c, ay, h, J, t, K, n, L int32
	var N, O, P, u, Q, R, S, az, T, U, V, W, X, v, w, x int32
	var Y, aA, Z, aa, ab, y, z, ac, aB, aC, ad, ae, aD, aE, o, aF int32
	_ = aF
	af = m.G0
	i = af - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25394624
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	switch e {
	case 0, 8:
		goto b
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = ai + 996
	if e&1048575 == 0 {
		goto h
	}
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e&-1048576|int32(uint32(e)>>17)&4)+192))))
	if int32(uint32(aj)>>(uint(int32(uint32(e)>>14))%32))&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3417(m, E, e)
	a = m.M
	b = m.StepsLeft
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = ak + 996
	if f&1048575 == 0 {
		goto i
	}
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f&-1048576|int32(uint32(f)>>17)&4)+192))))
	if int32(uint32(al)>>(uint(int32(uint32(f)>>14))%32))&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3417(m, F, f)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25394716
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto a
	}
	q = l0 + 12
	l = d & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G == 0 {
		goto j
	}
	g = G
k:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if aw != 1 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if q == ax {
		goto l
	}
	c = g + 128
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ay == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = -2
	t = *(*int32)(unsafe.Add(a, uint32(i+12)))
	K = t * -480352335
	if uint32(K) <= 1 {
		goto m
	}
	n = K & J
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	N = int32(uint32(n) >> (uint(L) % 32))
	O = N << 2
	P = h + O
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	if u == 0 {
		goto a
	}
	Q = 32 - L
	if h != 0 {
		goto o
	}
	R = 0
p:
	S = h + R<<2
	if n == u&-2 {
		goto q
	}
r:
	T = -1
	U = int32(int64(T<<(uint(Q)%32)) ^ int64(T))
	V = U & (N + 1)
	W = h + V<<2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 0 {
		goto a
	}
	v = 2
	w = X
	x = V
	Y = W
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == w&-2 {
		goto t
	}
u:
	Z = (v + x) & U
	aa = h + Z<<2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		v = v + 1
		w = ab
		x = Z
		Y = aa
		goto s
	}
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return l0
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(A)+1740))
	if ag == l0 {
		goto v
	}
	k = j
w:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = -2
	D = 1
	*(*int32)(unsafe.Add(a, uint32(p&C)+4)) = p&D | k
	*(*int32)(unsafe.Add(a, uint32(k&C)+8)) = p | k&D
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto g
v:
	if j&1 != 0 {
		goto x
	}
	B = j & -2
y:
	*(*int32)(unsafe.Add(a, uint32(A)+1740)) = B
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = ah
	goto w
x:
	B = 0
	goto y
h:
	m.StepsLeft = b - 1
	Fn3416(m, E, e)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	m.StepsLeft = b - 1
	Fn3416(m, F, f)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(l)+32))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if am == 0 {
		goto a
	}
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(an)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		s = d
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ao == 1 {
		goto z
	}
A:
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, at, d, av)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H == 0 {
		goto a
	}
	s = H
d:
	I = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if I == 0 {
		goto a
	}
	g = I
	goto k
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar+172)))
	if aq != as {
		s = d
		goto d
	}
	goto A
l:
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = 0
	goto a
m:
	n = J
	goto n
o:
	R = int32(1) << (uint(Q) % 32)
	goto p
e:
	if uint32(y) < 2 {
		goto a
	}
	if y&1 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
C:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = 1
	ae = aC - ad
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE != 0 {
		goto D
	}
	o = 0
E:
	if base.B2i32(uint32(o) < 5)|base.B2i32(uint32(int32(uint32(o)>>2)) < uint32(ae)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn1135(m, c, int32(uint32(o)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(O+S)))
	if az == t {
		y = u
		z = P
		goto e
	}
	goto r
t:
	aA = *(*int32)(unsafe.Add(a, uint32(S+x<<2)))
	if aA == t {
		y = w
		z = Y
		goto e
	}
	goto u
B:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB + ac
	goto C
D:
	o = ad << (uint(32-aD) % 32)
	goto E
}
func Fn2480(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, b, u, v, n, w, d, x, e, o, f, y, g, p, q, z int32
	var A, h, B, C, i, D, j, r, k, E, l, s, F, G int32
	t = m.G0
	b = t - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= u {
		goto a
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8595008
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	n = b + 16
	m.StepsLeft = c - 1
	w = Fn6741(m, l0, n)
	a = m.M
	c = m.StepsLeft
	if w != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	i = l0 + 1104
	D = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if i == D {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	k = l0 + 1128
	E = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if k == E {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	d = l0 + 1104
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if d == x {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	f = l0 + 1128
	y = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if f == y {
		goto l
	}
m:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = q
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25511640
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = *(*int32)(unsafe.Add(a, uint32(A)+584))
	if h == q {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = c - 1
	m.T0[C].(func(*base.Module, int32, int32, int32))(m, h, z+72, b+24)
	a = m.M
	c = m.StepsLeft
	goto e
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = e + 3936
	o = *(*int32)(unsafe.Add(a, uint32(e)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+3940)) = d
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = g + 3816
	p = *(*int32)(unsafe.Add(a, uint32(g)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+3820)) = f
	goto m
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = j + 3936
	r = *(*int32)(unsafe.Add(a, uint32(j)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = r
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+3940)) = i
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = l + 3816
	s = *(*int32)(unsafe.Add(a, uint32(l)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+3820)) = k
	goto i
}
func Fn2526(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, s, aO, O, e, t, l, P, u, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, Q, v, R, h, aZ, a0, c, a1, i, S, w, T int32
	var n, U, V, W, X, x, Y, Z, aa, a2, ab, ac, ad, ae, af, y int32
	var z, A, ag, a3, ah, ai, aj, B, C, ak, a4, a5, al, am, a6, a7 int32
	var o, a8, a9, an, ao, f, D, p, ap, E, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, aq, F, ar, j, bk, bl, d, bm, k, as, G, at int32
	var q, au, av, aw, ax, H, ay, az, aA, bn, aB, aC, aD, aE, aF, I int32
	var J, K, aG, bo, aH, aI, aJ, L, N, aK, bp, bq, aL, aM, br, bs int32
	var r, bt, bu int32
	_, _ = a8, bt
	aN = m.G0
	g = aN - 16
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aO&1 != 0 {
		goto g
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if f == an {
		goto a
	}
	D = ao + 4
	p = f & -1048576
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if ap == 0 {
		goto h
	}
	j = ap
i:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if bk != 1 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if D == bl {
		goto j
	}
	d = j + 128
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bm == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = -2
	G = *(*int32)(unsafe.Add(a, uint32(g+12)))
	at = G * -480352335
	if uint32(at) <= 1 {
		goto k
	}
	q = at & as
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	av = int32(uint32(q) >> (uint(au) % 32))
	aw = av << 2
	ax = k + aw
	H = *(*int32)(unsafe.Add(a, uint32(ax)))
	if H == 0 {
		goto a
	}
	ay = 32 - au
	if k != 0 {
		goto m
	}
	az = 0
n:
	aA = k + az<<2
	if q == H&-2 {
		goto o
	}
p:
	aB = -1
	aC = int32(int64(aB<<(uint(ay)%32)) ^ int64(aB))
	aD = aC & (av + 1)
	aE = k + aD<<2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 0 {
		goto a
	}
	I = 2
	J = aF
	K = aD
	aG = aE
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == J&-2 {
		goto r
	}
s:
	aH = (I + K) & aC
	aI = k + aH<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 0 {
		I = I + 1
		J = aJ
		K = aH
		aG = aI
		goto q
	}
a:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu - 1
	m.G0 = g + 16
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if e == 0 {
		goto b
	}
	t = O + 4
	l = e & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if P == 0 {
		goto t
	}
	h = P
u:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if aZ != 1 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if t == a0 {
		goto v
	}
	c = h + 128
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = -2
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	T = w * -480352335
	if uint32(T) <= 1 {
		goto w
	}
	n = T & S
x:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = int32(uint32(n) >> (uint(U) % 32))
	W = V << 2
	X = i + W
	x = *(*int32)(unsafe.Add(a, uint32(X)))
	if x == 0 {
		goto b
	}
	Y = 32 - U
	if i != 0 {
		goto y
	}
	Z = 0
z:
	aa = i + Z<<2
	if n == x&-2 {
		goto A
	}
B:
	ab = -1
	ac = int32(int64(ab<<(uint(Y)%32)) ^ int64(ab))
	ad = ac & (V + 1)
	ae = i + ad<<2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		goto b
	}
	y = 2
	z = af
	A = ad
	ag = ae
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == z&-2 {
		goto D
	}
E:
	ah = (y + A) & ac
	ai = i + ah<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		y = y + 1
		z = aj
		A = ah
		ag = ai
		goto C
	}
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a9 + 1
	goto a
t:
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if aP == 0 {
		goto b
	}
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(aQ)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		v = e
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if aR == 1 {
		goto F
	}
G:
	aW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aW, e, aY)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q == 0 {
		goto b
	}
	v = Q
c:
	R = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if R == 0 {
		goto b
	}
	h = R
	goto u
F:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU+172)))
	if aT != aV {
		v = e
		goto c
	}
	goto G
v:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto b
w:
	n = S
	goto x
y:
	Z = int32(1) << (uint(Y) % 32)
	goto z
d:
	if uint32(B) < 2 {
		goto b
	}
	if B&1 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = 1
	am = a5 - al
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a7 != 0 {
		goto J
	}
	o = 0
K:
	if base.B2i32(uint32(o) < 5)|base.B2i32(uint32(int32(uint32(o)>>2)) < uint32(am)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	a8 = Fn1135(m, c, int32(uint32(o)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(W+aa)))
	if a2 == w {
		B = x
		C = X
		goto d
	}
	goto B
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+A<<2)))
	if a3 == w {
		B = z
		C = ag
		goto d
	}
	goto E
H:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ak
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a4 + ak
	goto I
J:
	o = al << (uint(32-a6) % 32)
	goto K
h:
	E = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if ba == 0 {
		goto a
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bb)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		F = f
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if bc == 1 {
		goto L
	}
M:
	bh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, bh, f, bj)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if aq == 0 {
		goto a
	}
	F = aq
e:
	ar = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if ar == 0 {
		goto a
	}
	j = ar
	goto i
L:
	bd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf+172)))
	if be != bg {
		F = f
		goto e
	}
	goto M
j:
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	goto a
k:
	q = as
	goto l
m:
	az = int32(1) << (uint(ay) % 32)
	goto n
f:
	if uint32(L) < 2 {
		goto a
	}
	if L&1 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
O:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = 1
	aM = bq - aL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bs != 0 {
		goto P
	}
	r = 0
Q:
	if base.B2i32(uint32(r) < 5)|base.B2i32(uint32(int32(uint32(r)>>2)) < uint32(aM)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn1135(m, d, int32(uint32(r)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
o:
	bn = *(*int32)(unsafe.Add(a, uint32(aw+aA)))
	if bn == G {
		L = H
		N = ax
		goto f
	}
	goto p
r:
	bo = *(*int32)(unsafe.Add(a, uint32(aA+K<<2)))
	if bo == G {
		L = J
		N = aG
		goto f
	}
	goto s
N:
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bp + aK
	goto O
P:
	r = aL << (uint(32-br) % 32)
	goto Q
}
func Fn2562(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, o, x, p, e, f, q, y, c, g, z, j, A, B, C int32
	var D, E, F, G, H, I, d, h, J, k, K, L, N, O, P, Q int32
	var R, S, T, r, s, U, V, W, t, X, Y, l, n, Z, aa, ab int32
	var u, ac, v int64
	_, _ = Y, ab
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i != 0 {
		goto c
	}
d:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(s)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if V != 0 {
		goto e
	}
f:
	u = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t != 0 {
		goto g
	}
	v = u
h:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = v&-256 + 286
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if n != 4 {
		goto i
	}
j:
	m.StepsLeft = b
	return
c:
	w = m.G1
	o = w + 172
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	p = int32(1) << (uint(32-x) % 32)
	e = i
	f = i + p<<2
	q = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(y) < 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if c == 0 {
		goto b
	}
	g = c & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+32))
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if A == 0 {
		goto b
	}
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(B)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if C == 1 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, G, c, I)
	a = m.M
	b = m.StepsLeft
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto a
	}
	h = d & -1048576
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+32))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if K == 0 {
		goto a
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(L)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if N == 1 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, R, d, T)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	r = q - 1
	if r != 0 {
		e = e + 4
		f = f + 8
		q = r
		goto k
	}
	goto d
l:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+68))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if E != F {
		goto b
	}
	goto m
n:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != Q {
		goto a
	}
	goto o
e:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(W)
	goto f
g:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(X)+48)), base.Ui32(int32(12)<<(uint(32-base.I32_wrap_i64(u)&255)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	v = ac
	goto h
i:
	if n != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 4
	goto j
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Z)+48)), base.Ui32(aa<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn2631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, d, F, r, s, t, G, u, H, i, I, e, J, K, f, j int32
	var k, l, L, N, n, O, P, b, Q, R, v, g, S, o, w, p int32
	var T, U, V, x, W, y, X, z, A, B, C, Y, Z, D, aa, h int32
	var q int64
	E = m.G0
	d = E - 16
	m.G0 = d
	F = l5 & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(F)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if 268435456 <= uint32(t) {
		goto d
	}
	u = 0
	m.StepsLeft = c - 1
	H = Fn3252(m, s, r)
	a = m.M
	c = m.StepsLeft
	if H == u {
		h = u
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(J) <= 91 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = (0-j)&7 + j
	l = k + 92
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(L) < uint32(l))|base.B2i32(uint32(l) < uint32(j)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	if k != 0 {
		b = k
		goto c
	}
b:
	m.StepsLeft = c - 1
	N = Fn2611(m, e, 92)
	a = m.M
	c = m.StepsLeft
	n = N
f:
	if n != 0 {
		b = n
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+73)) = uint8(P)
	h = 0
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return h
d:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+74)) = uint8(G)
	h = 0
	goto a
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	v = 1
	g = R & v
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(g)
	S = *(*int32)(unsafe.Add(a, uint32(i)+460))
	o = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(g)
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	p = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	U = T&64512 | 520
	*(*uint16)(unsafe.Add(a, uint32(b)+33)) = uint16(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	x = V<<3 | p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x & 12
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	y = W<<(uint(p)%32) | x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y & 28
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(g)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if l6 != 0 {
		goto g
	}
	z = w
h:
	if l7 != 0 {
		goto i
	}
	A = 0
j:
	B = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (X<<5|y)&60 | (z | A | g<<(uint(B)%32))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = q
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+70)) = C
	Y = l3 & 40959
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	if I != 0 {
		goto k
	}
	D = 640
l:
	aa = Z&63488 | D
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
	h = b
	goto a
e:
	m.StepsLeft = c - 1
	K = Fn2612(m, e, 92)
	a = m.M
	c = m.StepsLeft
	n = K
	goto f
g:
	z = 32768
	goto h
i:
	A = 16384
	goto j
k:
	D = 128
	goto l
}
func Fn2636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, F, d, G, r, s, t, H, u, I, i, J, e, K, L, f int32
	var j, k, l, N, O, n, P, Q, b, R, S, v, g, T, o, w int32
	var p, U, V, W, x, X, y, Y, z, A, B, C, Z, D, aa, h int32
	var q int64
	E = l2
	F = m.G0
	d = F - 16
	m.G0 = d
	G = l4 & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(G)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if 268435456 <= uint32(t) {
		goto d
	}
	u = 0
	m.StepsLeft = c - 1
	I = Fn3252(m, s, r)
	a = m.M
	c = m.StepsLeft
	if I == u {
		h = u
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(K) <= 91 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = (0-j)&7 + j
	l = k + 92
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(N) < uint32(l))|base.B2i32(uint32(l) < uint32(j)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	if k != 0 {
		b = k
		goto c
	}
b:
	m.StepsLeft = c - 1
	O = Fn2611(m, e, 92)
	a = m.M
	c = m.StepsLeft
	n = O
f:
	if n != 0 {
		b = n
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+73)) = uint8(Q)
	h = 0
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return h
d:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+74)) = uint8(H)
	h = 0
	goto a
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	v = 1
	g = S & v
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(g)
	T = *(*int32)(unsafe.Add(a, uint32(i)+460))
	o = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(g)
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	p = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	V = U&64512 | 520
	*(*uint16)(unsafe.Add(a, uint32(b)+33)) = uint16(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	x = W<<3 | p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x & 12
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	y = X<<(uint(p)%32) | x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y & 28
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(g)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if l5 != 0 {
		goto g
	}
	z = w
h:
	if l6 != 0 {
		goto i
	}
	A = 0
j:
	B = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (Y<<5|y)&60 | (z | A | g<<(uint(B)%32))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = q
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+70)) = C
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	if J != 0 {
		goto k
	}
	D = 640
l:
	aa = Z&63488 | D
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(aa)
	h = b
	goto a
e:
	m.StepsLeft = c - 1
	L = Fn2612(m, e, 92)
	a = m.M
	c = m.StepsLeft
	n = L
	goto f
g:
	z = 32768
	goto h
i:
	A = 16384
	goto j
k:
	D = 128
	goto l
}
func Fn2670(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, t, u, K, ad, ae, af, ag, ah, aC, aD, v, ai, L, N, aj int32
	var aE, aF, aG, ak, aH, aI, aJ, aK, aL, al, O, g, c, i, d, n int32
	var aM, o, aN, p, aO, w, aP, x, am, y, P, an, ao, z, Q, aQ int32
	var R, A, S, T, ap, aq, j, k, e, q, aR, r, aS, s, aT, B int32
	var aU, C, ar, D, U, as, at, E, V, aV, W, F, X, Y, au, aW int32
	var av, aw, ax, l, ay, aX, aY, az, G, H, aZ, a0, I, Z, aa, ab int32
	var a1, a2, ac, a3, a4, f, a5, a6, a7, a8, J, a9, aA, h int32
	var ba, bb int64
	_, _ = aQ, aV
	aB = m.G0
	t = aB - 16
	m.G0 = t
	u = l0 + 624
	K = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = K << 5
	ae = u + ad
	af = l0 + 628
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(af+ad))))
	ag = l0 + 948
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ah != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aI = Fn3324(m, ag, t+15, 1)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	al = aJ + 1
	O = aL
	g = aK
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (O - 1) & 3
	c = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(d) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = t + 16
	m.StepsLeft = b
	return h
k:
	h = 0
	goto a
n:
	aA = 0
	m.StepsLeft = b - 1
	Fn11114(m, ag, 134, aA, 1)
	a = m.M
	b = m.StepsLeft
	h = aA
	goto a
o:
	a8 = m.G0
	J = a8 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(J))) = v
	m.StepsLeft = b - 1
	a9 = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
p:
	l = 0
	m.StepsLeft = b - 1
	ay = Fn2649(m, l0, l, l1, 1, l, l)
	a = m.M
	b = m.StepsLeft
	if ay == l {
		h = l
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		h = l
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = *(*int64)(unsafe.Add(a, uint32(af+aY<<5)))
	az = l0 + 920
	G = 20
	H = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if uint32(aZ) < uint32(G) {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aa = (0-Z)&7 + Z
	ab = aa + G
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if base.B2i32(uint32(a1) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ab
	if aa != 0 {
		f = aa
		goto c
	}
b:
	m.StepsLeft = b - 1
	a2 = Fn2611(m, H, G)
	a = m.M
	b = m.StepsLeft
	ac = a2
r:
	if ac != 0 {
		f = ac
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3)+73)) = uint8(a4)
	f = 0
c:
	if f == 0 {
		h = l
		goto a
	}
	a5 = 1071
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	a7 = a6 & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bb&-4294967296 | ba
	h = f
	goto a
d:
	ax = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 242, ax, 1)
	a = m.M
	b = m.StepsLeft
	h = ax
	goto a
s:
	aw = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 246, aw, 1)
	a = m.M
	b = m.StepsLeft
	h = aw
	goto a
e:
	switch av & 255 {
	case 0, 2, 14:
		goto s
	case 1:
		goto d
	default:
		goto p
	}
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	v = aC - aD
	ai = v + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(L) <= uint32(ai) {
		goto n
	}
	if uint32(L) <= uint32(v) {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(aj+v<<2)))
	if uint32(N) < uint32(aE) {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aj+ai<<2)))
	if !(uint32(aF) <= uint32(N)) {
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(u+(K+1)&3<<5))))
		av = aG
		goto e
	}
t:
	ak = (K + 1) & 3
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u+ak<<5))))
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(aH)
	al = ah
	O = ak
	g = N
	goto l
f:
	aq = u + O<<5
	j = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(k) < uint32(e) {
		goto u
	}
	m.StepsLeft = b - 1
	Fn10874(m, k, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, z, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, w, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn10874(m, p, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(n+i<<2)))
	if uint32(aM) <= uint32(g) {
		goto z
	}
	x = 0
A:
	am = d - 2
	if uint32(am) <= uint32(x) {
		goto B
	}
	y = x
	P = am
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = int32(uint32(P-y)>>(uint(an)%32)) + y
	z = ao + an
	if uint32(d) <= uint32(z) {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n+z<<2)))
	aQ = base.B2i32(uint32(g) < uint32(Q))
	if uint32(g) < uint32(Q) {
		goto D
	}
	R = P
E:
	if uint32(g) < uint32(Q) {
		goto F
	}
	A = z
G:
	if uint32(A) < uint32(R) {
		y = A
		P = R
		goto C
	}
	S = A
H:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = S
	T = S
g:
	ap = T
	goto f
z:
	o = i + 1
	if uint32(d) <= uint32(o) {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if uint32(g) < uint32(aN) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	p = i + 2
	if uint32(d) <= uint32(p) {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n+p<<2)))
	if uint32(g) < uint32(aO) {
		T = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = p
	w = i + 3
	if uint32(d) <= uint32(w) {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+w<<2)))
	if uint32(g) < uint32(aP) {
		T = p
		goto g
	}
	x = w
	goto A
I:
	ap = i
	goto f
B:
	S = x
	goto H
D:
	R = ao
	goto E
F:
	A = y
	goto G
h:
	if ap != au {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	av = aW
	goto e
J:
	m.StepsLeft = b - 1
	Fn10874(m, E, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn10874(m, B, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn10874(m, s, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(q+k<<2)))
	if uint32(aR) <= uint32(j) {
		goto N
	}
	C = 0
O:
	ar = e - 2
	if uint32(ar) <= uint32(C) {
		goto P
	}
	D = C
	U = ar
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = int32(uint32(U-D)>>(uint(as)%32)) + D
	E = at + as
	if uint32(e) <= uint32(E) {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(q+E<<2)))
	aV = base.B2i32(uint32(j) < uint32(V))
	if uint32(j) < uint32(V) {
		goto R
	}
	W = U
S:
	if uint32(j) < uint32(V) {
		goto T
	}
	F = E
U:
	if uint32(F) < uint32(W) {
		D = F
		U = W
		goto Q
	}
	X = F
V:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = X
	Y = X
i:
	au = Y
	goto h
N:
	r = k + 1
	if uint32(e) <= uint32(r) {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q+r<<2)))
	if uint32(j) < uint32(aS) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	s = k + 2
	if uint32(e) <= uint32(s) {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q+s<<2)))
	if uint32(j) < uint32(aT) {
		Y = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = s
	B = k + 3
	if uint32(e) <= uint32(B) {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q+B<<2)))
	if uint32(j) < uint32(aU) {
		Y = s
		goto i
	}
	C = B
	goto O
W:
	au = k
	goto h
P:
	X = C
	goto V
R:
	W = at
	goto S
T:
	F = D
	goto U
q:
	m.StepsLeft = b - 1
	a0 = Fn2612(m, H, G)
	a = m.M
	b = m.StepsLeft
	ac = a0
	goto r
}
func Fn2730(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, n, I, J, V, g, h, o, K, L, p, d, W, N, X, Y int32
	var e, f, c, i, q, Z, r, s, aa, ab, ac, ad, ae, af, ag, ah int32
	var j, t, ai, u, k, O, v, w, aj, P, Q, x, ak, y, z, al int32
	var am, an, ao, ap, aq, ar, as, l, A, at, B, C, au, D, E, av int32
	var R, S, T, aw, U, F, G int32
	if l1 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == l0+16 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto m
	}
	if 268435455 < uint32(h) {
		goto a
	}
	o = 1
	K = 3
	L = h << (uint(K) % 32)
	e = g
	f = h<<(uint(o)%32) | base.B2i32(uint32(K) < uint32(o<<(uint(0-base.I32_clz(L-o))%32)-L))
b:
	c = f << 2
	m.StepsLeft = b - 1
	i = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if l0+16 == e {
		goto n
	}
	if i == 0 {
		goto o
	}
	B = e
	C = i
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au == 0 {
		goto q
	}
	D = B
	E = C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	R = 4
	S = D + R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(S) < uint32(T+aw<<2) {
		D = S
		E = E + R
		goto r
	}
	U = T
s:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	F = C
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	G = 1
h:
	m.StepsLeft = b
	return G
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 != 0 {
		goto t
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+74)) = uint8(Y)
	m.StepsLeft = b
	return 0
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = l1 + H
	if base.B2i32(uint32(n) < uint32(H))|base.B2i32(268435455 < uint32(n)) != 0 {
		goto a
	}
	I = 2
	J = (0 - base.I32_clz(n<<(uint(I)%32)-1)) & 31
	if uint32(J) < uint32(I) {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = V
	f = int32(uint32(int32(1)<<(uint(J)%32)) >> 2)
	goto b
l:
	e = g
	f = 8
	goto b
m:
	e = g
	f = 1
	goto b
t:
	d = p & -2
	if d != 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return 0
u:
	W = *(*int32)(unsafe.Add(a, uint32(d)+160))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = W + N
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = X - N
	goto v
n:
	if i == 0 {
		goto w
	}
	u = e
	k = i
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == 0 {
		F = k
		goto g
	}
	v = u
	w = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	P = 4
	Q = v + P
	if uint32(Q) < uint32(u+O<<2) {
		v = Q
		w = w + P
		goto y
	}
	F = k
	goto g
w:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 == 0 {
		goto z
	}
	r = 0
	s = q & -2
	aa = *(*int32)(unsafe.Add(a, uint32(s)+112))
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+968))
	if ae != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, aa+832)
	a = m.M
	b = m.StepsLeft
	switch r {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(Z)
	m.StepsLeft = b
	return 0
D:
	if t == 0 {
		G = r
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = ai
	k = t
	goto x
i:
	goto D
c:
	t = 0
	goto i
d:
	if j != 0 {
		t = j
		goto i
	}
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, s)
	a = m.M
	b = m.StepsLeft
	goto c
A:
	m.StepsLeft = b - 1
	ah = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	j = ah
	goto d
C:
	m.StepsLeft = b - 1
	ag = Fn1064(m, r, c)
	a = m.M
	b = m.StepsLeft
	j = ag
	goto d
B:
	m.StepsLeft = b - 1
	af = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	j = af
	goto d
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x&1 == 0 {
		goto E
	}
	y = 0
	z = x & -2
	al = *(*int32)(unsafe.Add(a, uint32(z)+112))
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am+172)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+112))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+968))
	if ap != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, al+832)
	a = m.M
	b = m.StepsLeft
	switch y {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+73)) = uint8(ak)
	m.StepsLeft = b
	return 0
I:
	if A == 0 {
		G = y
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = at
	C = A
	goto p
j:
	goto I
e:
	A = 0
	goto j
f:
	if l != 0 {
		A = l
		goto j
	}
	if z == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, z)
	a = m.M
	b = m.StepsLeft
	goto e
F:
	m.StepsLeft = b - 1
	as = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	l = as
	goto f
H:
	m.StepsLeft = b - 1
	ar = Fn1064(m, y, c)
	a = m.M
	b = m.StepsLeft
	l = ar
	goto f
G:
	m.StepsLeft = b - 1
	aq = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	l = aq
	goto f
q:
	U = B
	goto s
}
func Fn2782(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, g, b, F, G, n, H, r, o, I, J, d, s, t, u, v int32
	var K, L, N, p, O, q, P, Q, R, S, T, h, U, V, W, X int32
	var Y, i, Z, w, j, aa, x, y, ab, z, A, ac, ad, B, ae, C int32
	var f, D, k, af, ag, ah, E, l, ai, aj, ak, al, am, an, ao int32
	e = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	G = *(*int32)(unsafe.Add(a, uint32(l0+F<<5+628)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 16
	H = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g + -16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(r)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g + -48
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(J)+80))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+36))
	u = t + r
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == e {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if p == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+140))
	i = *(*int32)(unsafe.Add(a, uint32(Y+p<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = p - 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+392)))
	if Z == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if w == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
b:
	base.MemoryFill(m, i, int32(0), int32(393))
	j = i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		f = e
		goto a
	}
	m.StepsLeft = c - 1
	aa = Fn2775(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if aa == 0 {
		f = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if x != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	ac = Fn3341(m, l0+936, g+-1, 2)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		f = e
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	B = ad
h:
	if B != 14 {
		goto i
	}
	m.StepsLeft = c - 1
	ae = Fn2633(m, l0, g+-48)
	a = m.M
	c = m.StepsLeft
	if ae != 0 {
		goto j
	}
	C = 0
k:
	f = C
a:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D != 0 {
		goto l
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E != 0 {
		goto n
	}
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	m.G0 = b - -64
	m.StepsLeft = c
	return f
e:
	K = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = 8409645
	m.StepsLeft = c - 1
	Fn11114(m, K, 133, b, 2)
	a = m.M
	c = m.StepsLeft
	f = e
	goto a
f:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(P) < uint32(q) {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(R) < uint32(q) {
		goto r
	}
s:
	m.StepsLeft = c - 1
	h = Fn1061(m, 400)
	a = m.M
	c = m.StepsLeft
	if h != 0 {
		base.MemoryFill(m, h, int32(0), int32(400))
		U = *(*int32)(unsafe.Add(a, uint32(d)))
		V = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(U+V<<2))) = h
		W = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = W + 1
		j = h
		goto c
	}
d:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+73)) = uint8(X)
	j = 0
	goto c
p:
	m.StepsLeft = c - 1
	Q = Fn2953(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if Q == 0 {
		goto d
	}
	goto q
r:
	S = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = c - 1
	T = Fn2953(m, d+140, q-S)
	a = m.M
	c = m.StepsLeft
	if T == 0 {
		goto d
	}
	goto s
g:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = x - y
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	z = (ab + y) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(A)
	B = A
	goto h
i:
	m.StepsLeft = c - 1
	Fn11116(m, l0, 203, 192, G, 1028)
	a = m.M
	c = m.StepsLeft
	f = e
	goto a
j:
	C = 9
	goto k
l:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	af = *(*int32)(unsafe.Add(a, uint32(k)+700))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+704))
	*(*int32)(unsafe.Add(a, uint32(af+ag<<2))) = D
	ah = *(*int32)(unsafe.Add(a, uint32(k)+704))
	*(*int32)(unsafe.Add(a, uint32(k)+704)) = ah + 1
	goto m
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+140))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(ai+aj<<2))) = E
	ak = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = ak + 1
	goto o
}
func Fn2858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, t, u, K, ad, ae, af, ag, ah, aC, aD, v, ai, L, N, aj int32
	var aE, aF, aG, ak, aH, aI, aJ, aK, aL, al, O, g, c, i, d, n int32
	var aM, o, aN, p, aO, w, aP, x, am, y, P, an, ao, z, Q, aQ int32
	var R, A, S, T, ap, aq, j, k, e, q, aR, r, aS, s, aT, B int32
	var aU, C, ar, D, U, as, at, E, V, aV, W, F, X, Y, au, aW int32
	var av, aw, ax, l, ay, aX, aY, az, G, H, aZ, a0, I, Z, aa, ab int32
	var a1, a2, ac, a3, a4, f, a5, a6, a7, a8, J, a9, aA, h int32
	var ba, bb int64
	_, _ = aQ, aV
	aB = m.G0
	t = aB - 16
	m.G0 = t
	u = l0 + 624
	K = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = K << 5
	ae = u + ad
	af = l0 + 628
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(af+ad))))
	ag = l0 + 948
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ah != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aI = Fn3351(m, ag, t+15, 1)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	al = aJ + 1
	O = aL
	g = aK
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (O - 1) & 3
	c = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(d) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = t + 16
	m.StepsLeft = b
	return h
k:
	h = 0
	goto a
n:
	aA = 0
	m.StepsLeft = b - 1
	Fn11114(m, ag, 134, aA, 1)
	a = m.M
	b = m.StepsLeft
	h = aA
	goto a
o:
	a8 = m.G0
	J = a8 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(J))) = v
	m.StepsLeft = b - 1
	a9 = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
p:
	l = 0
	m.StepsLeft = b - 1
	ay = Fn2838(m, l0, l, l1, 1, l, l)
	a = m.M
	b = m.StepsLeft
	if ay == l {
		h = l
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		h = l
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = *(*int64)(unsafe.Add(a, uint32(af+aY<<5)))
	az = l0 + 920
	G = 20
	H = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if uint32(aZ) < uint32(G) {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aa = (0-Z)&7 + Z
	ab = aa + G
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if base.B2i32(uint32(a1) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ab
	if aa != 0 {
		f = aa
		goto c
	}
b:
	m.StepsLeft = b - 1
	a2 = Fn2611(m, H, G)
	a = m.M
	b = m.StepsLeft
	ac = a2
r:
	if ac != 0 {
		f = ac
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3)+73)) = uint8(a4)
	f = 0
c:
	if f == 0 {
		h = l
		goto a
	}
	a5 = 1071
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	a7 = a6 & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bb&-4294967296 | ba
	h = f
	goto a
d:
	ax = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 242, ax, 1)
	a = m.M
	b = m.StepsLeft
	h = ax
	goto a
s:
	aw = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 246, aw, 1)
	a = m.M
	b = m.StepsLeft
	h = aw
	goto a
e:
	switch av & 255 {
	case 0, 2, 14:
		goto s
	case 1:
		goto d
	default:
		goto p
	}
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	v = aC - aD
	ai = v + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(L) <= uint32(ai) {
		goto n
	}
	if uint32(L) <= uint32(v) {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(aj+v<<2)))
	if uint32(N) < uint32(aE) {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aj+ai<<2)))
	if !(uint32(aF) <= uint32(N)) {
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(u+(K+1)&3<<5))))
		av = aG
		goto e
	}
t:
	ak = (K + 1) & 3
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u+ak<<5))))
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(aH)
	al = ah
	O = ak
	g = N
	goto l
f:
	aq = u + O<<5
	j = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(k) < uint32(e) {
		goto u
	}
	m.StepsLeft = b - 1
	Fn10874(m, k, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, z, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, w, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn10874(m, p, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(n+i<<2)))
	if uint32(aM) <= uint32(g) {
		goto z
	}
	x = 0
A:
	am = d - 2
	if uint32(am) <= uint32(x) {
		goto B
	}
	y = x
	P = am
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = int32(uint32(P-y)>>(uint(an)%32)) + y
	z = ao + an
	if uint32(d) <= uint32(z) {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n+z<<2)))
	aQ = base.B2i32(uint32(g) < uint32(Q))
	if uint32(g) < uint32(Q) {
		goto D
	}
	R = P
E:
	if uint32(g) < uint32(Q) {
		goto F
	}
	A = z
G:
	if uint32(A) < uint32(R) {
		y = A
		P = R
		goto C
	}
	S = A
H:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = S
	T = S
g:
	ap = T
	goto f
z:
	o = i + 1
	if uint32(d) <= uint32(o) {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if uint32(g) < uint32(aN) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	p = i + 2
	if uint32(d) <= uint32(p) {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n+p<<2)))
	if uint32(g) < uint32(aO) {
		T = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = p
	w = i + 3
	if uint32(d) <= uint32(w) {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+w<<2)))
	if uint32(g) < uint32(aP) {
		T = p
		goto g
	}
	x = w
	goto A
I:
	ap = i
	goto f
B:
	S = x
	goto H
D:
	R = ao
	goto E
F:
	A = y
	goto G
h:
	if ap != au {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	av = aW
	goto e
J:
	m.StepsLeft = b - 1
	Fn10874(m, E, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn10874(m, B, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn10874(m, s, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(q+k<<2)))
	if uint32(aR) <= uint32(j) {
		goto N
	}
	C = 0
O:
	ar = e - 2
	if uint32(ar) <= uint32(C) {
		goto P
	}
	D = C
	U = ar
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = int32(uint32(U-D)>>(uint(as)%32)) + D
	E = at + as
	if uint32(e) <= uint32(E) {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(q+E<<2)))
	aV = base.B2i32(uint32(j) < uint32(V))
	if uint32(j) < uint32(V) {
		goto R
	}
	W = U
S:
	if uint32(j) < uint32(V) {
		goto T
	}
	F = E
U:
	if uint32(F) < uint32(W) {
		D = F
		U = W
		goto Q
	}
	X = F
V:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = X
	Y = X
i:
	au = Y
	goto h
N:
	r = k + 1
	if uint32(e) <= uint32(r) {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q+r<<2)))
	if uint32(j) < uint32(aS) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	s = k + 2
	if uint32(e) <= uint32(s) {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q+s<<2)))
	if uint32(j) < uint32(aT) {
		Y = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = s
	B = k + 3
	if uint32(e) <= uint32(B) {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q+B<<2)))
	if uint32(j) < uint32(aU) {
		Y = s
		goto i
	}
	C = B
	goto O
W:
	au = k
	goto h
P:
	X = C
	goto V
R:
	W = at
	goto S
T:
	F = D
	goto U
q:
	m.StepsLeft = b - 1
	a0 = Fn2612(m, H, G)
	a = m.M
	b = m.StepsLeft
	ac = a0
	goto r
}
func Fn2908(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, c, ag, B, u, ah, C, v, ai, aj, d, D, E, F, G int32
	var ak, al, am, w, an, x, ao, ap, aq, ar, as, l, at, au, av, aw int32
	var ax, n, ay, H, o, az, I, J, aA, K, L, aB, aC, N, j, g int32
	var e, aD, aE, O, k, P, aF, Q, aG, aH, y, R, S, T, U, V int32
	var aI, aJ, W, X, p, Y, Z, aa, aK, aL, aM, z, ab, q, r, aN int32
	var aO, ac, aP, A, aQ, ad, h, ae, s, aR, aS, aT, af, t, aU, aV int32
	var aW, aX, aY, aZ, a0 int32
	f = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	B = *(*int32)(unsafe.Add(a, uint32(l0+ag<<5+628)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u + 16
	ah = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(C)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = i + -48
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+36))
	F = E + C
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v + 20
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == f {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(G)+8))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if w == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+140))
	n = *(*int32)(unsafe.Add(a, uint32(ax+w<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = w - 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+392)))
	if ay == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if H == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
b:
	base.MemoryFill(m, n, int32(0), int32(393))
	o = n
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	if o == 0 {
		h = f
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn2902(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		h = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if I != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aB = Fn3359(m, l0+936, i+-1, 2)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		h = f
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	N = aC
j:
	if N != 14 {
		goto k
	}
	m.StepsLeft = b - 1
	aQ = Fn2633(m, l0, i+-48)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto l
	}
	ad = 0
m:
	h = ad
a:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ae != 0 {
		goto n
	}
o:
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if af != 0 {
		goto p
	}
q:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	m.G0 = c - -64
	m.StepsLeft = b
	return h
g:
	ak = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, ak, 133, c, 2)
	a = m.M
	b = m.StepsLeft
	h = f
	goto a
h:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = an + 1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ao) < uint32(x) {
		goto r
	}
s:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(aq) < uint32(x) {
		goto t
	}
u:
	m.StepsLeft = b - 1
	l = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		base.MemoryFill(m, l, int32(0), int32(400))
		at = *(*int32)(unsafe.Add(a, uint32(d)))
		au = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(at+au<<2))) = l
		av = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = av + 1
		o = l
		goto c
	}
d:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+73)) = uint8(aw)
	o = 0
	goto c
r:
	m.StepsLeft = b - 1
	ap = Fn2953(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto d
	}
	goto s
t:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = b - 1
	as = Fn2953(m, d+140, x-ar)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto d
	}
	goto u
i:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - J
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = (aA + J) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(L)
	N = L
	goto j
k:
	j = m.G0
	g = j + -64
	m.G0 = g
	m.StepsLeft = b - 1
	e = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	O = e + 12
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	m.StepsLeft = b - 1
	k = Fn3273(m, l0+88, B)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(P) <= uint32(k) {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	Q = aF + k
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+k<<2)))
	y = B - aH
	if k != 0 {
		goto x
	}
	U = 1073741823
	if uint32(y-U) < 3221225472 {
		p = U
		goto e
	}
	V = 1073741823
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+52))
	W = aJ + y
	if uint32(V) <= uint32(W) {
		goto y
	}
	X = W
z:
	p = X
e:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	Y = j + -11
	Z = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, Y, Z, j+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
	aa = j + -22
	m.StepsLeft = b - 1
	Fn2728(m, aa, Z, j+-48)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	m.StepsLeft = b - 1
	aM = Fn1116(m, e, aL, aK, Q, p, 192, g)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab != 0 {
		goto B
	}
	A = z
C:
	if A != O {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = g - -64
	h = f
	goto a
w:
	m.StepsLeft = b - 1
	Fn10874(m, k, P)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+73)) = uint8(aE)
	goto f
x:
	R = 1073741823
	S = y + 1
	if uint32(R) <= uint32(S) {
		goto F
	}
	T = S
G:
	p = T
	goto e
F:
	T = R
	goto G
y:
	X = V
	goto z
A:
	m.StepsLeft = b - 1
	Fn2729(m, l0, e, 203)
	a = m.M
	b = m.StepsLeft
	goto f
B:
	q = z
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	if r != 0 {
		goto I
	}
J:
	ac = q + 4
	if uint32(ac) < uint32(z+ab<<2) {
		q = ac
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	A = aP
	goto C
I:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+28)))
	if aN&1 != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto L
D:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto E
l:
	ad = 9
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+700))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+704))
	*(*int32)(unsafe.Add(a, uint32(aR+aS<<2))) = ae
	aT = *(*int32)(unsafe.Add(a, uint32(s)+704))
	*(*int32)(unsafe.Add(a, uint32(s)+704)) = aT + 1
	goto o
p:
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+140))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+144))
	*(*int32)(unsafe.Add(a, uint32(aU+aV<<2))) = af
	aW = *(*int32)(unsafe.Add(a, uint32(t)+144))
	*(*int32)(unsafe.Add(a, uint32(t)+144)) = aW + 1
	goto q
}
func Fn2978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, g, q, r, K, L, N, h, s, O, c, P, Q, R, S, t int32
	var T, u, v, U, V, d, W, X, i, w, j, x, Y, k, Z, aa int32
	var l, y, ab, z, ac, A, B, C, ad, D, ae, af, E, F, n, ag int32
	var G, o, H, ah, ai, I, aj, ak, al, am, an, ao, ap, e, aq, ar int32
	var f, as int32
	var p int64
	_, _, _, _, _, _, _ = N, P, Q, R, S, T, U
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	if l3 == 0 {
		goto d
	}
	L = 0
	N = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l3))), base.Ui32(int32(1))))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	if h == L {
		goto a
	}
	s = 1
	O = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(s)))
	if O != s {
		goto a
	}
	c = h
e:
	m.StepsLeft = b - 1
	P = Fn5928(m, c+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn5928(m, c+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn5928(m, c+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	S = Fn5928(m, c+60)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	u = Fn932(m, c+20)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto h
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V+40))) = u
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if W != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(af+32)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F&3 == 2 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)+48))
	if n == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if ag == 0 {
		goto b
	}
	G = n + 8
	if G != 0 {
		goto k
	}
	o = 4
l:
	if o != 0 {
		goto m
	}
	H = 4
n:
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah&-8)+12))
	I = ai
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if 3 <= uint32(aj) {
		goto c
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = I
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	if g == q {
		goto a
	}
	r = 1
	K = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(r)))
	if K == r {
		c = g
		goto e
	}
	goto a
p:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	if uint32(t) <= 2 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto g
q:
	m.StepsLeft = b - 1
	T = Fn5928(m, c+48)
	a = m.M
	b = m.StepsLeft
	goto r
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if 8 <= uint32(v) {
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn5928(m, c+8)
	a = m.M
	b = m.StepsLeft
t:
	goto p
s:
	if uint32(v) < 11 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ar = m.G0
	f = ar - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.StepsLeft = b - 1
	as = Fn10873(m, 8584077, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = as
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ap = m.G0
	e = ap - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	m.StepsLeft = b - 1
	aq = Fn10873(m, 8584077, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aq
	base.Wasm_trap_unreachable()
	for {
	}
w:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if 3 <= uint32(al) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)+12))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(an)
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am & 268435455
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ao
	m.StepsLeft = b
	return
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = X - 1
	w = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(w) <= uint32(i) {
		goto v
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(j)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+68))
	p = *(*int64)(unsafe.Add(a, uint32(Y+i<<3)))
	k = base.I32_wrap_i64(p)
	if uint32(x) <= uint32(k) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+80))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+k*20)+18)))
	if aa&4 == 0 {
		goto x
	}
	A = j
	B = x
y:
	C = base.I32_wrap_i64(int64(uint64(p) >> 32))
	if uint32(B) <= uint32(C) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)+80))
	D = ad + C*20
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	if ae&4 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8621362
	base.Wasm_trap_unreachable()
	for {
	}
x:
	l = k - 1
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(y) <= uint32(l) {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+l<<2)))))
	ac = *(*int32)(unsafe.Add(a, uint32(z)+76))
	A = z
	B = ac
	goto y
j:
	I = F & -4
	goto o
k:
	o = G
	goto l
m:
	H = o
	goto n
}
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, k, A, ad, ae, B int32
	var C, af, D, c, e, ag, g, E, ah, ai, aj, ak, al, F, l, am int32
	var an, ao, G, H, ap, n, h, aq, ar, o, as, p, at, au, av, q int32
	var I, aw, ax, J, K, ay, L, d, f, i, N, az, aA, aB, aC, aD int32
	var O, r, aE, aF, aG, P, aH, s, j, aI, aJ, t, aK, u, aL, aM int32
	var v, aN, w, Q, aO, aP, aQ, aR, aS, R, aT, aU, aV, x, y, aW int32
	var z int32
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch S - 1014 {
	case 0, 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	case 9:
		goto o
	case 13:
		goto p
	case 14:
		goto b
	case 16:
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8604204
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return z
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = w + 1
	if Q < 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == aQ {
		goto s
	}
	R = Q
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = 226
	*(*uint8)(unsafe.Add(a, uint32(aT+w))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	x = 1
	y = aV - x
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = y
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(y) <= uint32(aW) {
		z = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = y
	z = x
	goto d
o:
	v = 0
	m.StepsLeft = b - 1
	aN = Fn3044(m, l0, l1, l2, v)
	a = m.M
	b = m.StepsLeft
	if aN == v {
		z = v
		goto d
	}
	goto b
n:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if aL != 4 {
		goto c
	}
	m.StepsLeft = b - 1
	aM = Fn3191(m, l3)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto b
	}
	goto a
m:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if at != 3 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if au == 8 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(I)+33)))
	J = aw | int32(uint32(ax&64)>>6)
	if J&1 != 0 {
		goto v
	}
	K = 94
w:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 0 {
		d = q
		f = K
		goto g
	}
	if J&1 != 0 {
		goto x
	}
	L = 80
y:
	d = q
	f = L
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	N = i + 1
	if N < 0 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i == aB {
		goto A
	}
	O = N
B:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	r = f << 3
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[17]))))
	if aE&1 != 0 {
		goto C
	}
D:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(aG+i))) = uint8(f)
	P = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[18]))))
	if 0 <= P {
		j = P
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(aH+i)+1)))
	if 3 <= uint32(f-131) {
		goto E
	}
	j = s + 3
e:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[19]))))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+184))
	t = aI + (aJ - j)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = t
	aK = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(aK) < uint32(t) {
		goto F
	}
G:
	u = 1
h:
	if u != 0 {
		goto b
	}
	goto a
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if W != 2 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < uint32(X-7) {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	m.StepsLeft = b - 1
	aa = Fn3192(m, l3, Z)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ab != 8 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = ac
	e = 62
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = g + 5
	if E < 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aj-g) <= 4 {
		goto I
	}
	F = E
J:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	l = e << 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[17]))))
	if am&1 != 0 {
		goto K
	}
L:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = ao + g
	*(*int32)(unsafe.Add(a, uint32(G)+1)) = ag
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(e)
	H = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))))
	if 0 <= H {
		h = H
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(ap+g)+1)))
	if 3 <= uint32(e-131) {
		goto M
	}
	h = n + 3
f:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+184))
	o = aq + (ar - h)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = o
	as = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(as) < uint32(o) {
		goto N
	}
O:
	p = 1
k:
	if p != 0 {
		goto b
	}
	goto a
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if U != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	V = Fn3143(m, l3)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto b
	}
	goto a
p:
	m.StepsLeft = b - 1
	T = Fn3045(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto b
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(A)+33)))
	B = ad | int32(uint32(ae&64)>>6)
	if B&1 != 0 {
		goto P
	}
	C = 92
Q:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af == 0 {
		c = k
		e = C
		goto j
	}
	if B&1 != 0 {
		goto R
	}
	D = 78
S:
	c = k
	e = D
	goto j
P:
	C = 93
	goto Q
R:
	D = 79
	goto S
H:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+74)) = uint8(ai)
	p = 0
	goto k
I:
	m.StepsLeft = b - 1
	ak = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(c)+20))
		F = al + 5
		goto J
	}
	p = 0
	goto k
K:
	an = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = an + 1
	goto L
M:
	if e == 227 {
		h = n
		goto f
	}
	h = n + 2
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = o
	goto O
u:
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = av
	f = 65
	goto g
v:
	K = 95
	goto w
x:
	L = 81
	goto y
z:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+74)) = uint8(aA)
	u = 0
	goto h
A:
	m.StepsLeft = b - 1
	aC = Fn2959(m, d+12, 1)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
		O = aD + 1
		goto B
	}
	u = 0
	goto h
C:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = aF + 1
	goto D
E:
	if f == 227 {
		j = s
		goto e
	}
	j = s + 2
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = t
	goto G
r:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+74)) = uint8(aP)
	goto a
s:
	m.StepsLeft = b - 1
	aR = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = aS + 1
	goto t
}
func Fn3054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c, B, C, i, n, al, am, an, ao, j, D, E, e, f, k int32
	var h, ap, aq, l, F, G, o, H, r, s, I, J, K, L, ar, N int32
	var O, P, Q, t, u, v, R, as, S, T, U, p, V, at, W, X int32
	var Y, Z, aa, w, ab, au, ac, av, ad, aw, ax, g, ay, q, ae, az int32
	var aA, af, aB, aC, aD, ag, aE, ah, aF, aG, aH, x, aI, aJ, aK, y int32
	var ai, aL, aM, aN, aO, aP, aj, aQ, aR, aS, z, A, aT, d int32
	var aU, aV, aW int64
	ak = m.G0
	c = ak - 48
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = base.B2i32(l2 == 2)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(C)
	if B != 0 {
		goto g
	}
	d = 1
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
g:
	i = B
	n = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if al != 1104 {
		j = n
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if C != am {
		j = n
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	j = n + base.B2i32(ao == 1033)
c:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if D != 0 {
		i = D
		n = j
		goto h
	}
	if j == 0 {
		goto i
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	if l2 == 2 {
		goto j
	}
	e = 536871014
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	f = c + 32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if ap != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if U == 0 {
		goto b
	}
	p = h + 8
	V = U << 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if at == e {
		aa = p
		w = 0
		goto d
	}
	W = 16
	X = V - W
	if X != 0 {
		p = p + W
		V = X
		goto m
	}
b:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	ad = 0
	if base.B2i32(av == ad)|base.B2i32(e == 536871015) == ad {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
e:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ax != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+24, k, l0, e)
	a = m.M
	b = m.StepsLeft
p:
	g = 0
	m.StepsLeft = b - 1
	ay = Fn3142(m, c+4)
	a = m.M
	b = m.StepsLeft
	if ay == g {
		d = g
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = q + 5
	if ae < 0 {
		goto q
	}
	af = l0 + 12
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aB-q) <= 4 {
		goto r
	}
	ag = ae
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = aE + ah
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = 106
	*(*uint8)(unsafe.Add(a, uint32(aF+q))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	x = aH + ah
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = x
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aI) < uint32(x) {
		goto t
	}
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aJ+q)+1)) = j
	m.StepsLeft = b - 1
	aK = Fn3143(m, c+4)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		d = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = y + 1
	if ai < 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == aN {
		goto w
	}
	aj = ai
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = 226
	*(*uint8)(unsafe.Add(a, uint32(aQ+y))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	z = 1
	A = aS - z
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = A
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(A) <= uint32(aT) {
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = A
	d = z
	goto a
i:
	d = 1
	goto a
j:
	e = 536871019
	goto k
d:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+9)) = uint16(ab)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(ab)
	if w != 0 {
		goto y
	}
	ac = aa
z:
	aU = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aU
	goto e
f:
	if uint32(Y) < 2 {
		goto b
	}
	aa = 0
	w = Z
	goto d
l:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aq == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = -2
	G = e * -1640531527
	if uint32(G) <= 1 {
		goto A
	}
	o = G & F
B:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(uint32(o) >> (uint(H) % 32))
	s = *(*int32)(unsafe.Add(a, uint32(l+r<<2)))
	if s == 0 {
		goto b
	}
	I = 32 - H
	if l != 0 {
		goto C
	}
	J = 0
D:
	K = l + J<<2
	if o == s&-2 {
		goto E
	}
F:
	N = -1
	O = int32(int64(N<<(uint(I)%32)) ^ int64(N))
	P = O & (r + 1)
	Q = *(*int32)(unsafe.Add(a, uint32(l+P<<2)))
	if Q == 0 {
		goto b
	}
	t = 2
	u = P
	v = Q
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == v&-2 {
		goto H
	}
I:
	S = (t + u) & O
	T = *(*int32)(unsafe.Add(a, uint32(l+S<<2)))
	if T != 0 {
		t = t + 1
		u = S
		v = T
		goto G
	}
	goto b
A:
	o = F
	goto B
C:
	J = int32(1) << (uint(I) % 32)
	goto D
E:
	L = K + r<<4
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if e == ar {
		Y = s
		Z = L
		goto f
	}
	goto F
H:
	R = K + u<<4
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if e == as {
		Y = v
		Z = R
		goto f
	}
	goto I
y:
	ac = w
	goto z
n:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	aV = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = aV
	goto e
o:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aW
	goto p
q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+74)) = uint8(aA)
	d = g
	goto a
r:
	m.StepsLeft = b - 1
	aC = Fn11124(m, af, 5, 128)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		d = g
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = aD + 5
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = x
	goto u
v:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL)+74)) = uint8(aM)
	d = g
	goto a
w:
	m.StepsLeft = b - 1
	aO = Fn11124(m, af, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		d = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = aP + 1
	goto x
}
func Fn3066(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, c, i, x, ai, y, aj, ak, j, z, A, al, am, B, f, p int32
	var e, k, g, an, ao, l, C, D, n, E, q, r, F, G, H, I int32
	var ap, J, K, L, N, s, t, u, O, aq, P, Q, R, o, S, ar int32
	var T, U, V, W, X, v, Y, as, Z, at, aa, au, av, h, aw, ax int32
	var w, ab, ay, az, aA, aB, aC, ac, aD, aE, ad, aF, aG, ae, aH, aI int32
	var af, aJ, aK, aL, ag, aM, aN, d int32
	var aO, aP, aQ int64
	ah = m.G0
	c = ah - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if base.B2i32(uint32(x-1057) < 4)|base.B2i32(x == 1078) == 0 {
		goto i
	}
	y = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	ak = Fn2985(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	if ak == y {
		d = y
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch z - 1023 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		B = j
		goto k
	default:
	}
	if z != 1148 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[20]))))
	if am != 5 {
		goto c
	}
	B = A
k:
	f = *(*int32)(unsafe.Add(a, uint32(B)+16))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	e = c + 32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+392)))
	if an != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R == 0 {
		goto b
	}
	o = g + 8
	S = R << 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if ar == f {
		X = o
		v = p
		goto d
	}
	T = 16
	U = S - T
	if U != 0 {
		o = o + T
		S = U
		goto m
	}
b:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	aa = 0
	if base.B2i32(at == aa)|base.B2i32(f == 536871015) == aa {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if av != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+24, k, l0, f)
	a = m.M
	b = m.StepsLeft
p:
	h = 0
	m.StepsLeft = b - 1
	aw = Fn3142(m, c+4)
	a = m.M
	b = m.StepsLeft
	if aw == h {
		d = h
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ax != 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = w + 1
	if ab < 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == aA {
		goto r
	}
	ac = ab
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = 231
	*(*uint8)(unsafe.Add(a, uint32(aD+w))) = uint8(aE)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ad) <= uint32(aF) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ad
f:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch aG - 1059 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
g:
	m.StepsLeft = b - 1
	aL = Fn3143(m, c+4)
	a = m.M
	b = m.StepsLeft
	d = aL
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
v:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	ai = Fn3024(m, l0, 1148, i, 0)
	a = m.M
	b = m.StepsLeft
	d = ai
	goto a
c:
	m.StepsLeft = b - 1
	aN = Fn3045(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	d = aN
	goto a
j:
	ag = 0
	m.StepsLeft = b - 1
	aM = Fn3044(m, l0, j, ag, ag)
	a = m.M
	b = m.StepsLeft
	d = aM
	goto a
d:
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(Y)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(Y)
	if v != 0 {
		goto x
	}
	Z = X
y:
	aO = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = aO
	goto e
h:
	if uint32(V) < 2 {
		goto b
	}
	X = 0
	v = W
	goto d
l:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ao == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = -2
	D = f * -1640531527
	if uint32(D) <= 1 {
		goto z
	}
	n = D & C
A:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(uint32(n) >> (uint(E) % 32))
	r = *(*int32)(unsafe.Add(a, uint32(l+q<<2)))
	if r == 0 {
		goto b
	}
	F = 32 - E
	if l != 0 {
		goto B
	}
	G = 0
C:
	H = l + G<<2
	if n == r&-2 {
		goto D
	}
E:
	J = -1
	K = int32(int64(J<<(uint(F)%32)) ^ int64(J))
	L = K & (q + 1)
	N = *(*int32)(unsafe.Add(a, uint32(l+L<<2)))
	if N == 0 {
		goto b
	}
	s = 2
	t = L
	u = N
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == u&-2 {
		goto G
	}
H:
	P = (s + t) & K
	Q = *(*int32)(unsafe.Add(a, uint32(l+P<<2)))
	if Q != 0 {
		s = s + 1
		t = P
		u = Q
		goto F
	}
	goto b
z:
	n = C
	goto A
B:
	G = int32(1) << (uint(F) % 32)
	goto C
D:
	I = H + q<<4
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if f == ap {
		V = r
		W = I
		goto h
	}
	goto E
G:
	O = H + t<<4
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if f == aq {
		V = u
		W = O
		goto h
	}
	goto H
x:
	Z = v
	goto y
n:
	au = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	aP = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = aP
	goto e
o:
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	goto p
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay)+74)) = uint8(az)
	d = h
	goto a
r:
	m.StepsLeft = b - 1
	aB = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		d = h
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = aC + 1
	goto s
u:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+44)))
	if aJ == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aK = Fn3382(m, af+32, 1)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		d = h
		goto a
	}
	goto g
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+44)))
	if aH == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aI = Fn3382(m, ae+32, 0)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto g
	}
	d = h
	goto a
}
func Fn3146(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, al, j, k, P, am, an, ao, ap, aq, Q, t, ar, as, at int32
	var R, au, u, l, av, aw, v, ax, w, S, ay, g, x, T, az, aA int32
	var aB, U, aC, aD, aE, V, y, aF, W, d, aG, n, o, X, aH, aI int32
	var aJ, aK, aL, Y, z, aM, aN, aO, Z, aP, A, p, aQ, aR, B, aS int32
	var C, aa, aT, h, D, ab, aU, aV, aW, ac, aX, aY, aZ, ad, E, a0 int32
	var ae, e, a1, q, r, af, a2, a3, a4, a5, a6, ag, F, a7, a8, a9 int32
	var ah, ba, G, s, bb, bc, H, bd, I, ai, be, i, J, aj, bf, bg int32
	var bh, ak, bi, bj, bk, K, L, bl, f, N, bm, bn int32
	switch l1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8591987
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(bm)+74)) = uint8(bn)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return f
k:
	ae = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	q = a1 | 74
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = r + 1
	if af < ae {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if r == a4 {
		goto m
	}
	ag = af
n:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ag
	F = q << 3
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[17]))))
	if a7&1 != 0 {
		goto o
	}
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(a9+r))) = uint8(q)
	ah = int32(*(*int8)(unsafe.Add(a, uint32(F)+uint32(_consts[18]))))
	if 0 <= ah {
		s = ah
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(ba+r)+1)))
	if 3 <= uint32(q-131) {
		goto q
	}
	s = G + 3
c:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(F)+uint32(_consts[19]))))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+184))
	H = bb + (bc - s)
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = H
	bd = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(bd) < uint32(H) {
		goto r
	}
s:
	I = 1
f:
	if I == 0 {
		f = ae
		goto a
	}
	ai = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if be != ai {
		f = ai
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aj = J + 1
	if aj < 0 {
		N = i
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if J == bf {
		goto t
	}
	ak = aj
u:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ak
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = 226
	*(*uint8)(unsafe.Add(a, uint32(bi+J))) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(i)+184))
	K = 1
	L = bk - K
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = L
	bl = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(L) <= uint32(bl) {
		f = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = L
	f = K
	goto a
j:
	W = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	n = aG | 70
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = o + 1
	if X < W {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o == aJ {
		goto w
	}
	Y = X
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	z = n << 3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[17]))))
	if aM&1 != 0 {
		goto y
	}
z:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(aO+o))) = uint8(n)
	Z = int32(*(*int8)(unsafe.Add(a, uint32(z)+uint32(_consts[18]))))
	if 0 <= Z {
		p = Z
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(aP+o)+1)))
	if 3 <= uint32(n-131) {
		goto A
	}
	p = A + 3
d:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(z)+uint32(_consts[19]))))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+184))
	B = aQ + (aR - p)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = B
	aS = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(aS) < uint32(B) {
		goto B
	}
C:
	C = 1
g:
	if C == 0 {
		f = W
		goto a
	}
	aa = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aT != aa {
		f = aa
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ab = D + 1
	if ab < 0 {
		N = h
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if D == aU {
		goto D
	}
	ac = ab
E:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ac
	aX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aY = 226
	*(*uint8)(unsafe.Add(a, uint32(aX+D))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+184))
	ad = 1
	E = aZ - ad
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = E
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(E) <= uint32(a0) {
		f = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = E
	m.StepsLeft = b
	return 1
i:
	O = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	j = (al + 65) & 67
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = k + 1
	if P < O {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k == ao {
		goto G
	}
	Q = P
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	t = j << 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[17]))))
	if ar&1 != 0 {
		goto I
	}
J:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(at+k))) = uint8(j)
	R = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[18]))))
	if 0 <= R {
		l = R
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(au+k)+1)))
	if 3 <= uint32(j-131) {
		goto K
	}
	l = u + 3
e:
	av = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[19]))))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+184))
	v = av + (aw - l)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = v
	ax = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(ax) < uint32(v) {
		goto L
	}
M:
	w = 1
h:
	if w == 0 {
		f = O
		goto a
	}
	S = 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ay != S {
		f = S
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	T = x + 1
	if T < 0 {
		N = g
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if x == az {
		goto N
	}
	U = T
O:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = U
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aD = 226
	*(*uint8)(unsafe.Add(a, uint32(aC+x))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(g)+184))
	V = 1
	y = aE - V
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = y
	aF = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(y) <= uint32(aF) {
		f = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = y
	m.StepsLeft = b
	return 1
F:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+74)) = uint8(an)
	w = 0
	goto h
G:
	m.StepsLeft = b - 1
	ap = Fn2959(m, c+12, 1)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
		Q = aq + 1
		goto H
	}
	w = 0
	goto h
I:
	as = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = as + 1
	goto J
K:
	if j == 227 {
		l = u
		goto e
	}
	l = u + 2
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = v
	goto M
N:
	m.StepsLeft = b - 1
	aA = Fn11124(m, g+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		f = 0
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	U = aB + 1
	goto O
v:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+74)) = uint8(aI)
	C = 0
	goto g
w:
	m.StepsLeft = b - 1
	aK = Fn2959(m, d+12, 1)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
		Y = aL + 1
		goto x
	}
	C = 0
	goto g
y:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = aN + 1
	goto z
A:
	if n == 227 {
		p = A
		goto d
	}
	p = A + 2
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = B
	goto C
D:
	m.StepsLeft = b - 1
	aV = Fn11124(m, h+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		f = 0
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ac = aW + 1
	goto E
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(a2)+74)) = uint8(a3)
	I = 0
	goto f
m:
	m.StepsLeft = b - 1
	a5 = Fn2959(m, e+12, 1)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
		ag = a6 + 1
		goto n
	}
	I = 0
	goto f
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = a8 + 1
	goto p
q:
	if q == 227 {
		s = G
		goto c
	}
	s = G + 2
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = H
	goto s
t:
	m.StepsLeft = b - 1
	bg = Fn11124(m, i+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		f = 0
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ak = bh + 1
	goto u
}
func Fn3149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, n, aN, k, e, aO, Y, l, Z, aP, aQ, aR, aS, aT, aa, aU int32
	var aV, aW, aX, G, ab, ac, aY, ad, aZ, a0, ae, a1, a2, H, a3, I int32
	var c, p, af, ag, J, q, ah, r, ai, a4, a5, a6, a7, a8, a9, aj int32
	var ba, bb, ak, bc, bd, s, t, al, am, be, u, an, ao, K, v, ap int32
	var aq, bf, ar, bg, as, h, L, at, bh, bi, bj, bk, bl, au, bm, bn int32
	var bo, N, bp, f, w, av, bq, br, bs, bt, bu, aw, O, bv, bw, bx int32
	var ax, by, P, x, bz, bA, Q, bB, R, g, y, ay, bC, bD, bE, bF int32
	var bG, az, S, bH, bI, bJ, aA, bK, T, z, bL, bM, U, bN, V, A int32
	var d, aB, aC, W, B, aD, C, aE, bO, bP, bQ, bR, bS, bT, aF, bU int32
	var bV, aG, bW, bX, o, D, aH, aI, bY, E, aJ, aK, X, F, aL, aM int32
	var i int32
	_ = aY
	j = l1
	n = 0
	aN = m.G0
	k = aN - 16
	m.G0 = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = 153
	Y = l0 + 24
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Z = l + 5
	if Z < n {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(aR-l) <= 4 {
		goto m
	}
	aa = Z
n:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aa
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if aU&1 != 0 {
		goto o
	}
p:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(aW+l))) = uint8(aO)
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(Y)))
	if G != -1 {
		goto q
	}
	ac = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l+aX)+1)) = ac
	*(*int32)(unsafe.Add(a, uint32(Y))) = l
	aY = 25498184
	ad = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	if 0 <= ad {
		ae = ad
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+l)+1)))
	ae = a0 + 2
s:
	a1 = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	H = a1 + (a2 - ae)
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = H
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(a3) < uint32(H) {
		goto t
	}
u:
	I = 1
g:
	if I == 0 {
		i = n
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != -1 {
		goto v
	}
	ar = c
w:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+184)) = bg + as
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	at = L + as
	if at < 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if L == bj {
		goto y
	}
	au = at
z:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = au
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = 226
	*(*uint8)(unsafe.Add(a, uint32(bm+L))) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(h)+184))
	N = bo - 1
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = N
	bp = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(bp) < uint32(N) {
		goto A
	}
B:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	av = w + 1
	if av < 0 {
		goto C
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if w == bs {
		goto D
	}
	aw = av
E:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aw
	O = j << 3
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[17]))))
	if bv&1 != 0 {
		goto F
	}
G:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*uint8)(unsafe.Add(a, uint32(bx+w))) = uint8(j)
	ax = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[18]))))
	if 0 <= ax {
		x = ax
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(by+w)+1)))
	if 3 <= uint32(j-131) {
		goto H
	}
	x = P + 3
c:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[19]))))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+184))
	Q = bz + (bA - x)
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = Q
	bB = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(bB) < uint32(Q) {
		goto I
	}
J:
	R = 1
h:
	if R == 0 {
		i = n
		goto a
	}
	if l2 == 0 {
		goto K
	}
L:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == -1 {
		goto M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aB
	aC = k + 12
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	B = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if B == aB {
		goto i
	}
	aD = B + 5
	if aD < B {
		goto N
	}
	if W != aD {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = B
	o = 1
d:
	if o == 0 {
		i = o
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = D - A
	aI = 0
	if base.B2i32(aH < D)^base.B2i32(aI < A) == aI {
		goto O
	}
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = k + 16
	m.StepsLeft = b
	return i
l:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+74)) = uint8(aQ)
	I = 0
	goto g
m:
	m.StepsLeft = b - 1
	aS = Fn2959(m, e+12, 5)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
		aa = aT + 5
		goto n
	}
	I = 0
	goto g
o:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = aV + 1
	goto p
P:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ab = G - l
	if base.B2i32(ab < G) != base.B2i32(0 < l) {
		goto P
	}
	ac = ab
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = H
	goto u
v:
	af = -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	ag = k + 8
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if q == af {
		goto j
	}
	ah = q + 5
	if ah < q {
		goto Q
	}
	if J != ah {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = q
	s = 1
e:
	if s == 0 {
		i = n
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = t - p
	am = 0
	if base.B2i32(al < t)^base.B2i32(am < p) == am {
		goto R
	}
S:
	goto b
Q:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = J
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = r + 5
	if ai < 0 {
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+300))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(a7-r) <= 4 {
		goto U
	}
	aj = ai
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = 151
	*(*uint8)(unsafe.Add(a, uint32(ba+r))) = uint8(bb)
	ak = *(*int32)(unsafe.Add(a, uint32(c)+184))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(bc) < uint32(ak) {
		goto W
	}
X:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bd+r)+1)) = a6
	s = 1
	goto e
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4)+74)) = uint8(a5)
	s = 0
	goto e
U:
	m.StepsLeft = b - 1
	a8 = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
		aj = a9 + 5
		goto V
	}
	s = 0
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ak
	goto X
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = bf
	goto w
R:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = p
	an = al
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = u + (be + 1)
	K = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	if K == 0 {
		goto Y
	}
	v = u + K
	if base.B2i32(K < 0) != base.B2i32(v < u) {
		goto b
	}
	ap = t - v
	aq = 0
	if base.B2i32(ap < t)^base.B2i32(aq < v) == aq {
		u = v
		an = ap
		goto Z
	}
	goto S
x:
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(bh)+74)) = uint8(bi)
	i = n
	goto a
y:
	m.StepsLeft = b - 1
	bk = Fn11124(m, h+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		i = n
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	au = bl + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = N
	goto B
C:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(bq)+74)) = uint8(br)
	R = 0
	goto h
D:
	m.StepsLeft = b - 1
	bt = Fn2959(m, f+12, 1)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
		aw = bu + 1
		goto E
	}
	R = 0
	goto h
F:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+300))
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = bw + 1
	goto G
H:
	if j == 227 {
		x = P
		goto c
	}
	x = P + 2
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = Q
	goto J
K:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ay = y + 1
	if ay < 0 {
		goto aa
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if y == bE {
		goto ab
	}
	az = ay
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = az
	S = j << 3
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[17]))))
	if bH&1 != 0 {
		goto ad
	}
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*uint8)(unsafe.Add(a, uint32(bJ+y))) = uint8(j)
	aA = int32(*(*int8)(unsafe.Add(a, uint32(S)+uint32(_consts[18]))))
	if 0 <= aA {
		z = aA
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(bK+y)+1)))
	if 3 <= uint32(j-131) {
		goto af
	}
	z = T + 3
f:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(S)+uint32(_consts[19]))))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+184))
	U = bL + (bM - z)
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = U
	bN = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(bN) < uint32(U) {
		goto ag
	}
ah:
	V = 1
k:
	if V == 0 {
		i = n
		goto a
	}
	goto L
aa:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC)+74)) = uint8(bD)
	V = 0
	goto k
ab:
	m.StepsLeft = b - 1
	bF = Fn2959(m, g+12, 1)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		bG = *(*int32)(unsafe.Add(a, uint32(g)+20))
		az = bG + 1
		goto ac
	}
	V = 0
	goto k
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+300))
	*(*int32)(unsafe.Add(a, uint32(g)+300)) = bI + 1
	goto ae
af:
	if j == 227 {
		z = T
		goto f
	}
	z = T + 2
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = U
	goto ah
M:
	i = 1
	goto a
N:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(aC))) = W
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = W
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = C + 5
	if aE < 0 {
		goto ai
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+300))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(bR-C) <= 4 {
		goto aj
	}
	aF = aE
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aF
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = 151
	*(*uint8)(unsafe.Add(a, uint32(bU+C))) = uint8(bV)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+184))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(bW) < uint32(aG) {
		goto al
	}
am:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bX+C)+1)) = bQ
	o = 1
	goto d
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(bO)+74)) = uint8(bP)
	o = 0
	goto d
aj:
	m.StepsLeft = b - 1
	bS = Fn2959(m, d+12, 5)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
		aF = bT + 5
		goto ak
	}
	o = 0
	goto d
al:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = aG
	goto am
O:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = A
	aJ = aH
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = bY + 1 + E
	X = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	if X == 0 {
		i = o
		goto a
	}
	F = X + E
	if base.B2i32(X < 0) != base.B2i32(F < E) {
		goto b
	}
	aL = D - F
	aM = 0
	if base.B2i32(aL < D)^base.B2i32(aM < F) == aM {
		E = F
		aJ = aL
		goto an
	}
	goto b
	goto b
}
func Fn3161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, b, o, p, q, h, c, r, s, t, u, d, v, w, e, x int32
	var i, j, y, f, z, A, g, B, k, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(b)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = l0 + 132
	h = *(*int32)(unsafe.Add(a, uint32(l5)+440))
	*(*int32)(unsafe.Add(a, uint32(l5)+440)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&4 != 0 {
		goto b
	}
c:
	return l0
d:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if s&6656 != 512 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if t == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 24
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
	i = *(*int32)(unsafe.Add(a, uint32(l5)+444))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+444)) = i + j
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
a:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if y != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f + 20
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0 + 60
	A = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = B
	k = *(*int32)(unsafe.Add(a, uint32(l5)+444))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+444)) = k + l
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = k
	goto c
}
func Fn3311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, q, r, g, s, ah, f, I, t, J, u, v, ai, c, K int32
	var L, aj, ak, al, am, N, an, ao, O, P, w, x, Q, R, y, z int32
	var S, A, k, ap, aq, T, d, ar, U, as, at, au, V, l, h, B int32
	var n, W, X, av, aw, i, o, C, Y, Z, ax, D, ay, aa, az, aA int32
	var j, p, E, ab, ac, aB, F, aC, aD, ad, ae, aE, af, aF, aG, ag int32
	var e, aH, aI, aJ int32
	G = 0
	H = l1 & 224
	if H == 192 {
		goto d
	}
	if l1&240 == 224 {
		goto e
	}
	if l1&248 != 240 {
		goto f
	}
	q = 1
	r = 7
	g = 3
	s = 65536
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	I = ah - f
	if uint32(g) <= uint32(I) {
		goto g
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f - u
	v = (I + u) & 255
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if v == 2 {
		goto h
	}
	K = 8506024
i:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = K
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(L)
	aj = 30768
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1&15)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1&240)>>4))+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(L)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(am)
	if g+u == 2 {
		goto j
	}
	N = 8452466
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 25
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 23
	m.StepsLeft = b - 1
	Fn3305(m, l0, v, 335, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
f:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aE - af
	aF = 0
	aG = m.G0
	ag = 16
	e = aG - ag
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aF)
	aH = 30768
	*(*uint16)(unsafe.Add(a, uint32(e)+11)) = uint16(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1&15)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1&240)>>4))+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 11
	m.StepsLeft = b - 1
	Fn3305(m, l0, af, 334, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + ag
	m.StepsLeft = b
	return 0
d:
	q = G
	r = 31
	g = 1
	s = 128
	goto c
e:
	q = G
	r = 15
	g = 2
	s = 2048
	goto c
a:
	if base.B2i32(l&32736 != 864)&base.B2i32(uint32(B) <= 1114111) == 0 {
		goto l
	}
	if uint32(h) < uint32(s) {
		goto m
	}
	if h&2097150 == 8232 {
		goto n
	}
	ad = h
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	ae = 1
p:
	m.StepsLeft = b
	return ae
q:
	V = y << 6
	l = y
	h = V | S&63
	B = V
	n = z
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = A - k
	ap = 0
	aq = m.G0
	T = 16
	d = aq - T
	m.G0 = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(ar+k-1))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ap)
	as = 30768
	*(*uint16)(unsafe.Add(a, uint32(d)+11)) = uint16(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(U&15)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>4))+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 11
	m.StepsLeft = b - 1
	Fn3305(m, l0, k, 336, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + T
	m.StepsLeft = b
	return 0
r:
	O = l1 & r
	P = O << 6
	w = P | J&63
	if H == 192 {
		goto s
	}
	x = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = x
	Q = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -65 < Q {
		A = x
		k = 3
		goto b
	}
	R = w << 6
	y = R | Q&63
	if q == 0 {
		goto t
	}
	z = f + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = z
	S = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if S <= -65 {
		goto q
	}
	A = z
	k = 4
	goto b
g:
	t = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = t
	J = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if J < -64 {
		goto r
	}
	A = t
	k = 2
	goto b
h:
	K = 8449531
	goto i
j:
	N = 8637602
	goto k
s:
	l = O
	h = w
	B = P
	n = t
	goto a
t:
	l = w
	h = y
	B = R
	n = x
	goto a
l:
	W = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = n - W
	if l&131040 == 864 {
		goto u
	}
	X = 8561246
v:
	av = 0
	aw = m.G0
	i = aw - 32
	m.G0 = i
	*(*uint8)(unsafe.Add(a, uint32(i)+31)) = uint8(av)
	o = h
	C = i + 29
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	Z = 15
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o&Z)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(C+Y))) = uint8(ax)
	D = C - Y
	if uint32(Z) < uint32(o) {
		o = int32(uint32(o) >> 4)
		C = D
		goto w
	}
	ay = 30768
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	m.StepsLeft = b - 1
	Fn3305(m, l0, W, 337, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 32
	m.StepsLeft = b
	return 0
u:
	X = 8502864
	goto v
m:
	aa = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = n - aa
	az = 0
	aA = m.G0
	j = aA - 32
	m.G0 = j
	*(*uint8)(unsafe.Add(a, uint32(j)+31)) = uint8(az)
	p = h
	E = j + 29
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	ac = 15
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p&ac)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(E+ab))) = uint8(aB)
	F = E - ab
	if uint32(ac) < uint32(p) {
		p = int32(uint32(p) >> 4)
		E = F
		goto x
	}
	aC = 30768
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8477703
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	m.StepsLeft = b - 1
	Fn3305(m, l0, aa, 337, j)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + 32
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	aD = Fn11132(m, l0, 940)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		ae = 0
		goto p
	}
	ad = 10
	goto o
}
func Fn3410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var ab uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, H, s, a6, cZ, a7, a8, v, a9, c0, h, ba, bb, c1, bc, ac int32
	var ad, ae, I, J, w, bd, c2, af, ag, ah, c3, be, c4, bf, bg, bh int32
	var c5, l, bi, ai, K, bj, c6, bk, bl, L, c7, bm, bn, bo, bp, aj int32
	var ak, al, bq, am, c8, an, N, c9, ao, ap, da, db, dc, dd, br, de int32
	var df, dg, dh, bs, di, q, dj, bt, c, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, bu, bv, dt, bw, bx, x, by, du, i, bz, bA, dv, bB, aq int32
	var ar, as, O, P, y, bC, dw, at, au, av, dx, bD, dy, bE, bF, bG int32
	var aw, t, o, bH, dz, bI, bJ, z, j, bK, bL, dA, bM, ax, ay, az int32
	var Q, R, A, bN, dB, aA, aB, aC, dC, bO, dD, bP, bQ, bR, bS, bT int32
	var dE, bU, bV, B, bW, dF, g, dG, bX, bY, dH, bZ, aD, aE, aF, S int32
	var T, C, b0, dI, aG, aH, aI, dJ, b1, dK, b2, b3, b4, dL, n, b5 int32
	var aJ, U, b6, dM, b7, b8, V, dN, b9, ca, cb, cc, aK, aL, aM, cd int32
	var aN, dO, aO, W, dP, aP, aQ, dQ, dR, ce, dS, dT, dU, dV, cf, dW int32
	var r, dX, cg, d, dY, dZ, d0, d1, d2, d3, d4, d5, d6, ch, ci, d7 int32
	var cj, ck, D, k, cl, cm, d8, cn, aR, aS, aT, X, Y, E, co, d9 int32
	var aU, aV, aW, ea, cp, eb, cq, cr, cs, ct, cu, cv, cw, cx, ec, cy int32
	var aX, aY, cz, ed, ee, cA, aZ, u, a0, p, a1, ef, cB, Z, cC, cD int32
	var eg, eh, cE, cF, aa, cG, cH, cI, F, cJ, cK, ei, cL, ej, a2, cM int32
	var G, cN, ek, cO, cP, el, em, cQ, en, eo, cR, ep, eq, er, es, a3 int32
	var et, eu, cS, ev, cT, ew, cU, cV, ex, ey, cW, ez, eA, cX, eB, eC int32
	var eD, eE, a4, eF, eG, cY, eH int32
	var e, f int64
	_, _, _, _, _, _ = c9, dP, et, ev, eF, eH
	if l3 == 0 {
		goto q
	}
	aw = 16
	t = l0 + aw
	o = l0 + 24
	if uint32(l2) < 32 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(l2)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ew = m.G1
	cU = 40
	*(*int32)(unsafe.Add(a, uint32(ew+cU))) = cT
	cV = 8530256
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex+cU)))
	m.StepsLeft = b - 1
	cW = Fn927(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, _consts[26]))
	if ez < 0 {
		goto s
	}
	m.StepsLeft = b - 1
	eA = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cX = eA
t:
	eB = *(*int32)(unsafe.Add(a, _consts[27]))
	eC = *(*int32)(unsafe.Add(a, _consts[28]))
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if eD == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	eE = Fn1018(m, cV)
	a = m.M
	b = m.StepsLeft
	a4 = 25925896
	m.StepsLeft = b - 1
	eF = Fn985(m, cV, eE, 1, a4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a4)
	a = m.M
	b = m.StepsLeft
u:
	m.StepsLeft = b - 1
	eG = Fn1018(m, cW)
	a = m.M
	b = m.StepsLeft
	cY = 25925896
	m.StepsLeft = b - 1
	eH = Fn985(m, cW, eG, 1, cY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = eC
	*(*int32)(unsafe.Add(a, _consts[27])) = eB
	if base.B2i32(cX == 0) == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ek = m.G1
	cO = 40
	*(*int32)(unsafe.Add(a, uint32(ek+cO))) = cN
	cP = 8530192
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el+cO)))
	m.StepsLeft = b - 1
	cQ = Fn927(m, em)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, _consts[26]))
	if en < 0 {
		goto x
	}
	m.StepsLeft = b - 1
	eo = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cR = eo
y:
	ep = *(*int32)(unsafe.Add(a, _consts[27]))
	eq = *(*int32)(unsafe.Add(a, _consts[28]))
	er = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if er == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	es = Fn1018(m, cP)
	a = m.M
	b = m.StepsLeft
	a3 = 25925896
	m.StepsLeft = b - 1
	et = Fn985(m, cP, es, 1, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a3)
	a = m.M
	b = m.StepsLeft
z:
	m.StepsLeft = b - 1
	eu = Fn1018(m, cQ)
	a = m.M
	b = m.StepsLeft
	cS = 25925896
	m.StepsLeft = b - 1
	ev = Fn985(m, cQ, eu, 1, cS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = eq
	*(*int32)(unsafe.Add(a, _consts[27])) = ep
	if base.B2i32(cR == 0) == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return G
a:
	ct = 16
	if uint32(l2) < 32 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(l2)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a5 = 16
	H = l0 + 20
	s = l0 + 96
	if uint32(l2) < 32 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(l2)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if uint32(v) <= uint32(a5) {
		goto a
	}
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+288))))
	if c5 != 0 {
		goto G
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+299)))
	if da == 0 {
		goto H
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	if dc != 1 {
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if dd == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3248)))
	if de == 0 {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(br)+3244))
	if df != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dg = Fn3432(m, l0, 0, l2)
	a = m.M
	b = m.StepsLeft
	if dg != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	dh = Fn3433(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		goto a
	}
	bs = 0
	di = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if di != 0 {
		G = bs
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dj = m.G0
	bt = 176
	c = dj - bt
	m.G0 = c
	m.StepsLeft = b - 1
	dk = Fn3481(m, q+4544)
	a = m.M
	b = m.StepsLeft
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = e
	dl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = e
	m.StepsLeft = b - 1
	dm = Fn3480(m, dl, c+80)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = e
	dn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e
	m.StepsLeft = b - 1
	do = Fn3480(m, dn, c - -64)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	m.StepsLeft = b - 1
	dp = Fn3480(m, q+4616, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	m.StepsLeft = b - 1
	dq = Fn3480(m, q+4800, c+32)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	m.StepsLeft = b - 1
	dr = Fn3480(m, q+4864, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	m.StepsLeft = b - 1
	ds = Fn3480(m, q+4928, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + bt
	if (ds|(dr|(dq|(dp|(do|(dm|dk))))))&1 == 0 {
		G = bs
		goto b
	}
l:
	bu = 16
	if uint32(l2) < 32 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(l2)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a6 = l0 + 184
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	a7 = -1
	a8 = cZ & (a7 << (uint(l2) % 32))
	if a8 != 0 {
		goto J
	}
	v = a7
K:
	if uint32(v) <= uint32(a5) {
		goto L
	}
M:
	goto E
J:
	v = base.I32_ctz(a8)
	goto K
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(a6+v<<2)))
	if a9 != 0 {
		goto N
	}
	h = 0
O:
	m.StepsLeft = b - 1
	Fn3404(m, a6, v, h)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		goto P
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	bc = -2
	ac = c1 & bc
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad&bc)+16)) = ad&1 | h
Q:
	ae = 0
	I = h + 200
	J = s
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(I)))
	if w != 0 {
		goto S
	}
T:
	bf = 4
	bg = ae + 1
	if bg != 17 {
		ae = bg
		I = I + bf
		J = J + bf
		goto R
	}
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+272)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = bh
	goto M
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	h = c0 & -2
	goto O
P:
	bb = h | 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	goto Q
S:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if bd == 0 {
		goto U
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	af = -2
	ag = c2 & af
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ag
	be = c3 & af
	*(*int32)(unsafe.Add(a, uint32(be))) = ah
	*(*int32)(unsafe.Add(a, uint32(ah&af)+4)) = ah&1 | be
V:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+68))
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = int32(int64(c4) | int64(int32(1)<<(uint(ae)%32)))
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(J))) = w
	goto V
W:
	cT = bi
	goto i
G:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bi = Fn1044(m, l+6328)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn3413(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	bj = K & 128
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	bk = K & 15
	if bk == ai {
		ak = ai
		al = ai
		goto d
	}
	bl = m.G1
	L = bl + 52
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	if c7 != bm&1073741823 {
		ao = 63
		goto e
	}
	if K&3 != 1 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	if bn == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36]))) = bn - 1
	ap = 0
X:
	if ap == 0 {
		goto l
	}
	cN = ap
	goto j
e:
	ap = ao
	goto X
d:
	bq = l + 6332
Y:
	ab++
	if ab&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	c8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bq))), base.Ui32(am), base.Ui32(ak)))
	if am != c8 {
		goto Y
	}
	an = 0
	if base.B2i32(bk == an)|base.B2i32(bj == an) == an {
		goto Z
	}
aa:
	N = 0
	if base.B2i32(c6 == N)&base.B2i32(N <= am) != 0 {
		ao = N
		goto e
	}
	c9 = base.AtomicNotify(m, bq, int32(0), int32(1))
	ao = N
	goto e
m:
	if bj != 0 {
		goto ab
	}
ac:
	bo = bm << 1 & (K << 29) >> 31 & 2147483647
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aj
	if aj == bl+124 {
		ak = bo
		al = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj-4))) = bp
	ak = bo
	al = L
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = l + 6344
	goto ac
Z:
	*(*int32)(unsafe.Add(a, uint32(al)+80)) = 0
	goto aa
H:
	db = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+299)) = uint8(db)
	goto l
ad:
	if base.B2i32(uint32(x) <= uint32(bu)) == 0 {
		goto F
	}
	goto a
I:
	bv = l0 + 184
	dt = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	bw = -1
	bx = dt & (bw << (uint(l2) % 32))
	if bx != 0 {
		goto ae
	}
	x = bw
af:
	if uint32(x) <= uint32(bu) {
		goto ag
	}
ah:
	goto ad
ae:
	x = base.I32_ctz(bx)
	goto af
ag:
	by = *(*int32)(unsafe.Add(a, uint32(bv+x<<2)))
	if by != 0 {
		goto ai
	}
	i = 0
aj:
	m.StepsLeft = b - 1
	Fn3404(m, bv, x, i)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if bz == 0 {
		goto ak
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	bB = -2
	aq = dv & bB
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar&bB)+16)) = ar&1 | i
al:
	as = 0
	O = i + 200
	P = s
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(O)))
	if y != 0 {
		goto an
	}
ao:
	bE = 4
	bF = as + 1
	if bF != 17 {
		as = bF
		O = O + bE
		P = P + bE
		goto am
	}
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+272)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(i)+268)) = bG
	goto ah
ai:
	du = *(*int32)(unsafe.Add(a, uint32(by)+16))
	i = du & -2
	goto aj
ak:
	bA = i | 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	goto al
an:
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if bC == 0 {
		goto ap
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	at = -2
	au = dw & at
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	dx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(au))) = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = au
	bD = dx & at
	*(*int32)(unsafe.Add(a, uint32(bD))) = av
	*(*int32)(unsafe.Add(a, uint32(av&at)+4)) = av&1 | bD
aq:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(s)+68))
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = int32(int64(dy) | int64(int32(1)<<(uint(as)%32)))
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(P))) = y
	goto aq
ar:
	if uint32(z) <= uint32(aw) {
		goto a
	}
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = 16
	if uint32(l2) < 32 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(l2)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bH = l0 + 184
	dz = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	bI = -1
	bJ = dz & (bI << (uint(l2) % 32))
	if bJ != 0 {
		goto au
	}
	z = bI
av:
	if uint32(z) <= uint32(aw) {
		goto aw
	}
ax:
	goto ar
au:
	z = base.I32_ctz(bJ)
	goto av
aw:
	j = *(*int32)(unsafe.Add(a, uint32(bH+z<<2)))
	m.StepsLeft = b - 1
	Fn3404(m, bH, z, j)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if bK == 0 {
		goto ay
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	bM = -2
	ax = dA & bM
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay&bM)+16)) = ay&1 | j
az:
	az = 0
	Q = j + 200
	R = o
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(Q)))
	if A != 0 {
		goto aB
	}
aC:
	bP = 4
	bQ = az + 1
	if bQ != 17 {
		az = bQ
		Q = Q + bP
		R = R + bP
		goto aA
	}
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+272)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(j)+268)) = bR
	goto ax
ay:
	bL = j | 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	goto az
aB:
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if bN == 0 {
		goto aD
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aA = -2
	aB = dB & aA
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(aB))) = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aB
	bO = dC & aA
	*(*int32)(unsafe.Add(a, uint32(bO))) = aC
	*(*int32)(unsafe.Add(a, uint32(aC&aA)+4)) = aC&1 | bO
aE:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(o)+68))
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = int32(int64(dD) | int64(int32(1)<<(uint(az)%32)))
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(R))) = A
	goto aE
aF:
	if uint32(B) <= uint32(bS) {
		goto a
	}
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+288))))
	if dL != 0 {
		goto aG
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	if dQ != 1 {
		goto f
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if dR == 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+3248)))
	if dS == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ce)+3244))
	if dT != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	dU = Fn3432(m, l0, 1, l2)
	a = m.M
	b = m.StepsLeft
	if dU != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	dV = Fn3433(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if dV != 0 {
		goto a
	}
	cf = 0
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if dW != 0 {
		G = cf
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dX = m.G0
	cg = 176
	d = dX - cg
	m.G0 = d
	m.StepsLeft = b - 1
	dY = Fn3481(m, r+4544)
	a = m.M
	b = m.StepsLeft
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = f
	dZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = f
	m.StepsLeft = b - 1
	d0 = Fn3480(m, dZ, d+80)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = f
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = f
	m.StepsLeft = b - 1
	d2 = Fn3480(m, d1, d - -64)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f
	m.StepsLeft = b - 1
	d3 = Fn3480(m, r+4616, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	m.StepsLeft = b - 1
	d4 = Fn3480(m, r+4800, d+32)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	m.StepsLeft = b - 1
	d5 = Fn3480(m, r+4864, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	d6 = Fn3480(m, r+4928, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + cg
	if (d6|(d5|(d4|(d3|(d2|(d0|dY))))))&1 == 0 {
		G = cf
		goto b
	}
aH:
	ch = 16
	if uint32(l2) < 32 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(l2)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bT = l0 + 184
	dE = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	bU = -1
	bV = dE & (bU << (uint(l2) % 32))
	if bV != 0 {
		goto aJ
	}
	B = bU
aK:
	if uint32(B) <= uint32(bS) {
		goto aL
	}
aM:
	goto aF
aJ:
	B = base.I32_ctz(bV)
	goto aK
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(bT+B<<2)))
	if bW != 0 {
		goto aN
	}
	g = 0
aO:
	m.StepsLeft = b - 1
	Fn3404(m, bT, B, g)
	a = m.M
	b = m.StepsLeft
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+157)) = uint8(dG)
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if bX == 0 {
		goto aP
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	bZ = -2
	aD = dH & bZ
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE&bZ)+16)) = aE&1 | g
aQ:
	aF = 0
	S = g + 200
	T = o
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(S)))
	if C != 0 {
		goto aS
	}
aT:
	b2 = 4
	b3 = aF + 1
	if b3 != 17 {
		aF = b3
		S = S + b2
		T = T + b2
		goto aR
	}
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(g)+268)) = b4
	goto aM
aN:
	dF = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	g = dF & -2
	goto aO
aP:
	bY = g | 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	goto aQ
aS:
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b0 == 0 {
		goto aU
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	aG = -2
	aH = dI & aG
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(aH))) = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aH
	b1 = dJ & aG
	*(*int32)(unsafe.Add(a, uint32(b1))) = aI
	*(*int32)(unsafe.Add(a, uint32(aI&aG)+4)) = aI&1 | b1
aV:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(o)+68))
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = int32(int64(dK) | int64(int32(1)<<(uint(aF)%32)))
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(T))) = C
	goto aV
aG:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	b5 = Fn1044(m, n+6328)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		cT = b5
		goto i
	}
	m.StepsLeft = b - 1
	Fn3413(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	b6 = U & 128
	dM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	b7 = U & 15
	if b7 == aJ {
		aL = aJ
		aM = aJ
		goto g
	}
	b8 = m.G1
	V = b8 + 52
	dN = *(*int32)(unsafe.Add(a, uint32(V)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	if dN != b9&1073741823 {
		aP = 63
		goto h
	}
	if U&3 != 1 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	if ca == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36]))) = ca - 1
	aQ = 0
aW:
	if aQ == 0 {
		goto aH
	}
	cN = aQ
	goto j
h:
	aQ = aP
	goto aW
g:
	cd = n + 6332
aX:
	ab++
	if ab&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	dO = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cd))), base.Ui32(aN), base.Ui32(aL)))
	if aN != dO {
		goto aX
	}
	aO = 0
	if base.B2i32(b7 == aO)|base.B2i32(b6 == aO) == aO {
		goto aY
	}
aZ:
	W = 0
	if base.B2i32(dM == W)&base.B2i32(W <= aN) != 0 {
		aP = W
		goto h
	}
	dP = base.AtomicNotify(m, cd, int32(0), int32(1))
	aP = W
	goto h
n:
	if b6 != 0 {
		goto a0
	}
a1:
	cb = b9 << 1 & (U << 29) >> 31 & 2147483647
	cc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aK
	if aK == b8+124 {
		aL = cb
		aM = V
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aK-4))) = cc
	aL = cb
	aM = V
	goto g
a0:
	*(*int32)(unsafe.Add(a, uint32(V)+80)) = n + 6344
	goto a1
aY:
	*(*int32)(unsafe.Add(a, uint32(aM)+80)) = 0
	goto aZ
a2:
	if base.B2i32(uint32(D) <= uint32(ch)) == 0 {
		goto as
	}
	goto a
aI:
	ci = l0 + 184
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	cj = -1
	ck = d7 & (cj << (uint(l2) % 32))
	if ck != 0 {
		goto a3
	}
	D = cj
a4:
	if uint32(D) <= uint32(ch) {
		goto a5
	}
a6:
	goto a2
a3:
	D = base.I32_ctz(ck)
	goto a4
a5:
	k = *(*int32)(unsafe.Add(a, uint32(ci+D<<2)))
	m.StepsLeft = b - 1
	Fn3404(m, ci, D, k)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if cl == 0 {
		goto a7
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	cn = -2
	aR = d8 & cn
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(aS&cn)+16)) = aS&1 | k
a8:
	aT = 0
	X = k + 200
	Y = o
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(X)))
	if E != 0 {
		goto ba
	}
bb:
	cq = 4
	cr = aT + 1
	if cr != 17 {
		aT = cr
		X = X + cq
		Y = Y + cq
		goto a9
	}
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+272)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(k)+268)) = cs
	goto a6
a7:
	cm = k | 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	goto a8
ba:
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if co == 0 {
		goto bc
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	aU = -2
	aV = d9 & aU
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	ea = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(aV))) = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aV
	cp = ea & aU
	*(*int32)(unsafe.Add(a, uint32(cp))) = aW
	*(*int32)(unsafe.Add(a, uint32(aW&aU)+4)) = aW&1 | cp
bd:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(o)+68))
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = int32(int64(eb) | int64(int32(1)<<(uint(aT)%32)))
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(Y))) = E
	goto bd
o:
	G = cM
	goto b
be:
	m.StepsLeft = b - 1
	Fn10874(m, cJ, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn10874(m, u, 17)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cu = -1
	cv = cu << (uint(l2) % 32)
	if l3 != 0 {
		goto bk
	}
	cw = 96
bl:
	cx = l0 + cw
	ec = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	cy = cv & ec
	if cy != 0 {
		goto bm
	}
	aX = -1
bn:
	if uint32(ct) < uint32(aX) {
		goto bo
	}
	aY = aX
bp:
	if l3|base.B2i32(aY != -1) == 0 {
		goto bq
	}
	u = aY
	a0 = cx
br:
	if u == -1 {
		goto bs
	}
	if 17 <= uint32(u) {
		goto bj
	}
	p = *(*int32)(unsafe.Add(a, uint32(a0+u<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if ef == 1 {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l1 + a1
	m.StepsLeft = b - 1
	Fn3415(m, a0, p, u)
	a = m.M
	b = m.StepsLeft
	a2 = a1
p:
	cM = a2
	goto o
bk:
	cw = 24
	goto bl
bm:
	aX = base.I32_ctz(cy)
	goto bn
bo:
	aY = cu
	goto bp
bq:
	cz = 0
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+299)))
	if ed != 1 {
		a2 = cz
		goto p
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cA = ee & cv
	if cA != 0 {
		goto bv
	}
	aZ = -1
bw:
	if uint32(ct) < uint32(aZ) {
		a2 = cz
		goto p
	}
	u = aZ
	a0 = l0 + 24
	goto br
bv:
	aZ = base.I32_ctz(cA)
	goto bw
bs:
	cM = 0
	goto o
bt:
	cB = a1 + 4095
	Z = cB & -4096
	if Z == 0 {
		goto bi
	}
	cC = p & -4096
	if cC == Z {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, _consts[39]))
	eg = base.I32_rem_u_s(Z, cD)
	if eg != 0 {
		goto bg
	}
	eh = base.I32_rem_u_s(cC-Z, cD)
	if eh != 0 {
		goto bf
	}
	cE = p & -1048576
	cF = 12
	aa = int32(uint32(cB-cE) >> (uint(cF) % 32))
	cG = int32(uint32(p)>>(uint(cF)%32)) & 255
	if aa != cG {
		goto bx
	}
by:
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(ej)
	goto bu
bx:
	cH = 256
	if uint32(aa) <= uint32(cH) {
		goto bz
	}
	cI = aa
bA:
	F = aa
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(uint32(F) >> 5)
	if F == cI {
		goto be
	}
	cK = cE + 160 + cJ<<2
	ei = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = ei & base.I32_rotl(int32(-2), F)
	cL = F + 1
	if cG != cL {
		F = cL
		goto bB
	}
	goto by
bz:
	cI = cH
	goto bA
x:
	cR = 0
	goto y
A:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto B
s:
	cX = 0
	goto t
v:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn3416(m *base.Module, l0 int32, l1 int32) {
	var u uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bm, d, v, w, x, bn, bo, al, bp, h, am, an, ao, y, ap int32
	var aq, k, z, A, ar, bq, as, at, B, au, av, aw, C, D, ax, br int32
	var E, ay, az, i, c, bs, bt, bu, bv, aA, aB, bw, bx, aC, aD, by int32
	var bz, aE, aF, F, aG, G, aH, e, bA, bB, j, aI, H, aJ, l, aK int32
	var I, aL, J, aM, aN, aO, bC, aP, aQ, aR, aS, aT, K, L, N, aU int32
	var bD, aV, aW, aX, O, P, aY, bE, bF, aZ, a0, bG, bH, n, bI, bJ int32
	var f, Q, o, a1, bK, a2, a3, p, bL, a4, a5, a6, a7, R, S, T int32
	var U, V, bM, W, q, bN, X, Y, a8, bO, a9, bP, bQ, bR, Z, bS int32
	var bT, ba, bU, bV, bW, g, aa, r, bb, bX, bc, bd, s, bY, be, bf int32
	var bg, bh, ab, ac, ad, ae, af, bZ, ag, t, b0, ah, ai, b1, b2, bi int32
	var b3, b4, bj, b5, b6, bk, b7, b8, b9, ca, aj, cb, cc, bl, cd int32
	_, _, _, _, _, _ = bI, bN, bR, b0, cb, cd
	ak = 0
	bm = m.G0
	d = bm - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ak)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = v + 6328
	x = d + 4
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+48))))
	if bn != 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[41]))))
	an = 32 - am
	if h != 0 {
		goto r
	}
	ao = 0
s:
	y = h + ao<<2
	ap = -2
	aq = l1 * -480352335
	if uint32(aq) <= 1 {
		goto t
	}
	k = aq & ap
u:
	z = int32(uint32(k) >> (uint(am) % 32))
	A = y + z<<3
	ar = *(*int32)(unsafe.Add(a, uint32(h+z<<2)))
	if ar == 0 {
		i = A
		goto c
	}
	if k == ar&-2 {
		goto v
	}
w:
	as = -1
	at = int32(int64(as<<(uint(an)%32)) ^ int64(as))
	B = at & (z + 1)
	au = y + B<<3
	av = *(*int32)(unsafe.Add(a, uint32(h+B<<2)))
	if av == 0 {
		i = au
		goto c
	}
	aw = B
	C = 2
	D = au
	ax = av
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == ax&-2 {
		goto y
	}
z:
	E = (aw + C) & at
	ay = y + E<<3
	az = *(*int32)(unsafe.Add(a, uint32(h+E<<2)))
	if az != 0 {
		aw = E
		C = C + 1
		D = ay
		ax = az
		goto x
	}
	i = ay
c:
	c = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bt == 0 {
		goto A
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if c != bv {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&1 != 0 {
		goto B
	}
	aB = aA & -2
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = aB
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = -2
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(F&aG))) = G | F&aH
	*(*int32)(unsafe.Add(a, uint32(G&aG)+4)) = F | G&aH
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if bB == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	aI = -2
	H = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aJ = H * -480352335
	if uint32(aJ) <= 1 {
		goto D
	}
	l = aJ & aI
E:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	I = int32(uint32(l) >> (uint(aK) % 32))
	aL = j + I<<2
	J = *(*int32)(unsafe.Add(a, uint32(aL)))
	if J == 0 {
		goto a
	}
	aM = 32 - aK
	if j != 0 {
		goto F
	}
	aN = 0
G:
	aO = j + aN<<2
	if l == J&-2 {
		goto H
	}
I:
	aP = -1
	aQ = int32(int64(aP<<(uint(aM)%32)) ^ int64(aP))
	aR = aQ & (I + 1)
	aS = j + aR<<2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		goto a
	}
	K = 2
	L = aT
	N = aR
	aU = aS
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == L&-2 {
		goto K
	}
L:
	aV = (K + N) & aQ
	aW = j + aV<<2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		K = K + 1
		L = aX
		N = aV
		aU = aW
		goto J
	}
a:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bJ != 0 {
		goto M
	}
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bO == 1 {
		goto O
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bQ)+48)), base.Ui32(a8)))
P:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, _consts[43]))
	bT = base.I32_rem_u_s(Z, bS)
	if bT != 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ba == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, _consts[39]))
	bV = base.I32_rem_u_s(ba, bU)
	if bV != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return
l:
	bi = 8530192
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+40)))
	m.StepsLeft = b - 1
	bj = Fn927(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, _consts[26]))
	if b5 < 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	b6 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bk = b6
R:
	b7 = *(*int32)(unsafe.Add(a, _consts[27]))
	b8 = *(*int32)(unsafe.Add(a, _consts[28]))
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if b9 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	ca = Fn1018(m, bi)
	a = m.M
	b = m.StepsLeft
	aj = 25925896
	m.StepsLeft = b - 1
	cb = Fn985(m, bi, ca, 1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aj)
	a = m.M
	b = m.StepsLeft
S:
	m.StepsLeft = b - 1
	cc = Fn1018(m, bj)
	a = m.M
	b = m.StepsLeft
	bl = 25925896
	m.StepsLeft = b - 1
	cd = Fn985(m, bj, cc, 1, bl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = b8
	*(*int32)(unsafe.Add(a, _consts[27])) = b7
	if base.B2i32(bk == 0) == 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
V:
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b2+40))) = ai
	goto l
j:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8609941
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8610234
	base.Wasm_trap_unreachable()
	for {
	}
W:
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b1+40))) = Y
	goto l
X:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bW == 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = 0
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = r & 128
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = r & 15
	if bc == aa {
		ac = aa
		ad = aa
		goto d
	}
	bd = m.G1
	s = bd + 52
	bY = *(*int32)(unsafe.Add(a, uint32(s)+20))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bY != be&1073741823 {
		ah = 63
		goto e
	}
	if r&3 != 1 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bf == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bf - 1
	ai = 0
Y:
	if ai != 0 {
		goto V
	}
	goto k
f:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if c != bz {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE&1 != 0 {
		goto Z
	}
	aF = aE & -2
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = aF
	goto b
ab:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if by == 0 {
		goto X
	}
	goto f
ac:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if bw != 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if c != bx {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&1 != 0 {
		goto ad
	}
	aD = aC & -2
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = aD
	goto b
af:
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(bs+40))) = al
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bo != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	m.StepsLeft = b - 1
	al = Fn1044(m, w)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto af
	}
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+4)) = uint8(bp)
	goto q
r:
	ao = int32(1) << (uint(an) % 32)
	goto s
t:
	k = ap
	goto u
v:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if bq == l1 {
		i = A
		goto c
	}
	goto w
y:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if br == l1 {
		i = D
		goto c
	}
	goto z
A:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	switch bu - 1 {
	case 0:
		goto ac
	case 1:
		goto ab
	default:
		goto f
	}
B:
	aB = 0
	goto C
ad:
	aD = 0
	goto ae
Z:
	aF = 0
	goto aa
D:
	l = aI
	goto E
F:
	aN = int32(1) << (uint(aM) % 32)
	goto G
n:
	if uint32(O) < 2 {
		goto a
	}
	if O&1 != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
ai:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	aZ = 1
	a0 = bF - aZ
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))) = a0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	if bH != 0 {
		goto aj
	}
	n = 0
ak:
	if base.B2i32(uint32(n) < 5)|base.B2i32(uint32(int32(uint32(n)>>2)) < uint32(a0)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bI = Fn2608(m, e+6352, int32(uint32(n)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
H:
	bC = *(*int32)(unsafe.Add(a, uint32(aO+I<<3)))
	if bC == H {
		O = J
		P = aL
		goto n
	}
	goto I
K:
	bD = *(*int32)(unsafe.Add(a, uint32(aO+N<<3)))
	if bD == H {
		O = L
		P = aU
		goto n
	}
	goto L
ah:
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aY
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))) = bE + aY
	goto ai
aj:
	n = aZ << (uint(32-bG) % 32)
	goto ak
M:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = 0
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = o & 128
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = o & 15
	if a2 == Q {
		S = Q
		T = Q
		goto g
	}
	a3 = m.G1
	p = a3 + 52
	bL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bL != a4&1073741823 {
		X = 63
		goto h
	}
	if o&3 != 1 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a5 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a5 - 1
	Y = 0
al:
	if Y != 0 {
		goto W
	}
	goto N
h:
	Y = X
	goto al
g:
	U = f + 4
am:
	u++
	if u&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	bM = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(U))), base.Ui32(V), base.Ui32(S)))
	if V != bM {
		goto am
	}
	W = 0
	if base.B2i32(a2 == W)|base.B2i32(a1 == W) == W {
		goto an
	}
ao:
	q = 0
	if base.B2i32(bK == q)&base.B2i32(q <= V) != 0 {
		X = q
		goto h
	}
	bN = base.AtomicNotify(m, U, int32(0), int32(1))
	X = q
	goto h
o:
	if a1 != 0 {
		goto ap
	}
aq:
	a6 = a4 << 1 & (o << 29) >> 31 & 2147483647
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(a7))) = R
	if R == a3+124 {
		S = a6
		T = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(R-4))) = a7
	S = a6
	T = p
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = f + 16
	goto aq
an:
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = 0
	goto ao
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[45]))) = bP - a8
	goto P
e:
	ai = ah
	goto Y
d:
	ae = g + 4
ar:
	u++
	if u&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	bZ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ae))), base.Ui32(af), base.Ui32(ac)))
	if af != bZ {
		goto ar
	}
	ag = 0
	if base.B2i32(bc == ag)|base.B2i32(bb == ag) == ag {
		goto as
	}
at:
	t = 0
	if base.B2i32(bX == t)&base.B2i32(t <= af) != 0 {
		ah = t
		goto e
	}
	b0 = base.AtomicNotify(m, ae, int32(0), int32(1))
	ah = t
	goto e
m:
	if bb != 0 {
		goto au
	}
av:
	bg = be << 1 & (r << 29) >> 31 & 2147483647
	bh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ab
	if ab == bd+124 {
		ac = bg
		ad = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ab-4))) = bh
	ac = bg
	ad = s
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = g + 16
	goto av
as:
	*(*int32)(unsafe.Add(a, uint32(ad)+80)) = 0
	goto at
Q:
	bk = 0
	goto R
T:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto U
}
func Fn3545(m *base.Module, l0 int32, l1 int32) {
	var p uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ah, g, h, e, v, ai, aj, w, x, ak, al, am, y, z, A int32
	var i, B, C, an, D, E, ao, ap, d, F, aq, G, H, ar, as, at int32
	var I, J, j, K, L, au, N, O, av, aw, P, Q, ax, ay, az, q int32
	var R, f, S, T, aA, U, aB, V, W, l, n, X, Y, aC, aD, Z int32
	var aE, aF, r, o, aa, ab, k, s, ac, ad, ae, aG, t, aH, u, af int32
	var aI, ag, aJ, aK int32
	_, _, _, _, _ = am, ap, at, aw, aH
	c = l0 + 36
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = h & -1048576
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if ai != 0 {
		d = 0
		goto c
	}
	aj = 0
	w = int32(1) << (uint(int32(uint32(h)>>3)) % 32)
	x = v + int32(uint32(h)>>6)&16380 - 192
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if w&ak != 0 {
		d = aj
		goto c
	}
	al = 0
	am = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y&16 == al {
		d = h
		goto c
	}
	z = 0
	if y&32 == z {
		d = z
		goto c
	}
	A = h
f:
	p++
	if p&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B&16 == 0 {
		goto d
	}
	C = i & -1048576
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if an != 0 {
		goto d
	}
	D = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	E = C + int32(uint32(i)>>6)&16380 - 192
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if D&ao != 0 {
		goto d
	}
	ap = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(E))), base.Ui32(D)))
	if B&32 != 0 {
		A = i
		goto f
	}
d:
	d = 0
c:
	F = e & -1048576
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if aq != 0 {
		goto a
	}
	G = int32(1) << (uint(int32(uint32(e)>>3)) % 32)
	H = F + int32(uint32(e)>>6)&16380 - 192
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if G&ar != 0 {
		goto a
	}
	as = 0
	at = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(H))), base.Ui32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I&16 == as {
		goto g
	}
	if I&32 == 0 {
		goto a
	}
	J = e
h:
	p++
	if p&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if K&16 == 0 {
		goto a
	}
	L = j & -1048576
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if au != 0 {
		goto a
	}
	N = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	O = L + int32(uint32(j)>>6)&16380 - 192
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	if N&av != 0 {
		goto a
	}
	aw = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(N)))
	if K&32 != 0 {
		J = j
		goto h
	}
a:
	if d != 0 {
		g = d
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ah != P {
		Q = P - 1
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Q
		ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		ay = *(*int32)(unsafe.Add(a, uint32(ax+Q<<2)))
		g = ay & -8
		goto b
	}
	m.StepsLeft = b
	return
g:
	if d == 0 {
		g = e
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(az) < uint32(q+1) {
		goto i
	}
	Z = q
j:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(aE+Z<<2))) = d | 5
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aF + 1
	g = e
	goto b
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = o + 5352
	m.StepsLeft = b - 1
	ab = Fn1044(m, aa)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto l
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aJ+40))) = ab
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
i:
	R = 1
	f = R << (uint(0-base.I32_clz(q)) % 32)
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == S {
		l = f
		n = R
		goto e
	}
	T = 0
	if 1073741823 < uint32(f) {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	U = Fn1064(m, aA, f<<2)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(f) < uint32(V) {
		goto o
	}
	W = f
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	l = f
	n = 1
e:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = l - X
	if Y != 0 {
		goto q
	}
r:
	if n == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Z = aD
	goto j
m:
	l = S
	n = T
	goto e
n:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = aB
	n = T
	goto e
o:
	W = V
	goto p
q:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, aC+X<<2, int32(159), Y)
	goto r
s:
	g = e
	goto b
t:
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(aK+40))) = ag
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = d & -4096
	s = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if s&2 == 0 {
		goto u
	}
	t = s
v:
	aH = base.B2i32(r == 2)
	if r == 2 {
		goto w
	}
	u = 8
x:
	if t&u == 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	ag = Fn1046(m, aa)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto t
	}
	goto s
u:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+3456))
	ad = s | 2
	if ac != 0 {
		goto A
	}
	ae = ad
B:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+3456)) = k
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = aG
	goto v
A:
	ae = int32(uint32(ac)>>8)&16777200 | ad&15
	goto B
w:
	u = 4
	goto x
y:
	if r == 2 {
		goto C
	}
	af = -9
D:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t&af | u
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+3460)) = uint8(aI)
	goto z
C:
	af = -5
	goto D
}
func Fn3680(m *base.Module, l0 int32) int32 {
	var aH uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, L, N, t, aJ, O, aK, i, aL, P, aM, Q, R, S, u int32
	var T, aN, v, aO, aP, aQ, aR, aS, aT, aU, d, w, aV, aW, U, j int32
	var x, aX, f, V, aY, aZ, a0, a1, a2, W, a3, a4, a5, a6, a7, a8 int32
	var y, k, a9, e, z, l, X, ba, Y, Z, n, bb, aa, ab, ac, ad int32
	var A, B, C, D, E, bc, F, o, bd, G, H, be, bf, bg, p, bh int32
	var ae, bi, bj, bk, g, I, bl, af, h, bm, ag, ah, ai, bn, aj, bo int32
	var q, bp, ak, al, bq, br, am, bs, bt, an, bu, bv, bw, bx, J, by int32
	var bz, ao, bA, bB, ap, aq, bC, bD, ar, bE, bF, as, bG, bH, bI, bJ int32
	var K, bK, bL, at, bM, bN, r, bO int32
	var au, av, aw, bP, bQ, bR, ax, ay, az, bS, bT, aA, bU, bV, aB, aC int64
	var aD, s, aE, aF, aG int64
	_, _, _, _, _ = bd, by, bA, bK, bM
	aI = m.G0
	c = aI - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if L != 99 {
		q = L
		goto a
	}
	N = 10
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == aJ {
		q = N
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == t {
		goto j
	}
	g = t
	I = O
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	if uint32(I) <= uint32(g) {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = bl + g<<2
	h = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 16
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 1048568
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(ag) <= uint32(ah) {
		goto m
	}
	ai = ah
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm + ai
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aj = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 6864
	q = 99
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
l:
	bN = m.G0
	r = bN - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	m.StepsLeft = b - 1
	bO = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = bO
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bB = m.G1
	ap = 40
	*(*int32)(unsafe.Add(a, uint32(bB+ap))) = H
	aq = 8530192
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC+ap)))
	m.StepsLeft = b - 1
	ar = Fn927(m, bD)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, _consts[26]))
	if bE < 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bF = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	as = bF
q:
	bG = *(*int32)(unsafe.Add(a, _consts[27]))
	bH = *(*int32)(unsafe.Add(a, _consts[28]))
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if bI == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bJ = Fn1018(m, aq)
	a = m.M
	b = m.StepsLeft
	K = 25925896
	m.StepsLeft = b - 1
	bK = Fn985(m, aq, bJ, 1, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, K)
	a = m.M
	b = m.StepsLeft
r:
	m.StepsLeft = b - 1
	bL = Fn1018(m, ar)
	a = m.M
	b = m.StepsLeft
	at = 25925896
	m.StepsLeft = b - 1
	bM = Fn985(m, ar, bL, 1, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = bH
	*(*int32)(unsafe.Add(a, _consts[27])) = bG
	if base.B2i32(as == 0) == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bp = m.G1
	ak = 40
	*(*int32)(unsafe.Add(a, uint32(bp+ak))) = S
	al = 8530256
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq+ak)))
	m.StepsLeft = b - 1
	am = Fn927(m, br)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, _consts[26]))
	if bs < 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bt = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	an = bt
w:
	bu = *(*int32)(unsafe.Add(a, _consts[27]))
	bv = *(*int32)(unsafe.Add(a, _consts[28]))
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if bw == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bx = Fn1018(m, al)
	a = m.M
	b = m.StepsLeft
	J = 25925896
	m.StepsLeft = b - 1
	by = Fn985(m, al, bx, 1, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, J)
	a = m.M
	b = m.StepsLeft
x:
	m.StepsLeft = b - 1
	bz = Fn1018(m, am)
	a = m.M
	b = m.StepsLeft
	ao = 25925896
	m.StepsLeft = b - 1
	bA = Fn985(m, am, bz, 1, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = bv
	*(*int32)(unsafe.Add(a, _consts[27])) = bu
	if base.B2i32(an == 0) == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aK = m.G0
	i = aK - 16
	m.G0 = i
	aL = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	P = Fn918(m, aL, 1, i+8)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	au = *(*int64)(unsafe.Add(a, uint32(i)+8))
	av = 1000000000
	aw = base.I64_div_u_s(au, av)
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	bP = au - aw*av
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(bP)
B:
	m.G0 = i + 16
	bQ = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	bR = *(*int64)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	R = Q + 4472
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	m.StepsLeft = b - 1
	S = Fn1044(m, R)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto u
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(u)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(T)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = aN + T
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(v) <= uint32(aO) {
		goto f
	}
	m.StepsLeft = b - 1
	aP = Fn1587(m, l0+8, 1)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto f
	}
	k = 0
b:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a9 != 0 {
		goto C
	}
D:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if be == 1 {
		goto E
	}
F:
	if k == 0 {
		q = N
		goto a
	}
	bg = m.G0
	p = bg - 16
	m.G0 = p
	bh = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	ae = Fn918(m, bh, 1, p+8)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ax = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ay = 1000000000
	az = base.I64_div_u_s(ax, ay)
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	bS = ax - az*ay
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(bS)
H:
	m.G0 = p + 16
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	aA = 9223372036854775807
	bU = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	bV = *(*int64)(unsafe.Add(a, uint32(c)))
	aB = 1000000000
	aC = bU + bV*aB
	aD = bR*aB + bQ
	s = aC - aD
	if uint64(aA) <= uint64(s) {
		goto I
	}
	aE = s
J:
	if 0 < s {
		goto K
	}
	aF = s
L:
	if uint64(aD) < uint64(aC) {
		goto M
	}
	aG = aF
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = bT + aG
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = bk
	I = bj
	goto k
A:
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(aM+40))) = P
	goto B
f:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if aQ != 1 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(v) <= uint32(aR) {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	aT = Fn1587(m, l0+80, v-aS)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		k = 0
		goto b
	}
g:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	d = Fn3399(m, aU, c)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		y = u
		goto c
	}
	w = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if aV != w {
		f = u
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	U = Fn3399(m, aW, c)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		f = U
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1953789045
	*(*int64)(unsafe.Add(a, uint32(d))) = -8391460049216894069
	x = *(*int32)(unsafe.Add(a, uint32(j)+2936))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	if x != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(j)+2936)) = d
	aX = *(*int32)(unsafe.Add(a, uint32(j)+2940))
	*(*int32)(unsafe.Add(a, uint32(j)+2940)) = aX + 1
	k = 0
	goto b
c:
	k = y
	goto b
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(V)
	aY = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 6864
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(a0+a1<<2))) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2 + W
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if a3 != W {
		y = w
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(V)
	a4 = 4
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = a5 + 6864
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(a6+a7<<2))) = f
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a8 + 1
	y = w
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	goto P
C:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	X = l & 128
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = l & 15
	if Y == z {
		B = z
		C = z
		goto d
	}
	Z = m.G1
	n = Z + 52
	bb = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bb != aa&1073741823 {
		G = 63
		goto e
	}
	if l&3 != 1 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ab == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab - 1
	H = 0
Q:
	if H != 0 {
		goto o
	}
	goto D
e:
	H = G
	goto Q
d:
	D = e + 4
R:
	aH++
	if aH&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	bc = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(E), base.Ui32(B)))
	if E != bc {
		goto R
	}
	F = 0
	if base.B2i32(Y == F)|base.B2i32(X == F) == F {
		goto S
	}
T:
	o = 0
	if base.B2i32(ba == o)&base.B2i32(o <= E) != 0 {
		G = o
		goto e
	}
	bd = base.AtomicNotify(m, D, int32(0), int32(1))
	G = o
	goto e
i:
	if X != 0 {
		goto U
	}
V:
	ac = aa << 1 & (l << 29) >> 31 & 2147483647
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	if A == Z+124 {
		B = ac
		C = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A-4))) = ad
	B = ac
	C = n
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = e + 16
	goto V
S:
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = 0
	goto T
E:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn3397(m, bf)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(bi+40))) = ae
	goto H
I:
	aE = aA
	goto J
K:
	aF = int64(-9223372036854775807 - 1)
	goto L
M:
	aG = aE
	goto N
m:
	ai = ag
	goto n
v:
	an = 0
	goto w
y:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto z
p:
	as = 0
	goto q
s:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn3751(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, G, H, I, f, J, u, K, L, N, O, P, c, Q, v int32
	var l, n, i, R, d, o, S, j, g, w, p, q, r, x, y, z int32
	var A, B, C, D, E, h, k, F, T, U, V, W, X, e, Y, Z int32
	var aa int32
	s = m.G0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = t
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if I == 0 {
		goto d
	}
e:
	m.G0 = s
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(f)+104))
	u = J + 1
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = u
	K = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if uint32(u) < uint32(K) {
		goto f
	}
g:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(O)
a:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+104))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = aa - 1
	goto e
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	if c != 0 {
		goto i
	}
	v = 0
j:
	l = v << 2
	n = c + l
	i = n + l
	if c == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < uint32(R) {
		j = c
		g = n
		goto b
	}
	d = c + 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = d + l
	if uint32(i) <= uint32(o) {
		j = d
		g = o
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(S) < 2 {
		d = d + 4
		goto l
	}
	j = d
	g = o
b:
	if g != i {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if V != W {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if l1 != e {
		goto o
	}
	goto a
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+92))
	if uint32(N) < uint32(s) {
		goto h
	}
	goto g
i:
	v = int32(1) << (uint(32-Q) % 32)
	goto j
k:
	j = 0
	g = n
	goto b
m:
	w = j
	p = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+200))
	switch r + 1 {
	case 0:
		goto c
	case 1:
		goto q
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+204))
	if uint32(r) < uint32(C) {
		goto r
	}
	D = C
s:
	*(*int32)(unsafe.Add(a, uint32(B)+204)) = D
c:
	E = 4
	h = p + E
	k = w + E
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(h) {
		goto u
	}
	F = 4
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(T) < 2 {
		h = h + F
		k = k + F
		goto t
	}
u:
	if h != i {
		w = k
		p = h
		goto p
	}
	goto n
q:
	m.StepsLeft = b - 1
	Fn3751(m, l0, q)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(q)+204))
	z = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if uint32(y) < uint32(z) {
		goto v
	}
	A = z
w:
	*(*int32)(unsafe.Add(a, uint32(x)+204)) = A
	goto c
v:
	A = y
	goto w
r:
	D = r
	goto s
}
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, E, a3, a4, U, a5, a6, a7, V, g, a8, a9, j, ba, W, bb int32
	var X, Y, Z, bc, aa, ab, ac, ad, ae, bd, be, bf, bg, bh, k, af int32
	var bi, bj, ag, bk, l, ah, bl, ai, bm, aj, ak, bn, n, bo, F, bp int32
	var bq, h, br, f, al, bs, bt, bu, bv, bw, am, o, bx, G, by, t int32
	var bz, bA, an, bB, bC, bD, d, u, bE, ao, ap, bF, bG, bH, aq, p int32
	var bI, ar, as, at, au, av, bJ, q, aw, bK, bL, ax, i, bM, r, bN int32
	var ay, bO, az, aA, aB, bP, aC, aD, aE, aF, bQ, aG, bR, bS, bT, e int32
	var aH, H, I, bU, J, bV, aI, bW, bX, bY, bZ, b0, s, b1, K, b2 int32
	var v, b3, b4, b5, aJ, aK, aL, aM, b6, w, b7 int32
	var b8, b9, aN, L, x, ca, N, aO, y, aP, aQ, O, cb, cc, cd, ce int64
	var cf, cg, P, aR, z, ch, ci, cj, ck, cl, cm, aS, Q, A, cn, R int64
	var aT, B, aU, aV, S, co, cp, aW, cq, aX, cr, cs, aY, C, aZ, a0 int64
	var a1, ct, cu, cv, cw, T, a2, D int64
	_, _, _, _, _, _, _ = ba, bs, bw, bN, bV, bW, b0
	c = l0 + 144
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if E == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+E-1))))
	if a4 != 0 {
		goto c
	}
	U = E
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	V = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(a7+U-V))))
	*(*uint8)(unsafe.Add(a, uint32(a5+a6))) = uint8(g)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = a8 + V
	a9 = m.G0
	j = a9 - 16
	m.G0 = j
	m.StepsLeft = b - 1
	ba = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	if uint32(g) < 127 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bh = m.G0
	k = bh - 16
	m.G0 = k
	switch int32(-36) {
	case 0:
		goto n
	case 1:
		h = 128
		goto d
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if af != 0 {
		goto o
	}
	ag = 127
p:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	l = bk
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(l) {
		goto r
	}
	ah = l << 4
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[48]))))
	if bl == ag {
		h = l
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[49]))))
	if ai != 127 {
		l = ai
		goto q
	}
	m.StepsLeft = b - 1
	bm = Fn3719(m, 30)
	a = m.M
	b = m.StepsLeft
	aj = 66
	ak = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ak == 0 {
		F = aj
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(bn+ak-1))))
	if base.B2i32(n == 0)|base.B2i32(n == 127) != 0 {
		F = aj
		goto g
	}
	if 127 <= uint32(n) {
		goto s
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(n<<4)+uint32(_consts[50]))))
	F = bo
g:
	m.StepsLeft = b - 1
	bp = Fn3719(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	m.StepsLeft = b - 1
	bq = Fn10873(m, 8451942, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = bq
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	bf = 128
	*(*uint8)(unsafe.Add(a, uint32(bd+be))) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = bg + 1
	goto c
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if ae != 0 {
		U = ae
		goto l
	}
	goto t
v:
	ad = 0
	m.StepsLeft = b - 1
	Fn10874(m, ad, ad)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ac = 0
	m.StepsLeft = b - 1
	Fn10874(m, ac, ac)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	b9 = *(*int64)(unsafe.Add(a, uint32(j)))
	aN = b8 + b9*1000000000
	W = c - -64 + g<<3
	L = *(*int64)(unsafe.Add(a, uint32(W)))
	if uint64(aN) < uint64(L) {
		goto x
	}
	x = aN
y:
	if g != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = x
	Y = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Y == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Y - 1
	ca = *(*int64)(unsafe.Add(a, uint32(c)+64))
	N = ca
A:
	aO = 9223372036854775807
	y = x - N
	if uint64(aO) <= uint64(y) {
		goto B
	}
	aP = y
C:
	if 0 < y {
		goto D
	}
	aQ = y
E:
	if uint64(N) < uint64(x) {
		goto F
	}
	O = aQ
G:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Z != 0 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(W))) = 0
	ab = c + g<<3
	cc = *(*int64)(unsafe.Add(a, uint32(ab)+1104))
	*(*int64)(unsafe.Add(a, uint32(ab)+1104)) = cc + O
	m.G0 = j + 16
	goto u
x:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bb)
	x = L
	goto y
z:
	X = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if X == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = X - 1
	N = L
	goto A
B:
	aP = aO
	goto C
D:
	aQ = int64(-9223372036854775807 - 1)
	goto E
F:
	O = aP
	goto G
H:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aa = bc + Z*2176 + g<<3 - 2072
	cb = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = cb + O
	goto I
J:
	br = m.G0
	f = br - 16
	m.G0 = f
	al = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if al == 0 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+al-1))))
	m.StepsLeft = b - 1
	bw = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	cf = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	cg = *(*int64)(unsafe.Add(a, uint32(f)))
	P = cf + cg*1000000000
	am = 127
	o = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bv == am {
		goto L
	}
	if o == 0 {
		an = am
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(bx+o-1))))
	if 127 <= uint32(G) {
		an = G
		goto h
	}
	aR = *(*int64)(unsafe.Add(a, uint32(c - -64 + G<<3)))
	if uint64(aR) <= uint64(P) {
		goto M
	}
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(by)
	t = o
	z = aR
e:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bz+t))) = uint8(h)
	bA = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bA + 1
	if 127 <= uint32(h) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(c+h<<3)+64)) = z
	m.G0 = f + 16
	m.StepsLeft = b - 1
	bB = Fn3749(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if bC == 0 {
		goto P
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	d = *(*int32)(unsafe.Add(a, uint32(bD)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if u == 1 {
		goto i
	}
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(bE)
	ao = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if ao|ap == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ap
	ch = *(*int64)(unsafe.Add(a, uint32(d)+36))
	ci = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = ci
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = ch
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	bG = bF ^ 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(bG)
i:
	m.StepsLeft = b - 1
	bH = Fn3749(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto Q
	}
	p = 0
R:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if bI == u {
		q = p
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(u)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+48))
	at = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if as|at != 0 {
		goto S
	}
	if u != 2 {
		q = p
		goto a
	}
	au = 0
	if ar&1 == au {
		q = p
		goto a
	}
	av = au
T:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	cj = *(*int64)(unsafe.Add(a, uint32(d)+36))
	ck = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = ck
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = cj
	bJ = av & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(bJ)
	q = p
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if aw != 0 {
		goto U
	}
	ax = 127
V:
	i = ax & 255
	bM = m.G0
	r = bM - 16
	m.G0 = r
	m.StepsLeft = b - 1
	bN = Fn914(m, 25349928, r)
	a = m.M
	b = m.StepsLeft
	if uint32(i) < 127 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn10874(m, l, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = k + 16
	goto J
n:
	h = 127
	goto d
o:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+af-1))))
	ag = bj
	goto p
s:
	m.StepsLeft = b - 1
	Fn10874(m, n, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn10874(m, h, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn10874(m, an, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	bs = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	cd = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	ce = *(*int64)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	t = bt
	z = cd + ce*1000000000
	goto e
L:
	t = o
	z = P
	goto e
M:
	t = o
	z = P
	goto e
P:
	aM = 0
	b6 = m.G0
	w = b6 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	m.StepsLeft = b - 1
	b7 = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = b7
	base.Wasm_trap_unreachable()
	for {
	}
O:
	q = 0
	goto a
Q:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3270)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(l2)+43)) = uint8(aq)
	p = 1
	goto R
S:
	av = ar ^ 1
	goto T
U:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+aw-1))))
	ax = bL
	goto V
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if bQ != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if aG == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+aG-1))))
	if bS != 128 {
		goto b
	}
	bT = m.G0
	e = bT - 16
	m.G0 = e
	aH = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aH != 0 {
		goto Y
	}
	aK = 0
	m.StepsLeft = b - 1
	Fn10874(m, aK, aK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aF = 0
	m.StepsLeft = b - 1
	Fn10874(m, aF, aF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aE = 0
	m.StepsLeft = b - 1
	Fn10874(m, aE, aE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cl = int64(*(*int32)(unsafe.Add(a, uint32(r)+8)))
	cm = *(*int64)(unsafe.Add(a, uint32(r)))
	aS = cl + cm*1000000000
	ay = c - -64 + i<<3
	Q = *(*int64)(unsafe.Add(a, uint32(ay)))
	if uint64(aS) < uint64(Q) {
		goto ab
	}
	A = aS
ac:
	if i != 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = A
	aA = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aA == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aA - 1
	cn = *(*int64)(unsafe.Add(a, uint32(c)+64))
	R = cn
ae:
	aT = 9223372036854775807
	B = A - R
	if uint64(aT) <= uint64(B) {
		goto af
	}
	aU = B
ag:
	if 0 < B {
		goto ah
	}
	aV = B
ai:
	if uint64(R) < uint64(A) {
		goto aj
	}
	S = aV
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aB != 0 {
		goto al
	}
am:
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
	aD = c + i<<3
	cp = *(*int64)(unsafe.Add(a, uint32(aD)+1104))
	*(*int64)(unsafe.Add(a, uint32(aD)+1104)) = cp + S
	m.G0 = r + 16
	goto X
ab:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bO)
	A = Q
	goto ac
ad:
	az = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if az == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = az - 1
	R = Q
	goto ae
af:
	aU = aT
	goto ag
ah:
	aV = int64(-9223372036854775807 - 1)
	goto ai
aj:
	S = aU
	goto ak
al:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aC = bP + aB*2176 + i<<3 - 2072
	co = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = co + S
	goto am
b:
	m.StepsLeft = b
	return q
j:
	m.StepsLeft = b - 1
	Fn10874(m, aL, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	H = aH - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = H
	if H == 0 {
		goto k
	}
	I = H
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(bU+I-1))))
	if uint32((J-127)&255) < 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = I - 1
	if J != 0 {
		goto ao
	}
	aW = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	bV = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	cq = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	aX = 9223372036854775807
	cr = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	cs = *(*int64)(unsafe.Add(a, uint32(e)))
	aY = cr + cs*1000000000
	C = aY - aW
	if uint64(aX) <= uint64(C) {
		goto ap
	}
	aZ = C
aq:
	if 0 < C {
		goto ar
	}
	a0 = C
as:
	if uint64(aW) < uint64(aY) {
		goto at
	}
	a1 = a0
au:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = cq + a1
	aI = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aI == 0 {
		goto av
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+aI-1))))
	m.StepsLeft = b - 1
	b0 = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	cv = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	cw = *(*int64)(unsafe.Add(a, uint32(e)))
	T = cv + cw*1000000000
	s = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bZ == 127 {
		goto aw
	}
	if s == 0 {
		goto ax
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b1+s-1))))
	if 127 <= uint32(K) {
		aL = K
		goto j
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(c - -64 + K<<3)))
	if uint64(a2) <= uint64(T) {
		goto ay
	}
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(b2)
	v = s
	D = a2
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b3+v))) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = D
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = b5 + 1
az:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aJ != 0 {
		I = aJ
		goto an
	}
k:
	m.G0 = e + 16
	goto b
ao:
	m.StepsLeft = b - 1
	Fn3730(m, c, J)
	a = m.M
	b = m.StepsLeft
	goto az
ap:
	aZ = aX
	goto aq
ar:
	a0 = int64(-9223372036854775807 - 1)
	goto as
at:
	a1 = aZ
	goto au
av:
	m.StepsLeft = b - 1
	bW = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	ct = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	cu = *(*int64)(unsafe.Add(a, uint32(e)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	v = bX
	D = ct + cu*1000000000
	goto f
aw:
	v = s
	D = T
	goto f
ax:
	aL = 127
	goto j
ay:
	v = s
	D = T
	goto f
}
func Fn3758(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var F, G, H, h, s, t, I, J, K, i, j, u, d, v, L, e int32
	var k, N, w, O, P, l, x, y, z, n, Q, R, c, o, A, B int32
	var f, C, S, g, p, T, D, U, V, W, q, E, X, r, Y, Z int32
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if F != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if G == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = H + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if uint32(t) <= uint32(h) {
		goto i
	}
j:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = K + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(j)+1752))
	if uint32(i) < uint32(u) {
		goto d
	}
	d = i
	v = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+1756))
	if uint32(v+L<<2) <= uint32(d) {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	k = *(*int32)(unsafe.Add(a, uint32(e)+60))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	w = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(w) <= uint32(k) {
		goto l
	}
m:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(P)
	l = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	x = *(*int32)(unsafe.Add(a, uint32(j)+1752))
	if uint32(x) <= uint32(l) {
		d = l
		v = x
		goto k
	}
d:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(z)+192))
	if n == y {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+196))
	R = *(*int32)(unsafe.Add(a, uint32(z)+196))
	if Q != R {
		goto c
	}
	c = n
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)+1752))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	B = *(*int32)(unsafe.Add(a, uint32(c)+1752))
	if uint32(o) < uint32(B) {
		goto a
	}
	f = o
	C = B
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+1756))
	if uint32(C+S<<2) <= uint32(f) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	p = *(*int32)(unsafe.Add(a, uint32(g)+60))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	D = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(p) < uint32(D) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if uint32(D+U<<2) <= uint32(p) {
		goto e
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(V)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
i:
	I = *(*int32)(unsafe.Add(a, uint32(s)+64))
	if uint32(h) < uint32(t+I<<2) {
		goto b
	}
	goto j
l:
	O = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if uint32(k) < uint32(w+O<<2) {
		goto b
	}
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
a:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(X)
	r = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if r != 0 {
		goto q
	}
f:
	goto p
e:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(W)
	q = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	E = *(*int32)(unsafe.Add(a, uint32(c)+1752))
	if uint32(E) <= uint32(q) {
		f = q
		C = E
		goto o
	}
	goto a
q:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+196))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+196))
	if Y == Z {
		c = r
		goto n
	}
	goto f
	goto f
}
func Fn3779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, p, D, E, F, G, H, e, i, q, I, f, J, r, s, t int32
	var k, K, L, N, u, v, g, c, w, l, O, P, Q, R, x, d int32
	var y, n, S, T, U, V, z, h, A, o, W, X, Y, Z, aa, B int32
	var ab, j, ac int32
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
	if C == 0 {
		p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3564)))
		D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[52]))))
		*(*int32)(unsafe.Add(a, uint32(l0)+3628)) = D
		base.MemoryFill(m, l0+3632, int32(0), int32(516))
		E = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = uint8(E)
		*(*uint8)(unsafe.Add(a, uint32(l0)+3624)) = uint8(p)
		F = *(*int32)(unsafe.Add(a, uint32(l0)+3560))
		*(*int32)(unsafe.Add(a, uint32(l0)+3620)) = F
	} else {
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 5
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
	if H != 0 {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3564)))
		if 45 <= uint32(e) {
			ab = m.G0
			j = ab - 16
			m.G0 = j
			*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
			*(*int32)(unsafe.Add(a, uint32(j))) = e
			m.StepsLeft = b - 1
			ac = Fn10873(m, 8584077, j)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, _consts[6])) = ac
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+3560))
			q = l0 + 3628
			m.StepsLeft = b - 1
			I = Fn3746(m, l1, i+e<<2+752, q, e, l2)
			a = m.M
			b = m.StepsLeft
			if I != 0 {
				f = l0 + 3632
				J = *(*int32)(unsafe.Add(a, uint32(l0)+3628))
				r = 1
				s = int32(uint32(J)>>(uint(r)%32)) + r
				t = f + s<<2
				k = *(*int32)(unsafe.Add(a, uint32(t)))
				if k != 0 {
					K = *(*int32)(unsafe.Add(a, uint32(i)+940))
					L = *(*int32)(unsafe.Add(a, uint32(k)+8))
					*(*int32)(unsafe.Add(a, uint32(t))) = 0
					*(*int32)(unsafe.Add(a, uint32(i)+940)) = L
					*(*int32)(unsafe.Add(a, uint32(k)+8)) = K
					N = *(*int32)(unsafe.Add(a, uint32(q)))
					u = 1
					v = int32(uint32(N)>>(uint(u)%32)) + u
				} else {
					v = s
				}
				g = 0
				c = l0 + 3636
				w = v
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					l = *(*int32)(unsafe.Add(a, uint32(c)))
					if l != 0 {
						if g != 0 {
							O = *(*int32)(unsafe.Add(a, uint32(g)+8))
							P = *(*int32)(unsafe.Add(a, uint32(l)+8))
							*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
							Q = *(*int32)(unsafe.Add(a, uint32(c)))
							*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
							R = *(*int32)(unsafe.Add(a, uint32(c)))
							x = R
						} else {
							x = l
						}
						*(*int32)(unsafe.Add(a, uint32(c))) = 0
						d = x
					} else {
						d = g
					}
					y = w - 1
					if y != 0 {
						g = d
						c = c + 4
						w = y
						continue
					}
					break
					break
				}
				n = *(*int32)(unsafe.Add(a, uint32(f)))
				if n == 0 {
					h = d
				} else {
					if d != 0 {
						S = *(*int32)(unsafe.Add(a, uint32(d)+8))
						T = *(*int32)(unsafe.Add(a, uint32(n)+8))
						*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
						U = *(*int32)(unsafe.Add(a, uint32(f)))
						*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
						V = *(*int32)(unsafe.Add(a, uint32(f)))
						z = V
					} else {
						z = n
					}
					*(*int32)(unsafe.Add(a, uint32(f))) = 0
					h = z
				}
				if h == 0 {
				} else {
					A = i + e<<2 + 572
					o = *(*int32)(unsafe.Add(a, uint32(A)))
					if o == 0 {
						*(*int32)(unsafe.Add(a, uint32(A))) = h
					} else {
						W = *(*int32)(unsafe.Add(a, uint32(o)+8))
						X = *(*int32)(unsafe.Add(a, uint32(h)+8))
						*(*int32)(unsafe.Add(a, uint32(o)+8)) = X
						*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
					}
				}
				Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
				if Y != 0 {
					Z = 0
					*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = uint8(Z)
				} else {
				}
				aa = 45
				*(*uint8)(unsafe.Add(a, uint32(l0)+3624)) = uint8(aa)
				*(*int32)(unsafe.Add(a, uint32(l0)+3620)) = 0
				B = 1
			} else {
				B = 0
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = G
			m.StepsLeft = b
			return B
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, C, h, L, N, i, l, n, o, O, P, p, f, q, Q int32
	var D, c, j, R, S, k, r, s, t, T, U, u, g, v, E, V int32
	var F, G, w, x, H, W, X, y, I, Y, d, z, Z, aa, e, A int32
	var ab int32
	var B int64
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(K)
	if J != 0 {
		goto c
	}
	C = 65535
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(L) <= 11 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = (0-l)&7 + l
	o = n + 12
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(O) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	if n != 0 {
		f = n
		goto f
	}
a:
	m.StepsLeft = b - 1
	P = Fn2611(m, h, 12)
	a = m.M
	b = m.StepsLeft
	p = P
g:
	if p == 0 {
		goto h
	}
	f = p
f:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if l1 == q {
		goto i
	}
	m.StepsLeft = b - 1
	Q = Fn11164(m, l3, l1, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	D = l1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(R) <= 23 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = (0-r)&7 + r
	t = s + 24
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(T) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	if s != 0 {
		g = s
		goto l
	}
b:
	m.StepsLeft = b - 1
	U = Fn2611(m, j, 24)
	a = m.M
	b = m.StepsLeft
	u = U
m:
	if u == 0 {
		goto n
	}
	g = u
l:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(g))) = B
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v < E {
		goto o
	}
	F = 1
	G = E<<(uint(F)%32) | F
	m.StepsLeft = b - 1
	w = Fn11164(m, l3, G, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < x {
		goto p
	}
	y = x
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + 1
	*(*int32)(unsafe.Add(a, uint32(w+y<<2))) = g
r:
	I = D - 1
	if I != 0 {
		D = I
		goto j
	}
s:
	m.StepsLeft = b
	return l0
c:
	C = 255
	goto d
n:
	aa = m.G0
	e = aa - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8402548
	A = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, A, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, ab, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = A
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = m.G0
	d = Y - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8402548
	z = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, z, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, Z, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	N = Fn2612(m, h, 12)
	a = m.M
	b = m.StepsLeft
	p = N
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	goto s
k:
	m.StepsLeft = b - 1
	S = Fn2612(m, j, 24)
	a = m.M
	b = m.StepsLeft
	u = S
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(V+v<<2))) = g
	goto r
p:
	H = x << 2
	if H != 0 {
		goto t
	}
u:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = X
	goto q
t:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, w, W, H)
	goto u
}
func Fn4109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ab, c, E, d, F, ac, r, G, k, l, ad, e, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, i, j, H, I, n, ar int32
	var as, o, s, t, u, at, au, v, f, av, w, x, aw, J, y, ax int32
	var z, K, ay, az, aA, L, N, aB, g, aC, aD, A, O, aE, B, aF int32
	var P, aG, Q, aH, aI, aJ, aK, aL, aM, aN, p, aO, R, S, T, C int32
	var aP, aQ, U, V, aR, W, X, D, aS, aT, Y, Z, aa, q int32
	_, _, _ = aG, aI, aN
	h = 0
	ab = m.G0
	c = ab - 16
	m.G0 = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1+1084)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac <= h {
		goto e
	}
	r = h
	G = h
	k = h
	l = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(ad+r)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+64))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto h
	}
i:
	i = k
	j = 1
a:
	H = G + 1
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H < I {
		r = r + 4
		G = H
		k = i
		l = j
		goto f
	}
	if i|j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if uint32(ar) <= 11 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+4))
	t = (0-s)&7 + s
	u = t + 12
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(uint32(at) < uint32(u))|base.B2i32(uint32(u) < uint32(s)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	if t != 0 {
		f = t
		goto l
	}
d:
	m.StepsLeft = b - 1
	au = Fn2611(m, n, 12)
	a = m.M
	b = m.StepsLeft
	v = au
m:
	if v == 0 {
		goto n
	}
	f = v
l:
	av = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x < w {
		goto o
	}
	J = 0
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax <= y {
		g = f
		goto b
	}
	z = y
	K = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+z)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = 4
	m.StepsLeft = b - 1
	Fn4110(m, f, az, E, aA, c+8, c+L)
	a = m.M
	b = m.StepsLeft
	N = K + 1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N < aB {
		z = z + L
		K = N
		goto q
	}
	g = f
b:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if aC == 1 {
		goto r
	}
s:
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if aO == 1 {
		goto t
	}
	if p <= 0 {
		q = l2
		goto c
	}
	W = p + 1
	X = l2
	D = p<<2 - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+D)))
	m.StepsLeft = b - 1
	Y = Fn4075(m, aT, l1, X)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aa = W - Z
	if uint32(Z) < uint32(aa) {
		W = aa
		X = Y
		D = D - 4
		goto u
	}
	q = Y
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
e:
	g = d
	goto b
g:
	i = 1
	j = l
	goto a
h:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+120))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		i = k
		j = l
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+116))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if aq != E {
		i = k
		j = l
		goto a
	}
	goto i
j:
	g = d
	goto b
n:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	as = Fn2612(m, n, 12)
	a = m.M
	b = m.StepsLeft
	v = as
	goto m
o:
	m.StepsLeft = b - 1
	aw = Fn3989(m, av, w)
	a = m.M
	b = m.StepsLeft
	J = aw
	goto p
r:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	A = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	O = 0
	aE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if O < aF {
		goto v
	}
w:
	m.StepsLeft = b - 1
	aI = Fn3887(m, B, 8629020, 36)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, l0, aK, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, B)
	a = m.M
	b = m.StepsLeft
	goto s
v:
	P = O
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aG = Fn3887(m, B, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	Q = P + 1
	aH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if Q < aH {
		P = Q
		goto x
	}
	goto w
t:
	if p <= 0 {
		q = l2
		goto c
	}
	R = 0
	S = R
	T = l2
	C = R
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+C)))
	m.StepsLeft = b - 1
	U = Fn4075(m, aQ, l1, T)
	a = m.M
	b = m.StepsLeft
	V = S + 1
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V < aR {
		S = V
		T = U
		C = C + 4
		goto y
	}
	q = U
	goto c
}
func Fn4247(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, n, B, C, D, O, h, i, o, E, j, e, c, d, F, P int32
	var k, p, q, r, Q, R, f, G, H, s, t, I, J, S, l, u int32
	var v, w, T, U, g, V, W, x, y, K, L, X, Y, N, z int32
	var Z, aa int64
	if l1 != 1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == l0+16 {
		j = h
		e = 2
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		j = h
		e = 1
		goto a
	}
	if 134217727 < uint32(i) {
		goto i
	}
	o = 1
	E = i << 4
	j = h
	e = i<<(uint(o)%32) | base.B2i32(7 < uint32(o<<(uint(0-base.I32_clz(E-o))%32)-E))
a:
	c = e << 3
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if l0+16 == j {
		goto j
	}
	if uint32(F) < uint32(c) {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = (0-u)&7 + u
	w = v + c
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(T) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	if v != 0 {
		g = v
		goto c
	}
b:
	m.StepsLeft = b - 1
	U = Fn2611(m, d, c)
	a = m.M
	b = m.StepsLeft
	g = U
c:
	if g == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V != 0 {
		goto m
	}
d:
	N = g
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	z = 1
e:
	m.StepsLeft = b
	return z
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = A + l1
	if base.B2i32(uint32(n) < uint32(A))|base.B2i32(134217727 < uint32(n)) != 0 {
		z = 0
		goto e
	}
	B = 0
	C = 3
	D = (B - base.I32_clz(n<<(uint(C)%32)-1)) & 31
	if uint32(D) < uint32(C) {
		z = B
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = O
	e = int32(uint32(int32(1)<<(uint(D)%32)) >> 3)
	goto a
i:
	m.StepsLeft = b
	return 0
j:
	if uint32(F) < uint32(c) {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = (0-p)&7 + p
	r = q + c
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(Q) < uint32(r))|base.B2i32(uint32(r) < uint32(p)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	if q != 0 {
		f = q
		goto g
	}
f:
	m.StepsLeft = b - 1
	R = Fn2611(m, d, c)
	a = m.M
	b = m.StepsLeft
	f = R
g:
	if f == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G != 0 {
		goto q
	}
r:
	N = f
	goto n
o:
	m.StepsLeft = b - 1
	P = Fn2612(m, d, c)
	a = m.M
	b = m.StepsLeft
	f = P
	goto g
p:
	m.StepsLeft = b
	return 0
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = f
	t = H
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(s))) = Z
	I = 8
	J = t + I
	if uint32(J) < uint32(H+G<<3) {
		s = s + I
		t = J
		goto s
	}
	goto r
k:
	m.StepsLeft = b - 1
	S = Fn2612(m, d, c)
	a = m.M
	b = m.StepsLeft
	g = S
	goto c
l:
	m.StepsLeft = b
	return 0
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = g
	y = W
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(x))) = aa
	K = 8
	L = y + K
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(L) < uint32(X+Y<<3) {
		x = x + K
		y = L
		goto t
	}
	goto d
	goto d
}
func Fn4272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, g, Q, ar, j, as, at, k, v, w, x, au, av, y, z, aw int32
	var ax, A, ay, l, az, aA, n, B, C, D, aB, aC, E, c, R, o int32
	var F, h, S, aD, aE, aF, T, U, V, p, W, X, Y, aG, Z, aa int32
	var ab, i, aH, aI, G, ac, aJ, aK, aL, ad, aM, H, ae, af, ag, aN int32
	var aO, aP, q, aQ, aR, r, I, J, K, aS, aT, L, d, aU, s, aV int32
	var aW, aX, aY, aZ, a0, a1, N, ah, a2, t, a3, a4, ai, aj, ak, a5 int32
	var a6, al, am, an, ao, a7, u, a8, e, O, a9, ba, f, P, bb int32
	var ap int64
	aq = m.G0
	g = aq - 16
	m.G0 = g
	m.StepsLeft = b - 1
	Fn4289(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	switch Q {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	az = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(az) <= 11 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = (0-B)&7 + B
	D = C + 12
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(aB) < uint32(D))|base.B2i32(uint32(D) < uint32(B)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	if C != 0 {
		c = C
		goto j
	}
b:
	m.StepsLeft = b - 1
	aC = Fn2611(m, l, 12)
	a = m.M
	b = m.StepsLeft
	E = aC
k:
	if E == 0 {
		goto l
	}
	c = E
j:
	R = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ap = *(*int64)(unsafe.Add(a, uint32(g+8)))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	F = base.I32_wrap_i64(int64(uint64(ap) >> 32))
	h = F & 1073741823
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if h == o {
		goto m
	}
	m.StepsLeft = b - 1
	aD = Fn3989(m, R, h)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = aE
	U = aD
	V = aF
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	p = h + V
	if T < p {
		goto o
	}
p:
	if h == 0 {
		goto c
	}
	Z = base.I32_wrap_i64(ap)
	aa = 0
	if h != 1 {
		goto q
	}
	ae = aa
r:
	af = 2
	ag = ae << (uint(af) % 32)
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ag+Z)))
	*(*int32)(unsafe.Add(a, uint32(ag+(aN+aO<<(uint(af)%32))))) = aP
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aQ) <= 15 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	J = (0-I)&7 + I
	K = J + 16
	aS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aS) < uint32(K))|base.B2i32(uint32(K) < uint32(I)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = K
	if J != 0 {
		d = J
		goto t
	}
d:
	m.StepsLeft = b - 1
	aT = Fn2611(m, q, 16)
	a = m.M
	b = m.StepsLeft
	L = aT
u:
	if L == 0 {
		goto v
	}
	d = L
t:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 25408364
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 < 2 {
		u = d
		goto a
	}
	N = 4
	ah = 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(a2+N)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	m.StepsLeft = b - 1
	ai = m.T0[a4].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai < aj {
		goto x
	}
	ak = aj
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	m.StepsLeft = b - 1
	al = m.T0[a6].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if al < am {
		goto z
	}
	an = al
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	ao = ah + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao < a7 {
		N = N + 4
		ah = ao
		goto w
	}
	u = d
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return u
v:
	ba = m.G0
	f = ba - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8402548
	P = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, P, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, bb, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = P
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a8 = m.G0
	e = a8 - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8402548
	O = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, O, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, a9, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = O
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	u = ax
	goto a
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(as) <= 3 {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = (0-v)&7 + v
	x = w + 4
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(au) < uint32(x))|base.B2i32(uint32(x) < uint32(v)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	if w != 0 {
		z = w
		goto D
	}
e:
	m.StepsLeft = b - 1
	av = Fn2611(m, j, 4)
	a = m.M
	b = m.StepsLeft
	y = av
E:
	if y == 0 {
		goto B
	}
	z = y
D:
	*(*int32)(unsafe.Add(a, uint32(z))) = 25410496
	u = z
	goto a
C:
	m.StepsLeft = b - 1
	at = Fn2612(m, j, 4)
	a = m.M
	b = m.StepsLeft
	y = at
	goto E
l:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	aA = Fn2612(m, l, 12)
	a = m.M
	b = m.StepsLeft
	E = aA
	goto k
m:
	S = 0
	T = o
	U = S
	V = S
	goto n
o:
	m.StepsLeft = b - 1
	W = Fn3989(m, R, p)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X <= 0 {
		goto f
	}
	Y = X << 2
	if Y == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, W, aG, Y)
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	goto p
q:
	ab = aa
	i = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = 2
	ac = i + Z
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(aH+aI<<(uint(G)%32)+i))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = 4
	aM = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	*(*int32)(unsafe.Add(a, uint32(aK+aL<<(uint(G)%32)+i+ad))) = aM
	H = ab + G
	if F&1073741822 != H {
		ab = H
		i = i + 8
		goto F
	}
	if F&1 == 0 {
		goto c
	}
	ae = H
	goto r
s:
	m.StepsLeft = b - 1
	aR = Fn2612(m, q, 16)
	a = m.M
	b = m.StepsLeft
	L = aR
	goto u
x:
	ak = ai
	goto y
z:
	an = am
	goto A
}
func Fn4311(m *base.Module) int32 {
	var aQ uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, aS, u, aT, f, aU, aV, v, R, aW, aX, w, x, aY, aZ, S int32
	var T, a0, U, V, W, X, Y, j, a1, a2, Z, y, aa, a3, ab, a4 int32
	var d, a5, a6, a7, a8, a9, ba, ac, bb, bc, e, bd, be, bf, bg, bh int32
	var bi, k, bj, g, z, l, bk, ad, ae, bl, bm, bn, bo, af, bp, bq int32
	var ag, ah, br, ai, aj, bs, A, c, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, n, bC, h, B, o, bD, ak, al, bE, bF, bG, bH, am, bI, bJ int32
	var an, ao, bK, ap, aq, bL, C, ar, p, bM, i, D, q, bN, as, at int32
	var bO, bP, bQ, bR, au, bS, bT, av, aw, bU, ax, ay, bV, E, bW, bX int32
	var bY, F, r, az, bZ, aA, aB, s, b0, aC, aD, aE, aF, G, H, I int32
	var b1, J, b2, K, t, b3, L, N, b4, aG, aH, b5, b6, aI, b7, b8 int32
	var aJ, b9, ca, cb, cc, O, cd, ce, aK, cf, cg, aL, aM, ch, ci, aN int32
	var cj, ck, aO, cl, cm, cn, co, P, cp, cq, aP, cr int32
	var Q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aX, a1, bd, be, bf, bg, bh, bi, bt, bu, bv, bw, bx, by, bz, bA
	_, _, _, _, _, _, _, _ = bB, bW, bY, b3, cd, cf, cp, cr
	aR = base.AtomicLoad32_8u(m, int32(25953300), int32(0))
	if aR&1 != 0 {
		goto d
	}
	aS = 25953300
	u = 0
	aT = m.G0
	f = aT - 32
	m.G0 = f
	aU = base.AtomicLoad32_8u(m, aS, u)
	if aU == u {
		goto n
	}
	S = u
o:
	m.G0 = f + 32
	if S == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	T = Fn933(m, 25953120)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto p
	}
	U = 0
	base.MemoryFill(m, int32(25953144), U, int32(156))
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	if V == U {
		goto q
	}
	X = V
r:
	Y = *(*int32)(unsafe.Add(a, _consts[66]))
	if Y == 32 {
		goto s
	}
	Z = X
	y = Y
t:
	*(*int32)(unsafe.Add(a, _consts[66])) = y + 1
	aa = Z + y<<2
	*(*int32)(unsafe.Add(a, uint32(aa+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 2287
u:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	a3 = 25953300
	ab = 0
	a4 = m.G0
	d = a4 - 48
	m.G0 = d
	a5 = 1
	base.AtomicStore32_8(m, a3, ab, a5)
	m.StepsLeft = b - 1
	a6 = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if a6 == ab {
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
d:
	m.StepsLeft = b - 1
	ac = Fn1044(m, 25953120)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto w
	}
	b4 = m.G1
	aG = 40
	*(*int32)(unsafe.Add(a, uint32(b4+aG))) = ac
	aH = 8530256
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+aG)))
	m.StepsLeft = b - 1
	aI = Fn927(m, b6)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, _consts[26]))
	if b7 < 0 {
		goto x
	}
	m.StepsLeft = b - 1
	b8 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aJ = b8
y:
	b9 = *(*int32)(unsafe.Add(a, _consts[27]))
	ca = *(*int32)(unsafe.Add(a, _consts[28]))
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if cb == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	cc = Fn1018(m, aH)
	a = m.M
	b = m.StepsLeft
	O = 25925896
	m.StepsLeft = b - 1
	cd = Fn985(m, aH, cc, 1, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, O)
	a = m.M
	b = m.StepsLeft
z:
	m.StepsLeft = b - 1
	ce = Fn1018(m, aI)
	a = m.M
	b = m.StepsLeft
	aK = 25925896
	m.StepsLeft = b - 1
	cf = Fn985(m, aI, ce, 1, aK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = ca
	*(*int32)(unsafe.Add(a, _consts[27])) = b9
	if base.B2i32(aJ == 0) == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	aV = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto D
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if v&2 != 0 {
		goto E
	}
	x = v
F:
	if x != 1 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	aZ = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto C
	}
	S = base.B2i32(x != 1)
	goto o
E:
	R = v
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = R | 4
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(aW)
	m.StepsLeft = b - 1
	aX = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if w&2 != 0 {
		R = w
		goto I
	}
	x = w
	goto F
G:
	aY = 2
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(aY)
	goto H
p:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0+40))) = T
	m.StepsLeft = b - 1
	Fn990(m, 8530056)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = 8605919
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = 25948596
	*(*int32)(unsafe.Add(a, _consts[65])) = W
	X = W
	goto r
s:
	m.StepsLeft = b - 1
	j = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto u
	}
	a1 = 25948588
	a2 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	*(*int32)(unsafe.Add(a, _consts[65])) = j
	Z = j
	y = 0
	goto t
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	a8 = 1
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(a8)
	m.StepsLeft = b - 1
	a9 = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		goto K
	}
	if a7&4 != 0 {
		goto L
	}
M:
	m.G0 = d + 48
	goto d
L:
	m.StepsLeft = b - 1
	ba = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto J
	}
	goto M
N:
	cg = m.G1
	aL = 40
	*(*int32)(unsafe.Add(a, uint32(cg+aL))) = N
	aM = 8530192
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch+aL)))
	m.StepsLeft = b - 1
	aN = Fn927(m, ci)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, _consts[26]))
	if cj < 0 {
		goto O
	}
	m.StepsLeft = b - 1
	ck = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aO = ck
P:
	cl = *(*int32)(unsafe.Add(a, _consts[27]))
	cm = *(*int32)(unsafe.Add(a, _consts[28]))
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if cn == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	co = Fn1018(m, aM)
	a = m.M
	b = m.StepsLeft
	P = 25925896
	m.StepsLeft = b - 1
	cp = Fn985(m, aM, co, 1, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, P)
	a = m.M
	b = m.StepsLeft
Q:
	m.StepsLeft = b - 1
	cq = Fn1018(m, aN)
	a = m.M
	b = m.StepsLeft
	aP = 25925896
	m.StepsLeft = b - 1
	cr = Fn985(m, aN, cq, 1, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = cm
	*(*int32)(unsafe.Add(a, _consts[27])) = cl
	if base.B2i32(aO == 0) == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bb == 0 {
		goto T
	}
U:
	bY = 25953120
	F = 0
	r = *(*int32)(unsafe.Add(a, _consts[68]))
	az = r & 128
	bZ = *(*int32)(unsafe.Add(a, _consts[69]))
	aA = r & 15
	if aA == F {
		H = F
		I = F
		goto e
	}
	aB = m.G1
	s = aB + 52
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aC = *(*int32)(unsafe.Add(a, _consts[70]))
	if b0 != aC&1073741823 {
		L = 63
		goto f
	}
	if r&3 != 1 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[71]))
	if aD == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = aD - 1
	N = 0
V:
	if N != 0 {
		goto N
	}
	m.StepsLeft = b
	return 25953144
T:
	Q = 0
	*(*int64)(unsafe.Add(a, _consts[55])) = Q
	bc = 0
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(bc)
	*(*int64)(unsafe.Add(a, _consts[57])) = 4294967321
	*(*int32)(unsafe.Add(a, _consts[58])) = 25808120
	e = 25953144
	*(*int32)(unsafe.Add(a, _consts[59])) = 25808064
	*(*int64)(unsafe.Add(a, _consts[60])) = Q
	*(*int64)(unsafe.Add(a, _consts[61])) = Q
	*(*int64)(unsafe.Add(a, _consts[62])) = 4785074604081152
	*(*int32)(unsafe.Add(a, _consts[63])) = 25953196
	m.StepsLeft = b - 1
	bd = Fn8669(m, e, 223)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = Fn8669(m, e, 383)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bf = Fn8669(m, e, 912)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bg = Fn8669(m, e, 944)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bh = Fn8669(m, e, 1012)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bi = Fn8669(m, e, 7838)
	a = m.M
	b = m.StepsLeft
	k = 8064
	bj = m.G0
	g = bj - 16
	m.G0 = g
	z = 8112
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	if l&1 == 0 {
		goto a
	}
	if l != 1 {
		goto W
	}
	ae = -2
X:
	bl = *(*int32)(unsafe.Add(a, _consts[55]))
	bm = *(*int32)(unsafe.Add(a, _consts[62]))
	if bl|bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bn&1 != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[63]))
	af = bo + l<<2
	if k == ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(af-4))) = k
	bp = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	bq = Fn8667(m, e, bp+2)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, _consts[64]))
	ah = 1
	*(*int32)(unsafe.Add(a, _consts[64])) = ag + ah
	br = *(*int32)(unsafe.Add(a, _consts[63]))
	ai = 2
	*(*int32)(unsafe.Add(a, uint32(br+ag<<(uint(ai)%32)))) = z
	aj = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = aj + ah
	bs = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(bs+aj<<(uint(ai)%32)))) = 1114112
h:
	A = *(*int32)(unsafe.Add(a, _consts[72]))
	if A == 0 {
		goto i
	}
	if A != 25542640 {
		goto Z
	}
aa:
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
i:
	m.G0 = g + 16
	c = 25953144
	m.StepsLeft = b - 1
	bt = Fn8669(m, c, 8115)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bu = Fn8669(m, c, 8124)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bv = Fn8669(m, c, 8131)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bw = Fn8669(m, c, 8140)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bx = Fn8669(m, c, 8147)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	by = Fn8669(m, c, 8163)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bz = Fn8669(m, c, 8179)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bA = Fn8669(m, c, 8188)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bB = Fn8669(m, c, 8486)
	a = m.M
	b = m.StepsLeft
	n = 8490
	bC = m.G0
	h = bC - 16
	m.G0 = h
	B = 8492
	o = *(*int32)(unsafe.Add(a, _consts[64]))
	if o&1 == 0 {
		goto b
	}
	if o != 1 {
		goto ab
	}
	al = -2
ac:
	bE = *(*int32)(unsafe.Add(a, _consts[55]))
	bF = *(*int32)(unsafe.Add(a, _consts[62]))
	if bE|bF != 0 {
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bG&1 != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[63]))
	am = bH + o<<2
	if n == al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(am-4))) = n
	bI = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	bJ = Fn8667(m, c, bI+2)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, _consts[64]))
	ao = 1
	*(*int32)(unsafe.Add(a, _consts[64])) = an + ao
	bK = *(*int32)(unsafe.Add(a, _consts[63]))
	ap = 2
	*(*int32)(unsafe.Add(a, uint32(bK+an<<(uint(ap)%32)))) = B
	aq = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = aq + ao
	bL = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(bL+aq<<(uint(ap)%32)))) = 1114112
j:
	C = *(*int32)(unsafe.Add(a, _consts[72]))
	if C == 0 {
		goto k
	}
	if C != 25542640 {
		goto ae
	}
af:
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
k:
	m.G0 = h + 16
	ar = 25953144
	p = 64261
	bM = m.G0
	i = bM - 16
	m.G0 = i
	D = 64263
	q = *(*int32)(unsafe.Add(a, _consts[64]))
	if q&1 == 0 {
		goto c
	}
	if q != 1 {
		goto ag
	}
	at = -2
ah:
	bO = *(*int32)(unsafe.Add(a, _consts[55]))
	bP = *(*int32)(unsafe.Add(a, _consts[62]))
	if bO|bP != 0 {
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bQ&1 != 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, _consts[63]))
	au = bR + q<<2
	if p == at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(au-4))) = p
	bS = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	bT = Fn8667(m, ar, bS+2)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, _consts[64]))
	aw = 1
	*(*int32)(unsafe.Add(a, _consts[64])) = av + aw
	bU = *(*int32)(unsafe.Add(a, _consts[63]))
	ax = 2
	*(*int32)(unsafe.Add(a, uint32(bU+av<<(uint(ax)%32)))) = D
	ay = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = ay + aw
	bV = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(bV+ay<<(uint(ax)%32)))) = 1114112
l:
	E = *(*int32)(unsafe.Add(a, _consts[72]))
	if E == 0 {
		goto m
	}
	if E != 25542640 {
		goto aj
	}
ak:
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
m:
	m.G0 = i + 16
	m.StepsLeft = b - 1
	bW = Fn8705(m, 25953144)
	a = m.M
	b = m.StepsLeft
	bX = 1
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(bX)
	goto U
a:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	m.StepsLeft = b - 1
	Fn8668(m, e, g+4, 2)
	a = m.M
	b = m.StepsLeft
	goto i
W:
	bk = *(*int32)(unsafe.Add(a, _consts[63]))
	ad = *(*int32)(unsafe.Add(a, uint32(bk+l<<2-8)))
	if k < ad {
		goto a
	}
	ae = ad
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(af-8))) = z
	goto h
Z:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto aa
b:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	m.StepsLeft = b - 1
	Fn8668(m, c, h+4, 2)
	a = m.M
	b = m.StepsLeft
	goto k
ab:
	bD = *(*int32)(unsafe.Add(a, _consts[63]))
	ak = *(*int32)(unsafe.Add(a, uint32(bD+o<<2-8)))
	if n < ak {
		goto b
	}
	al = ak
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(am-8))) = B
	goto j
ae:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto af
c:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	m.StepsLeft = b - 1
	Fn8668(m, ar, i+4, 2)
	a = m.M
	b = m.StepsLeft
	goto m
ag:
	bN = *(*int32)(unsafe.Add(a, _consts[63]))
	as = *(*int32)(unsafe.Add(a, uint32(bN+q<<2-8)))
	if p < as {
		goto c
	}
	at = as
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(au-8))) = D
	goto l
aj:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto ak
f:
	N = L
	goto V
e:
	b1 = 25953124
al:
	aQ++
	if aQ&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	b2 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[70])), base.Ui32(J), base.Ui32(H)))
	if J != b2 {
		goto al
	}
	K = 0
	if base.B2i32(aA == K)|base.B2i32(az == K) == K {
		goto am
	}
an:
	t = 0
	if base.B2i32(bZ == t)&base.B2i32(t <= J) != 0 {
		L = t
		goto f
	}
	b3 = base.AtomicNotify(m, b1, int32(0), int32(1))
	L = t
	goto f
g:
	if az != 0 {
		goto ao
	}
ap:
	aE = aC << 1 & (r << 29) >> 31 & 2147483647
	aF = *(*int32)(unsafe.Add(a, _consts[73]))
	G = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(aF))) = G
	if G == aB+124 {
		H = aE
		I = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G-4))) = aF
	H = aE
	I = s
	goto e
ao:
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = 25953136
	goto ap
am:
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = 0
	goto an
x:
	aJ = 0
	goto y
A:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto B
O:
	aO = 0
	goto P
R:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto S
}
func Fn4424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, ah, ai, y, v, aj, ak, al, i, J, am, j, an, ao, K int32
	var p, k, L, ap, aq, N, ar, O, P, as, Q, R, at, q, r, S int32
	var l, au, av, aw, ax, ay, z, T, az, A, U, B, C, D, V, W int32
	var X, Y, d, E, aA, aB, aC, aD, aE, aF, aG, aH, aI, F, aJ, Z int32
	var aa, aK, s, aL, n, t, w, aM, G, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, H, aX, u, aY, aZ, h, a0, a1, a2, a3, a4, x, a5 int32
	var a6, a7, g, f, ab, ac, ad, a8, o, I int64
	var ae, af, ag float64
	_ = ay
	e = m.G0
	c = e + -64
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(ah) < uint32(ai) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a4 = m.G0
	x = a4 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(x))) = F
	m.StepsLeft = b - 1
	a5 = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a5
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = e + -48
	m.StepsLeft = b - 1
	Fn4698(m, y, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a6 = Fn4943(m, l2, y, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a6
	v = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = e + -32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(al) <= uint32(ak) {
		goto m
	}
	i = e + -24
	J = e + -16
	m.StepsLeft = b - 1
	Fn4698(m, J, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn4943(m, l2, J, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	j = e + -40
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch an - 25 {
	case 0, 1:
		goto n
	case 2, 3:
		goto o
	default:
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8611050
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	m.G0 = c - -64
	m.StepsLeft = b
	return h
c:
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a8 | -515396075520
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	F = aI - 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uint32(aa) <= uint32(F) {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	s = aK + F<<3
	aL = m.G0
	n = aL - 16
	m.G0 = n
	o = *(*int64)(unsafe.Add(a, uint32(s)))
	if uint64(o) < 18446743571198377984 {
		goto e
	}
	t = base.I32_wrap_i64(o)
	w = t & -1048576
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if aM != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(w)+32))
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if aN == 0 {
		goto e
	}
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(aO)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if aP == 1 {
		goto t
	}
u:
	aU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aU, t, aW)
	a = m.M
	b = m.StepsLeft
e:
	I = *(*int64)(unsafe.Add(a, uint32(e+-16)))
	*(*int64)(unsafe.Add(a, uint32(s))) = I
	if uint64(I) < 18446743571198377984 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I)&-1048576)))
	if H == 0 {
		goto f
	}
	if 18446743571198377984 <= uint64(o) {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	m.StepsLeft = b - 1
	Fn1422(m, H, H, n+8, 19)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = n + 16
	h = 1
	goto b
g:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	aH = aG ^ 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aH)
	goto c
x:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aF != 26 {
		goto c
	}
	goto g
s:
	m.StepsLeft = b - 1
	aE = Fn5205(m, l1, i, j, e+-49)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto c
	}
	h = 0
	goto b
q:
	m.StepsLeft = b - 1
	aD = Fn5204(m, l1, i, j, e+-49)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto c
	}
	h = 0
	goto b
r:
	m.StepsLeft = b - 1
	aC = Fn5203(m, l1, i, j, e+-49)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto c
	}
	h = 0
	goto b
p:
	m.StepsLeft = b - 1
	aB = Fn5202(m, l1, i, j, e+-49)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto c
	}
	h = 0
	goto b
o:
	K = 0
	g = *(*int64)(unsafe.Add(a, uint32(j)))
	ae = base.F64_reinterpret_i64(g)
	f = *(*int64)(unsafe.Add(a, uint32(i)))
	ab = -549755813889
	if base.B2i32(4294967296 <= uint64(g^f))&(base.B2i32(uint64(ab) < uint64(f))|base.B2i32(uint64(ab) < uint64(g))) == K {
		goto y
	}
	ad = -536870912001
	if base.B2i32(uint64(ad) < uint64(f))|base.B2i32(uint64(ad) < uint64(g)) != 0 {
		d = 0
		goto a
	}
	if uint64(f) < 18446743528248705024 {
		goto z
	}
	af = base.F64_convert_i32_s(base.I32_wrap_i64(f))
A:
	if uint64(g) < 18446743528248705024 {
		goto B
	}
	ag = base.F64_convert_i32_s(base.I32_wrap_i64(g))
C:
	d = base.F64_eq(af, ag)
a:
	*(*uint8)(unsafe.Add(a, uint32(e+-49))) = uint8(d)
	E = 1
h:
	if E == 0 {
		h = K
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aA == 28 {
		goto g
	}
	goto c
n:
	m.StepsLeft = b - 1
	ao = Fn6521(m, l1, i, j, e+-49)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto x
	}
	h = 0
	goto b
y:
	ac = f & -4294967296
	if ac == -489626271744 {
		goto D
	}
	if uint64(f) <= 18446743528248705023 {
		goto E
	}
	if ac == -493921239040 {
		goto F
	}
	d = base.B2i32(f == g)
	goto a
D:
	p = base.I32_wrap_i64(f)
	k = base.I32_wrap_i64(g)
	if p == k {
		d = 1
		goto a
	}
	L = 0
	ap = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ap != aq {
		d = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N&8 != 0 {
		goto G
	}
H:
	if N&16 != 0 {
		P = p
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn5955(m, p, l1)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		P = O
		goto i
	}
	E = 0
	goto h
G:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ar&8 != 0 {
		d = L
		goto a
	}
	goto H
i:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if as&16 != 0 {
		R = k
		goto j
	}
	m.StepsLeft = b - 1
	Q = Fn5955(m, k, l1)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		R = Q
		goto j
	}
	E = 0
	goto h
j:
	m.StepsLeft = b - 1
	at = Fn5958(m, P, R)
	a = m.M
	b = m.StepsLeft
	d = at
	goto a
E:
	d = base.F64_eq(ae, base.F64_reinterpret_i64(f))
	goto a
F:
	q = base.I32_wrap_i64(f)
	r = base.I32_wrap_i64(g)
	if q == r {
		d = 1
		goto a
	}
	S = 0
	l = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if l != au {
		d = S
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if (av^aw)&8 != 0 {
		d = S
		goto a
	}
	if l == 0 {
		d = 1
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ay = base.B2i32(uint32(l) < 3)
	if uint32(l) < 3 {
		goto I
	}
	z = ax
J:
	if z != 0 {
		goto K
	}
	T = 4
L:
	az = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(l) < 3 {
		goto M
	}
	A = az
N:
	if A != 0 {
		goto O
	}
	U = 4
P:
	B = U
	C = T
	D = l - 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	X = base.B2i32(V == W)
	if V != W {
		d = X
		goto a
	}
	Y = 4
	if D != 0 {
		B = B + Y
		C = C + Y
		D = D - 1
		goto Q
	}
	d = X
	goto a
I:
	z = r + 8
	goto J
K:
	T = z
	goto L
M:
	A = q + 8
	goto N
O:
	U = A
	goto P
z:
	af = base.F64_reinterpret_i64(f)
	goto A
B:
	ag = ae
	goto C
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+68))
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS+172)))
	if aR != aT {
		goto e
	}
	goto u
f:
	if uint64(o) < 18446743571198377984 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if aY != 1 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if s == aZ {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1413(m, u, n+12)
	a = m.M
	b = m.StepsLeft
	goto d
v:
	aX = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if aX != 0 {
		goto d
	}
	goto w
R:
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = 0
	goto d
}
func Fn4475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, d, D, E, F, G, H, k, I, v, p, q, J int32
	var r, K, w, x, L, g, N, e, h, l, O, s, P, Q, R, S int32
	var T, U, V, W, X, Y, t, Z, i, aa, ab, ac, ad, ae, n, af int32
	var y, z, o, f, u int64
	var j float64
	A = m.G0
	c = A - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(B) < uint32(C) {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = m.G0
	n = ae - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	m.StepsLeft = b - 1
	af = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = af
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8613211
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8618024
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614462
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622456
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8618683
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = c + 16
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if y&-4294967296 != -489626271744 {
		goto l
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(y)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + 24
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(F) <= uint32(E) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if z&-4294967296 != -541165879296 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(H) <= uint32(G) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(o) {
		goto j
	}
	if uint64(o) < 18446743528248705024 {
		goto m
	}
	j = base.F64_convert_i32_s(base.I32_wrap_i64(o))
n:
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09))|base.B2i32(4294967296 <= uint64(base.I64_trunc_sat_f64_s(j)+2147483648)) != 0 {
		goto i
	}
	k = base.I32_wrap_i64(z)
	if k < 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(v) < uint32(k) {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(j)
	if base.B2i32(p < 0)|base.B2i32(uint32(v-k) < uint32(p)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	q = Fn1998(m, l1, c+12, k, p)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(q != 0)
m:
	j = base.F64_reinterpret_i64(o)
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(q) | -489626271744
	J = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	r = J - 1
	K = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	w = *(*int32)(unsafe.Add(a, uint32(K)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(x) <= uint32(r) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	g = L + r<<3
	N = m.G0
	e = N - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	l = h & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+32))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if P == 0 {
		goto b
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(Q)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if R == 1 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, W, h, Y)
	a = m.M
	b = m.StepsLeft
b:
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = u
	if uint64(u) < 18446743571198377984 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&-1048576)))
	if t == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(f) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, t, t, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+68))
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if T != V {
		goto b
	}
	goto r
e:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if aa != 1 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == ab {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if Z != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4707(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, J, g, ax, K, k, B, L, N, ay, az, aA, O, aB, aC, aD int32
	var aE, P, Q, R, C, S, T, D, U, E, aF, aG, f, c, l, F int32
	var V, n, h, W, o, p, X, Y, Z, q, r, aa, ab, s, ac, ad int32
	var aH, ae, aI, aJ, af, ag, ah, ai, aK, aL, G, d, aM, e, t, H int32
	var aj, u, i, ak, v, w, al, am, an, x, y, ao, ap, z, aN, aq int32
	var ar, I, aO, as, at, aP, aQ, au, aR, aS, aT, av, aU, aV, aW, aX int32
	var aY, aw, aZ, A, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	j = l2
	J = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if g != 0 {
		goto h
	}
	C = J
i:
	S = 0
	if 12 < uint32(j) {
		goto j
	}
	T = S
k:
	D = T + C
	if uint32(j) < 13 {
		goto l
	}
	U = 8
m:
	E = D + U
	if uint32(E) <= 79 {
		goto n
	}
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(aY)
	m.StepsLeft = b
	return
h:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	K = g
	k = ax
	B = J
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	a1 = *(*int64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(L != j)|base.B2i32(l1 != a1) == 0 {
		goto p
	}
	if uint32(L) < 13 {
		goto q
	}
	P = 8
r:
	Q = P + B
	R = K - 1
	if R != 0 {
		K = R
		k = k + 16
		B = Q
		goto o
	}
	C = Q
	goto i
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N == ay {
		goto s
	}
	O = N
t:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = int32(uint32(B) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(O+aB))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + 1
	m.StepsLeft = b
	return
u:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	az = Fn11088(m, l0+16, 1, 64)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = aA
	goto t
q:
	P = 4
	goto r
v:
	aw = 0
	aZ = m.G0
	A = aZ - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	m.StepsLeft = b - 1
	a0 = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a0
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = (S - C) & 4
	goto k
l:
	U = 4
	goto m
n:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if aF+4 == D {
		goto w
	}
	G = g
x:
	d = l0 + 80
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if G == aM {
		goto y
	}
	aq = G
z:
	ar = 1
	I = aq + ar
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I
	if I == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	as = aO + I<<4
	*(*uint8)(unsafe.Add(a, uint32(as-8))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(as-16))) = l1
	at = ar
A:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aQ = at & aP
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aQ)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au == aR {
		goto B
	}
	av = au
C:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = int32(uint32(D) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(av+aU))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = E
	m.StepsLeft = b
	return
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g != aG {
		ad = g
		goto c
	}
	f = l0 + 80
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == l0+96 {
		n = 16
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l == 0 {
		n = 1
		goto d
	}
	if 67108863 < uint32(l) {
		goto D
	}
	F = 1
	V = l << 5
	n = l<<(uint(F)%32) | base.B2i32(15 < uint32(F<<(uint(0-base.I32_clz(V-F))%32)-V))
d:
	m.StepsLeft = b - 1
	h = Fn1061(m, n<<4)
	a = m.M
	b = m.StepsLeft
	if l0+96 == c {
		goto E
	}
	if h == 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	s = 1
a:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if s != 0 {
		ad = ac
		goto c
	}
	ah = ac
	ai = 0
I:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aL = ai & aK
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aL)
	G = ah
	goto x
c:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ae = aH + ad<<4
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+8)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	af = 1
	ag = aJ + af
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ag
	ah = ag
	ai = af
	goto I
D:
	s = 0
	goto a
E:
	if h == 0 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W == 0 {
		goto e
	}
	o = h
	p = c
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = a3
	X = 16
	Y = p + X
	if uint32(Y) < uint32(c+W<<4) {
		o = o + X
		p = Y
		goto K
	}
	goto e
J:
	s = 0
	goto a
F:
	s = 0
	goto a
G:
	q = c
	r = h
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(r))) = a5
	aa = 16
	ab = q + aa
	if uint32(ab) < uint32(c+Z<<4) {
		q = ab
		r = r + aa
		goto L
	}
	goto H
y:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == l0+96 {
		u = 16
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t == 0 {
		u = 1
		goto f
	}
	if 67108863 < uint32(t) {
		goto M
	}
	H = 1
	aj = t << 5
	u = t<<(uint(H)%32) | base.B2i32(15 < uint32(H<<(uint(0-base.I32_clz(aj-H))%32)-aj))
f:
	m.StepsLeft = b - 1
	i = Fn1061(m, u<<4)
	a = m.M
	b = m.StepsLeft
	if l0+96 == e {
		goto N
	}
	if i == 0 {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	z = 1
b:
	if z == 0 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aq = aN
	goto z
M:
	z = 0
	goto b
N:
	if i == 0 {
		goto S
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak == 0 {
		goto g
	}
	v = i
	w = e
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = a7
	al = 16
	am = w + al
	if uint32(am) < uint32(e+ak<<4) {
		v = v + al
		w = am
		goto T
	}
	goto g
S:
	z = 0
	goto b
O:
	z = 0
	goto b
P:
	x = e
	y = i
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(y))) = a9
	ao = 16
	ap = x + ao
	if uint32(ap) < uint32(e+an<<4) {
		x = ap
		y = y + ao
		goto U
	}
	goto Q
R:
	at = 0
	goto A
V:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = E
	m.StepsLeft = b
	return
B:
	m.StepsLeft = b - 1
	aS = Fn11088(m, l0+16, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto V
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = aT
	goto C
}
func Fn4808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, r, d, f, E, F, G, g, H, h, I, s, t, u, J, v int32
	var w, x, b, K, i, L, j, N, k, y, l, O, n, z, A, P int32
	var o, Q, R, B, p, C, e int32
	var q int64
	D = m.G0
	r = 16
	d = D - r
	m.G0 = d
	f = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&r == 0 {
		e = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	m.StepsLeft = c - 1
	Fn6986(m, d+8, l1, l2)
	a = m.M
	c = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if H == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h&28 != 4 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[75]))))
	if I&2 == 0 {
		goto c
	}
	switch g + -64 {
	case 0, 3:
		goto b
	default:
	}
	if h&1 == 0 {
		goto b
	}
	s = h & 2
	t = g - 63
	u = 0
	if base.B2i32(12 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&5449 == u) == u {
		goto e
	}
	if s != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	e = f
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return e
c:
	q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = q
	if q&1095216660480 == 0 {
		e = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if v&18432 != 0 {
		e = f
		goto a
	}
	w = 0
	if v&32768 == w {
		e = w
		goto a
	}
	x = base.I32_wrap_i64(q)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.StepsLeft = c - 1
	i = Fn7024(m, K+2448, b, l1)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto f
	}
	A = int32(uint32(x) >> 12)
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(P) <= uint32(A) {
		p = 2
		goto d
	}
	o = 2
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+A<<(uint(o)%32))))
	if int32(uint32(R)>>(uint(int32(uint32(x)>>7)&30)%32))&3 != o {
		goto g
	}
	B = 0
h:
	p = B
d:
	C = p
i:
	e = C
	goto a
e:
	if s != 0 {
		goto b
	}
	goto c
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+1100))
	if L < 2 {
		p = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = 0
	j = b + 1104
	N = *(*int32)(unsafe.Add(a, uint32(b)+1104))
	if j == N {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = -523986010112
	l = b + 1128
	O = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if l == O {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 0
	C = 1
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = -523986010112
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = k + 3936
	y = *(*int32)(unsafe.Add(a, uint32(k)+3940))
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+3940)) = j
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = n + 3816
	z = *(*int32)(unsafe.Add(a, uint32(n)+3820))
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+3820)) = l
	goto m
g:
	B = o
	goto h
}
func Fn4855(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, h, a7, a8, a9, ba, bb, aa, ab, bc, bd, be, bf, q, bg, ac int32
	var bh, i, n, bi, d, bj, r, bk, bl, ad, ae, af, s, ag, G, ah int32
	var t, bm, ai, H, aj, I, bn, bo, bp, bq, ak, al, am, j, u, an int32
	var br, bs, bt, ao, ap, aq, bu, J, bv, g, c, ar, as, bw, bx, by int32
	var at, bz, bA, bB, au, bC, bD, K, bE, bF, bG, av, bH, bI, bJ, bK int32
	var bL, bM, bN, v, bO, e, bP, w, bQ, bR, aw, ax, ay, x, az, L int32
	var aA, y, bS, aB, z, aC, N, bT, bU, bV, bW, aD, aE, aF, k, A int32
	var aG, bX, bY, bZ, aH, aI, aJ, b0, O, b1, o, b2, b3, b4, b5, b6 int32
	var aK, b7, b8, B, b9, f, ca, C, cb, cc, aL, aM, aN, D, aO, P int32
	var aP, E, cd, aQ, Q, aR, R, ce, cf, cg, ch, aS, aT, aU, l, F int32
	var aV, ci, cj, ck, aW, aX, aY, cl, S, cm, p, cn, co, cp, cq, cr int32
	var aZ, cs, ct, cu, T, a0, a1, a2, cv, cw int32
	var cx, U, V, a3, cy, W, X, a4, cz, cA, Y, Z, a5, cB int64
	a6 = m.G0
	h = a6 - 16
	m.G0 = h
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if a7 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	aa = bb
n:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+296))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be<<3)+uint32(_consts[75]))))
	if bf&16 != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	i = Fn4823(m, l1)
	a = m.M
	b = m.StepsLeft
	n = 3
	bi = m.G0
	d = bi - 32
	m.G0 = d
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ad = *(*int32)(unsafe.Add(a, uint32(bl)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if ae == n {
		goto q
	}
	if ad != 25455664 {
		goto g
	}
	af = r + 16
	s = 0
r:
	U = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if U&4294967294 == 0 {
		j = n
		u = s
		goto d
	}
	if s != 0 {
		goto s
	}
	ag = -3
t:
	G = ag + n
	ah = base.I32_wrap_i64(U) >> 1
	if uint32(G) < uint32(ah) {
		I = G
		a3 = U
		goto h
	}
	ak = G
	al = ah
	am = s
u:
	j = ak - al + 3
	u = am
d:
	switch ae - 1 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aa = a8
	goto n
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+64))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = bg + ac
	bh = *(*int32)(unsafe.Add(a, uint32(q)+72))
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = bh + ac
	goto p
x:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = c + 16
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if as == bw {
		goto y
	}
	at = as
z:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(at+bz))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = bB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	K = au
A:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bE == K {
		goto B
	}
	av = K
C:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(av+bH))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bJ + 1
D:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bL + 1
	m.StepsLeft = b - 1
	Fn4706(m, c, g)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	Fn11169(m, bM, g, bN, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	v = 4
	bO = m.G0
	e = bO - 32
	m.G0 = e
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if ax == 3 {
		goto E
	}
	if aw != 25455664 {
		goto i
	}
	ay = w + 16
	x = 0
F:
	W = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if W&4294967294 == 0 {
		k = v
		A = x
		goto e
	}
	if x != 0 {
		goto G
	}
	az = -3
H:
	L = az + v
	aA = base.I32_wrap_i64(W) >> 1
	if uint32(L) < uint32(aA) {
		N = L
		a4 = W
		goto j
	}
	aD = L
	aE = aA
	aF = x
I:
	k = aD - aE + 3
	A = aF
e:
	switch ax - 1 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 32
	goto x
h:
	if a3&4294967288 == 0 {
		goto L
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	bq = Fn4829(m, bp, i, I)
	a = m.M
	b = m.StepsLeft
	g = bq
	goto a
g:
	t = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ai = *(*int32)(unsafe.Add(a, uint32(bm)))
	if ai == t {
		j = n
		u = t
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(ai+24)))
	if V&4294967294 == 0 {
		j = n
		u = t
		goto d
	}
	H = 0
	aj = base.I32_wrap_i64(V) >> 1
	if uint32(aj) <= uint32(H) {
		ak = H
		al = aj
		am = t
		goto u
	}
	I = H
	a3 = V
	goto h
q:
	if ad != 25455664 {
		goto g
	}
	cx = *(*int64)(unsafe.Add(a, uint32(r+24)))
	af = r + 16
	s = base.B2i32(cx&4294967294 != 0)
	goto r
s:
	ag = -2
	goto t
L:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	bo = Fn4759(m, bn, i, I<<3+40)
	a = m.M
	b = m.StepsLeft
	g = bo
	goto a
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u != 0 {
		goto M
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	m.StepsLeft = b - 1
	bv = Fn4830(m, ap, j&255, ao-J, d+16)
	a = m.M
	b = m.StepsLeft
	g = bv
	goto a
v:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = an
	br = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	m.StepsLeft = b - 1
	bt = Fn4830(m, bs, j&255, br, d+8)
	a = m.M
	b = m.StepsLeft
	g = bt
	goto a
M:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	m.StepsLeft = b - 1
	bu = Fn4830(m, ap, j&255, ao, d+12)
	a = m.M
	b = m.StepsLeft
	g = bu
	goto a
N:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = bD
	goto A
y:
	m.StepsLeft = b - 1
	bx = Fn11088(m, ar, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto N
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = by
	goto z
O:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bK)
	goto D
B:
	m.StepsLeft = b - 1
	bF = Fn11088(m, ar, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto O
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = bG
	goto C
P:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if b2 == 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aK = b6
R:
	cz = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cz
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	b8 = Fn4731(m, b7, h+8, o, 0)
	a = m.M
	b = m.StepsLeft
	B = 5
	b9 = m.G0
	f = b9 - 32
	m.G0 = f
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	C = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if aM == 3 {
		goto S
	}
	if aL != 25455664 {
		goto k
	}
	aN = C + 16
	D = 0
T:
	Y = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if Y&4294967294 == 0 {
		l = B
		F = D
		goto f
	}
	if D != 0 {
		goto U
	}
	aO = -3
V:
	P = aO + B
	aP = base.I32_wrap_i64(Y) >> 1
	if uint32(P) < uint32(aP) {
		R = P
		a5 = Y
		goto l
	}
	aS = P
	aT = aP
	aU = D
W:
	l = aS - aT + 3
	F = aU
f:
	switch aM - 1 {
	case 0:
		goto X
	default:
	case 2:
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = e + 32
	goto P
j:
	if a4&4294967288 == 0 {
		goto Z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	bW = Fn4829(m, bV, i, N)
	a = m.M
	b = m.StepsLeft
	o = bW
	goto b
i:
	y = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if aB == y {
		k = v
		A = y
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(aB+24)))
	if X&4294967294 == 0 {
		k = v
		A = y
		goto e
	}
	z = 1
	aC = base.I32_wrap_i64(X) >> (uint(z) % 32)
	if uint32(aC) <= uint32(z) {
		aD = z
		aE = aC
		aF = y
		goto I
	}
	N = z
	a4 = X
	goto j
E:
	if aw != 25455664 {
		goto i
	}
	cy = *(*int64)(unsafe.Add(a, uint32(w+24)))
	ay = w + 16
	x = base.B2i32(cy&4294967294 != 0)
	goto F
G:
	az = -2
	goto H
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	bU = Fn4759(m, bT, i, N<<3+40)
	a = m.M
	b = m.StepsLeft
	o = bU
	goto b
K:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A != 0 {
		goto aa
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	m.StepsLeft = b - 1
	b1 = Fn4830(m, aI, k&255, aH-O, e+16)
	a = m.M
	b = m.StepsLeft
	o = b1
	goto b
J:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aG
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aG
	m.StepsLeft = b - 1
	bZ = Fn4830(m, bY, k&255, bX, e+8)
	a = m.M
	b = m.StepsLeft
	o = bZ
	goto b
aa:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aJ
	m.StepsLeft = b - 1
	b0 = Fn4830(m, aI, k&255, aH, e+12)
	a = m.M
	b = m.StepsLeft
	o = b0
	goto b
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aK = b3
	goto R
ab:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if cn == 0 {
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aZ = cr
ad:
	cB = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cB
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	T = *(*int32)(unsafe.Add(a, uint32(cu)))
	a0 = 25494368
	if uint32(T) < uint32(a0) {
		goto ae
	}
	a1 = a0
af:
	if uint32(T) < 25494080 {
		goto ag
	}
	a2 = a1
ah:
	cv = base.I32_div_s(T-a2, int32(24))
	m.StepsLeft = b - 1
	cw = Fn4807(m, cs, p, h+8, cv)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cw)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(g)
	m.G0 = h + 16
	m.StepsLeft = b
	return
c:
	m.G0 = f + 32
	goto ab
l:
	if a5&4294967288 == 0 {
		goto ai
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ch = Fn4829(m, cg, i, R)
	a = m.M
	b = m.StepsLeft
	p = ch
	goto c
k:
	E = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if aQ == E {
		l = B
		F = E
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(aQ+24)))
	if Z&4294967294 == 0 {
		l = B
		F = E
		goto f
	}
	Q = 2
	aR = base.I32_wrap_i64(Z) >> 1
	if uint32(aR) <= uint32(Q) {
		aS = Q
		aT = aR
		aU = E
		goto W
	}
	R = Q
	a5 = Z
	goto l
S:
	if aL != 25455664 {
		goto k
	}
	cA = *(*int64)(unsafe.Add(a, uint32(C+24)))
	aN = C + 16
	D = base.B2i32(cA&4294967294 != 0)
	goto T
U:
	aO = -2
	goto V
ai:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	cf = Fn4759(m, ce, i, R<<3+40)
	a = m.M
	b = m.StepsLeft
	p = cf
	goto c
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != 0 {
		goto aj
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	m.StepsLeft = b - 1
	cm = Fn4830(m, aX, l&255, aW-S, f+16)
	a = m.M
	b = m.StepsLeft
	p = cm
	goto c
X:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aV
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aV
	m.StepsLeft = b - 1
	ck = Fn4830(m, cj, l&255, ci, f+8)
	a = m.M
	b = m.StepsLeft
	p = ck
	goto c
aj:
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aY
	m.StepsLeft = b - 1
	cl = Fn4830(m, aX, l&255, aW, f+12)
	a = m.M
	b = m.StepsLeft
	p = cl
	goto c
ac:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aZ = co
	goto ad
ae:
	a1 = 25494080
	goto af
ag:
	a2 = 25493792
	goto ah
}
func Fn4933(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var n, o, u, p, L, N, O, q, P, Q, c, R, S, v, T, d int32
	var w, U, x, V, W, X, y, z, Y, A, e, B, C, Z, D, aa int32
	var ab, ac, f, E, F, r, ad, G, H, ae, af, g, h, s, i, j int32
	var ag, k, t, l, I, ah, J, ai, K int32
	_ = ag
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	u = o & 3
	if 2 <= uint32(u) {
		goto c
	}
	q = o & -4
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if P&1 != 0 {
		goto d
	}
	c = q
e:
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	if R&1 != 0 {
		goto f
	}
	v = c
g:
	T = *(*int32)(unsafe.Add(a, uint32(v+32)))
	d = T
a:
	w = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if w&2 != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w&256 != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(ac&-4)+24))
	E = *(*int32)(unsafe.Add(a, uint32(f)+28))
	F = E + f
	if F != 0 {
		goto j
	}
	r = 4
k:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+32))
	G = ad - E
	H = int32(uint32(G) >> 3)
	if uint32(G) < 8 {
		l = 0
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	g = x - af
	h = 0
	s = H
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(uint32(s-h)>>1) + h
	j = *(*int32)(unsafe.Add(a, uint32(r+i<<3)))
	if j == g {
		goto m
	}
	ag = base.B2i32(uint32(g) < uint32(j))
	if uint32(g) < uint32(j) {
		goto n
	}
	k = s
o:
	if uint32(g) < uint32(j) {
		goto p
	}
	t = i + 1
q:
	if k != t {
		h = t
		s = k
		goto l
	}
	l = k
b:
	if uint32(H) <= uint32(l) {
		goto r
	}
	I = r + l<<3
s:
	ah = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if J != 0 {
		goto t
	}
	K = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah&268435455 + K
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if u == 3 {
		goto v
	}
	p = o & -4
	L = 0
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if N&1 == L {
		d = p
		goto a
	}
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	d = O & -8
	goto a
d:
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	c = Q & -8
	goto e
f:
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	v = S & -8
	goto g
h:
	U = *(*int32)(unsafe.Add(a, uint32(n-44)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	m.StepsLeft = b
	return
i:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+112))
	y = *(*int32)(unsafe.Add(a, uint32(X)+776))
	z = *(*int32)(unsafe.Add(a, uint32(y)+152))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+148))
	A = 20
	e = Y + z*A - A
	B = z + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = B - 1
	if C == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	D = e - 20
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aa+ab != x {
		e = D
		B = C
		goto w
	}
	I = D + 24
	goto s
x:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8598208
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = F
	goto k
m:
	l = i
	goto b
n:
	k = i
	goto o
p:
	t = h
	goto q
t:
	ai = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = ai + 33
	goto u
}
func Fn4955(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, n, e, A, o, p, q, r, s, f, g, t, B, u, C, h int32
	var i, v, D, j, k, w, E, F, G, H, x, I, J, K, L, N int32
	var O, c, P, l, Q, d, R int32
	var S, T, y, U, V, W, X, Y, Z int64
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch z&383 - 48 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8593384
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G0
	d = Q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	R = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = R
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
j:
	O = m.G0
	c = O - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	P = Fn10873(m, 8584077, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = P
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(L-N))))
	m.StepsLeft = b
	return Y | Z<<32
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(x-I))))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = int64(*(*uint32)(unsafe.Add(a, uint32(x-J))))
	m.StepsLeft = b
	return W<<32 | X
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if w != 1 {
		goto n
	}
	if j == 0 {
		goto o
	}
	l = j
	goto d
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if v != 1 {
		goto p
	}
	if h == 0 {
		goto m
	}
	l = h
	goto d
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if t != 1 {
		goto q
	}
	if f == 0 {
		goto r
	}
	l = f
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = int32(uint32(A-o) >> 3)
	if uint32(p) <= uint32(n) {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(p) <= uint32(q) {
		goto k
	}
	r = e + o
	s = 3
	S = *(*int64)(unsafe.Add(a, uint32(r+q<<(uint(s)%32))))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(r+n<<(uint(s)%32)))))
	m.StepsLeft = b
	return S<<32 | T
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u != 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	m.StepsLeft = b
	return y<<32 | y
s:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if int32(uint32(B)>>(uint(f)%32))&1 == 0 {
		goto b
	}
	goto c
q:
	if t == 2 {
		goto s
	}
	goto a
t:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if int32(uint32(D)>>(uint(h)%32))&1 == 0 {
		goto b
	}
	goto c
p:
	if v == 2 {
		goto t
	}
	goto a
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(F-G))))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	m.StepsLeft = b
	return U | V<<32
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if int32(uint32(E)>>(uint(j)%32))&1 == 0 {
		goto b
	}
	goto c
n:
	if w == 2 {
		goto u
	}
	goto a
	goto a
}
func Fn5040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var V, s, e, W, f, n, X, t, Y, u, o, Z, aa, v, w, ab int32
	var ac, x, ad, y, z, ae, af, p, ag, ah, i, ai, aj, ak, A, al int32
	var am, b, B, C, an, ao, ap, aq, j, D, ar, E, as, at, au, F int32
	var av, aw, G, ax, ay, q, az, H, aA, aB, I, J, K, aC, L, aD int32
	var d, N, k, O, g, aE, aF, aG, P, aH, aI, aJ, Q, R, r, S int32
	var aK, aL, h, T, aM, l int32
	var aN, U int64
	V = m.G0
	s = 16
	e = V - s
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(W+s)))
	if f == 0 {
		goto a
	}
	n = f & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if X != 0 {
		goto a
	}
	t = n - -64
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(f)>>6)&16380-256)))))
	u = int32(uint32(f) >> 3)
	if int32(uint32(Y)>>(uint(u)%32))&1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if Z != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ad == 1 {
		goto a
	}
	y = 1
	z = u&131071 + y
	ae = 0
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(z)>>3)&32764-256)))))
	if int32(uint32(af)>>(uint(z)%32))&y == ae {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	i = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+792))
	*(*int32)(unsafe.Add(a, uint32(i)+792)) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(ak+16)))
	*(*uint32)(unsafe.Add(a, uint32(e)+12)) = uint32(aN)
	A = 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1 + A
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	am = m.G0
	b = am - 96
	m.G0 = b
	B = e + A
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if ao&48 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 27
	D = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+83)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + 12
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = b + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	m.StepsLeft = c - 1
	as = Fn6680(m, E, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F != 0 {
		goto g
	}
h:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	G = as
i:
	m.G0 = b + 96
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	q = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = p
	if p != 0 {
		goto j
	}
	H = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = H
	if q != 0 {
		goto l
	}
m:
	if G == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB == 0 {
		goto o
	}
	I = -4
	J = 0
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = I + 4
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	L = K + aC
	aD = m.G0
	d = aD - 16
	m.G0 = d
	N = 1
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	switch k & 7 {
	case 0:
		goto q
	default:
		h = N
	case 4:
		goto r
	}
d:
	m.G0 = d + 16
	if h == 0 {
		l = h
		goto b
	}
	T = J + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(T) < uint32(aM) {
		I = K
		J = T
		goto p
	}
	l = h
b:
	m.G0 = e + 16
	m.StepsLeft = c
	return l
e:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = 7
	w = f & v
	if w == v {
		goto s
	}
	x = w
t:
	m.StepsLeft = c - 1
	Fn3508(m, aa, f&-8, x)
	a = m.M
	c = m.StepsLeft
	goto a
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[5])))
	x = ac
	goto t
f:
	m.StepsLeft = c - 1
	ap = Fn5064(m, l1, B, l3)
	a = m.M
	c = m.StepsLeft
	G = ap
	goto i
g:
	m.StepsLeft = c - 1
	Fn1062(m, F)
	a = m.M
	c = m.StepsLeft
	goto h
j:
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = az
	goto k
l:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+792))
	*(*int32)(unsafe.Add(a, uint32(q)+792)) = aA - 1
	goto m
n:
	l = 0
	goto b
o:
	l = 1
	goto b
r:
	O = 4
	g = k ^ O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d + O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 28
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aF != -1 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if P == aH {
		r = g
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if aI != 1 {
		goto v
	}
	Q = g
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	m.StepsLeft = c - 1
	R = Fn6029(m, l1, d+12)
	a = m.M
	c = m.StepsLeft
	if R != 0 {
		r = R
		goto c
	}
	S = 0
x:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	h = S
	goto d
q:
	m.StepsLeft = c - 1
	Fn3402(m, l1, k)
	a = m.M
	c = m.StepsLeft
	h = N
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(L))) = r | 4
	S = 1
	goto x
u:
	m.StepsLeft = c - 1
	Fn3403(m, l1, g)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = aG
	goto c
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = aJ
	goto w
}
func Fn5127(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, H, b, I, o, J, d, K, f, p, q, r, s, t, u, v int32
	var w, g, h, x, L, i, y, z, A, B, C, j, D, e, E, F int32
	var N, k, G int32
	var l int64
	n = 0
	H = m.G0
	b = H - 96
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(n)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if I != 0 {
		l = 3
	} else {
		l = 2
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if J != 0 {
		d = 3
	} else {
		d = 2
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+3))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if f == 0 {
	} else {
		p = base.I32_wrap_i64(l)
		if p == 0 {
		} else {
			base.MemoryCopy(m, b+92, l1+7, p)
		}
	}
	q = b + 16
	r = 0
	base.MemoryFill(m, q, r, int32(72))
	s = 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	t = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	u = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	v = q | 1
	if d != 0 {
		base.MemoryCopy(m, v, l1, d)
	} else {
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(d)
	if o != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+26)) = K
	} else {
	}
	if o != 0 {
		w = 4
	} else {
		w = 0
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(w)
	g = 0
	h = base.I32_wrap_i64(l)
	if base.B2i32(f == g)|base.B2i32(h == g) == g {
		base.MemoryCopy(m, b+31, b+92, h)
	} else {
	}
	if f != 0 {
		x = h
	} else {
		x = 0
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(x)
	m.StepsLeft = c - 1
	Fn2187(m, b+13, b+16)
	a = m.M
	c = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if L != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		i = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(i)
		y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
		z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
		A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		B = base.B2i32(A == i)
		if B|B == i {
			base.MemoryCopy(m, l0, v, A)
		} else {
		}
		if y != 0 {
			base.MemoryCopy(m, l0+3, b+26, y)
		} else {
		}
		if z != 0 {
			base.MemoryCopy(m, l0+7, b+31, z)
		} else {
		}
		C = *(*int32)(unsafe.Add(a, uint32(b)+88))
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
		if C != 0 {
			m.StepsLeft = c - 1
			Fn1062(m, C)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)+68))
		D = *(*int32)(unsafe.Add(a, uint32(b)+72))
		if D != 0 {
			e = j
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				E = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(e))) = 0
				if E != 0 {
					m.StepsLeft = c - 1
					Fn1062(m, E)
					a = m.M
					c = m.StepsLeft
				} else {
				}
				F = e + 4
				if uint32(F) < uint32(j+D<<2) {
					e = F
					continue
				}
				break
				break
			}
			N = *(*int32)(unsafe.Add(a, uint32(b)+68))
			k = N
		} else {
			k = j
		}
		if k != u {
			m.StepsLeft = c - 1
			Fn1062(m, k)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		G = *(*int32)(unsafe.Add(a, uint32(b)+36))
		if t != G {
			m.StepsLeft = c - 1
			Fn1062(m, G)
			a = m.M
			c = m.StepsLeft
		} else {
		}
		m.G0 = b + 96
		m.StepsLeft = c
		return
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8585424
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var q, ar, r, N, O, P, v, d, f, w, o, p, e, Q, s, t int32
	var R, S, g, x, T, U, u, b, V, F, G, W, X, Y, as, y int32
	var H, at, Z, aa, ab, ac, I, ad, J, ae, af, z, ag, au, ah, ai int32
	var K, av, aj, aw, ak, al, am, an, ao, ap, L, aq, h, i, j, k int32
	var l, n, A, B, C, D, E, ax, ay, az int32
	_ = aw
	q = 0
	ar = m.G0
	r = ar - 16
	m.G0 = r
	*(*uint8)(unsafe.Add(c, uint32(r)+15)) = uint8(q)
	if l1 != 0 {
		goto i
	}
	N = q
j:
	O = 0
	P = l1 - base.B2i32(l1 != O)
	v = 1
	d = l2
	f = O
	w = q
	o = N
	p = q
	e = q
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == l2+l3 {
		goto k
	}
	S = v
	g = w
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = S
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 3
	switch x {
	case 0:
		goto e
	case 1:
		x = T
		goto d
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		an = g
		goto f
	case 5:
		goto o
	default:
		A = x
		B = d
		C = g
		D = p
		E = e
	}
g:
	if o != 0 {
		goto p
	}
q:
	v = A
	d = B
	f = f + 1
	w = C
	o = 0
	p = D
	e = E
	goto c
i:
	N = l0
	goto j
r:
	if o != 0 {
		goto s
	}
t:
	m.G0 = r + 16
	m.StepsLeft = a
	return f
e:
	goto r
a:
	*(*uint8)(unsafe.Add(c, uint32(r)+15)) = uint8(l)
	A = h
	B = i
	C = j
	D = k
	E = n
	goto g
h:
	ap = ao - 4
	L = int32(uint32(e)>>(uint(ap)%32)) & 15
	if uint32(L) < 10 {
		goto u
	}
	aq = 55
v:
	h = 5
	i = d
	j = ap
	k = L
	l = aq + L
	n = e
	goto a
f:
	h = 5
	i = d
	j = an
	k = p
	l = p
	n = e
	goto a
k:
	Q = v
	s = w
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = Q
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch t {
	case 0:
		goto e
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		t = 2
		goto b
	case 4:
		an = s
		goto f
	case 5:
		goto z
	default:
		A = t
		B = d
		C = s
		D = p
		E = e
		goto g
	}
A:
	ao = s
	goto h
z:
	R = 0
	if s == R {
		Q = 3
		s = R
		goto w
	}
	goto A
x:
	t = 3
	goto b
y:
	t = 0
	goto b
n:
	u = d + 1
	b = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if uint32(b) <= 31 {
		goto B
	}
	if 126 < uint32(b) {
		goto C
	}
	aj = 4
	aw = base.B2i32(b == 0)
	if b == 0 {
		goto D
	}
	ak = 3
E:
	if b == 92 {
		goto F
	}
	al = ak
G:
	if b == 0 {
		goto H
	}
	am = b
I:
	h = al
	i = u
	j = g
	k = b
	l = am
	n = e
	goto a
J:
	ao = g
	goto h
o:
	U = 0
	if g == U {
		S = T
		g = U
		goto l
	}
	goto J
m:
	x = 0
	goto d
B:
	V = 120
	F = 4
	G = 92
	if b == 0 {
		goto K
	}
	W = 25455824
	X = 19
	Y = b & 255
	as = int32(*(*uint8)(unsafe.Add(c, _consts[76])))
	if base.B2i32(Y == as)|0 == 0 {
		goto L
	}
	ad = W
	J = X
M:
	if J == 0 {
		goto N
	}
	ae = ad
	af = J
O:
	z = ae
	ag = af
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(c, uint32(z))))
	if b&255 == au {
		goto Q
	}
	ah = 1
	ai = ag - ah
	if ai != 0 {
		z = z + ah
		ag = ai
		goto P
	}
N:
	K = 0
R:
	if K == 0 {
		goto S
	}
	av = int32(*(*uint8)(unsafe.Add(c, uint32(K)+1)))
	h = F
	i = u
	j = g
	k = av
	l = G
	n = e
	goto a
K:
	h = F
	i = u
	j = 8
	k = V
	l = G
	n = 0
	goto a
L:
	y = W
	H = X
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(c, uint32(y)))
	Z = at ^ Y*16843009
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		ae = y
		af = H
		goto O
	}
	ab = 4
	ac = y + ab
	I = H - ab
	if 3 < uint32(I) {
		y = ac
		H = I
		goto T
	}
	ad = ac
	J = I
	goto M
Q:
	K = z
	goto R
S:
	h = F
	i = u
	j = 8
	k = V
	l = G
	n = b
	goto a
C:
	h = 4
	i = u
	j = 8
	k = 120
	l = 92
	n = b
	goto a
D:
	ak = aj
	goto E
F:
	al = aj
	goto G
H:
	am = 92
	goto I
u:
	aq = 48
	goto v
p:
	if f == P {
		ay = 0
		*(*uint8)(unsafe.Add(c, uint32(o+P))) = uint8(ay)
		goto q
	}
	ax = int32(*(*uint8)(unsafe.Add(c, uint32(r)+15)))
	*(*uint8)(unsafe.Add(c, uint32(f+o))) = uint8(ax)
	v = A
	d = B
	f = f + 1
	w = C
	p = D
	e = E
	goto c
s:
	az = 0
	*(*uint8)(unsafe.Add(c, uint32(f+o))) = uint8(az)
	goto t
}
func Fn5142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var q, at, r, N, O, P, Q, v, d, f, w, o, p, e, R, s int32
	var t, S, T, g, x, U, V, u, b, W, F, G, X, Y, Z, au int32
	var y, H, av, aa, ab, ac, ad, I, ae, J, af, ag, z, ah, aw, ai int32
	var aj, K, ax, ak, al, am, ay, an, ao, ap, aq, ar, L, as, h, i int32
	var j, k, l, n, A, B, C, D, E, az, aA, aB int32
	_ = ay
	q = 0
	at = m.G0
	r = at - 16
	m.G0 = r
	*(*uint8)(unsafe.Add(c, uint32(r)+15)) = uint8(q)
	if l1 != 0 {
		goto i
	}
	N = q
j:
	O = 1
	P = 0
	Q = l1 - base.B2i32(l1 != P)
	v = O
	d = l2
	f = P
	w = q
	o = N
	p = q
	e = q
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == l2+l3<<(uint(O)%32) {
		goto k
	}
	T = v
	g = w
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = T
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 3
	switch x {
	case 0:
		goto e
	case 1:
		x = U
		goto d
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		ap = g
		goto f
	case 5:
		goto o
	default:
		A = x
		B = d
		C = g
		D = p
		E = e
	}
g:
	if o != 0 {
		goto p
	}
q:
	v = A
	d = B
	f = f + 1
	w = C
	o = 0
	p = D
	e = E
	goto c
i:
	N = l0
	goto j
r:
	if o != 0 {
		goto s
	}
t:
	m.G0 = r + 16
	m.StepsLeft = a
	return f
e:
	goto r
a:
	*(*uint8)(unsafe.Add(c, uint32(r)+15)) = uint8(l)
	A = h
	B = i
	C = j
	D = k
	E = n
	goto g
h:
	ar = aq - 4
	L = int32(uint32(e)>>(uint(ar)%32)) & 15
	if uint32(L) < 10 {
		goto u
	}
	as = 55
v:
	h = 5
	i = d
	j = ar
	k = L
	l = as + L
	n = e
	goto a
f:
	h = 5
	i = d
	j = ap
	k = p
	l = p
	n = e
	goto a
k:
	R = v
	s = w
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = R
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch t {
	case 0:
		goto e
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		t = 2
		goto b
	case 4:
		ap = s
		goto f
	case 5:
		goto z
	default:
		A = t
		B = d
		C = s
		D = p
		E = e
		goto g
	}
A:
	aq = s
	goto h
z:
	S = 0
	if s == S {
		R = 3
		s = S
		goto w
	}
	goto A
x:
	t = 3
	goto b
y:
	t = 0
	goto b
n:
	u = d + 2
	b = int32(*(*uint16)(unsafe.Add(c, uint32(d))))
	if uint32(b) <= 31 {
		goto B
	}
	if uint32(b) <= 126 {
		goto C
	}
	ay = base.B2i32(uint32(b) < 256)
	if uint32(b) < 256 {
		goto D
	}
	an = 117
E:
	if uint32(b) < 256 {
		goto F
	}
	ao = 16
G:
	h = 4
	i = u
	j = ao
	k = an
	l = 92
	n = b
	goto a
H:
	aq = g
	goto h
o:
	V = 0
	if g == V {
		T = U
		g = V
		goto l
	}
	goto H
m:
	x = 0
	goto d
B:
	W = 120
	F = 4
	G = 92
	if b == 0 {
		goto I
	}
	X = 25455824
	Y = 19
	Z = b & 255
	au = int32(*(*uint8)(unsafe.Add(c, _consts[76])))
	if base.B2i32(Z == au)|0 == 0 {
		goto J
	}
	ae = X
	J = Y
K:
	if J == 0 {
		goto L
	}
	af = ae
	ag = J
M:
	z = af
	ah = ag
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = int32(*(*uint8)(unsafe.Add(c, uint32(z))))
	if b&255 == aw {
		goto O
	}
	ai = 1
	aj = ah - ai
	if aj != 0 {
		z = z + ai
		ah = aj
		goto N
	}
L:
	K = 0
P:
	if K == 0 {
		goto Q
	}
	ax = int32(*(*uint8)(unsafe.Add(c, uint32(K)+1)))
	h = F
	i = u
	j = g
	k = ax
	l = G
	n = e
	goto a
I:
	h = F
	i = u
	j = 8
	k = W
	l = G
	n = 0
	goto a
J:
	y = X
	H = Y
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = *(*int32)(unsafe.Add(c, uint32(y)))
	aa = av ^ Z*16843009
	ab = -2139062144
	if (16843008-aa|aa)&ab != ab {
		af = y
		ag = H
		goto M
	}
	ac = 4
	ad = y + ac
	I = H - ac
	if 3 < uint32(I) {
		y = ad
		H = I
		goto R
	}
	ae = ad
	J = I
	goto K
O:
	K = z
	goto P
Q:
	h = F
	i = u
	j = 8
	k = W
	l = G
	n = b
	goto a
C:
	ak = base.B2i32(b == 0) | base.B2i32(b == 92)
	if ak != 0 {
		goto S
	}
	al = 3
T:
	if ak != 0 {
		goto U
	}
	am = b
V:
	h = al
	i = u
	j = g
	k = b
	l = am
	n = e
	goto a
S:
	al = 4
	goto T
U:
	am = 92
	goto V
D:
	an = 120
	goto E
F:
	ao = 8
	goto G
u:
	as = 48
	goto v
p:
	if f == Q {
		aA = 0
		*(*uint8)(unsafe.Add(c, uint32(o+Q))) = uint8(aA)
		goto q
	}
	az = int32(*(*uint8)(unsafe.Add(c, uint32(r)+15)))
	*(*uint8)(unsafe.Add(c, uint32(f+o))) = uint8(az)
	v = A
	d = B
	f = f + 1
	w = C
	p = D
	e = E
	goto c
s:
	aB = 0
	*(*uint8)(unsafe.Add(c, uint32(f+o))) = uint8(aB)
	goto t
}
func Fn5299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aA, n, S, T, U, V, W, q, r, aB, X, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, Y, w, Z, f, s, c, y, t, d, aa, o, ab int32
	var aK, aL, ac, z, A, B, ad, aM, aN, aO, aP, aQ, ae, aR, j, aS int32
	var aT, aU, aV, af, ag, aW, ah, ai, C, k, aX, aY, D, aZ, a0, a1 int32
	var aj, ak, a2, E, a3, a4, a5, al, x, a6, am, F, an, G, ao, H int32
	var ap, a7, aq, ar, as, at, g, a8, l, a9, ba, bb, bc, bd, be, bf int32
	var au, bg, bh, bi, bj, bk, I, bl, bm, J, K, L, u, e, av, p int32
	var aw, bn, bo, ax, N, O, P, ay, bp, bq, br, bs, bt, h, i int32
	var az, Q, bu, R, bv int64
	_, _, _, _, _, _ = aS, aT, aU, a6, bg, bl
	v = 0
	aA = m.G0
	n = aA - 16
	m.G0 = n
	if 89 <= uint32(l3) {
		goto n
	}
	if uint32(l3) < 9 {
		goto o
	}
	if uint32(l3) < 25 {
		goto p
	}
	if uint32(l3) < 57 {
		goto q
	}
	Z = 24
r:
	f = v
	s = Z
d:
	m.StepsLeft = b - 1
	c = Fn11186(m, l1, l4, s, 5, 25454056)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto s
	}
	J = 0
	if f == J {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	h = J
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = n + 16
	m.StepsLeft = b
	return
n:
	S = 12
	T = 1
	U = 0
	if l3 == U {
		q = U
		goto i
	}
	az = base.I64_extend_i32_u(l3) * base.I64_extend_i32_u(T)
	V = base.I32_wrap_i64(az)
	if uint32(l3|T) < 65536 {
		q = V
		goto i
	}
	if base.I32_wrap_i64(int64(uint64(az)>>32)) != 0 {
		goto u
	}
	W = V
v:
	q = W
i:
	m.StepsLeft = b - 1
	r = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto j
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r-4))))
	X = 0
	if base.B2i32(aB&3 == X)|base.B2i32(q == X) != 0 {
		goto j
	}
	base.MemoryFill(m, r, int32(0), q)
j:
	if r != 0 {
		f = r
		s = S
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD+172)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+968))
	if aG != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3511(m, aC+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
u:
	W = -1
	goto v
e:
	if w != 0 {
		f = w
		s = S
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	h = v
	i = 0
	goto a
w:
	Y = 0
A:
	w = Y
	goto e
x:
	m.StepsLeft = b - 1
	aJ = Fn1061(m, l3)
	a = m.M
	b = m.StepsLeft
	Y = aJ
	goto A
z:
	m.StepsLeft = b - 1
	aI = Fn1064(m, 0, l3)
	a = m.M
	b = m.StepsLeft
	w = aI
	goto e
y:
	m.StepsLeft = b - 1
	aH = Fn1063(m, l3, 1)
	a = m.M
	b = m.StepsLeft
	w = aH
	goto e
o:
	f = v
	s = 12
	goto d
p:
	f = v
	s = 16
	goto d
q:
	Z = 20
	goto r
B:
	K = c + 56
	if l3 != 0 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l2)
	L = c + 40
	*(*int64)(unsafe.Add(a, uint32(L))) = -541165879280
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = -532575944704
	u = 2
	R = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = R
	if uint64(R) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(R)&-1048576)))
	if e == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if av != c {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(u) < uint32(p) {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ax = bo + p
	if uint32(ax) < uint32(u) {
		goto f
	}
	N = 3
	O = ax
F:
	if uint32(u) < uint32(p) {
		goto G
	}
	P = p
H:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = P
	if uint32(N) < uint32(O) {
		goto I
	}
	ay = N
J:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ay - P
K:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = base.I64_extend_i32_u(K)
	bv = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(L))) = bv&4294967288 | -541165879296
	h = c
	i = K
	goto a
s:
	if f == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(c+48))) = base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l2)
	y = c + 40
	*(*int64)(unsafe.Add(a, uint32(y))) = -541165879280
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = -532575944704
	t = 2
	Q = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = Q
	if uint64(Q) < 18446743571198377984 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Q)&-1048576)))
	if d == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aa != c {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(t) < uint32(o) {
		goto L
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ac = aL + o
	if uint32(ac) < uint32(t) {
		goto g
	}
	z = 3
	A = ac
M:
	if uint32(t) < uint32(o) {
		goto N
	}
	B = o
O:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = B
	if uint32(z) < uint32(A) {
		goto P
	}
	ad = z
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ad - B
R:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = base.I64_extend_i32_u(f)
	bu = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bu&4294967288 | -541165879295
	if l3 == 0 {
		h = c
		i = f
		goto a
	}
	ae = c & -1048576
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aR != 0 {
		h = c
		i = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	aS = 48
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	aU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(l3)))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	af = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(aV) < uint32(af) {
		h = c
		i = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+968))
	if aW != 0 {
		h = c
		i = f
		goto a
	}
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ai == -1 {
		goto S
	}
	C = ai
T:
	if uint32(ah) < uint32(C) {
		h = c
		i = f
		goto a
	}
	k = ag + 832
	aX = 5
	aY = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aY+172)))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+968))
	if a0 != 0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+2349)) = uint16(aj)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2348)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(k)+2351)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(k)+2340)) = base.I64_extend_i32_u(ah) | base.I64_extend_i32_u(C)<<32
	if a1 == ak {
		goto U
	}
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2316)) = uint8(bi)
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if bj != 99 {
		goto h
	}
V:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+3196)), uint32(aX))
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	bl = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(I)+1260)), base.Ui32(int32(2))))
	bm = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I)+1276)), uint32(bm))
	m.StepsLeft = b - 1
	Fn7353(m, I)
	a = m.M
	b = m.StepsLeft
h:
	h = c
	i = f
	goto a
W:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto R
g:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aM != 1 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if aN != 0 {
		goto c
	}
	if aa != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = c
	aP = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aP) < uint32(aQ) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto c
L:
	ab = 3
	if uint32(ab) < uint32(o) {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+196))
	z = ab
	A = aK + o
	goto M
N:
	B = t
	goto O
P:
	ad = A
	goto Q
X:
	m.StepsLeft = b - 1
	aO = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto W
	}
	goto Y
S:
	C = af
	goto T
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(a2)+68))
	if E != D {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+968))
	if a4&-2 == 2 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+112))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(a5)+3668)) = uint8(al)
	x = *(*int32)(unsafe.Add(a, uint32(E)+112))
	a6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(x)+4020)), base.Ui32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(x)+944))
	if am == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(x)+940))
	an = am << 2
	G = an - 4
	ao = 28
	if G&ao != ao {
		goto Z
	}
	at = F
aa:
	if uint32(G) < 28 {
		goto l
	}
	g = at
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(a8)+2316)) = uint8(l)
	a9 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*uint8)(unsafe.Add(a, uint32(a9)+2316)) = uint8(l)
	ba = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(ba)+2316)) = uint8(l)
	bb = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(bb)+2316)) = uint8(l)
	bc = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*uint8)(unsafe.Add(a, uint32(bc)+2316)) = uint8(l)
	bd = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*uint8)(unsafe.Add(a, uint32(bd)+2316)) = uint8(l)
	be = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*uint8)(unsafe.Add(a, uint32(be)+2316)) = uint8(l)
	bf = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*uint8)(unsafe.Add(a, uint32(bf)+2316)) = uint8(l)
	au = g + 32
	if au != F+an {
		g = au
		goto ab
	}
l:
	bg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+4020)), base.Ui32(int32(1))))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if bh == 99 {
		goto V
	}
	goto h
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	H = F
	ap = 0 - (int32(uint32(G)>>2)+1)&7
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+2316)) = uint8(aq)
	ar = H + 4
	as = ap + aq
	if as != 0 {
		H = ar
		ap = as
		goto ac
	}
	at = ar
	goto aa
t:
	h = J
	i = 0
	goto a
C:
	base.MemoryFill(m, K, int32(0), l3)
	goto D
ad:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto K
f:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bp != 1 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if bq != 0 {
		goto b
	}
	if av != 0 {
		goto ae
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = c
	bs = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bs) < uint32(bt) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
E:
	aw = 3
	if uint32(aw) < uint32(p) {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+196))
	N = aw
	O = bn + p
	goto F
G:
	P = u
	goto H
I:
	ay = O
	goto J
ae:
	m.StepsLeft = b - 1
	br = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto ad
	}
	goto m
	goto m
}
func Fn5380(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, at, F, au, e, i, av, G, H, aw, j, ax, p, k, ay, q int32
	var I, J, az, K, L, aA, aB, aC, c, N, aD, O, n, g, aE, P int32
	var Q, aF, R, S, aG, T, U, V, r, W, f, aH, h, s, o, t int32
	var aI, d, u, v, w, x, y, z, X, Y, Z, aa, ab, ac, l, ad int32
	var A, ae, af, ag, B, C, ah, ai, aj, ak, al, aJ, D, am, an, ao int32
	var ap, aK, aq int32
	var aL, ar, as int64
	E = 0
	if 1048577 <= uint64(l2) {
		goto e
	}
	e = base.I32_wrap_i64(int64(uint64(l2-1) >> 5))
	i = e + 1
	if 32769 <= uint32(i) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1313)))
	if 0 < uint32(ax) {
		goto g
	}
	m.StepsLeft = b - 1
	aC = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = aC
b:
	if c != 0 {
		goto h
	}
i:
	W = 0
j:
	f = W
c:
	if f != 0 {
		goto k
	}
	aq = 0
l:
	m.StepsLeft = b
	return aq
e:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = at + F
	m.StepsLeft = b - 1
	Fn11038(m, l0, 695, 0, F)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = au - 1
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = av + G
	H = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, H)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aw - G
	f = H
	goto c
g:
	p = j + 1424
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	I = q + 24
	if !(uint32(I) <= uint32(ay)) {
		m.StepsLeft = b - 1
		aB = Fn3395(m, l0, 1, 42, 16, p)
		a = m.M
		b = m.StepsLeft
		c = aB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	J = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = p | J
	az = *(*int32)(unsafe.Add(a, uint32(j)+1440))
	K = az + J
	*(*int32)(unsafe.Add(a, uint32(j)+1440)) = K
	L = q + 8
	if K != 200 {
		c = L
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1432)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = p
	c = L
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l3 != 0 {
		goto m
	}
	N = 0
n:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(N))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if uint32(i) < 3 {
		W = c
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	O = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	n = (i<<2 + 7) & 524280
	if base.B2i32(O == 0)|base.B2i32(1024 < uint32(n)) != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = P + n
	if uint32(aE) < uint32(Q) {
		goto o
	}
	T = P
	U = Q
p:
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	f = c
	goto c
m:
	N = 8
	goto n
d:
	m.StepsLeft = b - 1
	V = Fn3406(m, aD+996, n, base.B2i32(O != 0))
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(r))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	goto i
o:
	m.StepsLeft = b - 1
	aF = Fn3680(m, g)
	a = m.M
	b = m.StepsLeft
	if aF != 99 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = R + n
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(aG) < uint32(S) {
		goto d
	}
	T = R
	U = S
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	f = c
	goto c
k:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(h) < 3 {
		goto r
	}
	s = aH
s:
	if s != 0 {
		goto t
	}
	o = 4
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(d) < 3 {
		goto v
	}
	u = aI
w:
	if u != 0 {
		goto x
	}
	v = 4
y:
	if uint32(d) < uint32(e) {
		goto z
	}
	w = e
A:
	if w != 0 {
		goto B
	}
	l = E
C:
	ad = 0 - l
	if uint32(e) <= uint32(d) {
		goto D
	}
	if uint32(h) <= uint32(d) {
		goto a
	}
	if l != 0 {
		goto E
	}
	A = 0
F:
	ae = o + d<<2
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	if e != d+1 {
		goto G
	}
H:
	ak = A
	al = base.B2i32(l != 0)
I:
	if uint32(i) <= uint32(d) {
		goto J
	}
	D = 0
K:
	as = l2 & 31
	if as == 0 {
		goto L
	}
	am = 1
	an = base.I32_wrap_i64(as)
	ao = am << (uint(an) % 32)
	ap = (int32(int64(ak)+int64(ao)) - D&int32(base.Ui32(int32(-1))>>(uint(32-an)%32))) & (ao - am)
M:
	if uint32(h) <= uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o+e<<2))) = ap
	m.StepsLeft = b - 1
	aK = Fn5355(m, l0, f)
	a = m.M
	b = m.StepsLeft
	aq = aK
	goto l
r:
	s = f + 8
	goto s
t:
	o = s
	goto u
v:
	u = t + 8
	goto w
x:
	v = u
	goto y
z:
	w = d
	goto A
B:
	x = o
	y = h
	z = v
	X = w
	Y = E
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto a
	}
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	ar = 0 - (aL + base.I64_extend_i32_u(Y))
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(ar)
	Z = 1
	aa = 4
	ab = 0 - base.I32_wrap_i64(int64(uint64(ar)>>32))
	ac = X - Z
	if ac != 0 {
		x = x + aa
		y = y - Z
		z = z + aa
		X = ac
		Y = ab
		goto N
	}
	l = ab
	goto C
D:
	ak = ad
	al = l
	goto I
E:
	A = -1
	goto F
G:
	af = d ^ -1
	if uint32(h) < uint32(d) {
		goto O
	}
	ag = h
P:
	B = ae + 4
	C = af + ag
	ah = af + e
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	ai = 1
	aj = ah - ai
	if aj != 0 {
		B = B + 4
		C = C - ai
		ah = aj
		goto Q
	}
	goto H
O:
	ag = d
	goto P
J:
	if uint32(d) <= uint32(e) {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v+e<<2)))
	D = aJ
	goto K
L:
	ap = 0 - (D + al)
	goto M
}
func Fn5489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, c, k, am, an, A, ao, d, ap, aq, ar, as, B, C, t, at int32
	var au, av, aw, ax, D, ay, az, aA, aB, aC, aD, aE, aF, o, aG, aH int32
	var u, aI, aJ, aK, aL, v, aM, E, aN, g, aO, aP, p, F, G, H int32
	var aQ, q, r, I, w, aR, aS, e, aT, J, aU, aV, aW, K, aX, aY int32
	var aZ, a0, a1, x, L, h, N, l, a2, a3, O, a4, P, Q, a5, y int32
	var a6, f, a7, R, a8, a9, ba, S, bb, bc, bd, be, bf, z, T, i int32
	var U, n, bg, bh, V, bi, W, bj, bk, X, bl, bm, bn, bo, Y, Z int32
	var aa int32
	var ab, s, ac, bp, j, ad, ae, af, ag, ah, ai, aj, ak int64
	_, _ = aR, a5
	al = m.G0
	c = al - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch k & 7 {
	case 0:
		p = k
		goto b
	default:
	case 4:
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	A = 1
	if k&A != 0 {
		goto k
	}
	ab = -523986010112
l:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
	ao = m.G0
	d = ao - 16
	m.G0 = d
	s = *(*int64)(unsafe.Add(a, uint32(c+40)))
	ac = s & -4294967296
	if ac != -489626271744 {
		goto m
	}
	v = base.I32_wrap_i64(s)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aM&8 != 0 {
		g = v
		goto a
	}
	E = v
n:
	m.StepsLeft = b - 1
	aN = Fn6706(m, l0, E)
	a = m.M
	b = m.StepsLeft
	g = aN
a:
	m.G0 = d + 16
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	p = g
b:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	F = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	if p == 0 {
		goto o
	}
	H = c + 40
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	r = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aQ
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if I == q {
		goto c
	}
	w = 0
	aR = 8637760
	aS = m.G0
	e = aS - 32
	m.G0 = e
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aT
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	if J == w {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	a1 = Fn5881(m, l0, 25515568, aY, J, a0, aZ)
	a = m.M
	b = m.StepsLeft
	x = a1
q:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	if x != 0 {
		goto d
	}
	l = 0
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	if l == 0 {
		X = q
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if O == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l+32))) = base.I64_extend_i32_u(O)
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a4
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Q == P {
		goto f
	}
	a5 = 8637760
	y = 0
	a6 = m.G0
	f = a6 - 32
	m.G0 = f
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a7
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	if R == y {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	bf = Fn5881(m, l0, 25515568, bc, R, be, bd)
	a = m.M
	b = m.StepsLeft
	z = bf
t:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	if z != 0 {
		goto g
	}
	n = 0
h:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	if n == 0 {
		W = q
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if V == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(n+32))) = base.I64_extend_i32_u(V)
f:
	m.StepsLeft = b - 1
	bi = Fn6865(m, l0, l1, l2, c+28, c+16, l5&-3)
	a = m.M
	b = m.StepsLeft
	W = bi
u:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	X = W
r:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = X
	Z = bo
	aa = bn
v:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	m.G0 = c + 48
	m.StepsLeft = b
	return Y
j:
	m.StepsLeft = b - 1
	am = Fn6772(m, l0, k&-8, 0)
	a = m.M
	b = m.StepsLeft
	p = am
	goto b
k:
	ab = base.I64_extend_i32_u(int32(uint32(k)>>(uint(A)%32))) | -541165879296
	goto l
m:
	if ac == -498216206336 {
		goto w
	}
	j = s
x:
	B = 0
	if 18446743528248705024 <= uint64(j) {
		goto y
	}
	C = B
z:
	switch C {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 4:
		goto C
	case 6:
		goto D
	case 8:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	g = 0
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	m.StepsLeft = b - 1
	aq = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto I
	}
	bp = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	j = bp
	goto x
F:
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF
	m.StepsLeft = b - 1
	o = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto J
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aG&8 != 0 {
		u = o
		goto i
	}
	m.StepsLeft = b - 1
	aH = Fn6706(m, l0, o)
	a = m.M
	b = m.StepsLeft
	u = aH
i:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	g = u
	goto a
H:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, 0)
	a = m.M
	b = m.StepsLeft
	g = B
	goto a
D:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7])))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+2112))
	g = aE
	goto a
C:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+1300))
	g = aB
	goto a
E:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[7])))
	if base.I32_wrap_i64(j) != 0 {
		goto K
	}
	D = 544
L:
	ay = *(*int32)(unsafe.Add(a, uint32(ax+D)))
	g = ay
	goto a
A:
	m.StepsLeft = b - 1
	av = Fn1794(m, l0, base.F64_reinterpret_i64(j))
	a = m.M
	b = m.StepsLeft
	g = av
	goto a
B:
	m.StepsLeft = b - 1
	au = Fn1780(m, l0, base.I32_wrap_i64(j))
	a = m.M
	b = m.StepsLeft
	g = au
	goto a
G:
	t = base.I32_wrap_i64(j)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if at&8 == 0 {
		E = t
		goto n
	}
	g = t
	goto a
y:
	C = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto z
K:
	D = 1876
	goto L
J:
	u = 0
	goto i
o:
	Y = 0
	Z = G
	aa = F
	goto v
d:
	L = 0
	m.StepsLeft = b - 1
	h = Fn3237(m, l0, w, 1, e+20)
	a = m.M
	b = m.StepsLeft
	if h == L {
		l = L
		goto e
	}
	ad = base.I64_extend_i32_u(int32(1028))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = ad | -541165879296
	if base.B2i32(ad&96 == 0) == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(I)
	m.StepsLeft = b - 1
	Fn1206(m, h, 1, e+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h+32))) = 0
N:
	N = *(*int32)(unsafe.Add(a, uint32(H)))
	if N != 0 {
		goto O
	}
P:
	l = h
	goto e
p:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+56)))
	K = *(*int32)(unsafe.Add(a, uint32(aW+904)))
	if K == 0 {
		m.StepsLeft = b - 1
		aX = Fn6768(m, l0, 0)
		a = m.M
		b = m.StepsLeft
		x = aX
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	goto d
M:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(h+32))) = ae
	af = int64(*(*uint32)(unsafe.Add(a, _consts[12])))
	if af == ae {
		goto Q
	}
	ag = af | -498216206336
R:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ag
	m.StepsLeft = b - 1
	Fn1206(m, h, 1, e+24)
	a = m.M
	b = m.StepsLeft
	goto N
Q:
	ag = -532575944704
	goto R
O:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(N) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, h, 3, e+24)
	a = m.M
	b = m.StepsLeft
	goto P
g:
	T = 0
	m.StepsLeft = b - 1
	i = Fn3237(m, l0, y, 1, f+20)
	a = m.M
	b = m.StepsLeft
	if i == T {
		n = T
		goto h
	}
	ah = base.I64_extend_i32_u(int32(66565))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = ah | -541165879296
	if base.B2i32(ah&96 == 0) == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(Q)
	m.StepsLeft = b - 1
	Fn1206(m, i, 1, f+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i+32))) = 0
T:
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if U != 0 {
		goto U
	}
V:
	n = i
	goto h
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+56)))
	S = *(*int32)(unsafe.Add(a, uint32(ba+904)))
	if S == 0 {
		m.StepsLeft = b - 1
		bb = Fn6768(m, l0, 0)
		a = m.M
		b = m.StepsLeft
		z = bb
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	goto g
S:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(i+32))) = ai
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[12])))
	if aj == ai {
		goto W
	}
	ak = aj | -498216206336
X:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ak
	m.StepsLeft = b - 1
	Fn1206(m, i, 1, f+24)
	a = m.M
	b = m.StepsLeft
	goto T
W:
	ak = -532575944704
	goto X
U:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(U) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, i, 3, f+24)
	a = m.M
	b = m.StepsLeft
	goto V
}
func Fn5628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, b, z, n, A, B, C, D, e, j, E, F, G, f, o, H int32
	var p, I, J, K, L, N, O, d, k, P, q, Q, r, s, R, S int32
	var t, u, T, U, h, g, V, W, X, Y, v, Z, aa, w, ab, x int32
	var ac, ad, l, ae, af int32
	var i, ag int64
	y = m.G0
	b = y - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i&-4294967296 != -498216206336 {
		goto f
	}
	j = base.I32_wrap_i64(i)
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 25488168 {
		goto g
	}
	v = j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+296))
	w = 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	m.StepsLeft = c - 1
	x = Fn5629(m, l0, aa, b+44, b+32)
	a = m.M
	c = m.StepsLeft
	if x != 0 {
		goto i
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	l = x
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	m.G0 = b + 48
	m.StepsLeft = c
	return l
f:
	if 18446743528248705024 <= uint64(i) {
		goto k
	}
	n = 0
l:
	switch n {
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	m.StepsLeft = c - 1
	Fn11038(m, l0, 55, b+16, 1)
	a = m.M
	c = m.StepsLeft
	l = 0
	goto d
o:
	e = 8477382
	goto a
p:
	e = 8534366
	goto a
q:
	A = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = D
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
	n = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b))) = 8511202
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 1)
	a = m.M
	c = m.StepsLeft
	l = 0
	goto d
g:
	f = j
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if H&48 != 0 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if I != 25437567 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+672))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if K == N {
		goto x
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if O != 0 {
		h = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		h = d
		goto b
	}
	k = d & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P != 0 {
		h = d
		goto b
	}
	q = k - -64
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(d)>>6)&16380-256)))))
	r = int32(uint32(d) >> 3)
	if int32(uint32(Q)>>(uint(r)%32))&1 != 0 {
		h = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+32))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if R != 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if S == 1 {
		h = d
		goto b
	}
	t = 1
	u = r&131071 + t
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(u)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(u)%32))&t == T {
		h = d
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
	h = d
b:
	g = h
c:
	if g != 0 {
		goto z
	}
A:
	if g == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 25488168 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = Y
	goto h
v:
	g = f
	goto c
w:
	g = f
	goto c
x:
	g = f
	goto c
y:
	m.StepsLeft = c - 1
	Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	g = d
	goto c
z:
	if f != g {
		f = g
		goto u
	}
	goto A
i:
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ag | -489626271744
	goto j
}
func Fn5645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, j, z, f, d, A, B, C, D, k, E, l, F, G, H int32
	var I, n, o, p, q, g, J, h, K, r, i, L, N, O, s, P int32
	var Q, R, S, t, T, U, u, V, v, W, e int32
	var X, Y, Z, w, x int64
	y = m.G0
	c = y - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j+43))))
	if z&128 != 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(j+32)))
	v = base.I32_wrap_i64(w)
	if v < 0 {
		goto d
	}
	x = w&4294967295 | -541165879296
e:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	m.StepsLeft = b - 1
	W = Fn1798(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	e = W
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	e = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = l0 + 4
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 1 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(G-d) <= 13 {
		goto h
	}
	n = d
i:
	o = n + 14
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	if uint32(o) < uint32(d) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto j
	}
	q = 2
k:
	g = d<<1 + q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 5963886
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 31244173394051171
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 30962749956030509
	*(*int64)(unsafe.Add(a, uint32(g))) = 30681266389057655
l:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(J+40)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z&2147483647 | -541165879296
	h = 0
	m.StepsLeft = b - 1
	K = Fn1798(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	if K == h {
		e = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if L == 1 {
		goto m
	}
	if i == r {
		goto n
	}
	t = i
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = 93
	*(*uint16)(unsafe.Add(a, uint32(T+t<<1))) = uint16(U)
p:
	u = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V + u
	e = u
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(B) < uint32(d+14) {
		goto q
	}
	k = d
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = k + E
	X = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(l)+6)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(l))) = Y
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F + 14
	goto l
q:
	m.StepsLeft = b - 1
	C = Fn1105(m, f, 14)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = D
	goto r
h:
	m.StepsLeft = b - 1
	H = Fn1106(m, f, 14)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = I
	goto i
j:
	q = p
	goto k
m:
	if i == r {
		goto s
	}
	s = i
t:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = 93
	*(*uint8)(unsafe.Add(a, uint32(s+P))) = uint8(Q)
	goto p
s:
	m.StepsLeft = b - 1
	N = Fn1105(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		e = h
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = O
	goto t
n:
	m.StepsLeft = b - 1
	R = Fn1106(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		e = h
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = S
	goto o
d:
	x = base.I64_reinterpret_f64(base.F64_convert_i32_u(v))
	goto e
}
func Fn6255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, K, L, N, O, p, P, q, r, Q, s, h, R, S, i, t int32
	var u, v, T, w, x, y, U, V, j, z, A, B, c, C, D, W int32
	var X, Y, Z, aa, d, E, e, ab, F, G, ac, ad, ae, af, ag, ah int32
	var k, f, H, g int32
	var l, n, I, J int64
	o = 0
	if l2 == o {
		goto h
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if l&-4294967296 != -498216206336 {
		goto e
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if n&-4294967296 != -498216206336 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K-16))))
	if L&8 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N-16))))
	if O&8 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l)+16)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if P != 0 {
		goto i
	}
	q = 24
j:
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n)+16)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q != 0 {
		goto k
	}
	s = 24
l:
	if p+q == r+s {
		goto a
	}
g:
	h = 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	t = 25494368
	if uint32(i) < uint32(t) {
		goto m
	}
	u = t
n:
	if uint32(i) < 25494080 {
		goto o
	}
	v = u
p:
	T = base.I32_div_s(i-v, int32(24))
	if 1 < uint32(T-9) {
		g = h
		goto b
	}
	w = l2 << 3
	if w == 0 {
		g = h
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if I&-4294967296 != -523986010112 {
		goto q
	}
	x = 0
r:
	J = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if J&-4294967296 != -523986010112 {
		goto s
	}
	y = 0
t:
	base.MemoryCopy(m, l3<<3+x, y, w)
	g = h
b:
	m.StepsLeft = b
	return g
h:
	m.StepsLeft = b
	return 1
u:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	z = 25494368
	if uint32(j) < uint32(z) {
		goto v
	}
	A = z
w:
	if uint32(j) < 25494080 {
		goto x
	}
	B = A
y:
	c = base.I32_div_s(j-B, int32(24))
	if uint32(c-9) <= 1 {
		goto z
	}
	if base.B2i32(int32(base.Ui32(int32(28671))>>(uint(c)%32))&1 == 0)|base.B2i32(14 < uint32(c)) != 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y&-1048576)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[80])))
	d = aa * l2
	m.StepsLeft = b - 1
	E = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto A
	}
	H = E
B:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
f:
	if base.I32_wrap_i64(l) == base.I32_wrap_i64(n) {
		goto a
	}
	goto g
e:
	if l0 != l1 {
		goto g
	}
	goto a
i:
	q = 96
	goto j
k:
	s = 96
	goto l
m:
	u = 25494080
	goto n
o:
	v = 25493792
	goto p
q:
	x = base.I32_wrap_i64(I)
	goto r
s:
	y = base.I32_wrap_i64(J)
	goto t
v:
	A = 25494080
	goto w
x:
	B = 25493792
	goto y
z:
	C = l2 << 3
	if C != 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return 1
C:
	D = 40
	W = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	X = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	base.MemoryCopy(m, W+l3<<3, X, C)
	goto D
A:
	e = 0
	ab = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	G = *(*int32)(unsafe.Add(a, uint32(Z)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)+68))
	if F != ac {
		k = e
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+968))
	if ae != 0 {
		k = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, G+832)
	a = m.M
	b = m.StepsLeft
	switch e {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if f == 0 {
		g = o
		goto b
	}
	H = f
	goto B
c:
	f = k
	goto d
E:
	m.StepsLeft = b - 1
	ah = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	k = ah
	goto c
G:
	m.StepsLeft = b - 1
	ag = Fn1064(m, e, d)
	a = m.M
	b = m.StepsLeft
	f = ag
	goto d
F:
	m.StepsLeft = b - 1
	af = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	f = af
	goto d
}
func Fn6386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, h, d, i, j, k, e, f, l, n, o, p, g, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 4286578688 < uint32(a) {
		h = a
		goto b
	}
	if a < 0 {
		goto l
	}
	h = a | -2147483648
b:
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 4286578688 < uint32(c) {
		i = c
		goto c
	}
	if c < 0 {
		i = c ^ -1
		goto c
	}
	i = c | -2147483648
c:
	if uint32(i) <= uint32(h) {
		goto m
	}
	if 4286578688 < uint32(d) {
		o = d
		goto d
	}
	if d < 0 {
		o = d ^ -1
		goto d
	}
	o = d | -2147483648
d:
	if 4286578688 < uint32(a) {
		p = a
		goto e
	}
	if a < 0 {
		p = a ^ -1
		goto e
	}
	p = a | -2147483648
e:
	if uint32(o) < uint32(p) {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 4286578688 < uint32(g) {
		q = g
		goto f
	}
	if g < 0 {
		goto o
	}
	q = g | -2147483648
f:
	if 4286578688 < uint32(c) {
		r = c
		goto g
	}
	if c < 0 {
		r = c ^ -1
		goto g
	}
	r = c | -2147483648
g:
	if uint32(r) <= uint32(q) {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
p:
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
a:
	return
l:
	h = a ^ -1
	goto b
m:
	if 4286578688 < uint32(d) {
		j = d
		goto h
	}
	if d < 0 {
		j = d ^ -1
		goto h
	}
	j = d | -2147483648
h:
	if 4286578688 < uint32(a) {
		k = a
		goto i
	}
	if a < 0 {
		k = a ^ -1
		goto i
	}
	k = a | -2147483648
i:
	if uint32(k) <= uint32(j) {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	*(*int32)(unsafe.Add(b, uint32(l2))) = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 4286578688 < uint32(f) {
		l = f
		goto j
	}
	if f < 0 {
		goto q
	}
	l = f | -2147483648
j:
	if 4286578688 < uint32(e) {
		n = e
		goto k
	}
	if e < 0 {
		n = e ^ -1
		goto k
	}
	n = e | -2147483648
k:
	if uint32(n) <= uint32(l) {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	return
q:
	l = f ^ -1
	goto j
n:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	goto p
o:
	q = g ^ -1
	goto f
}
func Fn6457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, t, R, e, S, u, T, v, j, f, U, w, g, x, y int32
	var z, A, k, B, l, c, C, V, W, n, D, o, E, X, p, Y int32
	var Z, q, F, aa, G, ab, H, I, J, ac, r, K, L, N, ad, ae int32
	var af, ag, ah, ai, h, aj, ak, i, al, O, s int32
	var P int64
	Q = m.G0
	d = Q - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if uint32(t) < uint32(S) {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+92))
	T = *(*int32)(unsafe.Add(a, uint32(e)+80))
	v = T + t*20
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(u) < uint32(j) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)+4))
	U = base.B2i32(f == -1)
	w = u - j
	if base.B2i32(U == 0)&base.B2i32(uint32(w) < uint32(f)) != 0 {
		goto c
	}
	if f == -1 {
		goto g
	}
	g = f
h:
	if g == 0 {
		s = 1
		goto d
	}
	x = 2
	y = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if y != 0 {
		goto i
	}
	z = 4
j:
	A = g
	k = g<<(uint(x)%32) + z - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B&-268435456 != 1879048192 {
		goto a
	}
	l = B & 268435455
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	if l == 0 {
		goto l
	}
	n = l - 1
	D = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(D) <= uint32(n) {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(o)+76))
	X = *(*int32)(unsafe.Add(a, uint32(c)+68))
	P = *(*int64)(unsafe.Add(a, uint32(X+n<<3)))
	p = base.I32_wrap_i64(P)
	if uint32(E) <= uint32(p) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+80))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+p*20)+18)))
	if Z&4 == 0 {
		goto n
	}
	H = o
	I = E
o:
	J = base.I32_wrap_i64(int64(uint64(P) >> 32))
	if uint32(I) <= uint32(J) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(H)+80))
	r = ac + J*20
p:
	K = int32(*(*int16)(unsafe.Add(a, uint32(r)+16)))
	L = 0
	if base.B2i32(K < L)|base.B2i32(K&96 == L) != 0 {
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(r)+18)))
	if N&1 == 0 {
		goto a
	}
	if N&4 != 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto a
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(ah)
r:
	s = 0
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return s
b:
	goto f
c:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = w
	goto h
i:
	z = y + j<<(uint(x)%32)
	goto j
s:
	s = 1
	goto d
a:
	O = A - 1
	if O != 0 {
		A = O
		k = k - 4
		goto k
	}
	goto s
t:
	ak = m.G0
	i = ak - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	m.StepsLeft = b - 1
	al = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = al
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ai = m.G0
	h = ai - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	m.StepsLeft = b - 1
	aj = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aj
	base.Wasm_trap_unreachable()
	for {
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(C)+76))
	if V == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(C)+80))
	r = W
	goto p
n:
	q = p - 1
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(F) <= uint32(q) {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+q<<2)))))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+76))
	H = G
	I = ab
	goto o
q:
	m.StepsLeft = b - 1
	ad = Fn6457(m, l0, l1, d+8)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto r
	}
	goto a
	goto a
}
func Fn6491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, f, V, W, v, X, w, Y, x, c, i, e, y, Z, aa, ab int32
	var n, z, A, ac, ad, ae, af, ag, j, B, d, C, h, D, ah, ai int32
	var E, o, p, q, F, aj, ak, al, am, an, G, ao, H, r, ap, aq int32
	var ar, s, t, I, J, K, g, k, as, at, L, au, N, O, av, aw int32
	var P, ax, Q, l, ay, az, R, aA, S, aB, aC, aD int32
	var T, u int64
	U = m.G0
	f = U - 32
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + 20
	X = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = int32(uint32(X)>>6) & 31
	if uint32(w) <= 16 {
		goto f
	}
	x = 25
g:
	m.StepsLeft = b - 1
	c = Fn1633(m, l0, x&255, l3, f+20, l4)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto h
	}
i:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	m.G0 = f + 32
	m.StepsLeft = b
	return c
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[13]))))
	x = Y
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = -523986010112
	j = 1
	B = 24
	u = *(*int64)(unsafe.Add(a, uint32(f+B)))
	*(*int64)(unsafe.Add(a, uint32(c+B))) = u
	if uint64(u) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&-1048576)))
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if C != c {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(j) < uint32(h) {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+196))
	E = ai + h
	if uint32(E) < uint32(j) {
		goto c
	}
	o = 2
	p = E
m:
	if uint32(j) < uint32(h) {
		goto n
	}
	q = h
o:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = q
	if uint32(o) < uint32(p) {
		goto p
	}
	F = o
q:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = F - q
r:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = ao&15 - 1
	r = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ap&8 != 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r+H<<2)+44))
	s = ar
t:
	if uint32(s) < 1024 {
		goto d
	}
	t = c + 16
	I = 4
	J = int32(uint32(s) >> 8)
	if J != I {
		goto u
	}
	l = I
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	R = int32(uint32(az)>>6) & 31
	if uint32(R) <= uint32(l) {
		goto w
	}
	S = t + l<<3
x:
	*(*int64)(unsafe.Add(a, uint32(S))) = -506806140928
d:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11190(m, c, aB, 4294967298, 3, 2, -502511173632, 32)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	if i != 0 {
		goto y
	}
	T = -532575944704
z:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = T
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if y != c {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+192))
	switch Z {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
A:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if ac != 1 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ad != 0 {
		goto b
	}
	if y != 0 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = c
	af = *(*int32)(unsafe.Add(a, uint32(e)+172))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(af) < uint32(ag) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
b:
	goto k
y:
	T = base.I64_extend_i32_u(i) | -498216206336
	goto z
F:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	z = 1
	if uint32(n) <= uint32(z) {
		goto G
	}
	A = n
H:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = A
	goto b
B:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+196))
	n = ab
	goto e
C:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+196))
	n = aa + 1
	goto e
G:
	A = z
	goto H
D:
	m.StepsLeft = b - 1
	ae = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto F
	}
	goto E
I:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto r
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ak != 0 {
		goto a
	}
	if C != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = c
	am = *(*int32)(unsafe.Add(a, uint32(d)+172))
	an = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(am) < uint32(an) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	D = 2
	if uint32(D) < uint32(h) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+196))
	o = D
	p = ah + h
	goto m
n:
	q = j
	goto o
p:
	F = p
	goto q
J:
	m.StepsLeft = b - 1
	al = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto I
	}
	goto K
s:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(r+H<<1)+36)))
	s = aq
	goto t
u:
	K = J - 3
	g = 4
	k = 40
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	L = int32(uint32(at)>>6) & 31
	if uint32(g) < uint32(L) {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = au - L<<3 + k - 8
N:
	*(*int64)(unsafe.Add(a, uint32(N))) = -506806140928
	O = g + 1
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	P = int32(uint32(aw)>>6) & 31
	if uint32(P) <= uint32(O) {
		goto O
	}
	Q = t + (g|1)<<3
P:
	*(*int64)(unsafe.Add(a, uint32(Q))) = -506806140928
	if O-3 != K&-2 {
		g = g + 2
		k = k + 16
		goto L
	}
	if K&1 == 0 {
		goto d
	}
	l = g + 2
	goto v
M:
	N = t + g<<3
	goto N
O:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = ax - P<<3 + k
	goto P
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = aA + (l-R)<<3
	goto x
}
func Fn6495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, f, W, X, v, Y, w, Z, x, y, c, i, e, z, aa, ab int32
	var ac, n, A, B, ad, ae, af, ag, ah, j, C, d, D, h, E, ai int32
	var aj, F, o, p, q, G, ak, al, am, an, ao, H, ap, I, r, aq int32
	var ar, as, s, t, J, K, L, g, k, at, au, N, av, O, P, aw int32
	var ax, Q, ay, R, l, az, aA, S, aB, T, aC, aD, aE int32
	var U, u int64
	V = m.G0
	f = V - 32
	m.G0 = f
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + 20
	Y = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = int32(uint32(Y)>>6) & 31
	if uint32(w) <= 16 {
		goto f
	}
	x = 25
g:
	y = 0
	m.StepsLeft = b - 1
	c = Fn1633(m, l0, x&255, y, f+20, y)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto h
	}
i:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	m.G0 = f + 32
	m.StepsLeft = b
	return c
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[13]))))
	x = Z
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = -523986010112
	j = 1
	C = 24
	u = *(*int64)(unsafe.Add(a, uint32(f+C)))
	*(*int64)(unsafe.Add(a, uint32(c+C))) = u
	if uint64(u) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&-1048576)))
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if D != c {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(j) < uint32(h) {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+196))
	F = aj + h
	if uint32(F) < uint32(j) {
		goto c
	}
	o = 2
	p = F
m:
	if uint32(j) < uint32(h) {
		goto n
	}
	q = h
o:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = q
	if uint32(o) < uint32(p) {
		goto p
	}
	G = o
q:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = G - q
r:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = ap&15 - 1
	r = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aq&8 != 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(r+I<<2)+44))
	s = as
t:
	if uint32(s) < 1024 {
		goto d
	}
	t = c + 16
	J = 4
	K = int32(uint32(s) >> 8)
	if K != J {
		goto u
	}
	l = J
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	S = int32(uint32(aA)>>6) & 31
	if uint32(S) <= uint32(l) {
		goto w
	}
	T = t + l<<3
x:
	*(*int64)(unsafe.Add(a, uint32(T))) = -506806140928
d:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11190(m, c, aC, 4294967298, 3, 2, -502511173632, 32)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	if i != 0 {
		goto y
	}
	U = -532575944704
z:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = U
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if z != c {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+192))
	switch aa {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
A:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if ad != 1 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ae != 0 {
		goto b
	}
	if z != 0 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(e)+172))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(ag) < uint32(ah) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
b:
	goto k
y:
	U = base.I64_extend_i32_u(i) | -498216206336
	goto z
F:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	A = 1
	if uint32(n) <= uint32(A) {
		goto G
	}
	B = n
H:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = B
	goto b
B:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+196))
	n = ac
	goto e
C:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+196))
	n = ab + 1
	goto e
G:
	B = A
	goto H
D:
	m.StepsLeft = b - 1
	af = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto F
	}
	goto E
I:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto r
c:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if ak != 1 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if al != 0 {
		goto a
	}
	if D != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = c
	an = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(an) < uint32(ao) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	E = 2
	if uint32(E) < uint32(h) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+196))
	o = E
	p = ai + h
	goto m
n:
	q = j
	goto o
p:
	G = p
	goto q
J:
	m.StepsLeft = b - 1
	am = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto I
	}
	goto K
s:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(r+I<<1)+36)))
	s = ar
	goto t
u:
	L = K - 3
	g = 4
	k = 40
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	N = int32(uint32(au)>>6) & 31
	if uint32(g) < uint32(N) {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = av - N<<3 + k - 8
N:
	*(*int64)(unsafe.Add(a, uint32(O))) = -506806140928
	P = g + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Q = int32(uint32(ax)>>6) & 31
	if uint32(Q) <= uint32(P) {
		goto O
	}
	R = t + (g|1)<<3
P:
	*(*int64)(unsafe.Add(a, uint32(R))) = -506806140928
	if P-3 != L&-2 {
		g = g + 2
		k = k + 16
		goto L
	}
	if L&1 == 0 {
		goto d
	}
	l = g + 2
	goto v
M:
	O = t + g<<3
	goto N
O:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = ay - Q<<3 + k
	goto P
w:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = aB + (l-S)<<3
	goto x
}
func Fn6526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, al, c, B, g, am, C, an, ao, ap, D, aq, ar, E, as, d int32
	var at, F, au, av, aw, G, ax, ay, az, aA, q, H, h, I, o, aB int32
	var aC, aD, aE, J, aF, aG, K, L, aH, aI, N, aJ, aK, O, P, r int32
	var s, aL, aM, Q, aN, e, aO, R, aP, aQ, aR, S, aS, aT, aU, aV int32
	var t, T, i, U, u, aW, aX, aY, aZ, a0, j, l, V, n, p, a1 int32
	var v, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, f, W, k, X, bc int32
	var bd, Y, w, x, y, Z, be, bf, bg, bh, bi, bj, aa, ab, bk, bl int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, z int64
	_ = ar
	A = 0
	al = m.G0
	c = al - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	B = 12
	g = l0 + B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	C = l1 - B
	if C == A {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(J)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	K = *(*int32)(unsafe.Add(a, uint32(aG)+96))
	if K != 0 {
		goto m
	}
	L = J + 72
	m.StepsLeft = b - 1
	aH = Fn6632(m, l0, L, 12, 1)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+56)))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 16
	if O == 0 {
		aa = N
		goto d
	}
	P = c + 24
o:
	switch l1 - 14 {
	case 0:
		r = 3642
		s = 2
		goto e
	default:
	case 4:
		goto p
	}
	r = 3641
	s = 1
e:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[7])))
	Q = 0
	aN = m.G0
	e = aN - 32
	m.G0 = e
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aO
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	if R == Q {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	aV = Fn5881(m, l0, 25515592, aT, R, aU, 0)
	a = m.M
	b = m.StepsLeft
	t = aV
r:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	if t != 0 {
		goto f
	}
	u = 0
g:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = a0
s:
	if j == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(C) | -541165879296
	l = 4
	V = j + 48
	ak = *(*int64)(unsafe.Add(a, uint32(V)))
	if uint64(ak) < 18446743571198377984 {
		goto b
	}
	n = base.I32_wrap_i64(ak)
	p = n & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a1 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+32))
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if a2 == 0 {
		goto b
	}
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(a3)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if a4 == 1 {
		goto t
	}
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, a9, n, bb)
	a = m.M
	b = m.StepsLeft
b:
	z = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(V))) = z
	if uint64(z) < 18446743571198377984 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&-1048576)))
	if f == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if W != j {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(l) < uint32(k) {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+196))
	Y = bd + k
	if uint32(Y) < uint32(l) {
		goto c
	}
	w = 5
	x = Y
w:
	if uint32(l) < uint32(k) {
		goto x
	}
	y = k
y:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = y
	if uint32(w) < uint32(x) {
		goto z
	}
	Z = w
A:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = Z - y
B:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = bj
C:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
h:
	ab = 0
	goto C
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	goto h
l:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+l1<<2)+2144))
	D = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + D
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	ar = 8637760
	E = 0
	as = m.G0
	d = as - 32
	m.G0 = d
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = at
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	if F == E {
		goto D
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	az = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	aA = Fn5881(m, l0, 25515592, ay, F, az, 0)
	a = m.M
	b = m.StepsLeft
	q = aA
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	if q != 0 {
		goto i
	}
	o = 0
j:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	m.G0 = d + 32
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	j = o
	goto s
i:
	H = 0
	m.StepsLeft = b - 1
	h = Fn3237(m, l0, 1, 1, d+20)
	a = m.M
	b = m.StepsLeft
	if h == H {
		o = H
		goto j
	}
	ac = base.I64_extend_i32_u(int32(65800))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = ac | -541165879296
	if base.B2i32(ac&96 == 0) == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(3641))
	m.StepsLeft = b - 1
	Fn1206(m, h, 1, d+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h+32))) = 0
G:
	I = *(*int32)(unsafe.Add(a, uint32(c+D)))
	if I != 0 {
		goto H
	}
I:
	o = h
	goto j
D:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	av = *(*int32)(unsafe.Add(a, uint32(au)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(av+56)))
	G = *(*int32)(unsafe.Add(a, uint32(aw+908)))
	if G == 0 {
		m.StepsLeft = b - 1
		ax = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		q = ax
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	goto i
F:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(h+32))) = ad
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[12])))
	if ae == ad {
		goto J
	}
	af = ae | -498216206336
K:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = af
	m.StepsLeft = b - 1
	Fn1206(m, h, 1, d+24)
	a = m.M
	b = m.StepsLeft
	goto G
J:
	af = -532575944704
	goto K
H:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(I) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, h, 3, d+24)
	a = m.M
	b = m.StepsLeft
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 4
	P = c + 24
	goto o
n:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = aI
	goto d
p:
	r = 3643
	s = 3
	goto e
f:
	T = 0
	m.StepsLeft = b - 1
	i = Fn3237(m, l0, 1, 1, e+20)
	a = m.M
	b = m.StepsLeft
	if i == T {
		u = T
		goto g
	}
	ag = base.I64_extend_i32_u(264 | s<<16)
	*(*int64)(unsafe.Add(a, uint32(i+16))) = ag | -541165879296
	if base.B2i32(ag&96 == 0) == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(r)
	m.StepsLeft = b - 1
	Fn1206(m, i, 1, e+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i+32))) = 0
M:
	U = *(*int32)(unsafe.Add(a, uint32(aM+l1<<2+2144)))
	if U != 0 {
		goto N
	}
O:
	u = i
	goto g
q:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+56)))
	S = *(*int32)(unsafe.Add(a, uint32(aR+908)))
	if S == 0 {
		m.StepsLeft = b - 1
		aS = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		t = aS
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	goto f
L:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(i+32))) = ah
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[12])))
	if ai == ah {
		goto P
	}
	aj = ai | -498216206336
Q:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aj
	m.StepsLeft = b - 1
	Fn1206(m, i, 1, e+24)
	a = m.M
	b = m.StepsLeft
	goto M
P:
	aj = -532575944704
	goto Q
N:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(U) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, i, 3, e+24)
	a = m.M
	b = m.StepsLeft
	goto O
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+68))
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+172)))
	if a6 != a8 {
		goto b
	}
	goto u
R:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto B
c:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if be != 1 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if bf != 0 {
		goto a
	}
	if W != 0 {
		goto S
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = j
	bh = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bh) < uint32(bi) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	X = 5
	if uint32(X) < uint32(k) {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+196))
	w = X
	x = bc + k
	goto w
x:
	y = l
	goto y
z:
	Z = x
	goto A
S:
	m.StepsLeft = b - 1
	bg = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto R
	}
	goto k
	goto k
}
func Fn6868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, G, l, n, H, I, J, K, o, p, L, N, O, P, Q int32
	var R, f, q, S, g, T, r, U, V, W, s, X, Y, t, Z, h int32
	var aa, ab, i, ac, ad, ae, af, j, ag, ah, u, v, ai, aj, ak, w int32
	var x, y, al, am, an, ao, ap, e int32
	var aq, z, ar, A, B, C, as, k, D, E, F, at int64
	d = m.G0
	b = d + -64
	m.G0 = b
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	l = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq | -498216206336
	n = d + -56
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	o = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if o != 0 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	L = Fn6978(m, l0, l1, n, l2, l3)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if L != 0 {
		goto f
	}
	e = 0
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return e
f:
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	if z&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(z)
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.B2i32(g == 25515568)|base.B2i32(g == 25515592) != 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if T&48 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if s == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if X != 0 {
		goto d
	}
c:
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ar | -498216206336
	e = 1
	goto b
j:
	m.StepsLeft = c - 1
	P = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, n, l2, l3)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if P != 0 {
		goto f
	}
	e = 0
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != 0 {
		goto j
	}
	goto h
d:
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	if A == 0 {
		goto k
	}
	B = A | -498216206336
l:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = d + -16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + -44
	C = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 56
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(aa-16))) = as
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(d+-8)))
	*(*int64)(unsafe.Add(a, uint32(ab-8))) = k
	if k&-4294967296 != -498216206336 {
		goto e
	}
	i = base.I32_wrap_i64(k)
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+6)))
	if af&2 == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	if D&-4294967296 != -498216206336 {
		goto a
	}
	j = base.I32_wrap_i64(D)
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	if base.B2i32(u != 25515568)&base.B2i32(u != 25515592) != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if E&96 != 0 {
		goto a
	}
	v = base.I32_wrap_i64(E)
	if v&128|base.B2i32(v&7 == 6) != 0 {
		goto a
	}
	F = int64(*(*uint32)(unsafe.Add(a, uint32(j+32))))
	if F == 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(F))+8)))
	if ai&14 == 0 {
		goto e
	}
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(i+56)))
	w = *(*int32)(unsafe.Add(a, uint32(ak)+840))
	if w != 0 {
		goto m
	}
	x = i
n:
	*(*int64)(unsafe.Add(a, uint32(aj-8))) = base.I64_extend_i32_u(x) | -498216206336
e:
	m.StepsLeft = c - 1
	y = Fn5155(m, l0, b, 0, h)
	a = m.M
	c = m.StepsLeft
	if y != 0 {
		goto o
	}
p:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	e = y
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+132))
	m.StepsLeft = c - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, r, f)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		goto c
	}
	goto d
k:
	B = -532575944704
	goto l
m:
	x = w
	goto n
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	at = *(*int64)(unsafe.Add(a, uint32(al-16)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = at
	goto p
}
func Fn6875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var D, W, E, c, F, X, G, H, I, J, K, L, N, O, r, P int32
	var d, Q, s, e, j, t, R, u, S, T, f, v, k, g, Y, l int32
	var n, Z, aa, w, ab, ac, U, o, x, y, z, h, A, i, ad, p int32
	var q, ae, af, V, ag, B, C int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if D == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c = E
	F = E + 33
e:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	G = X + c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	I = 2
	J = int32(uint32(H)>>(uint(I)%32)) & 3
	if J != 0 {
		goto f
	}
	K = c
g:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = H & 3
	if N != 0 {
		goto h
	}
	O = c
i:
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	if L == r {
		goto j
	}
	P = 4
	d = (L - r) >> (uint(P) % 32)
	Q = c + r
	if Q != 0 {
		goto k
	}
	s = P
l:
	if s != 0 {
		goto m
	}
	e = 4
n:
	j = l1 - F
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t != 0 {
		goto o
	}
	h = 0
	A = d
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(uint32(A-h)>>1) + h
	if uint32(d) <= uint32(i) {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+i<<4)+4))
	if uint32(j) < uint32(ad) {
		goto q
	}
	p = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) < uint32(h) {
		goto b
	}
	if uint32(d) <= uint32(p) {
		goto a
	}
	q = e + p<<4
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(ae+af) <= uint32(j) {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if ag != -1 {
		goto a
	}
b:
	B = i + 1
	C = A
t:
	if uint32(B) < uint32(C) {
		h = B
		A = C
		goto p
	}
	m.StepsLeft = b
	return 0
d:
	W = *(*int32)(unsafe.Add(a, 8))
	c = W
	F = 0
	goto e
f:
	K = G - J<<(uint(I)%32)
	goto g
h:
	O = G - N<<2
	goto i
j:
	m.StepsLeft = b
	return 0
k:
	s = Q
	goto l
m:
	e = s
	goto n
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
o:
	R = t + 8
	if R != 0 {
		goto u
	}
	u = 4
v:
	if u != 0 {
		goto w
	}
	S = 4
x:
	T = 0
	f = T
	v = d
	k = T
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(uint32(v-f)>>1) + f
	if uint32(d) <= uint32(g) {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+g<<4)+4))
	if uint32(j) < uint32(Y) {
		goto z
	}
	l = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) < uint32(f) {
		o = k
		goto c
	}
	if uint32(d) <= uint32(l) {
		goto a
	}
	n = e + l<<4
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(j) < uint32(Z+aa) {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U != -1 {
		l = U
		goto A
	}
	o = k
c:
	x = g + 1
	y = v
	z = o
C:
	if uint32(x) < uint32(y) {
		f = x
		v = y
		k = z
		goto y
	}
	m.StepsLeft = b
	return z
u:
	u = R
	goto v
w:
	S = u
	goto x
z:
	x = f
	y = g
	z = k
	goto C
B:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w == -1 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ab) <= uint32(w) {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(S+w<<2)))
	o = ac & -8
	goto c
D:
	o = 0
	goto c
q:
	B = h
	C = i
	goto t
s:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if V != -1 {
		p = V
		goto r
	}
	goto b
	goto b
}
func Fn6893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, d, F, s, G, H, t, i, u, g, j, I, k, J, K, L int32
	var N, O, P, Q, R, S, T, b, v, h, U, V, w, l, x, n int32
	var y, z, W, X, Y, Z, aa, ab, A, ac, ad, e, B, ae, af, ag int32
	var ah, ai, o, C, aj, ak, al, p, am, an, ao, ap, aq, f, q, ar int32
	var D, r int64
	_, _ = ad, am
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s != 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = c - 1
	t = Fn1079(m, H, l0, d+8)
	a = m.M
	c = m.StepsLeft
	if t == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = i + 32
	D = *(*int64)(unsafe.Add(a, uint32(u)))
	if uint64(D) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(D)
	j = g & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if J == 0 {
		goto b
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(K)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if L == 1 {
		goto g
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[5])))
	m.StepsLeft = c - 1
	Fn3508(m, R, g, T)
	a = m.M
	c = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = r
	if uint64(r) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if v != i {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if 3 <= uint32(h) {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+196))
	w = V + h
	if uint32(w) < 2 {
		goto c
	}
	l = w
j:
	x = 2
	if uint32(x) <= uint32(h) {
		goto k
	}
	n = h
l:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	y = 3
	if uint32(l) <= uint32(y) {
		goto m
	}
	z = l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = z - n
a:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	m.G0 = d + 16
	m.StepsLeft = c
	return t
e:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(s) | -489626271744
	goto f
o:
	aq = m.G0
	f = aq - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8579281
	q = f + 32
	m.StepsLeft = c - 1
	Fn3720(m, q, 8452071, f+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = c - 1
	Fn973(m, ar, 8631474, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = q
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+68))
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if O != Q {
		goto b
	}
	goto h
c:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if W != 1 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if X != 0 {
		goto a
	}
	if v != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(Z) < uint32(aa) {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if ab == 0 {
		goto r
	}
s:
	e = *(*int32)(unsafe.Add(a, uint32(b)+256))
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+968))
	if af == 3 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if ag != 99 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = ai - 1
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(C) <= uint32(o) {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+o<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(e))) = ak - -1048576
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	p = *(*int32)(unsafe.Add(a, uint32(al)+68))
	am = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(p)+1260)), base.Ui32(int32(1))))
	an = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+1276)), uint32(an))
	m.StepsLeft = c - 1
	Fn7353(m, p)
	a = m.M
	c = m.StepsLeft
d:
	goto a
i:
	if h != 3 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+196))
	l = U + 3
	goto j
k:
	n = x
	goto l
m:
	z = y
	goto n
p:
	m.StepsLeft = c - 1
	Y = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if Y == 0 {
		goto o
	}
	goto q
r:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(A)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ad = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ac)+2284)), base.Ui32(A)))
	goto s
t:
	m.StepsLeft = c - 1
	Fn10874(m, o, C)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, x, i, y, e, j, f, z, A, B, k, l, C, D, E int32
	var n, o, h, p, F, G, H, q, I, J, K, L, r, s, N, O int32
	var t, u, P, Q, R, S, v int32
	var w, g, T int64
	d = m.G0
	b = d + -64
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	if w&-4294967296 != -498216206336 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 12
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	i = base.I32_wrap_i64(w)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | 4
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 25377396
	e = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	j = d + -48
	f = d + -4
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	k = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if k != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	C = Fn7007(m, l0, f, l1, j)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto a
	}
	h = 0
b:
	u = h
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	v = u
i:
	m.G0 = b - -64
	m.StepsLeft = c
	return v
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 60
	v = 1
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25377396
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b | 4
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	q = d + -48
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	r = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	N = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, l1, q, l4)
	a = m.M
	c = m.StepsLeft
	t = N
j:
	u = t
	goto h
a:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if E == 0 {
		goto k
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if n&384 != 0 {
		goto l
	}
	if n&32 != 0 {
		goto m
	}
	o = 9
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	h = 1
	goto b
o:
	m.StepsLeft = c - 1
	D = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, l1, j)
	a = m.M
	c = m.StepsLeft
	if D != 0 {
		goto a
	}
	h = 0
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l != 0 {
		goto o
	}
	goto g
k:
	p = 127
	goto c
l:
	o = 43
	goto n
m:
	p = 64
	goto c
d:
	m.StepsLeft = c - 1
	O = Fn7000(m, l0, f, l1, q, l4)
	a = m.M
	c = m.StepsLeft
	t = O
	goto j
}
func Fn7337(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cp, h, cq, c, N, aD, q, cr, cs, d, ct, r, aE, O, aF, C int32
	var aG, aH, aI, aJ, P, aK, aL, aM, cu, aN, aO, aP, aQ, aR, Q, R int32
	var S, aS, cv, aT, aU, aV, T, U, aW, cw, cx, aX, aY, cy, cz, D int32
	var cA, k, l, aZ, cB, a0, E, a1, cC, V, a2, cD, a3, a4, a5, cE int32
	var W, a6, cF, a7, a8, cG, cH, cI, cJ, cK, cL, i, X, a9, s, cM int32
	var cN, Y, Z, cO, cP, aa, t, cQ, cR, n, cS, j, ab, ba, u, cT int32
	var cU, ac, ad, cV, cW, ae, v, cX, cY, bb, w, cZ, c0, e, c1, x int32
	var bc, af, bd, F, be, bf, bg, bh, ag, bi, bj, bk, c2, bl, bm, bn int32
	var bo, bp, ah, ai, aj, bq, c3, br, bs, bt, ak, al, bu, c4, c5, bv int32
	var bw, c6, c7, G, c8, am, bx, y, c9, da, f, db, z, by, an, bz int32
	var H, bA, bB, bC, bD, ao, bE, bF, bG, dc, bH, bI, bJ, bK, bL, ap int32
	var aq, ar, bM, dd, bN, bO, bP, as, at, bQ, de, df, bR, bS, dg, dh int32
	var I, di, o, p, bT, dj, bU, J, bV, dk, au, bW, dl, bX, bY, bZ int32
	var dm, av, b0, dn, b1, b2, do, dp, dq, dr, ds, b3, A, dt, du, g int32
	var dv, B, b4, aw, b5, K, b6, b7, b8, b9, ax, ca, cb, cc, dw, cd int32
	var ce, cf, cg, ch, ay, az, aA, ci, dx, cj, ck, cl, aB, aC, cm, dy int32
	var dz, cn, co, dA, dB, L, dC int32
	_, _, _, _ = cA, c8, di, dC
	cp = m.G0
	h = cp - 16
	m.G0 = h
	if l0 == l1 {
		goto a
	}
	if l2 != 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if am != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
k:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b3 == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b3&-1048576)))
	if A == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(A)+273)))
	if dt != 1 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(A)+156))
	if l0 == du {
		goto s
	}
	g = A + 128
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dv == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = -2
	aw = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b5 = aw * -480352335
	if uint32(b5) <= 1 {
		goto t
	}
	K = b5 & b4
u:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	b7 = int32(uint32(K) >> (uint(b6) % 32))
	b8 = b7 << 2
	b9 = B + b8
	ax = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ax == 0 {
		goto a
	}
	ca = 32 - b6
	if B != 0 {
		goto v
	}
	cb = 0
w:
	cc = B + cb<<2
	if K == ax&-2 {
		goto x
	}
y:
	cd = -1
	ce = int32(int64(cd<<(uint(ca)%32)) ^ int64(cd))
	cf = ce & (b7 + 1)
	cg = B + cf<<2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ch == 0 {
		goto a
	}
	ay = 2
	az = ch
	aA = cf
	ci = cg
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == az&-2 {
		goto A
	}
B:
	cj = (ay + aA) & ce
	ck = B + cj<<2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cl != 0 {
		ay = ay + 1
		az = cl
		aA = cj
		ci = ck
		goto z
	}
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return
q:
	cq = m.G0
	c = cq - 16
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if N != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
l:
	cL = m.G0
	i = cL - 16
	m.G0 = i
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if X != 0 {
		goto D
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aa = cP
E:
	if aa == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if cQ != 1 {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if l0 == cR {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1413(m, t+128, i+12)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = i + 16
	n = c + 8
	cS = m.G0
	j = cS - 16
	m.G0 = j
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if ab != 0 {
		goto G
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ae = cW
H:
	if ae == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(ae&-1048576)))
	if v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l1
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if cX != 1 {
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v)+156))
	if l1 == cY {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1413(m, v+128, j+12)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = j + 16
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bb == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(bb&-1048576)))
	if w == 0 {
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if cZ != 1 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+156))
	if n == c0 {
		goto J
	}
	e = w + 128
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c1 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = -2
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bd = af * -480352335
	if uint32(bd) <= 1 {
		goto K
	}
	F = bd & bc
L:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bf = int32(uint32(F) >> (uint(be) % 32))
	bg = bf << 2
	bh = x + bg
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	if ag == 0 {
		goto b
	}
	bi = 32 - be
	if x != 0 {
		goto M
	}
	bj = 0
N:
	bk = x + bj<<2
	if F == ag&-2 {
		goto O
	}
P:
	bl = -1
	bm = int32(int64(bl<<(uint(bi)%32)) ^ int64(bl))
	bn = bm & (bf + 1)
	bo = x + bn<<2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp == 0 {
		goto b
	}
	ah = 2
	ai = bp
	aj = bn
	bq = bo
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ai&-2 {
		goto R
	}
S:
	br = (ah + aj) & bm
	bs = x + br<<2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt != 0 {
		ah = ah + 1
		ai = bt
		aj = br
		bq = bs
		goto Q
	}
b:
	m.G0 = c + 16
	goto a
C:
	aD = N & -1048576
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if cr != 1 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if l0 == cs {
		goto T
	}
	d = q + 128
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ct == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = -2
	O = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = O * -480352335
	if uint32(aF) <= 1 {
		goto U
	}
	C = aF & aE
V:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aH = int32(uint32(C) >> (uint(aG) % 32))
	aI = aH << 2
	aJ = r + aI
	P = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if P == 0 {
		goto c
	}
	aK = 32 - aG
	if r != 0 {
		goto W
	}
	aL = 0
X:
	aM = r + aL<<2
	if C == P&-2 {
		goto Y
	}
Z:
	aN = -1
	aO = int32(int64(aN<<(uint(aK)%32)) ^ int64(aN))
	aP = aO & (aH + 1)
	aQ = r + aP<<2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == 0 {
		goto c
	}
	Q = 2
	R = aR
	S = aP
	aS = aQ
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == R&-2 {
		goto ab
	}
ac:
	aT = (Q + S) & aO
	aU = r + aT<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV != 0 {
		Q = Q + 1
		R = aV
		S = aT
		aS = aU
		goto aa
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 8
	l = k + 128
	aZ = c + 12
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if cB != 1 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+256))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a1 != 0 {
		goto ad
	}
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if a5 != 0 {
		goto af
	}
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if cG != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(cJ) < uint32(cK) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 20)
	a = m.M
	b = m.StepsLeft
g:
	goto l
T:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = 0
	goto c
U:
	C = aE
	goto V
W:
	aL = int32(1) << (uint(aK) % 32)
	goto X
m:
	if uint32(T) < 2 {
		goto c
	}
	if T&1 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = 1
	aY = cx - aX
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aY
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cz != 0 {
		goto al
	}
	D = 0
am:
	if base.B2i32(uint32(D) < 5)|base.B2i32(uint32(int32(uint32(D)>>2)) < uint32(aY)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cA = Fn1135(m, d, int32(uint32(D)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(aI+aM)))
	if cu == O {
		T = P
		U = aJ
		goto m
	}
	goto Z
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(aM+S<<2)))
	if cv == O {
		T = R
		U = aS
		goto m
	}
	goto ac
aj:
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aW
	cw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cw + aW
	goto ak
al:
	D = aX << (uint(32-cy) % 32)
	goto am
an:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	V = cC
	a2 = a1 << 2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(a0-cD) <= 1048575 {
		goto g
	}
	a3 = 4
	a4 = a2 - a3
	if a4 != 0 {
		V = V + a3
		a2 = a4
		goto ao
	}
	goto ae
af:
	cE = *(*int32)(unsafe.Add(a, uint32(E)+80))
	W = cE
	a6 = a5 << 2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(a0-cF) <= 1048575 {
		goto g
	}
	a7 = 4
	a8 = a6 - a7
	if a8 != 0 {
		W = W + a7
		a6 = a8
		goto ap
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	cH = Fn1535(m, l, k+156)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto an
	}
	goto ai
D:
	a9 = X & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(a9)))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if cM != 1 {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(s)+156))
	if l1 == cN {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1413(m, s+128, i+4)
	a = m.M
	b = m.StepsLeft
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if Z == 0 {
		aa = Y
		goto E
	}
	if Y != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l0
	m.StepsLeft = b - 1
	Fn1422(m, Z, Z+128, i+8, 20)
	a = m.M
	b = m.StepsLeft
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(s)+156)) = 0
	goto i
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(Y&-1048576)))
	if cO != 0 {
		goto e
	}
	goto as
F:
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = 0
	goto e
G:
	ba = ab & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(ba)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if cT != 1 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(u)+156))
	if n == cU {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1413(m, u+128, j+4)
	a = m.M
	b = m.StepsLeft
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ad == 0 {
		ae = ac
		goto H
	}
	if ac != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1
	m.StepsLeft = b - 1
	Fn1422(m, ad, ad+128, j+8, 20)
	a = m.M
	b = m.StepsLeft
	goto f
at:
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = 0
	goto j
au:
	cV = *(*int32)(unsafe.Add(a, uint32(ac&-1048576)))
	if cV != 0 {
		goto f
	}
	goto av
I:
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = 0
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = 0
	goto b
K:
	F = bc
	goto L
M:
	bj = int32(1) << (uint(bi) % 32)
	goto N
n:
	if uint32(ak) < 2 {
		goto b
	}
	if ak&1 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
ax:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = 1
	bw = c5 - bv
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bw
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c7 != 0 {
		goto ay
	}
	G = 0
az:
	if base.B2i32(uint32(G) < 5)|base.B2i32(uint32(int32(uint32(G)>>2)) < uint32(bw)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c8 = Fn1135(m, e, int32(uint32(G)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
O:
	c2 = *(*int32)(unsafe.Add(a, uint32(bg+bk)))
	if c2 == af {
		ak = ag
		al = bh
		goto n
	}
	goto P
R:
	c3 = *(*int32)(unsafe.Add(a, uint32(bk+aj<<2)))
	if c3 == af {
		ak = ai
		al = bq
		goto n
	}
	goto S
aw:
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bu
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c4 + bu
	goto ax
ay:
	G = bv << (uint(32-c6) % 32)
	goto az
r:
	bx = am & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(bx)))
	if y == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if c9 != 1 {
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(y)+156))
	if l0 == da {
		goto aA
	}
	f = y + 128
	db = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if db == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = -2
	an = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bz = an * -480352335
	if uint32(bz) <= 1 {
		goto aB
	}
	H = bz & by
aC:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bB = int32(uint32(H) >> (uint(bA) % 32))
	bC = bB << 2
	bD = z + bC
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ao == 0 {
		goto d
	}
	bE = 32 - bA
	if z != 0 {
		goto aD
	}
	bF = 0
aE:
	bG = z + bF<<2
	if H == ao&-2 {
		goto aF
	}
aG:
	bH = -1
	bI = int32(int64(bH<<(uint(bE)%32)) ^ int64(bH))
	bJ = bI & (bB + 1)
	bK = z + bJ<<2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL == 0 {
		goto d
	}
	ap = 2
	aq = bL
	ar = bJ
	bM = bK
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == aq&-2 {
		goto aI
	}
aJ:
	bN = (ap + ar) & bI
	bO = z + bN<<2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP != 0 {
		ap = ap + 1
		aq = bP
		ar = bN
		bM = bO
		goto aH
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	o = *(*int32)(unsafe.Add(a, uint32(bx)))
	if o == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	p = o + 128
	bT = h + 8
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if dj != 1 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	J = *(*int32)(unsafe.Add(a, uint32(o)+256))
	bV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bV != 0 {
		goto aK
	}
aL:
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if bZ != 0 {
		goto aM
	}
aN:
	do = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if do != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(dr) < uint32(ds) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, o, 20)
	a = m.M
	b = m.StepsLeft
h:
	goto k
aA:
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = 0
	goto d
aB:
	H = by
	goto aC
aD:
	bF = int32(1) << (uint(bE) % 32)
	goto aE
o:
	if uint32(as) < 2 {
		goto d
	}
	if as&1 != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
aR:
	df = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bR = 1
	bS = df - bR
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bS
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dh != 0 {
		goto aS
	}
	I = 0
aT:
	if base.B2i32(uint32(I) < 5)|base.B2i32(uint32(int32(uint32(I)>>2)) < uint32(bS)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	di = Fn1135(m, f, int32(uint32(I)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(bC+bG)))
	if dc == an {
		as = ao
		at = bD
		goto o
	}
	goto aG
aI:
	dd = *(*int32)(unsafe.Add(a, uint32(bG+ar<<2)))
	if dd == an {
		as = aq
		at = bM
		goto o
	}
	goto aJ
aQ:
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bQ
	de = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = de + bQ
	goto aR
aS:
	I = bR << (uint(32-dg) % 32)
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	au = dk
	bW = bV << 2
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(bU-dl) <= 1048575 {
		goto h
	}
	bX = 4
	bY = bW - bX
	if bY != 0 {
		au = au + bX
		bW = bY
		goto aV
	}
	goto aL
aM:
	dm = *(*int32)(unsafe.Add(a, uint32(J)+80))
	av = dm
	b0 = bZ << 2
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(bU-dn) <= 1048575 {
		goto h
	}
	b1 = 4
	b2 = b0 - b1
	if b2 != 0 {
		av = av + b1
		b0 = b2
		goto aW
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	dp = Fn1535(m, p, o+156)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto aU
	}
	goto aP
s:
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = 0
	goto a
t:
	K = b4
	goto u
v:
	cb = int32(1) << (uint(ca) % 32)
	goto w
p:
	if uint32(aB) < 2 {
		goto a
	}
	if aB&1 != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
aY:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cn = 1
	co = dz - cn
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = co
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dB != 0 {
		goto aZ
	}
	L = 0
a0:
	if base.B2i32(uint32(L) < 5)|base.B2i32(uint32(int32(uint32(L)>>2)) < uint32(co)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dC = Fn1135(m, g, int32(uint32(L)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
x:
	dw = *(*int32)(unsafe.Add(a, uint32(b8+cc)))
	if dw == aw {
		aB = ax
		aC = b9
		goto p
	}
	goto y
A:
	dx = *(*int32)(unsafe.Add(a, uint32(cc+aA<<2)))
	if dx == aw {
		aB = az
		aC = ci
		goto p
	}
	goto B
aX:
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cm
	dy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dy + cm
	goto aY
aZ:
	L = cn << (uint(32-dA) % 32)
	goto a0
}
func Fn7368(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, n, c, o, G, H, I, i, p, q, r, s, j, e, k int32
	var t, J, u, K, L, N, O, P, Q, f, v, w, R, g, x, d int32
	var y, S, T, U, V, z, W, X, Y, Z, A, l, B, C, aa, h int32
	var ab int32
	var D int64
	_, _ = I, P
	E = 0
	F = m.G0
	n = 16
	c = F - n
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(o)
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+4, 8427782)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(E)
	D = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	i = int32(uint32(base.I32_wrap_i64(D))>>(uint(o)%32))&255 - 100
	if uint32(n) < uint32(i) {
		goto c
	}
	p = int32(1) << (uint(i) % 32)
	if p&94176 != 0 {
		goto d
	}
	if p&36864 != 0 {
		goto e
	}
	if i != 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>9)))+15)))
	r = 2
	if uint32(q-r) < uint32(r) {
		goto d
	}
	switch q {
	case 0:
		goto g
	case 1:
		goto e
	default:
	}
c:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aa = m.G0
	h = aa - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	m.StepsLeft = b - 1
	ab = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if w == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = R
	x = w << 2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto b
	}
	y = 1
	switch d&(d<<(uint(y)%32)^-1)&3 - y {
	case 0:
		goto b
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, 8413418)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U != 0 {
		goto l
	}
	z = 0
m:
	l = z
n:
	if d == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
b:
	B = 4
	C = x - B
	if C != 0 {
		g = g + B
		x = C
		goto i
	}
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if s == 0 {
		goto a
	}
	j = 4
	e = 0
	k = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(t) <= uint32(e) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(J+j)))
	if u == 0 {
		f = k
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if K == 2 {
		f = k
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, 8520704)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	f = Q
f:
	v = e + 1
	if uint32(v) < uint32(f) {
		j = j + 8
		e = v
		k = f
		goto o
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d & -4
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8413418)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != 0 {
		goto p
	}
	A = 0
q:
	l = A
	goto n
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
l:
	z = V
	goto m
p:
	A = Z | 2
	goto q
}
func Fn7426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, d, f, c, A, r, B, C, D, s, E, F, G, t, H, I int32
	var J, u, K, L, N, ae, g, v, af, ag, ah, O, P, Q, k, l int32
	var n, o, h, e, R, S, ai, i, w, aj, ak, al, T, U, V, am int32
	var an, ao, x, p, ap, W, X, y, Y, aq, Z, ar, j, z, as, at int32
	var au, aa, ab, ac, q int32
	ad = m.G0
	d = ad - 48
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == c {
		goto a
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	r = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	B = A & 255
	if 0 <= A {
		goto i
	}
	if r == f {
		goto a
	}
	C = B & 127
	D = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	s = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	E = D & 255
	if 0 <= D {
		goto j
	}
	if s == f {
		goto a
	}
	F = E<<7&16256 | C
	G = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	t = c + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	H = G & 255
	if 0 <= G {
		goto k
	}
	if t == f {
		goto a
	}
	I = H<<14&2080768 | F
	J = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	u = c + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	K = J & 255
	if 0 <= J {
		goto l
	}
	if u == f {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	N = c + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	if 15 < uint32(L) {
		goto a
	}
	h = N
	e = K<<21&266338304 | L<<28 | I
m:
	if uint32(f-h) < uint32(e) {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + h
	if 15 < uint32(e) {
		y = e
		Y = h
		goto d
	}
	if e == 0 {
		goto e
	}
	x = e
	p = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if ap < 0 {
		y = x
		Y = p
		goto d
	}
	W = 1
	X = x - W
	if X != 0 {
		x = X
		p = p + W
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = h + ao - (am + an)
	q = 1
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return q
b:
	h = l
	e = int32(int64(n<<(uint(k)%32)) | int64(o))
	goto m
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	ae = m.G0
	g = ae - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	m.StepsLeft = b - 1
	v = Fn5133(m, 8488929, d)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto p
	}
q:
	m.G0 = g + 16
	q = 0
	goto c
i:
	k = 0
	l = r
	n = B
	o = 0
	goto b
j:
	k = 7
	l = s
	n = E
	o = C
	goto b
k:
	k = 14
	l = t
	n = H
	o = F
	goto b
l:
	k = 21
	l = u
	n = K
	o = I
	goto b
p:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + ah - af
	m.StepsLeft = b - 1
	O = Fn5132(m, 8452102, g)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if Q == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	R = 16
	S = d + R
	ai = m.G0
	i = ai - R
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	m.StepsLeft = b - 1
	w = Fn5133(m, 8511496, S)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto r
	}
s:
	m.G0 = i + 16
	q = 0
	goto c
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + al - aj
	m.StepsLeft = b - 1
	T = Fn5132(m, 8452102, i)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	if V == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto s
d:
	m.StepsLeft = b - 1
	aq = Fn314(m, Y, y)
	a = m.M
	b = m.StepsLeft
	if aq == y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l2
	Z = d + 32
	ar = m.G0
	j = ar - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Z
	m.StepsLeft = b - 1
	z = Fn5133(m, 8574407, Z)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto t
	}
u:
	m.G0 = j + 16
	q = 0
	goto c
t:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j))) = at + au - as
	m.StepsLeft = b - 1
	aa = Fn5132(m, 8452102, j)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	if ac == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn7458(m *base.Module, l0 int32, l1 int32) int32 {
	var bR uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, bS, c, aX, p, d, P, q, f, aY, bT, bU, aZ, a0, bV, bW int32
	var a1, a2, bX, bY, bZ, Q, b0, a3, b1, b2, a4, a5, b3, b4, a6, ae int32
	var b5, e, a7, a8, b6, b7, af, R, a9, b8, ba, bb, S, b9, bc, bd int32
	var be, bf, ag, ah, ai, aj, ak, ca, al, T, cb, am, an, cc, bg, bh int32
	var cd, ce, bi, cf, cg, bj, ch, ci, cj, ck, ao, cl, cm, bk, cn, co int32
	var bl, bm, cp, cq, bn, cr, cs, bo, ct, cu, cv, cw, ap, cx, cy, bp int32
	var cz, g, U, r, cA, aq, cB, bq, ar, br, as, cC, cD, at, bs, cE int32
	var bt, au, av, aw, bu, bv, bw, ax, bx, ay, V, by, bz, az, bA, bB int32
	var bC, bD, bE, cF, bF, bG, cG, bH, cH, aA, bI, t, s, cI, u, h int32
	var W, cJ, aB, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aC, aD, cU int32
	var B, cV, cW, cX, bJ, C, cY, v, i, X, cZ, aE, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, aF, aG, da, D, db, dc, bK, E, dd, w int32
	var j, Y, de, aH, df, dg, dh, di, dj, dk, dl, dm, dn, do, aI, aJ int32
	var dp, F, dq, dr, bL, G, ds, x, k, Z, dt, aK, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, aL, aM, dE, H, dF, dG, bM, I, dH, y int32
	var l, aa, dI, aN, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, aO, aP int32
	var dT, J, dU, dV, bN, K, dW, z, n, ab, dX, aQ, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, aR, aS, d8, L, d9, ea, bO, N, eb, A int32
	var o, ac, ec, aT, ed, ee, ef, eg, eh, ei, ej, ek, el, em, aU, aV int32
	var en, O, eo, ep, ad, bP int32
	var bQ, eq int64
	_, _, _, _, _ = cb, cl, cn, cx, cz
	aW = 0
	bS = m.G0
	c = bS - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 137438953472
	aX = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	p = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	d = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if d == aW {
		goto H
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	q = *(*int32)(unsafe.Add(a, uint32(p)+788))
	if q == 0 {
		goto I
	}
	a1 = P + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if a2 == 0 {
		goto J
	}
	bX = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	bZ = Fn1015(m, bX, bY)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		goto K
	}
	a4 = a1
L:
	a5 = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+788))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 == 0 {
		goto M
	}
N:
	ae = b3
O:
	if ae != 0 {
		goto P
	}
	e = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	a7 = Fn1044(m, e)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto Q
	}
	a8 = e + 24
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if b6 != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	b7 = Fn6471(m, a8, c)
	a = m.M
	b = m.StepsLeft
	af = 0
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = R & 128
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = R & 15
	if ba == af {
		ah = af
		ai = af
		goto q
	}
	bb = m.G1
	S = bb + 52
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b9 != bc&1073741823 {
		am = 63
		goto r
	}
	if R&3 != 1 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bd == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bd - 1
	an = 0
T:
	if an != 0 {
		goto U
	}
	if b7 != 0 {
		goto w
	}
V:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = aW
s:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX != bP {
		goto W
	}
X:
	m.G0 = c + 48
	m.StepsLeft = b
	return ad
w:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if g != cA {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if aq&1024 == 0 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aq&64 != 0 {
		goto Z
	}
	bt = cE
aa:
	au = 0
	if g == au {
		ay = au
		goto x
	}
	av = U
	aw = bt
	bu = g
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bv == bw {
		goto ac
	}
	ay = bv - bw
x:
	if ay == 0 {
		goto y
	}
t:
	if U != 0 {
		goto ad
	}
	V = 1
ae:
	if uint32(g) <= 2 {
		goto af
	}
	if uint32(g) < 1073741823 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = cF + bF
	bG = 0
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, bG)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = cG - bF
	bI = bG
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bI
	t = l0 + 20
	s = c + 44
	cI = m.G0
	u = cI - 16
	m.G0 = u
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	if h == 0 {
		goto i
	}
	W = h & -1048576
	cJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if cJ != 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(W)+32))
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)+8))))
	if cK == 0 {
		goto i
	}
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(cL)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto i
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if cM == 1 {
		goto ah
	}
ai:
	cR = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, cR, h, cT)
	a = m.M
	b = m.StepsLeft
i:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC == 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC&-1048576)))
	if aD == 0 {
		goto z
	}
	if h != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	m.StepsLeft = b - 1
	Fn1422(m, aD, aD+32, u+8, 28)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = u + 16
	cX = *(*int32)(unsafe.Add(a, uint32(t)))
	if cX == 0 {
		ad = 0
		goto s
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bJ
	C = l0 + 24
	cY = m.G0
	v = cY - 16
	m.G0 = v
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	if i == bJ {
		goto j
	}
	X = i & -1048576
	cZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if cZ != 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(X)+32))
	c0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)+8))))
	if c0 == 0 {
		goto j
	}
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(c1)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto j
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if c2 == 1 {
		goto al
	}
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, c7, i, c9)
	a = m.M
	b = m.StepsLeft
j:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF == 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF&-1048576)))
	if aG == 0 {
		goto A
	}
	if i != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = C
	m.StepsLeft = b - 1
	Fn1422(m, aG, aG+32, v+8, 28)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = v + 16
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bK
	E = l0 + 28
	dd = m.G0
	w = dd - 16
	m.G0 = w
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == bK {
		goto k
	}
	Y = j & -1048576
	de = *(*int32)(unsafe.Add(a, uint32(Y)))
	if de != 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+8))))
	if df == 0 {
		goto k
	}
	dg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(dg)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto k
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	if dh == 1 {
		goto ap
	}
aq:
	dm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	do = *(*int32)(unsafe.Add(a, uint32(dn<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, dm, j, do)
	a = m.M
	b = m.StepsLeft
k:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI == 0 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI&-1048576)))
	if aJ == 0 {
		goto B
	}
	if j != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = E
	m.StepsLeft = b - 1
	Fn1422(m, aJ, aJ+128, w+8, 20)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = w + 16
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bL
	G = l0 + 52
	ds = m.G0
	x = ds - 16
	m.G0 = x
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	if k == bL {
		goto l
	}
	Z = k & -1048576
	dt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dt != 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)+8))))
	if du == 0 {
		goto l
	}
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(dv)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto l
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	if dw == 1 {
		goto at
	}
au:
	dB = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, dB, k, dD)
	a = m.M
	b = m.StepsLeft
l:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL == 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL&-1048576)))
	if aM == 0 {
		goto C
	}
	if k != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = G
	m.StepsLeft = b - 1
	Fn1422(m, aM, aM+32, x+8, 28)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = x + 16
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bM
	I = l0 + 56
	dH = m.G0
	y = dH - 16
	m.G0 = y
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	if l == bM {
		goto m
	}
	aa = l & -1048576
	dI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dI != 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	dJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)+8))))
	if dJ == 0 {
		goto m
	}
	dK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(dK)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto m
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	if dL == 1 {
		goto ax
	}
ay:
	dQ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, dQ, l, dS)
	a = m.M
	b = m.StepsLeft
m:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aO
	if aO == 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO&-1048576)))
	if aP == 0 {
		goto D
	}
	if l != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = I
	m.StepsLeft = b - 1
	Fn1422(m, aP, aP+128, y+8, 20)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = y + 16
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bN
	K = l0 + 60
	dW = m.G0
	z = dW - 16
	m.G0 = z
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	if n == bN {
		goto n
	}
	ab = n & -1048576
	dX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dX != 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	dY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	if dY == 0 {
		goto n
	}
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(dZ)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto n
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	if d0 == 1 {
		goto aB
	}
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, d5, n, d7)
	a = m.M
	b = m.StepsLeft
n:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aR
	if aR == 0 {
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR&-1048576)))
	if aS == 0 {
		goto E
	}
	if n != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = K
	m.StepsLeft = b - 1
	Fn1422(m, aS, aS+128, z+8, 20)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = z + 16
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bO
	N = l0 - -64
	eb = m.G0
	A = eb - 16
	m.G0 = A
	o = *(*int32)(unsafe.Add(a, uint32(N)))
	if o == bO {
		goto o
	}
	ac = o & -1048576
	ec = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ec != 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)+8))))
	if ed == 0 {
		goto o
	}
	ee = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(ee)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto o
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	if ef == 1 {
		goto aF
	}
aG:
	ek = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	em = *(*int32)(unsafe.Add(a, uint32(el<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, ek, o, em)
	a = m.M
	b = m.StepsLeft
o:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aU
	if aU == 0 {
		goto F
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU&-1048576)))
	if aV == 0 {
		goto F
	}
	if o != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = N
	m.StepsLeft = b - 1
	Fn1422(m, aV, aV+128, A+8, 20)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = A + 16
y:
	ad = 1
	goto s
U:
	co = m.G1
	bl = 40
	*(*int32)(unsafe.Add(a, uint32(co+bl))) = an
	bm = 8530192
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp+bl)))
	m.StepsLeft = b - 1
	bn = Fn927(m, cq)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, _consts[26]))
	if cr < 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	cs = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bo = cs
aK:
	ct = *(*int32)(unsafe.Add(a, _consts[27]))
	cu = *(*int32)(unsafe.Add(a, _consts[28]))
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if cv == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	cw = Fn1018(m, bm)
	a = m.M
	b = m.StepsLeft
	ap = 25925896
	m.StepsLeft = b - 1
	cx = Fn985(m, bm, cw, 1, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ap)
	a = m.M
	b = m.StepsLeft
aL:
	m.StepsLeft = b - 1
	cy = Fn1018(m, bn)
	a = m.M
	b = m.StepsLeft
	bp = 25925896
	m.StepsLeft = b - 1
	cz = Fn985(m, bn, cy, 1, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = cu
	*(*int32)(unsafe.Add(a, _consts[27])) = ct
	if base.B2i32(bo == 0) == 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cc = m.G1
	bg = 40
	*(*int32)(unsafe.Add(a, uint32(cc+bg))) = a7
	bh = 8530256
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd+bg)))
	m.StepsLeft = b - 1
	bi = Fn927(m, ce)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, _consts[26]))
	if cf < 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	cg = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bj = cg
aP:
	ch = *(*int32)(unsafe.Add(a, _consts[27]))
	ci = *(*int32)(unsafe.Add(a, _consts[28]))
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if cj == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	ck = Fn1018(m, bh)
	a = m.M
	b = m.StepsLeft
	ao = 25925896
	m.StepsLeft = b - 1
	cl = Fn985(m, bh, ck, 1, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ao)
	a = m.M
	b = m.StepsLeft
aQ:
	m.StepsLeft = b - 1
	cm = Fn1018(m, bi)
	a = m.M
	b = m.StepsLeft
	bk = 25925896
	m.StepsLeft = b - 1
	cn = Fn985(m, bi, cm, 1, bk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = ci
	*(*int32)(unsafe.Add(a, _consts[27])) = ch
	if base.B2i32(bj == 0) == 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ae = 0
	goto O
J:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	f = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 86400
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 3
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+132)) = bQ
	eq = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(f)+140)) = eq
	bT = int32(*(*uint16)(unsafe.Add(a, _consts[84])))
	*(*uint16)(unsafe.Add(a, uint32(f)+148)) = uint16(bT)
	*(*int64)(unsafe.Add(a, uint32(f)+152)) = bQ
	m.StepsLeft = b - 1
	Fn6460(m, f)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = bU - aY
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ == 0 {
		goto aU
	}
aV:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+788))
	*(*int32)(unsafe.Add(a, uint32(p)+788)) = f
	if a0 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bV = Fn6462(m, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(p)+788))
	if bW != 0 {
		goto p
	}
aW:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(p)+788)) = 0
	goto aW
aU:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto aV
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 3
	Q = *(*int32)(unsafe.Add(a, uint32(q)+128))
	*(*int32)(unsafe.Add(a, uint32(q)+128)) = d
	if Q == 0 {
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a3 = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a3
	if a3 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
G:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b1 + 1
	m.StepsLeft = b - 1
	Fn6460(m, q)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = b2
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto N
P:
	m.StepsLeft = b - 1
	b5 = Fn6471(m, ae, c)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		goto V
	}
	goto w
R:
	m.StepsLeft = b - 1
	Fn6461(m, a8)
	a = m.M
	b = m.StepsLeft
	goto S
r:
	an = am
	goto T
q:
	aj = e + 4
aX:
	bR++
	if bR&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	ca = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aj))), base.Ui32(ak), base.Ui32(ah)))
	if ak != ca {
		goto aX
	}
	al = 0
	if base.B2i32(ba == al)|base.B2i32(a9 == al) == al {
		goto aY
	}
aZ:
	T = 0
	if base.B2i32(b8 == T)&base.B2i32(T <= ak) != 0 {
		am = T
		goto r
	}
	cb = base.AtomicNotify(m, aj, int32(0), int32(1))
	am = T
	goto r
v:
	if a9 != 0 {
		goto a0
	}
a1:
	be = bc << 1 & (R << 29) >> 31 & 2147483647
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ag
	if ag == bb+124 {
		ah = be
		ai = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ag-4))) = bf
	ah = be
	ai = S
	goto q
a0:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = e + 16
	goto a1
aY:
	*(*int32)(unsafe.Add(a, uint32(ai)+80)) = 0
	goto aZ
aO:
	bj = 0
	goto aP
aR:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aS
aJ:
	bo = 0
	goto aK
aM:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aN
Y:
	if g == 0 {
		goto y
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aq&64 != 0 {
		goto a2
	}
	bq = cB
a3:
	ar = U
	br = g
	as = bq
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cC != cD {
		goto t
	}
	at = 1
	bs = br - at
	if bs != 0 {
		ar = ar + at
		br = bs
		as = as + 2
		goto a4
	}
	ad = at
	goto s
a2:
	bq = r + 8
	goto a3
Z:
	bt = r + 8
	goto aa
ac:
	ax = 1
	bx = bu - ax
	if bx != 0 {
		av = av + ax
		aw = aw + ax
		bu = bx
		goto ab
	}
	ay = au
	goto x
ad:
	V = U
	goto ae
u:
	bI = aA
	goto ag
a:
	m.StepsLeft = b - 1
	cH = Fn5977(m, l1, V, g, 0)
	a = m.M
	b = m.StepsLeft
	aA = cH
	goto u
a5:
	bH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[85])))
	if bH != 0 {
		aA = bH
		goto u
	}
	goto a
af:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if g == 0 {
		goto a5
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[86])))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if g == 1 {
		goto a6
	}
	if base.I32_extend8_s(az) < 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[87]))))
	if bA == 255 {
		goto a
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(V)+1)))
	if bB < 0 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[87]))))
	if bC == 255 {
		goto a
	}
	bD = bz + bA<<8 + bC<<2
a7:
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE == 0 {
		goto a
	}
	aA = bE
	goto u
a6:
	bD = bz + az<<2 + 16384
	goto a7
ah:
	cN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+68))
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+172)))
	if cO != cQ {
		goto i
	}
	goto ai
z:
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if B == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+273)))
	if cV != 1 {
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if t == cW {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn1413(m, B+32, u+12)
	a = m.M
	b = m.StepsLeft
	goto b
aj:
	cU = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if cU != 0 {
		goto b
	}
	goto ak
a8:
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = 0
	goto b
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+68))
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+172)))
	if c4 != c6 {
		goto j
	}
	goto am
A:
	if i == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if D == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = C
	db = int32(*(*uint8)(unsafe.Add(a, uint32(D)+273)))
	if db != 1 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(D)+60))
	if C == dc {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn1413(m, D+32, v+12)
	a = m.M
	b = m.StepsLeft
	goto c
an:
	da = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if da != 0 {
		goto c
	}
	goto ao
a9:
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = 0
	goto c
ap:
	di = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+68))
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk+172)))
	if dj != dl {
		goto k
	}
	goto aq
B:
	if j == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = E
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(F)+273)))
	if dq != 1 {
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(F)+156))
	if E == dr {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn1413(m, F+128, w+12)
	a = m.M
	b = m.StepsLeft
	goto d
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if dp != 0 {
		goto d
	}
	goto as
ba:
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = 0
	goto d
at:
	dx = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+68))
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz+172)))
	if dy != dA {
		goto l
	}
	goto au
C:
	if k == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = G
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(H)+273)))
	if dF != 1 {
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if G == dG {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1413(m, H+32, x+12)
	a = m.M
	b = m.StepsLeft
	goto e
av:
	dE = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if dE != 0 {
		goto e
	}
	goto aw
bb:
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = 0
	goto e
ax:
	dM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+68))
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO+172)))
	if dN != dP {
		goto m
	}
	goto ay
D:
	if l == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if J == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = I
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(J)+273)))
	if dU != 1 {
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(J)+156))
	if I == dV {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn1413(m, J+128, y+12)
	a = m.M
	b = m.StepsLeft
	goto f
az:
	dT = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if dT != 0 {
		goto f
	}
	goto aA
bc:
	*(*int32)(unsafe.Add(a, uint32(J)+156)) = 0
	goto f
aB:
	d1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+68))
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+172)))
	if d2 != d4 {
		goto n
	}
	goto aC
E:
	if n == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if L == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = K
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+273)))
	if d9 != 1 {
		goto g
	}
	ea = *(*int32)(unsafe.Add(a, uint32(L)+156))
	if K == ea {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn1413(m, L+128, z+12)
	a = m.M
	b = m.StepsLeft
	goto g
aD:
	d8 = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if d8 != 0 {
		goto g
	}
	goto aE
bd:
	*(*int32)(unsafe.Add(a, uint32(L)+156)) = 0
	goto g
aF:
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+68))
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei+172)))
	if eh != ej {
		goto o
	}
	goto aG
F:
	if o == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if O == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = N
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(O)+273)))
	if eo != 1 {
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(O)+156))
	if N == ep {
		goto be
	}
	m.StepsLeft = b - 1
	Fn1413(m, O+128, A+12)
	a = m.M
	b = m.StepsLeft
	goto h
aH:
	en = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if en != 0 {
		goto h
	}
	goto aI
be:
	*(*int32)(unsafe.Add(a, uint32(O)+156)) = 0
	goto h
W:
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto X
}
func Fn7570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, d, p, ab, K, f, g, q, r, h, L, B, ac, N, O, c int32
	var s, C, D, ad, t, u, v, i, j, ae, P, af, ag, E, e, w int32
	var x, k, ah, Q, ai, aj, l, y, ak, R, S, T, F, U, V, z int32
	var al, W, am, X, n, o, G, A, H, I, an, Y, ao, Z, J int32
	aa = m.G0
	d = aa - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if K&64 != 0 {
		goto i
	}
	f = ab
j:
	g = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if K&1024 != 0 {
		goto k
	}
	if f != 0 {
		goto l
	}
	u = 2
m:
	v = u + g<<1
	if g == 0 {
		e = u
		goto a
	}
	i = u
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(j) <= 127 {
		goto o
	}
	if j == 160 {
		goto e
	}
	P = 6
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(P)%32)))+uint32(_consts[88]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j&63|af<<(uint(P)%32))+uint32(_consts[89]))))
	if ag != 1 {
		e = i
		goto a
	}
e:
	E = i + 2
	if uint32(E) < uint32(v) {
		i = E
		goto n
	}
	e = E
a:
	if uint32(v) <= uint32(e) {
		goto p
	}
	w = v
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w - 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32(k) <= 127 {
		goto r
	}
	if k == 160 {
		goto f
	}
	Q = 6
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(Q)%32)))+uint32(_consts[88]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k&63|ai<<(uint(Q)%32))+uint32(_consts[89]))))
	if aj != 1 {
		l = w
		goto b
	}
f:
	if uint32(e) < uint32(x) {
		w = x
		goto q
	}
	l = x
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	y = d + 4
	ak = *(*int32)(unsafe.Add(a, uint32(y)+4))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	S = ak - R
	T = 1
	F = int32(uint32(S) >> (uint(T) % 32))
	U = F + T
	m.StepsLeft = b - 1
	V = Fn1061(m, U)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto s
	}
	n = S
	o = V
	G = R
t:
	if G != 0 {
		goto u
	}
	A = 2
v:
	if uint32(n) <= 31 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn320(m, A, int32(uint32(n)>>1), o, F)
	a = m.M
	b = m.StepsLeft
g:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(o+F))) = uint8(ao)
	Z = o
x:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = Z
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(J) | base.I64_extend_i32_u((l-e)>>1)<<32
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return
i:
	f = p + 8
	goto j
k:
	if f != 0 {
		goto z
	}
	q = 1
A:
	r = q + g
	if g == 0 {
		c = q
		goto c
	}
	h = q
	L = g
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= B {
		goto C
	}
	if B != -96 {
		c = h
		goto c
	}
D:
	N = 1
	O = L - N
	if O != 0 {
		h = h + N
		L = O
		goto B
	}
	c = r
c:
	if uint32(r) <= uint32(c) {
		t = r
		goto d
	}
	s = r
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = s - 1
	D = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if 0 <= D {
		goto F
	}
	if D != -96 {
		t = s
		goto d
	}
G:
	if uint32(c) < uint32(C) {
		s = C
		goto E
	}
	t = c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(c) | base.I64_extend_i32_u(t-c)<<32
	goto h
z:
	q = f
	goto A
C:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[90]))))
	if ac != 0 {
		goto D
	}
	c = h
	goto c
F:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[90]))))
	if ad != 0 {
		goto G
	}
	t = s
	goto d
l:
	u = f
	goto m
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))))
	if ae != 0 {
		goto e
	}
	e = i
	goto a
p:
	l = v
	goto b
r:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[90]))))
	if ah != 1 {
		l = w
		goto b
	}
	goto f
s:
	z = 0
	al = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	m.StepsLeft = b - 1
	W = Fn5610(m, al, z, U, z, l2)
	a = m.M
	b = m.StepsLeft
	if W == z {
		Z = z
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)+4))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	n = am - X
	o = W
	G = X
	goto t
u:
	A = G
	goto v
w:
	if uint32(n) < 2 {
		goto g
	}
	H = A
	I = o
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(an)
	Y = H + 2
	if uint32(Y) < uint32(A+n&30) {
		H = Y
		I = I + 1
		goto H
	}
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
}
func Fn7647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	a := m.M
	var b, W, X, y, f, Y, z, c, e, j, Z, k, aa, A, B, d int32
	var g, l, n, ab, C, o, p, ac, D, E, q, i, r, F, s, t int32
	var u, v, w, x, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V int32
	_, _ = aa, ac
	b = 0
	if uint32(l1) < 4 {
		goto b
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if W == 45 {
		c = 2
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	if X == 45 {
		c = 3
		goto a
	}
	y = l1 << 1
	f = b
i:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l2+f))))
	if Y == 45 {
		goto j
	}
	z = f + 2
	if y != z {
		f = z
		goto i
	}
	w = l1
	x = 0
c:
	G = w
	H = x
	I = b
	J = b
	K = b
	L = 0
k:
	N = 0
	O = G
	P = H
	Q = L
	R = I
	S = N
	T = J
	U = K
	V = N
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U&255 | T<<8
	m.StepsLeft = h
	return
b:
	w = l1
	x = 0
	goto c
a:
	if uint32(l1) <= uint32(c) {
		goto m
	}
	e = c + 1
	j = c + 5
	if j == l1 {
		goto d
	}
	if uint32(l1) <= uint32(j) {
		goto n
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l2+j<<1))))
	if Z == 45 {
		goto d
	}
	d = e
	g = b
e:
	if uint32(l1) <= uint32(d) {
		i = 0
		r = b
		goto f
	}
	l = 2
	n = d + l
	if n == l1 {
		q = l
		goto g
	}
	if uint32(l1) <= uint32(n) {
		goto h
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l2+n<<1))))
	if ab != 45 {
		goto o
	}
	q = l
g:
	i = d
	r = q
f:
	if g == 0 {
		goto p
	}
	s = 4
	t = int32(uint32(g) >> 8)
	u = g
	v = 1
q:
	if i == 0 {
		goto r
	}
	O = c
	P = v
	Q = i
	R = s
	S = r
	T = t
	U = u
	V = 1
	goto l
j:
	if f == y {
		goto b
	}
	c = f >> 1
	goto a
m:
	w = c
	x = 0
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
o:
	C = 3
	o = d + C
	if o == l1 {
		q = C
		goto g
	}
	if uint32(l1) <= uint32(o) {
		goto h
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2+o<<1))))
	ac = base.B2i32(p == 45)
	if p == 45 {
		goto s
	}
	D = 0
t:
	if p == 45 {
		goto u
	}
	E = 0
v:
	i = D
	r = E
	goto f
w:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(l1) <= uint32(e) {
		goto w
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2+e<<1))))
	aa = base.B2i32(uint32((k&65503-65)&65535) < 26)
	if uint32((k&65503-65)&65535) < 26 {
		goto x
	}
	A = e
y:
	if uint32((k&65503-65)&65535) < 26 {
		goto z
	}
	B = 0
A:
	d = A
	g = B
	goto e
n:
	d = e
	g = b
	goto e
x:
	A = c + 6
	goto y
z:
	B = e
	goto A
s:
	D = d
	goto t
u:
	E = 3
	goto v
p:
	F = 0
	s = F
	t = b
	u = b
	v = F
	goto q
r:
	G = c
	H = v
	I = s
	J = t
	K = u
	L = 0
	goto k
}
func Fn7701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, o, b, z, p, A, B, q, r, h, C, D, E, F, s, t int32
	var G, H, I, J, K, L, N, O, P, Q, u, R, S, i, j, T int32
	var U, V, W, X, k, Y, Z, aa, ab, v, d, ac, f, ad, ae int32
	var af, e, g, l, n int64
	var w, x float64
	y = m.G0
	o = 48
	b = y - o
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	p = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	q = b + 44
	r = b + 24
	h = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	s = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if s != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	G = Fn6978(m, l0, l1, r, q, h)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if G != 0 {
		goto c
	}
	f = 0
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	m.G0 = b + 48
	m.StepsLeft = c
	return f
c:
	e = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = e & -4294967296
	if g != -541165879296 {
		goto g
	}
	d = base.B2i32(base.I32_wrap_i64(e) != 0)
a:
	ac = d | 256
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(ac)
	f = 1
	goto b
h:
	m.StepsLeft = c - 1
	L = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, r, q, h)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if L != 0 {
		goto c
	}
	f = 0
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto h
	}
	goto f
i:
	if e&-17179869184 == -532575944704 {
		d = 0
		goto a
	}
	if uint64(e) <= 18446743528248705023 {
		goto j
	}
	if g == -485331304448 {
		d = 1
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(h)))
	n = l & -4294967296
	if n != -493921239040 {
		goto k
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))+4))
	v = base.B2i32(ab != 0)
m:
	d = v
	goto a
g:
	if g == -515396075520 {
		d = base.B2i32(base.I32_wrap_i64(e) != 0)
		goto a
	}
	if g != -523986010112 {
		goto i
	}
	u = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if R == 0 {
		f = u
		goto b
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(S)
	f = u
	goto b
j:
	w = base.F64_reinterpret_i64(e)
	x = float64(0)
	d = base.F64_gt(w, x) | base.F64_lt(w, x)
	goto a
n:
	i = base.I32_wrap_i64(l)
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if T&48 != 0 {
		k = j
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if V != 25437567 {
		k = j
		goto d
	}
	m.StepsLeft = c - 1
	W = Fn5119(m, i)
	a = m.M
	c = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	k = X
d:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	v = base.B2i32(aa&64 == 0)
	goto m
k:
	if n == -489626271744 {
		goto l
	}
	if n == -498216206336 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, c, q, r, s, t, i, u, l, e, v, w, n, d, x int32
	var y, z, A, B, C, D, E, F, G, o, f, H, I, J, K, L int32
	var N, O, P, j, k, h, Q, R int32
	var S, T int64
	g = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	t = Fn8046(m, l0, l1, s+1408, c+28)
	a = m.M
	b = m.StepsLeft
	if t == g {
		h = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		goto d
	}
e:
	h = 1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	m.G0 = c + 32
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b - 1
	k = Fn5450(m, l0, e, 34)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 8402123
	m.StepsLeft = b - 1
	Fn11038(m, l0, 540, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	h = g
	goto b
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u&16 == 0 {
		goto f
	}
	e = i
g:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch v - 6 {
	case 0:
		goto h
	default:
		goto a
	case 3:
		goto i
	}
f:
	m.StepsLeft = b - 1
	l = Fn5955(m, i, l0)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		h = g
		goto b
	}
	e = l
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	goto e
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o&64 != 0 {
		goto j
	}
	f = G
k:
	if o&1024 == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if O^1701471602|(P^29795) != 0 {
		goto a
	}
	j = 1
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n&64 != 0 {
		goto m
	}
	d = w
n:
	if n&1024 == 0 {
		goto o
	}
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if base.B2i32(S^7593476291201757027|(T^110) == 0) == 0 {
		goto a
	}
p:
	j = 0
	goto c
m:
	d = e + 8
	goto n
o:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if x != 99 {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if y != 111 {
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if z != 110 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if A != 115 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if B != 116 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if C != 114 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if D != 97 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	if E != 105 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if F == 110 {
		goto p
	}
	goto a
j:
	f = e + 8
	goto k
l:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if H != 114 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if I != 101 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if J != 106 {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if K != 101 {
		goto a
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if L != 99 {
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if N != 116 {
		goto a
	}
	j = 1
	goto c
}
func Fn8270(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, e, T, d, f, l, w, n, U, o, g, x, y, i, z, A int32
	var p, q, j, r, B, C, D, s, k, t, h, E, F, G, H, I int32
	var J, K, L, N, u, O, P, Q, R, v, S, V int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(e+2) {
		goto f
	}
	T = m.G0
	d = T - 16
	f = e + 1
	if uint32(c) < uint32(f) {
		goto b
	}
	if uint32(c) <= uint32(e) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l+e<<1))))
	switch w - 44 {
	case 0:
		goto g
	default:
	case 2:
		n = d + 12
		goto c
	}
	n = d + 14
c:
	if n-(d+12) == 2 {
		goto b
	}
	if uint32(c) <= uint32(f) {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l+f<<1))))
	if uint32((U-48)&65535) < 10 {
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	switch w - 44 {
	case 0:
		goto i
	default:
	case 2:
		o = d + 14
		goto d
	}
	o = d + 16
d:
	if o-(d+14) != 2 {
		goto j
	}
	g = e
k:
	if c == g {
		goto l
	}
	y = 0
	i = c - g
	if uint32(i) <= uint32(c) {
		goto m
	}
	z = y
n:
	A = 9
	if uint32(A) <= uint32(i) {
		goto o
	}
	p = i
p:
	q = 0
	j = y
	r = l + g<<1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == z {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if 9 < uint32((B-48)&65535) {
		s = q
		k = j
		goto r
	}
	C = q*10 + B&15
	D = j + 1
	if p != D {
		q = C
		j = D
		r = r + 2
		goto q
	}
	s = C
	k = p
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k + g
	if 8 < uint32(k) {
		v = s
		goto e
	}
	t = s
	h = k
s:
	E = (1 - h) & 7
	if E == 0 {
		goto t
	}
	F = h
	G = t
	H = E
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = F + I
	K = G * 10
	L = H - I
	if L != 0 {
		F = J
		G = K
		H = L
		goto u
	}
	N = J
	u = K
v:
	if uint32(h-2) < 7 {
		v = u
		goto e
	}
	O = N - 9
	P = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P * 100000000
	R = O + 8
	if R != 0 {
		O = R
		P = Q
		goto w
	}
	v = Q
e:
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(S)
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(S)
	m.StepsLeft = b
	return
g:
	n = d + 13
	goto c
i:
	o = d + 15
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	g = f
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	x = 0
	t = x
	h = x
	goto s
m:
	z = i
	goto n
o:
	p = A
	goto p
t:
	N = h
	u = t
	goto v
}
func Fn8271(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, e, S, d, f, l, v, n, T, o, g, w, x, j, y, z int32
	var p, h, q, U, A, B, C, k, r, i, s, D, E, F, G, H int32
	var I, J, K, L, t, N, O, P, Q, u, R, V int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(e+2) {
		goto f
	}
	S = m.G0
	d = S - 16
	f = e + 1
	if uint32(c) < uint32(f) {
		goto b
	}
	if uint32(c) <= uint32(e) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l+e))))
	switch v - 44 {
	case 0:
		goto g
	default:
	case 2:
		n = d + 12
		goto c
	}
	n = d + 14
c:
	if n-(d+12) == 2 {
		goto b
	}
	if uint32(c) <= uint32(f) {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f+l))))
	if uint32((T-48)&255) < 10 {
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	switch v - 44 {
	case 0:
		goto i
	default:
	case 2:
		o = d + 14
		goto d
	}
	o = d + 16
d:
	if o-(d+14) != 2 {
		goto j
	}
	g = e
k:
	if c == g {
		goto l
	}
	x = 0
	j = c - g
	if uint32(j) <= uint32(c) {
		goto m
	}
	y = x
n:
	z = 9
	if uint32(z) <= uint32(j) {
		goto o
	}
	p = j
p:
	h = x
	q = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == y {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h+(g+l)))))
	A = (U - 48) & 255
	if 9 < uint32(A) {
		k = h
		r = q
		goto r
	}
	B = q*10 + A
	C = h + 1
	if p != C {
		h = C
		q = B
		goto q
	}
	k = p
	r = B
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k + g
	if 8 < uint32(k) {
		u = r
		goto e
	}
	i = k
	s = r
s:
	D = (1 - i) & 7
	if D == 0 {
		goto t
	}
	E = i
	F = s
	G = D
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	I = E + H
	J = F * 10
	K = G - H
	if K != 0 {
		E = I
		F = J
		G = K
		goto u
	}
	L = I
	t = J
v:
	if uint32(i-2) < 7 {
		u = t
		goto e
	}
	N = L - 9
	O = t
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O * 100000000
	Q = N + 8
	if Q != 0 {
		N = Q
		O = P
		goto w
	}
	u = P
e:
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(R)
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(R)
	m.StepsLeft = b
	return
g:
	n = d + 13
	goto c
i:
	o = d + 15
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	g = f
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	w = 0
	i = w
	s = w
	goto s
m:
	y = j
	goto n
o:
	p = z
	goto p
t:
	L = i
	t = s
	goto v
}
func Fn8291(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var o, p, f, q, r, d, g, s, t, u, h, b, v, c, w, x int64
	var y, z, A, B, C, D, T, E int64
	var F, i, G, e, j, U, k, H, l, I, J, K, L, N, O, P int32
	var Q, n, V, W, R, S, X int32
	o = 1000000000
	p = base.I64_div_s(l2, o)
	f = l2 - p*o
	F = base.I32_wrap_i64(f)
	if f < 0 {
		goto b
	}
	i = F
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = G + i
	if base.B2i32(i < 0) == base.B2i32(e < G) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = F + 1000000000
	goto c
d:
	q = f>>63 + p
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = r + q
	j = base.B2i32(q < 0) ^ base.B2i32(d < r)
	if 1000000000 <= e {
		goto e
	}
	if j != 0 {
		goto a
	}
	u = d
	k = e
f:
	H = 1000000
	l = base.I32_div_s(k, H)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	I = k - l*H
	J = 1000
	K = base.I32_div_s(I, J)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I - K*J
	h = 1000
	b = base.I64_extend_i32_s(l) + u*h
	v = base.I64_div_s(b, h)
	c = 63
	w = 60
	x = base.I64_rem_s((b-v*h)>>(uint(c)%64)+v, w)
	L = 60
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = base.I32_wrap_i64(x>>(uint(c)%64))&L + base.I32_wrap_i64(x)
	y = 60000
	z = base.I64_div_s(b, y)
	A = base.I64_rem_s((b-z*y)>>(uint(c)%64)+z, w)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.I32_wrap_i64(A>>(uint(c)%64))&L + base.I32_wrap_i64(A)
	B = 3600000
	C = base.I64_div_s(b, B)
	D = base.I64_rem_s((b-C*B)>>(uint(c)%64)+C, int64(24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_wrap_i64(D>>(uint(c)%64))&24 + base.I32_wrap_i64(D)
	T = base.I64_div_u_s(b+46387767571200000, int64(86400000))
	N = 3
	O = base.I32_wrap_i64(T)<<2 | N
	P = 146097
	Q = base.I32_div_u_s(O, P)
	E = base.I64_extend_i32_u(O-Q*P|N) * 2939745
	n = base.I32_wrap_i64(E)
	V = base.B2i32(3598247879 < uint32(n))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q*100 + base.I32_wrap_i64(int64(uint64(E)>>32)) + V - 1468000
	W = base.I32_div_u_s(n, int32(11758980))
	R = W*2141 + 132377
	if 3598247879 < uint32(n) {
		goto g
	}
	S = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32(R)>>16) + S
	X = base.I32_div_u_s(R&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X + 1
	return
e:
	g = d + 1
	U = base.B2i32(g < d)
	if j|U != 0 {
		goto a
	}
	if g < d {
		goto i
	}
	s = g
j:
	if j != 0 {
		goto k
	}
	t = s
l:
	u = t
	k = e - 1000000000
	goto f
i:
	s = 0
	goto j
k:
	t = 1
	goto l
g:
	S = -11
	goto h
}
func Fn8297(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var j, k, l, n, o, p int64
	var b, q, c, r, d, s, t, K, L, u, e, N, v, w, O, P int32
	var Q, x, f, R, y, z, S, A, T, B, g, C, U, V, W, X int32
	var D, h, E, F, G, Y, Z, H, i, I, J, aa, ab, ac int32
	if l1 <= 0 {
		j = 4294967295
	} else {
		j = 1
	}
	k = 60000000000
	l = base.I64_div_s(l1, k)
	n = (l1 - l*k) << 1
	o = n >> 63
	if 59999999999 < uint64(n^o-o) {
		p = j
	} else {
		p = 0
	}
	b = base.I32_wrap_i64(p + l)
	q = b >> 31
	c = b ^ q - q
	r = base.I32_div_u_s(c, int32(60))
	if 0 <= b {
		d = 43
	} else {
		d = 45
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if K == 1 {
		*(*uint8)(unsafe.Add(a, uint32(s+t))) = uint8(d)
	} else {
		*(*uint16)(unsafe.Add(a, uint32(t+s<<1))) = uint16(d)
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 1
	e = L + u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	N = base.I32_div_u_s(c, int32(600))
	v = N + 48
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if O == u {
		*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(v)
	} else {
		P = v & 255
		*(*uint16)(unsafe.Add(a, uint32(w+e<<1))) = uint16(P)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = 1
	f = Q + x
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	R = base.I32_rem_u_s(r, int32(10))
	y = R | 48
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if S == x {
		*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(y)
	} else {
		*(*uint16)(unsafe.Add(a, uint32(z+f<<1))) = uint16(y)
	}
	A = c - r*60
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = 1
	g = T + B
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if U == B {
		V = 58
		*(*uint8)(unsafe.Add(a, uint32(C+g))) = uint8(V)
	} else {
		W = 58
		*(*uint16)(unsafe.Add(a, uint32(C+g<<1))) = uint16(W)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = 1
	h = X + D
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	E = base.I32_div_u_s(A&255, int32(10))
	F = E | 48
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if Y == D {
		*(*uint8)(unsafe.Add(a, uint32(h+G))) = uint8(F)
	} else {
		*(*uint16)(unsafe.Add(a, uint32(G+h<<1))) = uint16(F)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = 1
	i = Z + H
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	I = A - E*10 | 48
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aa == H {
		*(*uint8)(unsafe.Add(a, uint32(J+i))) = uint8(I)
	} else {
		ab = I & 255
		*(*uint16)(unsafe.Add(a, uint32(J+i<<1))) = uint16(ab)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac + 1
	return
}
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b, h, k, l, C, i, d, e, D, E, F, n, o, j, G int32
	var p, q, H, I, r, s, J, t, u, K, L, N, O, f, P, v int32
	var w, Q, x, R, S, T, g, U, y, z, A int32
	var V, W int64
	B = m.G0
	b = B - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25954168
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 55834574849
	h = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 | k
	l = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(l)
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = C + 16
	V = *(*int64)(unsafe.Add(a, uint32(i)))
	d = base.I32_wrap_i64(V)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d & 255
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d >> 12
	e = int32(uint32(d)>>(uint(l)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if l2&-3 != k {
		goto d
	}
e:
	m.StepsLeft = c - 1
	Fn8295(m, b+24, b+12)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = E + 16
f:
	s = 0
	W = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = c - 1
	J = Fn8299(m, b+24, W, l2)
	a = m.M
	c = m.StepsLeft
	if J == s {
		g = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if t == u {
		goto g
	}
	if 1073741823 <= uint32(t-u) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R == 1 {
		goto i
	}
	m.StepsLeft = c - 1
	T = Fn5138(m, b+24, x, 0)
	a = m.M
	c = m.StepsLeft
	g = T
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)+128))
	switch U - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return g
l:
	F = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 13
	if 9 < uint32(e) {
		goto m
	}
	n = 48
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(n)
	if uint32(e) < 10 {
		goto o
	}
	o = e + 246
p:
	j = 48
	G = o + j
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(G)
	p = 10
	q = base.I32_div_u_s(d&255, p)
	H = q + j
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(H)
	I = d - q*p | j
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(I)
	r = i
	goto f
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D == 0 {
		goto l
	}
	goto e
m:
	n = 49
	goto n
o:
	o = e
	goto p
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(K)+112))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+448))
	g = O
	goto a
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(f)+160))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = P + v
	w = 0
	m.StepsLeft = c - 1
	Fn11038(m, f, 129, w, v)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = Q - 1
	g = w
	goto a
i:
	m.StepsLeft = c - 1
	S = Fn5137(m, b+24, x, 0)
	a = m.M
	c = m.StepsLeft
	g = S
	goto a
c:
	m.StepsLeft = c - 1
	Fn1062(m, A)
	a = m.M
	c = m.StepsLeft
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z == h {
		goto b
	}
	A = z
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if y != h {
		A = y
		goto c
	}
	goto b
	goto b
}
func Fn8352(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ab, ac, ad, g, ae, af, w, x, y, z, f int64
	var ag, b, ah, i, A, B, C, ai, D, aj, ak, E, F, al, am, G int32
	var H, I, J, e, d, an, ao, ap, aq, j, K, L, h, n, ar, N int32
	var as, O, at, au, P, av, Q, p, q, r, R, S, T, U, aw, s int32
	var ax, V, ay, az, W, t, u, v, X, Y, Z, aa, o, k, aA, aB int32
	var aC, aD, aE, aF, aG int32
	var aH float64
	l = 0
	ag = m.G0
	b = ag - 112
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(ah-8)))
	ab = int64(*(*int8)(unsafe.Add(a, uint32(i+40))))
	aH = *(*float64)(unsafe.Add(a, uint32(i+16)))
	ac = *(*int64)(unsafe.Add(a, uint32(i+24)))
	ad = *(*int64)(unsafe.Add(a, uint32(i+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*uint32)(unsafe.Add(a, uint32(b)+88)) = uint32(ad)
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(ac)
	A = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = 56
	C = l0 + B
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_trunc_sat_f64_s(aH)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab&4294967295 | -541165879296
	D = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + B | D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ak != 0 {
		goto e
	}
	E = 8637704
f:
	m.StepsLeft = c - 1
	F = Fn8327(m, l0, E, 8637704, b+16)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		goto g
	}
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	m.G0 = b + 112
	m.StepsLeft = c
	return F
e:
	E = aj
	goto f
g:
	g = -515396075520
	ae = *(*int64)(unsafe.Add(a, uint32(b)+72))
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if ae != af {
		f = g
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+80))
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if al != am {
		f = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = 32
	w = *(*int64)(unsafe.Add(a, uint32(G+H)))
	x = -4294967296
	y = w & x
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	z = *(*int64)(unsafe.Add(a, uint32(I+H)))
	if z&x != -541165879296 {
		goto i
	}
	if base.B2i32(base.I32_wrap_i64(z) != base.I32_wrap_i64(w))|base.B2i32(y != -541165879296) != 0 {
		f = g
		goto a
	}
d:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	f = base.I64_extend_i32_u(base.B2i32(aA == aB)) | -515396075520
a:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aC-16))) = f
	goto h
i:
	if y == -541165879296 {
		f = g
		goto a
	}
	J = 24
	e = *(*int32)(unsafe.Add(a, uint32(I+J)))
	d = *(*int32)(unsafe.Add(a, uint32(G+J)))
	if e == d {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an != ao {
		f = g
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ap&8 != 0 {
		goto j
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	K = 1024
	L = j & K
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n&K == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n&64 != 0 {
		goto m
	}
	s = aw
n:
	if L != 0 {
		goto o
	}
	if h == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j&64 != 0 {
		goto q
	}
	W = az
r:
	t = W
	u = h - 1
	v = s
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Z = base.B2i32(X == Y)
	if X != Y {
		o = Z
		goto c
	}
	aa = 1
	if u != 0 {
		t = t + 2
		u = u - aa
		v = v + aa
		goto s
	}
	o = Z
c:
	k = o
b:
	if k != 0 {
		goto d
	}
	f = g
	goto a
j:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aq&8 != 0 {
		f = g
		goto a
	}
	goto k
l:
	if L == 0 {
		goto t
	}
	if h == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j&64 != 0 {
		goto v
	}
	P = au
w:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n&64 != 0 {
		goto x
	}
	Q = av
y:
	p = Q
	q = h - 1
	r = P
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	T = base.B2i32(R == S)
	if R != S {
		o = T
		goto c
	}
	U = 1
	if q != 0 {
		p = p + 2
		q = q - U
		r = r + U
		goto z
	}
	o = T
	goto c
t:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n&64 != 0 {
		goto A
	}
	N = ar
B:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j&64 != 0 {
		goto C
	}
	O = as
D:
	m.StepsLeft = c - 1
	at = Fn1011(m, N, O, h<<1)
	a = m.M
	c = m.StepsLeft
	k = base.B2i32(at == 0)
	goto b
A:
	N = e + 8
	goto B
C:
	O = d + 8
	goto D
u:
	k = 1
	goto b
v:
	P = d + 8
	goto w
x:
	Q = e + 8
	goto y
m:
	s = e + 8
	goto n
o:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j&64 != 0 {
		goto E
	}
	V = ax
F:
	m.StepsLeft = c - 1
	ay = Fn1011(m, s, V, h)
	a = m.M
	c = m.StepsLeft
	k = base.B2i32(ay == 0)
	goto b
E:
	V = d + 8
	goto F
p:
	k = 1
	goto b
q:
	W = d + 8
	goto r
}
func Fn8528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, d, aH, aI, O, P, Q, aJ, o, j, aK, R, S, T, p, aL int32
	var aM, v, U, aN, aO, aP, V, w, aQ, q, W, k, aR, l, X, Y int32
	var G, Z, aa, aS, aT, ab, aU, r, ac, aV, ad, H, e, ae, aW, af int32
	var ag, aX, s, n, aY, ah, ai, aj, t, aZ, a0, x, ak, a1, a2, a3 int32
	var al, y, a4, c, a5, a6, am, I, i, a7, a8, an, a9, ba, bb, bc int32
	var f, J, K, ao, bd, g, be, z, u, ap, bf, A, aq, bg, bh, ar int32
	var bi, as, at, L, B, bj, au, av, aw, ax, ay, C, D, az, E, bk int32
	var aA, F, bl, aB, N, aC, bm, bn, aD, aE, aF, bo, h int32
	aG = m.G0
	d = aG - 32
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aH {
		goto n
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aI == 1 {
		goto o
	}
	O = 0
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if P&17 != 0 {
		q = O
		goto b
	}
	Q = l1 + 6
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = base.I32_extend16_s(P)
	if o < 0 {
		goto p
	}
	j = o >> 5
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = o & 2
	if R != 0 {
		goto r
	}
	S = aK
s:
	if j < S {
		goto t
	}
	if j == 2147483647 {
		q = O
		goto b
	}
e:
	v = 0
	U = 1
	m.StepsLeft = b - 1
	aN = Fn8754(m, l1, j+U, -1, U, v, v)
	a = m.M
	b = m.StepsLeft
	if aN == v {
		q = v
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aP&2 != 0 {
		goto u
	}
	V = aO
v:
	w = V
f:
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(w+j<<1))) = uint16(aQ)
	q = w
b:
	m.StepsLeft = b - 1
	W = Fn8593(m, l0, q)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		h = W
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if k == aR {
		goto w
	}
x:
	m.StepsLeft = b - 1
	r = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ac + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(aV+ac<<2))) = r
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	h = -1
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return h
n:
	h = -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 30
	h = -1
	goto a
p:
	j = aJ
	goto q
r:
	S = 29
	goto s
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if R != 0 {
		goto z
	}
	p = T
A:
	if o&8 != 0 {
		goto B
	}
	if o&4 == 0 {
		w = p
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T-4)))
	if aM != 1 {
		goto e
	}
	w = p
	goto f
z:
	p = Q
	goto A
B:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(p+j<<1))))
	if aL != 0 {
		goto e
	}
	q = p
	goto b
u:
	V = Q
	goto v
y:
	ad = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(r))) = 25837860
	H = 0
	m.StepsLeft = b - 1
	e = Fn8750(m, r, l1, H)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ae + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(aW+ae<<(uint(ad)%32)))) = e
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if af&17 != 0 {
		c = H
		goto c
	}
	ag = e + 6
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = base.I32_extend16_s(af)
	if s < 0 {
		goto C
	}
	n = s >> 5
D:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = s & 2
	if ah != 0 {
		goto E
	}
	ai = aY
F:
	if n < ai {
		goto G
	}
	if n == 2147483647 {
		c = H
		goto c
	}
h:
	x = 0
	ak = 1
	m.StepsLeft = b - 1
	a1 = Fn8754(m, e, n+ak, -1, ak, x, x)
	a = m.M
	b = m.StepsLeft
	if a1 == x {
		c = x
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a3&2 != 0 {
		goto H
	}
	al = a2
I:
	y = al
i:
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(y+n<<1))) = uint16(a4)
	c = y
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a5 {
		goto J
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a6 == 1 {
		goto K
	}
	m.StepsLeft = b - 1
	am = Fn8593(m, l0, c)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		h = am
		goto a
	}
	I = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	m.StepsLeft = b - 1
	a8 = Fn8438(m, i, a7+2, I, l2)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto L
	}
M:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = *(*int32)(unsafe.Add(a, uint32(f)+52))
	K = I
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = K + 2
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(K+c))))
	if bd != 0 {
		K = ao
		goto N
	}
	g = (ao - 2) >> 1
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < be {
		goto d
	}
	z = c
	u = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u < 0 {
		goto P
	}
	if u == 0 {
		goto j
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	A = bf
	aq = u - 1
Q:
	if uint32(A&65535) <= 127 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 26
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	m.StepsLeft = b - 1
	Fn8594(m, d+28, l0, d+16, d+12, 1, l2)
	a = m.M
	b = m.StepsLeft
	h = J
	goto a
w:
	if k == 8 {
		goto U
	}
	l = k << 1
V:
	if l <= 0 {
		goto g
	}
	X = l << 2
	if X == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Y = Fn1061(m, X)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto g
	}
	G = Y
X:
	if k <= 0 {
		goto k
	}
	if uint32(k) < uint32(l) {
		goto Y
	}
	Z = l
Z:
	aa = Z << 2
	if aa == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	base.MemoryCopy(m, G, aS, aa)
k:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if aT == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ab == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
l:
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = G
	goto x
U:
	l = 32
	goto V
W:
	G = 25542640
	goto X
Y:
	Z = k
	goto Z
C:
	n = aX
	goto D
E:
	ai = 29
	goto F
G:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ah != 0 {
		goto aa
	}
	t = aj
ab:
	if s&8 != 0 {
		goto ac
	}
	if s&4 == 0 {
		y = t
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aj-4)))
	if a0 != 1 {
		goto h
	}
	y = t
	goto i
aa:
	t = ag
	goto ab
ac:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(t+n<<1))))
	if aZ != 0 {
		goto h
	}
	c = t
	goto c
H:
	al = ag
	goto I
J:
	h = -1
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 30
	h = -1
	goto a
L:
	an = *(*int32)(unsafe.Add(a, uint32(i)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = an + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*uint8)(unsafe.Add(a, uint32(an+a9))) = uint8(I)
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+52))
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+bb))) = uint8(bc)
	goto M
d:
	goto T
j:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ar = 0
	m.StepsLeft = b - 1
	bi = Fn8438(m, f, g+bh+1, ar, l2)
	a = m.M
	b = m.StepsLeft
	if bi == ar {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+52))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < g {
		goto ad
	}
	aD = at
	aE = as
ae:
	aF = g + aE
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aF
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+aD))) = uint8(bo)
	goto d
P:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if ap != 0 {
		A = ap
		aq = u
		goto Q
	}
	goto j
R:
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>3)&8188)+uint32(_consts[91])))
	if int32(uint32(bg)>>(uint(A)%32))&1 != 0 {
		z = z + 2
		u = aq
		goto O
	}
	goto S
ad:
	L = at + as
	if g&1 != 0 {
		goto af
	}
	aw = c
	ax = L
	ay = g
ag:
	if g != 1 {
		goto ah
	}
ai:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = bn
	aE = bm
	goto ae
af:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(B) <= 127 {
		goto aj
	}
ak:
	au = 0
al:
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(au)
	av = 1
	aw = c + 2
	ax = L + av
	ay = g - av
	goto ag
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>3)&8188)+uint32(_consts[91])))
	if int32(uint32(bj)>>(uint(B)%32))&1 != 0 {
		au = B
		goto al
	}
	goto ak
ah:
	C = aw
	D = ax
	az = ay + 2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if uint32(E) <= 127 {
		goto an
	}
ao:
	aA = 0
ap:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aA)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(C+2))))
	if uint32(F) <= 127 {
		goto aq
	}
m:
	aB = 0
ar:
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(aB)
	N = 2
	aC = az - N
	if N < aC {
		C = C + 4
		D = D + N
		az = aC
		goto am
	}
	goto ai
an:
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8188)+uint32(_consts[91])))
	if int32(uint32(bk)>>(uint(E)%32))&1 != 0 {
		aA = E
		goto ap
	}
	goto ao
aq:
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>3)&8188)+uint32(_consts[91])))
	if int32(uint32(bl)>>(uint(F)%32))&1 != 0 {
		aB = F
		goto ar
	}
	goto m
	goto m
}
func Fn8695(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, s, c, h, d, V, W, i, t, u, X, v int32
	var Y, Z, j, w, aa, e, k, f, l, g, x, ab, n, o, ac, y int32
	var z, p, ad, A, ae, af, B, ag, ah, q, C, ai, D, E, aj, F int32
	var G, r, H, ak, I, J, al, K, L, am, N, O, P int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if Q|R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if S&1 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = 0
	m.StepsLeft = b - 1
	Fn8696(m, l0, T, U, s)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c == s {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d != 0 {
		goto e
	}
f:
	if h <= 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W == 0 {
		goto d
	}
	i = 0
	t = h
	u = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(X+i)))
	if v != 0 {
		goto h
	}
	j = t
i:
	w = u + 1
	if w < j {
		i = i + 4
		t = j
		u = w
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return l0
j:
	aa = m.G0
	e = aa - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < k {
		goto k
	}
l:
	m.G0 = e + 16
	goto a
e:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 0 {
		goto j
	}
	goto f
h:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = Z
	goto i
k:
	f = k
	l = k << 2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = f - 1
	x = g << 2
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(x+ab)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ac != 0 {
		goto n
	}
	if o <= 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = ah
	C = o
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai == n {
		goto b
	}
	D = C - 1
	if D != 0 {
		q = q + 4
		C = D
		goto o
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E < f {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(aj+x)))
	G = E - 1
	if uint32(g) < uint32(G) {
		goto p
	}
	O = G
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	if F == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
b:
	if 1 < f {
		f = g
		l = l - 4
		goto m
	}
	goto l
n:
	if o <= 0 {
		goto c
	}
	y = 0
	z = y
	p = y
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(ad+p)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e+4, e)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto b
	}
	B = z + 1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B < ag {
		z = B
		p = p + 4
		goto r
	}
	goto c
p:
	r = l
	H = g
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = ak + r
	J = 4
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I-J))) = al
	K = 1
	L = H + K
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = am - K
	if L < N {
		r = r + J
		H = L
		goto s
	}
	O = N
	goto q
}
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, n, I, as, e, J, K, at, L, N, o, au, av, O, P, p int32
	var w, Q, R, x, y, z, q, S, A, B, T, j, C, U, D, V int32
	var aw, g, ax, E, W, ay, az, X, aA, Y, aB, Z, aC, aD, aa, ab int32
	var ac, f, aE, r, h, aF, ad, ae, af, aG, aH, ag, aI, ah, aJ, ai int32
	var aK, aj, s, ak, k, F, aL, d, aM, aN, c, G, H, t, aO, aP int32
	var aQ, aR, u, v, l, aS, al, aT, am, aU, an, aV, aW, aX, aY, aZ int32
	var ao, a0, ap, a1, aq, i int32
	_, _, _, _ = aG, aO, aW, aX
	ar = m.G0
	n = ar - 16
	m.G0 = n
	I = *(*int32)(unsafe.Add(a, _consts[92]))
	if I == 0 {
		goto l
	}
	e = I
m:
	J = 8637602
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	switch K {
	case 0:
		o = J
		goto d
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
p:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	m.StepsLeft = b - 1
	as = Fn8475(m, n+12)
	a = m.M
	b = m.StepsLeft
	e = as
	goto m
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(w == 0)|base.B2i32(w != Q) != 0 {
		A = w
		B = Q
		goto i
	}
	R = 1
	x = o + R
	y = p + R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if q == 0 {
		A = q
		B = z
		goto i
	}
	S = 1
	if q == z {
		x = x + S
		y = y + S
		goto q
	}
	A = q
	B = z
i:
	if A-B != 0 {
		goto r
	}
s:
	k = l0 + 128
	F = 0
	aL = m.G0
	d = aL + -64
	m.G0 = d
	if l1 == F {
		i = F
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aM {
		i = F
		goto a
	}
	aN = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	m.StepsLeft = b - 1
	Fn9062(m, l1, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn1061(m, 264)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aY&4 == 0 {
		i = c
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = aZ - 4
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		i = c
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = a1 - 4
	if aq == 25542640 {
		i = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	i = c
a:
	m.G0 = d - -64
	m.G0 = n + 16
	m.StepsLeft = b
	return i
v:
	p = e + 19
	goto e
d:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch au {
	case 0:
		p = J
		goto e
	case 1:
		goto v
	case 2:
		goto w
	default:
		goto p
	}
n:
	o = l0 + 111
	goto d
o:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	L = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if L != 0 {
		goto x
	}
	N = 8637602
y:
	o = N
	goto d
x:
	N = L
	goto y
w:
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	O = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if O != 0 {
		goto z
	}
	P = 8637602
A:
	p = P
	goto e
z:
	P = O
	goto A
r:
	if e != l0+92 {
		goto B
	}
C:
	g = l0 + 128
	ax = m.G0
	E = ax + -64
	m.G0 = E
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W == 0 {
		goto D
	}
	switch W - 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	T = l0 + 96
	if K != 2 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = 0
	if base.B2i32(C == U)|base.B2i32(C == 25542640) == U {
		goto G
	}
H:
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = 0
	if base.B2i32(D == V)|base.B2i32(D == 25542640) == V {
		goto I
	}
J:
	if j == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
f:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aw)
	m.StepsLeft = b - 1
	Fn8478(m, T, e+4)
	a = m.M
	b = m.StepsLeft
	goto C
G:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak != 0 {
		goto L
	}
M:
	if s == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto s
b:
	m.G0 = E - -64
	goto K
D:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ay&4 == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	X = az - 4
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aA - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Z = aB - 4
	if Z == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
g:
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto b
k:
	m.StepsLeft = b - 1
	f = Fn8756(m, E, ac, -1)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if r < 0 {
		goto N
	}
	h = r >> 5
O:
	if h != 0 {
		goto P
	}
	ag = r
Q:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	if ag&4 == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = aI - 4
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = aK - 4
	if aj == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto b
E:
	ac = e + 19
	goto k
F:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aa != 0 {
		goto R
	}
	ab = 8637602
S:
	ac = ab
	goto k
R:
	ab = aa
	goto S
N:
	h = aE
	goto O
P:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if r&2 != 0 {
		goto T
	}
	ad = aF
U:
	ae = 0
	if ae < h {
		goto V
	}
	af = ae
W:
	m.StepsLeft = b - 1
	aG = Fn8749(m, g, ad, h>>31&h, af)
	a = m.M
	b = m.StepsLeft
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ag = aH
	goto Q
T:
	ad = f + 6
	goto U
V:
	af = h
	goto W
L:
	m.StepsLeft = b - 1
	Fn8591(m, ak)
	a = m.M
	b = m.StepsLeft
	goto M
t:
	G = 0
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(H)
	t = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = 25862600
	m.StepsLeft = b - 1
	aO = Fn8750(m, c+4, l1, G)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 25863560
	m.StepsLeft = b - 1
	aP = Fn8750(m, c+72, d, G)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = t
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 0
	if k == G {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	u = int32(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	if u < 0 {
		goto X
	}
	v = u >> 5
Y:
	if v == 0 {
		goto c
	}
	l = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if u&1 != 0 {
		goto Z
	}
	if l&1 != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 0 {
		goto aa
	}
	al = l >> 5
ab:
	if v != al {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if u&2 != 0 {
		goto ac
	}
	am = aT
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if l&2 != 0 {
		goto ae
	}
	an = aU
af:
	m.StepsLeft = b - 1
	aV = Fn1011(m, am, an, v<<1)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto c
	}
h:
	m.StepsLeft = b - 1
	aW = Fn8750(m, c+136, k, 0)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	aX = Fn8750(m, c+200, aP, 0)
	a = m.M
	b = m.StepsLeft
	goto u
X:
	v = aR
	goto Y
Z:
	if l&1 == 0 {
		goto h
	}
	goto c
aa:
	al = aS
	goto ab
ac:
	am = c + 78
	goto ad
ae:
	an = l0 + 134
	goto af
}
func Fn9085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, n, I, as, e, J, K, at, L, N, o, au, av, O, P, p int32
	var w, Q, R, x, y, z, q, S, A, B, T, j, C, U, D, V int32
	var aw, g, ax, E, W, ay, az, X, aA, Y, aB, Z, aC, aD, aa, ab int32
	var ac, f, aE, r, h, aF, ad, ae, af, aG, aH, ag, aI, ah, aJ, ai int32
	var aK, aj, s, ak, k, F, aL, d, aM, aN, c, G, H, t, aO, aP int32
	var aQ, aR, u, v, l, aS, al, aT, am, aU, an, aV, aW, aX, aY, aZ int32
	var ao, a0, ap, a1, aq, i int32
	_, _, _, _ = aG, aO, aW, aX
	ar = m.G0
	n = ar - 16
	m.G0 = n
	I = *(*int32)(unsafe.Add(a, _consts[92]))
	if I == 0 {
		goto l
	}
	e = I
m:
	J = 8637602
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	switch K {
	case 0:
		o = J
		goto d
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
p:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	m.StepsLeft = b - 1
	as = Fn8475(m, n+12)
	a = m.M
	b = m.StepsLeft
	e = as
	goto m
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(w == 0)|base.B2i32(w != Q) != 0 {
		A = w
		B = Q
		goto i
	}
	R = 1
	x = o + R
	y = p + R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if q == 0 {
		A = q
		B = z
		goto i
	}
	S = 1
	if q == z {
		x = x + S
		y = y + S
		goto q
	}
	A = q
	B = z
i:
	if A-B != 0 {
		goto r
	}
s:
	k = l0 + 128
	F = 0
	aL = m.G0
	d = aL + -64
	m.G0 = d
	if l1 == F {
		i = F
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aM {
		i = F
		goto a
	}
	aN = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	m.StepsLeft = b - 1
	Fn9062(m, l1, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn1061(m, 264)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aY&4 == 0 {
		i = c
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = aZ - 4
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		i = c
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = a1 - 4
	if aq == 25542640 {
		i = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	i = c
a:
	m.G0 = d - -64
	m.G0 = n + 16
	m.StepsLeft = b
	return i
v:
	p = e + 19
	goto e
d:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch au {
	case 0:
		p = J
		goto e
	case 1:
		goto v
	case 2:
		goto w
	default:
		goto p
	}
n:
	o = l0 + 111
	goto d
o:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	L = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if L != 0 {
		goto x
	}
	N = 8637602
y:
	o = N
	goto d
x:
	N = L
	goto y
w:
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	O = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if O != 0 {
		goto z
	}
	P = 8637602
A:
	p = P
	goto e
z:
	P = O
	goto A
r:
	if e != l0+92 {
		goto B
	}
C:
	g = l0 + 128
	ax = m.G0
	E = ax + -64
	m.G0 = E
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W == 0 {
		goto D
	}
	switch W - 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	T = l0 + 96
	if K != 2 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = 0
	if base.B2i32(C == U)|base.B2i32(C == 25542640) == U {
		goto G
	}
H:
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = 0
	if base.B2i32(D == V)|base.B2i32(D == 25542640) == V {
		goto I
	}
J:
	if j == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
f:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aw)
	m.StepsLeft = b - 1
	Fn8478(m, T, e+4)
	a = m.M
	b = m.StepsLeft
	goto C
G:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak != 0 {
		goto L
	}
M:
	if s == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto s
b:
	m.G0 = E - -64
	goto K
D:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ay&4 == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	X = az - 4
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aA - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Z = aB - 4
	if Z == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
g:
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto b
k:
	m.StepsLeft = b - 1
	f = Fn8756(m, E, ac, -1)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if r < 0 {
		goto N
	}
	h = r >> 5
O:
	if h != 0 {
		goto P
	}
	ag = r
Q:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	if ag&4 == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = aI - 4
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = aK - 4
	if aj == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto b
E:
	ac = e + 19
	goto k
F:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aa != 0 {
		goto R
	}
	ab = 8637602
S:
	ac = ab
	goto k
R:
	ab = aa
	goto S
N:
	h = aE
	goto O
P:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if r&2 != 0 {
		goto T
	}
	ad = aF
U:
	ae = 0
	if ae < h {
		goto V
	}
	af = ae
W:
	m.StepsLeft = b - 1
	aG = Fn8749(m, g, ad, h>>31&h, af)
	a = m.M
	b = m.StepsLeft
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ag = aH
	goto Q
T:
	ad = f + 6
	goto U
V:
	af = h
	goto W
L:
	m.StepsLeft = b - 1
	Fn8591(m, ak)
	a = m.M
	b = m.StepsLeft
	goto M
t:
	G = 0
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(H)
	t = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = 25862600
	m.StepsLeft = b - 1
	aO = Fn8750(m, c+4, l1, G)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = 25863560
	m.StepsLeft = b - 1
	aP = Fn8750(m, c+72, d, G)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = t
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 0
	if k == G {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	u = int32(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	if u < 0 {
		goto X
	}
	v = u >> 5
Y:
	if v == 0 {
		goto c
	}
	l = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if u&1 != 0 {
		goto Z
	}
	if l&1 != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 0 {
		goto aa
	}
	al = l >> 5
ab:
	if v != al {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if u&2 != 0 {
		goto ac
	}
	am = aT
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if l&2 != 0 {
		goto ae
	}
	an = aU
af:
	m.StepsLeft = b - 1
	aV = Fn1011(m, am, an, v<<1)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto c
	}
h:
	m.StepsLeft = b - 1
	aW = Fn8750(m, c+136, k, 0)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	aX = Fn8750(m, c+200, aP, 0)
	a = m.M
	b = m.StepsLeft
	goto u
X:
	v = aR
	goto Y
Z:
	if l&1 == 0 {
		goto h
	}
	goto c
aa:
	al = aS
	goto ab
ac:
	am = c + 78
	goto ad
ae:
	an = l0 + 134
	goto af
}
func Fn9161(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, g, s, h, t, i, u, v, c, w float64
	var x, j, y, A, z float64
	var B, C, D, E, F, G, H int32
	var d, e, f int64
	if l4 != 0 {
		goto b
	}
	k = float64(-6.283185307179586)
c:
	l = base.F64_mul(l3, float64(8.64e+07))
	n = base.F64_ceil(base.F64_mul(l, float64(0.125)))
	if l4 != 0 {
		goto d
	}
	o = base.F64_neg(n)
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	p = m.T0[C].(func(*base.Module, int32, int32) float64)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(D)
	d = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = base.F64_sub(l2, p)
	g = float64(6.283185307179586)
	s = base.F64_div(base.F64_mul(l, base.F64_add(k, base.F64_sub(r, base.F64_mul(base.F64_floor(base.F64_div(r, g)), g)))), g)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(q, base.F64_ceil(s))
	h = s
	t = p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	i = m.T0[F].(func(*base.Module, int32, int32) float64)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = float64(3.141592653589793)
	v = base.F64_add(base.F64_sub(l2, i), u)
	c = float64(6.283185307179586)
	w = float64(-3.141592653589793)
	x = base.F64_add(base.F64_sub(i, t), u)
	j = base.F64_mul(base.F64_add(base.F64_sub(v, base.F64_mul(base.F64_floor(base.F64_div(v, c)), c)), w), base.F64_abs(base.F64_div(h, base.F64_add(base.F64_sub(x, base.F64_mul(base.F64_floor(base.F64_div(x, c)), c)), w))))
	y = base.F64_abs(j)
	if base.F64_gt(y, base.F64_abs(h)) != 0 {
		goto f
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(H)
	f = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	z = base.F64_add(base.F64_ceil(j), A)
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	if base.F64_gt(y, float64(60000)) != 0 {
		h = j
		t = i
		goto e
	}
	m.StepsLeft = b
	return z
b:
	k = float64(0)
	goto c
d:
	o = n
	goto a
f:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(G)
	e = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(o, q)
	goto a
}
func Fn9214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, aa, ab, r, ac, ad, h, y, i, ae, s, d, af, z, A int32
	var B, C, D, E, ag, j, F, k, G, e, ah, t, ai, H, l, I int32
	var aj, u, ak, n, al, am, o, v, J, p, w, f, an, x, g, ao int32
	var K, L, N, ap, O, P, aq, q, ar, as, Q, at, R, au, S, av int32
	var aw, ax, ay, T, az, U, aA, V, aB, aC, W, aD, X, aE, Y int32
	_, _, _ = ag, ap, aq
	Z = m.G0
	c = Z - 208
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aa {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3<<2)+uint32(_consts[93])))
	r = l0 + ab*132
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(r)+196)))
	if uint32(ac) < 32 {
		goto a
	}
	ad = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 25837860
	h = r + 192
	y = 0
	m.StepsLeft = b - 1
	i = Fn8750(m, c+136, h, y)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(h)+72))
	s = int32(*(*int16)(unsafe.Add(a, uint32(h)+68)))
	if s < y {
		goto i
	}
	d = s >> 5
j:
	if d != 0 {
		goto k
	}
l:
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(j)
	F = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	k = c + 4
	m.StepsLeft = b - 1
	Fn8545(m, k, l1, j, j, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = i
	G = c + 200
	e = c + 72
	ah = m.G0
	t = ah - 16
	m.G0 = t
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ai {
		goto b
	}
	if base.B2i32(G == 0)&1|0 != 0 {
		goto c
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	l = base.I32_extend16_s(H)
	I = H & 17
	if I != 0 {
		u = 0
		goto f
	}
	if l&2 != 0 {
		u = c + 14
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	u = aj
f:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l < 0 {
		goto m
	}
	n = l >> 5
n:
	if n != 0 {
		goto o
	}
p:
	if I != 0 {
		o = 0
		goto g
	}
	if l&2 != 0 {
		o = c + 14
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+20))
	o = am
g:
	if n < 2 {
		goto b
	}
	v = 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	p = v + J
	w = int32(*(*uint16)(unsafe.Add(a, uint32(o+v<<(uint(J)%32)))))
	if uint32(w) <= 255 {
		goto r
	}
	O = o + p<<1
	P = w - 256
	m.StepsLeft = b - 1
	aq = Fn8749(m, e, O, 0, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = O
	q = P + p
h:
	if q < n {
		v = q
		goto q
	}
b:
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ar&4 == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = as - 4
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = at - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = au - 4
	if S == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
d:
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	if av <= 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if ax&4 == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = ay - 4
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	U = az - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = aA - 4
	if V == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if aB&4 == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	W = aC - 4
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aD - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Y = aE - 4
	if Y == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 208
	m.StepsLeft = b
	return
i:
	d = ae
	goto j
k:
	af = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if s&2 != 0 {
		goto u
	}
	z = af
v:
	A = d >> 31 & d
	B = d - A
	if d < B {
		goto w
	}
	C = B
x:
	D = 0
	if D <= d {
		goto y
	}
	E = D
z:
	m.StepsLeft = b - 1
	ag = Fn8749(m, i, z, A, E)
	a = m.M
	b = m.StepsLeft
	goto l
u:
	z = r + 262
	goto v
w:
	C = d
	goto x
y:
	E = C
	goto z
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
m:
	n = ak
	goto n
o:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if uint32(j) < uint32(al) {
		goto c
	}
	goto p
r:
	f = *(*int32)(unsafe.Add(a, uint32(G+w<<2)))
	if base.B2i32(f == 0)|base.B2i32(f == e) != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if x < 0 {
		goto A
	}
	g = x >> 5
B:
	if g == 0 {
		q = p
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if x&2 != 0 {
		goto C
	}
	K = ao
D:
	L = 0
	if L < g {
		goto E
	}
	N = L
F:
	m.StepsLeft = b - 1
	ap = Fn8749(m, e, K, g>>31&g, N)
	a = m.M
	b = m.StepsLeft
	q = p
	goto h
A:
	g = an
	goto B
C:
	K = f + 6
	goto D
E:
	N = g
	goto F
s:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(h)+128)))
	m.StepsLeft = b - 1
	Fn9215(m, l0, l3, e, aw)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn9337(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, w, Y, n, x, Z, y, o, z, aa, A, p, B, C, D int64
	var E, F, G, H, q, I, J, K, L, N, O, e, r int64
	var s, ab, ac, ad, f, c, ae, af, j, t, g, ag, u, d, P, Q int32
	var R, S, T, U, V, v, W, k, l, X, ah, ai int32
	var aj float64
	h = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	m.StepsLeft = b - 1
	ad = Fn9533(m, l1)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		m.StepsLeft = b - 1
		aj = Fn9525(m, ai)
		a = m.M
		b = m.StepsLeft
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aj
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+44))
	j = ae + af
	t = c + j
	g = t - 1
	if g < 0 {
		e = h
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(f)+48))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if ag == 1 {
		goto g
	}
	p = base.I64_extend_i32_u(g)
	if g != 0 {
		goto h
	}
	L = h
	N = p
i:
	X = base.I32_wrap_i64(N) - j
	if uint32(X) <= 15 {
		goto j
	}
	O = 0
k:
	e = L*10 + O
a:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ah&1 != 0 {
		goto l
	}
	r = e
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	if uint64(r+2147483648) <= 4294967295 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 5
	m.StepsLeft = b
	return
g:
	u = base.I32_wrap_i64(i)
	if g != 0 {
		goto o
	}
	z = h
	V = g
p:
	v = V - j
	if base.B2i32(v < 0)|base.B2i32(c <= v) != 0 {
		goto q
	}
	aa = int64(*(*int8)(unsafe.Add(a, uint32(v+u))))
	A = aa
r:
	e = A + z*10
	goto a
o:
	d = c - 2
	w = h
	P = t & -2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = d + 1
	if Q < 0 {
		n = 0
		goto b
	}
	if c <= Q {
		n = 0
		goto b
	}
	Y = int64(*(*int8)(unsafe.Add(a, uint32(d+u+1))))
	n = Y
b:
	x = 10
	R = 0
	if base.B2i32(d < R)|base.B2i32(c <= d) == R {
		goto t
	}
	y = 0
u:
	S = 2
	T = d - S
	o = y + (n+w*x)*x
	U = P - S
	if U != 0 {
		d = T
		w = o
		P = U
		goto s
	}
	if t&1 == 0 {
		e = o
		goto a
	}
	z = o
	V = T + j + 1
	goto p
t:
	Z = int64(*(*int8)(unsafe.Add(a, uint32(d+u))))
	y = Z
	goto u
q:
	A = 0
	goto r
h:
	B = 1
	C = p + B
	W = 2
	k = c - W
	D = 0
	E = p
	F = C & 4294967294
	l = c<<(uint(W)%32) - 8
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k+1) <= 15 {
		goto w
	}
	G = 0
x:
	if uint32(k) <= 15 {
		goto y
	}
	H = 0
z:
	q = (D*10+G)*10 + H
	I = 2
	J = E - I
	K = F - I
	if base.B2i32(K == 0) == 0 {
		k = k - 2
		D = q
		E = J
		F = K
		l = l - 8
		goto v
	}
	if C&B == 0 {
		e = q
		goto a
	}
	L = q
	N = J
	goto i
w:
	G = int64(uint64(i)>>(uint(base.I64_extend_i32_u(l+4))%64)) & 15
	goto x
y:
	H = int64(uint64(i)>>(uint(base.I64_extend_i32_u(l))%64)) & 15
	goto z
j:
	O = int64(uint64(i)>>(uint(base.I64_extend_i32_u(X<<2))%64)) & 15
	goto k
l:
	r = 0 - e
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	m.StepsLeft = b
	return
}
func Fn9540(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, g, n, o, p, q, r, s, h, i, j, t, u, v, w int32
	var c, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var k, d, e int32
	var N, O, P, Q, R, S, T, U, V int64
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	N = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = N
	g = 25879776
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+36)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	h = 40
	base.MemoryCopy(m, l0+h, l1+h, int32(69))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = i
	j = 1
	if uint32(i-j) <= uint32(j) {
		goto b
	}
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = P
	u = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = w
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = x
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+152)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = c
	A = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = A
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+164)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = D
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = Q
	*(*uint8)(unsafe.Add(a, uint32(l0)+188)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 25543456
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+188)))
	switch E {
	case 0:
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
	t = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
	goto c
a:
	m.StepsLeft = b
	return l0
d:
	k = 188
	d = l0 + k
	e = l1 + k
	S = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+188)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = F
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+188)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l1)+197))
	*(*int32)(unsafe.Add(a, uint32(l0)+197)) = I
	R = *(*int64)(unsafe.Add(a, uint32(l1)+189))
	*(*int64)(unsafe.Add(a, uint32(l0)+189)) = R
	J = *(*int32)(unsafe.Add(a, uint32(l1)+201))
	*(*int32)(unsafe.Add(a, uint32(l0)+201)) = J
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+205)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+205)) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(l1)+207))
	*(*int32)(unsafe.Add(a, uint32(l0)+207)) = L
	m.StepsLeft = b
	return l0
}
func Fn9582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, ac, ad, ae, af, ag, B, ah, q, r, C, D, s, E int32
	var F, ai, G, aj, ak, H, al, am, an, ao, I, h, J, t, ap, aq int32
	var l, ar, u, as, at, i, g, K, v, L, au, N, av, aw, O, ax int32
	var ay, az, aA, aB, d, aC, P, aD, aE, aF, f, aG, aH, n, w, Q int32
	var o, p, R, S, aI, T, x, U, aJ, y, e, z, aK, aL, V, W int32
	var aM, X, aN, aO, aP, aQ, Y, aR, aS, Z, aa, aT int32
	var aU, A, ab int64
	_, _ = aK, aR
	j = 0
	k = m.G0
	c = k + -64
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32, int32))(m, k+-16, l2, l4)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l4)))
	if j < ae {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B+ah <= ag {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	if B <= 0 {
		goto a
	}
	q = j
	r = j
	C = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if D != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+r)))
	H = ak
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = H
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+44))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32, int32, int32))(m, k+-40, l2, l4)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < an {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ao != 1 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if I != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 0 <= u {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i = l
	g = at + u&2147483647
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if K != 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	O = aw
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = O
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, l2, k+-44, l4)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aA+aB<<2))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto n
	}
	P = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = aU
	aE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aE {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 0 < aF {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f != aG {
		goto q
	}
	if f != 0 {
		goto r
	}
	n = 1024
s:
	if 536870911 < uint32(n) {
		goto t
	}
	w = n << 3
u:
	if w == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Q = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto w
	}
	o = Q
x:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f <= 0 {
		goto d
	}
	R = f << 3
	if R == 0 {
		goto d
	}
	base.MemoryCopy(m, o, p, R)
d:
	S = 0
	if base.B2i32(p == S)|base.B2i32(p == 25542640) == S {
		goto y
	}
	T = f
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	x = T
	U = o
A:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aJ {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	ab = int64(uint64(A) >> 32)
	y = base.I32_wrap_i64(ab)
	if 65536 <= y {
		goto B
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if y < 256 {
		goto C
	}
	m.StepsLeft = b - 1
	aK = Fn8439(m, e, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(A)>>40))), l4)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(e)+52))
	V = z ^ -1
	W = aL
D:
	m.StepsLeft = b - 1
	aM = Fn8438(m, e, W+2, 0, l4)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto E
	}
F:
	Y = U + x<<3
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(Y))) = V
	m.StepsLeft = b - 1
	aR = Fn8440(m, e, base.I32_wrap_i64(A), y, l4)
	a = m.M
	b = m.StepsLeft
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aS + Z
	aa = C + Z
	aT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aa < aT {
		q = q + 2
		r = r + 4
		C = aa
		goto f
	}
	goto a
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(D+q))))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if F <= s {
		goto G
	}
	G = s
H:
	H = G | 1610612736
	goto h
G:
	ai = *(*int32)(unsafe.Add(a, uint32(E)+28))
	G = ai + (s - F)
	goto H
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if !(t < J) {
		aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
		i = h
		g = aq + t - J
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	g = ap + t
	goto c
k:
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = l
	g = as + u
	goto c
l:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	L = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if L <= v {
		goto I
	}
	N = v
J:
	O = N | 1610612736
	goto m
I:
	au = *(*int32)(unsafe.Add(a, uint32(i)+28))
	N = au + (v - L)
	goto J
n:
	m.StepsLeft = b - 1
	aC = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	P = aC
	goto o
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 30
	goto b
q:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = f
	U = aH
	goto A
r:
	n = f << 2
	goto s
t:
	w = -1
	goto u
v:
	o = 25542640
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = aI
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	goto b
C:
	V = z
	W = z
	goto D
E:
	X = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = X + 1
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(X+aN))) = uint8(ab)
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+aP))) = uint8(aQ)
	goto F
}
func Fn9737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, R, c, S, x, y, e, z, q, A, T, B, C, U, r, s int32
	var D, V, E, W, X, F, G, h, Y, Z, d, H, I, J, i, t int32
	var K, u, aa, ab, ac, v, ad, j, k, L, ae, N, l, O, w, af int32
	var n, o, P, p, Q, g int32
	var ag, ah int64
	_ = af
	f = 0
	R = m.G0
	c = R - 48
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if x < f {
		goto e
	}
	y = x >> 5
f:
	if y == 0 {
		goto c
	}
	e = f
	z = f
	q = f
	A = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto h
	}
	switch q {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = b - 1
	Fn9733(m, c+32, c, l0, l2)
	a = m.M
	b = m.StepsLeft
	h = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < Y {
		g = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	I = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if I == 0 {
		goto k
	}
l:
	if 0 <= H {
		e = H
		z = d
		q = Z
		A = I
		goto g
	}
c:
	g = 1
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return g
e:
	y = S
	goto f
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if B < 0 {
		goto m
	}
	C = B >> 5
n:
	if 0 < C {
		goto a
	}
	goto c
m:
	C = T
	goto n
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if F < 0 {
		goto o
	}
	G = F >> 5
p:
	if G <= e {
		goto c
	}
	goto a
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < 0 {
		goto q
	}
	s = r >> 5
r:
	if base.B2i32(uint32(s) <= uint32(e))|base.B2i32(e != s-1) != 0 {
		goto a
	}
	D = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r&2 != 0 {
		goto s
	}
	E = V
t:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e<<(uint(D)%32)+E))))
	if W != 39 {
		goto a
	}
	g = D
	goto b
q:
	s = U
	goto r
s:
	E = l0 + 6
	goto t
o:
	G = X
	goto p
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if J == 0 {
		goto u
	}
	u = J
v:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, u, d)
	a = m.M
	b = m.StepsLeft
	Q = ac
w:
	if Q == 0 {
		g = h
		goto b
	}
	goto l
x:
	if 1114111 < d {
		g = h
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if d < ad {
		p = 0
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = j - 1
	L = 2
	if base.B2i32(j == L)|base.B2i32(j < L) != 0 {
		p = k
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v+j<<2-8)))
	if ae <= d {
		p = k
		goto d
	}
	N = 0
	l = int32(uint32(k) >> 1)
	O = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v+l<<2)))
	af = base.B2i32(d < w)
	if d < w {
		goto z
	}
	n = l
A:
	if d < w {
		goto B
	}
	o = O
C:
	P = int32(uint32(n+o) >> 1)
	if n != P {
		N = n
		l = P
		O = o
		goto y
	}
	p = o
d:
	Q = p & 1
	goto w
u:
	i = l1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if t == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if K == 0 {
		i = t + 4
		goto D
	}
	u = K
	goto v
z:
	n = N
	goto A
B:
	o = l
	goto C
}
func Fn9827(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, b, J, h, f, w, g, K, x, y, L, i, N, j, k, e int32
	var z, l, A, O, B, C, P, Q, n, D, o, E, R, F, p, q int32
	var S, r, s, T, t, G, u, H, U, I, v int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if h < 0 {
		goto e
	}
	f = h >> 5
f:
	if d == f {
		goto g
	}
	if uint32(f) <= uint32(d) {
		goto a
	}
	w = d << 1
	g = b + 6
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = h & 2
	if x != 0 {
		goto h
	}
	y = K
i:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(w+y))))
	if L == 39 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x != 0 {
		goto k
	}
	t = T
l:
	G = t + w
	u = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if u&63488 != 55296 {
		goto a
	}
	if u&1024 == 0 {
		goto m
	}
	if d <= 0 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G-2))))
	if base.B2i32(I&64512 != 55296)|base.B2i32(uint32(u+I<<10-56613888) <= 65535) != 0 {
		goto a
	}
	v = 2
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = v + d
	m.StepsLeft = c
	return
e:
	f = J
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65799
	m.StepsLeft = c
	return
a:
	v = 1
	goto c
h:
	y = g
	goto i
j:
	i = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = i
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if j < 0 {
		goto n
	}
	k = j >> 5
o:
	if k != i {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65799
	m.StepsLeft = c
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = e + 1
	m.StepsLeft = c
	return
n:
	k = N
	goto o
p:
	e = i
	z = j
	l = k
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l) <= uint32(e) {
		goto b
	}
	A = e << 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = z & 2
	if B != 0 {
		goto t
	}
	C = O
u:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(A+C))))
	if P == 39 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B != 0 {
		goto v
	}
	n = Q
w:
	D = A + n
	o = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if o&63488 != 55296 {
		goto b
	}
	if o&1024 == 0 {
		goto x
	}
	if e <= 0 {
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D-2))))
	if base.B2i32(F&64512 != 55296)|base.B2i32(uint32(o+F<<10-56613888) <= 65535) != 0 {
		goto b
	}
	p = 2
d:
	q = p + e
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = q
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if r < 0 {
		goto y
	}
	s = r >> 5
z:
	if q != s {
		e = q
		z = r
		l = s
		goto s
	}
	goto q
b:
	p = 1
	goto d
t:
	C = g
	goto u
v:
	n = g
	goto w
x:
	E = e + 1
	if E == l {
		goto b
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(n+E<<1))))
	if R&64512 != 56320 {
		goto b
	}
	p = 2
	goto d
y:
	s = S
	goto z
k:
	t = g
	goto l
m:
	H = d + 1
	if H == f {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(t+H<<1))))
	if U&64512 != 56320 {
		goto a
	}
	v = 2
	goto c
}
func Fn9959(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aU, d, e, aV, J, g, q, K, h, aW, k, L, t, aa, aX int32
	var ab, aY, aZ, N, a0, a1, a2, a3, a4, ac, ad, a5, a6, a7, a8, ae int32
	var a9, ba, bb, l, c, O, i, bc, af, n, P, u, ag, bd, ah, be int32
	var bf, Q, bg, bh, bi, bj, bk, ai, aj, bl, bm, bn, bo, ak, bp, bq int32
	var br, al, bs, x, bt, R, bu, r, S, j, bv, o, T, v, am, bw int32
	var an, bx, by, U, bz, bA, bB, bC, bD, ao, ap, bE, bF, bG, bH, aq int32
	var bI, bJ, p, bK, y, w, ar, bL, z, as, bM, bN, at, bO, au, av int32
	var V, A, bP, aw, ax, ay, az, aA, B, C, aB, D, bQ, aC, E, bR int32
	var aD, W, aE, bS, bT, aF, aG, aH, bU, bV, X, bW, f, bX, aI, bY int32
	var bZ, b0, aJ, aK, F, b1, aL, Y, aM, G, aN, b2, b3, b4, aO, aP int32
	var H, b5, aQ, Z, aR, I, aS, aT, b6, b7 int32
	_, _, _, _, _, _ = a0, a3, bg, bj, bz, bC
	s = 0
	aU = m.G0
	d = aU - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 12
	m.StepsLeft = b - 1
	e = Fn8848(m, s, s, 8447443, 2, l2)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s < aV {
		goto d
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 33
	g = d + 24
	q = 8579067
	K = m.G0
	h = K + -64
	m.G0 = h
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J < aW {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn1018(m, q)
	a = m.M
	b = m.StepsLeft
	if k <= 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aa = L + t
	if aa == q {
		goto n
	}
	if base.B2i32(uint32(q) < uint32(L))|base.B2i32(uint32(aa) <= uint32(q)) != 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k < aZ-t {
		goto j
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K + -47
	m.StepsLeft = b - 1
	a0 = Fn8440(m, K+-56, q, k, l2)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	a3 = Fn8440(m, g, a1, a2, l2)
	a = m.M
	b = m.StepsLeft
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if a4 == N {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ac == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = h - -64
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bb {
	case 0:
		l = 8637602
		goto f
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if e == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aP != 0 {
		goto q
	}
r:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = 0
	if base.B2i32(Z == aR)|base.B2i32(Z == 25542640) == aR {
		goto s
	}
t:
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = 0
	if base.B2i32(I == 25542640)|base.B2i32(I == aS)|base.B2i32(I == e+20) == aS {
		goto u
	}
v:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aT
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(b6 != 19700503) != 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if b7 != 19641227 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = d + 80
	m.StepsLeft = b
	return
n:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(aX-t <= k) {
		ab = k + t
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = ab
		aY = 0
		*(*uint8)(unsafe.Add(a, uint32(ab+L))) = uint8(aY)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto b
j:
	ad = 0
	m.StepsLeft = b - 1
	a5 = Fn8438(m, g, k+t+1, ad, l2)
	a = m.M
	b = m.StepsLeft
	if a5 == ad {
		goto b
	}
	if k != 0 {
		goto w
	}
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ae = a8 + k
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ae
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(a9+ae))) = uint8(ba)
	goto b
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, a6+a7, q, k)
	goto x
f:
	c = d + 24
	O = m.G0
	i = O + -64
	m.G0 = i
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bc {
		goto a
	}
	if l|0 != 0 {
		goto y
	}
	af = 0
z:
	if af == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	n = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	if n <= 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ag = P + u
	if ag == l {
		goto B
	}
	if base.B2i32(uint32(l) < uint32(P))|base.B2i32(uint32(ag) <= uint32(l)) != 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n < bf-u {
		goto k
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O + -47
	m.StepsLeft = b - 1
	bg = Fn8440(m, O+-56, l, n, l2)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	bj = Fn8440(m, c, bh, bi, l2)
	a = m.M
	b = m.StepsLeft
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bk == Q {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ai == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = i - -64
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < br {
		goto h
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	x = Fn8849(m, e, bs, d+20, d+16)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if al < bt {
		goto h
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = R
	bu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(R)
	r = 8579060
	S = m.G0
	j = S + -64
	m.G0 = j
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R < bv {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn1018(m, r)
	a = m.M
	b = m.StepsLeft
	if o <= 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	am = T + v
	if am == r {
		goto C
	}
	if base.B2i32(uint32(r) < uint32(T))|base.B2i32(uint32(am) <= uint32(r)) != 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < by-v {
		goto l
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S + -47
	m.StepsLeft = b - 1
	bz = Fn8440(m, S+-56, r, o, l2)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+60))
	m.StepsLeft = b - 1
	bC = Fn8440(m, c, bA, bB, l2)
	a = m.M
	b = m.StepsLeft
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bD == U {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ao == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = j - -64
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bK {
		goto i
	}
	y = x
	w = p
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w < 0 {
		goto E
	}
	if w == 0 {
		goto m
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	z = bL
	as = w - 1
F:
	if uint32(z&65535) <= 127 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 26
I:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bV {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25892964
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = m.G0
	f = bW - 144
	m.G0 = f
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bX {
		goto e
	}
	if X == 0 {
		goto J
	}
	aI = f + 32
	base.MemoryFill(m, aI, int32(0), int32(112))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bY != 0 {
		goto K
	}
	aJ = e
L:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, aJ, f+12, d+8, l2)
	a = m.M
	b = m.StepsLeft
M:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aK != 0 {
		goto N
	}
O:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+40))
	aM = 0
	if base.B2i32(Y == aM)|base.B2i32(Y == 25542640) == aM {
		goto P
	}
Q:
	G = *(*int32)(unsafe.Add(a, uint32(f)+48))
	aN = 0
	if base.B2i32(G == 25542640)|base.B2i32(G == aN)|base.B2i32(G == f+52) == aN {
		goto R
	}
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if b2 != 19700503 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if b3 != 19641227 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, f+32)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = f + 144
h:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if b4 == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aO == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto d
o:
	l = l1 + 5
	goto f
p:
	l = l1 + 5
	goto f
y:
	af = 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
B:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(bd-u <= n) {
		ah = n + u
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
		be = 0
		*(*uint8)(unsafe.Add(a, uint32(ah+P))) = uint8(be)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto a
k:
	aj = 0
	m.StepsLeft = b - 1
	bl = Fn8438(m, c, n+u+1, aj, l2)
	a = m.M
	b = m.StepsLeft
	if bl == aj {
		goto a
	}
	if n != 0 {
		goto T
	}
U:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ak = bo + n
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ak
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(bp+ak))) = uint8(bq)
	goto a
T:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, bm+bn, l, n)
	goto U
C:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(bw-v <= o) {
		an = o + v
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = an
		bx = 0
		*(*uint8)(unsafe.Add(a, uint32(an+T))) = uint8(bx)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto c
l:
	ap = 0
	m.StepsLeft = b - 1
	bE = Fn8438(m, c, o+v+1, ap, l2)
	a = m.M
	b = m.StepsLeft
	if bE == ap {
		goto c
	}
	if o != 0 {
		goto V
	}
W:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aq = bH + o
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aq
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(bI+aq))) = uint8(bJ)
	goto c
V:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, bF+bG, r, o)
	goto W
i:
	goto I
m:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	at = 0
	m.StepsLeft = b - 1
	bO = Fn8438(m, c, p+bN+1, at, l2)
	a = m.M
	b = m.StepsLeft
	if bO == at {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+52))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < p {
		goto X
	}
	aF = av
	aG = au
Y:
	aH = p + aG
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+aF))) = uint8(bU)
	goto i
E:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if ar != 0 {
		z = ar
		as = w
		goto F
	}
	goto m
G:
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>3)&8188)+uint32(_consts[91])))
	if int32(uint32(bM)>>(uint(z)%32))&1 != 0 {
		y = y + 2
		w = as
		goto D
	}
	goto H
X:
	V = av + au
	if p&1 != 0 {
		goto Z
	}
	ay = x
	az = V
	aA = p
aa:
	if p != 1 {
		goto ab
	}
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = bT
	aG = bS
	goto Y
Z:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32(A) <= 127 {
		goto ad
	}
ae:
	aw = 0
af:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aw)
	ax = 1
	ay = x + 2
	az = V + ax
	aA = p - ax
	goto aa
ad:
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>3)&8188)+uint32(_consts[91])))
	if int32(uint32(bP)>>(uint(A)%32))&1 != 0 {
		aw = A
		goto af
	}
	goto ae
ab:
	B = ay
	C = az
	aB = aA + 2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if uint32(D) <= 127 {
		goto ah
	}
ai:
	aC = 0
aj:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aC)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(B+2))))
	if uint32(E) <= 127 {
		goto ak
	}
al:
	aD = 0
am:
	*(*uint8)(unsafe.Add(a, uint32(C+1))) = uint8(aD)
	W = 2
	aE = aB - W
	if W < aE {
		B = B + 4
		C = C + W
		aB = aE
		goto ag
	}
	goto ac
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>3)&8188)+uint32(_consts[91])))
	if int32(uint32(bQ)>>(uint(D)%32))&1 != 0 {
		aC = D
		goto aj
	}
	goto ai
ak:
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8188)+uint32(_consts[91])))
	if int32(uint32(bR)>>(uint(E)%32))&1 != 0 {
		aD = E
		goto am
	}
	goto al
J:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
K:
	m.StepsLeft = b - 1
	bZ = Fn8850(m, e, X, aI, l2)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b0 {
		goto M
	}
	aJ = bZ
	goto L
N:
	F = aK
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(F)+64))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = b1 - 1
	aL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aL != 0 {
		F = aL
		goto an
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto S
q:
	H = aP
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+64))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = b5 - 1
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aQ != 0 {
		H = aQ
		goto ao
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn10022(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, U, d, q, r, s, j, V, W, i, z, t, A, X, Y, c int32
	var e, Z, aa, ab, ac, ad, ae, af, ag, ah, B, u, C, D, E, F int32
	var G, H, k, v, I, J, f, l, ai, aj, K, L, n, o, N, ak int32
	var al, am, an, ao, g int32
	var w, p, O, P, Q, R, S, ap, x, T, y float64
	h = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if q == h {
		g = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	w = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_gt(w, l1) == 0 {
		goto e
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(s)+12))
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	K = V
	T = w
	L = W
g:
	n = L
	o = K
	y = T
	N = 1
h:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+68))
	al = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if ak != al {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+72))
	an = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if am != an {
		goto c
	}
	if N == 0 {
		g = h
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn10022(m, l0, y, 0, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	g = ao
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
i:
	i = *(*int32)(unsafe.Add(a, uint32(r+j<<2-4)))
	p = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_eq(p, l1) != 0 {
		goto j
	}
	z = 0
k:
	if z != 0 {
		l = i
		x = p
		goto d
	}
	if base.F64_ge(l1, p) != 0 {
		goto l
	}
	if uint32(j) < 3 {
		l = i
		x = p
		goto d
	}
	E = j<<2 + r
	F = *(*int32)(unsafe.Add(a, uint32(E-8)))
	R = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(R, l1) != 0 {
		f = i
		goto b
	}
	G = base.B2i32(l2 == 0)
	if G&base.F64_eq(l1, R) != 0 {
		f = i
		goto b
	}
	H = j - 1
	k = F
	v = E - 12
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = H - 1
	if I < 2 {
		f = k
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	S = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(S, l1) != 0 {
		f = k
		goto b
	}
	if G&base.F64_eq(l1, S) == 0 {
		H = I
		k = J
		v = v - 4
		goto m
	}
	f = k
b:
	ap = *(*float64)(unsafe.Add(a, uint32(f)))
	l = f
	x = ap
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	K = ai
	T = x
	L = aj
	goto g
e:
	j = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(l2 == 0)|base.F64_ne(l1, w) != 0 {
		goto i
	}
	goto f
j:
	z = l2
	goto k
n:
	g = h
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		g = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+12))
	X = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if X <= 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	c = Y
p:
	e = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, c, l1, Z, aa, l2, d+8)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(c)+68))
	af = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	m.StepsLeft = b - 1
	B = m.T0[ah].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, e, l1, ae, af, l2, d)
	a = m.M
	b = m.StepsLeft
	if ad|B == 0 {
		goto n
	}
	O = *(*float64)(unsafe.Add(a, uint32(d)+8))
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	u = base.B2i32(B == 0) | base.F64_lt(O, P)
	if u != 0 {
		goto q
	}
	C = e
r:
	if u != 0 {
		goto s
	}
	Q = P
t:
	if u != 0 {
		goto u
	}
	D = c
v:
	n = D
	o = C
	y = Q
	N = 0
	goto h
o:
	c = 0
	goto p
q:
	C = c
	goto r
s:
	Q = O
	goto t
u:
	D = e
	goto v
c:
	*(*float64)(unsafe.Add(a, uint32(l3))) = y
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	g = 1
	goto a
}
func Fn10083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aa, b, ab, ac, ad, ae, y, af, z, ag, A, ah, f, ai, d, aj int32
	var B, ak, l, al, s, C, D, am, t, E, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, h, ay, F, az, n, aA, g, o, G, aB, aC int32
	var aD, aE, i, H, u, I, J, aF, aG, K, L, p, v, N, O, w int32
	var P, q, aH, Q, R, j, r, S, aI, T, aJ, aK, aL, aM, U, aN int32
	var aO, aP, e, aQ, aR, V, W, aS, X, aT, Y, Z int32
	var k, x, aU, aV int64
	var aW float64
	_, _ = aP, aQ
	aa = m.G0
	b = aa - 384
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ab {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ac == 0 {
		goto i
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(f)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25887292
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(f)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+360)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+376)) = uint16(f)
	ai = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+378)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 168
	d = b + 304
	if d != l1 {
		goto j
	}
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = b + 16
	m.StepsLeft = c - 1
	Fn9548(m, ax+752, h, l4)
	a = m.M
	c = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ay {
		goto b
	}
	F = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	n = 0
	aA = m.G0
	g = aA - 32
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if o == -1 {
		j = n
		goto c
	}
	if 14 <= uint32(o) {
		goto l
	}
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = aV
	m.StepsLeft = c - 1
	aB = Fn9495(m, h, g, 0)
	a = m.M
	c = m.StepsLeft
	if aB != 0 {
		goto m
	}
	if o != 1 {
		j = n
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if aE != 0 {
		j = n
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if H <= 0 {
		q = i
		goto e
	}
	u = H + i
	I = i + 1
	if I < u {
		goto n
	}
	J = I
o:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aG != 0 {
		goto p
	}
	K = b + 104
q:
	L = 0
	p = i
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(p+K))))
	switch v - 32 {
	case 0, 6:
		w = 1
		goto f
	default:
	}
	N = base.B2i32(v == 34)
	if v == 34 {
		w = N
		goto f
	}
	O = 1
	if (L^O)&O == 0 {
		q = p
		goto e
	}
	w = N
f:
	P = p + 1
	if P < u {
		L = w
		p = P
		goto r
	}
	q = J
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q - i
	aH = *(*int32)(unsafe.Add(a, uint32(h)+128))
	Q = q - aH
	R = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = Q
	j = R
c:
	m.G0 = g + 32
	if F < 0 {
		goto t
	}
	r = F >> 5
u:
	S = 0
	if base.B2i32(r == S)|base.B2i32(j == S) != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aI == -1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = r + T
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aJ + r
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25837912
	aK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aM != 0 {
		goto v
	}
	U = b + 24
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aO = *(*int32)(unsafe.Add(a, uint32(b+8)+4))
	m.StepsLeft = c - 1
	aP = Fn8749(m, aO, aK<<1+U, 0, aN)
	a = m.M
	c = m.StepsLeft
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 25887292
	m.StepsLeft = c - 1
	aQ = Fn9506(m, b+368)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = 25882208
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+344)))
	if aR == 1 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25879664
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if aS == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if X == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, X)
	a = m.M
	c = m.StepsLeft
g:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aT != 1 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y != 25542640 {
		goto z
	}
A:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if Z == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, Z)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b + 384
	m.StepsLeft = c
	return l2
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ad&4 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	y = ae - 4
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	z = af - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	A = ag - 4
	if A == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, A)
	a = m.M
	c = m.StepsLeft
d:
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	goto a
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if aj == 1 {
		goto B
	}
C:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = x
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if al == 1 {
		goto D
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aU
h:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	aW = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aW
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aw
	goto k
B:
	B = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if B != 25542640 {
		goto E
	}
F:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(ak)
	goto C
E:
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
	goto F
D:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto G
	}
	t = l
	E = f
H:
	if t == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	base.MemoryCopy(m, E, an, t)
	goto h
G:
	C = 1
	m.StepsLeft = c - 1
	D = Fn1063(m, C, s)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = D
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = am
	E = D
	goto H
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = n
	goto c
m:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = aD
	R = 1
	goto s
n:
	J = u
	goto o
p:
	K = aF
	goto q
t:
	r = az
	goto u
v:
	U = aL
	goto w
x:
	V = *(*int32)(unsafe.Add(a, uint32(e)+336))
	if V != 25542640 {
		goto I
	}
J:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+344)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = W
	goto y
I:
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
	goto J
z:
	m.StepsLeft = c - 1
	Fn1062(m, Y)
	a = m.M
	c = m.StepsLeft
	goto A
}
func Fn10306(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, c, d, e, p, q, r, s, i, j, t, G, u, v, H int32
	var I, w, k, J, K, f, x, g, y, z, l, n, A, L, B, C int32
	var N, O, o, D, P, h int32
	E = l3
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < F {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q <= c {
		goto e
	}
f:
	if 32767 < c {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	w = H
	k = I
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = k + 1
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(J+k<<3))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < K {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x <= g {
		goto i
	}
	o = g
	D = f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = o + 1
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	h = P + o<<4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(h))) = 13
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	e = Fn1061(m, 80)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
		*(*int32)(unsafe.Add(a, uint32(l4))) = 7
		m.StepsLeft = b
		return
	}
	p = 8
	base.MemoryFill(m, e+p, int32(0), int32(72))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	w = e
	k = c
	goto h
e:
	if c <= 0 {
		goto c
	}
	r = c << 4
	if r == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	s = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto c
	}
	i = s
l:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = q << 3
	if t != 0 {
		goto m
	}
n:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	u = 0
	if base.B2i32(G == u)|base.B2i32(j == 25542640) == u {
		goto o
	}
p:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c << (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	goto f
k:
	i = 25542640
	goto l
m:
	base.MemoryCopy(m, i, j, t)
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto p
i:
	if g <= 0 {
		goto b
	}
	y = g << 5
	if y == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	z = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto b
	}
	l = z
r:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	A = x << 4
	if A != 0 {
		goto s
	}
t:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	B = 0
	if base.B2i32(L == B)|base.B2i32(n == 25542640) == B {
		goto u
	}
v:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g << (uint(C) % 32)
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	N = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	o = O
	D = N
	goto j
q:
	l = 25542640
	goto r
s:
	base.MemoryCopy(m, l, n, A)
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn10323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, an, ao, v, ap, w, aq, x, L, ar, y, h, i, as, N int32
	var j, at, O, P, Q, d, z, A, R, au, S, av, k, aw, l, T int32
	var U, ax, ay, V, W, e, az, X, Y, aA, Z, f, n, aB, B, C int32
	var aC, D, g, E, aD, aa, c, ab, ac, o, F, ad, G, aE, aF, aG int32
	var aH, H, aI, p, q, ae, aJ, r, af, ag, I, aK, s, t, ah, u int32
	var ai, J, aj, K, aL, ak, aM, aN int32
	_ = aK
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+28))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto g
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(ao) < 32 {
		Z = 0
		goto e
	}
	v = l0 + 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	w = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = aq - x
	ar = *(*int32)(unsafe.Add(a, uint32(v)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if y < w {
		goto h
	}
	h = y >> 5
i:
	if L < h {
		goto j
	}
	i = h
k:
	if i <= 0 {
		e = w
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if y&2 != 0 {
		goto l
	}
	N = as
m:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	P = base.I32_extend16_s(O)
	if P < 0 {
		goto n
	}
	Q = P >> 5
o:
	d = w
	z = N
	A = x << 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 65535
	if uint32(d+x) < uint32(Q) {
		goto q
	}
	k = R
r:
	if uint32(d) < uint32(h) {
		goto s
	}
	l = R
t:
	T = 0
	if base.B2i32(ap == T)|base.B2i32(k == l) == T {
		goto u
	}
	if k != l {
		e = d
		goto b
	}
v:
	V = 2
	W = d + 1
	if i != W {
		d = W
		z = z + V
		A = A + V
		goto p
	}
	e = i
b:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if X < 0 {
		goto w
	}
	Y = X >> 5
x:
	if e != Y {
		Z = e
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aA + e
y:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
g:
	ak = 0
z:
	m.StepsLeft = b
	return ak
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if B < 0 {
		goto A
	}
	C = B >> 5
B:
	if uint32(C) <= uint32(f) {
		c = 65535
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if B&2 != 0 {
		goto C
	}
	D = aC
D:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(D+f<<1))))
	if g&64512 != 55296 {
		goto f
	}
	E = f + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aD <= E {
		goto f
	}
	if E == C {
		c = g
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(D+E<<1))))
	if aa&64512 != 56320 {
		c = g
		goto a
	}
	c = g<<10 + aa - 56613888
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if ac == 0 {
		goto E
	}
	G = ac
F:
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, G, c)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = aG
	J = aH
G:
	if ai == 0 {
		K = J
		goto c
	}
	if uint32(c) < 65536 {
		goto H
	}
	aj = 2
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J + aj
	goto y
h:
	h = ar
	goto i
j:
	i = L
	goto k
l:
	N = l0 + 10
	goto m
n:
	Q = at
	goto o
q:
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if O&2 != 0 {
		goto J
	}
	S = au
K:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(S+A))))
	k = av
	goto r
J:
	S = j + 6
	goto K
s:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	l = aw
	goto t
u:
	U = 1
	m.StepsLeft = b - 1
	ax = Fn8555(m, k, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn8555(m, l, U)
	a = m.M
	b = m.StepsLeft
	if ax == ay {
		goto v
	}
	e = d
	goto b
w:
	Y = az
	goto x
c:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = base.B2i32(Z == aL-K)
	goto z
A:
	C = aB
	goto B
f:
	if g&63488 == 55296 {
		K = f
		goto c
	}
	c = g
	goto a
C:
	D = n + 6
	goto D
L:
	if 1114111 < c {
		K = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if c < aI {
		u = 0
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = p - 1
	ae = 2
	if base.B2i32(p == ae)|base.B2i32(p < ae) != 0 {
		u = q
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(H+p<<2-8)))
	if aJ <= c {
		u = q
		goto d
	}
	r = int32(uint32(q) >> 1)
	af = 0
	ag = q
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+r<<2)))
	aK = base.B2i32(c < I)
	if c < I {
		goto N
	}
	s = r
O:
	if c < I {
		goto P
	}
	t = ag
Q:
	ah = int32(uint32(s+t) >> 1)
	if s != ah {
		r = ah
		af = s
		ag = t
		goto M
	}
	u = t
d:
	ai = u & 1
	J = f
	goto G
E:
	o = ab
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if F == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if ad == 0 {
		o = F + 4
		goto R
	}
	G = ad
	goto F
N:
	s = af
	goto O
P:
	t = r
	goto Q
H:
	aj = 1
	goto I
}
func Fn10427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ak, G, al, am, an, ao, ap, h, aq, ar, as, at, i, au, av int32
	var aw, ax, ay, az, aA, aB, H, aC, I, aD, j, k, aE, l, J, aF int32
	var K, aG, L, N, n, o, p, O, P, Q, q, R, r, S, aH, T int32
	var aI, s, t, aJ, u, U, aK, V, aL, W, X, v, w, x, Y, Z int32
	var aa, y, ab, z, ac, aM, aN, ad, ae, e, aO, aP, af, ag, f, A int32
	var ah, ai, B, C, D, g, aj, E, F, c int32
	d = 0
	if l0 != l1 {
		goto g
	}
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if aA != aB {
		c = d
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	if H&1 != 0 {
		goto i
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
	if I&1 != 0 {
		c = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	j = base.I32_extend16_s(H)
	if j < 0 {
		goto j
	}
	k = j >> 5
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	l = base.I32_extend16_s(I)
	if l < 0 {
		goto l
	}
	J = l >> 5
m:
	if k != J {
		c = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j&2 != 0 {
		goto n
	}
	K = aF
o:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if l&2 != 0 {
		goto p
	}
	L = aG
q:
	N = k << 1
	n = 0
	if N == n {
		r = n
		goto d
	}
	o = K
	p = L
	O = N
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if P == Q {
		goto s
	}
	r = P - Q
d:
	if r != 0 {
		c = d
		goto a
	}
t:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+164)))
	if S&1 != 0 {
		goto u
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+164)))
	if T&1 != 0 {
		c = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	s = base.I32_extend16_s(S)
	if s < 0 {
		goto v
	}
	t = s >> 5
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	u = base.I32_extend16_s(T)
	if u < 0 {
		goto x
	}
	U = u >> 5
y:
	if t != U {
		c = d
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if s&2 != 0 {
		goto z
	}
	V = aK
A:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if u&2 != 0 {
		goto B
	}
	W = aL
C:
	X = t << 1
	v = 0
	if X == v {
		z = v
		goto e
	}
	w = V
	x = W
	Y = X
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Z == aa {
		goto E
	}
	z = Z - aa
e:
	if z != 0 {
		c = d
		goto a
	}
F:
	ac = 8637602
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+236)))
	switch aM {
	case 0:
		e = ac
		goto b
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
I:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return c
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = 4
	al = *(*int32)(unsafe.Add(a, uint32(ak-G)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(an-G)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if am != ap {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if h == 0 {
		c = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i == 0 {
		c = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, au)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		c = d
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ay != az {
		c = d
		goto a
	}
	goto h
i:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	if aC&1 != 0 {
		goto t
	}
	c = d
	goto a
j:
	k = aD
	goto k
l:
	J = aE
	goto m
n:
	K = l0 + 102
	goto o
p:
	L = l1 + 102
	goto q
s:
	q = 1
	R = O - q
	if R != 0 {
		o = o + q
		p = p + q
		O = R
		goto r
	}
	r = n
	goto d
u:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+164)))
	if aH&1 != 0 {
		goto F
	}
	c = d
	goto a
v:
	t = aI
	goto w
x:
	U = aJ
	goto y
z:
	V = l0 + 166
	goto A
B:
	W = l1 + 166
	goto C
E:
	y = 1
	ab = Y - y
	if ab != 0 {
		w = w + y
		x = x + y
		Y = ab
		goto D
	}
	z = v
	goto e
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(A == 0)|base.B2i32(A != ah) != 0 {
		E = A
		F = ah
		goto f
	}
	ai = 1
	B = e + ai
	C = f + ai
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if g == 0 {
		E = g
		F = D
		goto f
	}
	aj = 1
	if g == D {
		B = B + aj
		C = C + aj
		goto J
	}
	E = g
	F = D
f:
	c = base.B2i32(E-F == 0)
	goto a
K:
	f = l0 + 251
	goto c
b:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	switch aO {
	case 0:
		f = ac
		goto c
	case 1:
		goto K
	case 2:
		goto L
	default:
		goto I
	}
G:
	e = l1 + 251
	goto b
H:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if ad != 0 {
		goto M
	}
	ae = 8637602
N:
	e = ae
	goto b
M:
	ae = ad
	goto N
L:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	af = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if af != 0 {
		goto O
	}
	ag = 8637602
P:
	f = ag
	goto c
O:
	ag = af
	goto P
}
func Fn10533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, az, aA, O, n, aB, o, P, aC, f, u, d, aD, aE, aF, v int32
	var Q, aG, w, x, R, S, T, U, V, W, y, g, z, X, aH, A int32
	var B, Y, Z, h, p, aI, C, aa, k, ab, q, aJ, D, ac, aK, E int32
	var ad, aL, ae, r, af, ag, ah, c, ai, aj, F, ak, i, al, e, am int32
	var aM, an, aN, ao, G, ap, aq, H, ar, l, I, J, as, K, L, at int32
	var aO, aP, au, av, aw, s, aQ, ax, N, ay, aR, j int32
	_ = aH
	t = 0
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < az {
		j = t
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if aA == 0 {
		j = t
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	n = base.I32_extend16_s(O)
	if O&17 != 0 {
		o = 0
		goto f
	}
	if n&2 != 0 {
		o = l1 + 6
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = aB
f:
	P = -2
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n < 0 {
		goto k
	}
	f = n >> 5
l:
	if f <= 0 {
		h = P
		goto b
	}
	u = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if uint32(d) <= 255 {
		goto n
	}
	if uint32(d) < 8206 {
		goto g
	}
	if uint32(d) <= 12336 {
		goto o
	}
	if 264 < uint32((d+706)&65535) {
		goto g
	}
	v = base.B2i32(uint32((d+443)&65535) < 65275)
h:
	if v != 0 {
		h = P
		goto b
	}
g:
	Q = u + 2
	if uint32(Q) < uint32(o+f<<1) {
		u = Q
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto p
	}
	w = aG
q:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if x == 48 {
		goto r
	}
	if 8 < uint32((x-49)&65535) {
		h = -1
		goto b
	}
	T = x - 48
	if f == 1 {
		h = T
		goto b
	}
	U = 0
	V = T
s:
	W = U
	y = w + 2
	g = V
	z = f - 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto u
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if 9 < uint32((X-48)&65535) {
		goto v
	}
	aH = base.B2i32(214748363 < g)
	if 214748363 < g {
		goto w
	}
	A = g*10 + X - 48
x:
	if 214748363 < g {
		goto y
	}
	B = W
z:
	Y = z - 1
	if Y != 0 {
		W = B
		y = y + 2
		g = A
		z = Y
		goto t
	}
	if B&255 != 0 {
		goto A
	}
	Z = A
B:
	h = Z
b:
	p = h
i:
	if p < -1 {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	aa = base.I32_extend16_s(C)
	if aa < 0 {
		goto D
	}
	k = aa >> 5
E:
	ab = 0
	if ab < k {
		goto F
	}
	q = ab
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if C&2 != 0 {
		goto H
	}
	D = aJ
I:
	ac = D + k>>31&k<<1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if E&2 != 0 {
		goto J
	}
	ad = aK
K:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ae = base.I32_extend16_s(E)
	if ae < 0 {
		goto L
	}
	r = ae >> 5
M:
	af = 1
	ag = E & af
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto N
	}
	F = 0
O:
	ak = F
	i = ah + F<<4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	e = ak + al
	am = i + 16
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	switch aM - al {
	case 0:
		goto d
	default:
		ak = e
		i = am
		goto P
	case 4:
		goto Q
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return j
k:
	f = aC
	goto l
n:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))))
	v = aD & 1
	goto h
o:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+-8192)>>5))+uint32(_consts[95]))))
	aF = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[96])))
	v = int32(uint32(aF)>>(uint(d)%32)) & 1
	goto h
p:
	w = l1 + 6
	goto q
r:
	R = 1
	S = 0
	if f != R {
		U = R
		V = S
		goto s
	}
	h = S
	goto b
u:
	p = -1
	goto i
v:
	p = -1
	goto i
w:
	A = g
	goto x
y:
	B = 1
	goto z
A:
	Z = -2
	goto B
D:
	k = aI
	goto E
F:
	q = k
	goto G
H:
	D = l1 + 6
	goto I
J:
	ad = l0 + 126
	goto K
L:
	r = aL
	goto M
d:
	j = 0
	goto a
R:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if ax == 0 {
		j = an
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn8593(m, ax, e)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto d
	}
	ay = 0
	m.StepsLeft = b - 1
	aR = Fn899(m, N, 25872728, 25904896, ay)
	a = m.M
	b = m.StepsLeft
	if aR == ay {
		j = N
		goto a
	}
	goto d
N:
	ai = *(*int32)(unsafe.Add(a, uint32(ah+c<<4)+12))
	if c < ai {
		goto S
	}
	aj = c
T:
	F = aj
	goto O
S:
	aj = ai
	goto T
Q:
	an = 0
	if e-1 < -1 {
		j = an
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if aN == 8 {
		goto U
	}
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(i+42))))
	if p != aQ {
		c = e
		goto c
	}
j:
	goto R
U:
	if C&af != 0 {
		s = ag
		goto e
	}
	if ag != 0 {
		c = e
		goto c
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(i+40))))
	G = *(*int32)(unsafe.Add(a, uint32(i+36)))
	if G < r {
		goto V
	}
	ap = r
W:
	aq = 0
	if aq <= G {
		goto X
	}
	H = aq
Y:
	ar = r - H
	if ao < ar {
		goto Z
	}
	l = ar
aa:
	if D == 0 {
		goto ab
	}
	I = base.B2i32(l == q)
	if l < q {
		goto ac
	}
	J = q
ad:
	if J <= 0 {
		s = I
		goto e
	}
	as = ad + H<<1
	if as == ac {
		s = I
		goto e
	}
	K = as
	L = ac
	at = J + 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aO != aP {
		c = e
		goto c
	}
	au = 2
	av = 1
	aw = at - av
	if av < aw {
		K = K + au
		L = L + au
		at = aw
		goto ae
	}
	s = I
e:
	if s == 0 {
		c = e
		goto c
	}
	goto j
V:
	ap = G
	goto W
X:
	H = ap
	goto Y
Z:
	l = ao
	goto aa
ab:
	if l != 0 {
		c = e
		goto c
	}
	goto j
ac:
	J = l
	goto ad
}
func Fn10624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, I, g float64
	var J, b, K, p, L, h, N, O, P, q, s, t, d, j, Q, R int32
	var S, T, U, u, v, V, W, e, k, X, Y, Z, aa, l, i, ab int32
	var ac, f, ad, w, x, y, ae, af, n, ag, z, ah, A, B, r, ai int32
	var C, aj, D, ak, E int32
	var F, G, H, al, am, an int64
	_, _ = N, ae
	o = float64(0)
	J = m.G0
	b = J - 336
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < K {
		goto a
	}
	p = b - -64
	L = m.G0
	h = L - 16
	m.G0 = h
	if p != 0 {
		goto d
	}
e:
	m.G0 = h + 16
	al = *(*int64)(unsafe.Add(a, uint32(b)+72))
	am = base.I64_div_s(al, int64(1000))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if P != 6 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	s = Fn899(m, q, 25838104, 25906504, 0)
	a = m.M
	c = m.StepsLeft
	if s != 0 {
		goto f
	}
	t = 0
	m.StepsLeft = c - 1
	d = Fn899(m, q, 25838104, 25862400, t)
	a = m.M
	c = m.StepsLeft
	if d == t {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+136))
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Q {
		e = j
		g = o
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if R&1 == 0 {
		goto g
	}
h:
	I = *(*float64)(unsafe.Add(a, uint32(d)+128))
	e = j
	g = I
b:
	k = 0
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	m.StepsLeft = c - 1
	m.T0[Y].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, e, g, k, b+332, b+328, l4)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128
	Z = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	m.StepsLeft = c - 1
	l = Fn10622(m, l0, Z+aa, k, b, l4)
	a = m.M
	c = m.StepsLeft
	i = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if k < ab {
		r = i
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i < 0 {
		goto i
	}
	f = i >> 5
j:
	if f != 0 {
		goto k
	}
	n = i
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ag != 17 {
		r = n
		goto c
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	A = base.I32_extend16_s(n)
	if A < z {
		goto m
	}
	B = A >> 5
n:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = B
	r = n
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	if r&4 == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = ai - 4
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aj - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = ak - 4
	if E == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, E)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b + 336
	m.StepsLeft = c
	return l2
d:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = c - 1
	N = Fn918(m, 0, 1000, h+8)
	a = m.M
	c = m.StepsLeft
	F = *(*int64)(unsafe.Add(a, uint32(h)+8))
	G = 1000000000
	H = base.I64_div_u_s(F, G)
	*(*int64)(unsafe.Add(a, uint32(p))) = H
	O = base.I32_div_u_s(base.I32_wrap_i64(F-H*G), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(O)
	goto e
f:
	e = s
	g = base.F64_convert_i64_s(am + an*1000)
	goto b
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+124))
	m.StepsLeft = c - 1
	m.T0[T].(func(*base.Module, int32, int32))(m, d, l4)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < U {
		e = j
		g = o
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if u&20 == 4 {
		goto o
	}
	v = -12
p:
	V = v&u | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < W {
		e = j
		g = o
		goto b
	}
	goto h
o:
	v = -10
	goto p
i:
	f = ac
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i&2 != 0 {
		goto q
	}
	w = ad
r:
	x = 0
	if x < f {
		goto s
	}
	y = x
t:
	m.StepsLeft = c - 1
	ae = Fn8749(m, l2, w, f>>31&f, y)
	a = m.M
	c = m.StepsLeft
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	n = af
	goto l
q:
	w = l + 6
	goto r
s:
	y = f
	goto t
m:
	B = ah
	goto n
}
func Fn10853(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, t, aa, w, u, ab, x, y, z, p, A, B, c, C, ac, ad int32
	var ae, af, q, d, D, i, j, r, E, ag, ah, ai, aj, ak, al, n int32
	var e, F, G, am, f, an, H, I, ao, ap, J, K, aq, ar, L, N int32
	var as, at, O, P, au, av, Q, R, aw, ax, S, T, ay, az, U, V int32
	var aA, aB, g, W, o, aC, aD, h, k, l, X, Y, s, Z int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(t) < uint32(aa) {
		goto d
	}
	w = int32(uint32(v) >> 2)
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = u - ab + 262
	if uint32(x) <= uint32(u) {
		goto f
	}
	y = 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(z) < uint32(p) {
		goto h
	}
	A = p
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = B + u
	C = t + c
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C-1))))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = l1
	d = t
	D = w
	i = ac
	j = ad
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + B
	E = r + d
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ag != i {
		h = d
		k = i
		l = j
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	if ah != j {
		h = d
		k = i
		l = j
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai != aj {
		h = d
		k = i
		l = j
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ak != al {
		h = d
		k = i
		l = j
		goto b
	}
	n = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = n + c
	F = 3
	G = e + F
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	f = n + r
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
	if am != an {
		g = G
		goto a
	}
	H = 4
	I = e + H
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	if ao != ap {
		g = I
		goto a
	}
	J = 5
	K = e + J
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	if aq != ar {
		g = K
		goto a
	}
	L = 6
	N = e + L
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+L))))
	if as != at {
		g = N
		goto a
	}
	O = 7
	P = e + O
	au = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f+O))))
	if au != av {
		g = P
		goto a
	}
	Q = 8
	R = e + Q
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+Q))))
	if aw != ax {
		g = R
		goto a
	}
	S = 9
	T = e + S
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f+S))))
	if ay != az {
		g = T
		goto a
	}
	U = n + 8
	V = 10
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+V))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f+V))))
	if aA == aB {
		goto l
	}
m:
	g = U + c + 2
a:
	W = g - (c + 258)
	o = W + 258
	if o <= d {
		h = d
		k = i
		l = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = q
	if A <= o {
		goto n
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+c))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W+(c+257)))))
	h = o
	k = aC
	l = aD
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(af+q&ae<<1))))
	if uint32(X) <= uint32(y) {
		s = h
		goto c
	}
	Y = D - 1
	if Y != 0 {
		q = X
		d = h
		D = Y
		i = k
		j = l
		goto j
	}
	s = h
c:
	if uint32(s) < uint32(p) {
		goto o
	}
	Z = p
p:
	m.StepsLeft = b
	return Z
d:
	w = v
	goto e
f:
	y = x
	goto g
h:
	A = z
	goto i
l:
	if uint32(n+2) < 250 {
		n = U
		goto k
	}
	goto m
n:
	s = o
	goto c
o:
	Z = s
	goto p
}
func Fn10884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	f := m.StepsLeft
	a := m.M
	var G, b, H, r, s, I, i, J, K, L, j, N, O, P, Q, t int32
	var u, R, S, k, T, U, V, v, d, W, X, w, Y, Z, x, aa int32
	var y, ab, ac, ad, ae, z, A, g, l, n, B, af, h, o, C, D int32
	var c, E, p, F, q, e, ag, ah, ai int32
	G = m.G0
	b = G - 16
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = r + s
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*uint8)(unsafe.Add(a, uint32(r+I))) = uint8(H)
	if l2 == s {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = t + u
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	S = 46
	*(*uint8)(unsafe.Add(a, uint32(t+R))) = uint8(S)
	k = l2 - u
	if k != 0 {
		goto e
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	v = V + k
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = v
	d = v
a:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = d + 1
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*uint8)(unsafe.Add(a, uint32(X+d))) = uint8(W)
	if l3 < 0 {
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa&1 != 0 {
		goto h
	}
i:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ad)
	if l3 != 0 {
		z = l3
		goto b
	}
	ae = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(ae)
	h = 4
j:
	o = 5
	C = o - h
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o <= D {
		goto k
	}
	c = D
l:
	if c <= C {
		goto m
	}
	E = 5
	p = E - c
	F = h + c - E
	if F == 0 {
		q = p
		e = c
		goto c
	}
	base.MemoryFill(m, b+10+p, int32(48), F)
	q = p
	e = c
c:
	if e != 0 {
		goto n
	}
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = ai + e
	m.StepsLeft = f
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J&32 == 0 {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = i + 1
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	L = 46
	*(*uint8)(unsafe.Add(a, uint32(K+i))) = uint8(L)
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if N&64 == 0 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = j + 1
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	P = 48
	*(*uint8)(unsafe.Add(a, uint32(O+j))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	d = Q
	goto a
e:
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	U = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	base.MemoryCopy(m, T+U, l1+1, k)
	goto f
b:
	A = 5
	g = z
p:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	l = A - 1
	n = 10
	B = base.I32_div_u_s(g, n)
	af = g - B*n | 48
	*(*uint8)(unsafe.Add(a, uint32(l+(b+n)))) = uint8(af)
	if 9 < uint32(g) {
		A = l
		g = B
		goto p
	}
	h = l
	goto j
g:
	w = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = w + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(w+Y))) = uint8(Z)
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(x)
	z = x - l3
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = y + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	ac = 43
	*(*uint8)(unsafe.Add(a, uint32(y+ab))) = uint8(ac)
	goto i
k:
	c = o
	goto l
m:
	q = h
	e = C
	goto c
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	base.MemoryCopy(m, ag+ah, b+10+q, e)
	goto o
}
func Fn11073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aa, d, j, ab, ac, z, ad, ae, af, p, ag, ah, ai, aj, ak int32
	var r, A, B, al, am, an, ao, h, C, ap, D, aq, ar, as, at, au int32
	var av, e, u, aw, E, ax, F, G, ay, az, H, I, aA, aB, k, f int32
	var J, aC, K, aD, L, N, aE, aF, aG, aH, i, v, O, aI, aJ, aK int32
	var l, c, s, n, g, P, aL, aM, Q, R, aN, aO, S, T, aP, aQ int32
	var aR, t, aS, U, aT, aU, V, W, aV, aW, X, Y, aX, aY, w, x int32
	var aZ, a0, a1 int32
	var q, a2, o, Z, a3, a4 int64
	var a5 float64
	_, _, _ = ae, ah, aZ
	y = l3
	aa = m.G0
	d = aa - 48
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = j
	if j != 0 {
		goto i
	}
j:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q&-4294967296 != -498216206336 {
		o = q
		goto d
	}
	r = base.I32_wrap_i64(q)
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if al == 25361976 {
		goto k
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if am&48 != 0 {
		o = q
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao != 25437567 {
		o = q
		goto d
	}
	h = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ap&48 != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aq != 25437567 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+672))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == au {
		goto o
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if av != 0 {
		k = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		k = e
		goto b
	}
	u = e & -1048576
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw != 0 {
		k = e
		goto b
	}
	E = u - -64
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(e)>>6)&16380-256)))))
	F = int32(uint32(e) >> 3)
	if int32(uint32(ax)>>(uint(F)%32))&1 != 0 {
		k = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if ay != 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if az == 1 {
		k = e
		goto b
	}
	H = 1
	I = F&131071 + H
	aA = 0
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(I)>>3)&32764-256)))))
	if int32(uint32(aB)>>(uint(I)%32))&H == aA {
		k = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	k = e
b:
	f = k
c:
	if f != 0 {
		goto q
	}
r:
	if f == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if aD == 25361976 {
		v = f
		O = K
		goto g
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	o = a2
d:
	L = 0
	if 18446743528248705024 <= uint64(o) {
		goto t
	}
	N = L
u:
	switch N {
	case 0, 2:
		i = 8463970
		goto a
	default:
	case 4:
		goto v
	case 6:
		goto w
	case 8:
		goto x
	case 10:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ab = 8506970
	ac = d + 44
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ad) <= uint32(z) {
		goto D
	}
E:
	ae = 4
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+4))))
	p = af + z*40
	ag = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(ab))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+4)), uint32(y))
	ah = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+8)), uint32(ac))
	ai = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+32)), uint32(ai))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+24)), uint32(ag))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ak = aj + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ak))
	goto j
D:
	m.StepsLeft = b - 1
	Fn5250(m, j)
	a = m.M
	b = m.StepsLeft
	goto E
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if x != 0 {
		goto F
	}
G:
	m.G0 = d + 48
	m.StepsLeft = b
	return w
g:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	Fn5502(m, d+34, aI)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	l = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if c == 0 {
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	n = *(*int32)(unsafe.Add(a, uint32(l)+788))
	if n == 0 {
		goto I
	}
	S = s + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	T = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if T == 0 {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	aR = Fn1015(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto K
	}
	V = S
L:
	W = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+788))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aW - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X == 0 {
		goto M
	}
N:
	Y = aV
O:
	a5 = *(*float64)(unsafe.Add(a, uint32(v+16)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(aX)
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+34))
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	m.StepsLeft = b - 1
	aY = Fn1463(m, l0, Y, d, a5, l2, l1)
	a = m.M
	b = m.StepsLeft
	w = aY
	goto e
k:
	v = r
	O = B
	goto g
m:
	f = h
	goto c
n:
	f = h
	goto c
o:
	f = h
	goto c
p:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	f = e
	goto c
q:
	if f != h {
		h = f
		goto l
	}
	goto r
s:
	J = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, J, 1)
	a = m.M
	b = m.StepsLeft
	w = J
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, d+16, 2)
	a = m.M
	b = m.StepsLeft
	w = L
	goto e
x:
	i = 8477382
	goto a
y:
	i = 8534366
	goto a
z:
	aE = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	i = aH
	goto a
A:
	i = 8411591
	goto a
C:
	i = 8479425
	goto a
B:
	i = 8493787
	goto a
v:
	i = 8480040
	goto a
w:
	i = 8529440
	goto a
t:
	N = base.I32_wrap_i64(int64(uint64(o)>>32)) & 15
	goto u
H:
	Y = 0
	goto O
J:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	g = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 86400
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 3
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(g)+132)) = Z
	a3 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(g)+140)) = a3
	aL = int32(*(*uint16)(unsafe.Add(a, _consts[84])))
	*(*uint16)(unsafe.Add(a, uint32(g)+148)) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(g)+152)) = Z
	m.StepsLeft = b - 1
	Fn6460(m, g)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = aM - P
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q == 0 {
		goto Q
	}
R:
	R = *(*int32)(unsafe.Add(a, uint32(l)+788))
	*(*int32)(unsafe.Add(a, uint32(l)+788)) = g
	if R == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aN = Fn6462(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l)+788))
	if aO != 0 {
		goto f
	}
S:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l)+788)) = 0
	goto S
Q:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto R
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 3
	t = *(*int32)(unsafe.Add(a, uint32(n)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = c
	if t == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	U = aS - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
h:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aT + 1
	m.StepsLeft = b - 1
	Fn6460(m, n)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aU
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto N
F:
	aZ = 8
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	a1 = a0 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x)+8)), uint32(a1))
	goto G
}
func Fn11127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, f, g, h, d, n, o, p, e, q, r, s, t, u, v int32
	var w, x, y, z, A, i, B, j, k, C, D int32
	var E, F, G, H, I, J, K, L, N int64
	l = m.G0
	b = l - 144
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	m.StepsLeft = c - 1
	Fn275(m, b+16, l6, l5, b+52, f)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n == 1 {
		goto e
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(p)
	E = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	m.StepsLeft = c - 1
	Fn276(m, b+52, 22688724, b+112)
	a = m.M
	c = m.StepsLeft
	e = b + 85
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	m.StepsLeft = c - 1
	Fn275(m, b+8, l6, l5, b+112, f)
	a = m.M
	c = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 1 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if u != 117 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if v != 110 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+86)))
	if w != 100 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if x != 128 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	if y != 128 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	if z != 128 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	if A == 128 {
		goto b
	}
a:
	m.StepsLeft = c - 1
	Fn277(m, b+52)
	a = m.M
	c = m.StepsLeft
	goto f
c:
	m.G0 = b + 144
	m.StepsLeft = c
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+33)) = N
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	D = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j*l3 + l2
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = o
	k = 128
	goto d
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = l4
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(B)
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	j = r
	k = t
	goto d
	goto b
}
func Fn11157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ba, bb, bc, d, c, bd, G, aa, q, i, H, ab, g, be, I int32
	var r, J, s, l, ac, ad, ae, af, ag, t, ah, bf, K, ai, aj, ak int32
	var bg, bh, al, am, bi, bj, bk, an, u, ao, ap, n, aq, ar, as, at int32
	var e, au, av, aw, L, v, bl, w, bm, bn, x, N, O, P, bo, bp int32
	var Q, j, bq, br, bs, ax, bt, ay, bu, bv, az, aA, aB, aC, aD, aE int32
	var bw, bx, R, aF, h, by, S, y, T, z, o, aG, aH, aI, aJ, aK int32
	var A, aL, bz, U, aM, aN, aO, bA, bB, aP, aQ, bC, bD, bE, aR, B int32
	var aS, aT, p, aU, aV, aW, aX, f, aY, aZ, a0, V, C, bF, D, bG int32
	var bH, E, W, X, Y, bI, bJ, Z, k, bK, bL, bM, a1, bN, a2, bO int32
	var bP, a3, a4, a5, a6, a7, a8, bQ, bR, a9, bS int32
	var bT, bU int64
	F = l1
	ba = l3
	bb = l4
	bc = m.G0
	d = bc - 16
	m.G0 = d
	c = l0 + 32
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = bd - G
	if l2 != 0 {
		goto k
	}
	q = l0 + 72
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 65536 <= uint32(F) {
		goto m
	}
	R = i + 8
	if uint32(aa) < uint32(R) {
		goto n
	}
	aP = G
	aQ = i
o:
	*(*uint8)(unsafe.Add(a, uint32(aQ+aP))) = uint8(ba)
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(bC+bD+2))) = uint16(F)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aR = bE + 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B&1 != 0 {
		goto p
	}
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR << (uint(a6) % 32)
	if uint32(B) < 4294967294 {
		goto q
	}
	a7 = 0
r:
	a8 = a7
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bQ+bR+4))) = a8
	a9 = 8
t:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a9 + bS
	m.G0 = d + 16
	m.StepsLeft = b
	return
k:
	q = l2
	goto l
m:
	H = i + 12
	if uint32(aa) < uint32(H) {
		goto u
	}
	al = G
	am = i
v:
	*(*uint8)(unsafe.Add(a, uint32(am+al))) = uint8(bb)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bi+bj+4))) = F
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = bk + 8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if u&1 != 0 {
		goto w
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = an << (uint(aC) % 32)
	if uint32(u) < 4294967294 {
		goto x
	}
	aD = 0
y:
	aE = aD
z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bw+bx+8))) = aE
	a9 = 12
	goto t
u:
	ab = 1024
	if uint32(H) < uint32(ab) {
		g = ab
		goto c
	}
	if uint32(H) <= 1048576 {
		g = int32(1) << (uint(0-base.I32_clz(i+11)) % 32)
		goto c
	}
	g = (i + 1048587) & -1048576
c:
	be = m.G0
	I = be - 32
	m.G0 = I
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = r - J
	if uint32(s) < uint32(g) {
		goto A
	}
	if uint32(s) <= uint32(g) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + J
a:
	m.G0 = I + 32
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	al = bg
	am = bh
	goto v
B:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	l = g - s
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l) <= uint32(ac-r) {
		goto C
	}
	if g < 0 {
		goto B
	}
	ad = ac - J
	ae = ad << 1
	if uint32(g) < uint32(ae) {
		goto D
	}
	af = g
E:
	if 1073741823 <= uint32(ad) {
		goto F
	}
	ag = af
G:
	m.StepsLeft = b - 1
	t = Fn3894(m, I+12, ag, s, l0+48)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if l != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ah + l
	bf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = bf + (K - ai)
	ak = ai - K
	if ak != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	bT = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bT
	goto a
C:
	if l != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + l
	goto a
L:
	base.MemoryFill(m, r, int32(0), l)
	goto M
D:
	af = ae
	goto E
F:
	ag = 2147483647
	goto G
H:
	base.MemoryFill(m, ah, int32(0), l)
	goto I
J:
	base.MemoryCopy(m, aj, K, ak)
	goto K
w:
	ao = int32(uint32(u) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	ap = d + 8
	n = l0 + 56
	aq = d + 4
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ar == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(aq)))
	e = ar
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if at < au {
		goto O
	}
	if at <= au {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw != 0 {
		e = aw
		goto d
	}
	L = e
	v = e + 4
e:
	bl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if uint32(bm) <= 23 {
		goto Q
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+4))
	O = (0-N)&7 + N
	P = O + 24
	bo = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if base.B2i32(uint32(bo) < uint32(P))|base.B2i32(uint32(P) < uint32(N)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	if O != 0 {
		j = O
		goto R
	}
f:
	m.StepsLeft = b - 1
	bp = Fn2611(m, w, 24)
	a = m.M
	b = m.StepsLeft
	Q = bp
S:
	if Q == 0 {
		goto T
	}
	j = Q
R:
	bq = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)))
	if ax != 0 {
		goto U
	}
	ay = j
V:
	bu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bu, ay)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bv + az
	aA = j
	aB = az
W:
	*(*uint8)(unsafe.Add(a, uint32(ap)+4)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(ap))) = aA
	aE = ao
	goto z
T:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	as = l0 + 60
	L = as
	v = as
	goto e
O:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av != 0 {
		e = av
		goto d
	}
	L = e
	v = e
	goto e
P:
	aA = e
	aB = 0
	goto W
Q:
	m.StepsLeft = b - 1
	bn = Fn2612(m, w, 24)
	a = m.M
	b = m.StepsLeft
	Q = bn
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = bt
	goto V
x:
	aD = int32(uint32(u) >> (uint(aC) % 32))
	goto y
n:
	aF = 1024
	if uint32(R) < uint32(aF) {
		h = aF
		goto g
	}
	if uint32(R) <= 1048576 {
		h = int32(1) << (uint(0-base.I32_clz(i+7)) % 32)
		goto g
	}
	h = (i + 1048583) & -1048576
g:
	by = m.G0
	S = by - 32
	m.G0 = S
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = y - T
	if uint32(z) < uint32(h) {
		goto X
	}
	if uint32(z) <= uint32(h) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + T
b:
	m.G0 = S + 32
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aP = bA
	aQ = bB
	goto o
Y:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	o = h - z
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(o) <= uint32(aG-y) {
		goto Z
	}
	if h < 0 {
		goto Y
	}
	aH = aG - T
	aI = aH << 1
	if uint32(h) < uint32(aI) {
		goto aa
	}
	aJ = h
ab:
	if 1073741823 <= uint32(aH) {
		goto ac
	}
	aK = aJ
ad:
	m.StepsLeft = b - 1
	A = Fn3894(m, S+12, aK, z, l0+48)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if o != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aL + o
	bz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = bz + (U - aM)
	aO = aM - U
	if aO != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	bU = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bU
	goto b
Z:
	if o != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + o
	goto b
ai:
	base.MemoryFill(m, y, int32(0), o)
	goto aj
aa:
	aJ = aI
	goto ab
ac:
	aK = 2147483647
	goto ad
ae:
	base.MemoryFill(m, aL, int32(0), o)
	goto af
ag:
	base.MemoryCopy(m, aN, U, aO)
	goto ah
p:
	aS = int32(uint32(B) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	aT = d + 8
	p = l0 + 56
	aU = d + 4
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aV == 0 {
		goto ak
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = aV
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aX < aY {
		goto al
	}
	if aX <= aY {
		goto am
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a0 != 0 {
		f = a0
		goto h
	}
	V = f
	C = f + 4
i:
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	D = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if uint32(bG) <= 23 {
		goto an
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+4))
	X = (0-W)&7 + W
	Y = X + 24
	bI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(bI) < uint32(Y))|base.B2i32(uint32(Y) < uint32(W)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Y
	if X != 0 {
		k = X
		goto ao
	}
j:
	m.StepsLeft = b - 1
	bJ = Fn2611(m, D, 24)
	a = m.M
	b = m.StepsLeft
	Z = bJ
ap:
	if Z == 0 {
		goto aq
	}
	k = Z
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if a1 != 0 {
		goto ar
	}
	a2 = k
as:
	bO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bO, a2)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bP + a3
	a4 = k
	a5 = a3
at:
	*(*uint8)(unsafe.Add(a, uint32(aT)+4)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(aT))) = a4
	a8 = aS
	goto s
aq:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aW = l0 + 60
	V = aW
	C = aW
	goto i
al:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ != 0 {
		f = aZ
		goto h
	}
	V = f
	C = f
	goto i
am:
	a4 = f
	a5 = 0
	goto at
an:
	m.StepsLeft = b - 1
	bH = Fn2612(m, D, 24)
	a = m.M
	b = m.StepsLeft
	Z = bH
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	a2 = bN
	goto as
q:
	a7 = int32(uint32(B) >> (uint(a6) % 32))
	goto r
}
