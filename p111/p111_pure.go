//go:build !arm64 && !amd64

package p111

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p110"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, E, c, s, F, G, t, f, d, g, i, u, H, I, J, K int32
	var v, w, L, N, j, x, y, O, o, k, P, l, p, Q, z, q int32
	var R, A, S, B, C, T, U, V, h, n, D, e int32
	r = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	if l3&1 == r {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, int32(uint32(l3)>>1))
	a = m.M
	b = m.StepsLeft
	e = G
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l2
	d = s
	g = r
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = f + 1
	if base.I32_extend8_s(d) < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	K = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, d)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto g
	}
	e = 1
	goto a
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if s != 0 {
		goto d
	}
	e = 0
	goto a
h:
	e = 0
	goto a
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D != 0 {
		f = h
		d = D
		g = n
		goto e
	}
	goto h
i:
	if d&1 != 0 {
		goto j
	}
	j = i
	x = 1610612768
k:
	y = 0
	if d&2 == y {
		goto l
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	o = O
	k = j + 2
m:
	if d&4 != 0 {
		goto n
	}
	l = k
	p = y
o:
	if d&8 != 0 {
		goto p
	}
	z = l
	q = g
q:
	if d&16 != 0 {
		goto r
	}
	A = o
s:
	if d&32 != 0 {
		goto t
	}
	B = p
u:
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	C = l3 + q<<3
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	U = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, T, c)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		e = 1
		goto a
	}
	h = z
	n = q + 1
	goto b
v:
	h = i
	n = g + 1
	goto b
w:
	v = f + 3
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f)+1)))
	m.StepsLeft = b - 1
	L = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, v, w)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto x
	}
	e = 1
	goto a
f:
	if d == 128 {
		goto w
	}
	if d != 192 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1610612768
	u = l3 + g<<3
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, H, c)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto v
	}
	e = 1
	goto a
g:
	h = d + i
	n = g
	goto b
x:
	h = w + v
	n = g
	goto b
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)+1))
	j = f + 5
	x = N
	goto k
l:
	o = 0
	k = j
	goto m
n:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	l = k + 2
	p = P
	goto o
p:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	z = l + 2
	q = Q
	goto q
r:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l3+o<<3)+4)))
	A = R
	goto s
t:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l3+p<<3)+4)))
	B = S
	goto u
}
func Fn396(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, g, J, c, j, h, k, u, v, i, w, l, x, r, e, y int32
	var z, K, A, n, L, N, s, B, C, O, D, o, P, Q, t, R int32
	var f, E, F, G, S, d, p, H, q int32
	I = m.G0
	g = I - 16
	m.G0 = g
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 7 < uint32(c) {
		goto g
	}
	j = c
h:
	if j == -1 {
		goto e
	}
	if j != 0 {
		goto i
	}
	h = 0
j:
	if h == -1 {
		goto e
	}
	k = h + 1
	u = 8
	if uint32(u) <= uint32(c) {
		goto k
	}
	v = 0
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	if uint32(k) < uint32(i) {
		goto m
	}
	w = l0 + 4
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = 7
	if uint32(c) <= uint32(x) {
		goto n
	}
	r = c
o:
	if 7 <= uint32(h) {
		goto p
	}
	if 8 <= uint32(c) {
		goto q
	}
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto c
f:
	H = i << 2
	if H == 0 {
		q = p
		goto a
	}
	base.MemoryCopy(m, p, w, H)
	q = p
	goto a
q:
	E = i << 2
	if E != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	F = r << 2
	if base.B2i32(1073741823 < uint32(c))|base.B2i32(2147483645 <= uint32(F)) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	G = 8
	S = m.G0
	d = S - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 22688760
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g + G
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+G) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, d+16, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn197(m, 25336048, 65, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G0
	f = R - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(f))) = 25335952
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(f) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389316, f+8, 25336032)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j = J
	goto h
i:
	h = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(j)) % 32))
	goto j
k:
	v = u
	goto l
n:
	r = x
	goto o
p:
	if c == k {
		goto c
	}
	if 1073741822 < uint32(h) {
		goto d
	}
	e = k << 2
	if 2147483644 < uint32(e) {
		goto d
	}
	if uint32(c) < 8 {
		goto u
	}
	if 1073741823 < uint32(c) {
		goto d
	}
	if uint32(r<<2) < 2147483645 {
		goto v
	}
d:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn193(m, 4, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	C = 0
	O = m.G0
	D = 16
	o = O - D
	m.G0 = o
	m.StepsLeft = b - 1
	P = Fn1066(m, o+12, 4, C)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.G0 = o + D
	if P != 0 {
		goto x
	}
	t = Q
y:
	if t != 0 {
		p = t
		goto f
	}
	goto b
v:
	if e == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	B = Fn1064(m, l, e)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto b
	}
	q = B
	goto a
u:
	if e == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	y = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	p = y
	goto f
z:
	z = 0
	K = m.G0
	A = 16
	n = K - A
	m.G0 = n
	m.StepsLeft = b - 1
	L = Fn1066(m, n+12, 4, z)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.G0 = n + A
	if L != 0 {
		goto A
	}
	s = N
B:
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	q = s
	goto a
A:
	s = z
	goto B
x:
	t = C
	goto y
r:
	base.MemoryCopy(m, w, l, E)
	goto s
t:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn406(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, h, al, i, am, u, c, an, v, D, ao, ap, E, F, aq, w int32
	var G, j, x, k, H, ar, as, at, au, I, J, y, av, K, aw, L int32
	var ax, N, ay, az, aA, aB, O, P, aC, aD, p, e, Q, R, S, T int32
	var U, aE, l, aF, z, V, W, aG, X, aH, n, A, d, f, o, q int32
	var r, Y, B, g, Z, aa, ab, ac, ad, ae, af, s, ag, t, aI, aJ int32
	var C, ah, ai, aj, aK int32
	_, _ = am, aF
	ak = m.G0
	h = ak - 16
	m.G0 = h
	al = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	am = base.B2i32(10 < uint32(i))
	if 10 < uint32(i) {
		goto i
	}
	u = i
j:
	if u == 0 {
		goto a
	}
	c = l0 + 116
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(i) {
		goto k
	}
	v = c
l:
	D = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if D&1073741312 != 55296 {
		goto a
	}
	if u == 1 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn410(m, l0)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return
i:
	u = al
	goto j
k:
	v = an
	goto l
m:
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+203)) = uint8(ap)
	if 10 < uint32(i) {
		goto n
	}
	E = 196
o:
	*(*int32)(unsafe.Add(a, uint32(l0+E))) = 0
	m.StepsLeft = b - 1
	Fn419(m, l0, ao, D)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if F == aq {
		goto a
	}
	w = l0 + 120
	G = l0 + 196
	j = l0 + 88
	x = F
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = x + 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32((k - -8192)&65535) <= 63487 {
		goto q
	}
	I = h + 8
	J = k & 65535
	if 56319 < uint32(J) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if y == av {
		goto d
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if K&64512 != 56320 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 2
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = J<<10 + K - 56613888
	m.StepsLeft = b - 1
	ax = Fn256(m, aw, L)
	a = m.M
	b = m.StepsLeft
	O = L
	P = ax
r:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(I))) = O
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = aC
	e = aD
s:
	if p == 1114112 {
		goto a
	}
	if e&1073741568 == 55552 {
		goto t
	}
	Q = e & 1073741312
	if Q == 55296 {
		goto u
	}
	R = 0
v:
	S = R | p
	if Q != 55296 {
		goto w
	}
	T = S
x:
	m.StepsLeft = b - 1
	Fn419(m, l0, T, e)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U != aE {
		x = U
		goto p
	}
	goto a
n:
	E = 120
	goto o
w:
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	aF = base.B2i32(10 < uint32(l))
	if 10 < uint32(l) {
		goto y
	}
	z = G
z:
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 10 < uint32(l) {
		goto A
	}
	W = 10
B:
	if V != W {
		goto C
	}
	aH = m.G0
	n = aH - 16
	m.G0 = n
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(d) {
		goto D
	}
	f = d
E:
	if f == -1 {
		goto g
	}
	if f != 0 {
		goto F
	}
	o = 0
G:
	if o == -1 {
		goto g
	}
	q = o + 1
	if uint32(q) < uint32(f) {
		goto H
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = 10
	if uint32(d) <= uint32(Y) {
		goto I
	}
	B = d
J:
	if 10 <= uint32(o) {
		goto K
	}
	if 11 <= uint32(d) {
		goto L
	}
e:
	m.G0 = n + 16
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	C = w
	ah = aI
	ai = aJ
M:
	aj = ai + ah<<3
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aj))) = S
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aK + 1
	goto a
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ar = *(*int32)(unsafe.Add(a, uint32(H)+16))
	as = *(*int32)(unsafe.Add(a, uint32(H)+4))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as+int32(uint32(k)>>5)&2046))))
	au = *(*int32)(unsafe.Add(a, uint32(ar+(at+k&63)<<2)))
	p = k
	e = au
	goto s
d:
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(N)+4))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+2046)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(az<<2+aA+244)))
	O = 65533
	P = aB
	goto r
t:
	T = p | -16777216
	goto x
u:
	R = e << 24
	goto v
y:
	z = w
	goto z
A:
	W = l
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(l) {
		goto N
	}
	X = c
O:
	C = z
	ah = V
	ai = X
	goto M
N:
	X = aG
	goto O
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto e
h:
	ag = d << 3
	if ag == 0 {
		t = s
		goto b
	}
	base.MemoryCopy(m, s, c, ag)
	t = s
	goto b
L:
	ae = A << 3
	if ae != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = A
	af = B << 3
	if base.B2i32(536870911 < uint32(d))|base.B2i32(2147483645 <= uint32(af)) == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, n+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	f = A
	goto E
F:
	o = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(f)) % 32))
	goto G
I:
	B = Y
	goto J
K:
	if d == q {
		goto e
	}
	if 536870910 < uint32(o) {
		goto f
	}
	g = q << 3
	if 2147483644 < uint32(g) {
		goto f
	}
	if uint32(d) < 11 {
		goto S
	}
	if 536870911 < uint32(d) {
		goto f
	}
	if uint32(B<<3) < 2147483645 {
		goto T
	}
f:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn193(m, 4, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	ad = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		s = ad
		goto h
	}
	goto c
T:
	if g == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	ac = Fn1064(m, r, g)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto c
	}
	t = ac
	goto b
S:
	if g == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Z = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto c
	}
	s = Z
	goto h
V:
	aa = 0
	m.StepsLeft = b - 1
	ab = Fn10868(m, 4, aa)
	a = m.M
	b = m.StepsLeft
	if ab == aa {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	t = ab
	goto b
P:
	base.MemoryCopy(m, c, r, ae)
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, l, h, i, f, w, x, y, n, z, o, p, A, B, C int32
	var D, E, F, G, H, I, d, j, g, q, r, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, e, s, t, k, W, X, Y, Z, u int32
	var aa, ab, ac int64
	v = m.G0
	c = v - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	n = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 21520176, f)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		k = n
	} else {
		if n != 0 {
			d = f
		} else {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if z&128 != 0 {
				o = *(*int32)(unsafe.Add(a, uint32(l1)))
				p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(p)+12))
				m.StepsLeft = b - 1
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, o, 21519898, 1)
				a = m.M
				b = m.StepsLeft
				if B != 0 {
					d = f
				} else {
					C = 1
					*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(C)
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
					*(*int32)(unsafe.Add(a, uint32(c))) = o
					*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
					aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
					*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
					m.StepsLeft = b - 1
					D = Fn468(m, i, c+16)
					a = m.M
					b = m.StepsLeft
					if D != 0 {
						d = f
					} else {
						E = *(*int32)(unsafe.Add(a, uint32(c)+16))
						F = *(*int32)(unsafe.Add(a, uint32(c)+20))
						G = *(*int32)(unsafe.Add(a, uint32(F)+12))
						m.StepsLeft = b - 1
						H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 21519893, 2)
						a = m.M
						b = m.StepsLeft
						d = H
					}
				}
			} else {
				m.StepsLeft = b - 1
				I = Fn468(m, i, l1)
				a = m.M
				b = m.StepsLeft
				d = I
			}
		}
		if h == 1 {
			k = d
		} else {
			j = 3
			g = i + j
			q = d
			r = h*j - j
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if q&1 != 0 {
					e = 1
				} else {
					J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if J&128 != 0 {
						ab = *(*int64)(unsafe.Add(a, uint32(l1)))
						K = 1
						*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(K)
						*(*int64)(unsafe.Add(a, uint32(c))) = ab
						*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
						ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
						*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
						*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
						m.StepsLeft = b - 1
						L = Fn468(m, g, c+16)
						a = m.M
						b = m.StepsLeft
						if L == 0 {
							S = *(*int32)(unsafe.Add(a, uint32(c)+16))
							T = *(*int32)(unsafe.Add(a, uint32(c)+20))
							U = *(*int32)(unsafe.Add(a, uint32(T)+12))
							m.StepsLeft = b - 1
							V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 21519893, 2)
							a = m.M
							b = m.StepsLeft
							e = V
						} else {
							e = 1
						}
					} else {
						N = *(*int32)(unsafe.Add(a, uint32(l1)))
						O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						P = *(*int32)(unsafe.Add(a, uint32(O)+12))
						m.StepsLeft = b - 1
						Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 21519886, 2)
						a = m.M
						b = m.StepsLeft
						if Q != 0 {
							e = 1
						} else {
							m.StepsLeft = b - 1
							R = Fn468(m, g, l1)
							a = m.M
							b = m.StepsLeft
							e = R
						}
					}
				}
				s = 3
				t = r - s
				if t != 0 {
					g = g + s
					q = e
					r = t
					continue
				}
				break
				break
			}
			k = e
		}
	}
	if k == 0 {
		W = *(*int32)(unsafe.Add(a, uint32(l1)))
		X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
		m.StepsLeft = b - 1
		Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, 21519901, 1)
		a = m.M
		b = m.StepsLeft
		u = Z
	} else {
		u = 1
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return u
}
func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, C, c, h, l, D, E, F, i, d, q, r, j, n, s, o int32
	var t, u, v, w, e, x, y, z, k, G, H, A, I, J, K, L int32
	var N, B, p, O, P, Q, f int32
	g = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	if l0 == g {
		f = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	l = (l2 - l1) >> 2
	if 0 < l {
		goto c
	}
d:
	i = (l3 - l1) >> 2
	if i < h {
		goto e
	}
	B = g
f:
	p = (l3 - l2) >> 2
	if 0 < p {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = 0
	f = l0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
h:
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+48))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l)
	a = m.M
	b = m.StepsLeft
	if F != l {
		f = g
		goto a
	}
	goto d
e:
	d = h - i
	if 1073741815 <= uint32(d) {
		goto h
	}
	if 2 <= uint32(d) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	j = c + 4
j:
	n = d & 7
	if n != 0 {
		goto k
	}
	v = j
	w = d
l:
	if uint32(i-h) <= 4294967288 {
		goto m
	}
n:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j+d<<2))) = k
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	if H < k {
		goto o
	}
	A = c + 4
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+48))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, A, d)
	a = m.M
	b = m.StepsLeft
	L = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	if L < 0 {
		goto q
	}
r:
	if K != d {
		f = k
		goto a
	}
	B = k
	goto f
i:
	q = d & 1073741822
	m.StepsLeft = b - 1
	r = Fn909(m, q<<2+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q - 2147483646
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	j = r
	goto j
k:
	s = n
	o = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = l5
	t = o + 4
	u = s - 1
	if u != 0 {
		s = u
		o = t
		goto s
	}
	v = t
	w = h - i - n
	goto l
m:
	e = v
	x = w
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l5
	*(*int32)(unsafe.Add(a, uint32(e+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(e+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(e+20))) = l5
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l5
	*(*int32)(unsafe.Add(a, uint32(e+12))) = l5
	y = 8
	*(*int32)(unsafe.Add(a, uint32(e+y))) = l5
	*(*int32)(unsafe.Add(a, uint32(e+4))) = l5
	z = x - y
	if z != 0 {
		e = e + 32
		x = z
		goto t
	}
	goto n
o:
	A = G
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto r
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+48))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, p)
	a = m.M
	b = m.StepsLeft
	if Q != p {
		f = B
		goto a
	}
	goto b
	goto b
}
func Fn939(m *base.Module, l0 int32) int64 {
	b := m.M
	var j, S, f, g, k, z, h, A, l, c, n, o, B, C, D, p int32
	var E, a, T, F, d, e, q, r, G, H, I, s, J, K, t, u int32
	var v, w, U, L, N, V int32
	var O, i, x, P, Q, y, R, W, X, Y int64
	j = 0
	S = m.G0
	f = S - 16
	m.G0 = f
	O = int64(*(*int32)(unsafe.Add(b, uint32(l0)+20)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if 12 <= uint32(g) {
		goto e
	}
	l = g
	i = O
f:
	c = f + 12
	if uint64(i-2) <= 136 {
		goto g
	}
	x = i - 100
	P = 400
	Q = base.I64_div_s(x, P)
	y = x - Q*P
	E = base.I32_wrap_i64(y)
	if y < 0 {
		goto h
	}
	a = E
i:
	if a != 0 {
		goto j
	}
	q = j
	r = 1
k:
	if c != 0 {
		s = r
		J = q
		K = j
		goto a
	}
	t = r
	u = q
	v = j
b:
	R = x*31536000 + base.I64_extend_i32_s(v+(u*24+(base.I32_wrap_i64(y>>63)+base.I32_wrap_i64(Q))*97)-t)*86400 + 946771200
l:
	w = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[0])))
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if U != 0 {
		goto m
	}
	L = w
n:
	if 1 < l {
		goto o
	}
	N = w
p:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	W = int64(*(*int32)(unsafe.Add(b, uint32(l0)+8)))
	X = int64(*(*int32)(unsafe.Add(b, uint32(l0)+4)))
	Y = int64(*(*int32)(unsafe.Add(b, uint32(l0))))
	m.G0 = f + 16
	return Y + (R + base.I64_extend_i32_s(N) + base.I64_extend_i32_s(V-1)*86400 + W*3600 + X*60)
e:
	k = 12
	z = base.I32_div_s(g, k)
	h = g - z*k
	if h < 0 {
		goto q
	}
	A = h
r:
	l = A
	i = base.I64_extend_i32_s(z+h>>31) + O
	goto f
q:
	A = h + k
	goto r
g:
	n = base.I32_wrap_i64(i)
	o = (n - 68) >> 2
	if n&3 == 0 {
		goto s
	}
	if c == 0 {
		p = o
		goto c
	}
	C = o
	D = 0
t:
	*(*int32)(unsafe.Add(b, uint32(c))) = D
	p = C
c:
	R = base.I64_extend_i32_s(n*31536000 + p*86400 + 2087447296)
	goto l
s:
	B = o - 1
	if c == 0 {
		p = B
		goto c
	}
	C = B
	D = 1
	goto t
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	t = s
	u = J
	v = K
	goto b
u:
	G = int32(uint32(e) >> 2)
	H = 0
	I = base.B2i32(e&3 == H)
	if c == H {
		t = I
		u = d
		v = G
		goto b
	}
	s = I
	J = d
	K = G
	goto a
h:
	a = E + 400
	goto i
j:
	if 200 <= a {
		goto v
	}
	T = base.B2i32(99 < a)
	if 99 < a {
		goto w
	}
	F = a
x:
	d = T
	e = F
d:
	if e != 0 {
		goto u
	}
	q = d
	r = 0
	goto k
v:
	if !(300 <= uint32(a)) {
		d = 2
		e = a - 200
		goto d
	}
	d = 3
	e = a - 300
	goto d
w:
	F = a - 100
	goto x
m:
	L = w + 86400
	goto n
o:
	N = L
	goto p
}
func Fn1020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var O, P, Q, v, w, i, j, x, R, y, z, k, l, A, S, n int32
	var B, o, p, C, T, D, U, b, e, c, h, ae, E, q, r, F int32
	var V, G, W, X, H, s, I, t, Y, Z, aa, J, K, u, ab, L int32
	var ac, ad, N, f, g int32
	if (l0^l1)&3 != 0 {
		goto e
	}
	O = 0
	P = base.B2i32(l2 != O)
	if l1&3 == O {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	if Q == 0 {
		goto h
	}
	v = 1
	w = l0 + v
	i = l2 - v
	j = 0
	x = l1 + v
	if base.B2i32(x&3 == j)|base.B2i32(i == j) == j {
		goto i
	}
	b = i
	e = x
	c = w
	h = base.B2i32(i != j)
b:
	if h == 0 {
		N = c
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ae == 0 {
		goto j
	}
	if uint32(b) < 4 {
		s = b
		I = e
		t = c
		goto d
	}
	E = b
	q = e
	r = c
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	V = -2139062144
	if (16843008-F|F)&V != V {
		Y = E
		Z = q
		aa = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	G = 4
	W = r + G
	X = q + G
	H = E - G
	if 3 < uint32(H) {
		E = H
		q = X
		r = W
		goto k
	}
	s = H
	I = X
	t = W
d:
	if s == 0 {
		N = t
		goto c
	}
	Y = s
	Z = I
	aa = t
l:
	J = Y
	K = Z
	u = aa
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ab)
	if ab == 0 {
		goto n
	}
	L = 1
	ac = u + L
	ad = J - L
	if ad != 0 {
		J = ad
		K = K + L
		u = ac
		goto m
	}
	N = ac
c:
	f = 0
	g = N
a:
	if f != 0 {
		goto o
	}
p:
	m.StepsLeft = d
	return l0
e:
	s = l2
	I = l1
	t = l0
	goto d
f:
	b = l2
	e = l1
	c = l0
	h = P
	goto b
g:
	b = l2
	e = l1
	c = l0
	h = P
	goto b
h:
	f = l2
	g = l0
	goto a
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(R)
	if R == 0 {
		f = i
		g = w
		goto a
	}
	y = 2
	z = l0 + y
	k = l2 - y
	l = 0
	A = l1 + y
	if base.B2i32(A&3 == l)|base.B2i32(k == l) != l {
		b = k
		e = A
		c = z
		h = base.B2i32(k != l)
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(S)
	if S == 0 {
		f = k
		g = z
		goto a
	}
	n = 3
	B = l0 + n
	o = l2 - n
	p = 0
	C = l1 + n
	if base.B2i32(C&n == p)|base.B2i32(o == p) != p {
		b = o
		e = C
		c = B
		h = base.B2i32(o != p)
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(T)
	if T == 0 {
		f = o
		g = B
		goto a
	}
	D = 4
	U = l2 - D
	b = U
	e = l1 + D
	c = l0 + D
	h = base.B2i32(U != 0)
	goto b
j:
	f = b
	g = c
	goto a
n:
	f = J
	g = u
	goto a
o:
	base.MemoryFill(m, g, int32(0), f)
	goto p
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var A uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, o, E, F, p, h, q, G, k, f, r, i, d, s int32
	var t, j, u, e, H, c, l, I, J, v, K, L, N, O, P, Q int32
	var R, S, T, U, V, w, W, x, X, Y, g, Z, aa, y, ab, ac int32
	var ad int32
	var z, n, ae int64
	_, _, _, _, _, _, _, _, _ = K, N, P, R, S, U, W, X, aa
	B = l1
	C = l2
	D = l3
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+8))))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(E) <= uint32(o) {
		goto a
	}
b:
	X = 4
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+4))))
	g = Y + o*40
	Z = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(C))
	aa = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(D))
	y = 1
	ab = l5 | l4<<16 | y
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(ab))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(Z))
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+8))))
	ad = ac + y
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+8)), uint32(ad))
	m.StepsLeft = b
	return
a:
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+8))))
	p = F + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto c
	}
	k = 102
d:
	if uint32(k) < uint32(p) {
		goto e
	}
	f = k
f:
	z = base.I64_extend_i32_u(f) * 40
	if base.I32_wrap_i64(int64(uint64(z)>>32)) != 0 {
		goto g
	}
	r = base.I32_wrap_i64(z)
h:
	m.StepsLeft = b - 1
	i = Fn909(m, r)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto i
	}
j:
	if h != 0 {
		goto k
	}
l:
	W = 4
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+4)), uint32(i))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if x != 0 {
		goto m
	}
n:
	goto b
c:
	q = 1
	G = base.I32_div_u_s(q<<(uint(0-base.I32_clz(h*80-q))%32), int32(40))
	k = G
	goto d
e:
	f = p
	goto f
g:
	r = -1
	goto h
i:
	d = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	*(*int64)(unsafe.Add(a, uint32(d+16))) = n
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = s
	*(*int64)(unsafe.Add(a, uint32(d+24))) = n
	*(*int32)(unsafe.Add(a, uint32(d+32))) = s
	t = d + 40
	if t != i+f*40 {
		d = t
		goto o
	}
	goto j
k:
	j = 0
	u = h
p:
	A++
	if A&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = j + i
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+4))))
	c = H + j
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+32))))
	if l&256 != 0 {
		goto q
	}
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	v = J
r:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(v))
	K = 4
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(L))
	N = 8
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+8))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(O))
	P = 28
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+28))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+28)), uint32(Q))
	R = 16
	ae = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint32(c)+16))))
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint32(e)+16)), uint64(ae))
	S = 24
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+24))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(T))
	U = 32
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+32))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(V))
	w = u - 1
	if w != 0 {
		j = j + 40
		u = w
		goto p
	}
	goto l
s:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613916
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if 4784128 <= uint32(l) {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>16)*12)+uint32(_consts[2])))
	v = I
	goto r
m:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var c, d, j, p, aS, C, aT, D, E, aU, q, g, aV, F, G, aW int32
	var H, I, J, k, h, K, L, N, aX, aY, O, P, aZ, r, a0, a1 int32
	var Q, a2, l, a3, R, a4, a5, S, b, a6, a7, T, s, a8, a9, ba int32
	var U, bb, bc, t, bd, V, W, X, Y, be, bf, u, bg, Z, aa, ab int32
	var ac, bh, bi, v, bj, ad, ae, af, w, bk, ag, ah, ai, aj, bl, bm int32
	var n, bn, ak, al, am, bo, an, ao, ap, aq, bp, bq, x, br, ar, as int32
	var at, o, bs, au, av, aw, bt, ax, ay, az, aA, bu, bv, i, bw, aB int32
	var aC, aD, bx, aE, aF, aG, by, aH, aI, aJ, aK, bz, bA, f, aL, aM int32
	var aN, bB, bC, bD, bE, aO, aP, bF, bG, y, bH, bI, bJ, bK, z int32
	var A, aQ, B, aR, bL int64
	c = m.G0
	d = c + -64
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aS&16 == 0 {
		q = p
		g = j
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(C-12)))
	if uint32(aT) <= uint32(l2) {
		q = p
		g = j
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(C+l2<<3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = A
	D = 1
	aQ = A & -4294967296
	if base.B2i32(base.I32_wrap_i64(A) != D)&base.B2i32(aQ == -506806140928) != 0 {
		goto h
	}
	if aQ != -506806140928 {
		z = D
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	q = aU
	g = E
c:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	F = *(*int32)(unsafe.Add(a, uint32(aV)))
	if base.B2i32(F != 25454128)&base.B2i32(F != 25454104) == 0 {
		goto i
	}
	R = g
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + -56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a4
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(R) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + -36
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a5
	if 0 <= l2 {
		goto k
	}
	b = c + -10
	if uint32(l2) <= 999999 {
		goto l
	}
	if uint32(l2) <= 99999999 {
		goto m
	}
	x = base.I32_div_u_s(l2, int32(100000000))
	if uint32(l2) <= 999999999 {
		goto n
	}
	i = 1
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(i)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bw)
	aB = l2 - x*100000000
	aC = 1000000
	aD = base.I32_div_u_s(aB, aC)
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<(uint(i)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bx)
	aE = aB - aD*aC
	aF = 10000
	aG = base.I32_div_u_s(aE, aF)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<(uint(i)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(by)
	aH = aE - aG*aF
	aI = 65535
	aJ = 100
	aK = base.I32_div_u_s(aH&aI, aJ)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(i)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bz)
	bA = int32(*(*uint16)(unsafe.Add(a, uint32((aH-aK*aJ)&aI<<(uint(i)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bA)
	f = c + 0
a:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	m.StepsLeft = e - 1
	aL = Fn6707(m, l0, b, f-b, c+-24)
	a = m.M
	e = m.StepsLeft
	if aL == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aL
p:
	aM = c + -28
	aN = c + -48
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aO = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if aO == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if aP == 0 {
		goto e
	}
	m.StepsLeft = e - 1
	bF = m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, aN, aM, l3)
	a = m.M
	e = m.StepsLeft
	y = bF
f:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	z = y
d:
	m.G0 = d - -64
	m.StepsLeft = e
	return z
o:
	y = 0
	goto f
h:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = *(*int64)(unsafe.Add(a, uint32(g+16)))
	G = base.B2i32(B&4 == 0) & base.B2i32(uint32(l2) < uint32(int32(uint32(base.I32_wrap_i64(B))>>5)))
	if G != 0 {
		goto q
	}
r:
	if G != 0 {
		z = 1
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = a3
	goto j
s:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aW = *(*int32)(unsafe.Add(a, uint32(g+24)))
	H = aW + l2<<3
	I = H + 16
	aR = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aR&-4294967296 != -506806140928 {
		l = I
		goto b
	}
	J = base.I32_wrap_i64(aR)
	if uint32(J) < 15 {
		l = I
		goto b
	}
	if B&16 == 0 {
		goto t
	}
	k = J - 14
	h = *(*int32)(unsafe.Add(a, uint32(g+32)))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = 48
	if L&N == N {
		goto u
	}
	O = 1023
	P = int32(uint32(L)>>11) & O
	if P != O {
		r = P
		goto g
	}
	m.StepsLeft = e - 1
	aZ = Fn1125(m, K)
	a = m.M
	e = m.StepsLeft
	r = aZ
g:
	if uint32(r) <= uint32(k) {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Q = int32(uint32(a1)>>6) & 31
	if uint32(k) < uint32(Q) {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	l = a2 + (k-Q)<<3
b:
	bL = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bL
	goto r
u:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX-12)))
	r = aY
	goto g
v:
	l = h + k<<3 + 16
	goto b
k:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l2<<(uint(S)%32) | S
	goto p
l:
	if uint32(l2) <= 9999 {
		goto w
	}
	t = base.I32_div_u_s(l2, int32(10000))
	if uint32(l2) <= 99999 {
		goto x
	}
	u = 1
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(t<<(uint(u)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bg)
	Z = l2 - t*10000
	aa = 65535
	ab = 100
	ac = base.I32_div_u_s(Z&aa, ab)
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(u)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bh)
	bi = int32(*(*uint16)(unsafe.Add(a, uint32((Z-ac*ab)&aa<<(uint(u)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bi)
	f = c + -4
	goto a
w:
	if uint32(l2) <= 99 {
		goto y
	}
	T = l2 & 65535
	s = base.I32_div_u_s(T, int32(100))
	if uint32(l2) <= 999 {
		goto z
	}
	U = 1
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(U)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bb)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32((l2-s*100)&65535<<(uint(U)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bc)
	f = c + -6
	goto a
y:
	if !(uint32(l2) <= 9) {
		a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l2<<1)+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(a7)
		f = c + -8
		goto a
	}
	a6 = l2 | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a6)
	f = c + -9
	goto a
z:
	a8 = s | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a8)
	a9 = base.I32_rem_u_s(T, int32(100))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ba)
	f = c + -7
	goto a
x:
	bd = t | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bd)
	V = base.I32_rem_u_s(l2, int32(10000))
	W = 100
	X = base.I32_div_u_s(V, W)
	Y = 1
	be = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(Y)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(be)
	bf = int32(*(*uint16)(unsafe.Add(a, uint32((V-X*W)&65535<<(uint(Y)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bf)
	f = c + -5
	goto a
m:
	v = base.I32_div_u_s(l2, int32(1000000))
	if !(uint32(l2) <= 9999999) {
		n = 1
		bn = int32(*(*uint16)(unsafe.Add(a, uint32(v<<(uint(n)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bn)
		ak = l2 - v*1000000
		al = 10000
		am = base.I32_div_u_s(ak, al)
		bo = int32(*(*uint16)(unsafe.Add(a, uint32(am<<(uint(n)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bo)
		an = ak - am*al
		ao = 65535
		ap = 100
		aq = base.I32_div_u_s(an&ao, ap)
		bp = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(n)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bp)
		bq = int32(*(*uint16)(unsafe.Add(a, uint32((an-aq*ap)&ao<<(uint(n)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bq)
		f = c + -2
		goto a
	}
	bj = v + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bj)
	ad = base.I32_rem_u_s(l2, int32(1000000))
	ae = 10000
	af = base.I32_div_u_s(ad, ae)
	w = 1
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(af<<(uint(w)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bk)
	ag = ad - af*ae
	ah = 65535
	ai = 100
	aj = base.I32_div_u_s(ag&ah, ai)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<(uint(w)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bl)
	bm = int32(*(*uint16)(unsafe.Add(a, uint32((ag-aj*ai)&ah<<(uint(w)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bm)
	f = c + -3
	goto a
n:
	br = x | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(br)
	ar = base.I32_rem_u_s(l2, int32(100000000))
	as = 1000000
	at = base.I32_div_u_s(ar, as)
	o = 1
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(o)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bs)
	au = ar - at*as
	av = 10000
	aw = base.I32_div_u_s(au, av)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<(uint(o)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bt)
	ax = au - aw*av
	ay = 65535
	az = 100
	aA = base.I32_div_u_s(ax&ay, az)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<(uint(o)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bu)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32((ax-aA*az)&ay<<(uint(o)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(bv)
	f = c + -1
	goto a
e:
	m.StepsLeft = e - 1
	bG = Fn6978(m, l0, l1, aN, aM, l3)
	a = m.M
	e = m.StepsLeft
	y = bG
	goto f
}
func Fn1342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, k, b, r, h, G, H, s, I, J, K, L, d, t, l, N int32
	var O, u, P, Q, R, S, T, U, V, W, X, i, v, w, x, p int32
	var Y, y, Z, j, z, aa, A, B, n int32
	var C, D, e, q, o int64
	var ab, f, E, g float64
	F = m.G0
	k = F - 16
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if r != 0 {
		j = r
		goto b
	}
	h = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G-16))))
	if H&8 != 0 {
		d = h
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if C&-4294967296 == -515396075520 {
		d = h
		goto a
	}
	s = base.I32_wrap_i64(C)
	if s == 0 {
		d = h
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(s+40)))
	if base.B2i32(D&8 == 0) == 0 {
		goto g
	}
	if D&16 == 0 {
		d = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if I != 0 {
		d = h
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if J != 0 {
		d = h
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if K != 0 {
		d = 1
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	d = base.B2i32(L != 0)
a:
	t = d
h:
	if t != 0 {
		goto i
	}
	l = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N-16))))
	if O&8 == l {
		j = l
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 25489056 {
		j = l
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if S == 0 {
		j = l
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(u+16)))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+8))))
	V = *(*int32)(unsafe.Add(a, uint32(b+32)))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(uint32(i) < 25493792)|base.B2i32(25494656 <= uint32(i)) != 0 {
		goto j
	}
	v = 25494368
	if uint32(i) < uint32(v) {
		goto k
	}
	w = v
l:
	if uint32(i) < 25494080 {
		goto m
	}
	x = w
n:
	p = base.I32_div_s(i-x, int32(24))
	if base.B2i32(14 < uint32(p))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(p)%32))&1 == 0) != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[4])))
	y = Y
p:
	Z = base.I32_div_u_s(U-V, y)
	j = Z
b:
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	if e&-2147483648 == -541165879296 {
		goto q
	}
	q = e & -4294967296
	if q == -523986010112 {
		o = 0
		goto d
	}
	if q == -541165879296 {
		g = base.F64_convert_i32_s(base.I32_wrap_i64(e))
		goto c
	}
	if uint64(e) < 18446743528248705024 {
		goto r
	}
	if q != -489626271744 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e))))
	if z&2048 == 0 {
		goto f
	}
	g = base.F64_convert_i32_u(int32(uint32(z) >> 16))
c:
	if base.F64_lt(g, float64(0))|base.F64_ge(g, float64(9.007199254740992e+15)) == 0 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
t:
	n = 0
e:
	m.G0 = k + 16
	m.StepsLeft = c
	return n
i:
	B = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 605, B, 1)
	a = m.M
	c = m.StepsLeft
	n = B
	goto e
g:
	t = 1
	goto h
o:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
j:
	y = 1
	goto p
k:
	w = 25494080
	goto l
m:
	x = 25493792
	goto n
d:
	if uint64(base.I64_extend_i32_u(j)) <= uint64(o) {
		goto u
	}
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(o)
	n = 1
	goto e
q:
	o = e & 2147483647
	goto d
s:
	o = base.I64_trunc_sat_f64_u(g)
	goto d
r:
	f = base.F64_reinterpret_i64(e)
v:
	if base.F64_eq(f, float64(0)) != 0 {
		g = float64(0)
		goto c
	}
	if base.F64_eq(f, f) != 0 {
		goto w
	}
	E = float64(0)
x:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		g = E
		goto c
	}
	g = base.F64_add(base.F64_trunc(f), float64(0))
	goto c
f:
	m.StepsLeft = c - 1
	aa = Fn1672(m, l0, l2, k+8)
	a = m.M
	c = m.StepsLeft
	if aa == 0 {
		goto t
	}
	ab = *(*float64)(unsafe.Add(a, uint32(k)+8))
	f = ab
	goto v
w:
	E = f
	goto x
u:
	A = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 596, A, 1)
	a = m.M
	c = m.StepsLeft
	n = A
	goto e
}
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	a := m.M
	var c, x, Q, R, y, z, S, k, A, d, l, T, b, B, C, D int32
	var g, E, F, n, U, V, G, H, o, p, q, I, J, W, r, f int32
	var s, K, h, L, N, t, X, Y, O int32
	var P, Z, aa, ab, u, v, ac, ad, i, j, ae, w int64
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = c & 7
	if x != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 192
	if R&y == y {
		goto g
	}
	z = 20
h:
	S = *(*int32)(unsafe.Add(a, uint32(c+z)))
	k = S
a:
	A = k * -1640531527
	if uint32(A) <= 1 {
		goto i
	}
	d = A & -2
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l == 0 {
		goto k
	}
	T = m.G0
	b = T - 16
	P = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	B = base.I32_wrap_i64(P) & 255
	C = int32(uint32(d) >> (uint(B) % 32))
	D = 2
	g = l + C<<(uint(D)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	E = 32 - B
	F = g + int32(1)<<(uint(E)%32)<<(uint(D)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto l
	}
	if n&-2 != d {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if U != c {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = aa
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	m.StepsLeft = e
	return
f:
	if x != 4 {
		k = c * -1640531527
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c^4)+8))
	k = Q
	goto a
g:
	z = 28
	goto h
i:
	d = -2
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	m.StepsLeft = e
	return
l:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = Z
	goto c
b:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(V)
	G = -1
	ab = *(*int64)(unsafe.Add(a, uint32(b)))
	H = g
	o = n
	p = l
	q = 1
	I = C
	J = 0
	u = P
	v = ab
m:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if J != 0 {
		r = b
		f = p
		i = u
		j = v
		s = 1
		goto d
	}
	if o == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = o | 1
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = b + 8
	f = W
	i = ad
	j = v
	s = 0
d:
	K = (q + I) & int32(int64(G<<(uint(E)%32))^int64(G))
	h = f + K<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if f != 0 {
		goto o
	}
	L = 0
p:
	N = h + L<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t != 0 {
		goto q
	}
	O = r
r:
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	ae = *(*int64)(unsafe.Add(a, uint32(O)))
	w = ae
	goto c
n:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	r = b
	f = p
	i = u
	j = ac
	s = 1
	goto d
o:
	L = int32(1) << (uint(32-base.I32_wrap_i64(i)&255) % 32)
	goto p
e:
	H = h
	o = t
	p = f
	q = q + 1
	I = K
	J = s
	u = i
	v = j
	goto m
q:
	if t&-2 != d {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(N)))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if X != Y {
		goto e
	}
	O = b + 8
	goto r
}
func Fn1488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, h, k, p, E, F, G, H, I, e, q, J, r, K, L, N int32
	var O, P, Q, c, l, R, s, S, t, u, T, U, v, w, V, W int32
	var g, d, x, X, Y, Z, y, z, aa, ab, ac, ad, f, A, n int32
	var j, ae, i, B, C int64
	var o float64
	D = m.G0
	h = D - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j&-4294967296 != -498216206336 {
		i = j
		goto d
	}
	k = base.I32_wrap_i64(j)
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 25361976 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if G&48 != 0 {
		i = j
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I != 25437567 {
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if J&48 != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if K != 25437567 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+672))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if N == P {
		goto k
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if Q != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	l = c & -1048576
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if R != 0 {
		g = c
		goto b
	}
	s = l - -64
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(c)>>6)&16380-256)))))
	t = int32(uint32(c) >> 3)
	if int32(uint32(S)>>(uint(t)%32))&1 != 0 {
		g = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if T != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if U == 1 {
		g = c
		goto b
	}
	v = 1
	w = t&131071 + v
	V = 0
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(w)>>3)&32764-256)))))
	if int32(uint32(W)>>(uint(w)%32))&v == V {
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
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 25361976 {
		A = d
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	i = ae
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
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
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
	B = 1000
	C = base.I64_rem_s(base.I64_trunc_sat_f64_s(o), B)
	*(*int64)(unsafe.Add(a, uint32(l1))) = (C>>63&B+C)&4294967295 | -541165879296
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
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
	aa = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	f = ad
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
	*(*int64)(unsafe.Add(a, uint32(l1))) = 9221120237041090560
	goto A
}
func Fn1606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, f, J, K, L, s, N, O, P, j, Q, R, S, T, U int32
	var t, l, V, W, X, u, v, Y, w, n, x, y, Z, aa, ab, ac int32
	var z, ad, c, ae, A, B, af, ag, C, o, D, ah, E, ai, aj, ak int32
	var al, e, F, G, k, p, am, an, ao int32
	var q, g, i, ap, H, r int64
	var h float64
	_, _, _ = O, R, am
	I = m.G0
	d = I - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	if f != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	t = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(base.B2i32(q == -506806140923))
	if q&-4294967296 != -498216206336 {
		goto e
	}
	l = base.I32_wrap_i64(q)
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 25377296 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if ab&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn5044(m, l0, 801, 805, d+8)
	a = m.M
	b = m.StepsLeft
	k = ac
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p != 0 {
		goto j
	}
k:
	m.G0 = d + 32
	m.StepsLeft = b
	return k
g:
	J = 8506844
	K = 8424359
	L = d + 20
	s = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(N) <= uint32(s) {
		goto l
	}
m:
	O = 4
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	j = P + s*40
	Q = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(J))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(K))
	R = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(L))
	S = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(S))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(Q))
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	U = T + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(U))
	goto h
l:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto m
f:
	k = 0
	goto c
e:
	z = d + 8
	ad = m.G0
	c = ad - 32
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae - 16
	H = *(*int64)(unsafe.Add(a, uint32(A)))
	if H&-4294967296 == -498216206336 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	o = Fn6416(m, l0, 1, A, 25355324)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 32
	goto f
i:
	if l1 != 0 {
		goto p
	}
	u = 8637704
q:
	g = *(*int64)(unsafe.Add(a, uint32(u)))
	if g&-4294967296 == -489626271744 {
		goto r
	}
	if 18446743528248705023 < uint64(g) {
		i = g
		goto b
	}
	h = base.F64_reinterpret_i64(g)
	n = 0
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == n)|base.B2i32(9218868437227405311 < uint64(g&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == n)|base.F64_ne(h, base.F64_trunc(h))) == n {
		goto s
	}
	if base.F64_eq(h, h) != 0 {
		i = g
		goto b
	}
	i = 9221120237041090560
b:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	x = 24
	if uint32(l1) <= 1 {
		goto t
	}
	y = l2 + x
u:
	m.StepsLeft = b - 1
	Z = Fn1607(m, l, l0, d+x, y)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		k = 0
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ap
	k = 1
	goto c
p:
	u = t
	goto q
r:
	v = base.I32_wrap_i64(g)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if Y&8 != 0 {
		i = g
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn6706(m, l0, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto f
	}
	i = base.I64_extend_i32_u(w) | -489626271744
	goto b
s:
	i = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(h)) | -541165879296
	goto b
t:
	y = 8637704
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	D = Fn5683(m, l0, B, c+28)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto w
	}
x:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	if F == G {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto d
n:
	B = base.I32_wrap_i64(H)
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	if base.B2i32(C == 25515568)|base.B2i32(C == 25515592) != 0 {
		goto v
	}
	goto o
w:
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	r = *(*int64)(unsafe.Add(a, uint32(ah-8)))
	if 18446743528248705024 <= uint64(r) {
		goto y
	}
	E = 0
z:
	switch E {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto A
	case 6:
		goto B
	case 8:
		goto C
	case 10:
		goto D
	case 12:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto x
C:
	e = 8477382
	goto a
D:
	e = 8534366
	goto a
E:
	ai = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto a
F:
	e = 8411591
	goto a
H:
	e = 8479425
	goto a
G:
	e = 8493787
	goto a
A:
	e = 8480040
	goto a
B:
	e = 8529440
	goto a
y:
	E = base.I32_wrap_i64(int64(uint64(r)>>32)) & 15
	goto z
j:
	am = 8
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	ao = an - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+8)), uint32(ao))
	goto k
}
func Fn1632(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, D, aq, q, E, ar, F, as, at, au, av, G, H, aw, I int32
	var ax, ay, r, az, f, v, J, K, aA, e, L, h, i, N, O, P int32
	var aB, aC, Q, w, aD, aE, aF, R, S, T, U, aG, V, aH, aI, aJ int32
	var s, aK, aL, aM, W, X, d, aN, aO, x, Y, aP, g, aQ, Z, aa int32
	var o, aR, y, j, z, aS, aT, ab, ac, aU, aV, aW, aX, aY, aZ, A int32
	var ad, k, l, ae, a0, af, t, ag, a1, B, ah, a2, ai, aj, ak, a3 int32
	var C, al, a4, am, an, a5, a6, a7, a8, a9, p, ba, bb, ao int32
	var n, u int64
	ap = m.G0
	c = ap - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(D)+72))
	q = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = *(*int32)(unsafe.Add(a, uint32(q)+1016))
	if E == 0 {
		goto k
	}
	ao = E
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return ao
k:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+344))
	if ar != 0 {
		goto m
	}
	F = D + 72
	m.StepsLeft = b - 1
	as = Fn6632(m, l0, F, 43, 1)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	av = *(*int32)(unsafe.Add(a, uint32(au+56)))
	G = av
o:
	H = *(*int32)(unsafe.Add(a, uint32(G)+348))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	if H == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	ax = 21
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 1
	ay = 25377296
	r = c + 12
	az = m.G0
	f = az - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if J == 45 {
		goto q
	}
	e = J
r:
	switch e {
	case 0, 9, 10, 11:
		goto s
	case 1:
		goto t
	case 2, 3, 4:
		h = 0
		i = e
		goto a
	case 5, 6, 7:
		goto u
	default:
	case 13, 14, 15:
		goto v
	case 17, 18, 19:
		goto w
	case 21, 22, 23:
		goto x
	case 25, 26, 27:
		L = e
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	ao = p
	goto l
m:
	G = q
	goto o
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	p = 0
	goto b
p:
	p = 0
	goto b
y:
	if d != 0 {
		goto z
	}
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+796))
	if aO != 0 {
		goto B
	}
C:
	if d == 0 {
		goto D
	}
	ad = q + 1016
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	k = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if k == 0 {
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	l = k + 128
	ae = c + 12
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if a0 != 1 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = *(*int32)(unsafe.Add(a, uint32(k)+256))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ag != 0 {
		goto E
	}
F:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if ak != 0 {
		goto G
	}
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if a5 != 0 {
		goto I
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(a8) < uint32(a9) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 20)
	a = m.M
	b = m.StepsLeft
c:
	p = d
	goto b
a:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	if O == N {
		w = N
		goto g
	}
	P = 0
	aB = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if aB == P {
		w = P
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if aC&128 != 0 {
		goto J
	}
	Q = 1
K:
	w = Q
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, ay, aD, aE, h, aF)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	if R != 0 {
		goto L
	}
	W = T
	X = S
	d = I
M:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	m.G0 = f + 16
	goto y
u:
	h = 2
	i = e
	goto a
e:
	h = 16
	i = L
	goto a
q:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if 16 < uint32(K) {
		L = 25
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[8]))))
	e = aA
	goto r
x:
	h = 12
	i = e
	goto a
w:
	h = 8
	i = e
	goto a
t:
	h = 7
	i = e
	goto a
v:
	h = 6
	i = e
	goto a
s:
	h = 4
	i = e
	goto a
J:
	Q = 2
	goto K
L:
	U = 1
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if aG != 0 {
		s = U
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	if V == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if aH == 0 {
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if aI&16 == 0 {
		s = U
		goto d
	}
h:
	if v == 0 {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	s = aJ & 1
d:
	m.StepsLeft = b - 1
	aK = Fn1633(m, l0, (i+w)&255, s, f+12, v)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = aM
	X = aL
	d = aK
	goto M
N:
	s = 0
	goto d
z:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = n
	*(*int64)(unsafe.Add(a, uint32(d+16))) = n
	*(*int64)(unsafe.Add(a, uint32(d - -64))) = n
	u = -541165879296
	*(*int64)(unsafe.Add(a, uint32(d+56))) = u
	*(*int64)(unsafe.Add(a, uint32(d+48))) = u
	*(*int64)(unsafe.Add(a, uint32(d+40))) = u
	*(*int64)(unsafe.Add(a, uint32(d+32))) = u
	*(*int64)(unsafe.Add(a, uint32(d+72))) = n
	*(*int64)(unsafe.Add(a, uint32(d+80))) = n
	*(*int64)(unsafe.Add(a, uint32(d+88))) = n
	*(*int64)(unsafe.Add(a, uint32(d+96))) = -515396075520
	goto A
B:
	x = c + 28
	Y = 0
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+248))
	*(*int32)(unsafe.Add(a, uint32(Z)+248)) = Y
	if aa == Y {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+1100))
	if 1 < aR {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+160))
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = y + 1
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	if aS != 0 {
		A = y
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if aT == 4 {
		A = y
		goto j
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ab)
	ac = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j + ac
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aV, j, g+ac)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+160))
	A = aZ - ab
j:
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = A
i:
	m.G0 = g + 16
	goto C
D:
	p = 0
	goto b
O:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	B = a1
	ah = ag << 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(af-a2) <= 1048575 {
		goto c
	}
	ai = 4
	aj = ah - ai
	if aj != 0 {
		B = B + ai
		ah = aj
		goto P
	}
	goto F
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+80))
	C = a3
	al = ak << 2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(af-a4) <= 1048575 {
		goto c
	}
	am = 4
	an = al - am
	if an != 0 {
		C = C + am
		al = an
		goto Q
	}
	goto H
I:
	m.StepsLeft = b - 1
	a6 = Fn1535(m, l, k+156)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto O
	}
	goto f
	goto f
}
func Fn1635(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, e, c, H, ae, ct, cu, af, cv, ag, ah, I, ai, cw, aj, cx int32
	var cy, cz, f, ak, J, al, cA, am, an, cB, cC, K, cD, cE, o, cF int32
	var ao, L, p, ap, j, aq, ar, as, N, at, au, av, cG, cH, aw, ax int32
	var O, ay, az, aA, aB, aC, cI, aD, u, k, aE, aF, cJ, P, Q, v int32
	var aG, aH, cK, cL, aI, aJ, aK, aL, aM, R, cM, q, aN, S, aO, cN int32
	var aP, aQ, cO, cP, T, cQ, cR, r, cS, aR, U, s, aS, l, aT, aU int32
	var aV, V, aW, aX, aY, cT, cU, aZ, a0, W, a1, a2, a3, a4, a5, cV int32
	var a6, w, n, a7, a8, cW, X, Y, x, a9, ba, cX, cY, bb, bc, bd int32
	var be, bf, Z, cZ, t, bg, bh, bi, bj, bk, aa, bl, c0, ab, ac, bm int32
	var y, bn, c1, bo, d, c2, g, bp, bq, br, bs, z, bt, bu, bv, bw int64
	var bx, by, h, A, bz, B, bA, bB, bC, bD, C, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, D, b0, b1, b2, b3, b4, b5, i, E, b6, F, b7, b8, b9, ca int64
	var G, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs int64
	ad = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	H = l1 + 24
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	if ae == ad {
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+48))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32, int32, int32, int32))(m, e+-40, l0, e+-56, 8536540)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if af == cv {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(af)
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if ag != 0 {
		goto m
	}
n:
	m.G0 = c - -64
	m.StepsLeft = b
	return
m:
	ah = l1 + 80
	I = ad
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = I << 4
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = ai + cw
	y = *(*int64)(unsafe.Add(a, uint32(aj)))
	if y == -506806140922 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8501812
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = y
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + -4
	m.StepsLeft = b - 1
	Fn3522(m, e+-40, e+-16, e+-52)
	a = m.M
	b = m.StepsLeft
	bn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if bn == c1 {
		goto p
	}
	bo = bn
q:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if cy != 0 {
		goto r
	}
	d = y
s:
	c2 = *(*int64)(unsafe.Add(a, uint32(aj)))
	if d == c2 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	f = cz + ai
	g = *(*int64)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(ah)))
	bp = *(*int64)(unsafe.Add(a, uint32(ak)))
	bq = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	J = 0
	br = int64(uint64(g+498216206336) >> 32)
	if uint64(br) <= 3 {
		goto t
	}
	aA = -1640531527
	q = (base.I32_wrap_i64(int64(uint64(g)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(g)*aA, int32(5))) * aA
a:
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	bW = *(*int64)(unsafe.Add(a, uint32(aN)))
	bX = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	S = 0
	bY = int64(uint64(d+498216206336) >> 32)
	if uint64(bY) <= 3 {
		goto u
	}
	a3 = -1640531527
	t = (base.I32_wrap_i64(int64(uint64(d)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(d)*a3, int32(5))) * a3
b:
	*(*int64)(unsafe.Add(a, uint32(f))) = d
	bg = -1640531527
	bh = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bi = int32(uint32(q*bg) >> (uint(bh) % 32))
	bj = int32(uint32(t*bg) >> (uint(bh) % 32))
	if bi == bj {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aa = bk + bi<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if f != bl {
		aa = bl + 8
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	ab = bk + bj<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(f) < uint32(ac) {
		ab = ac + 8
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = f
c:
	bm = I + 1
	if bm != ag {
		I = bm
		goto o
	}
	goto n
p:
	bo = y
	goto q
r:
	d = bo
	goto s
d:
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	q = (int32(uint32(cM)>>3)&1 ^ base.I32_rotl(R, int32(5))) * -1640531527
	goto a
g:
	if uint32(j) <= uint32(k) {
		R = u
		goto d
	}
	aE = 1
	aF = k + aE
	if k&aE != 0 {
		goto x
	}
	P = k
	Q = u
y:
	if aF == j {
		R = Q
		goto d
	}
	v = P + p
	aG = Q
	aH = P - j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aI = 5
	aJ = -1640531527
	aK = (cK ^ base.I32_rotl((cL^base.I32_rotl(aG, aI))*aJ, aI)) * aJ
	aL = 2
	aM = aH + aL
	if aM != 0 {
		v = v + aL
		aG = aK
		aH = aM
		goto z
	}
	R = aK
	goto d
h:
	u = aD
	k = (j-1)&-4 + 4
	goto g
i:
	cI = *(*int32)(unsafe.Add(a, uint32(aB+p)))
	aD = (cI ^ base.I32_rotl(aC, int32(5))) * -1640531527
	goto h
A:
	if as&ar == 0 {
		aD = O
		goto h
	}
	aB = ay
	aC = O
	goto i
t:
	switch base.I32_wrap_i64(br) - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	bs = bq ^ 7237128888997146477
	z = 13
	bt = bs + (bp ^ 8317987319222330741)
	bu = base.I64_rotl(bs, z) ^ bt
	bv = g & 4294967295
	bw = bv ^ bq ^ 8387220255154660723
	bx = bw + (bp ^ 7816392313619706465)
	by = bu + bx
	h = 32
	A = 16
	bz = bx ^ base.I64_rotl(bw, A)
	B = 21
	bA = bz + base.I64_rotl(bt, h)
	bB = base.I64_rotl(bz, B) ^ bA
	bC = base.I64_rotl(by, h) ^ 255 + bB
	bD = bC ^ base.I64_rotl(bB, A)
	C = 17
	bE = by ^ base.I64_rotl(bu, C)
	bF = bE + (bA ^ bv)
	bG = bD + base.I64_rotl(bF, h)
	bH = base.I64_rotl(bD, B) ^ bG
	bI = base.I64_rotl(bE, z) ^ bF
	bJ = bC + bI
	bK = bH + base.I64_rotl(bJ, h)
	bL = bJ ^ base.I64_rotl(bI, C)
	bM = bL + bG
	bN = base.I64_rotl(bL, z) ^ bM
	bO = bK + bN
	bP = bO ^ base.I64_rotl(bN, C)
	bQ = base.I64_rotl(bH, A) ^ bK
	bR = bQ + base.I64_rotl(bM, h)
	bS = base.I64_rotl(bP, z) ^ (bP + bR)
	bT = base.I64_rotl(bQ, B) ^ bR
	bU = bT + base.I64_rotl(bO, h)
	bV = bU + bS
	q = base.I32_wrap_i64(base.I64_rotl(bS, C) ^ int64(uint64(bV)>>(uint(h)%64)) ^ base.I64_rotl(base.I64_rotl(bT, A)^bU, B) ^ bV)
	goto a
B:
	K = base.I32_wrap_i64(g)
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if cD&1 != 0 {
		goto E
	}
	o = K
F:
	cF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(ao) < 3 {
		goto G
	}
	L = cF
H:
	if L != 0 {
		goto I
	}
	p = 4
J:
	ap = 0
	j = ao << 2
	if j == ap {
		u = J
		k = ap
		goto g
	}
	aq = int32(uint32(j-1) >> 2)
	if aq == 0 {
		goto K
	}
	ar = 1
	as = aq + ar
	N = 0
	at = J
	au = as & 2147483646
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = N + p
	cG = *(*int32)(unsafe.Add(a, uint32(av+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = 5
	ax = -1640531527
	O = (cG ^ base.I32_rotl((cH^base.I32_rotl(at, aw))*ax, aw)) * ax
	ay = N + 8
	az = au - 2
	if az != 0 {
		N = ay
		at = O
		au = az
		goto L
	}
	goto A
D:
	cC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g))+8))
	q = cC
	goto a
C:
	al = base.I32_wrap_i64(g)
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 192
	if cA&am == am {
		goto M
	}
	an = 20
N:
	cB = *(*int32)(unsafe.Add(a, uint32(al+an)))
	q = cB
	goto a
M:
	an = 28
	goto N
E:
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	o = cE & -8
	goto F
G:
	L = o + 8
	goto H
I:
	p = L
	goto J
K:
	aB = 0
	aC = J
	goto i
x:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+p))))
	P = aF
	Q = (cJ ^ base.I32_rotl(u, int32(5))) * -1640531527
	goto y
e:
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	t = (int32(uint32(cZ)>>3)&1 ^ base.I32_rotl(Z, int32(5))) * -1640531527
	goto b
j:
	if uint32(l) <= uint32(n) {
		Z = w
		goto e
	}
	a7 = 1
	a8 = n + a7
	if n&a7 != 0 {
		goto O
	}
	X = n
	Y = w
P:
	if a8 == l {
		Z = Y
		goto e
	}
	x = X + s
	a9 = Y
	ba = X - l
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bb = 5
	bc = -1640531527
	bd = (cX ^ base.I32_rotl((cY^base.I32_rotl(a9, bb))*bc, bb)) * bc
	be = 2
	bf = ba + be
	if bf != 0 {
		x = x + be
		a9 = bd
		ba = bf
		goto Q
	}
	Z = bd
	goto e
k:
	w = a6
	n = (l-1)&-4 + 4
	goto j
l:
	cV = *(*int32)(unsafe.Add(a, uint32(a4+s)))
	a6 = (cV ^ base.I32_rotl(a5, int32(5))) * -1640531527
	goto k
R:
	if aV&aU == 0 {
		a6 = W
		goto k
	}
	a4 = a1
	a5 = W
	goto l
u:
	switch base.I32_wrap_i64(bY) - 1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	bZ = bX ^ 7237128888997146477
	D = 13
	b0 = bZ + (bW ^ 8317987319222330741)
	b1 = base.I64_rotl(bZ, D) ^ b0
	b2 = d & 4294967295
	b3 = b2 ^ bX ^ 8387220255154660723
	b4 = b3 + (bW ^ 7816392313619706465)
	b5 = b1 + b4
	i = 32
	E = 16
	b6 = b4 ^ base.I64_rotl(b3, E)
	F = 21
	b7 = b6 + base.I64_rotl(b0, i)
	b8 = base.I64_rotl(b6, F) ^ b7
	b9 = base.I64_rotl(b5, i) ^ 255 + b8
	ca = b9 ^ base.I64_rotl(b8, E)
	G = 17
	cb = b5 ^ base.I64_rotl(b1, G)
	cc = cb + (b7 ^ b2)
	cd = ca + base.I64_rotl(cc, i)
	ce = base.I64_rotl(ca, F) ^ cd
	cf = base.I64_rotl(cb, D) ^ cc
	cg = b9 + cf
	ch = ce + base.I64_rotl(cg, i)
	ci = cg ^ base.I64_rotl(cf, G)
	cj = ci + cd
	ck = base.I64_rotl(ci, D) ^ cj
	cl = ch + ck
	cm = cl ^ base.I64_rotl(ck, G)
	cn = base.I64_rotl(ce, E) ^ ch
	co = cn + base.I64_rotl(cj, i)
	cp = base.I64_rotl(cm, D) ^ (cm + co)
	cq = base.I64_rotl(cn, F) ^ co
	cr = cq + base.I64_rotl(cl, i)
	cs = cr + cp
	t = base.I32_wrap_i64(base.I64_rotl(cp, G) ^ int64(uint64(cs)>>(uint(i)%64)) ^ base.I64_rotl(base.I64_rotl(cq, E)^cr, F) ^ cs)
	goto b
S:
	T = base.I32_wrap_i64(d)
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if cQ&1 != 0 {
		goto V
	}
	r = T
W:
	cS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(aR) < 3 {
		goto X
	}
	U = cS
Y:
	if U != 0 {
		goto Z
	}
	s = 4
aa:
	aS = 0
	l = aR << 2
	if l == aS {
		w = S
		n = aS
		goto j
	}
	aT = int32(uint32(l-1) >> 2)
	if aT == 0 {
		goto ab
	}
	aU = 1
	aV = aT + aU
	V = 0
	aW = S
	aX = aV & 2147483646
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = V + s
	cT = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 5
	a0 = -1640531527
	W = (cT ^ base.I32_rotl((cU^base.I32_rotl(aW, aZ))*a0, aZ)) * a0
	a1 = V + 8
	a2 = aX - 2
	if a2 != 0 {
		V = a1
		aW = W
		aX = a2
		goto ac
	}
	goto R
U:
	cP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d))+8))
	t = cP
	goto b
T:
	aO = base.I32_wrap_i64(d)
	cN = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = 192
	if cN&aP == aP {
		goto ad
	}
	aQ = 20
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(aO+aQ)))
	t = cO
	goto b
ad:
	aQ = 28
	goto ae
V:
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	r = cR & -8
	goto W
X:
	U = r + 8
	goto Y
Z:
	s = U
	goto aa
ab:
	a4 = 0
	a5 = S
	goto l
O:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(n+s))))
	X = a8
	Y = (cW ^ base.I32_rotl(w, int32(5))) * -1640531527
	goto P
}
func Fn1660(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, D, aq, q, E, ar, F, as, at, au, av, G, H, aw, I int32
	var ax, ay, r, az, f, v, J, K, aA, e, L, h, i, N, O, P int32
	var aB, aC, Q, w, aD, aE, aF, R, S, T, U, aG, V, aH, aI, aJ int32
	var s, aK, aL, aM, W, X, d, aN, aO, x, Y, aP, g, aQ, Z, aa int32
	var o, aR, y, j, z, aS, aT, ab, ac, aU, aV, aW, aX, aY, aZ, A int32
	var ad, k, l, ae, a0, af, t, ag, a1, B, ah, a2, ai, aj, ak, a3 int32
	var C, al, a4, am, an, a5, a6, a7, a8, a9, p, ba, bb, ao int32
	var n, u int64
	ap = m.G0
	c = ap - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(D)+72))
	q = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	E = *(*int32)(unsafe.Add(a, uint32(q)+1020))
	if E == 0 {
		goto k
	}
	ao = E
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return ao
k:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+352))
	if ar != 0 {
		goto m
	}
	F = D + 72
	m.StepsLeft = b - 1
	as = Fn6632(m, l0, F, 44, 1)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	av = *(*int32)(unsafe.Add(a, uint32(au+56)))
	G = av
o:
	H = *(*int32)(unsafe.Add(a, uint32(G)+356))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	if H == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	ax = 21
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 1
	ay = 25377320
	r = c + 12
	az = m.G0
	f = az - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if J == 45 {
		goto q
	}
	e = J
r:
	switch e {
	case 0, 9, 10, 11:
		goto s
	case 1:
		goto t
	case 2, 3, 4:
		h = 0
		i = e
		goto a
	case 5, 6, 7:
		goto u
	default:
	case 13, 14, 15:
		goto v
	case 17, 18, 19:
		goto w
	case 21, 22, 23:
		goto x
	case 25, 26, 27:
		L = e
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	ao = p
	goto l
m:
	G = q
	goto o
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	p = 0
	goto b
p:
	p = 0
	goto b
y:
	if d != 0 {
		goto z
	}
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+796))
	if aO != 0 {
		goto B
	}
C:
	if d == 0 {
		goto D
	}
	ad = q + 1020
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	k = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if k == 0 {
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	l = k + 128
	ae = c + 12
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if a0 != 1 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = *(*int32)(unsafe.Add(a, uint32(k)+256))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ag != 0 {
		goto E
	}
F:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if ak != 0 {
		goto G
	}
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if a5 != 0 {
		goto I
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(a8) < uint32(a9) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 20)
	a = m.M
	b = m.StepsLeft
c:
	p = d
	goto b
a:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	if O == N {
		w = N
		goto g
	}
	P = 0
	aB = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if aB == P {
		w = P
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if aC&128 != 0 {
		goto J
	}
	Q = 1
K:
	w = Q
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, ay, aD, aE, h, aF)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	if R != 0 {
		goto L
	}
	W = T
	X = S
	d = I
M:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	m.G0 = f + 16
	goto y
u:
	h = 2
	i = e
	goto a
e:
	h = 16
	i = L
	goto a
q:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if 16 < uint32(K) {
		L = 25
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[8]))))
	e = aA
	goto r
x:
	h = 12
	i = e
	goto a
w:
	h = 8
	i = e
	goto a
t:
	h = 7
	i = e
	goto a
v:
	h = 6
	i = e
	goto a
s:
	h = 4
	i = e
	goto a
J:
	Q = 2
	goto K
L:
	U = 1
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if aG != 0 {
		s = U
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	if V == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if aH == 0 {
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if aI&16 == 0 {
		s = U
		goto d
	}
h:
	if v == 0 {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	s = aJ & 1
d:
	m.StepsLeft = b - 1
	aK = Fn1633(m, l0, (i+w)&255, s, f+12, v)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = aM
	X = aL
	d = aK
	goto M
N:
	s = 0
	goto d
z:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = n
	*(*int64)(unsafe.Add(a, uint32(d+16))) = n
	*(*int64)(unsafe.Add(a, uint32(d - -64))) = n
	u = -541165879296
	*(*int64)(unsafe.Add(a, uint32(d+56))) = u
	*(*int64)(unsafe.Add(a, uint32(d+48))) = u
	*(*int64)(unsafe.Add(a, uint32(d+40))) = u
	*(*int64)(unsafe.Add(a, uint32(d+32))) = u
	*(*int64)(unsafe.Add(a, uint32(d+72))) = n
	*(*int64)(unsafe.Add(a, uint32(d+80))) = n
	*(*int64)(unsafe.Add(a, uint32(d+88))) = n
	*(*int64)(unsafe.Add(a, uint32(d+96))) = -515396075520
	goto A
B:
	x = c + 28
	Y = 0
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+248))
	*(*int32)(unsafe.Add(a, uint32(Z)+248)) = Y
	if aa == Y {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+1100))
	if 1 < aR {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+160))
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = y + 1
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	if aS != 0 {
		A = y
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if aT == 4 {
		A = y
		goto j
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(ab)
	ac = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j + ac
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aV, j, g+ac)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+160))
	A = aZ - ab
j:
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = A
i:
	m.G0 = g + 16
	goto C
D:
	p = 0
	goto b
O:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	B = a1
	ah = ag << 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(af-a2) <= 1048575 {
		goto c
	}
	ai = 4
	aj = ah - ai
	if aj != 0 {
		B = B + ai
		ah = aj
		goto P
	}
	goto F
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+80))
	C = a3
	al = ak << 2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(af-a4) <= 1048575 {
		goto c
	}
	am = 4
	an = al - am
	if an != 0 {
		C = C + am
		al = an
		goto Q
	}
	goto H
I:
	m.StepsLeft = b - 1
	a6 = Fn1535(m, l, k+156)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto O
	}
	goto f
	goto f
}
func Fn1693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, d, k, V, aK, s, l, W, X, G, H, I, J, Y, Z float64
	var aa, ab, aL, n, t, ac, o, ad, p, ae, af, q, r, ag, h, e float64
	var K, u, ah, L, ai, aj, N, O float64
	var ak, aM, c, al, v, aN, aO, w, am, an, ao, aP, ap, aq, ar, as int32
	var P, Q, R, at, au, aQ, av, f, g, aR, aw, ax, x, j, ay, az int32
	var aA, y, i, z, aB, aC, aD, A, S, B, C int32
	var D, E, F, aE, aF, aG, aH, aI, aJ int64
	_ = aR
	T = float64(0)
	ak = 0
	aM = m.G0
	c = aM - 16
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch al {
	case 0:
		aa = T
		goto g
	default:
	case 2:
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = aO
	d = T
	k = float64(1)
	am = ak
	an = ak
	ao = al
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int64)(unsafe.Add(a, uint32(w)))
	if uint64(E) <= 18446743536838639615 {
		goto j
	}
	m.StepsLeft = b - 1
	aP = Fn1672(m, l0, w, c+8)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto k
	}
	aK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	s = aK
l:
	l = base.F64_abs(s)
	ap = am | base.F64_eq(l, math.Float64frombits(uint64(0x7ff0000000000000)))
	aq = 1
	ar = an | base.F64_ne(s, s)
	if ap&aq|ar&aq == 0 {
		goto m
	}
	I = d
	J = k
	Q = ap
	R = ar
n:
	at = ao - 1
	if at != 0 {
		w = w + 8
		d = I
		k = J
		am = Q
		an = R
		ao = at
		goto i
	}
	if R&1 != 0 {
		goto o
	}
	Y = base.F64_mul(I, base.F64_sqrt(J))
p:
	if Q&1 != 0 {
		goto q
	}
	Z = Y
r:
	aa = Z
g:
	*(*float64)(unsafe.Add(a, uint32(l2))) = aa
s:
	C = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return C
b:
	F = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if uint64(F) <= 18446743536838639615 {
		goto t
	}
	au = 0
	m.StepsLeft = b - 1
	aQ = Fn1672(m, l0, v+8, c)
	a = m.M
	b = m.StepsLeft
	if aQ == au {
		C = au
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(c)))
	n = aL
u:
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aE = 32
	av = 2147483647
	f = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(n))>>(uint(aE)%64))) & av
	g = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(t))>>(uint(aE)%64))) & av
	aR = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto v
	}
	ac = n
w:
	o = base.F64_abs(ac)
	if uint32(g) < uint32(f) {
		goto x
	}
	ad = t
y:
	p = base.F64_abs(ad)
	aw = f - g
	ax = aw >> 31
	if 62914561 <= aw^ax-ax {
		goto z
	}
	if uint32(f) < uint32(g) {
		goto A
	}
	x = g
B:
	if uint32(g) < uint32(f) {
		goto C
	}
	j = g
D:
	if 1596981249 <= uint32(j) {
		goto E
	}
	q = p
	r = o
	y = j
	i = x
	z = 0
F:
	if 548405247 < i {
		h = q
		e = r
		A = y
		S = i
		B = z
		goto c
	}
	if i <= 1048575 {
		goto G
	}
	aH = 4294967295
	aB = 629145600
	aC = i + aB
	aI = 32
	aD = y + aB
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(q)&aH | base.I64_extend_i32_u(aD)<<(uint(aI)%64))
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(r)&aH | base.I64_extend_i32_u(aC)<<(uint(aI)%64))
	A = aD
	S = aC
	B = z - 600
c:
	K = base.F64_sub(h, e)
	if base.F64_lt(e, K) != 0 {
		goto H
	}
	aJ = 32
	ah = base.F64_reinterpret_i64(base.I64_extend_i32_u(S) << (uint(aJ) % 64))
	L = base.F64_reinterpret_i64(base.I64_extend_i32_u(A - -1048576) << (uint(aJ) % 64))
	ai = base.F64_sub(base.F64_mul(ah, L), base.F64_sub(base.F64_mul(K, base.F64_neg(K)), base.F64_add(base.F64_mul(base.F64_sub(e, ah), L), base.F64_mul(e, base.F64_sub(base.F64_add(h, h), L)))))
I:
	aj = base.F64_sqrt(ai)
	if B == 0 {
		N = aj
		goto d
	}
	N = base.F64_mul(aj, base.F64_reinterpret_i64(base.I64_extend_i32_u(B<<20+1072693248)<<32))
d:
	O = N
e:
	*(*float64)(unsafe.Add(a, uint32(l2))) = O
	goto s
k:
	C = 0
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int64)(unsafe.Add(a, uint32(v)))
	if uint64(D) <= 18446743536838639615 {
		goto J
	}
	m.StepsLeft = b - 1
	aN = Fn1672(m, l0, v, c+8)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto b
	}
	C = 0
	goto a
J:
	if uint64(D) < 18446743528248705024 {
		goto K
	}
	U = base.F64_convert_i32_s(base.I32_wrap_i64(D))
L:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = U
	goto b
K:
	U = base.F64_reinterpret_i64(D)
	goto L
j:
	if uint64(E) < 18446743528248705024 {
		goto M
	}
	V = base.F64_convert_i32_s(base.I32_wrap_i64(E))
N:
	s = V
	goto l
M:
	V = base.F64_reinterpret_i64(E)
	goto N
m:
	if base.F64_lt(d, l) != 0 {
		goto O
	}
	as = 0
	if base.F64_eq(d, float64(0)) != 0 {
		G = d
		H = k
		P = as
		goto f
	}
	X = base.F64_div(l, d)
	G = d
	H = base.F64_add(k, base.F64_mul(X, X))
	P = as
f:
	I = G
	J = H
	Q = P
	R = 0
	goto n
O:
	W = base.F64_div(d, l)
	G = l
	H = base.F64_add(base.F64_mul(W, base.F64_mul(k, W)), float64(1))
	P = 0
	goto f
o:
	Y = math.Float64frombits(uint64(0x7ff8000000000000))
	goto p
q:
	Z = math.Float64frombits(uint64(0x7ff0000000000000))
	goto r
t:
	if uint64(F) < 18446743528248705024 {
		goto P
	}
	ab = base.F64_convert_i32_s(base.I32_wrap_i64(F))
Q:
	n = ab
	goto u
P:
	ab = base.F64_reinterpret_i64(F)
	goto Q
v:
	ac = t
	goto w
x:
	ad = n
	goto y
z:
	O = base.F64_add(p, o)
	goto e
A:
	x = f
	goto B
C:
	j = f
	goto D
E:
	if !(2146435072 <= uint32(j)) {
		aF = 4294967295
		ay = 629145600
		az = x - ay
		aG = 32
		aA = j - ay
		q = base.F64_reinterpret_i64(base.I64_reinterpret_f64(p)&aF | base.I64_extend_i32_u(aA)<<(uint(aG)%64))
		r = base.F64_reinterpret_i64(base.I64_reinterpret_f64(o)&aF | base.I64_extend_i32_u(az)<<(uint(aG)%64))
		y = aA
		i = az
		z = 600
		goto F
	}
	if base.I32_wrap_i64(base.I64_reinterpret_f64(p))|j&1048575 != 0 {
		goto R
	}
	ae = p
S:
	if base.I32_wrap_i64(base.I64_reinterpret_f64(o))|(x^2146435072) != 0 {
		goto T
	}
	af = o
U:
	O = af
	goto e
R:
	ae = base.F64_sub(base.F64_abs(t), base.F64_abs(n))
	goto S
T:
	af = ae
	goto U
G:
	if i|base.I32_wrap_i64(base.I64_reinterpret_f64(r)) == 0 {
		N = q
		goto d
	}
	ag = float64(4.49423283715579e+307)
	h = base.F64_mul(q, ag)
	e = base.F64_mul(r, ag)
	A = y
	S = i
	B = z | -1022
	goto c
H:
	u = base.F64_reinterpret_i64(base.I64_extend_i32_u(A) << 32)
	ai = base.F64_add(base.F64_mul(u, u), base.F64_add(base.F64_mul(e, e), base.F64_mul(base.F64_sub(h, u), base.F64_add(h, u))))
	goto I
}
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, p, b, q, r, s, t, u, v, c, g, h, i, j, n, w int32
	var x, o, y, z, k, A, B int32
	var e, l, C int64
	f = 0
	e = 0
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 24 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = d - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, b+40)
	a = m.M
	d = m.StepsLeft
	if t == f {
		k = f
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if u == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 8
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if c&384 != 0 {
		goto f
	}
	g = 0
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	if base.B2i32(c&16 == g)|base.B2i32((h^c)&32 == g) == g {
		goto g
	}
	i = 0
	if base.B2i32(c&4 == i)|base.B2i32((c^h)&8 == i) == i {
		goto h
	}
	j = 0
	if base.B2i32(c&1 == j)|base.B2i32((c^h)&2 == j) == j {
		goto i
	}
	if c&64 == 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	if C != int64(-9223372036854775807-1) {
		goto j
	}
	if l == int64(-9223372036854775807-1) {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 64
a:
	o = 1
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	k = o
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	m.G0 = b + 80
	m.StepsLeft = d
	return k
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 63
	k = 1
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 64
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 64
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 64
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 64
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto a
j:
	if l == int64(-9223372036854775807-1) {
		goto d
	}
	n = 16
	m.StepsLeft = d - 1
	w = Fn6525(m, l1, l4+n, b+n, b+79)
	a = m.M
	d = m.StepsLeft
	if w == 0 {
		o = f
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if x == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn1764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, t, g, aO, N, O, P, aP, Q, aQ, aR, R, S, aS, T, aT int32
	var U, aU, aV, aW, V, aX, d, B, aY, W, X, h, C, aZ, i, a0 int32
	var u, j, a1, Y, Z, aa, a2, ab, a3, a4, ac, ad, a5, ae, a6, af int32
	var a7, a8, a9, ag, ba, e, D, bb, ah, ai, k, E, bc, aj, bd, ak int32
	var al, l, be, am, F, bf, an, bg, ao, G, ap, v, n, aq, ar, o int32
	var bh, as, H, bi, at, bj, p, bk, w, q, bl, au, av, aw, bm, ax int32
	var bn, bo, ay, az, bp, aA, bq, aB, br, bs, bt, aC, bu, f, I, bv int32
	var aD, aE, r, J, bw, aF, bx, aG, aH, s, by, aI, K, bz, aJ, bA int32
	var aK, L, aL, x, c, aM, y, bB, z, bC, bD, A, bE int32
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch aN - 1023 {
	case 0:
		goto i
	default:
	case 7:
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ar == 0 {
		goto k
	}
	o = ar
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	switch bh - 1097 {
	case 0:
		at = o
		goto m
	case 1:
		as = 16
		goto n
	default:
	}
	as = 20
n:
	H = *(*int32)(unsafe.Add(a, uint32(o+as)))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if bi != 1148 {
		p = H
		goto o
	}
	at = H
m:
	bj = *(*int32)(unsafe.Add(a, uint32(at)+16))
	p = bj
o:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	switch bk - 1023 {
	case 0:
		goto p
	default:
	case 7:
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aH == 0 {
		goto r
	}
	s = aH
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	switch by - 1097 {
	case 0:
		aJ = s
		goto t
	case 1:
		aI = 16
		goto u
	default:
	}
	aI = 20
u:
	K = *(*int32)(unsafe.Add(a, uint32(s+aI)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if bz != 1148 {
		aK = K
		goto v
	}
	aJ = K
t:
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	aK = bA
v:
	m.StepsLeft = b - 1
	L = Fn1764(m, l0, aK)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		x = L
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aL != 0 {
		s = aL
		goto s
	}
	x = L
c:
	c = x
a:
	if c == 0 {
		y = c
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aM != 0 {
		o = aM
		goto l
	}
	y = c
d:
	m.StepsLeft = b
	return y
w:
	bD = m.G0
	A = bD - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	m.StepsLeft = b - 1
	bE = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = bE
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bB = m.G0
	z = bB - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	m.StepsLeft = b - 1
	bC = Fn10873(m, 8584077, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = bC
	base.Wasm_trap_unreachable()
	for {
	}
i:
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if X == 0 {
		y = W
		goto d
	}
	h = X
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if C == 1024 {
		goto f
	}
	if C != 1148 {
		goto z
	}
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = aZ
B:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch a0 - 1023 {
	case 0:
		goto C
	default:
	case 7:
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if al == 0 {
		goto E
	}
	l = al
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	switch be - 1097 {
	case 0:
		an = l
		goto G
	case 1:
		am = 16
		goto H
	default:
	}
	am = 20
H:
	F = *(*int32)(unsafe.Add(a, uint32(l+am)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if bf != 1148 {
		ao = F
		goto I
	}
	an = F
G:
	bg = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ao = bg
I:
	m.StepsLeft = b - 1
	G = Fn1764(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		v = G
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ap != 0 {
		l = ap
		goto F
	}
	v = G
e:
	n = v
b:
	if n != 0 {
		goto f
	}
	m.StepsLeft = b
	return 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t&-268435456 == 268435456 {
		goto J
	}
K:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if U == aU {
		goto L
	}
	V = U
M:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	d = aX + V*28
	B = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aY + B
	m.StepsLeft = b
	return B
J:
	g = t & 268435455
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+276))
	if uint32(O) <= uint32(g) {
		goto x
	}
	P = g << 2
	aP = *(*int32)(unsafe.Add(a, uint32(N)+272))
	Q = *(*int32)(unsafe.Add(a, uint32(P+aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aQ | 6
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+276))
	if uint32(S) <= uint32(g) {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(R)+272))
	T = *(*int32)(unsafe.Add(a, uint32(aS+P)))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aT | 6
	goto K
L:
	m.StepsLeft = b - 1
	aV = Fn1763(m, l0+128)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		V = aW
		goto M
	}
	m.StepsLeft = b
	return 0
N:
	y = W
	goto d
f:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aq != 0 {
		h = aq
		goto y
	}
	goto N
z:
	if C != 1097 {
		i = h
		goto B
	}
	goto A
O:
	m.StepsLeft = b - 1
	Fn10874(m, j, ad)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn10874(m, j, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ah = 1
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ai == 0 {
		v = ah
		goto e
	}
	k = ai
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if E == 1024 {
		goto g
	}
	if E != 1148 {
		goto R
	}
S:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aj = bc
T:
	m.StepsLeft = b - 1
	bd = Fn1764(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		goto g
	}
	n = 0
	goto b
D:
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if u&-268435456 == 268435456 {
		goto U
	}
V:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if af == a7 {
		goto W
	}
	ag = af
X:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	e = ba + ag*28
	D = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bb + D
	n = D
	goto b
U:
	j = u & 268435455
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+276))
	if uint32(Z) <= uint32(j) {
		goto P
	}
	aa = j << 2
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+272))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = a3 | 6
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+276))
	if uint32(ad) <= uint32(j) {
		goto O
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+272))
	ae = *(*int32)(unsafe.Add(a, uint32(a5+aa)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a6 | 6
	goto V
W:
	m.StepsLeft = b - 1
	a8 = Fn1763(m, l0+128)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		ag = a9
		goto X
	}
	n = 0
	goto b
Y:
	v = ah
	goto e
g:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ak != 0 {
		k = ak
		goto Q
	}
	goto Y
R:
	if E != 1097 {
		aj = k
		goto T
	}
	goto S
E:
	n = 1
	goto b
k:
	m.StepsLeft = b
	return 1
Z:
	m.StepsLeft = b - 1
	Fn10874(m, q, az)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn10874(m, q, av)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aD = 1
	aE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aE == 0 {
		x = aD
		goto c
	}
	r = aE
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if J == 1024 {
		goto h
	}
	if J != 1148 {
		goto ac
	}
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aF = bw
ae:
	m.StepsLeft = b - 1
	bx = Fn1764(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto h
	}
	c = 0
	goto a
q:
	w = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if w&-268435456 == 268435456 {
		goto af
	}
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aB == br {
		goto ah
	}
	aC = aB
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	f = bu + aC*28
	I = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bv + I
	c = I
	goto a
af:
	q = w & 268435455
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au)+276))
	if uint32(av) <= uint32(q) {
		goto aa
	}
	aw = q << 2
	bm = *(*int32)(unsafe.Add(a, uint32(au)+272))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bn | 6
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+276))
	if uint32(az) <= uint32(q) {
		goto Z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+272))
	aA = *(*int32)(unsafe.Add(a, uint32(bp+aw)))
	bq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bq | 6
	goto ag
ah:
	m.StepsLeft = b - 1
	bs = Fn1763(m, l0+128)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		bt = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		aC = bt
		goto ai
	}
	c = 0
	goto a
aj:
	x = aD
	goto c
h:
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aG != 0 {
		r = aG
		goto ab
	}
	goto aj
ac:
	if J != 1097 {
		aF = r
		goto ae
	}
	goto ad
r:
	c = 1
	goto a
}
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, l, x, y, e, f, n, o, p, q, z, A, B, r, C int32
	var D, g, E, F, d, G, H, I, J, K, s, L, N, h, i, j int32
	var t int32
	var O, k, u, v int64
	w = m.G0
	b = w - 32
	m.G0 = b
	if l1 != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	t = 1
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return t
f:
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = k & -4294967296
	if u == -498216206336 {
		goto g
	}
	if k&-17179869184 == -532575944704 {
		goto h
	}
	m.StepsLeft = c - 1
	y = Fn6871(m, l0, l2+8)
	a = m.M
	c = m.StepsLeft
	e = y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if e == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	p = b + 28
	q = o
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if z != 0 {
		goto l
	}
	r = q
m:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if g != 1 {
		goto n
	}
	m.StepsLeft = c - 1
	E = Fn5002(m, l0, p, p)
	a = m.M
	c = m.StepsLeft
	if E == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = F
o:
	if d == 0 {
		v = -515396075520
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != G {
		q = d
		goto k
	}
	v = -515396075519
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
	s = 1
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = s
	i = N
	j = L
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	t = h
	goto e
c:
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	if O<<32 == -498216206336 {
		goto f
	}
	goto d
g:
	e = base.I32_wrap_i64(k)
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if u == -532575944704 {
		goto r
	}
	l = 8529440
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	h = 0
	i = x
	j = l0 + 12
	goto b
r:
	l = 8480040
	goto s
j:
	h = 0
	i = n
	j = f
	goto b
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	s = 0
	goto q
l:
	m.StepsLeft = c - 1
	A = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = B
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = g
	goto o
}
func Fn1947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, q, b, r, s, t, l, u, d, v, g, n, w, h, x, i int32
	var o, y, j, p, k, z, A, B, C, e, D, E, F, G int32
	var H int64
	f = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if t < 2 {
		e = f
		goto a
	}
	l = b + 24
	m.StepsLeft = c - 1
	u = Fn6741(m, l0, l)
	a = m.M
	c = m.StepsLeft
	if u == 0 {
		e = f
		goto a
	}
	d = l0 + 1128
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if d == v {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	h = l0 + 1104
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if h == x {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	y = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if d == y {
		goto g
	}
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = k
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if z != 0 {
		goto i
	}
b:
	m.StepsLeft = c - 1
	B = Fn1948(m, l0, 8637760, l, l2, b+12, 1)
	a = m.M
	c = m.StepsLeft
	if B == 0 {
		e = k
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(C-16))) = H | -498216206336
	e = 1
a:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	m.G0 = b + 32
	m.StepsLeft = c
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = g + 3816
	n = *(*int32)(unsafe.Add(a, uint32(g)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+3820)) = d
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = i + 3936
	o = *(*int32)(unsafe.Add(a, uint32(i)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+3940)) = h
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = j + 3816
	p = *(*int32)(unsafe.Add(a, uint32(j)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+3820)) = d
	goto h
i:
	m.StepsLeft = c - 1
	A = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		e = k
		goto a
	}
	goto b
	goto b
}
func Fn2049(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, e, E, F, G int32
	var H, f, I, J, g, K, L, h, N int64
	_, _, _, _, _, _ = k, u, x, A, D, G
	d = m.G0
	b = d + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = c - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	H = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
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
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		I = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == I {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	J = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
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
		g = *(*int64)(unsafe.Add(a, uint32(b)+24))
		K = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if g == K {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	L = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if r == 0 {
	} else {
		h = *(*int64)(unsafe.Add(a, uint32(b)+24))
		N = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if h == N {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = h
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = c - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+48, l2)
	a = m.M
	c = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = c - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+52, l2)
	a = m.M
	c = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = c - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+56, l2)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = c - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+60, l2)
	a = m.M
	c = m.StepsLeft
	e = -64
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = c - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0-e, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - e
	m.StepsLeft = c
	return
}
func Fn2189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, z, l, n, L, f, g, c, A, o, N, d, p, ac, q, ad int32
	var B, ae, af, C, ag, ah, O, ai, aj, P, r, Q, s, R, t, u int32
	var S, v, w, ak, al, T, U, h, i, j, D, E, am, V, W, x int32
	var y, k, F, an, ao, G, H, I, X, Y, Z, J, aa, K, ab int32
	_ = am
	if l1 != 0 {
		goto f
	}
	k = l0
g:
	if k == l0+l1*9 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F != an {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = 0
	if F == G {
		K = G
		goto d
	}
	H = k + 1
	I = ao
	X = F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if Y == Z {
		goto i
	}
	K = Y - Z
d:
	if K == 0 {
		ab = k
		goto j
	}
c:
	ab = 0
j:
	m.StepsLeft = b
	return ab
f:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = l0
	n = l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	f = int32(uint32(n) >> (uint(L) % 32))
	g = l + f*9
	c = g + L
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if z < A {
		goto l
	}
	o = A
m:
	if uint32(o) < 4 {
		goto n
	}
	N = o
	d = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = d + c
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = d + e
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ac != ad {
		h = 0
		goto a
	}
	B = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p+B))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q+B))))
	if ae != af {
		h = B
		goto a
	}
	C = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p+C))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q+C))))
	if ag != ah {
		h = C
		goto a
	}
	O = 3
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p+O))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q+O))))
	if ai != aj {
		goto p
	}
	P = 4
	r = d + P
	Q = N - P
	if 3 < uint32(Q) {
		N = Q
		d = r
		goto o
	}
	s = r + e
	R = r + g + 1
	t = r + c
q:
	u = o + c
	if u == t {
		i = s
		j = u
		goto b
	}
	S = u - R
	v = s
	w = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ak != al {
		goto s
	}
	T = 1
	U = w + T
	if U != u {
		v = v + T
		w = U
		goto r
	}
	i = s + S
	j = t + S
b:
	if i == e+z {
		x = l
		y = f
		goto e
	}
	if c+A == j {
		goto t
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	am = base.B2i32(base.I32_extend8_s(D) < base.I32_extend8_s(E))
	if base.I32_extend8_s(D) < base.I32_extend8_s(E) {
		goto u
	}
	V = l
v:
	if base.I32_extend8_s(D) < base.I32_extend8_s(E) {
		goto w
	}
	W = f
x:
	x = V
	y = W
e:
	if y != 0 {
		l = x
		n = y
		goto k
	}
	k = x
	goto g
a:
	i = h + e + d
	j = h + c + d
	goto b
p:
	h = 3
	goto a
l:
	o = z
	goto m
n:
	s = e
	R = c
	t = c
	goto q
s:
	i = v
	j = w
	goto b
t:
	x = g + 9
	y = n + (f ^ -1)
	goto e
u:
	V = g + 9
	goto v
w:
	W = n + (f ^ -1)
	goto x
i:
	J = 1
	aa = X - J
	if aa != 0 {
		H = H + J
		I = I + J
		X = aa
		goto h
	}
	K = G
	goto d
}
func Fn2193(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, p, q, r, s, C, D, e, c, f, g, O, j, t, E, P int32
	var Q, R, F, k, u, v, w, x, y, G, n, H, I, J, K, L int32
	var S, T, o, U, h, z, A, V, W, X, Y, B, l, i, d int32
	_, _ = O, U
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch N - 2 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		d = 0
	}
a:
	m.StepsLeft = b
	return d
b:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	d = 1
	goto a
d:
	u = l0 + 1
	v = 25381072
	w = 420
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(uint32(w) >> 1)
	y = v + x<<2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	n = 8
	H = 65535
	I = (G<<(uint(n)%32) | int32(uint32(G)>>(uint(n)%32))) & H
	J = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	K = (J<<(uint(n)%32) | int32(uint32(J)>>(uint(n)%32))) & H
	if I != K {
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	o = S - T
g:
	U = base.B2i32(o < 0)
	if o < 0 {
		goto h
	}
	h = v
i:
	if o < 0 {
		goto j
	}
	z = x
k:
	if z != 0 {
		v = h
		w = z
		goto e
	}
	A = 0
	if h == 25382752 {
		d = A
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	if V^W|(X^Y) != 0 {
		d = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h+1680)))
	if B == 0 {
		d = A
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto l
	}
	if l == 0 {
		i = l
		goto b
	}
	base.MemoryCopy(m, u, B, l)
	i = l
	goto b
c:
	p = l0 + 1
	q = 25381008
	r = 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(uint32(r) >> 1)
	C = 3
	D = q + s*C
	e = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	c = 8
	f = 65535
	g = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	O = base.B2i32((e<<(uint(c)%32)|int32(uint32(e)>>(uint(c)%32)))&f-(g<<(uint(c)%32)|int32(uint32(g)>>(uint(c)%32)))&f < 0)
	if (e<<(uint(c)%32)|int32(uint32(e)>>(uint(c)%32)))&f-(g<<(uint(c)%32)|int32(uint32(g)>>(uint(c)%32)))&f < 0 {
		goto n
	}
	j = q
o:
	if (e<<(uint(c)%32)|int32(uint32(e)>>(uint(c)%32)))&f-(g<<(uint(c)%32)|int32(uint32(g)>>(uint(c)%32)))&f < 0 {
		goto p
	}
	t = s
q:
	if t != 0 {
		q = j
		r = t
		goto m
	}
	E = 0
	if j == 25381032 {
		d = E
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if P != Q {
		d = E
		goto a
	}
	R = base.I32_div_s(j-25381008, int32(3))
	F = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	k = Fn1018(m, F)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto r
	}
	if k == 0 {
		i = k
		goto b
	}
	base.MemoryCopy(m, p, F, k)
	i = k
	goto b
n:
	j = D + C
	goto o
p:
	t = r + (s ^ -1)
	goto q
r:
	i = 0
	goto b
f:
	if uint32(I) < uint32(K) {
		goto s
	}
	L = 1
t:
	o = L
	goto g
s:
	L = -1
	goto t
h:
	h = y + 4
	goto i
j:
	z = w + (x ^ -1)
	goto k
l:
	i = 0
	goto b
}
func Fn2241(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bl, t, bm, al, am, F, G, bn, bo, an, H, I, ao, ap, j int32
	var u, J, K, l, bp, aq, ar, L, as, N, O, P, at, v, Q, R int32
	var au, av, aw, k, S, ax, ay, az, aA, aB, T, U, aC, aD, n, aE int32
	var V, W, X, bq, aF, aG, aH, aI, Y, Z, aJ, aK, w, aa, aL, aM int32
	var o, x, aN, aO, p, aP, aQ, aR, aS, aT, y, aU, br, bs, bt, bu int32
	var bv, bw, bx, z, aV, ab, by, bz, bA, i, aW, q, aX, A, bB, aY int32
	var bC, bD, bE, r, ac, bF, bG, bH, e, B, bI, c, aZ, a0, a1, bJ int32
	var g, a2, a3, a4, bK, a5, a6, a7, C, bL, bM, bN, ad, bO, a8, a9 int32
	var bP, bQ, ba, bb, bc, f, bR, d, ae, af, bd, ag, ah, bS, bT, bU int32
	var be, ai, bf, bg, bh, D, aj, bV, bi, ak, bj, bW, bX, bY, h int32
	var E, bZ, b0, b1, b2, b3, bk int64
	_, _ = bK, bO
	s = 0
	bl = m.G0
	t = bl - 16
	m.G0 = t
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s < bm {
		h = s
		goto a
	}
	al = 25861632
	am = 0
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	if F == -1 {
		goto h
	}
	G = l0 + 100
	bn = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	if bo <= bn {
		goto i
	}
	aB = F
	T = am
	U = 25861636
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = al + T*384
	aD = 0
	n = aB
	aE = 24
	V = U
	W = aD
	X = aD
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = base.B2i32(31 < n)
	aF = bq << 2
	aG = *(*int32)(unsafe.Add(a, uint32(aF+(aC+W<<5))))
	if aG == -1 {
		goto l
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+G))))
	if aH == 0 {
		goto m
	}
	Y = 0
	Z = aF + V
	aJ = aH
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = base.I32_extend8_s(aJ)
	if aK < Y {
		goto o
	}
	w = aK
p:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	aL = base.B2i32(aa == -1)
	if aa == -1 {
		o = w
		x = aL
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aa+G))))
	if aM != 0 {
		Y = w
		Z = Z + 4
		aJ = aM
		goto n
	}
	o = w
	x = aL
c:
	if 31 < n {
		goto q
	}
	aN = n
r:
	aO = x & base.B2i32(X < o)
	if aO != 0 {
		goto s
	}
	p = aE
t:
	if aO != 0 {
		goto u
	}
	aP = X
v:
	aQ = W + 1
	aR = *(*int32)(unsafe.Add(a, uint32(aC+aQ<<5)))
	if aR != -1 {
		n = aR
		aE = p
		V = V + 32
		W = aQ
		X = aP
		goto k
	}
	aS = T + 1
	aT = *(*int32)(unsafe.Add(a, uint32(aS*384)+uint32(_consts[13])))
	if aT == -1 {
		y = p
		goto d
	}
	if p == 24 {
		aB = aT
		T = aS
		U = U + 384
		goto j
	}
	y = p
d:
	aU = y
w:
	if aU == 2 {
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+232))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bw {
		h = s
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if aV != 0 {
		r = aV
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	by = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[14])))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[15]))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[16]))))
	m.StepsLeft = b - 1
	i = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = t + 16
	m.StepsLeft = b
	return h
h:
	aU = 24
	goto w
i:
	an = F
	H = 25861636
	I = am
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = al + I*384
	ap = 0
	j = an
	u = 24
	J = H
	K = ap
	l = ap
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(31 < j)
	aq = bp << 2
	ar = *(*int32)(unsafe.Add(a, uint32(aq+(ao+K<<5))))
	if ar == -1 {
		goto C
	}
	L = 0
	as = ar
	N = aq + J
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(as+G))))
	if O == 0 {
		k = u
		S = l
		goto f
	}
	if O < L {
		goto E
	}
	P = O
F:
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if at != -1 {
		L = P
		as = at
		N = N + 4
		goto D
	}
	v = P
G:
	if v <= l {
		k = u
		S = l
		goto f
	}
	Q = j & 31
	if Q == 5 {
		goto H
	}
	R = Q
I:
	if 31 < j {
		goto J
	}
	au = j
K:
	if R != Q {
		goto L
	}
	av = v
M:
	if 31 < j {
		goto N
	}
	aw = v
O:
	k = au
	S = aw
f:
	ax = K + 1
	ay = *(*int32)(unsafe.Add(a, uint32(ao+ax<<5)))
	if ay != -1 {
		j = ay
		u = k
		J = J + 32
		K = ax
		l = S
		goto B
	}
	az = I + 1
	aA = *(*int32)(unsafe.Add(a, uint32(az*384)+uint32(_consts[13])))
	if aA == -1 {
		y = k
		goto d
	}
	if k == 24 {
		an = aA
		H = H + 384
		I = az
		goto A
	}
	y = k
	goto d
C:
	v = 0
	goto G
E:
	P = L
	goto F
H:
	R = u
	goto I
J:
	au = R
	goto K
L:
	av = l
	goto M
N:
	aw = av
	goto O
l:
	o = 0
	x = 1
	goto c
m:
	aI = 0
	o = aI
	x = aI
	goto c
o:
	w = Y
	goto p
q:
	aN = n & 31
	goto r
s:
	p = aN
	goto t
u:
	aP = o
	goto v
x:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = br
	goto a
y:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	h = bv
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	h = s
	goto a
e:
	ac = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac < bF {
		h = ac
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+228))
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32, int32, int32))(m, t+8, l0, z)
	a = m.M
	b = m.StepsLeft
	E = *(*int64)(unsafe.Add(a, uint32(t)+8))
	e = bx + 1
	B = 0
	bI = m.G0
	c = bI - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 3
	aZ = 12
	if aZ <= e {
		goto Q
	}
	a0 = e
R:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a0<<2 + 8576803
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = E
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	a1 = 1
	m.StepsLeft = b - 1
	Fn361(m, c+72, c+48, z, c+40, a1, r)
	a = m.M
	b = m.StepsLeft
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bJ != a1 {
		f = B
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if g == 0 {
		f = B
		goto b
	}
	m.StepsLeft = b - 1
	a2 = Fn365(m, g)
	a = m.M
	b = m.StepsLeft
	if a2 == e {
		goto S
	}
	a3 = base.I32_wrap_i64(int64(uint64(E) >> 32))
	a4 = base.I32_wrap_i64(E)
	if e < a2 {
		goto T
	}
	m.StepsLeft = b - 1
	bN = Fn364(m, g)
	a = m.M
	b = m.StepsLeft
	if bN != 13 {
		bb = g
		bc = B
		goto U
	}
	ad = g
g:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a4
	bO = base.B2i32(1 < e)
	if 1 < e {
		goto V
	}
	a8 = 3
W:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a8
	if 1 < e {
		goto X
	}
	a9 = 48
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e<<2 + a9 + 8576803
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b3
	m.StepsLeft = b - 1
	Fn361(m, c+72, c+16, z, c+8, 1, r)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bQ != 0 {
		goto Z
	}
	ba = 0
aa:
	bb = ad
	bc = ba
U:
	m.StepsLeft = b - 1
	Fn358(m, bb)
	a = m.M
	b = m.StepsLeft
	f = bc
b:
	m.G0 = c + 80
	if f == 0 {
		goto ab
	}
	bR = m.G0
	d = bR - 48
	m.G0 = d
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ae
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bk
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1178
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1179
	af = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	m.StepsLeft = b - 1
	Fn363(m, f, d+4)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d)+43)))
	if ag < ae {
		goto ac
	}
	ah = af
ad:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if ag < 0 {
		goto ae
	}
	be = ag
af:
	ai = 48
	m.G0 = d + ai
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(bf)
	bg = 255
	if 3 < uint32(be) {
		goto ag
	}
	bh = 0
ah:
	D = (bT-ai)&bg*10 + (bS-ai)&bg + bh
	aj = 13
	bV = base.B2i32(uint32(aj) < uint32(D))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bV
	if uint32(aj) < uint32(D) {
		goto ai
	}
	bi = D
aj:
	ak = 1
	bj = bi - ak
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bj
	bW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bW))), base.Ui32(ak)))
	if bX == ak {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	h = bj
	goto a
am:
	if q == 0 {
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = q
	if A == 0 {
		r = q
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = 1
	bC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bB))), base.Ui32(aY)))
	if bC == aY {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	r = bE
	goto e
ap:
	aX = 4
	m.StepsLeft = b - 1
	Fn193(m, aX, aX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = by
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aW
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	m.StepsLeft = b - 1
	q = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if q == aW {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	goto am
an:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn349(m, bD)
	a = m.M
	b = m.StepsLeft
	goto ao
Q:
	a0 = aZ
	goto R
S:
	f = g
	goto b
T:
	if e < 3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a4
	bK = base.B2i32(14 < uint32(e))
	if 14 < uint32(e) {
		goto ar
	}
	a5 = 3
as:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a5
	if 14 < uint32(e) {
		goto at
	}
	a6 = -4
au:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e<<2 + a6 + 8576803
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b1
	a7 = 1
	m.StepsLeft = b - 1
	Fn361(m, c+72, c+32, z, c+24, a7, r)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	m.StepsLeft = b - 1
	Fn358(m, g)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(C == 0)|base.B2i32(bL != a7) != 0 {
		f = B
		goto b
	}
	m.StepsLeft = b - 1
	bM = Fn365(m, C)
	a = m.M
	b = m.StepsLeft
	if bM != e {
		ad = C
		goto g
	}
	f = C
	goto b
aq:
	ad = g
	goto g
ar:
	a5 = 4
	goto as
at:
	a6 = -56
	goto au
V:
	a8 = 4
	goto W
X:
	a9 = -4
	goto Y
Z:
	ba = bP
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	h = ac
	goto a
ac:
	ah = bd
	goto ad
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	be = bU
	goto af
ag:
	bh = 13
	goto ah
ai:
	bi = D - aj
	goto aj
ak:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn349(m, bY)
	a = m.M
	b = m.StepsLeft
	goto al
}
func Fn2392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, o, p, aq, ar, as, E, at, e, F, q, au, G, i, H int32
	var I, J, r, av, K, L, N, l, s, t, u, O, P, Q, v, R int32
	var w, S, T, x, y, U, V, z, W, A, X, g, h, Y, Z, aw int32
	var ax, aa, ab, ac, ay, az, n, aA, aB, aC, aD, aE, ad, aF, d, aG int32
	var ae, af, aH, aI, ag, B, ah, aJ, ai, aK, aL, aM, aN, f, aj, ak int32
	var j int32
	var C, al, am, an, aO, k, aP, aQ, aR, ao, D int64
	_ = aB
	ap = m.G0
	c = ap - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	o = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(C == -506806140923))
	if C&-4294967296 != -498216206336 {
		goto f
	}
	p = base.I32_wrap_i64(C)
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 25394816 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if aD&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aE = Fn5044(m, l0, 1310, 1312, c+12)
	a = m.M
	b = m.StepsLeft
	j = aE
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return j
j:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = c + 12
	aF = m.G0
	d = aF - 32
	m.G0 = d
	aG = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aG - 16
	ao = *(*int64)(unsafe.Add(a, uint32(ae)))
	if ao&-4294967296 == -498216206336 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	B = Fn6416(m, l0, 1, ae, 25355324)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = d + 32
	j = 0
	goto d
i:
	if l1 != 0 {
		goto m
	}
	E = 8637704
n:
	al = *(*int64)(unsafe.Add(a, uint32(E)))
	am = al & -4294967296
	if am == -498216206336 {
		goto g
	}
	if am == -485331304448 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	j = 1
	goto d
g:
	an = *(*int64)(unsafe.Add(a, uint32(p+16)))
	if an&-4294967296 == -523986010112 {
		goto b
	}
	e = base.I32_wrap_i64(an)
	if e == 0 {
		goto b
	}
	if l1 == 0 {
		goto j
	}
	aO = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aO
	F = c + 24
	q = 0
	au = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if au == q {
		g = q
		h = q
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(c+32)))
	G = base.I32_wrap_i64(k)
	i = *(*int32)(unsafe.Add(a, uint32(e)+48))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	I = 32 - H
	if i != 0 {
		goto q
	}
	J = 0
r:
	r = i + J<<2
	if k&-4294967296 == -485331304448 {
		goto s
	}
	K = -1640531527
	L = (base.I32_wrap_i64(int64(uint64(k)>>32)) ^ base.I32_rotl(G*K, int32(5))) * K
t:
	N = L * -1640531527
	if uint32(N) <= 1 {
		goto u
	}
	l = N & -2
v:
	s = int32(uint32(l) >> (uint(H) % 32))
	t = r + s<<4
	u = i + s<<2
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O == 0 {
		g = t
		h = u
		goto c
	}
	if l == O&-2 {
		goto w
	}
x:
	P = -1
	Q = int32(int64(P<<(uint(I)%32)) ^ int64(P))
	v = Q & (s + 1)
	R = r + v<<4
	w = i + v<<2
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S == 0 {
		g = R
		h = w
		goto c
	}
	T = v
	x = 2
	y = R
	U = S
	V = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == U&-2 {
		goto z
	}
A:
	z = (T + x) & Q
	W = r + z<<4
	A = i + z<<2
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if X != 0 {
		T = z
		x = x + 1
		y = W
		U = X
		V = A
		goto y
	}
	g = W
	h = A
c:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Y == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aw) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2363(m, e, Y+8)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(ax) < 2 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aR
	aa = 32
	ab = e + aa
	m.StepsLeft = b - 1
	Fn2366(m, ab, c+40)
	a = m.M
	b = m.StepsLeft
	ac = 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if az != 0 {
		goto B
	}
	n = 0
C:
	if uint32(n) < 5 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if uint32(int32(uint32(n)>>2)) < uint32(aA) {
		goto h
	}
	m.StepsLeft = b - 1
	aB = Fn2367(m, ab, int32(uint32(n)>>1))
	a = m.M
	b = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075519
	j = ac
	goto d
m:
	E = o
	goto n
o:
	at = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(al))+4))
	if at != -2 {
		goto g
	}
	goto p
b:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	j = 1
	goto d
q:
	J = int32(1) << (uint(I) % 32)
	goto r
s:
	av = *(*int32)(unsafe.Add(a, uint32(G)+8))
	L = av
	goto t
u:
	l = -2
	goto v
w:
	aP = *(*int64)(unsafe.Add(a, uint32(t)))
	if aP == k {
		g = t
		h = u
		goto c
	}
	goto x
z:
	aQ = *(*int64)(unsafe.Add(a, uint32(y)))
	if aQ == k {
		g = y
		h = V
		goto c
	}
	goto A
B:
	n = ac << (uint(aa-ay) % 32)
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	ah = Fn5683(m, l0, af, d+28)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto E
	}
F:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ak
	if aj == ak {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto e
k:
	af = base.I32_wrap_i64(ao)
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	ag = *(*int32)(unsafe.Add(a, uint32(aI)))
	if base.B2i32(ag == 25515568)|base.B2i32(ag == 25515592) != 0 {
		goto D
	}
	goto l
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	D = *(*int64)(unsafe.Add(a, uint32(aJ-8)))
	if 18446743528248705024 <= uint64(D) {
		goto G
	}
	ai = 0
H:
	switch ai {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto F
K:
	f = 8477382
	goto a
L:
	f = 8534366
	goto a
M:
	aK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	f = aN
	goto a
N:
	f = 8411591
	goto a
P:
	f = 8479425
	goto a
O:
	f = 8493787
	goto a
I:
	f = 8480040
	goto a
J:
	f = 8529440
	goto a
G:
	ai = base.I32_wrap_i64(int64(uint64(D)>>32)) & 15
	goto H
}
func Fn2463(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var ah uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ai, aj, ak, e, E, al, am, an, ao, ap, aq, ar, t, q, as int32
	var at, u, n, F, au, av, aw, G, ax, H, ay, I, az, aA, aB, h int32
	var J, aC, K, aD, aE, L, aF, aG, N, aH, v, aI, aJ, c, w, o int32
	var d, aK, aL, aM, aN, O, P, aO, Q, R, x, y, S, r, z, T int32
	var U, k, A, V, i, W, X, f, aP, aQ, aR, aS, Y, Z, aT, aa int32
	var ab, B, aU, s, ac, j, l, aV, ad, aW, ae, C, aX, af, aY, aZ int32
	var a0, ag, a1, g, D, a2 int32
	_, _, _, _, _, _ = aK, aL, aM, aP, aQ, aR
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if aj&48 != 0 {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak != 0 {
		goto e
	}
	e = p
i:
	ah++
	if ah&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if al&48 != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an != 25437567 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+672))
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ap == ar {
		goto l
	}
	t = 0
	q = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if q == t {
		n = t
		goto c
	}
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if as&1 != 0 {
		goto m
	}
	u = q
n:
	if u != 0 {
		e = u
		goto i
	}
	n = t
c:
	if n == p {
		goto o
	}
p:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(G)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(ax)+2320)) = uint8(G)
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H != 0 {
		goto q
	}
r:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(I&-1048576)))
	if az == 0 {
		goto d
	}
s:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aA == 0 {
		goto t
	}
u:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aH != 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(aI)>>1)) <= uint32(v) {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aJ == v {
		goto v
	}
	af = v
w:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aY+af<<2))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a0 + 1
	m.StepsLeft = b
	return
j:
	n = e
	goto c
k:
	n = e
	goto c
l:
	n = e
	goto c
m:
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	u = at & -8
	goto n
o:
	F = *(*int32)(unsafe.Add(a, uint32(p)+8))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+148))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto e
	}
	goto p
x:
	a1 = m.G0
	g = a1 - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8446657
	D = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, D, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	a2 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, a2, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = D
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return
q:
	ay = *(*int32)(unsafe.Add(a, uint32(H&-1048576)))
	if ay != 0 {
		goto s
	}
	goto r
t:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	if J == aC {
		goto y
	}
	L = J
z:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(aF+L<<2))) = l0
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))) = aG + N
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(N)
	goto u
y:
	K = 3
	m.StepsLeft = b - 1
	aD = Fn11080(m, h+6840, 1, 4, 2, K, K, 268435455)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	L = aE
	goto z
f:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ag
	goto d
v:
	c = l0 - -64
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 4 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto B
	}
	k = 1
C:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = k << 2
	m.StepsLeft = b - 1
	i = Fn1064(m, w, V)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(uint32(k) <= uint32(A))
	X = 0
	if W|base.B2i32(i == X) == X {
		goto D
	}
	if i != 0 {
		j = i
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	s = Fn3834(m, aU, 2, V, w)
	a = m.M
	b = m.StepsLeft
	ac = 0
	if W|base.B2i32(s == ac) == ac {
		goto E
	}
	if s != 0 {
		j = s
		goto a
	}
g:
	C = 0
h:
	if C == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	af = aX
	goto w
b:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = aV << 2
	if ad != 0 {
		goto F
	}
G:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	C = ae
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	C = 1
	goto h
A:
	m.StepsLeft = b - 1
	o = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto H
	}
	y = 0
	m.StepsLeft = b - 1
	S = Fn3834(m, d, y, 4, y)
	a = m.M
	b = m.StepsLeft
	if S == y {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1132(m, c, 4)
	a = m.M
	b = m.StepsLeft
	l = S
	goto b
H:
	aK = 48
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	aM = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d)+48)), base.Ui32(int32(4))))
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	O = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(aN) < uint32(O) {
		l = o
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(P)+968))
	if aO != 0 {
		l = o
		goto b
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	R = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if R == -1 {
		goto I
	}
	x = R
J:
	if uint32(Q) < uint32(x) {
		l = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, P+832, d, 5, Q, x)
	a = m.M
	b = m.StepsLeft
	l = o
	goto b
I:
	x = O
	goto J
B:
	if 268435455 < uint32(r) {
		goto g
	}
	z = 1
	T = 3
	U = r << (uint(T) % 32)
	k = r<<(uint(z)%32) | base.B2i32(uint32(T) < uint32(z<<(uint(0-base.I32_clz(U-z))%32)-U))
	goto C
D:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = 48
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	aR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32((k-A)<<2)))
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if uint32(aS) < uint32(Y) {
		j = i
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)+968))
	if aT != 0 {
		j = i
		goto a
	}
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if ab == -1 {
		goto K
	}
	B = ab
L:
	if uint32(aa) < uint32(B) {
		j = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn3485(m, Z+832, f, 5, aa, B)
	a = m.M
	b = m.StepsLeft
	j = i
	goto a
K:
	B = Y
	goto L
E:
	m.StepsLeft = b - 1
	Fn1132(m, c, (k-A)<<2)
	a = m.M
	b = m.StepsLeft
	j = s
	goto a
F:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, l, aW, ad)
	goto G
}
func Fn2502(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, s, c, aW, aX, aY, aZ, W, X, a0, Y, Z, A, f, a1, a2 int32
	var B, a3, a4, a5, aa, ab, a6, C, a7, a8, a9, ac, t, ba, ad, D int32
	var ae, E, af, F, ag, bb, ah, ai, aj, ak, d, bc, i, bd, be, bf int32
	var bg, bh, bi, bj, al, bk, bl, bm, bn, bo, G, bp, bq, u, H, br int32
	var am, an, bs, bt, bu, bv, bw, bx, I, v, j, by, bz, bA, bB, ao int32
	var ap, bC, aq, ar, J, w, K, as, at, p, L, x, n, au, av, g int32
	var bD, bE, bF, bG, aw, ax, bH, ay, az, N, h, bI, bJ, O, bK, bL int32
	var bM, aA, aB, bN, P, bO, bP, bQ, aC, y, bR, aD, Q, aE, R, aF int32
	var S, aG, bS, aH, aI, aJ, aK, e, bT, k, bU, bV, bW, bX, bY, bZ int32
	var b0, aL, b1, b2, b3, b4, b5, T, b6, b7, b8, aM, b9, aN, aO, ca int32
	var cb, cc, cd, ce, cf, U, q, aP, l, cg, ch, ci, cj, aQ, aR, ck int32
	var aS, aT, V, o, r, cl, aU, cm, aV int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aW, aX, aY, ba, bk, bp, by, bz, bA, bD, bE, bF, bR, b1, b6, cg
	_, _ = ch, ci
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 4 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto r
	}
	p = 1
s:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = p << 2
	m.StepsLeft = b - 1
	n = Fn1064(m, z, x)
	a = m.M
	b = m.StepsLeft
	au = base.B2i32(uint32(p) <= uint32(L))
	av = 0
	if au|base.B2i32(n == av) == av {
		goto t
	}
	if n != 0 {
		o = n
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = 0
	b9 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b9+172)))
	aO = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(aO)+68))
	if aN != ca {
		U = aM
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+968))
	if cc != 0 {
		U = aM
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, aO+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = cl << 2
	if aU != 0 {
		goto x
	}
y:
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	m.StepsLeft = b
	return aV
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	m.StepsLeft = b
	return 1
k:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	s = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto z
	}
	u = 0
	H = 4
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br+172)))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = *(*int32)(unsafe.Add(a, uint32(an)+68))
	if am != bs {
		I = u
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(am)+112))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+968))
	if bu != 0 {
		I = u
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, an+832)
	a = m.M
	b = m.StepsLeft
	switch u {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aW = 48
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+48))))
	aY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+48)), base.Ui32(int32(4))))
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+48))))
	W = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(aZ) < uint32(W) {
		r = s
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)+968))
	if a0 != 0 {
		r = s
		goto b
	}
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+48))))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if Z == -1 {
		goto D
	}
	A = Z
E:
	if uint32(Y) < uint32(A) {
		r = s
		goto b
	}
	f = X + 832
	a1 = 5
	a2 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(a2+172)))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+968))
	if a4 != 0 {
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+2349)) = uint16(aa)
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2348)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(f)+2351)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(f)+2340)) = base.I64_extend_i32_u(Y) | base.I64_extend_i32_u(A)<<32
	if a5 == ab {
		goto F
	}
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2316)) = uint8(bm)
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+3196))))
	if bn != 99 {
		goto e
	}
G:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+3196)), uint32(a1))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	bp = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(G)+1260)), base.Ui32(int32(2))))
	bq = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G)+1276)), uint32(bq))
	m.StepsLeft = b - 1
	Fn7353(m, G)
	a = m.M
	b = m.StepsLeft
e:
	r = s
	goto b
D:
	A = W
	goto E
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	if C != B {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+968))
	if a8&-2 == 2 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+112))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+3668)) = uint8(ac)
	t = *(*int32)(unsafe.Add(a, uint32(C)+112))
	ba = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+4020)), base.Ui32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+944))
	if ad == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)+940))
	ae = ad << 2
	E = ae - 4
	af = 28
	if E&af != af {
		goto H
	}
	ak = D
I:
	if uint32(E) < 28 {
		goto m
	}
	d = ak
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+2316)) = uint8(i)
	bd = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*uint8)(unsafe.Add(a, uint32(bd)+2316)) = uint8(i)
	be = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(be)+2316)) = uint8(i)
	bf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(bf)+2316)) = uint8(i)
	bg = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(bg)+2316)) = uint8(i)
	bh = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint8)(unsafe.Add(a, uint32(bh)+2316)) = uint8(i)
	bi = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint8)(unsafe.Add(a, uint32(bi)+2316)) = uint8(i)
	bj = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(bj)+2316)) = uint8(i)
	al = d + 32
	if al != D+ae {
		d = al
		goto J
	}
m:
	bk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+4020)), base.Ui32(int32(1))))
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+3196))))
	if bl == 99 {
		goto G
	}
	goto e
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
H:
	F = D
	ag = 0 - (int32(uint32(E)>>2)+1)&7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(bb)+2316)) = uint8(ah)
	ai = F + 4
	aj = ag + ah
	if aj != 0 {
		F = ai
		ag = aj
		goto K
	}
	ak = ai
	goto I
f:
	if v == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = 48
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	bA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(int32(4))))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(bB) < uint32(ao) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	bC = *(*int32)(unsafe.Add(a, uint32(ap)+968))
	if bC != 0 {
		goto g
	}
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ar == -1 {
		goto L
	}
	J = ar
M:
	if uint32(aq) < uint32(J) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3485(m, ap+832, j, 5, aq, J)
	a = m.M
	b = m.StepsLeft
g:
	r = v
	goto b
d:
	v = I
	goto f
A:
	m.StepsLeft = b - 1
	bx = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	I = bx
	goto d
C:
	m.StepsLeft = b - 1
	bw = Fn1064(m, u, H)
	a = m.M
	b = m.StepsLeft
	v = bw
	goto f
B:
	m.StepsLeft = b - 1
	bv = Fn1063(m, H, 1)
	a = m.M
	b = m.StepsLeft
	v = bv
	goto f
L:
	J = ao
	goto M
n:
	goto k
r:
	if 268435455 < uint32(w) {
		goto n
	}
	K = 1
	as = 3
	at = w << (uint(as) % 32)
	p = w<<(uint(K)%32) | base.B2i32(uint32(as) < uint32(K<<(uint(0-base.I32_clz(at-K))%32)-at))
	goto s
t:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = 48
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	bF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32((p-L)<<2)))
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(bG) < uint32(aw) {
		o = n
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	bH = *(*int32)(unsafe.Add(a, uint32(ax)+968))
	if bH != 0 {
		o = n
		goto a
	}
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	az = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if az == -1 {
		goto N
	}
	N = az
O:
	if uint32(ay) < uint32(N) {
		o = n
		goto a
	}
	h = ax + 832
	bI = 5
	bJ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bJ+172)))
	bK = *(*int32)(unsafe.Add(a, uint32(O)+112))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+968))
	if bL != 0 {
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(aA)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(ay) | base.I64_extend_i32_u(N)<<32
	if bM == aB {
		goto P
	}
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(b3)
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if b4 != 99 {
		goto h
	}
Q:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(bI))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(b5)+68))
	b6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(T)+1260)), base.Ui32(int32(2))))
	b7 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(T)+1276)), uint32(b7))
	m.StepsLeft = b - 1
	Fn7353(m, T)
	a = m.M
	b = m.StepsLeft
h:
	o = n
	goto a
N:
	N = aw
	goto O
P:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(bN)+68))
	if P != O {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(O)+112))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+968))
	if bP&-2 == 2 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+112))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+3668)) = uint8(aC)
	y = *(*int32)(unsafe.Add(a, uint32(P)+112))
	bR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(y)+4020)), base.Ui32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+944))
	if aD == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)+940))
	aE = aD << 2
	R = aE - 4
	aF = 28
	if R&aF != aF {
		goto R
	}
	aK = Q
S:
	if uint32(R) < 28 {
		goto p
	}
	e = aK
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(bT)+2316)) = uint8(k)
	bU = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(bU)+2316)) = uint8(k)
	bV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(bV)+2316)) = uint8(k)
	bW = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(bW)+2316)) = uint8(k)
	bX = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(bX)+2316)) = uint8(k)
	bY = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(bY)+2316)) = uint8(k)
	bZ = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(bZ)+2316)) = uint8(k)
	b0 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(b0)+2316)) = uint8(k)
	aL = e + 32
	if aL != Q+aE {
		e = aL
		goto T
	}
p:
	b1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(y)+4020)), base.Ui32(int32(1))))
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if b2 == 99 {
		goto Q
	}
	goto h
o:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
R:
	S = Q
	aG = 0 - (int32(uint32(R)>>2)+1)&7
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(bS)+2316)) = uint8(aH)
	aI = S + 4
	aJ = aG + aH
	if aJ != 0 {
		S = aI
		aG = aJ
		goto U
	}
	aK = aI
	goto S
i:
	aP = 0
	if au|base.B2i32(q == aP) == aP {
		goto V
	}
	if q != 0 {
		o = q
		goto a
	}
	goto n
c:
	q = U
	goto i
u:
	m.StepsLeft = b - 1
	cf = Fn1061(m, x)
	a = m.M
	b = m.StepsLeft
	U = cf
	goto c
w:
	m.StepsLeft = b - 1
	ce = Fn1064(m, z, x)
	a = m.M
	b = m.StepsLeft
	q = ce
	goto i
v:
	m.StepsLeft = b - 1
	cd = Fn1063(m, x, 1)
	a = m.M
	b = m.StepsLeft
	q = cd
	goto i
V:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = 48
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	ci = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32((p-L)<<2)))
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if uint32(cj) < uint32(aQ) {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	ck = *(*int32)(unsafe.Add(a, uint32(aR)+968))
	if ck != 0 {
		goto j
	}
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if aT == -1 {
		goto W
	}
	V = aT
X:
	if uint32(aS) < uint32(V) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3485(m, aR+832, l, 5, aS, V)
	a = m.M
	b = m.StepsLeft
j:
	o = q
	goto a
W:
	V = aQ
	goto X
x:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, r, cm, aU)
	goto y
}
func Fn2615(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, n, H, I, s, o, c, t, u, d, v, J, K, w, p int32
	var e, x, f, y, L, N, g, z, O, A, k, l, P, B, q, h int32
	var C, i, D, Q, R, j, E, S, r int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	n = F + G
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(H) < uint32(n) {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	} else {
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if I != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
		if o != 0 {
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			*(*int32)(unsafe.Add(a, uint32(o))) = s
			if c == 0 {
			} else {
				if c != 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
					t = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c))) = 0
					if t != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, t)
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
			}
		} else {
			u = l0 + 16
			d = *(*int32)(unsafe.Add(a, uint32(u)))
			*(*int32)(unsafe.Add(a, uint32(u))) = s
			if d == 0 {
			} else {
				if d != 0 {
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
					v = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d))) = 0
					if v != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, v)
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
			}
		}
		J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	} else {
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0)))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		if p != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(p)))
			*(*int32)(unsafe.Add(a, uint32(p))) = w
			if e == 0 {
			} else {
				if e != 0 {
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
					x = *(*int32)(unsafe.Add(a, uint32(e)))
					*(*int32)(unsafe.Add(a, uint32(e))) = 0
					if x != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, x)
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
			}
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l1)))
			*(*int32)(unsafe.Add(a, uint32(l1))) = w
			if f == 0 {
			} else {
				if f != 0 {
					*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
					y = *(*int32)(unsafe.Add(a, uint32(f)))
					*(*int32)(unsafe.Add(a, uint32(f))) = 0
					if y != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, y)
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
			}
		}
		L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	} else {
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	if g != 0 {
		if g != 0 {
			*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
			z = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = 0
			if z != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, z)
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
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	A = 8
	k = l1 + A
	l = l0 + A
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l)))
		q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		if q != 0 {
			h = *(*int32)(unsafe.Add(a, uint32(q)))
			*(*int32)(unsafe.Add(a, uint32(q))) = B
			if h == 0 {
			} else {
				if h != 0 {
					*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
					C = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int32)(unsafe.Add(a, uint32(h))) = 0
					if C != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, C)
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
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = B
			if i == 0 {
			} else {
				if i != 0 {
					*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 16
					D = *(*int32)(unsafe.Add(a, uint32(i)))
					*(*int32)(unsafe.Add(a, uint32(i))) = 0
					if D != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, D)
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
			}
		}
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Q
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	} else {
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if j != 0 {
		if j != 0 {
			*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 16
			E = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = 0
			if E != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, E)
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
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r
	m.StepsLeft = b
	return
}
func Fn2619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, d, u, c, K, g, h, v, w, L, e, f, N, i, j, O int32
	var P, x, Q, k, R, S, T, U, V, p, W, X, Y, y, q, z int32
	var A, Z, aa, ab, B, r, C, D, ac, ad, ae, E, s, F, G, H int32
	var I, l, af, ag, ah, ai, aj, n, o, ak int32
	var J int64
	t = l2
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if u != 0 {
		goto i
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(P)
	x = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x + Q<<4
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(t)
	if t != 0 {
		goto a
	}
	k = base.B2i32(u == 0)
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k&1 != 0 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if T == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U == V {
		goto a
	}
m:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if p == 1 {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if X == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 0
	q = Y
o:
	if q != 0 {
		goto p
	}
	z = y
q:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	if uint32(A) <= 19 {
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if c != 0 {
		goto s
	}
	g = 0
t:
	h = c + g<<2
	v = h + g<<4
	w = 0
	if c == w {
		i = w
		j = h
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < uint32(L) {
		goto u
	}
	e = g<<2 + c + 16
	f = c + 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(e) {
		i = f
		j = e
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(N) < 2 {
		e = e + 16
		f = f + 4
		goto v
	}
	i = f
	j = e
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = 0
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+25)) = 0
	goto j
s:
	g = int32(1) << (uint(32-K) % 32)
	goto t
u:
	i = c
	j = h
	goto d
a:
	m.StepsLeft = b
	return l0
w:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto x
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if R != S {
		goto m
	}
	goto a
f:
	if I != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if l == 1 {
		goto y
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ag == 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = ah + 16
	o = ai + 4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if uint32(aj) <= uint32(n) {
		k = l
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ak) <= 1 {
		n = n + 16
		o = o + 4
		goto z
	}
	k = l
	goto b
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if p != 0 {
		goto B
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = 0
	r = ab
C:
	if r != 0 {
		goto D
	}
	C = B
E:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	if uint32(D) < 17 {
		goto g
	}
	switch D - 17 {
	case 0, 1:
		H = 1
		goto h
	case 2:
		goto g
	default:
	}
	goto e
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = W
	q = 0
	goto o
p:
	z = q
	goto q
r:
	if int32(1)<<(uint(A)%32)&937487 != 0 {
		goto A
	}
	I = 1
	goto f
h:
	I = H
	goto f
g:
	if p != 0 {
		goto F
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ad == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = 0
	s = ae
G:
	if s != 0 {
		goto H
	}
	F = E
I:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	if 20 <= uint32(G) {
		goto e
	}
	H = base.B2i32(G == 19)
	goto h
B:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = Z
	r = 0
	goto C
D:
	C = r
	goto E
F:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = ac
	s = 0
	goto G
H:
	F = s
	goto I
y:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + 16
	k = l
	goto b
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, R, S, y, q, T, z, A, U, f, B, C, D, j, k int32
	var V, W, l, r, E, F, X, Y, Z, s, aa, h, G, H, ab, ac int32
	var I, J, i, t, ad, K, ae, af, ag, ah, ai, e, L, aj, N, ak int32
	var n, al, am, o, u, v, w, an, ao, x, ap, aq, c, p, ar, as int32
	var at, au, av, O, g int32
	var aw, P int64
	Q = m.G0
	d = Q - 32
	m.G0 = d
	switch l3 - 11 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	y = 28
	q = 255
	if base.B2i32(uint32((l3-y)&q) < uint32(y))|base.B2i32(uint32((l3-73)&q) < 6)|(base.B2i32(l3 == 17)|base.B2i32(uint32((l3-56)&q) < 16)) != 0 {
		goto c
	}
	switch l3 - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto c
	default:
	}
	if uint32((l3-25)&255) < 3 {
		goto c
	}
	if uint32(l3) <= 125 {
		goto k
	}
	z = 8573029
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	m.StepsLeft = b - 1
	Fn11114(m, l0, 258, d+16, 1)
	a = m.M
	b = m.StepsLeft
	g = 0
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
j:
	m.StepsLeft = b - 1
	S = Fn2719(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	g = S
	goto a
i:
	m.StepsLeft = b - 1
	R = Fn2718(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	g = R
	goto a
c:
	A = 0
	U = m.G0
	f = U - 32
	m.G0 = f
	B = l0 + 624
	C = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	D = C << 5
	j = B + D
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((k-17)&255) <= 1 {
		goto m
	}
	m.StepsLeft = b - 1
	ac = Fn3364(m, k&255)
	a = m.M
	b = m.StepsLeft
	I = k
	J = D
	i = ac
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0+J+628)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	if ae&1 == 0 {
		goto o
	}
p:
	if i == 536871040 {
		goto q
	}
	if i != 536870925 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 8432773
	m.StepsLeft = b - 1
	ag = Fn2688(m, l0, t, 171, f)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto d
	}
	e = 536870925
e:
	m.G0 = f + 32
	if e == 0 {
		g = A
		goto a
	}
	L = l0 + 628
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aw = *(*int64)(unsafe.Add(a, uint32(L+aj<<5)))
	if e == 536870925 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	al = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if uint32(al) <= 23 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = (0-u)&7 + u
	w = v + 24
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(uint32(an) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	if v != 0 {
		c = v
		goto h
	}
g:
	m.StepsLeft = b - 1
	ao = Fn2611(m, n, 24)
	a = m.M
	b = m.StepsLeft
	x = ao
u:
	if x != 0 {
		c = x
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+73)) = uint8(aq)
	g = A
	goto a
k:
	T = *(*int32)(unsafe.Add(a, uint32(l3<<2)+uint32(_consts[21])))
	z = T
	goto l
v:
	m.StepsLeft = b - 1
	Fn10874(m, r, F)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if l&-268435456 == 268435456 {
		goto w
	}
	s = l & -268238848
	if s != 537001984 {
		goto x
	}
	h = 2
b:
	if h != W-V {
		goto y
	}
	G = k
z:
	H = C << 5
	ab = *(*int32)(unsafe.Add(a, uint32(B+H)+16))
	I = G
	J = H
	i = ab
	goto n
w:
	r = l & 268435455
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+276))
	if uint32(F) <= uint32(r) {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(E)+272))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	h = Z
	goto b
A:
	h = 3
	goto b
x:
	if s == 536936448 {
		h = 1
		goto b
	}
	if s != 536870912 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l&65535*12)+uint32(_consts[22])))
	h = aa
	goto b
y:
	G = 126
	goto z
d:
	e = 0
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8482065
	m.StepsLeft = b - 1
	ai = Fn2688(m, l0, t, 171, f+16)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		e = 536871040
		goto e
	}
	goto d
f:
	m.StepsLeft = b - 1
	ah = Fn2679(m, l0, i, t, l2, I&255)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto d
	}
	e = i
	goto e
o:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(K)+33)))
	if af&64 == 0 {
		goto f
	}
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(N)+168))
	*(*int32)(unsafe.Add(a, uint32(N)+168)) = ak + 1
	goto s
h:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	ar = 1030
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aw
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	at = as & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = *(*int64)(unsafe.Add(a, uint32(L+au<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = P
	m.StepsLeft = b - 1
	av = Fn2682(m, l0, e, l1, d+8, p)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto B
	}
	O = p
C:
	g = O
	goto a
t:
	m.StepsLeft = b - 1
	am = Fn2612(m, n, 24)
	a = m.M
	b = m.StepsLeft
	x = am
	goto u
B:
	O = c
	goto C
}
func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, R, S, y, q, T, z, A, U, f, B, C, D, j, k int32
	var V, W, l, r, E, F, X, Y, Z, s, aa, h, G, H, ab, ac int32
	var I, J, i, t, ad, K, ae, af, ag, ah, ai, e, L, aj, N, ak int32
	var n, al, am, o, u, v, w, an, ao, x, ap, aq, c, p, ar, as int32
	var at, au, av, O, g int32
	var aw, P int64
	Q = m.G0
	d = Q - 32
	m.G0 = d
	switch l3 - 11 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	y = 28
	q = 255
	if base.B2i32(uint32((l3-y)&q) < uint32(y))|base.B2i32(uint32((l3-73)&q) < 6)|(base.B2i32(l3 == 17)|base.B2i32(uint32((l3-56)&q) < 16)) != 0 {
		goto c
	}
	switch l3 - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto c
	default:
	}
	if uint32((l3-25)&255) < 3 {
		goto c
	}
	if uint32(l3) <= 125 {
		goto k
	}
	z = 8573029
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	m.StepsLeft = b - 1
	Fn11114(m, l0, 258, d+16, 1)
	a = m.M
	b = m.StepsLeft
	g = 0
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
j:
	m.StepsLeft = b - 1
	S = Fn2884(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	g = S
	goto a
i:
	m.StepsLeft = b - 1
	R = Fn2883(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	g = R
	goto a
c:
	A = 0
	U = m.G0
	f = U - 32
	m.G0 = f
	B = l0 + 624
	C = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	D = C << 5
	j = B + D
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((k-17)&255) <= 1 {
		goto m
	}
	m.StepsLeft = b - 1
	ac = Fn3364(m, k&255)
	a = m.M
	b = m.StepsLeft
	I = k
	J = D
	i = ac
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0+J+628)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	if ae&1 == 0 {
		goto o
	}
p:
	if i == 536871040 {
		goto q
	}
	if i != 536870925 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 8432773
	m.StepsLeft = b - 1
	ag = Fn2688(m, l0, t, 171, f)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto d
	}
	e = 536870925
e:
	m.G0 = f + 32
	if e == 0 {
		g = A
		goto a
	}
	L = l0 + 628
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aw = *(*int64)(unsafe.Add(a, uint32(L+aj<<5)))
	if e == 536870925 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	al = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if uint32(al) <= 23 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = (0-u)&7 + u
	w = v + 24
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(uint32(an) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	if v != 0 {
		c = v
		goto h
	}
g:
	m.StepsLeft = b - 1
	ao = Fn2611(m, n, 24)
	a = m.M
	b = m.StepsLeft
	x = ao
u:
	if x != 0 {
		c = x
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+73)) = uint8(aq)
	g = A
	goto a
k:
	T = *(*int32)(unsafe.Add(a, uint32(l3<<2)+uint32(_consts[21])))
	z = T
	goto l
v:
	m.StepsLeft = b - 1
	Fn10874(m, r, F)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if l&-268435456 == 268435456 {
		goto w
	}
	s = l & -268238848
	if s != 537001984 {
		goto x
	}
	h = 2
b:
	if h != W-V {
		goto y
	}
	G = k
z:
	H = C << 5
	ab = *(*int32)(unsafe.Add(a, uint32(B+H)+16))
	I = G
	J = H
	i = ab
	goto n
w:
	r = l & 268435455
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+276))
	if uint32(F) <= uint32(r) {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(E)+272))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	h = Z
	goto b
A:
	h = 3
	goto b
x:
	if s == 536936448 {
		h = 1
		goto b
	}
	if s != 536870912 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l&65535*12)+uint32(_consts[22])))
	h = aa
	goto b
y:
	G = 126
	goto z
d:
	e = 0
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8482065
	m.StepsLeft = b - 1
	ai = Fn2688(m, l0, t, 171, f+16)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		e = 536871040
		goto e
	}
	goto d
f:
	m.StepsLeft = b - 1
	ah = Fn2679(m, l0, i, t, l2, I&255)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto d
	}
	e = i
	goto e
o:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(K)+33)))
	if af&64 == 0 {
		goto f
	}
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(N)+168))
	*(*int32)(unsafe.Add(a, uint32(N)+168)) = ak + 1
	goto s
h:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	ar = 1030
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aw
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	at = as & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = *(*int64)(unsafe.Add(a, uint32(L+au<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = P
	m.StepsLeft = b - 1
	av = Fn2867(m, l0, e, l1, d+8, p)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto B
	}
	O = p
C:
	g = O
	goto a
t:
	m.StepsLeft = b - 1
	am = Fn2612(m, n, 24)
	a = m.M
	b = m.StepsLeft
	x = am
	goto u
B:
	O = c
	goto C
}
func Fn2958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, c, bd, be, s, t, u, bf, X, f, Y, v, Z, bg, aa, bh int32
	var ab, w, ac, bi, j, bj, x, y, z, ad, bk, ae, af, ag, ah, d int32
	var bl, bm, g, A, ai, B, C, aj, ak, al, am, bn, an, ao, ap, aq int32
	var D, E, F, ar, bo, as, at, au, k, av, bp, aw, ax, ay, az, aA int32
	var G, aB, aC, bq, br, H, I, J, bs, aD, h, aE, K, aF, bt, aG int32
	var bu, aH, L, aI, bv, l, bw, N, O, P, aJ, bx, aK, aL, aM, aN int32
	var e, by, bz, i, Q, aO, R, S, aP, aQ, aR, aS, bA, aT, aU, aV int32
	var aW, T, U, V, aX, bB, aY, aZ, a0, n, a1, bC, a2, a3, a4, a5 int32
	var a6, W, a7, a8, bD, bE, a9, bF, bG, o, bH, bI, p, bJ int32
	var q, ba, r, bb, bK int64
	bc = m.G0
	c = bc - 32
	m.G0 = c
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be&16390 == 16386 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(H) < uint32(I) {
		goto i
	}
	aI = H
j:
	bv = m.G0
	l = bv - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	m.StepsLeft = b - 1
	bw = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = bw
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bI = m.G0
	p = bI - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	m.StepsLeft = b - 1
	bJ = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = bJ
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bG = m.G0
	o = bG - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	m.StepsLeft = b - 1
	bH = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = bH
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 536871015
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	bF = Fn3141(m, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = b
	return bF
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(s) < uint32(t) {
		goto o
	}
	ac = s
p:
	bi = m.G0
	j = bi - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	m.StepsLeft = b - 1
	bj = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = bj
	base.Wasm_trap_unreachable()
	for {
	}
q:
	x = 536871015
	y = 0
	if l1 != f {
		goto r
	}
	ag = y
s:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if bl != 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if au == 0 {
		goto a
	}
	k = d + 8
	av = au << 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if bp == x {
		aA = k
		G = y
		goto d
	}
	aw = 16
	ax = av - aw
	if ax != 0 {
		k = k + aw
		av = ax
		goto u
	}
a:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if br == 0 {
		goto m
	}
	goto c
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	X = s
	f = l1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bf+X<<2)))
	if -1879048192 <= Y {
		goto w
	}
	aa = u + 396
x:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bh == 14 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if uint32(w) < uint32(t) {
		X = w
		f = ab
		goto v
	}
	ac = w
	goto p
w:
	v = Y & 268435455
	Z = *(*int32)(unsafe.Add(a, uint32(u)+156))
	if uint32(Z) <= uint32(v) {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)+152))
	aa = bg + v*20 + 16
	goto x
r:
	z = l1
	ad = y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	ae = ad + bk
	af = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if af != f {
		z = af
		ad = ae
		goto y
	}
	ag = ae
	goto s
d:
	if G != 0 {
		goto z
	}
	aB = aA
A:
	q = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if q&255 == 6 {
		goto B
	}
	ba = q
C:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(aC)
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(aC)
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	goto a
e:
	if uint32(ay) <= 1 {
		goto a
	}
	aA = 0
	G = az
	goto d
t:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bm == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = -934151826
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = int32(uint32(A) >> (uint(ai) % 32))
	C = *(*int32)(unsafe.Add(a, uint32(g+B<<2)))
	if C == 0 {
		goto a
	}
	aj = 32 - ai
	if g != 0 {
		goto D
	}
	ak = 0
E:
	al = g + ak<<2
	if A == C&-2 {
		goto F
	}
G:
	an = -1
	ao = int32(int64(an<<(uint(aj)%32)) ^ int64(an))
	ap = ao & (B + 1)
	aq = *(*int32)(unsafe.Add(a, uint32(g+ap<<2)))
	if aq == 0 {
		goto a
	}
	D = 2
	E = ap
	F = aq
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == F&-2 {
		goto I
	}
J:
	as = (D + E) & ao
	at = *(*int32)(unsafe.Add(a, uint32(g+as<<2)))
	if at != 0 {
		D = D + 1
		E = as
		F = at
		goto H
	}
	goto a
D:
	ak = int32(1) << (uint(aj) % 32)
	goto E
F:
	am = al + B<<4
	bn = *(*int32)(unsafe.Add(a, uint32(am)))
	if x == bn {
		ay = C
		az = am
		goto e
	}
	goto G
I:
	ar = al + E<<4
	bo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if x == bo {
		ay = F
		az = ar
		goto e
	}
	goto J
z:
	aB = G
	goto A
B:
	ba = q&72057589743025920 | base.I64_extend_i32_u(ag+int32(uint32(base.I32_wrap_i64(q))>>16))&65535<<16 | 6
	goto C
K:
	N = 536871015
	O = 0
	if l1 != h {
		goto L
	}
	aM = O
M:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aN)
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if by != 0 {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a0 == 0 {
		goto b
	}
	n = e + 8
	a1 = a0 << 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if bC == N {
		a6 = n
		W = O
		goto f
	}
	a2 = 16
	a3 = a1 - a2
	if a3 != 0 {
		n = n + a2
		a1 = a3
		goto O
	}
b:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bE == 0 {
		goto k
	}
	goto c
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	aD = H
	h = l1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bs+aD<<2)))
	if -1879048192 <= aE {
		goto Q
	}
	aG = J + 396
R:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bu == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	if uint32(L) < uint32(I) {
		aD = L
		h = aH
		goto P
	}
	aI = L
	goto j
Q:
	K = aE & 268435455
	aF = *(*int32)(unsafe.Add(a, uint32(J)+156))
	if uint32(aF) <= uint32(K) {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)+152))
	aG = bt + K*20 + 16
	goto R
L:
	P = l1
	aJ = O
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(P)+28)))
	aK = aJ + bx
	aL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aL != h {
		P = aL
		aJ = aK
		goto S
	}
	aM = aK
	goto M
f:
	if W != 0 {
		goto T
	}
	a7 = a6
U:
	r = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	if r&255 == 6 {
		goto V
	}
	bb = r
W:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(a8)
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(a8)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bD)
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	goto b
g:
	if uint32(a4) <= 1 {
		goto b
	}
	a6 = 0
	W = a5
	goto f
N:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bz == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = -934151826
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = int32(uint32(Q) >> (uint(aO) % 32))
	S = *(*int32)(unsafe.Add(a, uint32(i+R<<2)))
	if S == 0 {
		goto b
	}
	aP = 32 - aO
	if i != 0 {
		goto X
	}
	aQ = 0
Y:
	aR = i + aQ<<2
	if Q == S&-2 {
		goto Z
	}
aa:
	aT = -1
	aU = int32(int64(aT<<(uint(aP)%32)) ^ int64(aT))
	aV = aU & (R + 1)
	aW = *(*int32)(unsafe.Add(a, uint32(i+aV<<2)))
	if aW == 0 {
		goto b
	}
	T = 2
	U = aV
	V = aW
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == V&-2 {
		goto ac
	}
ad:
	aY = (T + U) & aU
	aZ = *(*int32)(unsafe.Add(a, uint32(i+aY<<2)))
	if aZ != 0 {
		T = T + 1
		U = aY
		V = aZ
		goto ab
	}
	goto b
X:
	aQ = int32(1) << (uint(aP) % 32)
	goto Y
Z:
	aS = aR + R<<4
	bA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if N == bA {
		a4 = S
		a5 = aS
		goto g
	}
	goto aa
ac:
	aX = aR + U<<4
	bB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if N == bB {
		a4 = V
		a5 = aX
		goto g
	}
	goto ad
T:
	a7 = W
	goto U
V:
	bb = r&72057589743025920 | base.I64_extend_i32_u(aM+int32(uint32(base.I32_wrap_i64(r))>>16))&65535<<16 | 6
	goto W
}
func Fn2996(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, G, l, W, d, n, H, I, o, e, J, p, X, q int32
	var c, Y, K, Z, aa, r, s, ab, t, ac, ad, ae, af, ag, ah, ai int32
	var f, u, aj, v, w, L, g, h, N, O, x, y, ak, al, am, an int32
	var ao, ap, aq, ar, i, z, as, at, P, A, B, j, k, Q, R, S int32
	var au, T, U, V, C int32
	var av, aw, ax, ay int64
	D = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E == 16 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto l
	}
	if 67108863 < uint32(d) {
		goto m
	}
	n = 1
	H = d << 5
	I = d
	o = d<<(uint(n)%32) | base.B2i32(15 < uint32(n<<(uint(0-base.I32_clz(H-n))%32)-H))
n:
	e = o << 4
	m.StepsLeft = b - 1
	J = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		P = I
		A = E
		B = J
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 != 0 {
		goto o
	}
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(X)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return C
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	C = 1
	goto a
f:
	if P == 0 {
		goto p
	}
	j = B
	k = A
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ay
	Q = 16
	R = k + Q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(R) < uint32(S+au<<4) {
		j = j + Q
		k = R
		goto q
	}
	T = S
r:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	U = B
	V = o
	goto g
o:
	x = 0
	y = p & -2
	ak = *(*int32)(unsafe.Add(a, uint32(y)+112))
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al+172)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+112))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+968))
	if ao != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, ak+832)
	a = m.M
	b = m.StepsLeft
	switch x {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if L != 0 {
		goto v
	}
w:
	U = w
	V = D
	goto g
x:
	r = 0
	s = l & -2
	ab = *(*int32)(unsafe.Add(a, uint32(s)+112))
	t = 16
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+968))
	if af != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, ab+832)
	a = m.M
	b = m.StepsLeft
	switch r {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = 16
	m.StepsLeft = b - 1
	G = Fn1061(m, F)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		v = F
		w = G
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&1 != 0 {
		goto x
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+73)) = uint8(W)
	m.StepsLeft = b
	return 0
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 != 0 {
		goto B
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+74)) = uint8(aa)
	m.StepsLeft = b
	return 0
l:
	I = 0
	o = D
	goto n
B:
	c = q & -2
	if c != 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return 0
C:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+160))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Y + K
	m.StepsLeft = b - 1
	Fn1069(m, c, 129, 0)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Z - K
	goto D
E:
	if u == 0 {
		C = r
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = aj
	w = u
	goto h
i:
	goto E
c:
	u = 0
	goto i
d:
	if f != 0 {
		u = f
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
y:
	m.StepsLeft = b - 1
	ai = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	f = ai
	goto d
A:
	m.StepsLeft = b - 1
	ah = Fn1064(m, r, t)
	a = m.M
	b = m.StepsLeft
	f = ah
	goto d
z:
	m.StepsLeft = b - 1
	ag = Fn1063(m, t, 1)
	a = m.M
	b = m.StepsLeft
	f = ag
	goto d
v:
	g = w
	h = v
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aw
	N = 16
	O = h + N
	if uint32(O) < uint32(v+L<<4) {
		g = g + N
		h = O
		goto F
	}
	goto w
G:
	if z == 0 {
		C = x
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = as
	A = at
	B = z
	goto f
j:
	goto G
b:
	z = 0
	goto j
e:
	if i != 0 {
		z = i
		goto j
	}
	if y == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, y)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	m.StepsLeft = b - 1
	ar = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	i = ar
	goto e
u:
	m.StepsLeft = b - 1
	aq = Fn1064(m, x, e)
	a = m.M
	b = m.StepsLeft
	i = aq
	goto e
t:
	m.StepsLeft = b - 1
	ap = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	i = ap
	goto e
p:
	T = A
	goto r
}
func Fn3006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, k, u, v, w, l, x, y, z, f, A, g, n, B, C int32
	var D, o, E, F, G, h, H, I, p, d, q, J, K, L, r, N int32
	var O, P, i, Q, R, s, t, j, S, T int32
	c = l1
	if c|base.B2i32(l2 != 1) == 0 {
		goto c
	}
	if base.B2i32(c != 1)|base.B2i32(l2 != 2) == 0 {
		goto d
	}
	if 16777215 < uint32(c) {
		goto e
	}
	if l2 != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 1
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+74)) = uint8(T)
	m.StepsLeft = b
	return 0
e:
	j = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, j, 293, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return j
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = e + 1
	if k < 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == u {
		goto g
	}
	l = k
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = 228
	*(*uint8)(unsafe.Add(a, uint32(x+e))) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	f = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = f
	A = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(f) <= uint32(A) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b - 1
	v = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		l = w + 1
		goto h
	}
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = g + 1
	if n < 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == B {
		goto i
	}
	o = n
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = 229
	*(*uint8)(unsafe.Add(a, uint32(E+g))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	h = G + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = h
	H = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(h) <= uint32(H) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = h
	m.StepsLeft = b
	return 1
i:
	m.StepsLeft = b - 1
	C = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		o = D + 1
		goto j
	}
	m.StepsLeft = b
	return 0
f:
	I = int32(uint32(c) >> 16)
	p = l2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = d + 4
	if q < 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(J-d) <= 3 {
		goto l
	}
	r = q
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = 230
	*(*uint8)(unsafe.Add(a, uint32(N+d))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	i = P + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(Q) < uint32(i) {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = R + d
	*(*uint16)(unsafe.Add(a, uint32(s)+1)) = uint16(c)
	*(*uint8)(unsafe.Add(a, uint32(s+3))) = uint8(I)
	t = p - 1
	if t != 0 {
		p = t
		goto k
	}
	goto a
l:
	m.StepsLeft = b - 1
	K = Fn11124(m, l0+12, 4, 128)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		r = L + 4
		goto m
	}
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = i
	goto o
}
func Fn3137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bl, n, w, J, bm, bn, A, ao, K, bo, bp, L, N, ap, bq, br int32
	var aq, o, bs, s, x, O, bt, bu, B, ar, P, bv, bw, Q, R, as int32
	var bx, by, at, bz, bA, au, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, av, bN, aw, bO, ax, bP, bQ, ay, bR, bS, bT, S, bU, bV int32
	var bW, d, T, bX, az, bY, bZ, b0, b1, b2, b3, b4, b5, aA, h, b6 int32
	var aB, t, b7, b8, b9, ca, aC, cb, cc, cd, ce, cf, cg, aD, aE, aF int32
	var aG, C, ch, ci, cj, ck, D, p, cl, u, y, U, cm, cn, E, aH int32
	var V, co, cp, W, X, aI, cq, cr, aJ, cs, ct, aK, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, aL, cG, aM, cH, aN, cI, cJ, aO int32
	var cK, cL, cM, Y, cN, cO, cP, e, Z, cQ, aP, cR, c, cS, aQ, aR int32
	var F, cT, cU, cV, aS, cW, cX, cY, aT, cZ, c0, c1, aU, aa, aV, q int32
	var c2, v, z, ab, c3, c4, G, aW, ac, c5, c6, ad, ae, aX, c7, c8 int32
	var aY, c9, da, aZ, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var a0, dn, a1, do, a2, dp, dq, a3, dr, ds, dt, af, du, dv, dw, f int32
	var ag, dx, a4, dy, dz, a5, a6, H, dA, dB, dC, a7, dD, dE, dF, a8 int32
	var dG, dH, dI, a9, ah, dJ, i, ba, l, dK, k, dL, bb, ai, bc, dM int32
	var bd, j, be, r, dN, dO, dP, dQ, bf, dR, dS, dT, dU, dV, bg, aj int32
	var I, bh, bi, bj, ak, al, dW, bk, am, dX, g, an, dY int32
	var dZ, d0, d1, d2 float64
	_, _ = b6, dL
	bl = m.G0
	n = bl - 48
	m.G0 = n
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if J == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)+104))
	*(*int32)(unsafe.Add(a, uint32(J)+104)) = bn + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+92))
	K = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if K == 0 {
		L = ao
		N = A
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)+104))
	bp = *(*int32)(unsafe.Add(a, uint32(K)+108))
	if uint32(bp) <= uint32(bo) {
		ap = A
		goto o
	}
	L = ao
	N = A
g:
	if uint32(L) < uint32(n) {
		goto p
	}
	ap = N
o:
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+72)) = uint8(bq)
	g = 0
a:
	an = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if an != 0 {
		goto q
	}
r:
	m.G0 = n + 48
	m.StepsLeft = b
	return g
p:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch br - 1014 {
	case 0, 1:
		goto s
	case 2:
		goto t
	default:
	case 16, 18:
		goto u
	case 20:
		goto v
	case 32:
		goto w
	}
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(dX)
	g = 1
	goto a
n:
	bm = *(*int32)(unsafe.Add(a, uint32(w)+92))
	L = bm
	N = w
	goto g
v:
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(dJ)
	d2 = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(n))) = d2
	i = l0 + 420
	ba = 16
	l = n + ba
	dK = m.G0
	k = dK - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 30
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	m.StepsLeft = b - 1
	dL = Fn10906(m, k+ba, 8497246, n)
	a = m.M
	b = m.StepsLeft
	bb = 29
	ai = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(bb) <= uint32(ai) {
		goto x
	}
	bc = ai
y:
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(l+bc))) = uint8(dM)
	m.G0 = k + 32
	bd = ai + l
	j = bd - l
	be = l0 + 424
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if dN == 1 {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(dT-r) < uint32(j) {
		goto A
	}
	bg = r
B:
	aj = bg + j
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aj
	if uint32(aj) < uint32(r) {
		goto C
	}
	if l != 0 {
		goto D
	}
	I = 1
E:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bh != 0 {
		goto F
	}
	bi = 2
G:
	bj = r<<1 + bi
	if uint32(j) <= 15 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn315(m, I, j, bj, aj-r)
	a = m.M
	b = m.StepsLeft
f:
	am = 1
h:
	g = am
	goto a
t:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = m.G0
	u = cl - 48
	m.G0 = u
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(y)+100))
	if U == 0 {
		goto I
	}
	cn = *(*int32)(unsafe.Add(a, uint32(U)+104))
	*(*int32)(unsafe.Add(a, uint32(U)+104)) = cn + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(E)+92))
	V = *(*int32)(unsafe.Add(a, uint32(y)+100))
	if V == 0 {
		W = aH
		X = E
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)+104))
	cp = *(*int32)(unsafe.Add(a, uint32(V)+108))
	if uint32(cp) <= uint32(co) {
		aI = E
		goto J
	}
	W = aH
	X = E
i:
	if uint32(W) < uint32(u) {
		goto K
	}
	aI = X
J:
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(aI)+72)) = uint8(cq)
	e = 0
b:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+100))
	if Z != 0 {
		goto L
	}
M:
	m.G0 = u + 48
	if e == 0 {
		goto N
	}
	aP = 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cR != aP {
		g = aP
		goto a
	}
	c = l0 + 420
	cS = 91
	aQ = l0 + 424
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cT == 1 {
		goto O
	}
	if F == aR {
		goto P
	}
	aT = F
Q:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = 91
	*(*uint16)(unsafe.Add(a, uint32(cZ+aT<<1))) = uint16(c0)
R:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c1 + aU
	aa = aU
j:
	if aa == 0 {
		goto S
	}
	aV = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c2 = m.G0
	v = c2 - 48
	m.G0 = v
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if ab == aV {
		goto T
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ab)+104))
	*(*int32)(unsafe.Add(a, uint32(ab)+104)) = c4 + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if ac == 0 {
		ad = aW
		ae = G
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+108))
	if uint32(c6) <= uint32(c5) {
		aX = G
		goto U
	}
	ad = aW
	ae = G
k:
	if uint32(ad) < uint32(v) {
		goto V
	}
	aX = ae
U:
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+72)) = uint8(c7)
	f = 0
c:
	ag = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if ag != 0 {
		goto W
	}
X:
	m.G0 = v + 48
	if f == 0 {
		g = aV
		goto a
	}
	a4 = 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dy != a4 {
		g = a4
		goto a
	}
	dz = 93
	a5 = l0 + 424
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if dA == 1 {
		goto Y
	}
	if H == a6 {
		goto Z
	}
	a8 = H
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dH = 93
	*(*uint16)(unsafe.Add(a, uint32(dG+a8<<1))) = uint16(dH)
ab:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dI + a9
	ah = a9
l:
	g = ah
	goto a
w:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aA)
	h = l0 + 420
	b6 = 8443122
	aB = l0 + 424
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if b7 == aA {
		goto ac
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ce-t) <= 3 {
		goto ad
	}
	aD = t
ae:
	aE = aD + 4
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aE
	if uint32(t) <= uint32(aE) {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	b5 = Fn3185(m, b3, l0+420, b4)
	a = m.M
	b = m.StepsLeft
	g = b5
	goto a
s:
	aq = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bs = m.G0
	s = bs - 48
	m.G0 = s
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if O == aq {
		goto ag
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)+104))
	*(*int32)(unsafe.Add(a, uint32(O)+104)) = bu + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(B)+92))
	P = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if P == 0 {
		Q = ar
		R = B
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)+104))
	bw = *(*int32)(unsafe.Add(a, uint32(P)+108))
	if uint32(bw) <= uint32(bv) {
		as = B
		goto ah
	}
	Q = ar
	R = B
m:
	if uint32(Q) < uint32(s) {
		goto ai
	}
	as = R
ah:
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(as)+72)) = uint8(bx)
	d = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if T != 0 {
		goto aj
	}
ak:
	m.G0 = s + 48
	if d == 0 {
		g = aq
		goto a
	}
	az = 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bY != az {
		g = az
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	m.StepsLeft = b - 1
	b1 = Fn3139(m, l0, b0)
	a = m.M
	b = m.StepsLeft
	g = b1
	goto a
ai:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	switch by - 1014 {
	case 0, 1:
		goto al
	case 2:
		goto am
	default:
	case 16, 18:
		goto an
	case 20:
		goto ao
	case 32:
		goto ap
	}
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bW)
	d = 1
	goto d
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	Q = bt
	R = x
	goto m
ao:
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bT)
	dZ = *(*float64)(unsafe.Add(a, uint32(o)+16))
	*(*float64)(unsafe.Add(a, uint32(s))) = dZ
	S = s + 16
	m.StepsLeft = b - 1
	bU = Fn3140(m, S, 8497246, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bV = Fn1520(m, l0+420, S, bU+S)
	a = m.M
	b = m.StepsLeft
	d = bV
	goto d
am:
	bL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	bM = Fn3137(m, l0, bL, l2)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto aq
	}
	av = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bN != av {
		d = av
		goto d
	}
	aw = l0 + 420
	m.StepsLeft = b - 1
	bO = Fn1817(m, aw, 91)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		goto ar
	}
	ax = 0
	bP = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.StepsLeft = b - 1
	bQ = Fn3137(m, l0, bP, l2)
	a = m.M
	b = m.StepsLeft
	if bQ == ax {
		d = ax
		goto d
	}
	ay = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bR != ay {
		d = ay
		goto d
	}
	m.StepsLeft = b - 1
	bS = Fn1817(m, aw, 93)
	a = m.M
	b = m.StepsLeft
	d = bS
	goto d
ap:
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bJ)
	m.StepsLeft = b - 1
	bK = Fn1158(m, l0+420, 8443122)
	a = m.M
	b = m.StepsLeft
	d = bK
	goto d
an:
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	bI = Fn3185(m, bG, l0+420, bH)
	a = m.M
	b = m.StepsLeft
	d = bI
	goto d
al:
	at = 0
	bz = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	bA = Fn3137(m, l0, bz, l2)
	a = m.M
	b = m.StepsLeft
	if bA == at {
		d = at
		goto d
	}
	au = 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bB != au {
		d = au
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	m.StepsLeft = b - 1
	bE = Fn3139(m, l0, bD)
	a = m.M
	b = m.StepsLeft
	d = bE
	goto d
aq:
	d = 0
	goto d
ar:
	d = 0
	goto d
aj:
	bX = *(*int32)(unsafe.Add(a, uint32(T)+104))
	*(*int32)(unsafe.Add(a, uint32(T)+104)) = bX - 1
	goto ak
e:
	g = D
	goto a
ac:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(b8) < uint32(t+4) {
		goto as
	}
	aC = t
at:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cc = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(aC+cb))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cd + 4
	D = 1
	goto e
as:
	m.StepsLeft = b - 1
	b9 = Fn1105(m, aB, 4)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(h)+16))
		aC = ca
		goto at
	}
	D = 0
	goto e
ad:
	m.StepsLeft = b - 1
	cf = Fn1106(m, aB, 4)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		cg = *(*int32)(unsafe.Add(a, uint32(h)+16))
		aD = cg
		goto ae
	}
	D = 0
	goto e
af:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aF != 0 {
		goto au
	}
	aG = 2
av:
	C = t<<1 + aG
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(ci)
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(cj)
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(ck)
	D = 1
	goto e
au:
	aG = aF
	goto av
K:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	switch cr - 1014 {
	case 0, 1:
		goto aw
	case 2:
		goto ax
	default:
	case 16, 18:
		goto ay
	case 20:
		goto az
	case 32:
		goto aA
	}
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cP)
	e = 1
	goto b
I:
	cm = *(*int32)(unsafe.Add(a, uint32(y)+92))
	W = cm
	X = y
	goto i
az:
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cM)
	d0 = *(*float64)(unsafe.Add(a, uint32(p)+16))
	*(*float64)(unsafe.Add(a, uint32(u))) = d0
	Y = u + 16
	m.StepsLeft = b - 1
	cN = Fn3140(m, Y, 8497246, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cO = Fn1520(m, l0+420, Y, cN+Y)
	a = m.M
	b = m.StepsLeft
	e = cO
	goto b
ax:
	cE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	cF = Fn3137(m, l0, cE, l2)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		goto aB
	}
	aL = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cG != aL {
		e = aL
		goto b
	}
	aM = l0 + 420
	m.StepsLeft = b - 1
	cH = Fn1817(m, aM, 91)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto aC
	}
	aN = 0
	cI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.StepsLeft = b - 1
	cJ = Fn3137(m, l0, cI, l2)
	a = m.M
	b = m.StepsLeft
	if cJ == aN {
		e = aN
		goto b
	}
	aO = 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cK != aO {
		e = aO
		goto b
	}
	m.StepsLeft = b - 1
	cL = Fn1817(m, aM, 93)
	a = m.M
	b = m.StepsLeft
	e = cL
	goto b
aA:
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cC)
	m.StepsLeft = b - 1
	cD = Fn1158(m, l0+420, 8443122)
	a = m.M
	b = m.StepsLeft
	e = cD
	goto b
ay:
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	cB = Fn3185(m, cz, l0+420, cA)
	a = m.M
	b = m.StepsLeft
	e = cB
	goto b
aw:
	aJ = 0
	cs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	ct = Fn3137(m, l0, cs, l2)
	a = m.M
	b = m.StepsLeft
	if ct == aJ {
		e = aJ
		goto b
	}
	aK = 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cu != aK {
		e = aK
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	m.StepsLeft = b - 1
	cx = Fn3139(m, l0, cw)
	a = m.M
	b = m.StepsLeft
	e = cx
	goto b
aB:
	e = 0
	goto b
aC:
	e = 0
	goto b
L:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+104))
	*(*int32)(unsafe.Add(a, uint32(Z)+104)) = cQ - 1
	goto M
N:
	g = 0
	goto a
O:
	if F == aR {
		goto aD
	}
	aS = F
aE:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(aS+cW))) = uint8(cS)
	goto R
aD:
	m.StepsLeft = b - 1
	cU = Fn1105(m, aQ, 1)
	a = m.M
	b = m.StepsLeft
	if cU != 0 {
		cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
		aS = cV
		goto aE
	}
	aa = 0
	goto j
P:
	m.StepsLeft = b - 1
	cX = Fn1106(m, aQ, 1)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(c)+16))
		aT = cY
		goto Q
	}
	aa = 0
	goto j
S:
	g = 0
	goto a
V:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	switch c8 - 1014 {
	case 0, 1:
		goto aF
	case 2:
		goto aG
	default:
	case 16, 18:
		goto aH
	case 20:
		goto aI
	case 32:
		goto aJ
	}
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(dw)
	f = 1
	goto c
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	ad = c3
	ae = z
	goto k
aI:
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(dt)
	d1 = *(*float64)(unsafe.Add(a, uint32(q)+16))
	*(*float64)(unsafe.Add(a, uint32(v))) = d1
	af = v + 16
	m.StepsLeft = b - 1
	du = Fn3140(m, af, 8497246, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dv = Fn1520(m, l0+420, af, du+af)
	a = m.M
	b = m.StepsLeft
	f = dv
	goto c
aG:
	dl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	dm = Fn3137(m, l0, dl, l2)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		goto aK
	}
	a0 = 1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dn != a0 {
		f = a0
		goto c
	}
	a1 = l0 + 420
	m.StepsLeft = b - 1
	do = Fn1817(m, a1, 91)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		goto aL
	}
	a2 = 0
	dp = *(*int32)(unsafe.Add(a, uint32(q)+20))
	m.StepsLeft = b - 1
	dq = Fn3137(m, l0, dp, l2)
	a = m.M
	b = m.StepsLeft
	if dq == a2 {
		f = a2
		goto c
	}
	a3 = 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dr != a3 {
		f = a3
		goto c
	}
	m.StepsLeft = b - 1
	ds = Fn1817(m, a1, 93)
	a = m.M
	b = m.StepsLeft
	f = ds
	goto c
aJ:
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(dj)
	m.StepsLeft = b - 1
	dk = Fn1158(m, l0+420, 8443122)
	a = m.M
	b = m.StepsLeft
	f = dk
	goto c
aH:
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	di = Fn3185(m, dg, l0+420, dh)
	a = m.M
	b = m.StepsLeft
	f = di
	goto c
aF:
	aY = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	da = Fn3137(m, l0, c9, l2)
	a = m.M
	b = m.StepsLeft
	if da == aY {
		f = aY
		goto c
	}
	aZ = 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if db != aZ {
		f = aZ
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+16))
	m.StepsLeft = b - 1
	de = Fn3139(m, l0, dd)
	a = m.M
	b = m.StepsLeft
	f = de
	goto c
aK:
	f = 0
	goto c
aL:
	f = 0
	goto c
W:
	dx = *(*int32)(unsafe.Add(a, uint32(ag)+104))
	*(*int32)(unsafe.Add(a, uint32(ag)+104)) = dx - 1
	goto X
Y:
	if H == a6 {
		goto aM
	}
	a7 = H
aN:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(a7+dD))) = uint8(dz)
	goto ab
aM:
	m.StepsLeft = b - 1
	dB = Fn1105(m, a5, 1)
	a = m.M
	b = m.StepsLeft
	if dB != 0 {
		dC = *(*int32)(unsafe.Add(a, uint32(c)+16))
		a7 = dC
		goto aN
	}
	ah = 0
	goto l
Z:
	m.StepsLeft = b - 1
	dE = Fn1106(m, a5, 1)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		dF = *(*int32)(unsafe.Add(a, uint32(c)+16))
		a8 = dF
		goto aa
	}
	ah = 0
	goto l
x:
	bc = bb
	goto y
C:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(dO) < uint32(j+r) {
		goto aO
	}
	bf = r
aP:
	if j != 0 {
		goto aQ
	}
aR:
	dS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dS + j
	goto f
aO:
	m.StepsLeft = b - 1
	dP = Fn1105(m, be, j)
	a = m.M
	b = m.StepsLeft
	if dP != 0 {
		dQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
		bf = dQ
		goto aP
	}
	am = 0
	goto h
aQ:
	dR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryCopy(m, dR+bf, l, j)
	goto aR
A:
	m.StepsLeft = b - 1
	dU = Fn1106(m, be, j)
	a = m.M
	b = m.StepsLeft
	if dU != 0 {
		dV = *(*int32)(unsafe.Add(a, uint32(i)+16))
		bg = dV
		goto B
	}
	am = 0
	goto h
D:
	I = l
	goto E
F:
	bi = bh
	goto G
H:
	if l == bd {
		goto f
	}
	ak = bj
	al = I
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(dW)
	bk = al + 1
	if uint32(bk) < uint32(j+I) {
		ak = ak + 2
		al = bk
		goto aS
	}
	goto f
q:
	dY = *(*int32)(unsafe.Add(a, uint32(an)+104))
	*(*int32)(unsafe.Add(a, uint32(an)+104)) = dY - 1
	goto r
}
func Fn3259(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, o, g, C, D, E, F, G, H, I, b, J, p, e, q, K int32
	var L, N, O, P, r, Q, R, S, T, j, s, t, U, u, V, W int32
	var v, X, Y, k, Z, l, c, f, h, w, x, aa, ab, ac, ad, ae int32
	var af, y, ag, ah, z, ai, aj, A, ak, i, al, am, an, n int32
	_ = U
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if B != 0 {
		goto b
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	switch I - 4 {
	case 0, 3:
		goto d
	default:
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if h != -1 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = f
	x = f + 5
	if x < 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+300))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(ad-f) <= 4 {
		goto i
	}
	y = x
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = 151
	*(*uint8)(unsafe.Add(a, uint32(ag+f))) = uint8(ah)
	z = *(*int32)(unsafe.Add(a, uint32(c)+184))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(ai) < uint32(z) {
		goto k
	}
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aj+f)+1)) = ac
	A = f
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ak != 0 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = i + 424
	al = *(*int32)(unsafe.Add(a, uint32(i)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+424)) = l0 + 124
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+80))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(n)
	m.StepsLeft = d
	return n
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if o != 0 {
		goto o
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(H)
	goto c
o:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	C = *(*int32)(unsafe.Add(a, uint32(g)+140))
	D = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(C+D<<2))) = o
	E = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = E + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto p
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = 160
	p = l0 + 32
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = e + 5
	if q < 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(N-e) <= 4 {
		goto r
	}
	r = q
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if Q&1 != 0 {
		goto t
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(S+e))) = uint8(J)
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	if j != -1 {
		goto v
	}
	t = 0
w:
	*(*int32)(unsafe.Add(a, uint32(e+T)+1)) = t
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	U = 25498240
	u = int32(*(*int8)(unsafe.Add(a, _consts[28])))
	if 0 <= u {
		v = u
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+e)+1)))
	v = W + 2
x:
	X = int32(*(*int8)(unsafe.Add(a, _consts[29])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	k = X + (Y - v)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(Z) < uint32(k) {
		goto y
	}
z:
	l = 1
a:
	if l == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto e
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+74)) = uint8(L)
	l = 0
	goto a
r:
	m.StepsLeft = d - 1
	O = Fn2959(m, b+12, 5)
	a = m.M
	d = m.StepsLeft
	if O != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+20))
		r = P + 5
		goto s
	}
	l = 0
	goto a
t:
	R = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = R + 1
	goto u
B:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
v:
	s = j - e
	if base.B2i32(s < j) != base.B2i32(0 < e) {
		goto B
	}
	t = s
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	goto z
A:
	m.StepsLeft = d
	return 0
n:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = h + 5
	if w < h {
		goto C
	}
	if f == w {
		A = h
		goto m
	}
	goto g
h:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+74)) = uint8(ab)
	m.StepsLeft = d
	return 0
i:
	m.StepsLeft = d - 1
	ae = Fn11124(m, c+12, 5, 128)
	a = m.M
	d = m.StepsLeft
	if ae != 0 {
		af = *(*int32)(unsafe.Add(a, uint32(c)+20))
		y = af + 5
		goto j
	}
	m.StepsLeft = d
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = z
	goto l
}
func Fn3302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, q, I, g, r, s, t, ag, f, J, u, K, v, w, ah, c int32
	var L, N, ai, aj, ak, al, O, am, an, P, Q, x, y, R, S, z int32
	var A, T, B, k, ao, ap, U, d, aq, V, ar, as, at, W, l, j int32
	var n, C, X, Y, au, av, h, o, D, Z, aa, aw, E, ax, ab, ay int32
	var az, i, p, F, ac, ad, aA, G, aB, aC, ae, aD, aE, af, e, aF int32
	var aG, aH int32
	H = 0
	q = l1 & 255
	I = l1 & 224
	if I == 192 {
		goto d
	}
	if q&240 == 224 {
		goto e
	}
	if q&248 != 240 {
		goto f
	}
	g = 3
	r = 65536
	s = 1
	t = 7
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	J = ag - f
	if uint32(g) <= uint32(J) {
		goto g
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f - v
	w = (J + v) & 255
	ah = m.G0
	c = ah - 32
	m.G0 = c
	if w == 2 {
		goto h
	}
	L = 8506024
i:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = L
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(N)
	ai = 30768
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1&15)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1&240)>>4))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(N)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(al)
	if g+v == 2 {
		goto j
	}
	O = 8452466
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 25
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 23
	m.StepsLeft = b - 1
	Fn3296(m, l0, w, 335, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
f:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aC - ae
	aD = 0
	aE = m.G0
	af = 16
	e = aE - af
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aD)
	aF = 30768
	*(*uint16)(unsafe.Add(a, uint32(e)+11)) = uint16(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1&15)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1&240)>>4))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 11
	m.StepsLeft = b - 1
	Fn3296(m, l0, ae, 334, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + af
	m.StepsLeft = b
	return 0
d:
	g = 1
	r = 128
	s = H
	t = 31
	goto c
e:
	g = 2
	r = 2048
	s = H
	t = 15
	goto c
a:
	if base.B2i32(l&32736 != 864)&base.B2i32(uint32(C) <= 1114111) == 0 {
		goto l
	}
	if uint32(j) < uint32(r) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	m.StepsLeft = b
	return 1
n:
	W = z << 6
	l = z
	j = W | T&63
	n = A
	C = W
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = B - k
	ao = 0
	ap = m.G0
	U = 16
	d = ap - U
	m.G0 = d
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aq+k-1))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ao)
	ar = 30768
	*(*uint16)(unsafe.Add(a, uint32(d)+11)) = uint16(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(V&15)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>4))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 11
	m.StepsLeft = b - 1
	Fn3296(m, l0, k, 336, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + U
	m.StepsLeft = b
	return 0
o:
	P = q & t
	Q = P << 6
	x = Q | K&63
	if I == 192 {
		goto p
	}
	y = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = y
	R = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -65 < R {
		B = y
		k = 3
		goto b
	}
	S = x << 6
	z = S | R&63
	if s == 0 {
		goto q
	}
	A = f + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = A
	T = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if T <= -65 {
		goto n
	}
	B = A
	k = 4
	goto b
g:
	u = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = u
	K = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if K < -64 {
		goto o
	}
	B = u
	k = 2
	goto b
h:
	L = 8449531
	goto i
j:
	O = 8637602
	goto k
p:
	l = P
	j = x
	n = u
	C = Q
	goto a
q:
	l = x
	j = z
	n = y
	C = S
	goto a
l:
	X = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = n - X
	if l&131040 == 864 {
		goto r
	}
	Y = 8561246
s:
	au = 0
	av = m.G0
	h = av - 32
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+31)) = uint8(au)
	o = j
	D = h + 29
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = 15
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o&aa)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(D+Z))) = uint8(aw)
	E = D - Z
	if uint32(aa) < uint32(o) {
		o = int32(uint32(o) >> 4)
		D = E
		goto t
	}
	ax = 30768
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	m.StepsLeft = b - 1
	Fn3296(m, l0, X, 337, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 32
	m.StepsLeft = b
	return 0
r:
	Y = 8502864
	goto s
m:
	ab = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = n - ab
	ay = 0
	az = m.G0
	i = az - 32
	m.G0 = i
	*(*uint8)(unsafe.Add(a, uint32(i)+31)) = uint8(ay)
	p = j
	F = i + 29
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 1
	ad = 15
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p&ad)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(F+ac))) = uint8(aA)
	G = F - ac
	if uint32(ad) < uint32(p) {
		p = int32(uint32(p) >> 4)
		F = G
		goto u
	}
	aB = 30768
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8477703
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	m.StepsLeft = b - 1
	Fn3296(m, l0, ab, 337, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 32
	m.StepsLeft = b
	return 0
}
func Fn3310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, q, I, g, r, s, t, ag, f, J, u, K, v, w, ah, c int32
	var L, N, ai, aj, ak, al, O, am, an, P, Q, x, y, R, S, z int32
	var A, T, B, k, ao, ap, U, d, aq, V, ar, as, at, W, l, j int32
	var n, C, X, Y, au, av, h, o, D, Z, aa, aw, E, ax, ab, ay int32
	var az, i, p, F, ac, ad, aA, G, aB, aC, ae, aD, aE, af, e, aF int32
	var aG, aH int32
	H = 0
	q = l1 & 255
	I = l1 & 224
	if I == 192 {
		goto d
	}
	if q&240 == 224 {
		goto e
	}
	if q&248 != 240 {
		goto f
	}
	g = 3
	r = 65536
	s = 1
	t = 7
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	J = ag - f
	if uint32(g) <= uint32(J) {
		goto g
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f - v
	w = (J + v) & 255
	ah = m.G0
	c = ah - 32
	m.G0 = c
	if w == 2 {
		goto h
	}
	L = 8506024
i:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = L
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(N)
	ai = 30768
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1&15)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1&240)>>4))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(N)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(al)
	if g+v == 2 {
		goto j
	}
	O = 8452466
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 25
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 23
	m.StepsLeft = b - 1
	Fn3305(m, l0, w, 335, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
f:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aC - ae
	aD = 0
	aE = m.G0
	af = 16
	e = aE - af
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aD)
	aF = 30768
	*(*uint16)(unsafe.Add(a, uint32(e)+11)) = uint16(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1&15)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1&240)>>4))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 11
	m.StepsLeft = b - 1
	Fn3305(m, l0, ae, 334, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + af
	m.StepsLeft = b
	return 0
d:
	g = 1
	r = 128
	s = H
	t = 31
	goto c
e:
	g = 2
	r = 2048
	s = H
	t = 15
	goto c
a:
	if base.B2i32(l&32736 != 864)&base.B2i32(uint32(C) <= 1114111) == 0 {
		goto l
	}
	if uint32(j) < uint32(r) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	m.StepsLeft = b
	return 1
n:
	W = z << 6
	l = z
	j = W | T&63
	n = A
	C = W
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = B - k
	ao = 0
	ap = m.G0
	U = 16
	d = ap - U
	m.G0 = d
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aq+k-1))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ao)
	ar = 30768
	*(*uint16)(unsafe.Add(a, uint32(d)+11)) = uint16(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(V&15)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>4))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 11
	m.StepsLeft = b - 1
	Fn3305(m, l0, k, 336, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + U
	m.StepsLeft = b
	return 0
o:
	P = q & t
	Q = P << 6
	x = Q | K&63
	if I == 192 {
		goto p
	}
	y = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = y
	R = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -65 < R {
		B = y
		k = 3
		goto b
	}
	S = x << 6
	z = S | R&63
	if s == 0 {
		goto q
	}
	A = f + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = A
	T = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if T <= -65 {
		goto n
	}
	B = A
	k = 4
	goto b
g:
	u = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = u
	K = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if K < -64 {
		goto o
	}
	B = u
	k = 2
	goto b
h:
	L = 8449531
	goto i
j:
	O = 8637602
	goto k
p:
	l = P
	j = x
	n = u
	C = Q
	goto a
q:
	l = x
	j = z
	n = y
	C = S
	goto a
l:
	X = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = n - X
	if l&131040 == 864 {
		goto r
	}
	Y = 8561246
s:
	au = 0
	av = m.G0
	h = av - 32
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+31)) = uint8(au)
	o = j
	D = h + 29
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = 15
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o&aa)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(D+Z))) = uint8(aw)
	E = D - Z
	if uint32(aa) < uint32(o) {
		o = int32(uint32(o) >> 4)
		D = E
		goto t
	}
	ax = 30768
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	m.StepsLeft = b - 1
	Fn3305(m, l0, X, 337, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 32
	m.StepsLeft = b
	return 0
r:
	Y = 8502864
	goto s
m:
	ab = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = n - ab
	ay = 0
	az = m.G0
	i = az - 32
	m.G0 = i
	*(*uint8)(unsafe.Add(a, uint32(i)+31)) = uint8(ay)
	p = j
	F = i + 29
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 1
	ad = 15
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p&ad)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(F+ac))) = uint8(aA)
	G = F - ac
	if uint32(ad) < uint32(p) {
		p = int32(uint32(p) >> 4)
		F = G
		goto u
	}
	aB = 30768
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8477703
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	m.StepsLeft = b - 1
	Fn3305(m, l0, ab, 337, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 32
	m.StepsLeft = b
	return 0
}
func Fn3383(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bI, f, bJ, bK, bL, bM, d, aC, bN, bO, bP, bQ, v, aa, aD int32
	var bR, bS, bT, aE, bU, bV, bW, ab, bX, ac, aF, bY, bZ, b0, aG, b1 int32
	var b2, b3, ad, b4, b5, aH, z, aI, b6, b7, b8, aJ, b9, ca, cb, ae int32
	var cc, cd, aK, aL, af, ce, cf, r, aM, cg, g, ch, ag, ci, cj, aN int32
	var A, ck, cl, cm, cn, co, cp, aO, aP, cq, cr, x, cs, aQ, ct, cu int32
	var cv, cw, cx, cy, B, n, ah, aR, cz, cA, cB, cC, cD, aS, cE, cF int32
	var cG, ai, cH, e, aT, cI, cJ, cK, cL, aU, w, aj, aV, cM, cN, cO int32
	var aW, cP, cQ, cR, ak, cS, al, aX, cT, cU, cV, aY, cW, cX, cY, am int32
	var cZ, c0, aZ, C, a0, c1, c2, c3, a1, c4, c5, c6, an, c7, c8, a2 int32
	var a3, ao, c9, da, s, c, a4, db, y, dc, dd, a5, D, de, df, dg int32
	var dh, di, dj, dk, dl, ap, E, dm, F, a6, a7, dn, G, a8, a9, aq int32
	var H, ba, bb, do, bc, dp, bd, dq, dr, I, ds, dt, du, dv, J, i int32
	var dw, K, be, dx, dy, dz, dA, dB, bf, dC, dD, dE, dF, bg, dG, dH int32
	var bh, dI, dJ, ar, dK, as, j, bi, L, bj, dL, dM, dN, dO, dP, bk int32
	var dQ, dR, dS, dT, bl, dU, dV, bm, dW, dX, at, dY, au, dZ, t, d0 int32
	var d1, bn, N, d2, d3, d4, d5, d6, d7, O, bo, d8, P, bp, bq, d9 int32
	var Q, br, bs, av, R, bt, bu, S, bv, aw, T, bw, bx, ea, U, by int32
	var bz, ax, V, bA, bB, W, eb, q, ec, h, ed, ee, o, ay, bC, ef int32
	var eg, eh, ei, ej, bD, ek, el, em, az, en, eo, p, aA, bE, ep, eq int32
	var er, es, et, bF, eu, ev, ew, aB, ex, ey, u, ez, bG, X, eA, eB int32
	var eC, eD, eE, eF, eG, l, eH, bH, Y, eI, eJ, eK, eL, eM, Z int32
	_, _ = dC, dQ
	k = 0
	bI = m.G0
	f = bI - 48
	m.G0 = f
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+420))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = b - 1
	bM = Fn3369(m, bL, f+8)
	a = m.M
	b = m.StepsLeft
	if bM == k {
		Z = k
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if bN&-3 != 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	v = int32(uint32(bQ^-1)>>6) & 1
u:
	if v|0 == 0 {
		goto v
	}
	if base.B2i32(v != 1)|1 == 0 {
		goto w
	}
	if 16777215 < uint32(v) {
		goto x
	}
	b5 = int32(uint32(v) >> 16)
	aH = 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = z + 4
	if aI < 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(b6-z) <= 3 {
		goto z
	}
	aJ = aI
A:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ca = 230
	*(*uint8)(unsafe.Add(a, uint32(b9+z))) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(d)+184))
	ae = cb + 1
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = ae
	cc = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(cc) < uint32(ae) {
		goto B
	}
C:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = cd + z
	*(*uint16)(unsafe.Add(a, uint32(aK)+1)) = uint16(v)
	*(*uint8)(unsafe.Add(a, uint32(aK+3))) = uint8(b5)
	aL = aH - 1
	if aL != 0 {
		aH = aL
		goto y
	}
l:
	r = 1
b:
	if r == 0 {
		Z = k
		goto e
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -1
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cg
	g = f + 8
	ch = m.G0
	ag = ch - 16
	m.G0 = ag
	ci = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ci != 0 {
		goto m
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if cj == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if aN != 0 {
		goto D
	}
E:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	co = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(cp)
m:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	cq = Fn2990(m, aP, 154, f+12)
	a = m.M
	b = m.StepsLeft
	if cq == 0 {
		B = aO
		goto i
	}
	m.StepsLeft = b - 1
	cr = Fn2991(m, aP, ag+12)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		B = aO
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+184))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cs
	aQ = 1
	ct = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ct != 0 {
		B = aQ
		goto i
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if cu != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x + 424
	cv = *(*int32)(unsafe.Add(a, uint32(x)+424))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cv
	*(*int32)(unsafe.Add(a, uint32(x)+424)) = f + 28
	cw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+80))
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cx
	B = aQ
i:
	m.G0 = ag + 16
	if B == 0 {
		l = k
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aR = ah + 1
	if aR < 0 {
		goto G
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ah == cB {
		goto H
	}
	aS = aR
I:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aS
	cE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cF = 3
	*(*uint8)(unsafe.Add(a, uint32(cE+ah))) = uint8(cF)
	cG = *(*int32)(unsafe.Add(a, uint32(n)+184))
	ai = cG + 1
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = ai
	cH = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(cH) < uint32(ai) {
		goto J
	}
K:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if cI&-3 != 0 {
		goto L
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if cL&64 != 0 {
		goto M
	}
	aU = 4
N:
	w = aU
O:
	if w|0 == 0 {
		goto P
	}
	if base.B2i32(w != 1)|1 == 0 {
		goto Q
	}
	if 16777215 < uint32(w) {
		goto R
	}
	c0 = int32(uint32(w) >> 16)
	aZ = 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = C + 4
	if a0 < 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(c1-C) <= 3 {
		goto T
	}
	a1 = a0
U:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a1
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c5 = 230
	*(*uint8)(unsafe.Add(a, uint32(c4+C))) = uint8(c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	an = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = an
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(c7) < uint32(an) {
		goto V
	}
W:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = c8 + C
	*(*uint16)(unsafe.Add(a, uint32(a2)+1)) = uint16(w)
	*(*uint8)(unsafe.Add(a, uint32(a2+3))) = uint8(c0)
	a3 = aZ - 1
	if a3 != 0 {
		aZ = a3
		goto S
	}
n:
	s = 1
c:
	if s == 0 {
		l = k
		goto a
	}
	c = f + 8
	a4 = 0
	db = m.G0
	y = db - 16
	m.G0 = y
	dc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dc != 0 {
		goto o
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if dd == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if a5 != 0 {
		goto X
	}
Y:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	di = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(dj)
o:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	dl = Fn2990(m, dk, 153, f+16)
	a = m.M
	b = m.StepsLeft
	if dl == 0 {
		J = a4
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E != -1 {
		goto Z
	}
	bc = ap
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bc)+184)) = dp
	bd = 1
	dq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dq != 0 {
		J = bd
		goto k
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if dr != 0 {
		goto ab
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I + 424
	ds = *(*int32)(unsafe.Add(a, uint32(I)+424))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ds
	*(*int32)(unsafe.Add(a, uint32(I)+424)) = f + 28
	dt = *(*int32)(unsafe.Add(a, uint32(I)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+80))
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(dv)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = du
	J = bd
k:
	m.G0 = y + 16
	if J == 0 {
		l = k
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dw = 2
	K = *(*int32)(unsafe.Add(a, uint32(i)+20))
	be = K + 1
	if be < 0 {
		goto ac
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if K == dz {
		goto ad
	}
	bf = be
ae:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bf
	dC = 25496976
	dD = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if dD&1 != 0 {
		goto af
	}
ag:
	dF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*uint8)(unsafe.Add(a, uint32(dF+K))) = uint8(dw)
	bg = int32(*(*int8)(unsafe.Add(a, _consts[33])))
	if 0 <= bg {
		bh = bg
		goto ah
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(dG+K)+1)))
	bh = dH + 2
ah:
	dI = int32(*(*int8)(unsafe.Add(a, _consts[34])))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+184))
	ar = dI + (dJ - bh)
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = ar
	dK = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(dK) < uint32(ar) {
		goto ai
	}
aj:
	as = 1
p:
	if as == 0 {
		l = k
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bi = 0
	L = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bj = L + 1
	if bj < bi {
		goto ak
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if L == dN {
		goto al
	}
	bk = bj
am:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bk
	dQ = 25496960
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if dR&1 != 0 {
		goto an
	}
ao:
	dT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*uint8)(unsafe.Add(a, uint32(dT+L))) = uint8(bi)
	bl = int32(*(*int8)(unsafe.Add(a, _consts[36])))
	if 0 <= bl {
		bm = bl
		goto ap
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dU+L)+1)))
	bm = dV + 2
ap:
	dW = int32(*(*int8)(unsafe.Add(a, _consts[37])))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+184))
	at = dW + (dX - bm)
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = at
	dY = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(dY) < uint32(at) {
		goto aq
	}
ar:
	au = 1
q:
	if au == 0 {
		l = k
		goto a
	}
	dZ = m.G0
	t = dZ - 16
	m.G0 = t
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d0 != 0 {
		goto r
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if d1 == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bn != 0 {
		goto as
	}
at:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(d7)
r:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O == -1 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = -1
	m.StepsLeft = b - 1
	d8 = Fn2991(m, bo, t+8)
	a = m.M
	b = m.StepsLeft
	if d8 == 0 {
		goto au
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bp = P - O
	bq = 0
	if base.B2i32(bp < P)^base.B2i32(bq < O) == bq {
		goto av
	}
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = f + 48
	m.StepsLeft = b
	return Z
t:
	v = 0
	goto u
h:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(ce)+74)) = uint8(cf)
	r = 0
	goto b
x:
	af = 0
	m.StepsLeft = b - 1
	Fn2962(m, d, af, 293, af)
	a = m.M
	b = m.StepsLeft
	r = af
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = aa + 1
	if aD < 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aa == bR {
		goto aw
	}
	aE = aD
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = 228
	*(*uint8)(unsafe.Add(a, uint32(bU+aa))) = uint8(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(d)+184))
	ab = bW + 1
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = ab
	bX = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(ab) <= uint32(bX) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = ab
	r = 1
	goto b
aw:
	m.StepsLeft = b - 1
	bS = Fn2959(m, d+12, 1)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
		aE = bT + 1
		goto ax
	}
	r = 0
	goto b
w:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = ac + 1
	if aF < 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ac == bY {
		goto ay
	}
	aG = aF
az:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aG
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = 229
	*(*uint8)(unsafe.Add(a, uint32(b1+ac))) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	ad = b3 + 2
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = ad
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(ad) <= uint32(b4) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = ad
	r = 1
	goto b
ay:
	m.StepsLeft = b - 1
	bZ = Fn2959(m, d+12, 1)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		b0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
		aG = b0 + 1
		goto az
	}
	r = 0
	goto b
z:
	m.StepsLeft = b - 1
	b7 = Fn2959(m, d+12, 4)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		b8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
		aJ = b8 + 4
		goto A
	}
	r = 0
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = ae
	goto C
a:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if eH == 0 {
		Z = l
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bH != 0 {
		goto aA
	}
aB:
	eL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	Z = l
	goto e
D:
	A = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+140))
	cl = *(*int32)(unsafe.Add(a, uint32(A)+144))
	*(*int32)(unsafe.Add(a, uint32(ck+cl<<2))) = aN
	cm = *(*int32)(unsafe.Add(a, uint32(A)+144))
	*(*int32)(unsafe.Add(a, uint32(A)+144)) = cm + 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(cz)+74)) = uint8(cA)
	l = k
	goto a
H:
	m.StepsLeft = b - 1
	cC = Fn11124(m, n+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		l = k
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aS = cD + 1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = ai
	goto K
L:
	w = 3
	goto O
M:
	aU = 3
	goto N
j:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(c9)+74)) = uint8(da)
	s = 0
	goto c
R:
	ao = 0
	m.StepsLeft = b - 1
	Fn2962(m, e, ao, 293, ao)
	a = m.M
	b = m.StepsLeft
	s = ao
	goto c
P:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aV = aj + 1
	if aV < 0 {
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aj == cM {
		goto aC
	}
	aW = aV
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aW
	cP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cQ = 228
	*(*uint8)(unsafe.Add(a, uint32(cP+aj))) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(e)+184))
	ak = cR + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = ak
	cS = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(ak) <= uint32(cS) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = ak
	s = 1
	goto c
aC:
	m.StepsLeft = b - 1
	cN = Fn2959(m, e+12, 1)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		cO = *(*int32)(unsafe.Add(a, uint32(e)+20))
		aW = cO + 1
		goto aD
	}
	s = 0
	goto c
Q:
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = al + 1
	if aX < 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if al == cT {
		goto aE
	}
	aY = aX
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aY
	cW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cX = 229
	*(*uint8)(unsafe.Add(a, uint32(cW+al))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(e)+184))
	am = cY + 2
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = am
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(am) <= uint32(cZ) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = am
	s = 1
	goto c
aE:
	m.StepsLeft = b - 1
	cU = Fn2959(m, e+12, 1)
	a = m.M
	b = m.StepsLeft
	if cU != 0 {
		cV = *(*int32)(unsafe.Add(a, uint32(e)+20))
		aY = cV + 1
		goto aF
	}
	s = 0
	goto c
T:
	m.StepsLeft = b - 1
	c2 = Fn2959(m, e+12, 4)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		c3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
		a1 = c3 + 4
		goto U
	}
	s = 0
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = an
	goto W
X:
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	de = *(*int32)(unsafe.Add(a, uint32(D)+140))
	df = *(*int32)(unsafe.Add(a, uint32(D)+144))
	*(*int32)(unsafe.Add(a, uint32(de+df<<2))) = a5
	dg = *(*int32)(unsafe.Add(a, uint32(D)+144))
	*(*int32)(unsafe.Add(a, uint32(D)+144)) = dg + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto Y
ab:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = -1
	m.StepsLeft = b - 1
	dm = Fn2991(m, ap, y+12)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		J = a4
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a6 = F - E
	a7 = 0
	if base.B2i32(a6 < F)^base.B2i32(a7 < E) == a7 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = do
	goto aa
aH:
	dn = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	G = E
	a8 = a6
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = G + (dn + 1)
	aq = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	if aq == 0 {
		goto aJ
	}
	H = G + aq
	if base.B2i32(aq < 0) != base.B2i32(H < G) {
		goto aG
	}
	ba = F - H
	bb = 0
	if base.B2i32(ba < F)^base.B2i32(bb < H) == bb {
		G = H
		a8 = ba
		goto aK
	}
	goto aI
ac:
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dy = 1
	*(*uint8)(unsafe.Add(a, uint32(dx)+74)) = uint8(dy)
	as = 0
	goto p
ad:
	m.StepsLeft = b - 1
	dA = Fn2959(m, i+12, 1)
	a = m.M
	b = m.StepsLeft
	if dA != 0 {
		dB = *(*int32)(unsafe.Add(a, uint32(i)+20))
		bf = dB + 1
		goto ae
	}
	as = 0
	goto p
af:
	dE = *(*int32)(unsafe.Add(a, uint32(i)+300))
	*(*int32)(unsafe.Add(a, uint32(i)+300)) = dE + 1
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = ar
	goto aj
ak:
	dL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(dL)+74)) = uint8(dM)
	au = 0
	goto q
al:
	m.StepsLeft = b - 1
	dO = Fn2959(m, j+12, 1)
	a = m.M
	b = m.StepsLeft
	if dO != 0 {
		dP = *(*int32)(unsafe.Add(a, uint32(j)+20))
		bk = dP + 1
		goto am
	}
	au = 0
	goto q
an:
	dS = *(*int32)(unsafe.Add(a, uint32(j)+300))
	*(*int32)(unsafe.Add(a, uint32(j)+300)) = dS + 1
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = at
	goto ar
aL:
	if W == 0 {
		l = k
		goto a
	}
	m.StepsLeft = b - 1
	eb = Fn3380(m, l0, bK)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		l = k
		goto a
	}
	q = 0
	ec = m.G0
	h = ec - 48
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -1
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ed
	m.StepsLeft = b - 1
	ee = Fn3129(m, h+8, q)
	a = m.M
	b = m.StepsLeft
	if ee == q {
		u = q
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bC = ay + 1
	if bC < 0 {
		goto aM
	}
	eh = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if ay == eh {
		goto aN
	}
	bD = bC
aO:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bD
	ek = *(*int32)(unsafe.Add(a, uint32(o)+16))
	el = 167
	*(*uint8)(unsafe.Add(a, uint32(ek+ay))) = uint8(el)
	em = *(*int32)(unsafe.Add(a, uint32(o)+184))
	az = em - 1
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = az
	en = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(en) < uint32(az) {
		goto aP
	}
aQ:
	m.StepsLeft = b - 1
	eo = Fn3130(m, h+8)
	a = m.M
	b = m.StepsLeft
	if eo == 0 {
		u = q
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bE = aA + 1
	if bE < 0 {
		goto aR
	}
	er = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aA == er {
		goto aS
	}
	bF = bE
aT:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bF
	eu = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ev = 226
	*(*uint8)(unsafe.Add(a, uint32(eu+aA))) = uint8(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(p)+184))
	aB = ew - 1
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = aB
	ex = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(ex) < uint32(aB) {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	ey = Fn3128(m, h+8)
	a = m.M
	b = m.StepsLeft
	u = ey
d:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if ez != 0 {
		goto aW
	}
aX:
	m.G0 = h + 48
	if u == 0 {
		l = k
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	eG = Fn3370(m, eF)
	a = m.M
	b = m.StepsLeft
	l = eG
	goto a
as:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(N)+140))
	d3 = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(d2+d3<<2))) = bn
	d4 = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(N)+144)) = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto at
g:
	m.G0 = t + 16
	goto aL
s:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == -1 {
		goto aY
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = -1
	m.StepsLeft = b - 1
	aw = Fn2991(m, bv, t+12)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		W = aw
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bw = T - S
	bx = 0
	if base.B2i32(bw < T)^base.B2i32(bx < S) == bx {
		goto aZ
	}
a0:
	goto f
au:
	W = 0
	goto g
av:
	d9 = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	Q = O
	br = bp
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = Q + (d9 + 1)
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br
	if av == 0 {
		goto s
	}
	R = Q + av
	if base.B2i32(av < 0) != base.B2i32(R < Q) {
		goto f
	}
	bt = P - R
	bu = 0
	if base.B2i32(bt < P)^base.B2i32(bu < R) == bu {
		Q = R
		br = bt
		goto a1
	}
	goto f
aY:
	W = 1
	goto g
aZ:
	ea = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	U = S
	by = bw
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = U + (ea + 1)
	ax = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = by
	if ax == 0 {
		W = aw
		goto g
	}
	V = U + ax
	if base.B2i32(ax < 0) != base.B2i32(V < U) {
		goto f
	}
	bA = T - V
	bB = 0
	if base.B2i32(bA < T)^base.B2i32(bB < V) == bB {
		U = V
		by = bA
		goto a2
	}
	goto a0
aM:
	ef = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(ef)+74)) = uint8(eg)
	u = q
	goto d
aN:
	m.StepsLeft = b - 1
	ei = Fn2959(m, o+12, 1)
	a = m.M
	b = m.StepsLeft
	if ei == 0 {
		u = q
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bD = ej + 1
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = az
	goto aQ
aR:
	ep = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(ep)+74)) = uint8(eq)
	u = q
	goto d
aS:
	m.StepsLeft = b - 1
	es = Fn2959(m, p+12, 1)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		u = q
		goto d
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bF = et + 1
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = aB
	goto aV
aW:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if bG != 0 {
		goto a3
	}
a4:
	eD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	goto aX
a3:
	X = *(*int32)(unsafe.Add(a, uint32(h)+36))
	eA = *(*int32)(unsafe.Add(a, uint32(X)+140))
	eB = *(*int32)(unsafe.Add(a, uint32(X)+144))
	*(*int32)(unsafe.Add(a, uint32(eA+eB<<2))) = bG
	eC = *(*int32)(unsafe.Add(a, uint32(X)+144))
	*(*int32)(unsafe.Add(a, uint32(X)+144)) = eC + 1
	goto a4
aA:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+36))
	eI = *(*int32)(unsafe.Add(a, uint32(Y)+140))
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(eI+eJ<<2))) = bH
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(Y)+144)) = eK + 1
	goto aB
}
func Fn3427(m *base.Module, l0 int32) {
	var s uint32
	d := m.StepsLeft
	var c, t, h, u, v, i, j, k, l, n, e, a, b, w, f, g int32
	var x, y, o, p, q, r int32
	c = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(l0)+20)), uint32(c))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(l0)+24)), uint32(c))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(l0)+28)), uint32(c))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(l0)+32)), uint32(c))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(l0)+36)), uint32(c))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(l0)+40)), uint32(c))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(l0)+44)), uint32(c))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(l0)+48)), uint32(c))
	t = 192
	h = l0 + t
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(m.M, uint32(l0)+192))))
	if u&1 == c {
		goto b
	}
	n = c
c:
	e = n
d:
	s++
	if s&2047 == 0 {
		base.SpinRelax()
	}
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a = e<<14 + l0
	b = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a))), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+4)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+8)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+12)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+16)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+20)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+24)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+28)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+32)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+36)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+40)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+44)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+48)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+52)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+56)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+60)), uint32(b))
	w = 64
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+64)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+68)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+72)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+76)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+80)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+84)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+88)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+92)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+96)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+100)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+104)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+108)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+112)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+116)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+120)), uint32(b))
	atomic.StoreUint32((*uint32)(unsafe.Add(m.M, uint32(a)+124)), uint32(b))
	f = e + 1
	if f == w {
		goto a
	}
	g = int32(uint32(f) >> 5)
	x = 0
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(m.M, uint32(h+g<<2)))))
	o = y & (int32(-1) << (uint(f) % 32))
	if o == x {
		goto e
	}
	q = o
	r = g
f:
	e = base.I32_ctz(q) | r<<5
	goto d
a:
	m.StepsLeft = d
	return
b:
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(m.M, uint32(h)))))
	i = v & -2
	if i != 0 {
		goto g
	}
	j = int32(atomic.LoadUint32((*uint32)(unsafe.Add(m.M, uint32(l0)+196))))
	if j == 0 {
		goto a
	}
	k = j
	l = 32
h:
	n = l | base.I32_ctz(k)
	goto c
g:
	k = i
	l = 0
	goto h
e:
	if g == 1 {
		goto a
	}
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(m.M, uint32(l0)+196))))
	if p == 0 {
		goto a
	}
	q = p
	r = 1
	goto f
}
func Fn3485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, n, U, V, W, y, z, X, o, Y, Z, aa, A, i, ab int32
	var B, p, C, q, D, r, E, ac, F, G, H, I, c, ad, d, ae int32
	var af, ag, ah, ai, aj, ak, J, al, am, an, ao, ap, s, aq, ar, t int32
	var K, L, e, as, N, u, v, j, at, f, w, au, k, g, O, x int32
	var av, aw, P, h, l, Q, ax, R, ay, az int32
	_, _, _ = ab, al, aq
	S = l2
	T = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(T+172)))
	U = *(*int32)(unsafe.Add(a, uint32(n)+112))
	V = *(*int32)(unsafe.Add(a, uint32(U)+968))
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2349)) = uint16(y)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2348)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2351)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(l0)+2340)) = base.I64_extend_i32_u(l3) | base.I64_extend_i32_u(l4)<<32
	if W == z {
		goto f
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+2316)) = uint8(an)
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196))))
	if ao != 99 {
		goto a
	}
g:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196)), uint32(S))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	aq = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(s)+1260)), base.Ui32(int32(2))))
	ar = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+1276)), uint32(ar))
	t = *(*int32)(unsafe.Add(a, uint32(s)+112))
	K = t + 24168
	m.StepsLeft = b - 1
	L = Fn1044(m, K)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto h
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay+40))) = L
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(X)+68))
	if o != n {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+968))
	if Z&-2 == 2 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+112))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+3668)) = uint8(A)
	i = *(*int32)(unsafe.Add(a, uint32(o)+112))
	ab = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+4020)), base.Ui32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+944))
	if B == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+940))
	C = B << 2
	q = C - 4
	D = 28
	if q&D != D {
		goto i
	}
	I = p
j:
	if uint32(q) < 28 {
		goto d
	}
	c = I
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+2316)) = uint8(d)
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*uint8)(unsafe.Add(a, uint32(ae)+2316)) = uint8(d)
	af = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*uint8)(unsafe.Add(a, uint32(af)+2316)) = uint8(d)
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*uint8)(unsafe.Add(a, uint32(ag)+2316)) = uint8(d)
	ah = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*uint8)(unsafe.Add(a, uint32(ah)+2316)) = uint8(d)
	ai = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*uint8)(unsafe.Add(a, uint32(ai)+2316)) = uint8(d)
	aj = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*uint8)(unsafe.Add(a, uint32(aj)+2316)) = uint8(d)
	ak = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(ak)+2316)) = uint8(d)
	J = c + 32
	if J != p+C {
		c = J
		goto k
	}
d:
	al = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+4020)), base.Ui32(int32(1))))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196))))
	if am == 99 {
		goto g
	}
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
i:
	r = p
	E = 0 - (int32(uint32(q)>>2)+1)&7
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+2316)) = uint8(F)
	G = r + 4
	H = E + F
	if H != 0 {
		r = G
		E = H
		goto l
	}
	I = G
	goto j
m:
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(az+40))) = R
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[39]))))
	if e != 0 {
		goto n
	}
	N = 0
o:
	u = N << 2
	v = e + u
	j = v + u
	if e == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(at) {
		k = e
		g = v
		goto b
	}
	f = e + 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = f + u
	if uint32(j) <= uint32(w) {
		k = f
		g = w
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(au) < 2 {
		f = f + 4
		goto q
	}
	k = f
	g = w
b:
	if g != j {
		goto r
	}
e:
	m.StepsLeft = b - 1
	R = Fn1046(m, K)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto m
	}
	goto a
n:
	N = int32(1) << (uint(32-as) % 32)
	goto o
p:
	k = 0
	g = v
	goto b
r:
	O = k
	x = g
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	aw = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(av)+28)), uint32(aw))
	P = 4
	h = x + P
	l = O + P
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(h) {
		goto u
	}
	Q = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ax) < 2 {
		h = h + Q
		l = l + Q
		goto t
	}
u:
	if h != j {
		O = l
		x = h
		goto s
	}
	goto e
	goto e
}
func Fn3505(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, n, f, K, o, p, d, L, N, j, q int32
	var r, k, O, P, e, s, Q, c, t, l, R, u, g, h, v, S int32
	var w, x, T, y, z, i, A, B, U, V, W, C, D int32
	var X, Y int64
	_, _ = K, V
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if E == 1 {
		goto d
	}
e:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(n)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+4020)), base.Ui32(int32(1))))
	o = *(*int32)(unsafe.Add(a, uint32(f)+944))
	p = o << 2
	d = *(*int32)(unsafe.Add(a, uint32(f)+940))
	if o == n {
		e = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if N != 0 {
		e = d
		goto b
	}
	j = p - 4
	q = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto a
	}
	r = 4
	k = q + r
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		j = j - r
		q = k
		goto f
	}
	e = k
b:
	s = p + d
	if e == s {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = Q
	t = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	if l != 0 {
		goto h
	}
	y = 0
i:
	*(*int64)(unsafe.Add(a, uint32(c)+1844)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1848)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+1840)) = z
	Y = *(*int64)(unsafe.Add(a, uint32(c)+1832))
	*(*int64)(unsafe.Add(a, uint32(c)+1832)) = Y&-256 + 286
	i = t + 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == s {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = i + 4
	U = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if U == 0 {
		i = B
		goto j
	}
	c = A
	t = B - 4
	goto g
d:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(F)
	X = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = I
	goto e
a:
	V = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+4020)), base.Ui32(int32(1))))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if D != 4 {
		goto k
	}
l:
	m.StepsLeft = b
	return
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1832)))
	u = int32(1) << (uint(32-R) % 32)
	g = l
	h = l + u<<2 + 16
	v = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(S) < 2 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if h == w {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	x = v - 1
	if x != 0 {
		g = g + 4
		h = h + 24
		v = x
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	y = T
	goto i
k:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 4
	goto l
}
func Fn3644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var aw uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, e, ay, c, f, az, aA, aB, K, aC, o, L, N, aD, aE, O int32
	var aF, aG, p, P, q, r, aH, aI, Q, aJ, h, R, S, T, s, U int32
	var V, j, t, u, W, aK, X, Y, v, Z, aa, ab, w, x, ac, aL int32
	var y, ad, ae, i, g, aM, aN, d, z, k, af, aO, ag, ah, l, aP int32
	var ai, aj, ak, al, A, B, C, D, E, aQ, F, n, aR, G, H, am int32
	var aS, aT, aU, aV, aW, an, ao, aX, aY, aZ, I, ap, a0, a1, aq, a2 int32
	var a3, a4, ar, as, a5, a6, at, a7, a8, au, a9, ba, bb, bc, J, bd int32
	var be, av, bf int32
	_, _, _, _, _, _, _ = aG, aR, aY, aZ, a3, bd, bf
	ax = m.G0
	e = ax - 16
	m.G0 = e
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ay)
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if c == 0 {
		goto a
	}
	if c&1048575 != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(P)
	q = p + 7160
	r = e + 8
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+48))))
	if aH != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[41]))))
	S = 32 - R
	if h != 0 {
		goto j
	}
	T = 0
k:
	s = h + T<<2
	U = -2
	V = c * -480352335
	if uint32(V) <= 1 {
		goto l
	}
	j = V & U
m:
	t = int32(uint32(j) >> (uint(R) % 32))
	u = s + t<<3
	W = *(*int32)(unsafe.Add(a, uint32(h+t<<2)))
	if W == 0 {
		i = u
		goto b
	}
	if j == W&-2 {
		goto n
	}
o:
	X = -1
	Y = int32(int64(X<<(uint(S)%32)) ^ int64(X))
	v = Y & (t + 1)
	Z = s + v<<3
	aa = *(*int32)(unsafe.Add(a, uint32(h+v<<2)))
	if aa == 0 {
		i = Z
		goto b
	}
	ab = v
	w = 2
	x = Z
	ac = aa
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == ac&-2 {
		goto q
	}
r:
	y = (ab + w) & Y
	ad = s + y<<3
	ae = *(*int32)(unsafe.Add(a, uint32(h+y<<2)))
	if ae != 0 {
		ab = y
		w = w + 1
		x = ad
		ac = ae
		goto p
	}
	i = ad
b:
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aN != 0 {
		goto s
	}
t:
	am = g & -1048576
	aS = *(*int32)(unsafe.Add(a, uint32(am)+148))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if int32(1)<<(uint(aT)%32)&12 == 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if aU != 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	if aV != 0 {
		goto a
	}
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)+152))))
	if aW != 0 {
		goto e
	}
	an = int32(1) << (uint(int32(uint32(g)>>4)) % 32)
	ao = g&-16384 | int32(uint32(g)>>7)&124
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if an&aX != 0 {
		goto e
	}
	aY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ao))), base.Ui32(an)))
e:
	aZ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
u:
	a4 = m.G1
	ar = 40
	*(*int32)(unsafe.Add(a, uint32(a4+ar))) = H
	as = 8530192
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+ar)))
	m.StepsLeft = b - 1
	at = Fn927(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a7 < 0 {
		goto v
	}
	m.StepsLeft = b - 1
	a8 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	au = a8
w:
	a9 = *(*int32)(unsafe.Add(a, _consts[43]))
	ba = *(*int32)(unsafe.Add(a, _consts[44]))
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if bb == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bc = Fn1018(m, as)
	a = m.M
	b = m.StepsLeft
	J = 25925896
	m.StepsLeft = b - 1
	bd = Fn985(m, as, bc, 1, J)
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
	be = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	av = 25925896
	m.StepsLeft = b - 1
	bf = Fn985(m, at, be, 1, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[44])) = ba
	*(*int32)(unsafe.Add(a, _consts[43])) = a9
	if base.B2i32(au == 0) == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
A:
	I = int32(1) << (uint(int32(uint32(c)>>12)) % 32)
	ap = K & 7
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+ap<<2)+116))))
	if I&a0 != 0 {
		goto a
	}
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+152))))
	if a1 != 0 {
		goto a
	}
	aq = f + 20 + ap<<2
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	if a2&I != 0 {
		goto a
	}
	a3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aq))), base.Ui32(I)))
	goto a
g:
	f = c & -1048576
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32((az-3)&255) < 2 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+148))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if int32(1)<<(uint(aB)%32)&12 == 0 {
		goto a
	}
	K = int32(uint32(c) >> 17)
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+K&4)+192))))
	if int32(uint32(aC)>>(uint(int32(uint32(c)>>14))%32))&1 == 0 {
		goto A
	}
	o = int32(1) << (uint(int32(uint32(c)>>4)) % 32)
	L = c & -16384
	N = int32(uint32(c)>>9) & 31
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L|N<<2)+384))))
	if o&aD != 0 {
		goto a
	}
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+152))))
	if aE != 0 {
		goto a
	}
	O = L + N<<2
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	if aF&o != 0 {
		goto a
	}
	aG = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(o)))
	goto a
B:
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(aM+40))) = Q
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aI != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	m.StepsLeft = b - 1
	Q = Fn1044(m, q)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto B
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(aJ)
	goto i
j:
	T = int32(1) << (uint(S) % 32)
	goto k
l:
	j = U
	goto m
n:
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if aK == c {
		i = u
		goto b
	}
	goto o
q:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if aL == c {
		i = x
		goto b
	}
	goto r
s:
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	af = k & 128
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = k & 15
	if ag == z {
		B = z
		C = z
		goto c
	}
	ah = m.G1
	l = ah + 52
	aP = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aP != ai&1073741823 {
		G = 63
		goto d
	}
	if k&3 != 1 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aj == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj - 1
	H = 0
D:
	if H != 0 {
		goto u
	}
	goto t
d:
	H = G
	goto D
c:
	D = d + 4
E:
	aw++
	if aw&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(E), base.Ui32(B)))
	if E != aQ {
		goto E
	}
	F = 0
	if base.B2i32(ag == F)|base.B2i32(af == F) == F {
		goto F
	}
G:
	n = 0
	if base.B2i32(aO == n)&base.B2i32(n <= E) != 0 {
		G = n
		goto d
	}
	aR = base.AtomicNotify(m, D, int32(0), int32(1))
	G = n
	goto d
f:
	if af != 0 {
		goto H
	}
I:
	ak = ai << 1 & (k << 29) >> 31 & 2147483647
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(al))) = A
	if A == ah+124 {
		B = ak
		C = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A-4))) = al
	B = ak
	C = l
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = d + 16
	goto I
F:
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = 0
	goto G
v:
	au = 0
	goto w
y:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn3731(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, y, s, t, ac, e, ad, d, z, ae, af, ag, ah, ai, A int32
	var f, aj, u, ak, h, al, am, B, an, i, ao, C, ap, D, aq, j int32
	var ar, E, as, at, au, av, aw, k, ax, F, ay, g, az, v, aA, l int32
	var aB, aC, aD, G, H, aE, n, aF, I, aG, o, aH int32
	var aI, aJ, aK, aL, w, J, p, K, L, N, O, aM, aN, P, aO, aP int64
	var Q, q, R, S, T, U, V, W, aQ, aR, aS, X, Y, Z, aT, aU int64
	var aV, x, aa, r int64
	_, _ = ae, ai
	ab = m.G0
	c = ab - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2260))
	if y != 0 {
		goto f
	}
	H = 0
	aE = m.G0
	n = aE - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	m.StepsLeft = b - 1
	aF = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aF
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aG = m.G0
	o = aG - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 127
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	m.StepsLeft = b - 1
	aH = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aH
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = y - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2260)) = s
	if s == 0 {
		goto d
	}
	t = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+2256))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(ac+t-1))))
	if uint32((e-127)&255) < 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2260)) = t - 1
	if e != 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0)+1088))
	an = m.G0
	i = an - 16
	m.G0 = i
	ao = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	C = Fn918(m, ao, 1, i+8)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	L = *(*int64)(unsafe.Add(a, uint32(i)+8))
	N = 1000000000
	O = base.I64_div_u_s(L, N)
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	aM = L - O*N
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(aM)
j:
	m.G0 = i + 16
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	P = 9223372036854775807
	aO = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	Q = aO + aP*1000000000
	q = Q - K
	if uint64(P) <= uint64(q) {
		goto k
	}
	R = q
l:
	if 0 < q {
		goto m
	}
	S = q
n:
	if uint64(K) < uint64(Q) {
		goto o
	}
	T = S
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+1096)) = aN + T
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if D == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+D-1))))
	aw = m.G0
	k = aw - 16
	m.G0 = k
	ax = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	F = Fn918(m, ax, 1, k+8)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	X = *(*int64)(unsafe.Add(a, uint32(k)+8))
	Y = 1000000000
	Z = base.I64_div_u_s(X, Y)
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	aT = X - Z*Y
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(aT)
s:
	m.G0 = k + 16
	aU = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	aV = *(*int64)(unsafe.Add(a, uint32(c)))
	x = aU + aV*1000000000
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if av == 127 {
		goto t
	}
	if g == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(az+g-1))))
	if 127 <= uint32(v) {
		I = v
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l0 - -64 + v<<3)))
	if uint64(aa) <= uint64(x) {
		goto v
	}
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2308)) = uint8(aA)
	l = g
	r = aa
a:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+l))) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = r
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = aD + 1
w:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2260))
	if G != 0 {
		t = G
		goto g
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	ad = m.G0
	d = ad - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if z == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+z-1))))
	m.StepsLeft = b - 1
	ai = Fn914(m, 25349928, d)
	a = m.M
	b = m.StepsLeft
	aK = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	aL = *(*int64)(unsafe.Add(a, uint32(d)))
	w = aK + aL*1000000000
	A = 127
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if ah == A {
		goto y
	}
	if f == 0 {
		B = A
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(aj+f-1))))
	if 127 <= uint32(u) {
		B = u
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0 - -64 + u<<3)))
	if uint64(J) <= uint64(w) {
		goto z
	}
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2308)) = uint8(ak)
	h = f
	p = J
b:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	*(*uint8)(unsafe.Add(a, uint32(al+h))) = uint8(e)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = am + 1
	if !(127 <= uint32(e)) {
		*(*int64)(unsafe.Add(a, uint32(l0+e<<3)+64)) = p
		m.G0 = d + 16
		goto w
	}
	m.StepsLeft = b - 1
	Fn10874(m, e, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn10874(m, B, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	ae = Fn914(m, 25349928, d)
	a = m.M
	b = m.StepsLeft
	aI = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	aJ = *(*int64)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	h = af
	p = aI + aJ*1000000000
	goto b
y:
	h = f
	p = w
	goto b
z:
	h = f
	p = w
	goto b
i:
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap+40))) = C
	goto j
k:
	R = P
	goto l
m:
	S = int64(-9223372036854775807 - 1)
	goto n
o:
	T = R
	goto p
q:
	aq = m.G0
	j = aq - 16
	m.G0 = j
	ar = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	E = Fn918(m, ar, 1, j+8)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	U = *(*int64)(unsafe.Add(a, uint32(j)+8))
	V = 1000000000
	W = base.I64_div_u_s(U, V)
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	aQ = U - W*V
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(aQ)
B:
	m.G0 = j + 16
	aR = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	aS = *(*int64)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	l = at
	r = aR + aS*1000000000
	goto a
A:
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(as+40))) = E
	goto B
r:
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay+40))) = F
	goto s
t:
	l = g
	r = x
	goto a
u:
	I = 127
	goto c
v:
	l = g
	r = x
	goto a
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, d, a1, a2, U, a3, a4, c, D, a5, a6, V, a7, a8, a9, W int32
	var g, ba, bb, j, bc, X, bd, Y, Z, aa, be, ab, ac, ad, ae, af int32
	var bf, bg, bh, bi, bj, k, ag, bk, bl, ah, bm, l, ai, bn, aj, bo int32
	var ak, al, bp, n, bq, E, br, bs, h, bt, f, am, bu, bv, bw, bx int32
	var by, an, o, bz, F, bA, s, bB, bC, ao, bD, ap, G, aq, bE, ar int32
	var bF, bG, bH, bI, bJ, t, as, bK, bL, at, i, bM, p, bN, au, bO int32
	var av, aw, ax, bP, ay, az, aA, aB, bQ, aC, bR, bS, bT, e, aD, H int32
	var I, bU, J, bV, aE, bW, bX, bY, bZ, b0, q, b1, K, b2, u, b3 int32
	var b4, b5, aF, aG, aH, r, aI, b6, v, b7 int32
	var b8, b9, aJ, L, w, ca, N, aK, x, aL, aM, O, cb, cc, cd, ce int64
	var cf, cg, P, aN, y, ch, ci, cj, ck, aO, cl, cm, aP, Q, z, cn int64
	var R, aQ, A, aR, aS, S, co, cp, aT, cq, aU, cr, cs, aV, B, aW int64
	var aX, aY, ct, cu, cv, cw, T, aZ, C int64
	_, _, _, _, _, _, _ = bc, bu, by, bN, bV, bW, b0
	a0 = m.G0
	d = a0 - 96
	m.G0 = d
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if a1 != 0 {
		goto l
	}
	aI = 0
	b6 = m.G0
	v = b6 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	m.StepsLeft = b - 1
	b7 = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = b7
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(U)+48))
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+64))
	if a3|a4 == 0 {
		r = 1
		goto a
	}
	c = l0 + 144
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if D == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+D-1))))
	if a6 != 0 {
		goto c
	}
	V = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	W = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(a9+V-W))))
	*(*uint8)(unsafe.Add(a, uint32(a7+a8))) = uint8(g)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = ba + W
	bb = m.G0
	j = bb - 16
	m.G0 = j
	m.StepsLeft = b - 1
	bc = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	if uint32(g) < 127 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 96
	m.StepsLeft = b
	return r
c:
	bj = m.G0
	k = bj - 16
	m.G0 = k
	switch int32(-36) {
	case 0:
		goto o
	case 1:
		h = 128
		goto d
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ag != 0 {
		goto p
	}
	ah = 127
q:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	l = bm
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(l) {
		goto s
	}
	ai = l << 4
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[48]))))
	if bn == ah {
		h = l
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[49]))))
	if aj != 127 {
		l = aj
		goto r
	}
	m.StepsLeft = b - 1
	bo = Fn3719(m, 30)
	a = m.M
	b = m.StepsLeft
	ak = 66
	al = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if al == 0 {
		E = ak
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(bp+al-1))))
	if base.B2i32(n == 0)|base.B2i32(n == 127) != 0 {
		E = ak
		goto h
	}
	if 127 <= uint32(n) {
		goto t
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n<<4)+uint32(_consts[50]))))
	E = bq
h:
	m.StepsLeft = b - 1
	br = Fn3719(m, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	m.StepsLeft = b - 1
	bs = Fn10873(m, 8451942, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = bs
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	bh = 128
	*(*uint8)(unsafe.Add(a, uint32(bf+bg))) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = bi + 1
	goto c
v:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if af != 0 {
		V = af
		goto m
	}
	goto u
w:
	ae = 0
	m.StepsLeft = b - 1
	Fn10874(m, ae, ae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ad = 0
	m.StepsLeft = b - 1
	Fn10874(m, ad, ad)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	b9 = *(*int64)(unsafe.Add(a, uint32(j)))
	aJ = b8 + b9*1000000000
	X = c - -64 + g<<3
	L = *(*int64)(unsafe.Add(a, uint32(X)))
	if uint64(aJ) < uint64(L) {
		goto y
	}
	w = aJ
z:
	if g != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = w
	Z = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Z == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Z - 1
	ca = *(*int64)(unsafe.Add(a, uint32(c)+64))
	N = ca
B:
	aK = 9223372036854775807
	x = w - N
	if uint64(aK) <= uint64(x) {
		goto C
	}
	aL = x
D:
	if 0 < x {
		goto E
	}
	aM = x
F:
	if uint64(N) < uint64(w) {
		goto G
	}
	O = aM
H:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aa != 0 {
		goto I
	}
J:
	*(*int64)(unsafe.Add(a, uint32(X))) = 0
	ac = c + g<<3
	cc = *(*int64)(unsafe.Add(a, uint32(ac)+1104))
	*(*int64)(unsafe.Add(a, uint32(ac)+1104)) = cc + O
	m.G0 = j + 16
	goto v
y:
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bd)
	w = L
	goto z
A:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Y - 1
	N = L
	goto B
C:
	aL = aK
	goto D
E:
	aM = int64(-9223372036854775807 - 1)
	goto F
G:
	O = aL
	goto H
I:
	be = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ab = be + aa*2176 + g<<3 - 2072
	cb = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = cb + O
	goto J
K:
	bt = m.G0
	f = bt - 16
	m.G0 = f
	am = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if am == 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+am-1))))
	m.StepsLeft = b - 1
	by = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	cf = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	cg = *(*int64)(unsafe.Add(a, uint32(f)))
	P = cf + cg*1000000000
	an = 127
	o = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bx == an {
		goto M
	}
	if o == 0 {
		ao = an
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(bz+o-1))))
	if 127 <= uint32(F) {
		ao = F
		goto i
	}
	aN = *(*int64)(unsafe.Add(a, uint32(c - -64 + F<<3)))
	if uint64(aN) <= uint64(P) {
		goto N
	}
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bA)
	s = o
	y = aN
e:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bB+s))) = uint8(h)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bC + 1
	if 127 <= uint32(h) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c+h<<3)+64)) = y
	m.G0 = f + 16
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bD
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ch
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ap)
	G = l2 + 16
	switch ap {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto f
	default:
		goto b
	}
s:
	m.StepsLeft = b - 1
	Fn10874(m, l, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = k + 16
	goto K
o:
	h = 127
	goto d
p:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+ag-1))))
	ah = bl
	goto q
t:
	m.StepsLeft = b - 1
	Fn10874(m, n, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn10874(m, h, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn10874(m, ao, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	bu = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	cd = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	ce = *(*int64)(unsafe.Add(a, uint32(f)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	s = bv
	y = cd + ce*1000000000
	goto e
M:
	s = o
	y = P
	goto e
N:
	s = o
	y = P
	goto e
f:
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(bE)
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ar
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aO
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3239)))
	m.StepsLeft = b - 1
	bH = Fn3501(m, l0, d, bG)
	a = m.M
	b = m.StepsLeft
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if 3 <= uint32(bI) {
		goto b
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if 3 <= uint32(bJ) {
		goto b
	}
	t = base.B2i32(bH != 0)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if as != 0 {
		goto R
	}
	at = 127
S:
	i = at & 255
	bM = m.G0
	p = bM - 16
	m.G0 = p
	m.StepsLeft = b - 1
	bN = Fn914(m, 25349928, p)
	a = m.M
	b = m.StepsLeft
	if uint32(i) < 127 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aq = d + 16
	cj = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = ck
	goto f
Q:
	ci = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ci
	goto f
R:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+as-1))))
	at = bL
	goto S
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if bQ != 0 {
		r = t
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if aC == 0 {
		r = t
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+aC-1))))
	if bS != 128 {
		r = t
		goto a
	}
	bT = m.G0
	e = bT - 16
	m.G0 = e
	aD = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aD != 0 {
		goto V
	}
	aG = 0
	m.StepsLeft = b - 1
	Fn10874(m, aG, aG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aB = 0
	m.StepsLeft = b - 1
	Fn10874(m, aB, aB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aA = 0
	m.StepsLeft = b - 1
	Fn10874(m, aA, aA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cl = int64(*(*int32)(unsafe.Add(a, uint32(p)+8)))
	cm = *(*int64)(unsafe.Add(a, uint32(p)))
	aP = cl + cm*1000000000
	au = c - -64 + i<<3
	Q = *(*int64)(unsafe.Add(a, uint32(au)))
	if uint64(aP) < uint64(Q) {
		goto Y
	}
	z = aP
Z:
	if i != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = z
	aw = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aw == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aw - 1
	cn = *(*int64)(unsafe.Add(a, uint32(c)+64))
	R = cn
ab:
	aQ = 9223372036854775807
	A = z - R
	if uint64(aQ) <= uint64(A) {
		goto ac
	}
	aR = A
ad:
	if 0 < A {
		goto ae
	}
	aS = A
af:
	if uint64(R) < uint64(z) {
		goto ag
	}
	S = aS
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ax != 0 {
		goto ai
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(au))) = 0
	az = c + i<<3
	cp = *(*int64)(unsafe.Add(a, uint32(az)+1104))
	*(*int64)(unsafe.Add(a, uint32(az)+1104)) = cp + S
	m.G0 = p + 16
	goto U
Y:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bO)
	z = Q
	goto Z
aa:
	av = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if av == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = av - 1
	R = Q
	goto ab
ac:
	aR = aQ
	goto ad
ae:
	aS = int64(-9223372036854775807 - 1)
	goto af
ag:
	S = aR
	goto ah
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ay = bP + ax*2176 + i<<3 - 2072
	co = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = co + S
	goto aj
ak:
	r = t
	goto a
j:
	m.StepsLeft = b - 1
	Fn10874(m, aH, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	H = aD - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = H
	if H == 0 {
		goto k
	}
	I = H
al:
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
		goto am
	}
	aT = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	bV = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	cq = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	aU = 9223372036854775807
	cr = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	cs = *(*int64)(unsafe.Add(a, uint32(e)))
	aV = cr + cs*1000000000
	B = aV - aT
	if uint64(aU) <= uint64(B) {
		goto an
	}
	aW = B
ao:
	if 0 < B {
		goto ap
	}
	aX = B
aq:
	if uint64(aT) < uint64(aV) {
		goto ar
	}
	aY = aX
as:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = cq + aY
	aE = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aE == 0 {
		goto at
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+aE-1))))
	m.StepsLeft = b - 1
	b0 = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	cv = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	cw = *(*int64)(unsafe.Add(a, uint32(e)))
	T = cv + cw*1000000000
	q = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bZ == 127 {
		goto au
	}
	if q == 0 {
		goto av
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b1+q-1))))
	if 127 <= uint32(K) {
		aH = K
		goto j
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(c - -64 + K<<3)))
	if uint64(aZ) <= uint64(T) {
		goto aw
	}
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(b2)
	u = q
	C = aZ
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b3+u))) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = C
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = b5 + 1
ax:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aF != 0 {
		I = aF
		goto al
	}
k:
	m.G0 = e + 16
	goto ak
am:
	m.StepsLeft = b - 1
	Fn3730(m, c, J)
	a = m.M
	b = m.StepsLeft
	goto ax
an:
	aW = aU
	goto ao
ap:
	aX = int64(-9223372036854775807 - 1)
	goto aq
ar:
	aY = aW
	goto as
at:
	m.StepsLeft = b - 1
	bW = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	ct = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	cu = *(*int64)(unsafe.Add(a, uint32(e)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	u = bX
	C = ct + cu*1000000000
	goto g
au:
	u = q
	C = T
	goto g
av:
	aH = 127
	goto j
aw:
	u = q
	C = T
	goto g
}
func Fn3792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var bs uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, an, p, ao, o, bu, n, bv, d, s, bw, bx, by, t, ap, aq int32
	var ar, bz, bA, bB, bC, B, as, C, D, bD, bE, at, bF, q, au, av int32
	var aw, E, ax, ay, u, F, G, az, bG, aA, aB, H, aC, aD, aE, I int32
	var J, aF, bH, K, aG, aH, r, c, bI, bJ, f, L, v, aI, bK, aJ int32
	var aK, w, bL, aL, aM, aN, aO, N, O, P, Q, R, bM, S, x, bN int32
	var T, U, bO, bP, bQ, g, aP, bR, y, aQ, aR, V, bS, bT, bU, bV int32
	var bW, aS, aT, W, aU, X, aV, aW, z, bX, aX, bY, aY, aZ, a0, bZ int32
	var b0, b1, Y, b2, a1, a2, b3, a3, Z, aa, b4, a4, ab, ac, a5, b5 int32
	var b6, b7, b8, a6, b9, ad, h, ae, a7, e, ca, a8, l, af, a9, ag int32
	var ba, ah, bb, ai, bc, aj, bd, ak, be, al, bf, bg, cb, i, j, k int32
	var bh, bi, A, cc, bj, cd, bk, bl, ce, cf, cg, bm, ch, ci, cj, ck int32
	var cl, bn, bo, cm, cn, bp, co, cp, bq, cq, cr, cs, ct, am, cu, cv int32
	var br, cw int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bC, bN, bT, bV, bZ, b0, b1, b6, cg, ch, ci, cj, ck, cu, cw
	bt = m.G0
	an = 16
	p = bt - an
	m.G0 = p
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+80)))
	*(*uint16)(unsafe.Add(a, uint32(p)+14)) = uint16(ao)
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(ao)
	o = p + 12
	bu = m.G0
	n = bu - an
	m.G0 = n
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bv)
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if d&1048575 != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(as)
	C = B + 7160
	D = n + 8
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+48))))
	if bD != 0 {
		goto l
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[41]))))
	av = 32 - au
	if q != 0 {
		goto n
	}
	aw = 0
o:
	E = q + aw<<2
	ax = -2
	ay = d * -480352335
	if uint32(ay) <= 1 {
		goto p
	}
	u = ay & ax
q:
	F = int32(uint32(u) >> (uint(au) % 32))
	G = E + F<<3
	az = *(*int32)(unsafe.Add(a, uint32(q+F<<2)))
	if az == 0 {
		r = G
		goto d
	}
	if u == az&-2 {
		goto r
	}
s:
	aA = -1
	aB = int32(int64(aA<<(uint(av)%32)) ^ int64(aA))
	H = aB & (F + 1)
	aC = E + H<<3
	aD = *(*int32)(unsafe.Add(a, uint32(q+H<<2)))
	if aD == 0 {
		r = aC
		goto d
	}
	aE = H
	I = 2
	J = aC
	aF = aD
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == aF&-2 {
		goto u
	}
v:
	K = (aE + I) & aB
	aG = E + K<<3
	aH = *(*int32)(unsafe.Add(a, uint32(q+K<<2)))
	if aH != 0 {
		aE = K
		I = I + 1
		J = aG
		aF = aH
		goto t
	}
	r = aG
d:
	c = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if bJ != 0 {
		goto w
	}
x:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bO != 1 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bP == 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+148))
	g = bQ + 996
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bR = 0
	y = int32(1) << (uint(int32(uint32(c)>>4)) % 32)
	aQ = c & -16384
	aR = int32(uint32(c)>>9) & 31
	V = aQ | aR<<2
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if y&bS == bR {
		goto y
	}
a:
	m.G0 = n + 16
	m.G0 = p + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cl = m.G1
	bn = 40
	*(*int32)(unsafe.Add(a, uint32(cl+bn))) = U
	bo = 8530192
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm+bn)))
	m.StepsLeft = b - 1
	bp = Fn927(m, cn)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, _consts[42]))
	if co < 0 {
		goto A
	}
	m.StepsLeft = b - 1
	cp = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bq = cp
B:
	cq = *(*int32)(unsafe.Add(a, _consts[43]))
	cr = *(*int32)(unsafe.Add(a, _consts[44]))
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if cs == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	ct = Fn1018(m, bo)
	a = m.M
	b = m.StepsLeft
	am = 25925896
	m.StepsLeft = b - 1
	cu = Fn985(m, bo, ct, 1, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, am)
	a = m.M
	b = m.StepsLeft
C:
	m.StepsLeft = b - 1
	cv = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	br = 25925896
	m.StepsLeft = b - 1
	cw = Fn985(m, bp, cv, 1, br)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, br)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[44])) = cr
	*(*int32)(unsafe.Add(a, _consts[43])) = cq
	if base.B2i32(bq == 0) == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto a
F:
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(d)>>15)&28)+116))))
	if int32(uint32(b7)>>(uint(int32(uint32(d)>>12))%32))&1 == 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if b8 == 0 {
		goto e
	}
	a6 = bx + 996
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ad = d & -1048576
	h = ad | 84
	ae = int32(uint32(d) >> 12)
	a7 = ae & 255
	e = int32(uint32(a7) >> 5)
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+e<<2)))))
	a8 = ca & (int32(-1) << (uint(ae) % 32))
	if a8 != 0 {
		goto G
	}
	l = 256
	af = e + 1
	if af == 8 {
		k = l
		goto b
	}
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+af<<2)))))
	if a9 != 0 {
		i = af
		j = a9
		goto c
	}
	ag = e + 2
	if ag == 8 {
		k = l
		goto b
	}
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+ag<<2)))))
	if ba != 0 {
		i = ag
		j = ba
		goto c
	}
	ah = e + 3
	if ah == 8 {
		k = l
		goto b
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+ah<<2)))))
	if bb != 0 {
		i = ah
		j = bb
		goto c
	}
	ai = e + 4
	if ai == 8 {
		k = l
		goto b
	}
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+ai<<2)))))
	if bc != 0 {
		i = ai
		j = bc
		goto c
	}
	aj = e + 5
	if aj == 8 {
		k = l
		goto b
	}
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+aj<<2)))))
	if bd != 0 {
		i = aj
		j = bd
		goto c
	}
	ak = e + 6
	if ak == 8 {
		k = l
		goto b
	}
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+ak<<2)))))
	if be != 0 {
		i = ak
		j = be
		goto c
	}
	al = e + 7
	if al == 8 {
		k = l
		goto b
	}
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+al<<2)))))
	if bf != 0 {
		i = al
		j = bf
		goto c
	}
	if e == 0 {
		k = l
		goto b
	}
	bg = e | 8
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+bg<<2)))))
	i = bg
	j = cb
c:
	k = base.I32_ctz(j) | i<<5
b:
	bh = ae & 31
	bi = (k-a7)<<12 + 4096
	if b9 != 0 {
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ch = 48
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)+48))))
	cj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bm)+48)), base.Ui32(bi)))
	ck = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(d)>>15)&28)+116)), base.Ui32(base.I32_rotl(int32(-2), bh))))
I:
	goto a
J:
	a5 = ap + aq<<2
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
	if b5&t != 0 {
		goto a
	}
	b6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a5))), base.Ui32(t)))
	goto a
k:
	s = d & -1048576
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if uint32((bw-3)&255) < 2 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s)+148))
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(d)>>17)&4)+192))))
	if int32(uint32(by)>>(uint(int32(uint32(d)>>14))%32))&1 == 0 {
		goto F
	}
	t = int32(1) << (uint(int32(uint32(d)>>4)) % 32)
	ap = d & -16384
	aq = int32(uint32(d)>>9) & 31
	ar = ap | aq<<2
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+384))))
	if t&bz == 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bA == 0 {
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bB != 0 {
		goto J
	}
	bC = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(ar|384))), base.Ui32(int32(int64(t)^int64(int32(-1))))))
	goto a
K:
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(bI+40))) = at
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if bE != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	m.StepsLeft = b - 1
	at = Fn1044(m, C)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto K
	}
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(bF)
	goto m
n:
	aw = int32(1) << (uint(av) % 32)
	goto o
p:
	u = ax
	goto q
r:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if bG == d {
		r = G
		goto d
	}
	goto s
u:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if bH == d {
		r = J
		goto d
	}
	goto v
w:
	f = *(*int32)(unsafe.Add(a, uint32(n)+8))
	L = 0
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = v & 128
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = v & 15
	if aJ == L {
		O = L
		P = L
		goto f
	}
	aK = m.G1
	w = aK + 52
	bL = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bL != aL&1073741823 {
		T = 63
		goto g
	}
	if v&3 != 1 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aM == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aM - 1
	U = 0
M:
	if U != 0 {
		goto z
	}
	goto x
g:
	U = T
	goto M
f:
	Q = f + 4
N:
	bs++
	if bs&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	bM = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Q))), base.Ui32(R), base.Ui32(O)))
	if R != bM {
		goto N
	}
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(aI == S) == S {
		goto O
	}
P:
	x = 0
	if base.B2i32(bK == x)&base.B2i32(x <= R) != 0 {
		T = x
		goto g
	}
	bN = base.AtomicNotify(m, Q, int32(0), int32(1))
	T = x
	goto g
h:
	if aI != 0 {
		goto Q
	}
R:
	aN = aL << 1 & (v << 29) >> 31 & 2147483647
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aO))) = N
	if N == aK+124 {
		O = aN
		P = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(N-4))) = aO
	O = aN
	P = w
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = f + 16
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(P)+80)) = 0
	goto P
y:
	if aP == 0 {
		goto S
	}
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if bU&y != 0 {
		goto i
	}
	bV = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(V))), base.Ui32(y)))
i:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+276))
	if bW == c {
		goto T
	}
U:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = -2
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(W&aU))) = X | W&aV
	*(*int32)(unsafe.Add(a, uint32(X&aU)+4)) = W | X&aV
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP != 0 {
		goto V
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bZ = 48
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a0)+48))))
	b1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(a0)+48)), base.Ui32(aW)))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(Y)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+293)))
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(base.B2i32(b2 != Y))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if a1 == Y {
		goto W
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a3 = -2
	Z = b3 & a3
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa&a3)+4)) = aa&1 | c
	goto a
S:
	bT = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(aQ+aR<<2)+384)), base.Ui32(int32(int64(y)^int64(int32(-1))))))
	goto i
T:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS&1 != 0 {
		goto X
	}
	aT = aS & -2
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+276)) = aT
	goto U
X:
	aT = 0
	goto Y
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a4 = -2
	ab = b4 & a4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac&a4)+4)) = ac&1 | c
	goto a
V:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[51])))
	aX = bX + aW
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[51]))) = aX
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	if uint32(bY<<3) < uint32(aX) {
		goto aa
	}
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if aY != 0 {
		goto Z
	}
	aZ = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	*(*int32)(unsafe.Add(a, uint32(g)+268)) = c
	goto a
aa:
	m.StepsLeft = b - 1
	Fn3683(m, z+4992)
	a = m.M
	b = m.StepsLeft
	goto ab
W:
	a2 = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+272)) = c
	goto a
G:
	i = e
	j = a8
	goto c
H:
	A = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	bj = cc + bi
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51]))) = bj
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	if uint32(cd<<3) < uint32(bj) {
		goto ac
	}
ad:
	bk = int32(1) << (uint(bh) % 32)
	bl = int32(uint32(d)>>15)&28 + (ad | 20)
	ce = 0
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)))))
	if bk&cf == ce {
		goto ae
	}
af:
	goto I
ac:
	m.StepsLeft = b - 1
	Fn3683(m, A+4992)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	cg = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bl))), base.Ui32(bk)))
	goto af
A:
	bq = 0
	goto B
D:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var W uint32
	c := m.StepsLeft
	a := m.M
	var d, x, y, k, z, l, A, B, X, C, D, n, b, e, f, o int32
	var p, E, g, F, Y, Z, G, H, I, aa, ab, q, J, K, r, s int32
	var t, u, L, N, O, P, ac, v, Q, h, w, i, R, S, j, ad int32
	var ae, af, T, U, V int32
	d = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[53]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[54]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[53]))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == l&65535 {
		goto a
	}
	C = z
	D = l
b:
	n = C
	b = l0
	e = D
	f = x
	o = d
	p = d
c:
	W++
	if W&2047 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = n & 65535
	g = l0 + E
	F = g&-1048576 | 64
	Y = 0
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(g)>>6)&16380-256)))))
	G = int32(uint32(g) >> 3)
	if int32(uint32(Z)>>(uint(G)%32))&1 == Y {
		goto d
	}
e:
	q = E & 4095
	if q != f&65535 {
		goto f
	}
	K = b
g:
	r = K
	s = l2 + q
	t = o + 1
	u = p
h:
	L = n + k
	N = 65535
	O = L & N
	if base.B2i32(4095 < uint32(O))|base.B2i32(O != e&N) == 0 {
		goto i
	}
	v = L
	Q = e
j:
	if v&65535 != 4096 {
		n = v
		b = r
		e = Q
		f = s
		o = t
		p = u
		goto c
	}
	h = r
	w = s
	i = t
	R = u
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S&1 != 0 {
		goto l
	}
	T = S
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T & -2
	if w&65535 != 4096 {
		goto n
	}
	V = h
o:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	m.StepsLeft = c
	return i
a:
	A = int32(uint32(l) >> 16)
	B = k + A
	if B&65535 != 4096 {
		X = *(*int32)(unsafe.Add(a, uint32(l0+A)))
		C = B
		D = X
		goto b
	}
	h = l0
	w = x
	i = d
	R = d
	goto k
p:
	if l2 != 0 {
		goto q
	}
r:
	r = b
	s = f
	t = o
	u = p + 1
	goto h
d:
	H = 1
	I = G&131071 + H
	aa = 0
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(I)>>3)&32764-256)))))
	if int32(uint32(ab)>>(uint(I)%32))&H == aa {
		goto p
	}
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	J = q - l2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(J)
	K = J&65535 + l0
	goto g
q:
	base.MemoryFill(m, g, int32(75), l2)
	goto r
i:
	P = int32(uint32(e) >> 16)
	ac = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	v = k + P
	Q = ac
	goto j
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+1640))
	*(*int32)(unsafe.Add(a, uint32(j)+1640)) = ad + (i + R)
	ae = *(*int32)(unsafe.Add(a, uint32(j)+1644))
	*(*int32)(unsafe.Add(a, uint32(j)+1644)) = ae + i
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = af
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(w)
	U = 4096 - l2
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(U)
	V = l0 + U
	goto o
}
func Fn3939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, aP, aQ, aR, c, Q, z, n, A, aS, R, f, S, g, aT, B int32
	var o, C, p, j, T, U, V, W, X, q, Y, aU, D, Z, aa, ab int32
	var aV, aW, ac, ad, E, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, ae, r, af, ag, k, ah, ai, aj, ak, d, al, am, an, F, s int32
	var a9, t, ba, bb, u, G, H, I, bc, bd, J, h, be, bf, bg, ao int32
	var bh, ap, bi, bj, aq, ar, as, at, au, av, bk, bl, bm, aw, v, ax int32
	var ay, l, az, aA, aB, aC, e, aD, aE, aF, K, w, bn, x, bo, bp int32
	var y, L, N, O, bq, br, P, i, bs, bt, bu, aG, bv, aH, bw, bx int32
	var aI, aJ, aK, aL, aM, aN, by, bz, bA int32
	var bB int64
	aO = l1
	aP = l2
	aQ = l3
	aR = m.G0
	c = aR - 16
	m.G0 = c
	Q = l0 + 72
	if l6 != 0 {
		goto i
	}
	z = Q
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = n + 24
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aS-R) < uint32(A) {
		goto k
	}
	ac = R
	ad = n
l:
	if l7 != 0 {
		goto m
	}
	E = Q
n:
	aX = 55
	*(*uint8)(unsafe.Add(a, uint32(ac+ad))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(aY+aZ+2))) = uint16(aO)
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(a0+a1+4))) = uint16(aP)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(a2+a3+6))) = uint16(aQ)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(a4+a5+8))) = l4
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(a6+a7+12))) = l5
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = a8 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	if r&1 != 0 {
		goto o
	}
	at = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ae << (uint(at) % 32)
	if uint32(r) < 4294967294 {
		goto p
	}
	au = 0
q:
	av = au
r:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bk+bl+16))) = av
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aw = bm + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	v = *(*int32)(unsafe.Add(a, uint32(E)))
	if v&1 != 0 {
		goto s
	}
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aw << (uint(aL) % 32)
	if uint32(v) < 4294967294 {
		goto t
	}
	aM = 0
u:
	aN = aM
v:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(by+bz+20))) = aN
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bA + 24
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	z = l6
	goto j
k:
	f = l0 + 32
	S = 1024
	if uint32(A) < uint32(S) {
		g = S
		goto b
	}
	if uint32(A) <= 1048576 {
		g = int32(1) << (uint(0-base.I32_clz(n+23)) % 32)
		goto b
	}
	g = (n + 1048599) & -1048576
b:
	aT = m.G0
	B = aT - 32
	m.G0 = B
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = o - C
	if uint32(p) < uint32(g) {
		goto w
	}
	if uint32(p) <= uint32(g) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g + C
a:
	m.G0 = B + 32
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = aW
	ad = aV
	goto l
x:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j = g - p
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(j) <= uint32(T-o) {
		goto y
	}
	if g < 0 {
		goto x
	}
	U = T - C
	V = U << 1
	if uint32(g) < uint32(V) {
		goto z
	}
	W = g
A:
	if 1073741823 <= uint32(U) {
		goto B
	}
	X = W
C:
	m.StepsLeft = b - 1
	q = Fn3894(m, B+12, X, p, l0+48)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if j != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y + j
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = aU + (D - Z)
	ab = Z - D
	if ab != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	bB = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bB
	goto a
y:
	if j != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o + j
	goto a
H:
	base.MemoryFill(m, o, int32(0), j)
	goto I
z:
	W = V
	goto A
B:
	X = 2147483647
	goto C
D:
	base.MemoryFill(m, Y, int32(0), j)
	goto E
F:
	base.MemoryCopy(m, aa, D, ab)
	goto G
m:
	E = l7
	goto n
o:
	af = int32(uint32(r) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	ag = c + 8
	k = l0 + 56
	ah = c + 4
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ai == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ah)))
	d = ai
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ak < al {
		goto K
	}
	if ak <= al {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an != 0 {
		d = an
		goto c
	}
	F = d
	s = d + 4
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if uint32(ba) <= 23 {
		goto M
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+4))
	H = (0-G)&7 + G
	I = H + 24
	bc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if base.B2i32(uint32(bc) < uint32(I))|base.B2i32(uint32(I) < uint32(G)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = I
	if H != 0 {
		h = H
		goto N
	}
e:
	m.StepsLeft = b - 1
	bd = Fn2611(m, t, 24)
	a = m.M
	b = m.StepsLeft
	J = bd
O:
	if J == 0 {
		goto P
	}
	h = J
N:
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)))
	if ao != 0 {
		goto Q
	}
	ap = h
R:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bi, ap)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bj + aq
	ar = h
	as = aq
S:
	*(*uint8)(unsafe.Add(a, uint32(ag)+4)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(ag))) = ar
	av = af
	goto r
P:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aj = l0 + 60
	F = aj
	s = aj
	goto d
K:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am != 0 {
		d = am
		goto c
	}
	F = d
	s = d
	goto d
L:
	ar = d
	as = 0
	goto S
M:
	m.StepsLeft = b - 1
	bb = Fn2612(m, t, 24)
	a = m.M
	b = m.StepsLeft
	J = bb
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = bh
	goto R
p:
	au = int32(uint32(r) >> (uint(at) % 32))
	goto q
s:
	ax = int32(uint32(v) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = c + 8
	l = l0 + 56
	az = c + 4
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aA == 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(az)))
	e = aA
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aC < aD {
		goto U
	}
	if aC <= aD {
		goto V
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF != 0 {
		e = aF
		goto f
	}
	K = e
	w = e + 4
g:
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(bo) <= 23 {
		goto W
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)+4))
	N = (0-L)&7 + L
	O = N + 24
	bq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(bq) < uint32(O))|base.B2i32(uint32(O) < uint32(L)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O
	if N != 0 {
		i = N
		goto X
	}
h:
	m.StepsLeft = b - 1
	br = Fn2611(m, x, 24)
	a = m.M
	b = m.StepsLeft
	P = br
Y:
	if P == 0 {
		goto Z
	}
	i = P
X:
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if aG != 0 {
		goto aa
	}
	aH = i
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bw, aH)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bx + aI
	aJ = i
	aK = aI
ac:
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(ay))) = aJ
	aN = ax
	goto v
Z:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aB = l0 + 60
	K = aB
	w = aB
	goto g
U:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if aE != 0 {
		e = aE
		goto f
	}
	K = e
	w = e
	goto g
V:
	aJ = e
	aK = 0
	goto ac
W:
	m.StepsLeft = b - 1
	bp = Fn2612(m, x, 24)
	a = m.M
	b = m.StepsLeft
	P = bp
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = bv
	goto ab
t:
	aM = int32(uint32(v) >> (uint(aL) % 32))
	goto u
}
func Fn3941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, aP, aQ, aR, aS, c, Q, z, n, A, aT, R, f, S, g, aU int32
	var B, o, C, p, j, T, U, V, W, X, q, Y, aV, D, Z, aa int32
	var ab, aW, aX, ac, ad, E, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ae, r, af, ag, k, ah, ai, aj, ak, d, al, am, an, F int32
	var s, ba, t, bb, bc, u, G, H, I, bd, be, J, h, bf, bg, bh int32
	var ao, bi, ap, bj, bk, aq, ar, as, at, au, av, bl, bm, bn, aw, v int32
	var ax, ay, l, az, aA, aB, aC, e, aD, aE, aF, K, w, bo, x, bp int32
	var bq, y, L, N, O, br, bs, P, i, bt, bu, bv, aG, bw, aH, bx int32
	var by, aI, aJ, aK, aL, aM, aN, bz, bA, bB int32
	var bC int64
	aO = l1
	aP = l2
	aQ = l3
	aR = l4
	aS = m.G0
	c = aS - 16
	m.G0 = c
	Q = l0 + 72
	if l6 != 0 {
		goto i
	}
	z = Q
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = n + 24
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aT-R) < uint32(A) {
		goto k
	}
	ac = R
	ad = n
l:
	if l7 != 0 {
		goto m
	}
	E = Q
n:
	aY = 57
	*(*uint8)(unsafe.Add(a, uint32(ac+ad))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(aZ+a0+2))) = uint16(aO)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(a1+a2+4))) = uint16(aP)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(a3+a4+6))) = uint16(aQ)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(a5+a6+8))) = uint16(aR)
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(a7+a8+12))) = l5
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = a9 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	if r&1 != 0 {
		goto o
	}
	at = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ae << (uint(at) % 32)
	if uint32(r) < 4294967294 {
		goto p
	}
	au = 0
q:
	av = au
r:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bl+bm+16))) = av
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aw = bn + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	v = *(*int32)(unsafe.Add(a, uint32(E)))
	if v&1 != 0 {
		goto s
	}
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aw << (uint(aL) % 32)
	if uint32(v) < 4294967294 {
		goto t
	}
	aM = 0
u:
	aN = aM
v:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bz+bA+20))) = aN
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bB + 24
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	z = l6
	goto j
k:
	f = l0 + 32
	S = 1024
	if uint32(A) < uint32(S) {
		g = S
		goto b
	}
	if uint32(A) <= 1048576 {
		g = int32(1) << (uint(0-base.I32_clz(n+23)) % 32)
		goto b
	}
	g = (n + 1048599) & -1048576
b:
	aU = m.G0
	B = aU - 32
	m.G0 = B
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = o - C
	if uint32(p) < uint32(g) {
		goto w
	}
	if uint32(p) <= uint32(g) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g + C
a:
	m.G0 = B + 32
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = aX
	ad = aW
	goto l
x:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j = g - p
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(j) <= uint32(T-o) {
		goto y
	}
	if g < 0 {
		goto x
	}
	U = T - C
	V = U << 1
	if uint32(g) < uint32(V) {
		goto z
	}
	W = g
A:
	if 1073741823 <= uint32(U) {
		goto B
	}
	X = W
C:
	m.StepsLeft = b - 1
	q = Fn3894(m, B+12, X, p, l0+48)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if j != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y + j
	aV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = aV + (D - Z)
	ab = Z - D
	if ab != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	bC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bC
	goto a
y:
	if j != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o + j
	goto a
H:
	base.MemoryFill(m, o, int32(0), j)
	goto I
z:
	W = V
	goto A
B:
	X = 2147483647
	goto C
D:
	base.MemoryFill(m, Y, int32(0), j)
	goto E
F:
	base.MemoryCopy(m, aa, D, ab)
	goto G
m:
	E = l7
	goto n
o:
	af = int32(uint32(r) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	ag = c + 8
	k = l0 + 56
	ah = c + 4
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ai == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ah)))
	d = ai
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ak < al {
		goto K
	}
	if ak <= al {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an != 0 {
		d = an
		goto c
	}
	F = d
	s = d + 4
d:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if uint32(bb) <= 23 {
		goto M
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+4))
	H = (0-G)&7 + G
	I = H + 24
	bd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if base.B2i32(uint32(bd) < uint32(I))|base.B2i32(uint32(I) < uint32(G)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = I
	if H != 0 {
		h = H
		goto N
	}
e:
	m.StepsLeft = b - 1
	be = Fn2611(m, t, 24)
	a = m.M
	b = m.StepsLeft
	J = be
O:
	if J == 0 {
		goto P
	}
	h = J
N:
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(bh)))
	if ao != 0 {
		goto Q
	}
	ap = h
R:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bj, ap)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bk + aq
	ar = h
	as = aq
S:
	*(*uint8)(unsafe.Add(a, uint32(ag)+4)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(ag))) = ar
	av = af
	goto r
P:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aj = l0 + 60
	F = aj
	s = aj
	goto d
K:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am != 0 {
		d = am
		goto c
	}
	F = d
	s = d
	goto d
L:
	ar = d
	as = 0
	goto S
M:
	m.StepsLeft = b - 1
	bc = Fn2612(m, t, 24)
	a = m.M
	b = m.StepsLeft
	J = bc
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = bi
	goto R
p:
	au = int32(uint32(r) >> (uint(at) % 32))
	goto q
s:
	ax = int32(uint32(v) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = c + 8
	l = l0 + 56
	az = c + 4
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aA == 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(az)))
	e = aA
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aC < aD {
		goto U
	}
	if aC <= aD {
		goto V
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF != 0 {
		e = aF
		goto f
	}
	K = e
	w = e + 4
g:
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(bp) <= 23 {
		goto W
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)+4))
	N = (0-L)&7 + L
	O = N + 24
	br = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(br) < uint32(O))|base.B2i32(uint32(O) < uint32(L)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O
	if N != 0 {
		i = N
		goto X
	}
h:
	m.StepsLeft = b - 1
	bs = Fn2611(m, x, 24)
	a = m.M
	b = m.StepsLeft
	P = bs
Y:
	if P == 0 {
		goto Z
	}
	i = P
X:
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if aG != 0 {
		goto aa
	}
	aH = i
ab:
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bx, aH)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = by + aI
	aJ = i
	aK = aI
ac:
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(ay))) = aJ
	aN = ax
	goto v
Z:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aB = l0 + 60
	K = aB
	w = aB
	goto g
U:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if aE != 0 {
		e = aE
		goto f
	}
	K = e
	w = e
	goto g
V:
	aJ = e
	aK = 0
	goto ac
W:
	m.StepsLeft = b - 1
	bq = Fn2612(m, x, 24)
	a = m.M
	b = m.StepsLeft
	P = bq
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = bw
	goto ab
t:
	aM = int32(uint32(v) >> (uint(aL) % 32))
	goto u
}
func Fn4113(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, t, d, u, E, v, Q, F, ae, p, R, S, af, e, T, U int32
	var V, G, w, k, ag, ah, W, ai, q, x, aj, y, c, ak, f, z int32
	var H, al, am, l, I, an, r, ao, ap, X, h, aq, ar, n, J, A int32
	var as, at, Y, Z, i, K, au, s, av, aw, aa, j, ax, ay, o, L int32
	var B, az, aA, ab, aB, N, aC, aD, aE, aF, O, aG, aH, aI, aJ, aK int32
	var aL, aM, ac, aN, aO, aP, aQ, aR, P, aS, aT, aU, aV, aW, aX, g int32
	var aY, C, D, aZ int32
	var a0, a1, a2, a3, a4, a5 int64
	_, _, _, _ = ae, aK, aO, aW
	ad = m.G0
	t = ad - 16
	m.G0 = t
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto b
	}
	u = d + 4
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E == 0 {
		goto g
	}
	v = E
	Q = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ae = base.B2i32(uint32(F) < uint32(l1))
	if uint32(F) < uint32(l1) {
		goto i
	}
	p = v
j:
	if uint32(F) < uint32(l1) {
		goto k
	}
	R = 0
l:
	S = *(*int32)(unsafe.Add(a, uint32(v+R)))
	if S != 0 {
		v = S
		Q = p
		goto h
	}
	if p != u {
		goto m
	}
n:
	e = E
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(l1) < uint32(T) {
		goto o
	}
	if uint32(l1) <= uint32(T) {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V != 0 {
		e = V
		goto c
	}
	G = e
	w = e + 4
d:
	m.StepsLeft = b - 1
	k = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(ah)))
	if W != 0 {
		goto r
	}
	q = k
s:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = base.B2i32(x == q)
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(aj)
	if x == q {
		goto a
	}
	y = q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ak != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z == c {
		goto u
	}
	if z == 0 {
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	if at != 0 {
		goto e
	}
	Y = z
v:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(x == f))
	*(*uint8)(unsafe.Add(a, uint32(Y)+12)) = uint8(Z)
	if f != x {
		y = f
		goto t
	}
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA + ab
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB + ab
	N = k
f:
	aC = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if aD == 1 {
		goto w
	}
x:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(aM)
	ac = 1
	m.StepsLeft = b - 1
	aN = Fn3887(m, aL, t+15, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aO = Fn658(m, aN, aC)
	a = m.M
	b = m.StepsLeft
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if aP != ac {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aR = Fn3887(m, aQ, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	P = 1
	m.StepsLeft = b - 1
	aS = Fn3887(m, aR, 8578998, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aT = Fn3887(m, aS, 8573190, P)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aV = Fn658(m, aT, aU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aW = Fn3887(m, aV, 8478658, P)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = t + 16
	m.StepsLeft = b
	return
q:
	aX = m.G0
	g = aX + -64
	m.G0 = g
	aY = int32(*(*uint16)(unsafe.Add(a, _consts[56])))
	*(*uint16)(unsafe.Add(a, uint32(g)+48)) = uint16(aY)
	a0 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(g))) = a5
	C = 24
	D = 32
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(C&15)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(g+D))) = uint8(aZ)
	if uint32(C) < 16 {
		goto z
	}
	if 17 < uint32(D) {
		C = int32(uint32(C) >> 4)
		D = D - 1
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn10871(m, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = u
	w = u
	goto d
i:
	p = Q
	goto j
k:
	R = 4
	goto l
m:
	af = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if uint32(af) <= uint32(l1) {
		N = p
		goto f
	}
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if U != 0 {
		e = U
		goto c
	}
	G = e
	w = e
	goto d
p:
	N = e
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	q = ai
	goto s
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != y {
		goto B
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto C
	}
	s = f
D:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if av == c {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
F:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = i
	j = aw
G:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+12)) = uint8(ax)
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(ay)
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = L
	if L != 0 {
		goto H
	}
I:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if az == j {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
K:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	goto a
e:
	goto A
u:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H == 0 {
		goto L
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H)+12)))
	if al == 0 {
		Y = H
		goto v
	}
L:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == y {
		goto M
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	if I != 0 {
		goto N
	}
	r = f
O:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if ao == c {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
Q:
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = l
	h = ap
R:
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(aq)
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ar)
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto S
	}
T:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as == h {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
V:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	goto a
M:
	X = c
	h = f
	goto R
N:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = an
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	goto V
B:
	aa = c
	j = f
	goto G
C:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = c
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = au
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = j
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	goto K
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aF = Fn3887(m, aE, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	O = 1
	m.StepsLeft = b - 1
	aG = Fn3887(m, aF, 8578743, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aH = Fn3887(m, aG, 8573190, O)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aJ = Fn658(m, aH, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aK = Fn3887(m, aJ, 8478658, O)
	a = m.M
	b = m.StepsLeft
	goto x
}
func Fn4166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, R, c, d, S, T, p, G, U, H, aH, aI, aJ, I, aK, q int32
	var r, V, aL, W, s, X, J, aM, t, u, Y, v, Z, aN, aa, aO int32
	var aP, aQ, g, h, ab, ac, e, w, ad, ae, af, aR, ag, aS, aT, K int32
	var ah, ai, aj, aU, ak, aV, aW, i, j, al, am, an, x, L, ao, N int32
	var aX, aY, aZ, O, a0, y, z, ap, a1, aq, A, ar, P, a2, B, C int32
	var as, D, at, a3, au, a4, a5, a6, k, l, av, aw, f, E, ax, ay int32
	var az, a7, aA, a8, a9, Q, aB, aC, aD, ba, aE, bb, bc, n, o, aF int32
	var aG int32
	_, _ = aM, a2
	if 2 <= uint32(l2) {
		goto k
	}
l:
	m.StepsLeft = b
	return 1
k:
	F = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = F << 1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0+R))))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1+R))))
	if c == d {
		goto n
	}
	m.StepsLeft = b - 1
	S = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if T == 0 {
		goto o
	}
	H = T
p:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, H, c)
	a = m.M
	b = m.StepsLeft
	Z = aJ
q:
	if Z != 0 {
		goto r
	}
	if uint32(c) <= 55295 {
		goto s
	}
	if uint32(c) <= 65535 {
		goto t
	}
	if 1114111 < uint32(c) {
		g = 3596
		goto c
	}
	if 919551 < uint32(c) {
		g = 13540
		goto c
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[63]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aP<<1)+uint32(_consts[64]))))
	g = c&31 + aQ<<2
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[64]))))
	if h&8 == 0 {
		goto u
	}
	ab = int32(uint32(h)>>3) & 8190
	ac = int32(*(*int16)(unsafe.Add(a, uint32(ab)+uint32(_consts[65]))))
	if 0 <= ac {
		goto v
	}
	if c == 73 {
		goto w
	}
	if c == 304 {
		i = c
		goto a
	}
v:
	e = ac & 65535
	if e&512 != 0 {
		i = c
		goto a
	}
	w = ab + 25593970
	if e&16 != 0 {
		goto x
	}
	ad = 0
y:
	if ad == 0 {
		goto z
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[66]))))
	af = 0
	if e&256 == af {
		goto A
	}
	ag = w + ae<<2
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+2)))
	K = aS<<16 | aT
B:
	if e&1024 != 0 {
		goto C
	}
	ah = K
D:
	j = c + ah
d:
	al = j
E:
	m.StepsLeft = b - 1
	am = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an == 0 {
		goto F
	}
	N = an
G:
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, N, d)
	a = m.M
	b = m.StepsLeft
	at = aZ
H:
	if at != 0 {
		goto I
	}
	if uint32(d) <= 55295 {
		goto J
	}
	if uint32(d) <= 65535 {
		goto K
	}
	if 1114111 < uint32(d) {
		k = 3596
		goto e
	}
	if 919551 < uint32(d) {
		k = 13540
		goto e
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[63]))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+a5<<1)+uint32(_consts[64]))))
	k = d&31 + a6<<2
e:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[64]))))
	if l&8 == 0 {
		goto L
	}
	av = int32(uint32(l)>>3) & 8190
	aw = int32(*(*int16)(unsafe.Add(a, uint32(av)+uint32(_consts[65]))))
	if 0 <= aw {
		goto M
	}
	if d == 73 {
		goto N
	}
	if d == 304 {
		n = d
		goto b
	}
M:
	f = aw & 65535
	if f&512 != 0 {
		n = d
		goto b
	}
	E = av + 25593970
	if f&16 != 0 {
		goto O
	}
	ax = 0
P:
	if ax == 0 {
		goto Q
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[66]))))
	az = 0
	if f&256 == az {
		goto R
	}
	aA = E + ay<<2
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+2)))
	Q = a8<<16 | a9
S:
	if f&1024 != 0 {
		goto T
	}
	aB = Q
U:
	o = d + aB
f:
	aF = o
V:
	if al != aF {
		m.StepsLeft = b
		return 0
	}
n:
	aG = F + 1
	if aG != int32(uint32(l2)>>1) {
		F = aG
		goto m
	}
	goto l
W:
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if c < aK {
		v = 0
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = q - 1
	V = 2
	if base.B2i32(q == V)|base.B2i32(q < V) != 0 {
		v = r
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I+q<<2-8)))
	if aL <= c {
		v = r
		goto g
	}
	W = 0
	s = int32(uint32(r) >> 1)
	X = r
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I+s<<2)))
	aM = base.B2i32(c < J)
	if c < J {
		goto Y
	}
	t = s
Z:
	if c < J {
		goto aa
	}
	u = X
ab:
	Y = int32(uint32(t+u) >> 1)
	if t != Y {
		W = t
		s = Y
		X = u
		goto X
	}
	v = u
g:
	Z = v & 1
	goto q
o:
	p = S
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if G == 0 {
		goto W
	}
	U = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if U == 0 {
		p = G + 4
		goto ac
	}
	H = U
	goto p
Y:
	t = W
	goto Z
aa:
	u = s
	goto ab
r:
	al = c
	goto E
a:
	j = i
	goto d
s:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[64]))))
	g = c&31 + aN<<2
	goto c
t:
	if uint32(c) < 56320 {
		goto ad
	}
	aa = 0
ae:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aa)+uint32(_consts[64]))))
	g = c&31 + aO<<2
	goto c
ad:
	aa = 640
	goto ae
u:
	if h&2 == 0 {
		i = c
		goto a
	}
	j = c + base.I32_extend16_s(h)>>7
	goto d
w:
	j = 105
	goto d
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ai)%32))^int64(int32(-1)))&e)+uint32(_consts[66]))))
	if e&256 == 0 {
		goto af
	}
	ak = w + aj<<2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	i = aV<<16 | aW
	goto a
ag:
	if e&1 == 0 {
		i = c
		goto a
	}
	ai = 0
	goto i
x:
	ad = h & 2
	goto y
z:
	if e&2 == 0 {
		goto ag
	}
	ai = 1
	goto i
A:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(w+ae<<1))))
	K = aR
	goto B
C:
	ah = af - K
	goto D
af:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(w+aj<<1))))
	j = aU
	goto d
ah:
	O = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if d < a0 {
		D = 0
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = y - 1
	ap = 2
	if base.B2i32(y == ap)|base.B2i32(y < ap) != 0 {
		D = z
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(O+y<<2-8)))
	if a1 <= d {
		D = z
		goto h
	}
	aq = 0
	A = int32(uint32(z) >> 1)
	ar = z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O+A<<2)))
	a2 = base.B2i32(d < P)
	if d < P {
		goto aj
	}
	B = A
ak:
	if d < P {
		goto al
	}
	C = ar
am:
	as = int32(uint32(B+C) >> 1)
	if B != as {
		aq = B
		A = as
		ar = C
		goto ai
	}
	D = C
h:
	at = D & 1
	goto H
F:
	x = am
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if L == 0 {
		goto ah
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if ao == 0 {
		x = L + 4
		goto an
	}
	N = ao
	goto G
aj:
	B = aq
	goto ak
al:
	C = A
	goto am
I:
	aF = d
	goto V
b:
	o = n
	goto f
J:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[64]))))
	k = d&31 + a3<<2
	goto e
K:
	if uint32(d) < 56320 {
		goto ao
	}
	au = 0
ap:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+au)+uint32(_consts[64]))))
	k = d&31 + a4<<2
	goto e
ao:
	au = 640
	goto ap
L:
	if l&2 == 0 {
		n = d
		goto b
	}
	o = d + base.I32_extend16_s(l)>>7
	goto f
N:
	o = 105
	goto f
j:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(aC)%32))^int64(int32(-1)))&f)+uint32(_consts[66]))))
	if f&256 == 0 {
		goto aq
	}
	aE = E + aD<<2
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+2)))
	n = bb<<16 | bc
	goto b
ar:
	if f&1 == 0 {
		n = d
		goto b
	}
	aC = 0
	goto j
O:
	ax = l & 2
	goto P
Q:
	if f&2 == 0 {
		goto ar
	}
	aC = 1
	goto j
R:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(E+ay<<1))))
	Q = a7
	goto S
T:
	aB = az - Q
	goto U
aq:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(E+aD<<1))))
	o = ba
	goto f
}
func Fn4346(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, d, f, b, S, k, T, l, U, V, W, h, n, w, x, o int32
	var p, X, Y, q, r, y, z, A, B, C, s, D, t, E, F, i int32
	var G, H, I, J, K, L, N, u, j, O, g, e, Z, v, aa, ab int32
	var ac, ad, P int32
	var Q, ae, af int64
	R = m.G0
	d = R - 32
	m.G0 = d
	f = d + 16
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S + 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto g
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(V) < uint32(l1) {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = n & 7
	if w != 0 {
		goto j
	}
	x = 0
k:
	o = x + n
	p = o + l1
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(X) < uint32(p))|base.B2i32(uint32(p) < uint32(n)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	if o != 0 {
		q = o
		goto b
	}
a:
	m.StepsLeft = c - 1
	Y = Fn2611(m, b, l1)
	a = m.M
	c = m.StepsLeft
	q = Y
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 0 {
		goto l
	}
	D = 0
m:
	t = b + 16
	E = D
	F = t
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	if i != 0 {
		goto o
	}
	N = 16400
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(u) < uint32(N) {
		g = N
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(j) <= 1048575 {
		goto p
	}
	g = (int32(uint32(j)>>3) + 1048575) & 1072693248
c:
	m.StepsLeft = c - 1
	e = Fn1061(m, g)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = Z + g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(aa) < uint32(v) {
		goto r
	}
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab == 0 {
		goto t
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(t))) = e
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad - 1
	P = q
v:
	m.G0 = d + 32
	m.StepsLeft = c
	return P
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	goto h
i:
	m.StepsLeft = c - 1
	W = Fn2612(m, b, l1)
	a = m.M
	c = m.StepsLeft
	q = W
	goto b
j:
	x = 8 - w
	goto k
q:
	ae = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = af
	m.StepsLeft = c - 1
	Fn2614(m, b, d)
	a = m.M
	c = m.StepsLeft
	P = 0
	goto v
l:
	y = *(*int32)(unsafe.Add(a, uint32(r)+8))
	z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	A = z & 7
	if A != 0 {
		goto w
	}
	B = 0
x:
	C = B + z
	if uint32(C) < uint32(y) {
		goto y
	}
	s = 0
z:
	if 16383 < uint32(s) {
		goto d
	}
	D = s
	goto m
w:
	B = 8 - A
	goto x
y:
	s = y - C
	goto z
o:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = (H-I)&7 + I
	if uint32(J) < uint32(G) {
		goto A
	}
	K = H
B:
	L = E + K
	if uint32(L) < 16384 {
		E = L
		F = i
		goto n
	}
	goto d
A:
	K = G - J
	goto B
p:
	if uint32(j) < uint32(u) {
		goto C
	}
	O = j
D:
	g = O
	goto c
C:
	O = u
	goto D
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	goto u
}
func Fn4355(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, g, w, e, i, q, j, x, y, U, V, z, W, X, A, B int32
	var r, k, C, D, s, l, E, F, t, n, G, H, u, o, b int32
	var h, f, I, J, K, L, v, N, p, O, P, Q, R, S, T int64
	c = 1
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	if h == f {
		b = c
		goto a
	}
	I = 1
	J = 0
	if base.B2i32(base.B2i32(h&I == J) == 0)&base.B2i32(f&I == J) != 0 {
		goto b
	}
	K = h & 510
	if K != 200 {
		goto n
	}
	p = f & 510
	g = base.I32_wrap_i64(int64(uint64(h) >> 9))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	switch w - 2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if base.B2i32(w == 1)&base.B2i32(p == 224) != 0 {
		b = c
		goto a
	}
	if p != 200 {
		goto b
	}
k:
	e = base.I32_wrap_i64(int64(uint64(f) >> 9))
	if g == e {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if i != 0 {
		goto q
	}
r:
	j = g
s:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	x = base.B2i32(e == j)
	if e == j {
		b = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if y != 0 {
		j = y
		goto s
	}
	b = x
a:
	m.StepsLeft = d
	return b
l:
	m.StepsLeft = d
	return base.B2i32(uint64(v-218) < 4)
m:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = 0
	goto a
t:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(base.I32_wrap_i64(T))>>1)&255 - 100 {
	case 0:
		goto u
	default:
	case 5, 16:
		goto v
	case 6, 7, 8, 9, 10, 13:
		goto w
	case 11, 14:
		goto x
	case 12, 15:
		u = 0
		goto g
	}
y:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
z:
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(base.I32_wrap_i64(S))>>1)&255 - 100 {
	case 0:
		goto A
	default:
	case 5, 16:
		goto B
	case 6, 7, 8, 9, 10, 13:
		goto C
	case 11, 14:
		goto D
	case 12, 15:
		t = 0
		goto h
	}
E:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
F:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(base.I32_wrap_i64(R))>>1)&255 - 100 {
	case 0:
		goto G
	default:
	case 5, 16:
		goto H
	case 6, 7, 8, 9, 10, 13:
		goto I
	case 11, 14:
		goto J
	case 12, 15:
		s = 0
		goto i
	}
K:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(base.I32_wrap_i64(Q))>>1)&255 - 100 {
	case 0:
		goto M
	default:
	case 5, 16:
		goto N
	case 6, 7, 8, 9, 10, 13:
		goto O
	case 11, 14:
		goto P
	case 12, 15:
		r = 0
		goto j
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
n:
	L = 510
	v = f & L
	if base.B2i32((h^f)&L == 0)&base.B2i32(v != 200) != 0 {
		b = c
		goto a
	}
	N = int64(uint64(K-212) >> 1)
	if 10 < uint64(N) {
		goto b
	}
	switch base.I32_wrap_i64(N) - 2 {
	case 0:
		goto l
	case 1:
		goto R
	case 2, 3, 4:
		goto b
	case 5:
		goto z
	case 6:
		goto F
	case 7:
		goto L
	case 8:
		goto t
	default:
	}
	goto l
R:
	if v != 220 {
		goto b
	}
	b = c
	goto a
p:
	P = p - 200
	if 20 < uint64(P) {
		goto b
	}
	switch base.I32_wrap_i64(P) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 18:
		goto b
	case 11, 17, 19:
		b = c
		goto a
	default:
		goto k
	}
o:
	O = p - 200
	if 20 < uint64(O) {
		goto b
	}
	switch base.I32_wrap_i64(O) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 18:
		goto b
	case 13, 17, 19:
		b = c
		goto a
	default:
		goto k
	}
S:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U != g {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if V != e {
		goto m
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(W) <= uint32(z) {
		b = 0
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+z<<2)+12))
	m.StepsLeft = d
	return base.B2i32(X == q)
q:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q != 0 {
		goto S
	}
	goto r
c:
	if k != 0 {
		goto b
	}
	b = c
	goto a
j:
	k = r
	goto c
P:
	r = 1
	goto j
M:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>9)))+15)))
	B = 2
	if uint32(A-B) < uint32(B) {
		r = 3
		goto j
	}
	switch A {
	case 0:
		goto T
	case 1:
		goto U
	default:
		goto Q
	}
O:
	k = 3
	goto c
N:
	k = 2
	goto c
T:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
U:
	k = 0
	goto c
d:
	if l != 1 {
		goto b
	}
	b = c
	goto a
i:
	l = s
	goto d
J:
	s = 1
	goto i
G:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>9)))+15)))
	D = 2
	if uint32(C-D) < uint32(D) {
		s = 3
		goto i
	}
	switch C {
	case 0:
		goto V
	case 1:
		goto W
	default:
		goto K
	}
I:
	l = 3
	goto d
H:
	l = 2
	goto d
V:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
W:
	l = 0
	goto d
e:
	if n != 3 {
		goto b
	}
	b = c
	goto a
h:
	n = t
	goto e
D:
	t = 1
	goto h
A:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>9)))+15)))
	F = 2
	if uint32(E-F) < uint32(F) {
		t = 3
		goto h
	}
	switch E {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		goto E
	}
C:
	n = 3
	goto e
B:
	n = 2
	goto e
X:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	n = 0
	goto e
f:
	if o == 2 {
		b = c
		goto a
	}
	goto b
g:
	o = u
	goto f
x:
	u = 1
	goto g
u:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>9)))+15)))
	H = 2
	if uint32(G-H) < uint32(H) {
		u = 3
		goto g
	}
	switch G {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto y
	}
w:
	o = 3
	goto f
v:
	o = 2
	goto f
Z:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	o = 0
	goto f
}
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, b, O, P, o, g, Q, R, S, u, T, U, p, V, v, W int32
	var d, w, x, X, y, z, A, B, C, Y, Z, aa, k, ab, ac, ad int32
	var ae, D, af, q, ag, E, F, ah, h, ai, e, i, l, aj, r, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, s, au, j, av, aw, G, ax int32
	var ay, az, aA, aB, aC, aD, n, aE int32
	var aF, H, aG, aH, I, J, K, L, aI, f, t int64
	N = m.G0
	b = N - 48
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(O) < uint32(P) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = m.G0
	n = aD - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	m.StepsLeft = c - 1
	aE = Fn10873(m, 8584077, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aE
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	m.G0 = b + 48
	m.StepsLeft = c
	return G
e:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	q = af - 1
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(F) <= uint32(q) {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	h = ah + q<<3
	ai = m.G0
	e = ai - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(f)
	l = i & -1048576
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if ak == 0 {
		goto b
	}
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(al)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if am == 1 {
		goto j
	}
k:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[67])))
	m.StepsLeft = c - 1
	Fn3508(m, ar, i, at)
	a = m.M
	c = m.StepsLeft
b:
	t = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(h))) = t
	if uint64(t) < 18446743571198377984 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&-1048576)))
	if s == 0 {
		goto f
	}
	if 18446743571198377984 <= uint64(f) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	m.StepsLeft = c - 1
	Fn1422(m, s, s, e+8, 19)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = e + 16
	G = 1
	goto d
n:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = b + 16
	m.StepsLeft = c - 1
	Fn4698(m, o, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	aF = Fn4943(m, l2, o, 0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	g = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(S) <= uint32(R) {
		goto n
	}
	u = b + 40
	m.StepsLeft = c - 1
	Fn4698(m, b, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	H = Fn4943(m, l2, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if aG<<32 != -541165879296 {
		goto o
	}
	I = H
p:
	p = b + 24
	if I&-4294967296 != -541165879296 {
		goto q
	}
r:
	v = b + 8
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if J&-4294967296 == -493921239040 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if K&-4294967296 == -493921239040 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(base.I32_wrap_i64(J)<<(uint(base.I32_wrap_i64(K))%32)) | -541165879296
	goto e
c:
	G = 0
	goto d
o:
	m.StepsLeft = c - 1
	U = Fn1810(m, l1, u)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		goto c
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	I = aH
	goto p
q:
	m.StepsLeft = c - 1
	V = Fn1810(m, l1, p)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		goto c
	}
	goto r
g:
	W = m.G0
	d = W - 32
	m.G0 = d
	L = *(*int64)(unsafe.Add(a, uint32(u)))
	if L&-4294967296 == -493921239040 {
		goto s
	}
t:
	w = 0
	m.StepsLeft = c - 1
	Fn1069(m, l1, 693, w)
	a = m.M
	c = m.StepsLeft
	D = w
u:
	m.G0 = d + 32
	if D != 0 {
		goto e
	}
	goto c
v:
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(L)
	x = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = d + 20
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	A = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d + A
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	B = d + 16
	C = d + 28
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Y&A != 0 {
		goto w
	}
	m.StepsLeft = c - 1
	aa = Fn5374(m, l1, C, B)
	a = m.M
	c = m.StepsLeft
	k = aa
x:
	if k != 0 {
		goto y
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	D = base.B2i32(k != 0)
	goto u
s:
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(p)+4)))
	if aI<<32 == -493921239040 {
		goto v
	}
	goto t
w:
	m.StepsLeft = c - 1
	Z = Fn5375(m, l1, C, B)
	a = m.M
	c = m.StepsLeft
	k = Z
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(k) | -493921239040
	goto z
j:
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+68))
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap+172)))
	if ao != aq {
		goto b
	}
	goto k
f:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if av != 1 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if h == aw {
		goto A
	}
	m.StepsLeft = c - 1
	Fn1413(m, j, e+12)
	a = m.M
	c = m.StepsLeft
	goto a
l:
	au = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if au != 0 {
		goto a
	}
	goto m
A:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn4385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, b, O, P, o, g, Q, R, S, u, T, U, p, V, v, W int32
	var d, w, x, X, y, z, A, B, C, Y, Z, aa, k, ab, ac, ad int32
	var ae, D, af, q, ag, E, F, ah, h, ai, e, i, l, aj, r, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, s, au, j, av, aw, G, ax int32
	var ay, az, aA, aB, aC, aD, n, aE int32
	var aF, H, aG, aH, I, J, K, L, aI, f, t int64
	N = m.G0
	b = N - 48
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(O) < uint32(P) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = m.G0
	n = aD - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	m.StepsLeft = c - 1
	aE = Fn10873(m, 8584077, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aE
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	m.G0 = b + 48
	m.StepsLeft = c
	return G
e:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	q = af - 1
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(F) <= uint32(q) {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	h = ah + q<<3
	ai = m.G0
	e = ai - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(f)
	l = i & -1048576
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if ak == 0 {
		goto b
	}
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(al)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if am == 1 {
		goto j
	}
k:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[67])))
	m.StepsLeft = c - 1
	Fn3508(m, ar, i, at)
	a = m.M
	c = m.StepsLeft
b:
	t = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(h))) = t
	if uint64(t) < 18446743571198377984 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&-1048576)))
	if s == 0 {
		goto f
	}
	if 18446743571198377984 <= uint64(f) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	m.StepsLeft = c - 1
	Fn1422(m, s, s, e+8, 19)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = e + 16
	G = 1
	goto d
n:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = b + 16
	m.StepsLeft = c - 1
	Fn4698(m, o, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	aF = Fn4943(m, l2, o, 0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	g = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(S) <= uint32(R) {
		goto n
	}
	u = b + 40
	m.StepsLeft = c - 1
	Fn4698(m, b, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	H = Fn4943(m, l2, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if aG<<32 != -541165879296 {
		goto o
	}
	I = H
p:
	p = b + 24
	if I&-4294967296 != -541165879296 {
		goto q
	}
r:
	v = b + 8
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if J&-4294967296 == -493921239040 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if K&-4294967296 == -493921239040 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(base.I32_wrap_i64(J)>>(uint(base.I32_wrap_i64(K))%32)) | -541165879296
	goto e
c:
	G = 0
	goto d
o:
	m.StepsLeft = c - 1
	U = Fn1810(m, l1, u)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		goto c
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	I = aH
	goto p
q:
	m.StepsLeft = c - 1
	V = Fn1810(m, l1, p)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		goto c
	}
	goto r
g:
	W = m.G0
	d = W - 32
	m.G0 = d
	L = *(*int64)(unsafe.Add(a, uint32(u)))
	if L&-4294967296 == -493921239040 {
		goto s
	}
t:
	w = 0
	m.StepsLeft = c - 1
	Fn1069(m, l1, 693, w)
	a = m.M
	c = m.StepsLeft
	D = w
u:
	m.G0 = d + 32
	if D != 0 {
		goto e
	}
	goto c
v:
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(L)
	x = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = d + 20
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	A = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d + A
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	B = d + 16
	C = d + 28
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Y&A != 0 {
		goto w
	}
	m.StepsLeft = c - 1
	aa = Fn5375(m, l1, C, B)
	a = m.M
	c = m.StepsLeft
	k = aa
x:
	if k != 0 {
		goto y
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	D = base.B2i32(k != 0)
	goto u
s:
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(p)+4)))
	if aI<<32 == -493921239040 {
		goto v
	}
	goto t
w:
	m.StepsLeft = c - 1
	Z = Fn5374(m, l1, C, B)
	a = m.M
	c = m.StepsLeft
	k = Z
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(k) | -493921239040
	goto z
j:
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+68))
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap+172)))
	if ao != aq {
		goto b
	}
	goto k
f:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if av != 1 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if h == aw {
		goto A
	}
	m.StepsLeft = c - 1
	Fn1413(m, j, e+12)
	a = m.M
	c = m.StepsLeft
	goto a
l:
	au = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if au != 0 {
		goto a
	}
	goto m
A:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn4439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, f, J, K, L, N, O, v, P, q, Q, w, x, R, i, S int32
	var g, j, l, T, r, U, V, W, X, Y, Z, aa, ab, ac, ad, s int32
	var ae, k, af, ag, ah, n, ai int32
	var o, p, y, z, A, B, h, t int64
	var c, e, C, D, u, E, F, G, d, H float64
	I = m.G0
	f = I - 16
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(J) < uint32(K) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G0
	n = ah - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	m.StepsLeft = b - 1
	ai = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ai
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(o) {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(N) <= uint32(L) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(p) {
		goto g
	}
	if uint64(o) < 18446743528248705024 {
		goto j
	}
	c = base.F64_convert_i32_s(base.I32_wrap_i64(o))
k:
	if uint64(p) < 18446743528248705024 {
		goto l
	}
	e = base.F64_convert_i32_s(base.I32_wrap_i64(p))
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O == 1 {
		goto n
	}
	if base.F64_ne(c, c) != 0 {
		goto o
	}
	u = e
p:
	if base.F64_eq(c, e) != 0 {
		goto q
	}
	E = u
r:
	if base.I64_reinterpret_f64(c) == int64(-9223372036854775807-1) {
		goto s
	}
	F = u
t:
	if base.F64_lt(c, e) != 0 {
		goto u
	}
	G = F
v:
	d = G
c:
	if base.F64_ne(d, d) != 0 {
		goto w
	}
	H = d
x:
	v = 0
	y = base.I64_reinterpret_f64(d)
	z = y & 9223372036854775807
	A = 9218868437227405312
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == v)|(base.B2i32(y == int64(-9223372036854775807-1))|base.B2i32(z == A)|base.B2i32(uint64(A) < uint64(z)))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == v)|base.F64_ne(d, base.F64_trunc(d))) != 0 {
		goto y
	}
	B = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
z:
	*(*int64)(unsafe.Add(a, uint32(f))) = B
	P = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	q = P - 1
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(x) <= uint32(q) {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	i = R + q<<3
	S = m.G0
	g = S - 16
	m.G0 = g
	h = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(h) < 18446743571198377984 {
		goto b
	}
	j = base.I32_wrap_i64(h)
	l = j & -1048576
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+32))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if U == 0 {
		goto b
	}
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(V)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if W == 1 {
		goto A
	}
B:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[67])))
	m.StepsLeft = b - 1
	Fn3508(m, ab, j, ad)
	a = m.M
	b = m.StepsLeft
b:
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i))) = t
	if uint64(t) < 18446743571198377984 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&-1048576)))
	if s == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(h) {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, s, s, g+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g + 16
	m.G0 = f + 16
	m.StepsLeft = b
	return 1
j:
	c = base.F64_reinterpret_i64(o)
	goto k
l:
	e = base.F64_reinterpret_i64(p)
	goto m
n:
	if base.F64_ne(c, c)|base.F64_gt(c, e) != 0 {
		d = c
		goto c
	}
	if base.I64_reinterpret_f64(e) < 0 {
		goto E
	}
	C = e
F:
	if base.F64_eq(c, e) != 0 {
		goto G
	}
	D = e
H:
	d = D
	goto c
E:
	C = c
	goto F
G:
	D = C
	goto H
o:
	u = c
	goto p
q:
	E = c
	goto r
s:
	F = E
	goto t
u:
	G = c
	goto v
w:
	H = math.Float64frombits(uint64(0x7ff8000000000000))
	goto x
y:
	B = base.I64_reinterpret_f64(H)
	goto z
A:
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+68))
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if Y != aa {
		goto b
	}
	goto B
d:
	if uint64(h) < 18446743571198377984 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if af != 1 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if i == ag {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1413(m, k, g+12)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if ae != 0 {
		goto a
	}
	goto D
I:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	goto a
}
func Fn4715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, f, b, Q, x, n, R, y, S, h, T, U, V, W, X, o int32
	var p, Y, e, Z, z, aa, ab, ac, ad, ae, af, A, ag, ah, B, ai int32
	var aj, ak, al, C, D, E, g, k, am, an, F, ao, ap, aq, G, ar int32
	var as, at, au, av, aw, ax, ay, r, az, aA, aB, aC, aD, aE, H, I int32
	var aF, aG, aH, aI, aJ, i, J, l, d, K, j, L, aK, aL, N, s int32
	var t, u, O, aM, aN, aO, aP, aQ, aR, P, aS, aT, v, aU, aV int32
	var w, aW int64
	q = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Q = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8704
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	x = f + -56
	m.StepsLeft = c - 1
	n = Fn6851(m, l0, 25380952, 8637760, x)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -36
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	if n == q {
		v = q
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if S&15 == 0 {
		goto h
	}
	i = n
i:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(J) | -489626271744
	l = 0
	w = *(*int64)(unsafe.Add(a, uint32(f+-56)))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = w
	if uint64(w) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if d == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if K != i {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(l) < uint32(j) {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+196))
	N = aL + j
	if uint32(N) < uint32(l) {
		goto c
	}
	s = 1
	t = N
k:
	if uint32(l) < uint32(j) {
		goto l
	}
	u = j
m:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = u
	if uint32(s) < uint32(t) {
		goto n
	}
	O = s
o:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = O - u
p:
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(J)+4)))
	*(*int64)(unsafe.Add(a, uint32(i+24))) = aW | -541165879296
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = aR
d:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	m.G0 = b - -64
	m.StepsLeft = c
	return v
e:
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	v = 0
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	h = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 48
	W = *(*int32)(unsafe.Add(a, uint32(V)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	o = f + -28
	p = 0
	Y = m.G0
	e = Y - 32
	m.G0 = e
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 44
	ab = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af & 15
	A = e + 24
	m.StepsLeft = c - 1
	ag = Fn5464(m, l0, A, e+12, f+-48, p, 1, e+28)
	a = m.M
	c = m.StepsLeft
	if ag == p {
		r = p
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+28))
	C = 0
	m.StepsLeft = c - 1
	D = Fn5880(m, l0, ai, int32(uint32(aj)>>6)&31, A, ak, al, C)
	a = m.M
	c = m.StepsLeft
	if D == C {
		r = p
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	if g == 0 {
		goto b
	}
	k = g & -1048576
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(g-8)))
	F = an & -4
r:
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if ap == 0 {
		goto b
	}
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(aq)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ar == 1 {
		goto s
	}
t:
	aw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[67])))
	m.StepsLeft = c - 1
	Fn3508(m, aw, g, ay)
	a = m.M
	c = m.StepsLeft
b:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E))), uint32(D))
	r = 1
f:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	m.G0 = e + 32
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if r == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	H = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f + -24
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	if H == 0 {
		P = I
		goto e
	}
	m.StepsLeft = c - 1
	Fn5903(m, l0, f+-16)
	a = m.M
	c = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i = aJ
	goto i
q:
	F = k + 32
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+68))
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au+172)))
	if at != av {
		goto b
	}
	goto t
u:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aD
	goto e
v:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto p
c:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aM != 1 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if aN != 0 {
		goto a
	}
	if K != 0 {
		goto w
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = i
	aP = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aP) < uint32(aQ) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
j:
	L = 1
	if uint32(L) < uint32(j) {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+196))
	s = L
	t = aK + j
	goto k
l:
	u = l
	goto m
n:
	O = t
	goto o
w:
	m.StepsLeft = c - 1
	aO = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aO == 0 {
		goto v
	}
	goto g
	goto g
}
func Fn4977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, p, j, A, e, g, B, C, D, E, q, F, G, i, r, s int32
	var c, k, H, l, t, u, I, v, J, K, L, N, d, n, O, P int32
	var Q, w, R, x, S, T, h, U, V, W, y, X, Y, f, o, Z int32
	_ = N
	z = m.G0
	p = 16
	j = z - p
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	A = m.G0
	e = A - p
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[69])))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if E == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+28))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if F < 4 {
		goto a
	}
	G = m.G1
	i = G + 168
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if 4 <= r {
		goto c
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	l = H + 268
	t = 37
	m.StepsLeft = b - 1
	u = Fn1014(m, l1, t)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if I == t {
		goto e
	}
	v = 0
f:
	if v == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25455972
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	N = Fn10906(m, e+4, l1, l2)
	a = m.M
	b = m.StepsLeft
h:
	if r < 4 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = 48
a:
	m.G0 = e + 16
	m.G0 = j + 16
	m.StepsLeft = b
	return
k:
	Y = m.G0
	f = Y - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8502427
	o = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, o, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, Z, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		goto l
	}
	k = s
m:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+280)) = l0
	goto d
l:
	m.StepsLeft = b - 1
	c = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto k
	}
	base.MemoryFill(m, c+4, int32(0), int32(272))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 48
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 25435940
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 256
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = c
	k = c
	goto m
e:
	v = u
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, l, l1, J)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O == n {
		goto n
	}
	w = n
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w+R))) = uint8(x)
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(d)+280))
	h = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[69])))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if U == x {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if V == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if W == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if y == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	m.StepsLeft = b - 1
	Fn2034(m, h, y, 4, 8452465, e)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto j
n:
	m.StepsLeft = b - 1
	P = Fn11088(m, d, 1, 512)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = Q
	goto o
}
func Fn4996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, o, j, p, x, f, y, z, q, A, r, g, B, C, D int32
	var s, k, l, E, e, F, G, t, H, n, u, v, d, I, J, K int32
	var w, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch b&3 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	return
c:
	h = l1
	i = w
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b&-4 | 1
	w = 2
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b&-4 | 2
	w = 1
	goto c
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o&3 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(o&-4)+8))
	switch D&3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = -4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b&q | 2
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A | r
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B & q
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C&r | l1
	h = g
	i = 1
	goto a
h:
	j = -4
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b&j | p
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x&j | p
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y & j
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z&3 | l1
	h = f
	i = 2
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = -4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E&e | k
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	t = G & e
	H = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H&e | 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(n)+8))
	v = 3
	d = u & e
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u&v | I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J & e
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K&v | l1
	h = d
	i = 2
	goto a
j:
	k = 1
	l = b | 3
	goto b
i:
	s = 1
	k = s
	l = b&-4 | s
	goto b
k:
	k = 2
	l = b&-4 | 1
	goto b
}
func Fn4997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, y, n, z, o, p, q, A, r, B, s, t, f, C, D int32
	var E, F, u, G, H, g, I, e, v, J, K, h, c, L, N, i int32
	var O, w, P, x, j, k, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch d&3 - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
c:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l1
	k = j
	l = 2
	goto a
d:
	k = l1
	l = x
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d&-4 | 1
	x = 2
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d | 3
	x = 1
	goto d
g:
	b = d & -4
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch y&3 - 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	switch E&3 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d | r
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = -4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B&s | 2
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = t & s
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t&r | C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	k = f
	l = 1
	goto a
i:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b | n
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = -4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z&o | n
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = p & o
	A = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p&3 | A
	j = q
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = -4
	v = *(*int32)(unsafe.Add(a, uint32(I&e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J&e | 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = K & e
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L & e
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N&i | h
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = c | O&i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P | w&i
	j = c
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b | 1
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = H | 3
	goto b
j:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b | u
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = G&-4 | u
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b | 2
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = F&-4 | 1
	goto b
}
func Fn5066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, j, y, k, z, l, n, A, o, B, f, C, g, D int32
	var p, q, r, E, d, F, G, H, I, s, h, t, J, i, K, u int32
	var L, N, O, v, P, Q, R, S, T, e, U int32
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	j = x + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = base.B2i32(uint32(y) <= uint32(j))
	if k == 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l != 0 {
		goto i
	}
j:
	f = 1
c:
	if k == 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1304)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1304)) = uint8(p)
	q = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, q, p)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(r < 2)|base.B2i32(r == 3) == 0 {
		goto m
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(g)+1304)) = uint8(D)
	e = q
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = U - 1
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25436380
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if F == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.StepsLeft = b - 1
	s = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, d, l0, l1, 25513652, 1, 0, c+29)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(s)
	if s != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(i == 25515568)|base.B2i32(i == 25515592) != 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if K&48 == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if P == 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Q = Fn5977(m, l0, 8393903, 33, 0)
	a = m.M
	b = m.StepsLeft
	e = Q
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(z) < uint32(c) {
		goto d
	}
	goto h
i:
	n = 2
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(a, uint32(A)+568))
	if o == 0 {
		f = n
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+296))
	if B != o {
		f = n
		goto c
	}
	goto j
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0+92+f<<2)))
	if uint32(C) < uint32(c) {
		goto d
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto n
e:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+108))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	e = T
	goto b
o:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(G)
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(c))) = 8471581
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
p:
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+132))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, u, h)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn5125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, f, u, X, v, Y, i, w, Z, x, aa, n, o, y, z, ab int64
	var p, A, B, C int64
	var D, E, e, q, F, G, d, H, I, J, K, L, N, O, j, P int32
	var Q, ac, R, k, S, r, ad, l, g, ae, T, U, V, W, af, h int32
	var ag, c, s, ah int32
	t = 0
	D = l1 + 20
	E = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e <= E {
		goto c
	}
	q = e
d:
	F = q & 3
	f = base.I64_extend_i32_s(l2)
	if 4 <= e {
		goto e
	}
	O = D
	y = t
f:
	j = O
	P = F
	z = y
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	p = ab*f + z
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(p)
	A = int64(uint64(p) >> 32)
	Q = P - 1
	if Q != 0 {
		j = j + 4
		P = Q
		z = A
		goto g
	}
	B = A
	C = p
h:
	if uint64(C) < 4294967296 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e < ac {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = R + 1
	if 6 < R {
		goto a
	}
	S = l0 + k<<2
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if r == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ad
	g = r
k:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = ae<<2 + 8
	if T != 0 {
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 8 <= V {
		goto n
	}
	W = l0 + V<<2
	af = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	*(*int32)(unsafe.Add(a, uint32(W))) = l1
	h = g
b:
	*(*uint32)(unsafe.Add(a, uint32(h+e<<2+20))) = uint32(B)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e + 1
	m.StepsLeft = b
	return h
c:
	q = E
	goto d
e:
	G = q & 2147483644
	d = D
	u = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	v = X*f + u
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(v)
	H = 4
	I = d + H
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	i = 32
	w = Y*f + int64(uint64(v)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(w)
	J = d + 8
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	x = Z*f + int64(uint64(w)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(x)
	K = d + 12
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	n = aa*f + int64(uint64(x)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(n)
	o = int64(uint64(n) >> (uint(i) % 64))
	L = d + 16
	N = G - H
	if N != 0 {
		G = N
		d = L
		u = o
		goto o
	}
	if F == 0 {
		B = o
		C = n
		goto h
	}
	O = L
	y = o
	goto f
i:
	m.StepsLeft = b
	return l1
p:
	ag = m.G0
	c = ag - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8533250
	s = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, s, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, ah, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = l1
	goto b
a:
	m.StepsLeft = b - 1
	l = Fn1061(m, int32(int64(int32(4)<<(uint(k)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = int32(1) << (uint(k) % 32)
	g = l
	goto k
l:
	U = 12
	base.MemoryCopy(m, g+U, l1+U, T)
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, l1)
	a = m.M
	b = m.StepsLeft
	h = g
	goto b
}
func Fn5140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bl, c, bm, ai, bn, Q, bo, bp, aj, i, R, bq, ak, br, bs, al int32
	var z, bt, bu, am, bv, an, bw, bx, by, ao, E, r, d, bz, bA, bB int32
	var ap, S, F, aq, ar, as, T, U, bC, at, bD, bE, bF, au, av, bG int32
	var bH, k, bI, aw, bJ, ax, v, bK, bL, bM, bN, ay, bO, bP, bQ, bR int32
	var bS, bT, az, aA, aB, aC, G, bU, bV, bW, bX, H, bY, aD, w, bZ int32
	var b0, b1, b2, aE, b3, aF, b4, b5, b6, b7, b8, b9, aG, aH, aI, aJ int32
	var A, ca, cb, cc, cd, ce, I, cf, cg, l, V, ch, aK, ci, cj, aL int32
	var B, ck, cl, aM, cm, aN, cn, co, cp, aO, J, s, e, cq, cr, cs int32
	var aP, W, K, aQ, aR, aS, X, Y, ct, aT, cu, cv, cw, aU, aV, cx int32
	var cy, n, cz, j, Z, cA, aW, cB, cC, aX, C, cD, cE, aY, cF, aZ int32
	var cG, cH, cI, a0, L, t, f, cJ, cK, cL, a1, aa, N, a2, a3, a4 int32
	var ab, ac, cM, a5, cN, cO, cP, a6, a7, cQ, cR, o, a8, cS, cT, cU int32
	var cV, p, ad, cW, a9, cX, cY, ba, D, cZ, c0, bb, c1, bc, c2, c3 int32
	var c4, bd, O, u, g, c5, c6, c7, be, ae, P, bf, bg, bh, af, ag int32
	var c8, bi, c9, da, db, bj, bk, dc, dd, q, h, de, df int32
	var ah, dg, x, y int64
	_, _ = bJ, bY
	bl = m.G0
	c = bl - 32
	m.G0 = c
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 52
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bm
	ai = c + 24
	if ah&-4294967296 == -498216206336 {
		goto n
	}
	x = ah
o:
	y = x & -4294967296
	if y == -489626271744 {
		goto p
	}
	if uint64(x) <= 18446743536838639615 {
		goto q
	}
	if y <= -493921239041 {
		goto r
	}
	if y == -493921239040 {
		goto s
	}
	if y != -485331304448 {
		goto h
	}
	aw = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 634, aw, 1)
	a = m.M
	b = m.StepsLeft
	h = aw
a:
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	m.G0 = c + 32
	m.StepsLeft = b
	return h
n:
	m.StepsLeft = b - 1
	bn = Fn6869(m, l0, 3, ai)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		dg = *(*int64)(unsafe.Add(a, uint32(c)+24))
		x = dg
		goto o
	}
	h = 0
	goto a
p:
	Q = base.I32_wrap_i64(x)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bo&16 != 0 {
		i = Q
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	aj = Fn5955(m, Q, bp)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		i = aj
		goto i
	}
	h = 0
	goto a
i:
	R = l2 + 4
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	if bq != 1 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak&1024 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bx = Fn5134(m, l2)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto j
	}
	k = 0
b:
	h = k
	goto a
j:
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if ao&64 != 0 {
		goto u
	}
	E = by
v:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ao&1024 != 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(bD) < uint32(d+r) {
		goto x
	}
	au = r
y:
	av = d << 1
	if av != 0 {
		goto z
	}
A:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = bH + d
B:
	k = 1
	goto b
t:
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(bs) < uint32(al+z) {
		goto C
	}
	am = al
D:
	if z != 0 {
		goto E
	}
F:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = bw + z
	k = 1
	goto b
C:
	m.StepsLeft = b - 1
	bt = Fn1105(m, R, z)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		bu = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		am = bu
		goto D
	}
	k = 0
	goto b
E:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ak&64 != 0 {
		goto G
	}
	an = br
H:
	base.MemoryCopy(m, bv+am, an, z)
	goto F
G:
	an = i + 8
	goto H
u:
	E = i + 8
	goto v
I:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(bz-r) < uint32(d) {
		goto J
	}
	ap = r
K:
	S = ap + d
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = S
	if uint32(S) < uint32(r) {
		goto I
	}
	if E != 0 {
		goto L
	}
	F = 1
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aq != 0 {
		goto N
	}
	ar = 2
O:
	as = r<<1 + ar
	if uint32(d) <= 15 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn315(m, F, d, as, S-r)
	a = m.M
	b = m.StepsLeft
	k = 1
	goto b
J:
	m.StepsLeft = b - 1
	bA = Fn1106(m, R, d)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		bB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		ap = bB
		goto K
	}
	k = 0
	goto b
L:
	F = E
	goto M
N:
	ar = aq
	goto O
P:
	if d == 0 {
		goto Q
	}
	T = as
	U = F
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(bC)
	at = U + 1
	if uint32(at) < uint32(F+d) {
		T = T + 2
		U = at
		goto R
	}
	goto B
Q:
	k = 1
	goto b
x:
	m.StepsLeft = b - 1
	bE = Fn1106(m, R, d)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		bF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		au = bF
		goto y
	}
	k = 0
	goto b
z:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	base.MemoryCopy(m, bG+au<<1, E, av)
	goto A
q:
	m.StepsLeft = b - 1
	bI = Fn1798(m, ai, l2)
	a = m.M
	b = m.StepsLeft
	h = bI
	goto a
h:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[68])))
	p = *(*int32)(unsafe.Add(a, uint32(cV)+2112))
	ad = l2 + 4
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	if cW != 1 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a9&1024 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	c3 = Fn5134(m, l2)
	a = m.M
	b = m.StepsLeft
	if c3 != 0 {
		goto k
	}
	q = 0
c:
	h = q
	goto a
s:
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(x)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 32
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cz
	m.StepsLeft = b - 1
	j = Fn5390(m, l0, c+12, 10)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto T
	}
	a8 = 0
U:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	h = a8
	goto a
V:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[68])))
	l = *(*int32)(unsafe.Add(a, uint32(cg)+1300))
	V = l2 + 4
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	if ch != 1 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if aK&1024 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	co = Fn5134(m, l2)
	a = m.M
	b = m.StepsLeft
	if co != 0 {
		goto l
	}
	n = 0
d:
	h = n
	goto a
X:
	if base.I32_wrap_i64(x) != 0 {
		goto Y
	}
	bY = 8505038
	aD = l2 + 4
	w = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	if bZ == 1 {
		goto Z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(b7-w) <= 4 {
		goto aa
	}
	aG = w
ab:
	aH = aG + 5
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aH
	if uint32(w) <= uint32(aH) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if y == -532575944704 {
		goto V
	}
	if y == -515396075520 {
		goto X
	}
	goto h
Y:
	bJ = 8500503
	ax = l2 + 4
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	if bK == 1 {
		goto ad
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(bR-v) <= 3 {
		goto ae
	}
	az = v
af:
	aA = az + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aA
	if uint32(v) <= uint32(aA) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = H
	goto a
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(bL) < uint32(v+4) {
		goto ah
	}
	ay = v
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bP = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(ay+bO))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = bQ + 4
	H = 1
	goto f
ah:
	m.StepsLeft = b - 1
	bM = Fn1105(m, ax, 4)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		bN = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		ay = bN
		goto ai
	}
	H = 0
	goto f
ae:
	m.StepsLeft = b - 1
	bS = Fn1106(m, ax, 4)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		bT = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		az = bT
		goto af
	}
	H = 0
	goto f
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aB != 0 {
		goto aj
	}
	aC = 2
ak:
	G = v<<1 + aC
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(bW)
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(bX)
	H = 1
	goto f
aj:
	aC = aB
	goto ak
g:
	h = I
	goto a
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(b0) < uint32(w+5) {
		goto al
	}
	aE = w
am:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aF = aE + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(aF)+4)) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(aF))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = b6 + 5
	I = 1
	goto g
al:
	m.StepsLeft = b - 1
	b1 = Fn1105(m, aD, 5)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		b2 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		aE = b2
		goto am
	}
	I = 0
	goto g
aa:
	m.StepsLeft = b - 1
	b8 = Fn1106(m, aD, 5)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		b9 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		aG = b9
		goto ab
	}
	I = 0
	goto g
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aI != 0 {
		goto an
	}
	aJ = 2
ao:
	A = w<<1 + aJ
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ca)
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(cc)
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(A)+8)) = uint16(ce)
	I = 1
	goto g
an:
	aJ = aI
	goto ao
l:
	cp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if aO&64 != 0 {
		goto ap
	}
	J = cp
aq:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aO&1024 != 0 {
		goto ar
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(cu) < uint32(e+s) {
		goto as
	}
	aU = s
at:
	aV = e << 1
	if aV != 0 {
		goto au
	}
av:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = cy + e
aw:
	n = 1
	goto d
W:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(cj) < uint32(aL+B) {
		goto ax
	}
	aM = aL
ay:
	if B != 0 {
		goto az
	}
aA:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = cn + B
	n = 1
	goto d
ax:
	m.StepsLeft = b - 1
	ck = Fn1105(m, V, B)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		cl = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		aM = cl
		goto ay
	}
	n = 0
	goto d
az:
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aK&64 != 0 {
		goto aB
	}
	aN = ci
aC:
	base.MemoryCopy(m, cm+aM, aN, B)
	goto aA
aB:
	aN = l + 8
	goto aC
ap:
	J = l + 8
	goto aq
aD:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(cq-s) < uint32(e) {
		goto aE
	}
	aP = s
aF:
	W = aP + e
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = W
	if uint32(W) < uint32(s) {
		goto aD
	}
	if J != 0 {
		goto aG
	}
	K = 1
aH:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aQ != 0 {
		goto aI
	}
	aR = 2
aJ:
	aS = s<<1 + aR
	if uint32(e) <= 15 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn315(m, K, e, aS, W-s)
	a = m.M
	b = m.StepsLeft
	n = 1
	goto d
aE:
	m.StepsLeft = b - 1
	cr = Fn1106(m, V, e)
	a = m.M
	b = m.StepsLeft
	if cr != 0 {
		cs = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		aP = cs
		goto aF
	}
	n = 0
	goto d
aG:
	K = J
	goto aH
aI:
	aR = aQ
	goto aJ
aK:
	if e == 0 {
		goto aL
	}
	X = aS
	Y = K
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(ct)
	aT = Y + 1
	if uint32(aT) < uint32(K+e) {
		X = X + 2
		Y = aT
		goto aM
	}
	goto aw
aL:
	n = 1
	goto d
as:
	m.StepsLeft = b - 1
	cv = Fn1106(m, V, e)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		cw = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		aU = cw
		goto at
	}
	n = 0
	goto d
au:
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	base.MemoryCopy(m, cx+aU<<1, J, aV)
	goto av
T:
	Z = l2 + 4
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	if cA != 1 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if aW&1024 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	cH = Fn5134(m, l2)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		goto m
	}
	o = 0
e:
	a8 = o
	goto U
m:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a0&64 != 0 {
		goto aO
	}
	L = cI
aP:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a0&1024 != 0 {
		goto aQ
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(cN) < uint32(f+t) {
		goto aR
	}
	a6 = t
aS:
	a7 = f << 1
	if a7 != 0 {
		goto aT
	}
aU:
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = cR + f
aV:
	o = 1
	goto e
aN:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(cC) < uint32(aX+C) {
		goto aW
	}
	aY = aX
aX:
	if C != 0 {
		goto aY
	}
aZ:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = cG + C
	o = 1
	goto e
aW:
	m.StepsLeft = b - 1
	cD = Fn1105(m, Z, C)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		aY = cE
		goto aX
	}
	o = 0
	goto e
aY:
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aW&64 != 0 {
		goto a0
	}
	aZ = cB
a1:
	base.MemoryCopy(m, cF+aY, aZ, C)
	goto aZ
a0:
	aZ = j + 8
	goto a1
aO:
	L = j + 8
	goto aP
a2:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(cJ-t) < uint32(f) {
		goto a3
	}
	a1 = t
a4:
	aa = a1 + f
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aa
	if uint32(aa) < uint32(t) {
		goto a2
	}
	if L != 0 {
		goto a5
	}
	N = 1
a6:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if a2 != 0 {
		goto a7
	}
	a3 = 2
a8:
	a4 = t<<1 + a3
	if uint32(f) <= 15 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn315(m, N, f, a4, aa-t)
	a = m.M
	b = m.StepsLeft
	o = 1
	goto e
a3:
	m.StepsLeft = b - 1
	cK = Fn1106(m, Z, f)
	a = m.M
	b = m.StepsLeft
	if cK != 0 {
		cL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		a1 = cL
		goto a4
	}
	o = 0
	goto e
a5:
	N = L
	goto a6
a7:
	a3 = a2
	goto a8
a9:
	if f == 0 {
		goto ba
	}
	ab = a4
	ac = N
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(cM)
	a5 = ac + 1
	if uint32(a5) < uint32(N+f) {
		ab = ab + 2
		ac = a5
		goto bb
	}
	goto aV
ba:
	o = 1
	goto e
aR:
	m.StepsLeft = b - 1
	cO = Fn1106(m, Z, f)
	a = m.M
	b = m.StepsLeft
	if cO != 0 {
		cP = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		a6 = cP
		goto aS
	}
	o = 0
	goto e
aT:
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	base.MemoryCopy(m, cQ+a6<<1, L, a7)
	goto aU
k:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if bd&64 != 0 {
		goto bc
	}
	O = c4
bd:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bd&1024 != 0 {
		goto be
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(c9) < uint32(g+u) {
		goto bf
	}
	bj = u
bg:
	bk = g << 1
	if bk != 0 {
		goto bh
	}
bi:
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = dd + g
bj:
	q = 1
	goto c
S:
	cX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(cY) < uint32(ba+D) {
		goto bk
	}
	bb = ba
bl:
	if D != 0 {
		goto bm
	}
bn:
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = c2 + D
	q = 1
	goto c
bk:
	m.StepsLeft = b - 1
	cZ = Fn1105(m, ad, D)
	a = m.M
	b = m.StepsLeft
	if cZ != 0 {
		c0 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		bb = c0
		goto bl
	}
	q = 0
	goto c
bm:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if a9&64 != 0 {
		goto bo
	}
	bc = cX
bp:
	base.MemoryCopy(m, c1+bb, bc, D)
	goto bn
bo:
	bc = p + 8
	goto bp
bc:
	O = p + 8
	goto bd
bq:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
be:
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(c5-u) < uint32(g) {
		goto br
	}
	be = u
bs:
	ae = be + g
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ae
	if uint32(ae) < uint32(u) {
		goto bq
	}
	if O != 0 {
		goto bt
	}
	P = 1
bu:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bf != 0 {
		goto bv
	}
	bg = 2
bw:
	bh = u<<1 + bg
	if uint32(g) <= 15 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn315(m, P, g, bh, ae-u)
	a = m.M
	b = m.StepsLeft
	q = 1
	goto c
br:
	m.StepsLeft = b - 1
	c6 = Fn1106(m, ad, g)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		c7 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		be = c7
		goto bs
	}
	q = 0
	goto c
bt:
	P = O
	goto bu
bv:
	bg = bf
	goto bw
bx:
	if g == 0 {
		goto by
	}
	af = bh
	ag = P
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(c8)
	bi = ag + 1
	if uint32(bi) < uint32(P+g) {
		af = af + 2
		ag = bi
		goto bz
	}
	goto bj
by:
	q = 1
	goto c
bf:
	m.StepsLeft = b - 1
	da = Fn1106(m, ad, g)
	a = m.M
	b = m.StepsLeft
	if da != 0 {
		db = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		bj = db
		goto bg
	}
	q = 0
	goto c
bh:
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	base.MemoryCopy(m, dc+bj<<1, O, bk)
	goto bi
}
func Fn5388(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.StepsLeft
	b := m.M
	var i, p, L, q, g, r int64
	var c, N, h, s, O, j, e, t, u, d, k, v, w, x, y, z int32
	var A, l, B, C, D, n, f, E, F, o, G, H, P, I, J int32
	var K float64
	i = base.I64_reinterpret_f64(l1)
	if 9218868437227405312 <= uint64(i&9223372036854775807) {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = N & 8
	K = float64(0)
	if base.B2i32(base.B2i32(h != 0) != base.F64_lt(l1, K))|base.F64_eq(l1, K) != 0 {
		goto a
	}
	s = base.I32_wrap_i64(int64(uint64(i)>>52)) & 2047
	if uint32(s) <= 1022 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(c) < 3 {
		goto e
	}
	j = O
f:
	if j != 0 {
		goto g
	}
	e = 4
h:
	t = c - 1
	u = *(*int32)(unsafe.Add(b, uint32(e+t<<2)))
	d = base.I32_clz(u)
	k = c<<5 - d
	v = (s - 1022) & 65535
	if k < v {
		goto i
	}
	if uint32(v) < uint32(k) {
		goto a
	}
	x = 32
	p = base.I64_extend_i32_u(u) << (uint(base.I64_extend_i32_u(d+x)) % 64)
	y = 0
	z = x - d
	if uint32(k) <= uint32(z) {
		n = y
		f = t
		g = p
		goto c
	}
	if c == 1 {
		goto j
	}
	A = 2
	l = c - A
	L = int64(*(*uint32)(unsafe.Add(b, uint32(e+l<<(uint(A)%32)))))
	q = L<<(uint(base.I64_extend_i32_u(d))%64) | p
	B = 0
	if base.B2i32(l == B)|base.B2i32(d == B) != 0 {
		n = y
		f = l
		g = q
		goto c
	}
	C = c - 3
	D = *(*int32)(unsafe.Add(b, uint32(e+C<<2)))
	n = base.B2i32(D<<(uint(d)%32) != 0)
	f = C
	g = int64(uint64(base.I64_extend_i32_u(D))>>(uint(base.I64_extend_i32_u(z))%64)) | q
c:
	r = i<<11 | int64(-9223372036854775807-1)
	if uint64(g) < uint64(r) {
		goto k
	}
	if n|base.B2i32(uint64(r) < uint64(g)) != 0 {
		goto a
	}
	F = 1
	o = f<<2 + e - 4
	G = f + F
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 1
	if H == 0 {
		goto m
	}
	if base.B2i32(uint32(f-F) < uint32(c)) == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(b, uint32(o)))
	if P == 0 {
		o = o - 4
		G = H
		goto l
	}
a:
	if h != 0 {
		goto o
	}
	J = 1
p:
	m.StepsLeft = a
	return J
b:
	if base.F64_gt(l1, float64(0)) != 0 {
		goto q
	}
	I = 1
r:
	m.StepsLeft = a
	return I
d:
	if base.F64_eq(l1, float64(0)) == 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
e:
	j = l0 + 8
	goto f
g:
	e = j
	goto h
i:
	if h != 0 {
		goto s
	}
	w = -1
t:
	m.StepsLeft = a
	return w
s:
	w = 1
	goto t
n:
	*(*int32)(unsafe.Add(b, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(b, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if h != 0 {
		goto u
	}
	E = -1
v:
	m.StepsLeft = a
	return E
u:
	E = 1
	goto v
m:
	m.StepsLeft = a
	return 0
q:
	I = -1
	goto r
o:
	J = -1
	goto p
}
func Fn5431(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, c, d, D, E, F, q, G, j, k, r, e, f, H, I int32
	var J, s, K, l, L, N, t, u, v, g, n, O, w, x, P, Q int32
	var y, z, A, h, o, R, B, C int32
	_, _ = F, J
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		c = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = 0
			if d != 0 {
				D = *(*int32)(unsafe.Add(a, uint32(d)))
				E = *(*int32)(unsafe.Add(a, uint32(D)))
				m.StepsLeft = b - 1
				F = m.T0[E].(func(*base.Module, int32) int32)(m, d)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn1062(m, d)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			q = c + 4
			if uint32(q) < uint32(i+p<<2) {
				c = q
				continue
			}
			break
			break
		}
		G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		j = G
	} else {
		j = i
	}
	if j != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r != 0 {
		e = k
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			if f != 0 {
				H = *(*int32)(unsafe.Add(a, uint32(f)))
				I = *(*int32)(unsafe.Add(a, uint32(H)))
				m.StepsLeft = b - 1
				J = m.T0[I].(func(*base.Module, int32) int32)(m, f)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			s = e + 4
			if uint32(s) < uint32(k+r<<2) {
				e = s
				continue
			}
			break
			break
		}
		K = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = K
	} else {
		l = k
	}
	if l != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, l)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 4 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4
		u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if u == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l1)))
			g = v
			n = 4
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				O = *(*int32)(unsafe.Add(a, uint32(g)))
				*(*int32)(unsafe.Add(a, uint32(g))) = 0
				*(*int32)(unsafe.Add(a, uint32(n))) = O
				w = 4
				x = g + w
				if uint32(x) < uint32(v+u<<2) {
					g = x
					n = n + w
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = t
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l1))) = 4
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y == 4 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 4
		z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if z == 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			h = A
			o = 4
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				R = *(*int32)(unsafe.Add(a, uint32(h)))
				*(*int32)(unsafe.Add(a, uint32(h))) = 0
				*(*int32)(unsafe.Add(a, uint32(o))) = R
				B = 4
				C = h + B
				if uint32(C) < uint32(A+z<<2) {
					h = C
					o = o + B
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 4
	}
	m.StepsLeft = b
	return
}
func Fn5433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Q, d, y, R, S, z, T, U, c, l, V, W, X, j, Y int32
	var Z, A, aa, ab, B, n, C, ac, ad, D, ae, af, E, ag, o, ah int32
	var ai, aj, ak, p, q, r, s, al, F, am, G, an, ao, ap, aq, t int32
	var ar, as, u, H, I, at, k, v, J, au, av, aw, w, ax, ay, e int32
	var az, aA, aB, K, f, g, L, aC, N, aD, x, h, aE, aF int32
	var O, P int64
	i = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	y = 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + y
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	m.StepsLeft = b - 1
	S = Fn6852(m, l0, l2, 1, d+y)
	a = m.M
	b = m.StepsLeft
	if S == i {
		h = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if T&64 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(z+32)))
	an = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if an != 0 {
		t = G
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn6760(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		h = i
		goto c
	}
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	t = aq
h:
	if t == 0 {
		h = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)+52))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(as)+30)))
	if uint32(u) <= 16 {
		goto j
	}
	k = 25
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	au = *(*int32)(unsafe.Add(a, uint32(J)+72))
	av = *(*int32)(unsafe.Add(a, uint32(au+56)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if v == aw {
		goto d
	}
	w = k & 255
	if base.B2i32(28 <= uint32(w))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(w)%32))&1 == 0) != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[79])))
	m.StepsLeft = b - 1
	ay = Fn5881(m, l0, 25377512, J, v, ax, 0)
	a = m.M
	b = m.StepsLeft
	h = ay
c:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	m.G0 = d + 16
	m.StepsLeft = b
	return h
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
g:
	U = m.G0
	c = U - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	j = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+792))
	*(*int32)(unsafe.Add(a, uint32(j)+792)) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = j
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = Z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if aa&8 != 0 {
		goto m
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	p = ab
	q = l0 + 24
	r = 0
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l
	if l != 0 {
		goto o
	}
	F = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = F
	if s != 0 {
		goto q
	}
r:
	m.G0 = c + 48
	if r != 0 {
		goto i
	}
	h = i
	goto c
s:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
t:
	B = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	n = base.I32_wrap_i64(O)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if n == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5688(m, c+32, ac, n)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ad == 0 {
		goto s
	}
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+376))
	af = *(*int32)(unsafe.Add(a, uint32(D)+372))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	E = Fn3242(m, ae, l0, af+8, c, l1)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(ag+32)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+41)))
	if ah&236 != 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = ai | 16384
f:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = ak
	q = aj
	r = E
	goto e
m:
	O = *(*int64)(unsafe.Add(a, uint32(A+48)))
	if O&-4294967296 == -489626271744 {
		goto t
	}
	goto n
u:
	p = C
	q = B
	r = 0
	goto e
o:
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = al
	goto p
q:
	am = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = am - 1
	goto r
j:
	H = 4
	if uint32(u) <= uint32(H) {
		goto v
	}
	I = u
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[8]))))
	k = at
	goto k
v:
	I = H
	goto w
d:
	switch k&255 - 2 {
	case 0:
		e = 0
		goto a
	default:
	case 3:
		goto x
	case 7:
		goto y
	case 11:
		goto z
	case 15:
		goto A
	case 19:
		goto B
	case 23:
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
a:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+56)))
	K = *(*int32)(unsafe.Add(a, uint32(aB+e<<2)+876))
	if K != 0 {
		h = K
		goto c
	}
	switch k&255 - 2 {
	case 0:
		f = 876
		g = 0
		goto b
	default:
	case 3:
		goto D
	case 7:
		goto E
	case 11:
		goto F
	case 15:
		goto G
	case 19:
		goto H
	case 23:
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
x:
	e = 1
	goto a
C:
	e = 6
	goto a
B:
	e = 5
	goto a
A:
	e = 4
	goto a
z:
	e = 3
	goto a
y:
	e = 2
	goto a
J:
	h = x
	goto c
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(L)+72))
	N = *(*int32)(unsafe.Add(a, uint32(aC+56)))
	aD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	x = Fn5881(m, l0, 25377512, L, aD, g, 0)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto K
	}
L:
	goto J
I:
	f = 900
	g = 16
	goto b
H:
	f = 896
	g = 12
	goto b
G:
	f = 892
	g = 8
	goto b
F:
	f = 888
	g = 6
	goto b
E:
	f = 884
	g = 4
	goto b
D:
	f = 880
	g = 2
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(N+f))) = x
	goto L
}
func Fn5440(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Y, g, e, f, Z, h, o, aa, A, B, d, c, i, C, p, D int32
	var E, ab, ac, q, r, ad, ae, af, F, G, ag, j, s, t, ah, u int32
	var v, H, k, I, J, K, ai, l, w, aj, L, N, O, P, x, Q int32
	var y, R, S, n, T, ak, U, V, z, al, W, X int32
	Y = m.G0
	g = Y - 32
	m.G0 = g
	if l2 == 0 {
		goto c
	}
	e = l1
	f = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e+h))))
	if base.B2i32(94 < uint32((o-32)&255))|base.B2i32(o == 92) != 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if o == aa {
		goto d
	}
	A = h + 1
	if f != A {
		h = A
		goto g
	}
	d = f
h:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	C = d + 1
	p = *(*int32)(unsafe.Add(b, uint32(c)+20))
	D = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if uint32(p-D) < uint32(C) {
		goto i
	}
	j = i
	s = D
j:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = d + s
	if j == 0 {
		goto a
	}
	t = j + s
	if base.B2i32(uint32(e) < uint32(i))|base.B2i32(uint32(p+i) <= uint32(e)) == 0 {
		goto k
	}
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, t, e, d)
b:
	ah = 0
	*(*uint8)(unsafe.Add(b, uint32(t+d))) = uint8(ah)
a:
	u = e + d
	v = f - d
l:
	if v == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if k == 0 {
		goto e
	}
	I = 25455824
	J = 19
	K = k & 255
	ai = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	if base.B2i32(K == ai)|0 == 0 {
		goto m
	}
	Q = I
	y = J
n:
	if y == 0 {
		goto o
	}
	R = Q
	S = y
p:
	n = R
	T = S
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if k&255 == ak {
		goto r
	}
	U = 1
	V = T - U
	if V != 0 {
		n = n + U
		T = V
		goto q
	}
o:
	z = 0
s:
	if z == 0 {
		goto e
	}
	al = int32(*(*int8)(unsafe.Add(b, uint32(z)+1)))
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = al
	m.StepsLeft = a - 1
	Fn5445(m, H, 8534728, g+16)
	b = m.M
	a = m.StepsLeft
t:
	W = 1
	X = v - W
	if X != 0 {
		e = u + W
		f = X
		goto f
	}
c:
	m.G0 = g + 32
	m.StepsLeft = a
	return
d:
	if h == 0 {
		u = e
		v = f
		goto l
	}
	if uint32(h) < uint32(f) {
		goto u
	}
	B = f
v:
	d = B
	goto h
u:
	B = h
	goto v
i:
	E = p
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	q = E << 1
	m.StepsLeft = a - 1
	r = Fn1064(m, ac, q)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = r
	af = 0
	*(*uint8)(unsafe.Add(b, uint32(r+q-1))) = uint8(af)
	F = *(*int32)(unsafe.Add(b, uint32(c)+20))
	G = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if uint32(F-G) < uint32(C) {
		E = F
		goto w
	}
	ag = *(*int32)(unsafe.Add(b, uint32(c)+16))
	j = ag
	s = G
	goto j
x:
	ad = *(*int32)(unsafe.Add(b, uint32(c)))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+44))
	m.StepsLeft = a - 1
	m.T0[ae].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
k:
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, t, j+(e-i), d)
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(g))) = k
	m.StepsLeft = a - 1
	Fn5445(m, H, 8541764, g)
	b = m.M
	a = m.StepsLeft
	goto t
m:
	l = I
	w = J
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l)))
	L = aj ^ K*16843009
	N = -2139062144
	if (16843008-L|L)&N != N {
		R = l
		S = w
		goto p
	}
	O = 4
	P = l + O
	x = w - O
	if 3 < uint32(x) {
		l = P
		w = x
		goto y
	}
	Q = P
	y = x
	goto n
r:
	z = n
	goto s
}
func Fn5829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, G, u, h, H, d, i, v, I, j, k, n, J, o, K, c int32
	var L, N, O, P, Q, R, S, T, w, U, x, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, e, p, ah, ai, q, y, aj, ak, al int32
	var am, an, r, z, A, s, B, C int32
	var ao, D, E, F, t, ap, f, g int64
	l = 0
	G = m.G0
	u = 16
	h = G - u
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2 + u
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(base.B2i32(ao == -506806140923))
	H = m.G0
	d = H - 32
	m.G0 = d
	i = h + 4
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622604
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int64)(unsafe.Add(a, uint32(I)))
	if D&-4294967296 != -541165879296 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	if v != 1 {
		goto g
	}
	r = l
	z = l
	A = l
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	m.StepsLeft = b - 1
	Fn11038(m, l0, base.I32_wrap_i64(D), d, 3)
	a = m.M
	b = m.StepsLeft
	s = r
i:
	if s != 0 {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if B != 0 {
		goto l
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C != 0 {
		goto n
	}
o:
	m.G0 = d + 32
	goto e
g:
	j = d + 16
	k = 2
	n = 8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	o = J + n
	E = *(*int64)(unsafe.Add(a, uint32(o)))
	F = E & -4294967296
	if F != -541165879296 {
		goto q
	}
	K = m.G0
	c = K - 16
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(o)))
	if t&-4294967296 == -498216206336 {
		goto r
	}
	f = t
s:
	g = f & -4294967296
	if g != -541165879296 {
		goto t
	}
	m.StepsLeft = b - 1
	Q = Fn1778(m, l0, base.I32_wrap_i64(f), 0)
	a = m.M
	b = m.StepsLeft
	e = Q
a:
	m.G0 = c + 16
	p = e
u:
	if p == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn5450(m, l0, p, 0)
	a = m.M
	b = m.StepsLeft
	q = ah
v:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	if y != 0 {
		goto w
	}
x:
	if q == 0 {
		goto b
	}
	if 2 < uint32(k-1) {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if base.B2i32(uint32(aj) <= uint32(k)) == 0 {
		j = j + 4
		k = k + 1
		n = n + 8
		goto p
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	r = an
	z = am
	A = al
	goto h
z:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = ak
	goto i
b:
	goto z
A:
	m.StepsLeft = b - 1
	ai = Fn6416(m, l0, 1, o, 25355324)
	a = m.M
	b = m.StepsLeft
	q = ai
	goto v
q:
	if F != -489626271744 {
		goto A
	}
	p = base.I32_wrap_i64(E)
	goto u
B:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[68])))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+1300))
	e = ag
	goto a
C:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	e = 0
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	m.StepsLeft = b - 1
	N = Fn6869(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto C
	}
	ap = *(*int64)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	f = ap
	goto s
D:
	if uint64(f) <= 18446743528248705023 {
		goto E
	}
	if g <= -493921239041 {
		goto F
	}
	if g != -493921239040 {
		goto G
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
	e = W
	goto a
t:
	if g != -489626271744 {
		goto D
	}
	e = base.I32_wrap_i64(f)
	goto a
E:
	m.StepsLeft = b - 1
	R = Fn1790(m, l0, base.F64_reinterpret_i64(f), 10)
	a = m.M
	b = m.StepsLeft
	e = R
	goto a
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+2112))
	e = ab
	goto a
F:
	if g == -532575944704 {
		goto B
	}
	if g != -515396075520 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[68])))
	if base.I32_wrap_i64(f) != 0 {
		goto H
	}
	w = 544
I:
	U = *(*int32)(unsafe.Add(a, uint32(T+w)))
	e = U
	goto a
H:
	w = 1876
	goto I
G:
	if g != -485331304448 {
		goto c
	}
	x = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, x)
	a = m.M
	b = m.StepsLeft
	e = x
	goto a
w:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto x
j:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn5899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, w, i, x, S, T, d, U, j, k, V, W, X, y int32
	var z, f, h, Y, l, Z, aa, ab, ac, ad, ae, af, ag, ah, A, ai int32
	var aj, n, o, B, ak, C, D, al, am, E, e, an, c, F, G, ao int32
	var ap, aq, ar, as, at, au, H, I, J, av, p, aw, q, K, r, ax int32
	var s, L, ay, g, t, az, aA, aB, u, aC int32
	var N, O, v, aD int64
	if 1 < uint32(l3) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if P != 0 {
		goto b
	}
	if l3 == 1 {
		goto f
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = R - 16
	i = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(T+5))))
	if i == d {
		goto b
	}
	if uint32(d) < uint32(i) {
		goto h
	}
	n = w
	o = x
i:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	C = int32(uint32(ak)>>6) & 31
	if uint32(d) <= uint32(C) {
		e = 0
		goto c
	}
	D = d - C
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 25358736 {
		goto j
	}
k:
	E = 3
	e = int32(uint32(int32(1)<<(uint(0-base.I32_clz(D<<(uint(E)%32)+15))%32))>>(uint(E)%32)) - 2
c:
	if uint32(e) < uint32(B) {
		goto l
	}
	u = n
m:
	aD = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if aD == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = 16777215
b:
	m.StepsLeft = b
	return
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+44)))
	if Q&16 == 0 {
		goto b
	}
	goto g
h:
	U = m.G1
	j = d << 3
	k = d
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	y = int32(uint32(X)>>6) & 31
	if uint32(k) < uint32(y) {
		goto q
	}
	z = V - y<<3
r:
	N = *(*int64)(unsafe.Add(a, uint32(z+j)))
	if uint64(N) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(N)
	h = f & -1048576
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+32))
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if Z == 0 {
		goto a
	}
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(aa)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if ab == 1 {
		goto s
	}
t:
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[67])))
	m.StepsLeft = b - 1
	Fn3508(m, af, f, ah)
	a = m.M
	b = m.StepsLeft
a:
	A = k + 1
	if i != A {
		j = j + 8
		k = A
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = aj - 16
	o = ai
	goto i
q:
	z = l0 + 16
	goto r
s:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if ad != ae {
		goto a
	}
	goto t
j:
	if uint32(D) < 7 {
		e = 6
		goto c
	}
	goto k
l:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = an - 16
	O = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint64(O) {
		goto u
	}
	v = 0
v:
	if e|base.B2i32(v != 0) == 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	H = 3
	I = 16
	m.StepsLeft = b - 1
	J = Fn3686(m, at, au, l0, c, B<<(uint(H)%32)+I, e<<(uint(H)%32)+I)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto x
	}
	g = J
y:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	t = g + 16
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = aB - 16
	goto m
z:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az&-1048576)+32))
	m.StepsLeft = b - 1
	Fn3416(m, aA+996, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25516624
	goto e
u:
	v = O & 4294967295
	goto v
w:
	if c&1048575 == 0 {
		goto z
	}
	F = 25516624
	G = c & -1048576
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ao != 2 {
		t = F
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap&-1048576)+32))
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(c)>>17)&4)+192))))
	if int32(uint32(ar)>>(uint(int32(uint32(c)>>14))%32))&1 != 0 {
		t = F
		goto d
	}
	m.StepsLeft = b - 1
	Fn3417(m, aq+996, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25516624
	goto e
x:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if 2 <= av {
		goto A
	}
B:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = ay - 16
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	p = l1 + 1104
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if p == aw {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	r = l1 + 1128
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if r == ax {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = q + 3936
	K = *(*int32)(unsafe.Add(a, uint32(q)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = K
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+3940)) = p
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = s + 3816
	L = *(*int32)(unsafe.Add(a, uint32(s)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = L
	*(*int32)(unsafe.Add(a, uint32(L))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+3820)) = r
	goto F
n:
	aC = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	goto o
}
func Fn6408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bk, c, s, ac, ad, G, ae, af, ag, ah, ai, bl, aj, ak, bm int32
	var al, bn, H, I, am, an, ao, bo, t, bp, g, J, bq, br, bs, bt int32
	var bu, ap, u, aq, bv, bw, ar, as, at, bx, au, by, bz, bA, av, aw int32
	var ax, K, bB, ay, bC, az, L, aA, aB, bD, d, bE, i, v, bF, j int32
	var z, bG, aC, aD, N, bH, aE, aF, bI, aG, aH, O, bJ, aI, aJ, P int32
	var A, aK, Q, bK, bL, bM, bN, aL, bO, bP, bQ, aM, bR, e, bS, k int32
	var w, bT, l, B, bU, aN, aO, R, bV, aP, aQ, bW, aR, aS, S, bX int32
	var aT, aU, T, C, aV, U, bY, bZ, b0, b1, aW, b2, b3, aX, b4, f int32
	var b5, n, x, b6, o, D, b7, aY, aZ, V, b8, a0, a1, b9, a2, a3 int32
	var W, ca, a4, a5, X, E, a6, Y, cb, cc, cd, ce, a7, cf, p, a8 int32
	var cg, q, a9, F, Z, ch, ba, bb, aa, bc, bd, ab, be, y, ci, bf int32
	var cj, ck, bg, cl, r, cm, cn, co, cp, bh, bi, bj int32
	var cq, cr int64
	h = 0
	bk = m.G0
	c = bk - 48
	m.G0 = c
	m.StepsLeft = b - 1
	s = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	if uint32(s) <= 2 {
		goto m
	}
	if uint32(s) < 1073741823 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bl + aj
	ak = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, ak)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bm - aj
	I = ak
n:
	am = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	if I != 0 {
		goto o
	}
	bh = an
	bi = am
	bj = h
p:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh
	m.G0 = c + 48
	m.StepsLeft = b
	return bj
d:
	I = H
	goto n
a:
	m.StepsLeft = b - 1
	bn = Fn5977(m, l0, l1, s, h)
	a = m.M
	b = m.StepsLeft
	H = bn
	goto d
q:
	al = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[82])))
	if al != 0 {
		H = al
		goto d
	}
	goto a
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if s == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[83])))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s == 1 {
		goto r
	}
	if base.I32_extend8_s(G) < 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[84]))))
	if ae == 255 {
		goto a
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if af < 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[84]))))
	if ag == 255 {
		goto a
	}
	ah = ad + ae<<8 + ag<<2
s:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == 0 {
		goto a
	}
	H = ai
	goto d
r:
	ah = ad + G<<2 + 16384
	goto s
o:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ao
	bo = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	t = c + 32
	bp = m.G0
	g = bp - 16
	m.G0 = g
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	if J == ao {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = *(*int32)(unsafe.Add(a, uint32(br+56)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if J != bt {
		goto h
	}
	m.StepsLeft = b - 1
	bu = Fn5435(m, l0, t)
	a = m.M
	b = m.StepsLeft
	K = bu
t:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bB
	if K == 0 {
		r = h
		goto b
	}
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cq | -489626271744
	ay = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bC
	az = 16
	L = c + az
	aA = 8523187
	aB = c + 40
	bD = m.G0
	d = bD - az
	m.G0 = d
	m.StepsLeft = b - 1
	bE = Fn1018(m, aA)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	i = Fn6707(m, l0, aA, bE, d)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v&512 == 0 {
		Q = i
		goto i
	}
	if v&2048 != 0 {
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v&64 != 0 {
		goto w
	}
	j = bF
x:
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v&1024 != 0 {
		goto y
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aG = (bI + 208) & 255
	if uint32(z) < 2 {
		A = aG
		goto e
	}
	aH = aG
	O = j + 2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	aI = aH*10 + (bJ+208)&255
	aJ = O + 2
	if uint32(aJ) < uint32(j+z<<1) {
		aH = aI
		O = aJ
		goto z
	}
	P = aI
A:
	if P < 0 {
		Q = i
		goto i
	}
	A = P
e:
	aK = 1
	Q = A<<(uint(aK)%32) | aK
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 48
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bK
	m.StepsLeft = b - 1
	bL = Fn6838(m, l0, L, d+8, aB, 1)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	aL = bL
B:
	m.G0 = d + 16
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if aL == 0 {
		r = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bQ
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cr | -498216206336
	aM = 8428180
	bR = m.G0
	e = bR - 16
	m.G0 = e
	m.StepsLeft = b - 1
	bS = Fn1018(m, aM)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	k = Fn6707(m, l0, aM, bS, e)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w&512 == 0 {
		U = k
		goto j
	}
	if w&2048 != 0 {
		goto D
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if w&64 != 0 {
		goto E
	}
	l = bT
F:
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if w&1024 != 0 {
		goto G
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	aR = (bW + 208) & 255
	if uint32(B) < 2 {
		C = aR
		goto f
	}
	aS = aR
	S = l + 2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aT = aS*10 + (bX+208)&255
	aU = S + 2
	if uint32(aU) < uint32(l+B<<1) {
		aS = aT
		S = aU
		goto H
	}
	T = aT
I:
	if T < 0 {
		U = k
		goto j
	}
	C = T
f:
	aV = 1
	U = C<<(uint(aV)%32) | aV
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 48
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bY
	m.StepsLeft = b - 1
	bZ = Fn6838(m, l0, L, e+8, aB, 1)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	aW = bZ
J:
	m.G0 = e + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	if aW == 0 {
		r = h
		goto b
	}
	aX = 8536946
	b4 = m.G0
	f = b4 - 16
	m.G0 = f
	m.StepsLeft = b - 1
	b5 = Fn1018(m, aX)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	n = Fn6707(m, l0, aX, b5, f)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto K
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x&512 == 0 {
		Y = n
		goto k
	}
	if x&2048 != 0 {
		goto L
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if x&64 != 0 {
		goto M
	}
	o = b6
N:
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if x&1024 != 0 {
		goto O
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	a2 = (b9 + 208) & 255
	if uint32(D) < 2 {
		E = a2
		goto g
	}
	a3 = a2
	W = o + 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	a4 = a3*10 + (ca+208)&255
	a5 = W + 2
	if uint32(a5) < uint32(o+D<<1) {
		a3 = a4
		W = a5
		goto P
	}
	X = a4
Q:
	if X < 0 {
		Y = n
		goto k
	}
	E = X
g:
	a6 = 1
	Y = E<<(uint(a6)%32) | a6
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 48
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cb
	m.StepsLeft = b - 1
	cc = Fn6838(m, l0, L, f+8, l3, 1)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	a7 = cc
R:
	m.G0 = f + 16
	if a7 == 0 {
		r = h
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(cf)+748))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if a8 == cg {
		goto S
	}
	bf = a8
T:
	cj = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cj+bf<<2))) = ck
	bg = 1
	cl = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cl + bg
	r = bg
b:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bh = cp
	bi = co
	bj = r
	goto p
U:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ap == 45 {
		goto V
	}
	u = ap
W:
	if base.B2i32(28 <= uint32(u))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(u)%32))&1 == 0) != 0 {
		goto U
	}
	aq = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[79])))
	m.StepsLeft = b - 1
	ar = Fn5881(m, l0, 25377512, bv, J, bw, aq)
	a = m.M
	b = m.StepsLeft
	as = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ar
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	if ar != 0 {
		goto X
	}
	av = aq
	aw = at
	ax = as
Y:
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	K = av
	goto t
V:
	u = 2
	goto W
X:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	au = 0
	m.StepsLeft = b - 1
	by = Fn1633(m, l0, u, base.B2i32(bx != au), g+12, au)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = by
	aw = bA
	ax = bz
	goto Y
u:
	aL = 0
	goto B
v:
	A = int32(uint32(v) >> 16)
	goto e
w:
	j = i + 8
	goto x
y:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aC = (bG - 48) & 255
	if uint32(z) < 2 {
		A = aC
		goto e
	}
	aD = aC
	N = j + 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aE = aD*10 + (bH-48)&255
	aF = N + 1
	if uint32(aF) < uint32(j+z) {
		aD = aE
		N = aF
		goto Z
	}
	P = aE
	goto A
C:
	aW = 0
	goto J
D:
	C = int32(uint32(w) >> 16)
	goto f
E:
	l = k + 8
	goto F
G:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aN = (bU - 48) & 255
	if uint32(B) < 2 {
		C = aN
		goto f
	}
	aO = aN
	R = l + 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aP = aO*10 + (bV-48)&255
	aQ = R + 1
	if uint32(aQ) < uint32(l+B) {
		aO = aP
		R = aQ
		goto aa
	}
	T = aP
	goto I
K:
	a7 = 0
	goto R
L:
	E = int32(uint32(x) >> 16)
	goto g
M:
	o = n + 8
	goto N
O:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aY = (b7 - 48) & 255
	if uint32(D) < 2 {
		E = aY
		goto g
	}
	aZ = aY
	V = o + 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	a0 = aZ*10 + (b8-48)&255
	a1 = V + 1
	if uint32(a1) < uint32(o+D) {
		aZ = a0
		V = a1
		goto ab
	}
	X = a0
	goto Q
ac:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	r = h
	goto b
S:
	q = p + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a9 != 4 {
		goto ad
	}
	m.StepsLeft = b - 1
	Z = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto ae
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ba = ch << 2
	if ba != 0 {
		goto af
	}
ag:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	y = bb
c:
	if y == 0 {
		goto ac
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bf = ci
	goto T
l:
	m.StepsLeft = b - 1
	be = Fn1064(m, a9, ab<<2)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	y = 1
	goto c
ai:
	aa = 1
	bc = 3
	bd = F << (uint(bc) % 32)
	ab = F<<(uint(aa)%32) | base.B2i32(uint32(bc) < uint32(aa<<(uint(0-base.I32_clz(bd-aa))%32)-bd))
	goto l
ad:
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if F == 0 {
		ab = 1
		goto l
	}
	if uint32(F) <= 268435455 {
		goto ai
	}
	y = 0
	goto c
ae:
	y = 0
	goto c
af:
	base.MemoryCopy(m, Z, int32(4), ba)
	goto ag
ah:
	y = 0
	goto c
}
func Fn6442(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, af, h, w, i, d, ag, x, y, g, ah, z, ai, aj, ak, al int32
	var am, A, an, B, C, D, ao, ap, E, aq, F, G, j, k, ar, e int32
	var as, H, l, I, J, K, n, at, au, L, av, aw, N, ax, ay, az int32
	var aA, O, o, aB, aC, aD, P, c, p, aE, Q, aF, R, q, aG, aH int32
	var S, T, aI, aJ, U, aK, V, W, aL, aM, r, aN, f, aO, X, s int32
	var Y, Z, aa, t, aP, aQ, ab, aR, aS, ac, aT, aU, aV, aW, ad, u int32
	var aX, aY, aZ, ae int32
	_, _ = aB, aX
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if v == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	h = af
	w = v << 2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if d != 0 {
		goto g
	}
h:
	x = 4
	y = w - x
	if y != 0 {
		h = h + x
		w = y
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8608364
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = d & -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if ai != 0 {
		goto j
	}
	A = g - -64
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(d)>>6)&16380-256)))))
	B = int32(uint32(d) >> 3)
	if int32(uint32(an)>>(uint(B)%32))&1 != 0 {
		goto a
	}
	C = 1
	D = B&131071 + C
	ao = 0
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(ap)>>(uint(D)%32))&C == ao {
		goto a
	}
	E = 7
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	F = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[67])))
	if uint32(E) <= uint32(F) {
		goto k
	}
	G = F
l:
	j = G | d
	k = 0
	ar = m.G0
	e = ar - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(k)
	as = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(as+172)))
	if H != 0 {
		goto m
	}
	K = k
n:
	n = j & -1048576
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if at == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(j&-8-8)))
	L = au & -4
p:
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if aw != 1 {
		goto q
	}
	O = K
r:
	if O == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o == 0 {
		goto c
	}
	aB = 8
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	aD = aC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+8)), uint32(aD))
c:
	m.G0 = e + 16
a:
	c = *(*int32)(unsafe.Add(a, uint32(i)+72))
	p = c & -1048576
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if aE != 0 {
		goto b
	}
	Q = p - -64
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(c)>>6)&16380-256)))))
	R = int32(uint32(c) >> 3)
	if int32(uint32(aF)>>(uint(R)%32))&1 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if aG != 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aK == 1 {
		goto b
	}
	V = 1
	W = R&131071 + V
	aL = 0
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(aM)>>(uint(W)%32))&V == aL {
		goto b
	}
	r = 0
	aN = m.G0
	f = aN - 16
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(r)
	aO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aO+172)))
	if X != 0 {
		goto t
	}
	aa = r
u:
	t = c & -1048576
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c&-8-8)))
	ab = aQ & -4
w:
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aS != 1 {
		goto x
	}
	ad = aa
y:
	if ad == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if u == 0 {
		goto d
	}
	aX = 8
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	aZ = aY - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+8)), uint32(aZ))
d:
	m.G0 = f + 16
b:
	m.StepsLeft = b
	return c
g:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+839)))
	if ag&1 == 0 {
		goto i
	}
	goto h
j:
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(aj)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[67])))
	m.StepsLeft = b - 1
	Fn3508(m, ak, d, am)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	G = E
	goto l
m:
	l = *(*int32)(unsafe.Add(a, uint32(H)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	if l != 0 {
		goto z
	}
A:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(J)
	K = J
	goto n
z:
	I = 0
	m.StepsLeft = b - 1
	Fn1154(m, l, 8495374, I, e+8, 31, I)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	P = 0
	m.StepsLeft = b - 1
	Fn10874(m, P, P)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	L = n + 32
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(N)+3444))
	if ax == 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(N)+3440))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	Fn3524(m, az, j)
	a = m.M
	b = m.StepsLeft
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	O = aA
	goto r
s:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	S = 7
	T = c & S
	if T == S {
		goto C
	}
	U = T
D:
	m.StepsLeft = b - 1
	Fn3508(m, aH, c&-8, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return c
C:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[67])))
	U = aJ
	goto D
t:
	s = *(*int32)(unsafe.Add(a, uint32(X)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	if s != 0 {
		goto E
	}
F:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(Z)
	aa = Z
	goto u
E:
	Y = 0
	m.StepsLeft = b - 1
	Fn1154(m, s, 8495374, Y, f+8, 31, Y)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	ae = 0
	m.StepsLeft = b - 1
	Fn10874(m, ae, ae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ab = t + 32
	goto w
x:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+3444))
	if aT == 0 {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+3440))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.StepsLeft = b - 1
	Fn3524(m, aV, c)
	a = m.M
	b = m.StepsLeft
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	ad = aW
	goto y
}
func Fn6500(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bD, c, bE, bF, bG, f, bH, ao, k, ap, aq, bI, bJ, bK, ar int32
	var bL, bM, bN, bO, as, J, bP, l, at, au, v, av, w, K, aw, ax int32
	var L, bQ, ay, az, aA, aB, x, N, O, bR, aC, aD, aE, aF, n, P int32
	var Q, aG, aH, aI, bS, aJ, y, R, z, A, aK, d, o, aL, aM, bT int32
	var bU, bV, aN, bW, bX, bY, bZ, aO, S, b0, p, aP, aQ, B, aR, C int32
	var T, aS, aT, U, b1, aU, aV, aW, aX, D, V, W, b2, aY, aZ, a0 int32
	var a1, q, X, b3, Y, b4, a2, a3, a4, a5, a6, Z, a7, aa, a8, a9 int32
	var ab, ba, E, ac, e, r, bb, bc, b5, b6, b7, bd, b8, b9, ca, cb int32
	var be, ad, cc, s, bf, bg, F, bh, G, ae, bi, bj, af, cd, bk, bl int32
	var bm, bn, H, ag, ah, ce, bo, bp, bq, br, t, ai, cf, aj, cg, bs int32
	var bt, ak, bu, al, bv, i, j, ch, bw, I, ci, g, am, cj, ck, h int32
	var an, cl int32
	var bx, cm, by, bz, cn, bA, co, cp, bB, cq, bC, cr, cs int64
	u = 0
	bD = m.G0
	c = bD - 16
	m.G0 = c
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	f = *(*int32)(unsafe.Add(a, uint32(bG)+656))
	if f == u {
		I = u
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if bH == 0 {
		I = u
		goto e
	}
	ao = c + 8
	k = 0
	ap = l0 & -1048576
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == k {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	ar = bK & 3
u:
	if ar != 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+4)))
	if bM&16 == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(bN-8)))
	if 1 < uint64(bx) {
		by = bx
		goto i
	}
	P = 0
j:
	if P == 0 {
		I = u
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+136))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	if Q != 0 {
		goto v
	}
	aH = 0
w:
	aI = -2
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = bS * -1640531527
	if uint32(aJ) <= 1 {
		goto x
	}
	y = aJ & aI
y:
	R = int32(uint32(y) >> (uint(aG) % 32))
	z = Q + aH<<2 + R*24
	A = Q + R<<2
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK == 0 {
		i = A
		j = z
		goto a
	}
	if aK&-2 != y {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if d == l0 {
		i = A
		j = z
		goto a
	}
	if d == 0 {
		goto f
	}
	o = 0
	aL = d & -1048576
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == o {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aN = bV & 3
A:
	if aN != 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+4)))
	if bX&16 == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(bY-8)))
	if 1 < uint64(bz) {
		bA = bz
		goto l
	}
	X = 0
m:
	if X == 0 {
		goto f
	}
	co = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b3 = Fn1423(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		goto B
	}
	cp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if co == cp {
		i = A
		j = z
		goto a
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+136))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	a2 = 32 - b4
	if Y != 0 {
		goto C
	}
	a3 = 0
D:
	a4 = 2
	a5 = -1
	a6 = int32(int64(a5<<(uint(a2)%32)) ^ int64(a5))
	Z = a6 & (R + 1)
	a7 = Y + a3<<(uint(a4)%32) + Z*24
	aa = Y + Z<<(uint(a4)%32)
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a8 == 0 {
		i = aa
		j = a7
		goto a
	}
	a9 = Z
	ab = aa
	ba = a8
	E = a7
	ac = 2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba&-2 != y {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	if e == l0 {
		i = ab
		j = E
		goto a
	}
	if e == 0 {
		goto g
	}
	r = 0
	bb = e & -1048576
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == r {
		goto F
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e-8)))
	bd = b7 & 3
G:
	if bd != 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+4)))
	if b9&16 == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(ca-8)))
	if 1 < uint64(bB) {
		bC = bB
		goto o
	}
	ai = 0
p:
	if ai == 0 {
		goto g
	}
	cr = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	cf = Fn1423(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		goto H
	}
	cs = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cr == cs {
		i = ab
		j = E
		goto a
	}
g:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+136))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	if aj != 0 {
		goto I
	}
	bs = 0
J:
	bt = 2
	ak = (a9 + ac) & a6
	bu = aj + bs<<(uint(bt)%32) + ak*24
	al = aj + ak<<(uint(bt)%32)
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if bv != 0 {
		a9 = ak
		ab = al
		ba = bv
		E = bu
		ac = ac + 1
		goto E
	}
	i = al
	j = bu
a:
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(ch) {
		goto K
	}
	bw = 0
L:
	I = bw
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return I
H:
	ck = m.G0
	h = ck - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8524949
	an = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, an, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	cl = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, cl, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = an
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ci = m.G0
	g = ci - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8524949
	am = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, am, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	cj = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, cj, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = am
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = n
	goto j
i:
	*(*int64)(unsafe.Add(a, uint32(ao))) = by
	n = 1
	goto b
h:
	if aq != 0 {
		goto M
	}
	as = ap + 32
N:
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	bP = *(*int32)(unsafe.Add(a, uint32(J)+1724))
	if bP == 0 {
		goto O
	}
	l = *(*int32)(unsafe.Add(a, uint32(J)+1720))
	at = -2
	au = l0 * -480352335
	if uint32(au) <= 1 {
		goto P
	}
	v = au & at
Q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1712)))
	w = int32(uint32(v) >> (uint(av) % 32))
	K = *(*int32)(unsafe.Add(a, uint32(l+w<<2)))
	if K == 0 {
		n = k
		goto b
	}
	aw = 32 - av
	if l != 0 {
		goto R
	}
	ax = 0
S:
	L = l + ax<<2
	if v == K&-2 {
		goto T
	}
U:
	ay = -1
	az = int32(int64(ay<<(uint(aw)%32)) ^ int64(ay))
	aA = az & (w + 1)
	aB = *(*int32)(unsafe.Add(a, uint32(l+aA<<2)))
	if aB == 0 {
		n = k
		goto b
	}
	x = aA
	N = aB
	O = 2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == N&-2 {
		goto W
	}
X:
	aC = (x + O) & az
	aD = *(*int32)(unsafe.Add(a, uint32(l+aC<<2)))
	if aD != 0 {
		x = aC
		N = aD
		O = O + 1
		goto V
	}
	n = k
	goto b
t:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0&-4096)+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI<<2)+uint32(_consts[86])))
	ar = bJ
	goto u
M:
	bO = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	as = bO & -4
	goto N
O:
	P = 0
	goto j
P:
	v = at
	goto Q
R:
	ax = int32(1) << (uint(aw) % 32)
	goto S
q:
	if uint32(aF) < 2 {
		n = k
		goto b
	}
	cm = *(*int64)(unsafe.Add(a, uint32(L+aE<<4)+8))
	by = cm
	goto i
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(L+w<<4)))
	if bQ == l0 {
		aE = w
		aF = K
		goto q
	}
	goto U
W:
	bR = *(*int32)(unsafe.Add(a, uint32(L+x<<4)))
	if bR == l0 {
		aE = x
		aF = N
		goto q
	}
	goto X
v:
	aH = int32(1) << (uint(32-aG) % 32)
	goto w
x:
	y = aI
	goto y
c:
	X = q
	goto m
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = bA
	q = 1
	goto c
k:
	if aM != 0 {
		goto Y
	}
	aO = aL + 32
Z:
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+1724))
	if b0 == 0 {
		goto aa
	}
	p = *(*int32)(unsafe.Add(a, uint32(S)+1720))
	aP = -2
	aQ = d * -480352335
	if uint32(aQ) <= 1 {
		goto ab
	}
	B = aQ & aP
ac:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1712)))
	C = int32(uint32(B) >> (uint(aR) % 32))
	T = *(*int32)(unsafe.Add(a, uint32(p+C<<2)))
	if T == 0 {
		q = o
		goto c
	}
	aS = 32 - aR
	if p != 0 {
		goto ad
	}
	aT = 0
ae:
	U = p + aT<<2
	if B == T&-2 {
		goto af
	}
ag:
	aU = -1
	aV = int32(int64(aU<<(uint(aS)%32)) ^ int64(aU))
	aW = aV & (C + 1)
	aX = *(*int32)(unsafe.Add(a, uint32(p+aW<<2)))
	if aX == 0 {
		q = o
		goto c
	}
	D = aW
	V = aX
	W = 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == V&-2 {
		goto ai
	}
aj:
	aY = (D + W) & aV
	aZ = *(*int32)(unsafe.Add(a, uint32(p+aY<<2)))
	if aZ != 0 {
		D = aY
		V = aZ
		W = W + 1
		goto ah
	}
	q = o
	goto c
z:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT<<2)+uint32(_consts[86])))
	aN = bU
	goto A
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aO = bZ & -4
	goto Z
aa:
	X = 0
	goto m
ab:
	B = aP
	goto ac
ad:
	aT = int32(1) << (uint(aS) % 32)
	goto ae
r:
	if uint32(a1) < 2 {
		q = o
		goto c
	}
	cn = *(*int64)(unsafe.Add(a, uint32(U+a0<<4)+8))
	bA = cn
	goto l
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(U+C<<4)))
	if b1 == d {
		a0 = C
		a1 = T
		goto r
	}
	goto ag
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(U+D<<4)))
	if b2 == d {
		a0 = D
		a1 = V
		goto r
	}
	goto aj
C:
	a3 = int32(1) << (uint(a2) % 32)
	goto D
d:
	ai = t
	goto p
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = bC
	t = 1
	goto d
n:
	if bc != 0 {
		goto ak
	}
	be = bb + 32
al:
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+1724))
	if cc == 0 {
		goto am
	}
	s = *(*int32)(unsafe.Add(a, uint32(ad)+1720))
	bf = -2
	bg = e * -480352335
	if uint32(bg) <= 1 {
		goto an
	}
	F = bg & bf
ao:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1712)))
	G = int32(uint32(F) >> (uint(bh) % 32))
	ae = *(*int32)(unsafe.Add(a, uint32(s+G<<2)))
	if ae == 0 {
		t = r
		goto d
	}
	bi = 32 - bh
	if s != 0 {
		goto ap
	}
	bj = 0
aq:
	af = s + bj<<2
	if F == ae&-2 {
		goto ar
	}
as:
	bk = -1
	bl = int32(int64(bk<<(uint(bi)%32)) ^ int64(bk))
	bm = bl & (G + 1)
	bn = *(*int32)(unsafe.Add(a, uint32(s+bm<<2)))
	if bn == 0 {
		t = r
		goto d
	}
	H = bm
	ag = bn
	ah = 2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ag&-2 {
		goto au
	}
av:
	bo = (H + ah) & bl
	bp = *(*int32)(unsafe.Add(a, uint32(s+bo<<2)))
	if bp != 0 {
		H = bo
		ag = bp
		ah = ah + 1
		goto at
	}
	t = r
	goto d
F:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5<<2)+uint32(_consts[86])))
	bd = b6
	goto G
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(e-8)))
	be = cb & -4
	goto al
am:
	ai = 0
	goto p
an:
	F = bf
	goto ao
ap:
	bj = int32(1) << (uint(bi) % 32)
	goto aq
s:
	if uint32(br) < 2 {
		t = r
		goto d
	}
	cq = *(*int64)(unsafe.Add(a, uint32(af+bq<<4)+8))
	bC = cq
	goto o
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(af+G<<4)))
	if cd == e {
		bq = G
		br = ae
		goto s
	}
	goto as
au:
	ce = *(*int32)(unsafe.Add(a, uint32(af+H<<4)))
	if ce == e {
		bq = H
		br = ag
		goto s
	}
	goto av
I:
	bs = int32(1) << (uint(32-cg) % 32)
	goto J
K:
	bw = j + 8
	goto L
}
func Fn6523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, E, F, G int64
	var H, I, J float64
	var k, h, K, am, an, L, ao, N, g, ap, O, e, l, P, Q, i int32
	var q, aq, R, ar, S, as, at, T, au, U, s, t, u, V, W, X int32
	var Y, av, v, aw, Z, ax, ay, aa, w, x, y, ab, ac, ad, ae, r int32
	var n, o, p, af, j, az, aA, aB, aC, aD, z, ag, aE, A, ah, B int32
	var C, D, ai, aj, ak, al, c int32
	_ = aD
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	H = base.F64_reinterpret_i64(f)
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	E = -549755813889
	if base.B2i32(4294967296 <= uint64(f^d))&(base.B2i32(uint64(E) < uint64(d))|base.B2i32(uint64(E) < uint64(f))) == 0 {
		goto f
	}
	G = -536870912001
	if base.B2i32(uint64(G) < uint64(d))|base.B2i32(uint64(G) < uint64(f)) != 0 {
		c = 0
		goto a
	}
	if uint64(d) < 18446743528248705024 {
		goto g
	}
	I = base.F64_convert_i32_s(base.I32_wrap_i64(d))
h:
	if uint64(f) < 18446743528248705024 {
		goto i
	}
	J = base.F64_convert_i32_s(base.I32_wrap_i64(f))
j:
	c = base.F64_eq(I, J)
a:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(c)
	m.StepsLeft = b
	return 1
f:
	F = d & -4294967296
	if F == -489626271744 {
		goto k
	}
	if uint64(d) <= 18446743528248705023 {
		goto l
	}
	if F == -493921239040 {
		goto m
	}
	c = base.B2i32(d == f)
	goto a
k:
	k = base.I32_wrap_i64(d)
	h = base.I32_wrap_i64(f)
	if k == h {
		c = 1
		goto a
	}
	K = 0
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if am != an {
		c = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if L&8 != 0 {
		goto n
	}
o:
	if L&16 != 0 {
		g = k
		goto d
	}
	m.StepsLeft = b - 1
	N = Fn5955(m, k, l0)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		g = N
		goto d
	}
	m.StepsLeft = b
	return 0
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ao&8 != 0 {
		c = K
		goto a
	}
	goto o
d:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ap&16 != 0 {
		e = h
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn5955(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		e = O
		goto e
	}
	m.StepsLeft = b
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	P = 1024
	Q = l & P
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q&P == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q&64 != 0 {
		goto q
	}
	v = av
r:
	if Q != 0 {
		goto s
	}
	if i == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l&64 != 0 {
		goto u
	}
	aa = ay
v:
	w = aa
	x = i - 1
	y = v
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ad = base.B2i32(ab == ac)
	if ab != ac {
		r = ad
		goto c
	}
	ae = 1
	if x != 0 {
		w = w + 2
		x = x - ae
		y = y + ae
		goto w
	}
	r = ad
c:
	n = r
b:
	c = n
	goto a
p:
	if Q == 0 {
		goto x
	}
	if i == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l&64 != 0 {
		goto z
	}
	T = at
A:
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q&64 != 0 {
		goto B
	}
	U = au
C:
	s = U
	t = i - 1
	u = T
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	X = base.B2i32(V == W)
	if V != W {
		r = X
		goto c
	}
	Y = 1
	if t != 0 {
		s = s + 2
		t = t - Y
		u = u + Y
		goto D
	}
	r = X
	goto c
x:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q&64 != 0 {
		goto E
	}
	R = aq
F:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l&64 != 0 {
		goto G
	}
	S = ar
H:
	m.StepsLeft = b - 1
	as = Fn1011(m, R, S, i<<1)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(as == 0)
	goto b
E:
	R = g + 8
	goto F
G:
	S = e + 8
	goto H
y:
	n = 1
	goto b
z:
	T = e + 8
	goto A
B:
	U = g + 8
	goto C
q:
	v = g + 8
	goto r
s:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l&64 != 0 {
		goto I
	}
	Z = aw
J:
	m.StepsLeft = b - 1
	ax = Fn1011(m, v, Z, i)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(ax == 0)
	goto b
I:
	Z = e + 8
	goto J
t:
	n = 1
	goto b
u:
	aa = e + 8
	goto v
l:
	c = base.F64_eq(H, base.F64_reinterpret_i64(d))
	goto a
m:
	o = base.I32_wrap_i64(d)
	p = base.I32_wrap_i64(f)
	if o == p {
		c = 1
		goto a
	}
	af = 0
	j = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if j != az {
		c = af
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if (aA^aB)&8 != 0 {
		c = af
		goto a
	}
	if j == 0 {
		c = 1
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = base.B2i32(uint32(j) < 3)
	if uint32(j) < 3 {
		goto K
	}
	z = aC
L:
	if z != 0 {
		goto M
	}
	ag = 4
N:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(j) < 3 {
		goto O
	}
	A = aE
P:
	if A != 0 {
		goto Q
	}
	ah = 4
R:
	B = ah
	C = ag
	D = j - 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	ak = base.B2i32(ai == aj)
	if ai != aj {
		c = ak
		goto a
	}
	al = 4
	if D != 0 {
		B = B + al
		C = C + al
		D = D - 1
		goto S
	}
	c = ak
	goto a
K:
	z = p + 8
	goto L
M:
	ag = z
	goto N
O:
	A = o + 8
	goto P
Q:
	ah = A
	goto R
g:
	I = base.F64_reinterpret_i64(d)
	goto h
i:
	J = H
	goto j
}
func Fn6583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, x, j, y, k, z, l, n, A, o, B, e, C, f, D int32
	var p, q, r, s, E, F, g, G, h, t, d, H, I, u, J int32
	var i, v int64
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	j = x + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = base.B2i32(uint32(y) <= uint32(j))
	if k == 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l != 0 {
		goto f
	}
g:
	e = 1
b:
	if k == 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1304)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1304)) = uint8(p)
	q = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, q, p)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(r < 2)|base.B2i32(r == 3) == 0 {
		goto j
	}
k:
	*(*uint8)(unsafe.Add(a, uint32(f)+1304)) = uint8(D)
	u = q
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = J - 1
	m.G0 = b + 32
	m.StepsLeft = c
	return u
c:
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = i & -4294967296
	if v == -498216206336 {
		goto m
	}
	if i&-17179869184 == -532575944704 {
		goto n
	}
	m.StepsLeft = c - 1
	F = Fn6871(m, l0, l2+8)
	a = m.M
	c = m.StepsLeft
	g = F
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	h = 0
	if g == h {
		d = h
		goto a
	}
	m.StepsLeft = c - 1
	t = Fn6536(m, l0, b+28)
	a = m.M
	c = m.StepsLeft
	if t == 0 {
		d = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(t) | -489626271744
	d = 1
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	u = d
	goto l
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(z) < uint32(b) {
		goto c
	}
	goto e
f:
	n = 2
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(a, uint32(A)+568))
	if o == 0 {
		e = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+296))
	if B != o {
		e = n
		goto b
	}
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0+92+e<<2)))
	if uint32(C) < uint32(b) {
		goto c
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto k
m:
	g = base.I32_wrap_i64(i)
	goto o
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if v == -532575944704 {
		goto p
	}
	s = 8529440
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	d = 0
	goto a
p:
	s = 8480040
	goto q
}
func Fn6639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, b, C, D, E, F, G, H, r, e, h, I, J, s, K, t int32
	var c, u, i, v, L, N, w, j, k, l, x, O, P, Q, R, S int32
	var T, y, U, V, f, z, W, X, Y, Z, aa, n, A, ab, ac, ad int32
	var o, ae, af, ag, ah, ai, aj, ak, g, p, al int32
	var q int64
	_, _ = V, ae
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D+56)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+844))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 48
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	m.StepsLeft = d - 1
	r = Fn5893(m, l0, b+28, b+16, 5, b+4)
	a = m.M
	d = m.StepsLeft
	if r == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	s = int32(uint32(J)>>6) & 31
	if uint32(e) < uint32(s) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = K + (e-s)<<3
e:
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(t))) = q
	if uint64(q) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if u != h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(i) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+196))
	w = N + i
	if uint32(w) < uint32(e) {
		goto b
	}
	j = e + 1
	k = w
g:
	if uint32(e) < uint32(i) {
		goto h
	}
	l = i
i:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = l
	if uint32(j) < uint32(k) {
		goto j
	}
	x = j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = x - l
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	m.G0 = b + 32
	m.StepsLeft = d
	return r
l:
	ak = m.G0
	g = ak - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8579281
	p = g + 32
	m.StepsLeft = d - 1
	Fn3720(m, p, 8452071, g+16)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = d - 1
	Fn973(m, al, 8631474, g)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = h + e<<3 + 16
	goto e
b:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if O != 1 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if P != 0 {
		goto a
	}
	if u != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = h
	R = *(*int32)(unsafe.Add(a, uint32(c)+172))
	S = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(R) < uint32(S) {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if T == 0 {
		goto o
	}
p:
	f = *(*int32)(unsafe.Add(a, uint32(c)+256))
	z = *(*int32)(unsafe.Add(a, uint32(f)+144))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+968))
	if X == 3 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if Y != 99 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = aa - 1
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(A) <= uint32(n) {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+n<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(f))) = ac - -1048576
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	o = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	ae = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(o)+1260)), base.Ui32(int32(1))))
	af = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+1276)), uint32(af))
	m.StepsLeft = d - 1
	Fn7353(m, o)
	a = m.M
	d = m.StepsLeft
c:
	goto a
f:
	v = e + 1
	if uint32(v) < uint32(i) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+196))
	j = v
	k = L + i
	goto g
h:
	l = e
	goto i
j:
	x = k
	goto k
m:
	m.StepsLeft = d - 1
	Q = Fn1126(m, c+160, c+188)
	a = m.M
	d = m.StepsLeft
	if Q == 0 {
		goto l
	}
	goto n
o:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(y)
	U = *(*int32)(unsafe.Add(a, uint32(c)+252))
	V = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(U)+2284)), base.Ui32(y)))
	goto p
q:
	m.StepsLeft = d - 1
	Fn10874(m, n, A)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, i, D, w, aa, ab, ac, ad, ae, af, ag, j, f, g, ah int32
	var E, F, ai, aj, G, k, c, H, x, ak, I, J, al, am, an, h int32
	var K, L, ao, ap, n, y, z, aq, A, o, ar, e, p, B, N, q int32
	var O, l, P, r, s, as, Q, R, S, t, u, at, T, U, v, au int32
	var V, av, W, aw, ax, X int32
	var Y, Z, ay, az, aA, aB int64
	C = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == C {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = 12
	w = i + d*D
	aa = *(*int32)(unsafe.Add(a, uint32(w-D)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa != ab {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w-8)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ac != ad {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w-4)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae != af {
		goto c
	}
	m.StepsLeft = b
	return 1
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == o {
		goto j
	}
	V = o
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = av + V*12
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aw
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(W))) = aB
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax + X
	m.StepsLeft = b
	return X
i:
	o = 0
	goto d
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(int32(uint32(d)>>1)) <= uint32(ag) {
		o = d
		goto d
	}
	j = d * 12
	f = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = i + f
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if E&3 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if F == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Y = *(*int64)(unsafe.Add(a, uint32(F)+88))
	if ai != base.I32_wrap_i64(Y) {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aj != base.I32_wrap_i64(int64(uint64(Y)>>32)) {
		goto a
	}
	G = f + 12
	if j != G {
		f = G
		goto l
	}
	n = d
	y = i + j
	z = i
f:
	aq = base.I32_div_s(z+n*12-y, int32(-12))
	A = aq + n
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	o = A
	goto d
a:
	if base.B2i32(f == j)|base.B2i32(j-12 == f) != 0 {
		n = d
		y = g
		z = i
		goto f
	}
	k = g + 20
	c = g
	H = j - f - 12
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = k - 8
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if I&3 != 0 {
		h = c
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if J == 0 {
		h = c
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k-4)))
	Z = *(*int64)(unsafe.Add(a, uint32(J)+88))
	if al != base.I32_wrap_i64(Z) {
		h = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if am != base.I32_wrap_i64(int64(uint64(Z)>>32)) {
		h = c
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	ay = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	h = c + 12
b:
	K = 12
	L = H - K
	if L != 0 {
		k = k + K
		c = h
		H = L
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = ao
	y = h
	z = ap
	goto f
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == l0+12 {
		q = 2
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		q = 1
		goto g
	}
	if 89478485 < uint32(p) {
		goto n
	}
	B = 1
	N = p * 24
	q = p<<(uint(B)%32) | base.B2i32(11 < uint32(B<<(uint(0-base.I32_clz(N-B))%32)-N))
g:
	O = 12
	m.StepsLeft = b - 1
	l = Fn1061(m, q*O)
	a = m.M
	b = m.StepsLeft
	if l0+O == e {
		goto o
	}
	if l == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	v = 1
e:
	if v == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = au
	goto k
n:
	v = 0
	goto e
o:
	if l == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P == 0 {
		goto h
	}
	r = l
	s = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = as
	az = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(r))) = az
	Q = 12
	R = s + Q
	if uint32(R) < uint32(e+P*12) {
		r = r + Q
		s = R
		goto u
	}
	goto h
t:
	v = 0
	goto e
p:
	v = 0
	goto e
q:
	t = e
	u = l
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = at
	aA = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(u))) = aA
	T = 12
	U = t + T
	if uint32(U) < uint32(e+S*12) {
		t = U
		u = u + T
		goto v
	}
	goto r
s:
	m.StepsLeft = b
	return 0
}
func Fn6726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, aa, ab, ac, ad, D, E, v, ae, h, af, d, w, F, ag int32
	var ah, ai, G, H, I, J, K, aj, x, y, L, l, N, O, P, ak int32
	var al, Q, R, am, S, n, z, o, an, ao, p, A, ap, e, aq, j int32
	var q, ar, as, at, au, av, aw, T, U, ax, V, r, k, ay, az, W int32
	var aA, aB, aC, aD, aE, aF, aG, aH, s, aI, aJ, B, aK, aL, aM, aN int32
	var C, aO, X, aP, f int32
	var t, Y, aQ, i, u int64
	var aR, g, aS float64
	Z = m.G0
	c = Z - 16
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = t & -4294967296
	if Y != -489626271744 {
		goto i
	}
	C = base.I32_wrap_i64(t)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aO&8 != 0 {
		f = C
		goto a
	}
	X = C
j:
	m.StepsLeft = b - 1
	aP = Fn6706(m, l0, X)
	a = m.M
	b = m.StepsLeft
	f = aP
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
i:
	if Y == -498216206336 {
		goto k
	}
	i = t
l:
	D = 0
	if 18446743528248705024 <= uint64(i) {
		goto m
	}
	E = D
n:
	switch E {
	case 0:
		goto o
	default:
	case 2:
		goto p
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	f = 0
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	m.StepsLeft = b - 1
	ab = Fn6869(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto w
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	i = aQ
	goto l
t:
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	m.StepsLeft = b - 1
	s = Fn5390(m, l0, c+8, 10)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto x
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aI&8 != 0 {
		B = s
		goto f
	}
	m.StepsLeft = b - 1
	aJ = Fn6706(m, l0, s)
	a = m.M
	b = m.StepsLeft
	B = aJ
f:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	f = B
	goto a
v:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 634, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = D
	goto a
r:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[68])))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+2112))
	f = aG
	goto a
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[68])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+1300))
	f = aD
	goto a
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[68])))
	if base.I32_wrap_i64(i) != 0 {
		goto y
	}
	W = 544
z:
	aA = *(*int32)(unsafe.Add(a, uint32(az+W)))
	f = aA
	goto a
o:
	g = base.F64_reinterpret_i64(i)
	A = 0
	ap = m.G0
	e = ap - 48
	m.G0 = e
	if base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == A)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807))|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == A)|base.F64_ne(g, base.F64_trunc(g))) == A {
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	q = *(*int32)(unsafe.Add(a, uint32(j)+892))
	if q == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+888))
	if ar != 10 {
		goto c
	}
	aS = *(*float64)(unsafe.Add(a, uint32(j)+880))
	if base.F64_ne(g, aS) != 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as&8 != 0 {
		k = q
		goto b
	}
	m.StepsLeft = b - 1
	at = Fn6706(m, l0, q)
	a = m.M
	b = m.StepsLeft
	k = at
b:
	m.G0 = e + 48
	f = k
	goto a
p:
	h = base.I32_wrap_i64(i)
	af = m.G0
	d = af - 32
	m.G0 = d
	if 256 <= uint32(h) {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[83])))
	G = *(*int32)(unsafe.Add(a, uint32(ai+h<<2)+uint32(_consts[94])))
	if G != 0 {
		o = G
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	J = d + 28
	K = d + 16
C:
	x = J
	y = K
	L = 1
	l = h
D:
	N = x - y
	if N <= 9 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	al = Fn622(m, y, l)
	a = m.M
	b = m.StepsLeft
	Q = al
G:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(R)
	if L != 0 {
		goto H
	}
I:
	S = d + 16
	m.StepsLeft = b - 1
	n = Fn6707(m, l0, S, Q-S, d+8)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		p = n
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+892)) = n
	*(*float64)(unsafe.Add(a, uint32(z)+880)) = base.F64_convert_i32_s(h)
	*(*int32)(unsafe.Add(a, uint32(z)+888)) = 10
	p = n
d:
	m.G0 = d + 32
	f = p
	goto a
u:
	v = base.I32_wrap_i64(i)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ae&8 == 0 {
		X = v
		goto j
	}
	f = v
	goto a
m:
	E = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto n
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if an&8 != 0 {
		p = o
		goto d
	}
	m.StepsLeft = b - 1
	ao = Fn6706(m, l0, o)
	a = m.M
	b = m.StepsLeft
	p = ao
	goto d
J:
	aj = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aj)
	x = I
	y = d + 16 | 1
	L = 0
	l = 0 - h
	goto D
e:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	I = d + 28
	if h < H {
		goto J
	}
	J = I
	K = d + 16
	goto C
B:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = *(*int32)(unsafe.Add(a, uint32(w)+892))
	if F == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)+888))
	if ag != 10 {
		goto e
	}
	aR = *(*float64)(unsafe.Add(a, uint32(w)+880))
	if base.F64_ne(aR, base.F64_convert_i32_s(h)) != 0 {
		goto e
	}
	o = F
	goto g
E:
	O = 1
	P = int32(uint32((32-base.I32_clz(l|O))*1233) >> 12)
	ak = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[95])))
	if N < P-base.B2i32(uint32(l) < uint32(ak))+O {
		Q = x
		goto G
	}
	goto F
H:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	goto I
A:
	m.StepsLeft = b - 1
	aq = Fn1780(m, l0, base.I32_trunc_sat_f64_s(g))
	a = m.M
	b = m.StepsLeft
	k = aq
	goto b
c:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	au = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if au&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	av = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = 6
	*(*int64)(unsafe.Add(a, _consts[88])) = 94489280506
	aw = 101
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(aw)
	*(*int32)(unsafe.Add(a, _consts[90])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[91])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[92])) = 9
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = e
	T = e + 32
	m.StepsLeft = b - 1
	Fn10886(m, g, T)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+32))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(U+ax))) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	m.StepsLeft = b - 1
	r = Fn6707(m, l0, e, U, T)
	a = m.M
	b = m.StepsLeft
	if r == V {
		k = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+892)) = r
	*(*float64)(unsafe.Add(a, uint32(j)+880)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+888)) = 10
	k = r
	goto b
y:
	W = 1876
	goto z
x:
	B = 0
	goto f
}
func Fn6776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var s, i, H, f, h, I, t, l, u, J, v, n, K, w, o, x int32
	var L, y, p, c, d, j, N, g, k, O, z, A, q, P, B, C int32
	var Q, D, E, r, R, F, G, e int32
	s = 0
	if l0&1 != 0 {
		c = l0
		d = int32(uint32(l0) >> 1)
	} else {
		if l0&6 != 0 {
			c = l0
			d = s
		} else {
			i = *(*int32)(unsafe.Add(b, uint32(l0)))
			if i&512 == 0 {
				c = l0
				d = s
			} else {
				if i&2048 != 0 {
					c = l0
					d = int32(uint32(i) >> 16)
				} else {
					H = *(*int32)(unsafe.Add(b, uint32(l0)+8))
					if i&64 != 0 {
						f = l0 + 8
					} else {
						f = H
					}
					h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
					if i&1024 != 0 {
						I = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
						t = (I - 48) & 255
						if uint32(h) < 2 {
							c = h
							d = t
						} else {
							l = f + 1
							u = t
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
								v = u*10 + (J-48)&255
								n = l + 1
								if uint32(n) < uint32(h+f) {
									l = n
									u = v
									continue
								}
								break
								break
							}
							c = n
							d = v
						}
					} else {
						K = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
						w = (K + 208) & 255
						if uint32(h) < 2 {
							c = h
							d = w
						} else {
							o = f + 2
							x = w
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								L = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
								y = x*10 + (L+208)&255
								p = o + 2
								if uint32(p) < uint32(f+h<<1) {
									o = p
									x = y
									continue
								}
								break
								break
							}
							c = p
							d = y
						}
					}
				}
			}
		}
	}
	if l1&1 != 0 {
		e = int32(uint32(l1) >> 1)
	} else {
		if l1&6 != 0 {
			e = c
		} else {
			j = *(*int32)(unsafe.Add(b, uint32(l1)))
			if j&512 == 0 {
				e = c
			} else {
				if j&2048 != 0 {
					e = int32(uint32(j) >> 16)
				} else {
					N = *(*int32)(unsafe.Add(b, uint32(l1)+8))
					if j&64 != 0 {
						g = l1 + 8
					} else {
						g = N
					}
					k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
					if j&1024 != 0 {
						O = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
						z = (O - 48) & 255
						if uint32(k) < 2 {
							e = z
						} else {
							A = z
							q = g + 1
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								P = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
								B = A*10 + (P-48)&255
								C = q + 1
								if uint32(C) < uint32(k+g) {
									A = B
									q = C
									continue
								}
								break
								break
							}
							e = B
						}
					} else {
						Q = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
						D = (Q + 208) & 255
						if uint32(k) < 2 {
							e = D
						} else {
							E = D
							r = g + 2
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								R = int32(*(*uint16)(unsafe.Add(b, uint32(r))))
								F = E*10 + (R+208)&255
								G = r + 2
								if uint32(G) < uint32(g+k<<1) {
									E = F
									r = G
									continue
								}
								break
								break
							}
							e = F
						}
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(base.B2i32(uint32(d) <= uint32(e)))
	m.StepsLeft = a
	return 1
}
func Fn6870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, G, c, H, u, I, l, v, n, J, e, f, K, d, h, L int32
	var w, x, o, N, y, z, O, A, B, p, P, C, D, q, i, E int32
	var r, F, s, Q, g, R, S int32
	var T, j, t int64
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	u = c + 8
	m.StepsLeft = b - 1
	I = Fn6869(m, l0, 3, u)
	a = m.M
	b = m.StepsLeft
	if I == k {
		g = k
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	t = j & -4294967296
	if t != -541165879296 {
		goto e
	}
	F = base.I32_wrap_i64(j)
	if F < 0 {
		goto c
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = F<<(uint(s)%32) | s
	g = s
a:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	m.G0 = c + 16
	m.StepsLeft = b
	return g
c:
	m.StepsLeft = b - 1
	Q = Fn6727(m, l0, u, l2)
	a = m.M
	b = m.StepsLeft
	g = Q
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.I32_wrap_i64(j) | 4
	g = 1
	goto a
e:
	if t == -485331304448 {
		goto f
	}
	if t != -489626271744 {
		goto c
	}
	l = base.I32_wrap_i64(j)
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v&8 == 0 {
		goto g
	}
	e = v
	f = l
h:
	if e&512 == 0 {
		r = f
		goto d
	}
	if e&2048 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e&64 != 0 {
		goto j
	}
	d = K
k:
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e&1024 != 0 {
		goto l
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	A = (O + 208) & 255
	if uint32(h) < 2 {
		i = A
		goto b
	}
	B = A
	p = d + 2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	C = B*10 + (P+208)&255
	D = p + 2
	if uint32(D) < uint32(d+h<<1) {
		B = C
		p = D
		goto m
	}
	q = C
n:
	if q < 0 {
		r = f
		goto d
	}
	i = q
b:
	E = 1
	r = i<<(uint(E)%32) | E
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	g = 1
	goto a
g:
	m.StepsLeft = b - 1
	n = Fn6706(m, l0, l)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		g = k
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	e = J
	f = n
	goto h
i:
	i = int32(uint32(e) >> 16)
	goto b
j:
	d = f + 8
	goto k
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = (L - 48) & 255
	if uint32(h) < 2 {
		i = w
		goto b
	}
	x = w
	o = d + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	y = x*10 + (N-48)&255
	z = o + 1
	if uint32(z) < uint32(d+h) {
		x = y
		o = z
		goto o
	}
	q = y
	goto n
}
func Fn6891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, s, g, i, t, f, h, C, j, D, E, F, G, H, I, J int32
	var K, L, N, c, u, O, P, Q, k, v, w, R, S, T, U, V int32
	var W, x, X, Y, d, y, Z, aa, ab, ac, ad, l, z, ae, af, ag int32
	var n, ah, ai, A, aj, e, o, ak int32
	var p, al, q, r, am int64
	_, _ = Y, ah
	B = m.G0
	s = 16
	g = B - s
	m.G0 = g
	i = l0 + s
	p = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = p
	if p&-4294967296 == -523986010112 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	if t != 0 {
		goto e
	}
	q = p
f:
	if uint64(q) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(q)
	h = f & -1048576
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+32))
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if D == 0 {
		goto b
	}
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(E)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if F == 1 {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[67])))
	m.StepsLeft = b - 1
	Fn3508(m, K, f, N)
	a = m.M
	b = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(i))) = r
	if uint64(r) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if u != l0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+192))
	switch O {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if R != 1 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if S != 0 {
		goto a
	}
	if u != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = l0
	U = *(*int32)(unsafe.Add(a, uint32(c)+172))
	V = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(U) < uint32(V) {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if W == 0 {
		goto n
	}
o:
	d = *(*int32)(unsafe.Add(a, uint32(c)+256))
	y = *(*int32)(unsafe.Add(a, uint32(d)+144))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+968))
	if aa == 3 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if ab != 99 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = ad - 1
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(z) <= uint32(l) {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae+l<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = af - -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	n = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	ah = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(n)+1260)), base.Ui32(int32(1))))
	ai = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+1276)), uint32(ai))
	m.StepsLeft = b - 1
	Fn7353(m, n)
	a = m.M
	b = m.StepsLeft
a:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if am<<32 == -523986010112 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97])))
	if A == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, g+8)
	a = m.M
	b = m.StepsLeft
	al = *(*int64)(unsafe.Add(a, uint32(i)))
	q = al
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+68))
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I+172)))
	if H != J {
		goto b
	}
	goto h
q:
	aj = m.G0
	e = aj - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	o = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, o, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	ak = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, ak, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	v = 1
	if uint32(k) <= uint32(v) {
		goto r
	}
	w = k
s:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = w
	goto a
j:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+196))
	k = Q
	goto d
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+196))
	k = P + 1
	goto d
r:
	w = v
	goto s
l:
	m.StepsLeft = b - 1
	T = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto q
	}
	goto m
n:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(x)
	X = *(*int32)(unsafe.Add(a, uint32(c)+252))
	Y = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(X)+2284)), base.Ui32(x)))
	goto o
p:
	m.StepsLeft = b - 1
	Fn10874(m, l, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7118(m *base.Module, l0 int32) int32 {
	var bo uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, bp, aN, e, h, aO, D, o, bq, aP, E, br, ag, F, p, q int32
	var r, bs, bt, ah, ai, G, H, bu, aj, I, s, ak, al, bv, bw, am int32
	var an, aQ, bx, by, aR, bz, ao, i, t, J, bA, bB, bC, aS, K, bD int32
	var L, ap, u, g, N, bE, bF, aq, ar, bG, bH, O, as, f, bI, P int32
	var bJ, Q, at, c, R, bK, au, av, v, j, w, bL, x, aT, aU, S int32
	var aV, T, aw, aW, aX, ax, bM, aY, aZ, a0, a1, U, ay, az, bN, a2 int32
	var a3, a4, a5, bO, V, bP, bQ, k, l, a6, a7, a8, a9, bR, bS, bT int32
	var bU, bV, bW, aA, ba, aB, n, bb, W, y, bX, bc, X, bY, aC, Y int32
	var z, A, B, bZ, b0, aD, aE, Z, aa, b1, aF, ab, C, aG, aH, b2 int32
	var b3, aI, aJ, bd, b4, b5, be, b6, aK, ac, aL, d, ad, b7, bf, b8 int32
	var b9, ca, cb, cc, cd, bg, ce, bh, bi, bj, cf, cg, bk, ch, bl, bm int32
	var ci, bn, cj, ck, cl, cm, cn, ae, co, cp, af, cq int32
	_, _, _, _, _, _, _, _, _, _ = bq, bx, bz, bC, bG, bH, bK, bX, b4, b6
	aM = 0
	bp = m.G0
	aN = 32
	e = bp - aN
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aM
	aO = l0 + aN
	D = e + 8
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[98]))))
	if o != 0 {
		goto i
	}
	aR = 0
j:
	ao = aR
k:
	if ao == 0 {
		ac = aO
		goto d
	}
	i = h
	t = ao
	J = aO
l:
	bo++
	if bo&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+24)))
	if uint32((bB-1)&255) < 2 {
		ac = J
		goto d
	}
	bC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+280)), base.Ui32(int32(1))))
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+276))))
	K = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if K != 0 {
		goto m
	}
n:
	bG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+280)), base.Ui32(int32(1))))
c:
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	n = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bb
	W = e + 8
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[98]))))
	if y != 0 {
		goto o
	}
	be = 0
p:
	aK = be
q:
	if aK != 0 {
		i = n
		t = aK
		J = aB
		goto l
	}
	ac = aB
d:
	aL = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	d = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	if d == 0 {
		goto a
	}
	ad = d & -1048576
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b7 != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)+8))))
	if b8 != 0 {
		goto r
	}
	bg = ad - -64
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg+int32(uint32(d)>>6)&16380-256)))))
	bh = int32(uint32(d) >> 3)
	if int32(uint32(ce)>>(uint(bh)%32))&1 != 0 {
		goto a
	}
	bi = 1
	bj = bh&131071 + bi
	cf = 0
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg+int32(uint32(bj)>>3)&32764-256)))))
	if int32(uint32(cg)>>(uint(bj)%32))&bi == cf {
		goto a
	}
	bk = 7
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(ch<<2)+uint32(_consts[67])))
	if uint32(bk) <= uint32(bl) {
		goto s
	}
	bm = bl
t:
	m.StepsLeft = b - 1
	Fn3593(m, d|bm)
	a = m.M
	b = m.StepsLeft
a:
	ci = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	bn = ci
u:
	cj = *(*int32)(unsafe.Add(a, uint32(bn)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	m.G0 = e + 32
	m.StepsLeft = b
	return cm
v:
	cp = m.G0
	af = cp - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(af))) = c
	m.StepsLeft = b - 1
	cq = Fn10873(m, 8584077, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cq
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cn = m.G0
	ae = cn - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ae))) = u
	m.StepsLeft = b - 1
	co = Fn10873(m, 8584077, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = co
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+56)), base.Ui32(int32(1))))
	ao = 0
	goto k
x:
	m.StepsLeft = b - 1
	Fn10874(m, s, G)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, p, E)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+56)), base.Ui32(int32(1))))
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+52))))
	E = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if E != 0 {
		goto z
	}
A:
	if D != 0 {
		goto B
	}
	goto f
C:
	if D != 0 {
		goto D
	}
E:
	bx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+56)), base.Ui32(int32(1))))
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = by
	goto j
z:
	br = *(*int32)(unsafe.Add(a, uint32(aP)))
	ag = E
	F = aM
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(uint32(ag-F)>>1) + F
	if uint32(E) <= uint32(p) {
		goto y
	}
	q = *(*int32)(unsafe.Add(a, uint32(br+p<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bs = base.B2i32(uint32(h) < uint32(r))
	if bs == 0 {
		goto G
	}
H:
	if uint32(h) < uint32(r) {
		goto I
	}
	ah = ag
J:
	if uint32(h) < uint32(r) {
		goto K
	}
	ai = p + 1
L:
	if ah != ai {
		ag = ah
		F = ai
		goto F
	}
	goto A
G:
	bt = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(h) < uint32(r+bt) {
		goto C
	}
	goto H
I:
	ah = p
	goto J
K:
	ai = F
	goto L
B:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	goto f
D:
	G = *(*int32)(unsafe.Add(a, uint32(q)+76))
	if G != 0 {
		goto M
	}
N:
	aQ = 0
O:
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	goto E
M:
	H = h - r
	bu = *(*int32)(unsafe.Add(a, uint32(q)+72))
	aj = G
	I = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(uint32(aj-I)>>1) + I
	if uint32(G) <= uint32(s) {
		goto x
	}
	ak = bu + s*28
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	bv = base.B2i32(uint32(H) < uint32(al))
	if bv == 0 {
		goto Q
	}
R:
	if uint32(H) < uint32(al) {
		goto S
	}
	am = aj
T:
	if uint32(H) < uint32(al) {
		goto U
	}
	an = s + 1
V:
	if am != an {
		aj = am
		I = an
		goto P
	}
	goto N
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(H) < uint32(bw) {
		aQ = ak
		goto O
	}
	goto R
S:
	am = s
	goto T
U:
	an = I
	goto V
W:
	bH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+280)), base.Ui32(int32(1))))
	O = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if O == 0 {
		goto c
	}
	as = g + 84
	f = g + 104
	bI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = i - bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Q = 0
	at = O
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(uint32(at-Q)>>1) + Q
	if uint32(O) <= uint32(c) {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(bJ+c<<2)))
	if R != P {
		goto Y
	}
	v = e + 12
	j = 0
	w = -1
	bL = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if bL == j {
		k = w
		l = j
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+48))
	aT = -2
	aU = c * -1640531527
	if uint32(aU) <= 1 {
		goto Z
	}
	S = aU & aT
aa:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	T = int32(uint32(S) >> (uint(aV) % 32))
	aw = *(*int32)(unsafe.Add(a, uint32(x+T<<2)))
	if aw == 0 {
		k = w
		l = j
		goto b
	}
	aW = 32 - aV
	if x != 0 {
		goto ab
	}
	aX = 0
ac:
	ax = x + aX<<2
	if S == aw&-2 {
		goto ad
	}
ae:
	aY = -1
	aZ = int32(int64(aY<<(uint(aW)%32)) ^ int64(aY))
	a0 = aZ & (T + 1)
	a1 = *(*int32)(unsafe.Add(a, uint32(x+a0<<2)))
	if a1 == 0 {
		k = w
		l = j
		goto b
	}
	U = a0
	ay = a1
	az = 2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == ay&-2 {
		goto ag
	}
ah:
	a2 = (U + az) & aZ
	a3 = *(*int32)(unsafe.Add(a, uint32(x+a2<<2)))
	if a3 != 0 {
		U = a2
		ay = a3
		az = az + 1
		goto af
	}
	k = w
	l = j
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(a6) <= uint32(c) {
		aA = a6
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(a7) <= uint32(c) {
		aA = a7
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(a8) <= uint32(c) {
		aA = a8
		goto e
	}
	a9 = c << 2
	bR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(a9+bR)))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(a9+bT)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+c))))
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(bW)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if 12 < uint32(ba) {
		goto c
	}
	if int32(1)<<(uint(ba)%32)&4246 != 0 {
		ac = J
		goto d
	}
	goto c
m:
	bD = *(*int32)(unsafe.Add(a, uint32(aS)))
	L = 0
	ap = K
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(uint32(ap-L)>>1) + L
	if uint32(K) <= uint32(u) {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(bD+u<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bE = base.B2i32(uint32(i) < uint32(N))
	if bE == 0 {
		goto aj
	}
ak:
	if uint32(i) < uint32(N) {
		goto al
	}
	aq = ap
am:
	if uint32(i) < uint32(N) {
		goto an
	}
	ar = u + 1
ao:
	if aq != ar {
		L = ar
		ap = aq
		goto ai
	}
	goto n
aj:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(i) < uint32(N+bF) {
		goto W
	}
	goto ak
al:
	aq = u
	goto am
an:
	ar = L
	goto ao
Y:
	bK = base.B2i32(uint32(P) < uint32(R))
	if uint32(P) < uint32(R) {
		goto ap
	}
	au = at
aq:
	if uint32(P) < uint32(R) {
		goto ar
	}
	av = c + 1
as:
	if au != av {
		Q = av
		at = au
		goto X
	}
	goto c
ap:
	au = c
	goto aq
ar:
	av = Q
	goto as
e:
	m.StepsLeft = b - 1
	Fn10874(m, c, aA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8618556
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619786
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607314
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	S = aT
	goto aa
ab:
	aX = int32(1) << (uint(aW) % 32)
	goto ac
g:
	if uint32(a5) < 2 {
		k = w
		l = j
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(as)+12)))
	if bO == 1 {
		goto av
	}
	V = *(*int32)(unsafe.Add(a, uint32(ax+a4<<3)+4))
	if V == -1 {
		goto au
	}
	bP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if uint32(bP) <= uint32(V) {
		goto at
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(as)))
	k = V
	l = bQ + V*28
	goto b
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(ax+T<<3)))
	if bM == c {
		a4 = T
		a5 = aw
		goto g
	}
	goto ae
ag:
	bN = *(*int32)(unsafe.Add(a, uint32(ax+U<<3)))
	if bN == c {
		a4 = U
		a5 = ay
		goto g
	}
	goto ah
h:
	b6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(y)+56)), base.Ui32(int32(1))))
	aK = 0
	goto q
aw:
	m.StepsLeft = b - 1
	Fn10874(m, C, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn10874(m, z, X)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(y)+56)), base.Ui32(int32(1))))
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+52))))
	X = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if X != 0 {
		goto ay
	}
az:
	if W != 0 {
		goto aA
	}
	goto h
aB:
	if W != 0 {
		goto aC
	}
aD:
	b4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(y)+56)), base.Ui32(int32(1))))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	be = b5
	goto p
ay:
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	aC = X
	Y = bb
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(uint32(aC-Y)>>1) + Y
	if uint32(X) <= uint32(z) {
		goto ax
	}
	A = *(*int32)(unsafe.Add(a, uint32(bY+z<<2)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bZ = base.B2i32(uint32(n) < uint32(B))
	if bZ == 0 {
		goto aF
	}
aG:
	if uint32(n) < uint32(B) {
		goto aH
	}
	aD = aC
aI:
	if uint32(n) < uint32(B) {
		goto aJ
	}
	aE = z + 1
aK:
	if aD != aE {
		aC = aD
		Y = aE
		goto aE
	}
	goto az
aF:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if uint32(n) < uint32(B+b0) {
		goto aB
	}
	goto aG
aH:
	aD = z
	goto aI
aJ:
	aE = Y
	goto aK
aA:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	goto h
aC:
	Z = *(*int32)(unsafe.Add(a, uint32(A)+76))
	if Z != 0 {
		goto aL
	}
aM:
	bd = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(W))) = bd
	goto aD
aL:
	aa = n - B
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+72))
	aF = Z
	ab = 0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(uint32(aF-ab)>>1) + ab
	if uint32(Z) <= uint32(C) {
		goto aw
	}
	aG = b1 + C*28
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	b2 = base.B2i32(uint32(aa) < uint32(aH))
	if b2 == 0 {
		goto aP
	}
aQ:
	if uint32(aa) < uint32(aH) {
		goto aR
	}
	aI = aF
aS:
	if uint32(aa) < uint32(aH) {
		goto aT
	}
	aJ = C + 1
aU:
	if aI != aJ {
		aF = aI
		ab = aJ
		goto aO
	}
	goto aM
aP:
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(aa) < uint32(b3) {
		bd = aG
		goto aN
	}
	goto aQ
aR:
	aI = C
	goto aS
aT:
	aJ = ab
	goto aU
r:
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(b9)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb<<2)+uint32(_consts[67])))
	m.StepsLeft = b - 1
	Fn3508(m, ca, d, cc)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	bn = cd
	goto u
s:
	bm = bk
	goto t
}
func Fn7178(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, q, d, V, r, aT, y, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, j, W, e, X, a4, a5, a6, k, z, a7, c, Y, Z, aa, i int32
	var A, ab, ac, ad, s, ae, af, B, a8, ag, ah, ai, C, D, E, aj int32
	var ak, al, a9, F, l, G, am, t, an, ao, H, ba, bb, ap, aq, bc int32
	var bd, ar, be, bf, bg, as, bh, bi, g, at, bj, bk, bl, bm, bn, I int32
	var au, bo, bp, bq, J, br, bs, av, n, bt, bu, f, bv, o, aw, K int32
	var ax, u, ay, az, aA, aB, L, aC, aD, aE, bw, aF, aG, aH, aI, aJ int32
	var N, O, P, aK, bx, aL, aM, aN, Q, R, aO, by, bz, aP, aQ, bA int32
	var bB, v, bC, bD, h, S, bE int32
	var aR, bF, bG, bH, T, U, bI, bJ, w, x, bK, p int64
	_, _, _ = bi, br, bC
	aS = m.G0
	q = aS - 16
	m.G0 = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	V = 1
	switch d&(d<<(uint(V)%32)^-1)&3 - V {
	case 0:
		goto b
	default:
	case 2:
		goto d
	}
	r = d & -1048576
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if aT != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if aU == 0 {
		goto b
	}
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(aV)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aW == 1 {
		goto m
	}
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[67])))
	m.StepsLeft = b - 1
	Fn3508(m, a1, d&-4, a3)
	a = m.M
	b = m.StepsLeft
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j == 0 {
		goto e
	}
	W = 1
	switch j&(j<<(uint(W)%32)^-1)&3 - W {
	case 0:
		goto e
	default:
	case 2:
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if e == 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	X = 1
	switch d&(d<<(uint(X)%32)^-1)&3 - X {
	case 0:
		goto f
	default:
	case 2:
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if a4 != 0 {
		goto a
	}
f:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if a5 != 1 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+228))
	if a6 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = l0
	be = *(*int32)(unsafe.Add(a, uint32(e)+212))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if uint32(be) < uint32(bf) {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if bg == 0 {
		goto q
	}
r:
	g = *(*int32)(unsafe.Add(a, uint32(e)+256))
	at = *(*int32)(unsafe.Add(a, uint32(g)+144))
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+968))
	if bk == 3 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if bl != 99 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	I = bn - 1
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(au) <= uint32(I) {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+I<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+204)) = 27
	*(*int32)(unsafe.Add(a, uint32(g))) = bp - -1048576
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	J = *(*int32)(unsafe.Add(a, uint32(bq)+68))
	br = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(J)+1260)), base.Ui32(int32(1))))
	bs = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+1276)), uint32(bs))
	m.StepsLeft = b - 1
	Fn7353(m, J)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = q + 16
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+68))
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+172)))
	if aY != a0 {
		goto b
	}
	goto n
t:
	bD = m.G0
	h = bD - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8579281
	S = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, S, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	bE = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, bE, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = S
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d == 0 {
		goto a
	}
	av = 1
	switch d&(d<<(uint(av)%32)^-1)&3 - av {
	case 0:
		goto a
	default:
	case 2:
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if bt != 1 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if l0 == bu {
		goto u
	}
	f = n + 200
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bv == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = -2
	K = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ax = K * -480352335
	if uint32(ax) <= 1 {
		goto v
	}
	u = ax & aw
w:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	az = int32(uint32(u) >> (uint(ay) % 32))
	aA = az << 2
	aB = o + aA
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	if L == 0 {
		goto c
	}
	aC = 32 - ay
	if o != 0 {
		goto x
	}
	aD = 0
y:
	aE = o + aD<<2
	if u == L&-2 {
		goto z
	}
A:
	aF = -1
	aG = int32(int64(aF<<(uint(aC)%32)) ^ int64(aF))
	aH = aG & (az + 1)
	aI = o + aH<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		goto c
	}
	N = 2
	O = aJ
	P = aH
	aK = aI
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == O&-2 {
		goto C
	}
D:
	aL = (N + P) & aG
	aM = o + aL<<2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 0 {
		N = N + 1
		O = aN
		P = aL
		aK = aM
		goto B
	}
c:
	goto a
o:
	k = e + 200
	z = e + 228
	a7 = m.G0
	c = a7 - 32
	m.G0 = c
	Y = -2
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = Z * -480352335
	if uint32(aa) <= 1 {
		goto E
	}
	i = aa & Y
F:
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if A == 0 {
		goto G
	}
	aR = *(*int64)(unsafe.Add(a, uint32(k)))
	ab = base.I32_wrap_i64(aR) & 255
	ac = int32(uint32(i) >> (uint(ab) % 32))
	ad = 2
	s = A + ac<<(uint(ad)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	ae = 32 - ab
	af = s + int32(1)<<(uint(ae)%32)<<(uint(ad)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if B == 0 {
		goto H
	}
	if B&-2 != i {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a8 != Z {
		goto g
	}
	bG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	p = bG
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	if base.I32_wrap_i64(p) == 0 {
		goto i
	}
	aq = 1
	bc = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>32)))))
	if uint32(aq) < uint32(bc) {
		ar = aq
		goto I
	}
i:
	m.StepsLeft = b - 1
	bd = Fn1536(m, k, c+8, z)
	a = m.M
	b = m.StepsLeft
	ar = bd
I:
	m.G0 = c + 32
	if ar == 0 {
		goto t
	}
	goto p
E:
	i = Y
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto i
H:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	p = bF
	goto h
g:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ag)
	ah = -1
	bH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ai = s
	C = B
	D = 1
	E = A
	aj = ag
	ak = ac
	T = aR
	U = bH
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = c + 8
	if aj != 0 {
		F = al
		l = E
		w = T
		x = U
		G = 1
		goto j
	}
	if C == 1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = C | 1
	bJ = *(*int64)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = c + 24
	l = a9
	w = bJ
	x = U
	G = 0
j:
	am = (D + ak) & int32(int64(ah<<(uint(ae)%32))^int64(ah))
	t = l + am<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if l != 0 {
		goto L
	}
	an = 0
M:
	ao = t + an<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H != 0 {
		goto N
	}
	ap = F
O:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	bK = *(*int64)(unsafe.Add(a, uint32(ap)))
	p = bK
	goto h
K:
	bI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	F = al
	l = E
	w = T
	x = bI
	G = 1
	goto j
L:
	an = int32(1) << (uint(32-base.I32_wrap_i64(w)&255) % 32)
	goto M
k:
	ai = t
	C = H
	D = D + 1
	E = l
	aj = G
	ak = am
	T = w
	U = x
	goto J
N:
	if H&-2 != i {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ao)))
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if ba != bb {
		goto k
	}
	ap = c + 24
	goto O
q:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(as)
	bh = *(*int32)(unsafe.Add(a, uint32(e)+252))
	bi = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bh)+2284)), base.Ui32(as)))
	goto r
s:
	m.StepsLeft = b - 1
	Fn10874(m, I, au)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(n)+228)) = 0
	goto a
v:
	u = aw
	goto w
x:
	aD = int32(1) << (uint(aC) % 32)
	goto y
l:
	if uint32(Q) < 2 {
		goto c
	}
	if Q&1 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = 1
	aQ = bz - aP
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aQ
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bB != 0 {
		goto R
	}
	v = 0
S:
	if base.B2i32(uint32(v) < 5)|base.B2i32(uint32(int32(uint32(v)>>2)) < uint32(aQ)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bC = Fn1135(m, f, int32(uint32(v)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
z:
	bw = *(*int32)(unsafe.Add(a, uint32(aA+aE)))
	if bw == K {
		Q = L
		R = aB
		goto l
	}
	goto A
C:
	bx = *(*int32)(unsafe.Add(a, uint32(aE+P<<2)))
	if bx == K {
		Q = O
		R = aK
		goto l
	}
	goto D
P:
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aO
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = by + aO
	goto Q
R:
	v = aP << (uint(32-bA) % 32)
	goto S
}
func Fn7218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, t, d, n, i, j, k, u, v, w, e int32
	var g, o, p, x, l int64
	var q, y, h, r, f float64
	s = m.G0
	b = s - 48
	m.G0 = b
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599583
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
h:
	*(*int64)(unsafe.Add(a, uint32(l5))) = base.I64_trunc_sat_f64_u(f) & 4294967295
	e = 1
	goto a
g:
	m.StepsLeft = c - 1
	d = Fn5385(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	n = 32
	i = l0 + n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if d == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 2 < uint32(k) {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u&8 != 0 {
		goto b
	}
	if k == 0 {
		l = 0
		goto c
	}
	p = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	if k != 2 {
		l = p
		goto c
	}
	x = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	l = x<<32 | p
c:
	*(*int64)(unsafe.Add(a, uint32(l5))) = l
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	e = 1
	goto a
f:
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(g) <= 18446743536838639615 {
		goto j
	}
	m.StepsLeft = c - 1
	t = Fn1672(m, l0, l1, b+32)
	a = m.M
	c = m.StepsLeft
	if t == 0 {
		goto k
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+32))
	h = y
l:
	o = base.I64_reinterpret_f64(h)
	if o == int64(-9223372036854775807-1) {
		f = float64(0)
		goto d
	}
	if 9218868437227405311 < uint64(o&9223372036854775807) {
		goto e
	}
	r = float64(0)
	if base.F64_eq(h, r) != 0 {
		f = r
		goto d
	}
	f = base.F64_add(base.F64_trunc(h), float64(0))
d:
	if base.F64_lt(f, float64(0)) != 0 {
		goto e
	}
	if base.F64_gt(f, float64(4.294967295e+09)) == 0 {
		goto h
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	m.StepsLeft = c - 1
	Fn11038(m, l0, 382, b, 3)
	a = m.M
	c = m.StepsLeft
k:
	e = 0
	goto a
j:
	if uint64(g) < 18446743528248705024 {
		goto m
	}
	q = base.F64_convert_i32_s(base.I32_wrap_i64(g))
n:
	h = q
	goto l
m:
	q = base.F64_reinterpret_i64(g)
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	e = 0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	m.StepsLeft = c - 1
	Fn11038(m, l0, 382, b+16, 3)
	a = m.M
	c = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	e = 0
	goto a
}
func Fn7357(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, p, q, r, e, f, s, t, u, g, v, w, x, y, h int32
	var i, j, z, k, A, B, C, D, l, n, E int32
	var F, G, c, H, I, J, K int64
	d = 0
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(d)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if o == d {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 1
b:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if u == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g != 1 {
		goto e
	}
f:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(v)
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = y
	h = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	i = l1 + 88
	if h == i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = i
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = 34359738368
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = D
	l = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if l == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = 1
i:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	base.MemoryCopy(m, int32(1), s, f)
	goto b
e:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	j = l0 + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	k = z << 2
	if k == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	base.MemoryCopy(m, j, A, k)
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if n == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	base.MemoryCopy(m, int32(1), E, n)
	m.StepsLeft = b
	return
}
func Fn7455(m *base.Module, l0 int32) int64 {
	a := m.M
	var I, J, b, c, d, e, f, g, h, i, j, k, l, n, o, p int64
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, K, L, G int32
	var H float64
	I = int64(*(*int8)(unsafe.Add(a, uint32(l0))))
	J = int64(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	b = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	if b&1095216660480 == 0 {
		c = 64
	} else {
		c = b << 32 >> 28
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(F) < 256 {
		d = 256
	} else {
		d = base.I64_extend_i32_u(F<<7) & 128
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if e&1095216660480 == 0 {
		f = 2048
	} else {
		f = e << 32 >> 23
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if g&1095216660480 == 0 {
		h = 16384
	} else {
		h = g << 32 >> 20
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if i&1095216660480 == 0 {
		j = 98304
	} else {
		j = i << 32 >> 17
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if k&1095216660480 == 0 {
		l = 393216
	} else {
		l = k << 32 >> 15
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if n&1095216660480 == 0 {
		o = 1048576
	} else {
		o = n << 32 >> 13
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if p&1095216660480 == 0 {
		q = 10485760
	} else {
		q = p << 32 >> 11
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if r&1095216660480 == 0 {
		s = 33554432
	} else {
		s = r << 32 >> 8
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if t&1095216660480 == 0 {
		u = 201326592
	} else {
		u = t << 32 >> 6
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if v&1095216660480 == 0 {
		w = 536870912
	} else {
		w = v << 32 >> 4
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if x&1095216660480 == 0 {
		y = 2147483648
	} else {
		y = x << 32 >> 2
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if z&1095216660480 == 0 {
		A = 8589934592
	} else {
		A = z << 32
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	if L != 0 {
		G = K
	} else {
		G = 0
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+108))
	if B&1095216660480 == 0 {
		C = 412316860416
	} else {
		C = B << 36
	}
	D = I | J<<2 | c | d | f | h | j | l | o | q | s | u | w | y | A | base.I64_extend8_s(base.I64_extend_i32_u(G))<<34 | C
	H = base.F64_reinterpret_i64(D)
	if base.F64_ne(H, H) != 0 {
		E = 9221120237041090560
	} else {
		E = D
	}
	return E
}
func Fn7518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, y, b, z, d, e, f, k, A, l, B, n, g, h, i, o int32
	var C, p, D, E, q, r, s, F, G, t, H, I, J, K, L, u int32
	var v, w, x int64
	j = 0
	y = m.G0
	b = y - 112
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 34359738368
	d = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25524884
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(e+32)))
	if v&-4294967296 != -523986010112 {
		f = base.I32_wrap_i64(v)
	} else {
		f = j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	l = *(*int32)(unsafe.Add(a, uint32(A)+316))
	if f != l {
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
		B = 24931
		*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(B)
		n = 1
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
		g = n
	} else {
		g = j
	}
	w = *(*int64)(unsafe.Add(a, uint32(e+24)))
	if w&-4294967296 != -523986010112 {
		h = base.I32_wrap_i64(w)
	} else {
		h = 0
	}
	if l != h {
		i = g + 1
		o = d + i<<3
		*(*int32)(unsafe.Add(a, uint32(o-4))) = h
		C = 30062
		*(*uint16)(unsafe.Add(a, uint32(o-8))) = uint16(C)
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
		p = i
	} else {
		p = g
	}
	if l3&255 != 0 {
		if uint32(l2) <= 3 {
			D = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
			E = *(*int32)(unsafe.Add(a, uint32(D+l2<<2)+752))
			q = E
		} else {
			q = l3
		}
		r = p + 1
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
		s = d + r<<3
		*(*int32)(unsafe.Add(a, uint32(s-4))) = q
		F = 25448
		*(*uint16)(unsafe.Add(a, uint32(s-8))) = uint16(F)
	} else {
	}
	x = *(*int64)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 24
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if x&-4294967296 != -523986010112 {
		t = base.I32_wrap_i64(x)
	} else {
		t = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	m.StepsLeft = c - 1
	H = Fn7574(m, l0, b+16, b+32)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25524904
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d != u {
		m.StepsLeft = c - 1
		Fn1062(m, u)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = b + 112
	m.StepsLeft = c
	return H
}
func Fn7619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, c, B, i, C, D, j, k, l, E, n, o, p, F, q int32
	var G, r, s, H, d, t, g, u, f, v, w, I, h, x, J, K int32
	var y, L, z int64
	e = 0
	y = 0
	A = m.G0
	c = A - 96
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 8
	C = *(*int32)(unsafe.Add(a, uint32(B-i)))
	L = *(*int64)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0 + 24
	*(*uint32)(unsafe.Add(a, uint32(c)+92)) = uint32(L)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = z
	j = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	k = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	l = c + i
	m.StepsLeft = b - 1
	E = Fn7572(m, l0, c+92, l)
	a = m.M
	b = m.StepsLeft
	if E == e {
		d = e
		goto a
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn2203(m, n, l)
	a = m.M
	b = m.StepsLeft
	if o&n != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = b - 1
	s = Fn7637(m, l0, 8637760, c+8)
	a = m.M
	b = m.StepsLeft
	if s == r {
		d = r
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(H-16))) = base.I64_extend_i32_u(s) | -498216206336
	d = 1
a:
	t = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	if t != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if u != 0 {
		goto e
	}
	h = g
f:
	if h != k {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j != x {
		goto i
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)+84))
	K = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	m.G0 = c + 96
	m.StepsLeft = b
	return d
b:
	switch o&254 - 2 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 4:
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if l0 != 0 {
		goto n
	}
o:
	d = 0
	goto a
l:
	p = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, p, 1)
	a = m.M
	b = m.StepsLeft
	d = p
	goto a
k:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = F + q
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = G - q
	goto o
c:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	f = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if v != 0 {
		goto q
	}
r:
	w = f + 4
	if uint32(w) < uint32(g+u<<2) {
		f = w
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h = I
	goto f
q:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto r
g:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto j
}
func Fn7646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var d, aE, aF, n, aG, S, o, x, p, aH, T, q, y, r, aI, z int32
	var s, A, t, aJ, U, V, e, f, k, aK, u, B, aL, W, X, Y int32
	var Z, C, aa, D, h, i, v, ab, aM, ac, ad, E, b, ae, j, F int32
	var aN, G, aO, af, ag, g, l, H, I, aP, ah, J, K, aQ, ai, aj int32
	var L, w, N, ak, O, P, Q, R, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	_, _ = aO, aQ
	d = 0
	if uint32(l1) < 4 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if aE == 45 {
		b = 2
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if aF == 45 {
		b = 3
		goto d
	}
	n = 0
	if base.B2i32(l2&3 == n)|base.B2i32(l1 == n) == n {
		goto m
	}
	e = l2
	f = l1
	k = base.B2i32(l1 != n)
b:
	if k == 0 {
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(45 == aK)|base.B2i32(uint32(f) < 4) == 0 {
		goto n
	}
	aa = e
	D = f
o:
	if D == 0 {
		goto e
	}
	h = aa
	i = D
a:
	v = h
	ab = i
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 45 == aM {
		goto q
	}
	ac = 1
	ad = ab - ac
	if ad != 0 {
		v = v + ac
		ab = ad
		goto p
	}
e:
	E = 0
r:
	if E == 0 {
		goto c
	}
	b = E - l2
d:
	if uint32(l1) <= uint32(b) {
		goto s
	}
	j = b + 1
	F = b + 5
	if F == l1 {
		goto f
	}
	if uint32(l1) <= uint32(F) {
		goto t
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l2+F))))
	if aN == 45 {
		goto f
	}
	g = j
	l = d
g:
	if uint32(l1) <= uint32(g) {
		w = 0
		N = d
		goto h
	}
	H = 2
	I = g + H
	if I == l1 {
		L = H
		goto i
	}
	if uint32(l1) <= uint32(I) {
		goto j
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l2+I))))
	if aP != 45 {
		goto u
	}
	L = H
i:
	w = g
	N = L
h:
	if l == 0 {
		goto v
	}
	O = 4
	P = int32(uint32(l) >> 8)
	Q = l
	R = 1
w:
	if w == 0 {
		goto x
	}
	aw = b
	ax = R
	ay = w
	az = O
	aA = N
	aB = P
	aC = Q
	aD = 1
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC&255 | aB<<8
	m.StepsLeft = c
	return
k:
	av = 0
	aw = ap
	ax = aq
	ay = au
	az = ar
	aA = av
	aB = as
	aC = at
	aD = av
	goto y
l:
	ap = am
	aq = ao
	ar = an
	as = d
	at = d
	au = 0
	goto k
c:
	al = 0
	am = l1
	an = al
	ao = al
	goto l
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aG == 45 {
		goto z
	}
	S = 1
	o = l1 - S
	x = 0
	p = l2 + S
	if base.B2i32(p&3 == x)|base.B2i32(o == x) != 0 {
		e = p
		f = o
		k = base.B2i32(o != x)
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aH == 45 {
		h = p
		i = o
		goto a
	}
	T = 2
	q = l1 - T
	y = 0
	r = l2 + T
	if base.B2i32(r&3 == y)|base.B2i32(q == y) != 0 {
		e = r
		f = q
		k = base.B2i32(q != y)
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aI == 45 {
		h = r
		i = q
		goto a
	}
	z = 3
	s = l1 - z
	A = 0
	t = l2 + z
	if base.B2i32(t&z == A)|base.B2i32(s == A) != 0 {
		e = t
		f = s
		k = base.B2i32(s != A)
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aJ == 45 {
		h = t
		i = s
		goto a
	}
	U = 4
	V = l1 - U
	e = l2 + U
	f = V
	k = base.B2i32(V != 0)
	goto b
z:
	h = l2
	i = l1
	goto a
n:
	u = e
	B = f
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	W = aL ^ 757935405
	X = -2139062144
	if (16843008-W|W)&X != X {
		h = u
		i = B
		goto a
	}
	Y = 4
	Z = u + Y
	C = B - Y
	if 3 < uint32(C) {
		u = Z
		B = C
		goto A
	}
	aa = Z
	D = C
	goto o
q:
	E = v
	goto r
s:
	ae = 0
	am = b
	an = ae
	ao = ae
	goto l
j:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ah = 3
	J = g + ah
	if J == l1 {
		L = ah
		goto i
	}
	if uint32(l1) <= uint32(J) {
		goto j
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2+J))))
	aQ = base.B2i32(K == 45)
	if K == 45 {
		goto B
	}
	ai = 0
C:
	if K == 45 {
		goto D
	}
	aj = 0
E:
	w = ai
	N = aj
	goto h
F:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if uint32(l1) <= uint32(j) {
		goto F
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2+j))))
	aO = base.B2i32(uint32((G&223-65)&255) < 26)
	if uint32((G&223-65)&255) < 26 {
		goto G
	}
	af = j
H:
	if uint32((G&223-65)&255) < 26 {
		goto I
	}
	ag = 0
J:
	g = af
	l = ag
	goto g
t:
	g = j
	l = d
	goto g
G:
	af = b + 6
	goto H
I:
	ag = j
	goto J
B:
	ai = g
	goto C
D:
	aj = 3
	goto E
v:
	ak = 0
	O = ak
	P = d
	Q = d
	R = ak
	goto w
x:
	ap = b
	aq = R
	ar = O
	as = P
	at = Q
	au = 0
	goto k
}
func Fn7709(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E int64
	var c, F, al, am, an, ao, ap, aq, ar, as, at, G, o, au, H, av int32
	var h, aw, ax, ay, az, aA, aB, aC, aD, I, p, aE, J, aF, i, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, K, q, aO, L, d, N, O, aP, aQ int32
	var P, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, r, s, bd, Q, e, R, S, be, bf int32
	var T, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, t, u, bC, U, f, V, W, bD, bE int32
	var X, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, v, w, b1, Y, g, Z, aa, b2, b3 int32
	var ab, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, x, y, cq, ac, cr, z, cs, ct, k int32
	var cu, ad, cv, cw, cx, ae, cy, A, cz, cA, cB, cC, l, cD, af, cE int32
	var cF, cG, ag, cH, j, cI, cJ, cK, cL, cM, cN, cO, cP, ah, B, cQ int32
	var ai, cR, C, cS, cT, cU, cV, n, cW, aj, cX, cY, cZ, ak int32
	D = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	if D&-4294967296 == -523986010112 {
		goto h
	}
	c = base.I32_wrap_i64(D)
	if c == 0 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	if E&-4294967296 != -523986010112 {
		goto m
	}
	F = 0
n:
	switch F & 255 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
h:
	m.StepsLeft = b
	return
q:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cH != 0 {
		goto r
	}
s:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if cR == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C == 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cS != 0 {
		goto t
	}
u:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cU != 0 {
		goto v
	}
w:
	if C == 25338986 {
		goto a
	}
	n = C - 8
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = cW - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cX != 0 {
		goto x
	}
y:
	if n == -1 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ak
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
p:
	av = *(*int32)(unsafe.Add(a, uint32(c)+960))
	if av != 0 {
		goto z
	}
A:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+820))
	if aF != 0 {
		goto B
	}
C:
	d = c + 20
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N == 2 {
		goto d
	}
	if N == 0 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < aR {
		goto E
	}
F:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aT != 0 {
		goto G
	}
H:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aV != 0 {
		goto I
	}
J:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aX != 0 {
		goto K
	}
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aZ != 0 {
		goto M
	}
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if a1 != 0 {
		goto O
	}
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if a3 != 0 {
		goto Q
	}
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if a5 != 0 {
		goto S
	}
T:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if a7 != 0 {
		goto U
	}
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if a9 != 0 {
		goto W
	}
X:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if bb != 0 {
		goto Y
	}
Z:
	r = P
aa:
	if r == 25338986 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25338986
	s = r - 8
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = bd - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	if Q != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn278(m, s)
	a = m.M
	b = m.StepsLeft
d:
	e = c + 220
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == 2 {
		goto e
	}
	if R == 0 {
		goto ab
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if T == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < bg {
		goto ac
	}
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bi != 0 {
		goto ae
	}
af:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bk != 0 {
		goto ag
	}
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bm != 0 {
		goto ai
	}
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if bo != 0 {
		goto ak
	}
al:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if bq != 0 {
		goto am
	}
an:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if bs != 0 {
		goto ao
	}
ap:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if bu != 0 {
		goto aq
	}
ar:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if bw != 0 {
		goto as
	}
at:
	by = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if by != 0 {
		goto au
	}
av:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if bA != 0 {
		goto aw
	}
ax:
	t = T
ay:
	if t == 25338986 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25338986
	u = t - 8
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	U = bC - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn278(m, u)
	a = m.M
	b = m.StepsLeft
e:
	f = c + 420
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V == 2 {
		goto f
	}
	if V == 0 {
		goto az
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < bF {
		goto aA
	}
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bH != 0 {
		goto aC
	}
aD:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bJ != 0 {
		goto aE
	}
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if bL != 0 {
		goto aG
	}
aH:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if bN != 0 {
		goto aI
	}
aJ:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if bP != 0 {
		goto aK
	}
aL:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if bR != 0 {
		goto aM
	}
aN:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if bT != 0 {
		goto aO
	}
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+152))
	if bV != 0 {
		goto aQ
	}
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if bX != 0 {
		goto aS
	}
aT:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if bZ != 0 {
		goto aU
	}
aV:
	v = X
aW:
	if v == 25338986 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25338986
	w = v - 8
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn278(m, w)
	a = m.M
	b = m.StepsLeft
f:
	g = c + 620
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z == 2 {
		goto g
	}
	if Z == 0 {
		goto aX
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ab == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < b4 {
		goto aY
	}
aZ:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if b6 != 0 {
		goto a0
	}
a1:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if b8 != 0 {
		goto a2
	}
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if ca != 0 {
		goto a4
	}
a5:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if cc != 0 {
		goto a6
	}
a7:
	ce = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if ce != 0 {
		goto a8
	}
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if cg != 0 {
		goto ba
	}
bb:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if ci != 0 {
		goto bc
	}
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+152))
	if ck != 0 {
		goto be
	}
bf:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+168))
	if cm != 0 {
		goto bg
	}
bh:
	co = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if co != 0 {
		goto bi
	}
bj:
	x = ab
bk:
	if x == 25338986 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25338986
	y = x - 8
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = cq - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	if ac != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn278(m, y)
	a = m.M
	b = m.StepsLeft
g:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if cr == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cs != 0 {
		goto bl
	}
bm:
	if z == 25338986 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25338986
	k = z - 8
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = cu - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cv != 0 {
		goto bn
	}
bo:
	if k == -1 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = cx - 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	if ae != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
b:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+904))
	if cy == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+908))
	if A == 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+920))
	if cz != 0 {
		goto bp
	}
bq:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+932))
	if cB != 0 {
		goto br
	}
bs:
	if A == 25338986 {
		goto c
	}
	l = A - 8
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	af = cD - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cE != 0 {
		goto bt
	}
bu:
	if l == -1 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = cG - 1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ag
	if ag != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
o:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al != 0 {
		goto bv
	}
bw:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
m:
	F = base.I32_wrap_i64(E)
	goto n
bv:
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if am != 0 {
		goto bx
	}
by:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ao != 0 {
		goto bz
	}
bA:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq != 0 {
		goto bB
	}
bC:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if as != 0 {
		goto bD
	}
bE:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 25338986 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25338986
	o = G - 8
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	H = au - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn278(m, o)
	a = m.M
	b = m.StepsLeft
i:
	goto bw
bx:
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto by
bz:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto bA
bB:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto bC
bD:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto bE
z:
	h = c + 960
	aw = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if aw != 0 {
		goto bF
	}
bG:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if ay != 0 {
		goto bH
	}
bI:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aA != 0 {
		goto bJ
	}
bK:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aC != 0 {
		goto bL
	}
bM:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I == 25338986 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 25338986
	p = I - 8
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	J = aE - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	if J != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn278(m, p)
	a = m.M
	b = m.StepsLeft
j:
	goto A
bF:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+28))
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto bG
bH:
	az = *(*int32)(unsafe.Add(a, uint32(h)+40))
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto bK
bL:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto bM
B:
	i = c + 820
	aG = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if aG != 0 {
		goto bN
	}
bO:
	aI = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if aI != 0 {
		goto bP
	}
bQ:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aK != 0 {
		goto bR
	}
bS:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aM != 0 {
		goto bT
	}
bU:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if K == 25338986 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 25338986
	q = K - 8
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	L = aO - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	if L != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn278(m, q)
	a = m.M
	b = m.StepsLeft
k:
	goto C
bN:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+28))
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+40))
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto bQ
bR:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	goto bS
bT:
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	goto bU
D:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aP != 0 {
		goto bV
	}
bW:
	r = O
	goto aa
bV:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto bW
E:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+160))
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+180))
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto Z
ab:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if be != 0 {
		goto bX
	}
bY:
	t = S
	goto ay
bX:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto bY
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+48))
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+68))
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	br = *(*int32)(unsafe.Add(a, uint32(e)+88))
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+124))
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+144))
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+160))
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+180))
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	goto ax
az:
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bD != 0 {
		goto bZ
	}
b0:
	v = W
	goto aW
bZ:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	goto b0
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+48))
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+68))
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+88))
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+104))
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	goto aN
aO:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+124))
	m.StepsLeft = b - 1
	Fn1062(m, bU)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+144))
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+180))
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
	goto aV
aX:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aa == 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if b2 != 0 {
		goto b1
	}
b2:
	x = aa
	goto bk
b1:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	goto b2
aY:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	Fn1062(m, b7)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
	goto a3
a4:
	cb = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+68))
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+88))
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+104))
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+124))
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	goto bd
be:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+144))
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+160))
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+180))
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
	goto bj
bl:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, ct)
	a = m.M
	b = m.StepsLeft
	goto bm
bn:
	cw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
	goto bo
bp:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+912))
	m.StepsLeft = b - 1
	Fn1062(m, cA)
	a = m.M
	b = m.StepsLeft
	goto bq
br:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+924))
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
	goto bs
bt:
	cF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	Fn1062(m, cF)
	a = m.M
	b = m.StepsLeft
	goto bu
r:
	j = c + 56
	cI = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if cI != 0 {
		goto b3
	}
b4:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if cK != 0 {
		goto b5
	}
b6:
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cM != 0 {
		goto b7
	}
b8:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if cO != 0 {
		goto b9
	}
ca:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if ah == 25338986 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25338986
	B = ah - 8
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	ai = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	if ai != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn278(m, B)
	a = m.M
	b = m.StepsLeft
l:
	goto s
b3:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
	goto b4
b5:
	cL = *(*int32)(unsafe.Add(a, uint32(j)+40))
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	goto b6
b7:
	cN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto b8
b9:
	cP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	goto ca
t:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, cT)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn1062(m, cV)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	cY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn1062(m, cY)
	a = m.M
	b = m.StepsLeft
	goto y
}
func Fn7788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, K, L, t, N, u, v, O, c, P, Q, R, e, w int32
	var f, x, k, y, l, z, n, S, g, A, q, T, o, r, B, C int32
	var D, U, V, E, W, X, Y, Z, aa, ab, ac, ad, ae, af, F, i int32
	var ag, ah, G, ai, aj, j, ak, H, al, am, s int32
	var p int64
	var h float64
	I = m.G0
	d = I - 48
	m.G0 = d
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch J {
	case 0:
		goto e
	case 1:
		c = 2
		goto a
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return s
a:
	P = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	m.StepsLeft = b - 1
	e = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 10
	goto a
s:
	c = 17
	goto a
r:
	c = 16
	goto a
q:
	c = 3
	goto a
p:
	c = 15
	goto a
o:
	c = 14
	goto a
n:
	c = 12
	goto a
m:
	c = 7
	goto a
l:
	c = 11
	goto a
k:
	c = 1
	goto a
j:
	c = 6
	goto a
i:
	c = 5
	goto a
h:
	c = 9
	goto a
g:
	c = 8
	goto a
e:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = base.I32_rem_s(t, int32(100))
	if N != 0 {
		goto u
	}
	u = 15
v:
	if u&t != 0 {
		goto w
	}
	v = 25534708
x:
	O = *(*int32)(unsafe.Add(a, uint32(L<<2+v-4)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(K+O) | -541165879296
	s = 1
	goto b
u:
	u = 3
	goto v
w:
	v = 25534656
	goto x
y:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = k >> 31
	if 300001 <= uint32(k^y-y) {
		goto z
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, d+16, k, ad, ae, f)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if af == 0 {
		goto A
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ag = Fn355(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(ag) | -541165879296
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = 1
	ai = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ah))), base.Ui32(G)))
	if ai == G {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	j = 1
c:
	if f == 0 {
		s = j
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	H = 1
	al = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ak))), base.Ui32(H)))
	if al == H {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	s = j
	goto b
G:
	x = 4
	m.StepsLeft = b - 1
	Fn193(m, x, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	m.StepsLeft = b - 1
	f = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if f == w {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto y
z:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p
	l = 0
	z = 16
	n = d + z
	h = base.F64_convert_i32_s(k)
	S = m.G0
	g = S - z
	m.G0 = g
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == l)|base.F64_ne(h, base.F64_trunc(h))) == l {
		goto H
	}
	X = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if X&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = 6
	*(*int64)(unsafe.Add(a, _consts[88])) = 94489280506
	Z = 101
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(Z)
	*(*int32)(unsafe.Add(a, _consts[90])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[91])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[92])) = 9
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	m.StepsLeft = b - 1
	Fn10886(m, h, g+4)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+ab))) = uint8(ac)
I:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, d, 1)
	a = m.M
	b = m.StepsLeft
	j = l
	goto c
H:
	A = d + 47
	q = base.I32_trunc_sat_f64_s(h)
	if 0 <= q {
		goto J
	}
	T = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(T)
	o = 0 - q
	r = d + 17
K:
	B = A - r
	if B <= 9 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	V = Fn622(m, r, o)
	a = m.M
	b = m.StepsLeft
	E = V
N:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(W)
	goto I
J:
	o = q
	r = n
	goto K
L:
	C = 1
	D = int32(uint32((32-base.I32_clz(o|C))*1233) >> 12)
	U = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[95])))
	if B < D-base.B2i32(uint32(o) < uint32(U))+C {
		E = A
		goto N
	}
	goto M
A:
	F = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, F, 1)
	a = m.M
	b = m.StepsLeft
	j = F
	goto c
B:
	j = 0
	goto c
C:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn349(m, aj)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn349(m, am)
	a = m.M
	b = m.StepsLeft
	goto F
}
func Fn7845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, c, aF, aG, v, g, b7, b8, b9, ca, V, aH int32
	var K, W, aI, aJ, X, cb, aK, L, N, Y, aL, cc, cd, w, aM, aN int64
	var Z, aO, aP, aQ, h, aR, aS, aa, f, x, aT, aU, aV, i, ab, aW int64
	var p, aX, ac, O, aY, q, aZ, a0, a1, a2, a3, a4, ad, y, a5, a6 int64
	var ae, af, a7, z, ag, a8, a9, ah, ba, ai, A, e, bb, P, r, bc int64
	var d, bd, be, bf, bg, bh, Q, aj, B, bi, bj, ak, al, bk, C, am int64
	var bl, bm, an, bn, bo, bp, bq, br, bs, ao, bt, bu, bv, bw, ap, D int64
	var bx, by, aq, ar, bz, E, as, bA, bB, at, bC, au, s, ce, R, av int64
	var bD, aw, bE, F, bF, ax, ay, bG, t, bH, bI, bJ, bK, bL, az, G int64
	var bM, bN, aA, bO, bP, H, aB, bQ, bR, bS, aC, S, bT, bU, j, u int64
	var bV, I, aD, bW, bX, J, bY, bZ, b0, T, b1, b2, b3, b4, k, l int64
	var n, o, cf, aE, cg, b5, b6 int64
	_, _ = b8, b9
	U = m.G0
	c = U + -64
	m.G0 = c
	aF = l3 - 5
	if uint32(aF) < 7 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(b, _consts[1])) = 8602406
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = *(*int64)(unsafe.Add(b, uint32(l1)))
	W = 1000000000
	aI = K * W
	aG = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aJ = aI + base.I64_extend_i32_s(aG)
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = aJ
	X = 32
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = base.I64_extend_i32_u(base.B2i32(uint64(aJ) < uint64(aI))) + (base.I64_extend_i32_s(aG>>31) + K>>63&-1000000000 + int64(uint64(int64(uint64(K)>>(uint(X)%64))*W+int64(uint64(K&4294967295*W)>>(uint(X)%64)))>>(uint(X)%64)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	cb = *(*int64)(unsafe.Add(b, uint32(aF<<3)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(c))) = cb * base.I64_extend_i32_u(l2)
	if 9 <= uint32(l4) {
		goto e
	}
	v = U + -32
	g = U + -48
	b7 = *(*int32)(unsafe.Add(b, uint32(l4<<2)+uint32(_consts[100])))
	m.StepsLeft = a - 1
	Fn8051(m, v, g, c, b7)
	b = m.M
	a = m.StepsLeft
	aK = 0
	L = *(*int64)(unsafe.Add(b, uint32(c)))
	N = *(*int64)(unsafe.Add(b, uint32(c)+32))
	Y = L * N
	if Y != aK {
		goto f
	}
	aL = aK
g:
	cc = *(*int64)(unsafe.Add(b, uint32(c)+8))
	cd = *(*int64)(unsafe.Add(b, uint32(c)+40))
	w = 32
	aM = int64(uint64(L) >> (uint(w) % 64))
	aN = int64(uint64(N) >> (uint(w) % 64))
	Z = 4294967295
	aO = L & Z
	aP = N & Z
	aQ = int64(uint64(aO*aP)>>(uint(w)%64)) + aO*aN
	h = cc*N + L*cd + aM*aN + int64(uint64(aQ)>>(uint(w)%64)) + int64(uint64(aP*aM+aQ&Z)>>(uint(w)%64))
	b8 = base.B2i32(h < 0)
	if h < 0 {
		goto h
	}
	aR = h
i:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = aR
	if h < 0 {
		goto j
	}
	aS = Y
k:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = aS
	aa = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(b, uint32(c))) = 1000000000
	f = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if f == aa {
		goto l
	}
	au = *(*int64)(unsafe.Add(b, uint32(g)))
	s = base.I64_clz(f)
	ca = base.B2i32(s == 0)
	if ca == 0 {
		goto m
	}
	R = f
n:
	av = *(*int64)(unsafe.Add(b, uint32(g)+8))
	bD = int64(uint64(av) >> 1)
	if uint64(bD) < uint64(R) {
		goto o
	}
	aC = -1
p:
	S = 0
	if s == 0 {
		goto q
	}
	bT = int64(uint64(aC) >> (uint(64-s) % 64))
r:
	bU = bT<<1 | int64(uint64(aC<<(uint(s)%64))>>63)
	j = bU - base.I64_extend_i32_u(base.B2i32(bU != 0))
	u = *(*int64)(unsafe.Add(b, uint32(c)))
	bV = j * u
	I = au - bV
	aD = 4294967295
	bW = j & aD
	bX = u & aD
	J = 32
	bY = int64(uint64(j) >> (uint(J) % 64))
	bZ = int64(uint64(bW*bX)>>(uint(J)%64)) + bX*bY
	b0 = int64(uint64(u) >> (uint(J) % 64))
	T = av - base.I64_extend_i32_u(base.B2i32(uint64(au) < uint64(bV))) - (int64(uint64(bZ)>>(uint(J)%64)) + (bY*b0 + j*f) + int64(uint64(bW*b0+bZ&aD)>>(uint(J)%64)))
	if f != T {
		goto s
	}
	if uint64(u) <= uint64(I) {
		goto b
	}
	k = f
	l = I
	n = j
	o = S
a:
	*(*int64)(unsafe.Add(b, uint32(v)+24)) = k
	*(*int64)(unsafe.Add(b, uint32(v)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(v))) = n
	cf = *(*int64)(unsafe.Add(b, uint32(c)+32))
	aE = h >> 63
	cg = *(*int64)(unsafe.Add(b, uint32(c)+48))
	b5 = aE ^ cg - aE
	V = base.I32_wrap_i64(b5)
	if V < 0 {
		goto t
	}
	aH = V
u:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = aH
	b6 = 63
	*(*int64)(unsafe.Add(b, uint32(l0))) = aE ^ cf + int64(uint64(h)>>(uint(b6)%64)) + b5<<32>>(uint(b6)%64)
	m.G0 = c - -64
	m.StepsLeft = a
	return
f:
	aL = -1
	goto g
h:
	aR = aL - h
	goto i
j:
	aS = 0 - Y
	goto k
c:
	b4 = 0
	k = b4
	l = b2
	n = b3
	o = b4
	goto a
l:
	x = *(*int64)(unsafe.Add(b, uint32(g)+8))
	if x == 0 {
		goto v
	}
	i = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(x) < uint64(i) {
		goto w
	}
	if i == 0 {
		goto x
	}
	A = 0
	e = base.I64_clz(i)
	bb = A - e
	b9 = base.B2i32(e == A)
	if e == A {
		goto y
	}
	P = int64(uint64(x) >> (uint(bb) % 64))
z:
	r = i << (uint(e) % 64)
	bc = 32
	d = int64(uint64(r) >> (uint(bc) % 64))
	bd = base.I64_div_u_s(P, d)
	be = x << (uint(e) % 64)
	bf = 4294967295
	bg = be & bf
	bh = int64(uint64(be) >> (uint(bc) % 64))
	Q = r & bf
	aj = P - bd*d
	B = bd
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(B) <= 4294967295)&base.B2i32(uint64(B*Q) <= uint64(aj<<32|bh)) == 0 {
		goto B
	}
	ak = B
C:
	al = P<<32 | bh - ak*r
	bk = base.I64_div_u_s(al, d)
	C = bk
	am = al - bk*d
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(C) <= 4294967295)&base.B2i32(uint64(C*Q) <= uint64(am<<32|bg)) == 0 {
		goto E
	}
	an = C
F:
	bn = 32
	bo = an + ak<<(uint(bn)%64)
	bp = int64(uint64(al<<(uint(bn)%64)|bg-an*r) >> (uint(e) % 64))
	if uint64(i) <= uint64(bp) {
		goto G
	}
	br = *(*int64)(unsafe.Add(b, uint32(g)))
	if e == A {
		goto H
	}
	bs = int64(uint64(br) >> (uint(bb) % 64))
I:
	ao = bp<<(uint(e)%64) | bs
	bt = base.I64_div_u_s(ao, d)
	bu = br << (uint(e) % 64)
	bv = bu & 4294967295
	bw = int64(uint64(bu) >> 32)
	ap = ao - bt*d
	D = bt
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(D) <= 4294967295)&base.B2i32(uint64(D*Q) <= uint64(ap<<32|bw)) == 0 {
		goto K
	}
	aq = D
L:
	ar = ao<<32 | bw - aq*r
	bz = base.I64_div_u_s(ar, d)
	E = bz
	as = ar - bz*d
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(E) <= 4294967295)&base.B2i32(uint64(E*Q) <= uint64(as<<32|bv)) == 0 {
		goto N
	}
	at = E
O:
	bC = 32
	k = 0
	l = int64(uint64(ar<<(uint(bC)%64)|bv-at*r) >> (uint(e) % 64))
	n = at + aq<<(uint(bC)%64)
	o = bo
	goto a
v:
	aT = *(*int64)(unsafe.Add(b, uint32(g)))
	aU = *(*int64)(unsafe.Add(b, uint32(c)))
	aV = base.I64_div_u_s(aT, aU)
	b2 = aT - aV*aU
	b3 = aV
	goto c
w:
	ab = 0
	aW = *(*int64)(unsafe.Add(b, uint32(g)))
	p = base.I64_clz(i)
	if p == ab {
		goto P
	}
	aX = int64(uint64(aW) >> (uint(ab-p) % 64))
Q:
	ac = aX | x<<(uint(p)%64)
	O = i << (uint(p) % 64)
	aY = 32
	q = int64(uint64(O) >> (uint(aY) % 64))
	aZ = base.I64_div_u_s(ac, q)
	a0 = aW << (uint(p) % 64)
	a1 = 4294967295
	a2 = a0 & a1
	a3 = int64(uint64(a0) >> (uint(aY) % 64))
	a4 = O & a1
	ad = ac - aZ*q
	y = aZ
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(y) <= 4294967295)&base.B2i32(uint64(y*a4) <= uint64(ad<<32|a3)) == 0 {
		goto S
	}
	ae = y
T:
	af = ac<<32 | a3 - ae*O
	a7 = base.I64_div_u_s(af, q)
	z = a7
	ag = af - a7*q
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(z) <= 4294967295)&base.B2i32(uint64(z*a4) <= uint64(ag<<32|a2)) == 0 {
		goto V
	}
	ah = z
W:
	ba = 32
	b2 = int64(uint64(af<<(uint(ba)%64)|a2-ah*O) >> (uint(p) % 64))
	b3 = ah + ae<<(uint(ba)%64)
	goto c
P:
	aX = ab
	goto Q
S:
	a5 = y - 1
	a6 = ad + q
	if uint64(a6) < 4294967296 {
		ad = a6
		y = a5
		goto R
	}
	ae = a5
	goto T
V:
	a8 = z - 1
	a9 = ag + q
	if uint64(a9) < 4294967296 {
		z = a8
		ag = a9
		goto U
	}
	ah = a8
	goto W
x:
	ai = -1
	k = aa
	l = ai
	n = ai
	o = ai
	goto a
y:
	P = A
	goto z
B:
	bi = B - 1
	bj = aj + d
	if uint64(bj) < 4294967296 {
		aj = bj
		B = bi
		goto A
	}
	ak = bi
	goto C
E:
	bl = C - 1
	bm = d + am
	if uint64(bm) < 4294967296 {
		C = bl
		am = bm
		goto D
	}
	an = bl
	goto F
G:
	bq = -1
	k = 0
	l = bq
	n = bq
	o = bo
	goto a
H:
	bs = 0
	goto I
K:
	bx = D - 1
	by = ap + d
	if uint64(by) < 4294967296 {
		ap = by
		D = bx
		goto J
	}
	aq = bx
	goto L
N:
	bA = E - 1
	bB = d + as
	if uint64(bB) < 4294967296 {
		E = bA
		as = bB
		goto M
	}
	at = bA
	goto O
m:
	ce = *(*int64)(unsafe.Add(b, uint32(c)))
	R = f<<(uint(s)%64) | int64(uint64(int64(uint64(ce)>>1))>>(uint(s^-1)%64))
	goto n
o:
	aw = 0
	bE = av<<63 | int64(uint64(au)>>1)
	F = base.I64_clz(R)
	if F == aw {
		goto X
	}
	bF = int64(uint64(bE) >> (uint(aw-F) % 64))
Y:
	ax = bF | bD<<(uint(F)%64)
	ay = R << (uint(F) % 64)
	bG = 32
	t = int64(uint64(ay) >> (uint(bG) % 64))
	bH = base.I64_div_u_s(ax, t)
	bI = bE << (uint(F) % 64)
	bJ = 4294967295
	bK = int64(uint64(bI) >> (uint(bG) % 64))
	bL = ay & bJ
	az = ax - bH*t
	G = bH
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(G) <= 4294967295)&base.B2i32(uint64(G*bL) <= uint64(az<<32|bK)) == 0 {
		goto aa
	}
	aA = G
ab:
	bO = ax<<32 | bK - aA*ay
	bP = base.I64_div_u_s(bO, t)
	H = bP
	aB = bO - bP*t
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(H) <= 4294967295)&base.B2i32(uint64(H*bL) <= uint64(aB<<32|bI&bJ)) == 0 {
		goto ad
	}
	bS = H
ae:
	aC = bS + aA<<32
	goto p
X:
	bF = aw
	goto Y
aa:
	bM = G - 1
	bN = az + t
	if uint64(bN) < 4294967296 {
		az = bN
		G = bM
		goto Z
	}
	aA = bM
	goto ab
ad:
	bQ = H - 1
	bR = aB + t
	if uint64(bR) < 4294967296 {
		H = bQ
		aB = bR
		goto ac
	}
	bS = bQ
	goto ae
q:
	bT = S
	goto r
b:
	if uint64(I) < uint64(u) {
		goto af
	}
	b1 = 0
ag:
	k = b1 - f + T
	l = I - u
	n = j + 1
	o = S
	goto a
s:
	if uint64(f) <= uint64(T) {
		goto b
	}
	k = T
	l = I
	n = j
	o = S
	goto a
af:
	b1 = -1
	goto ag
t:
	aH = V + 1000000000
	goto u
}
func Fn7922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, t, H, u, I, v, j, g, w, x, y, z, k, l, A, n int64
	var o int64
	var J, b, B, d, K, p, C, e, q, D, L, E, F, r, G, N int32
	var s, O, h, i, P, Q int32
	f = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	if l1 != 0 {
		goto g
	}
	B = 8637704
h:
	m.StepsLeft = c - 1
	d = Fn5385(m, l0, B)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	if d == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 3 <= uint32(p) {
		goto j
	}
	F = d + 8
	switch p - 1 {
	case 0:
		u = f
		G = F
		goto d
	case 1:
		t = f
		r = F
		goto e
	default:
		v = f
		j = f
	}
k:
	g = 1000000000
	w = base.I64_div_u_s(j, g)
	x = 32
	y = (j-w*g)<<(uint(x)%64) | v
	z = base.I64_div_u_s(y, g)
	k = z + w<<(uint(x)%64)
	l = y - z*g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if N&8 == 0 {
		n = k
		o = l
		goto f
	}
	if l == 0 {
		goto l
	}
	n = k ^ -1
	o = 1000000000 - l
f:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	O = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = c - 1
	h = Fn6851(m, l0, 25536296, 8637760, b+16)
	a = m.M
	c = m.StepsLeft
	if h == s {
		i = s
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h+24))) = o | -541165879296
	*(*float64)(unsafe.Add(a, uint32(h+16))) = base.F64_convert_i64_s(n)
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h) | -498216206336
	i = 1
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	m.G0 = b + 32
	m.StepsLeft = c
	return i
g:
	B = l2 + 16
	goto h
i:
	i = 0
	goto a
d:
	I = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	v = I
	j = u
	goto k
e:
	H = int64(*(*uint32)(unsafe.Add(a, uint32(r)+4)))
	u = t | H
	G = r
	goto d
b:
	t = base.I64_extend_i32_u(q) << 32
	r = e
	goto e
j:
	if p != 3 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C != 0 {
		goto m
	}
	e = 4
n:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(q) < 468 {
		goto b
	}
	if q != 468 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(D) < 1612066641 {
		goto b
	}
	if D != 1612066641 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(L) < 1862270977 {
		goto b
	}
c:
	E = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 730, E, 1)
	a = m.M
	c = m.StepsLeft
	i = E
	goto a
m:
	e = C
	goto n
l:
	A = 0
	n = A - k
	o = A
	goto f
}
func Fn7946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, b, t, j, O, P, Q, R, u, v, w, S, T, U, x, f int32
	var i, d, y, h, z, V, W, A, k, l, n, B, X, Y, Z, aa int32
	var ab, ac, ad, ae, C, af, ag, ah, ai, aj, D, ak, e, al, E, F int32
	var am, an, G, o, H, ao, I, ap, aq, ar, as, g, J, K, p int32
	var q, at, au, r, L, s int64
	var av float64
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(base.B2i32(q == -506806140923))
	if q&-4294967296 != -498216206336 {
		goto e
	}
	j = base.I32_wrap_i64(q)
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 25536296 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if ai&48 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	aj = Fn5044(m, l0, 4250, 4260, b+12)
	a = m.M
	c = m.StepsLeft
	p = aj
f:
	m.G0 = b + 80
	m.StepsLeft = c
	return p
e:
	D = b + 12
	ak = m.G0
	e = ak - 32
	m.G0 = e
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	E = al - 16
	L = *(*int64)(unsafe.Add(a, uint32(E)))
	if L&-4294967296 == -498216206336 {
		goto h
	}
i:
	m.StepsLeft = c - 1
	o = Fn6416(m, l0, 1, E, 25355324)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = e + 32
	p = 0
	goto f
g:
	at = int64(*(*uint32)(unsafe.Add(a, uint32(j+24))))
	av = *(*float64)(unsafe.Add(a, uint32(j+16)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 52
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536236
	v = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	if l1 != 0 {
		goto j
	}
	w = 8637704
k:
	m.StepsLeft = c - 1
	S = Fn8288(m, l0, w, b+60)
	a = m.M
	c = m.StepsLeft
	if S != 0 {
		goto l
	}
	C = u
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	p = C
	goto f
j:
	w = t
	goto k
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	U = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	x = b - -64
	m.StepsLeft = c - 1
	f = Fn6851(m, l0, 25542440, 8637760, x)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	C = base.B2i32(f != 0)
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(f+24))) = at | -541165879296
	*(*float64)(unsafe.Add(a, uint32(f+16))) = base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(av))
	au = int64(*(*uint32)(unsafe.Add(a, uint32(b)+60)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au | -498216206336
	i = 2
	r = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = r
	if uint64(r) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if y != f {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(i) < uint32(h) {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+196))
	A = W + h
	if uint32(A) < uint32(i) {
		goto d
	}
	k = 3
	l = A
q:
	if uint32(i) < uint32(h) {
		goto r
	}
	n = h
s:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = n
	if uint32(k) < uint32(l) {
		goto t
	}
	B = k
u:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = B - n
v:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = base.I64_extend_i32_u(ac) | -539018395648
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(f) | -498216206336
	goto o
w:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto v
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if X != 1 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if Y != 0 {
		goto b
	}
	if y != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aa) < uint32(ab) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto b
p:
	z = 3
	if uint32(z) < uint32(h) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+196))
	k = z
	l = V + h
	goto q
r:
	n = i
	goto s
t:
	B = l
	goto u
x:
	m.StepsLeft = c - 1
	Z = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		goto w
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = c - 1
	H = Fn5683(m, l0, F, e+28)
	a = m.M
	c = m.StepsLeft
	if H != 0 {
		goto A
	}
B:
	J = *(*int32)(unsafe.Add(a, uint32(e)+28))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	if J == K {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, J)
	a = m.M
	c = m.StepsLeft
	goto c
h:
	F = base.I32_wrap_i64(L)
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	if base.B2i32(G == 25515568)|base.B2i32(G == 25515592) != 0 {
		goto z
	}
	goto i
A:
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	s = *(*int64)(unsafe.Add(a, uint32(ao-8)))
	if 18446743528248705024 <= uint64(s) {
		goto C
	}
	I = 0
D:
	switch I {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto E
	case 6:
		goto F
	case 8:
		goto G
	case 10:
		goto H
	case 12:
		goto I
	case 13:
		goto J
	case 14:
		goto K
	case 15:
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	c = m.StepsLeft
	goto B
G:
	g = 8477382
	goto a
H:
	g = 8534366
	goto a
I:
	ap = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = as
	goto a
J:
	g = 8411591
	goto a
L:
	g = 8479425
	goto a
K:
	g = 8493787
	goto a
E:
	g = 8480040
	goto a
F:
	g = 8529440
	goto a
C:
	I = base.I32_wrap_i64(int64(uint64(s)>>32)) & 15
	goto D
}
func Fn8165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, i, b, u, v, w, f, x, d, y, z, j, k, l, A, B int32
	var C, D, n, o, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, p, q, r, T, e int32
	var U, V, g int64
	var s, W, h float64
	t = m.G0
	i = 48
	b = t - i
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 52
	y = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	z = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	j = u + 8
	k = b + 44
	l = b + 24
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	n = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if n != 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	E = Fn6978(m, d, f, l, k, j)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if E != 0 {
		goto b
	}
	e = 0
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(P)+12)))
	if V<<32 != -523986010112 {
		goto e
	}
f:
	e = 1
	goto a
g:
	m.StepsLeft = c - 1
	J = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, f, l, k, j)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if J != 0 {
		goto b
	}
	e = 0
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o != 0 {
		goto g
	}
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if uint64(g) <= 18446743536838639615 {
		goto h
	}
	r = 0
	m.StepsLeft = c - 1
	T = Fn1672(m, p, q+8, b+16)
	a = m.M
	c = m.StepsLeft
	if T == r {
		e = r
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+16))
	h = W
i:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_add(base.F64_trunc(h), float64(0))
	goto f
h:
	if uint64(g) < 18446743528248705024 {
		goto k
	}
	s = base.F64_convert_i32_s(base.I32_wrap_i64(g))
l:
	h = s
	goto i
k:
	s = base.F64_reinterpret_i64(g)
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	m.StepsLeft = c - 1
	Fn11038(m, p, 725, b, 1)
	a = m.M
	c = m.StepsLeft
	e = 0
	goto a
}
func Fn8278(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var T, aG, b, r, g, h, C, aH, D, aI, l, aJ, E, aK, s, n int32
	var o, c, p, U, aL, F, aM, G, i, V, W, X, Y, Z, aa, t int32
	var aN, u, H, aO, f, I, v, ab, ac, ad, ae, af, ag, J, ah, ai int32
	var aP, K, aj, ak, al, am, aQ, aR, aS, L, w, an, e, N, O, j int32
	var P, ao, Q, k, x, y, ap, aq, ar, as, at, z, q, aT, au, A int32
	var av, aw, ax, ay, R, az, aA, aU, aV, aB int32
	var aC, S, B, aW, aD, aE, aF int64
	_ = aN
	T = 0
	aG = m.G0
	b = aG - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = r + 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(g) <= uint32(h) {
		goto s
	}
t:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 3345779523584
d:
	m.G0 = b + 16
	m.StepsLeft = d
	return
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	D = r + 2
	if uint32(h) < uint32(D) {
		l = g
		goto k
	}
	if uint32(h) <= uint32(g) {
		goto b
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(C+g<<1))))
	if aI != 33 {
		l = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	l = D
k:
	if uint32(h) < uint32(l+1) {
		goto l
	}
	if uint32(h) <= uint32(l) {
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(C+l<<1))))
	switch aJ - 43 {
	case 0:
		E = b
		goto m
	default:
	case 2:
		goto v
	}
	E = b + 2
m:
	if E-b == 2 {
		goto l
	}
	aK = m.G0
	s = aK - 16
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = n + 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(o) <= uint32(c) {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 3315714752512
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am != 0 {
		aB = am
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = aQ
	ax = aR
	aD = 0
	ay = aS
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = R + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(az) <= uint32(aA) {
		goto z
	}
o:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 3350074490880
	goto d
s:
	if uint32(h) <= uint32(r) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(C+r<<1))))
	if aH == 91 {
		goto u
	}
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB
	goto d
l:
	S = 0
	L = 782
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = w + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) < uint32(an) {
		A = L
		B = S
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = w
	j = an
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(e) <= uint32(O) {
		goto f
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N+O<<1))))
	if base.B2i32(base.B2i32(uint32((P&65503-65)&65535) < 26)|base.B2i32(P == 95) == 0)&base.B2i32(P != 46) != 0 {
		A = L
		B = S
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	ao = j + 1
	if uint32(ao) <= uint32(e) {
		goto B
	}
	as = ao
	at = j
C:
	z = as
	q = at
D:
	if uint32(e) < uint32(z) {
		goto p
	}
	if uint32(e) <= uint32(q) {
		goto f
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(N+q<<1))))
	if aT != 47 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	au = q + 2
	if uint32(au) <= uint32(e) {
		O = z
		j = au
		goto A
	}
	A = L
	B = S
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av != 0 {
		aB = av
		goto n
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)))
	aw = T
	ax = T
	aD = aW
	ay = 0
	goto y
v:
	E = b + 1
	goto m
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	G = 769
	i = n + 3
	if uint32(c) < uint32(i) {
		u = G
		goto g
	}
	if uint32(c) <= uint32(o) {
		goto a
	}
	V = p + o<<1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if 9 < uint32((W-48)&65535) {
		u = G
		goto g
	}
	X = c - o
	if uint32(X) <= uint32(c) {
		goto F
	}
	Y = 0
G:
	if Y == 1 {
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(V+2))))
	if 9 < uint32((Z-48)&65535) {
		u = G
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	aa = 15
	t = W&aa*10 + Z&aa
	aN = base.B2i32(uint32(t) < 24)
	if uint32(t) < 24 {
		goto H
	}
	u = 775
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	goto c
w:
	if uint32(c) <= uint32(n) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = p + n<<1
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	switch aL - 43 {
	case 0:
		F = s + 14
		goto q
	default:
	case 2:
		goto I
	}
	F = s + 16
q:
	if F-(s+14) != 2 {
		goto E
	}
	goto x
I:
	F = s + 15
	goto q
H:
	H = n + 4
	if uint32(c) < uint32(H) {
		f = i
		I = 0
		goto r
	}
	if uint32(c) <= uint32(i) {
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(p+i<<1))))
	if aO != 58 {
		f = i
		I = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	f = H
	I = 1
r:
	v = f + 2
	if uint32(c) < uint32(v) {
		goto h
	}
	if uint32(c) <= uint32(f) {
		goto a
	}
	ab = p + f<<1
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if 9 < uint32((ac-48)&65535) {
		goto h
	}
	ad = c - f
	if uint32(ad) <= uint32(c) {
		goto J
	}
	ae = 0
K:
	if ae == 1 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ab+2))))
	if 9 < uint32((af-48)&65535) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	ag = 15
	J = ac&ag*10 + af&ag
	if uint32(J) < 60 {
		goto L
	}
	ai = 776
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	goto c
F:
	Y = X
	goto G
i:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	if uint32(t) < 24 {
		goto N
	}
	ak = aj
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if aM == 43 {
		goto P
	}
	al = -1
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	goto c
L:
	if uint32(c) < uint32(f+3) {
		K = J
		goto i
	}
	if uint32(c) <= uint32(v) {
		goto a
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(p+v<<1))))
	if aP != 58 {
		K = J
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 3448858738688
	goto c
h:
	ah = 0
	if I == ah {
		K = ah
		goto i
	}
	ai = 770
	goto M
J:
	ae = ad
	goto K
N:
	ak = t
	goto O
P:
	al = 1
	goto Q
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
R:
	A = 0
	B = base.I64_extend_i32_u(w) | base.I64_extend_i32_u(q-w)<<32
	goto e
B:
	Q = N + j<<1
	k = j
S:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(k) < uint32(e) {
		goto T
	}
	goto f
U:
	as = k + 2
	at = x
	goto C
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	ar = 2
	if uint32(k+ar) <= uint32(e) {
		Q = Q + ar
		k = x
		goto S
	}
	goto U
V:
	if y == 95 {
		goto j
	}
	z = x
	q = k
	goto D
T:
	x = k + 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	ap = 65535
	if base.B2i32(uint32((y-48)&ap) < 10)|base.B2i32(uint32((y&65503-65)&ap) < 26) != 0 {
		goto j
	}
	aq = y - 43
	if base.B2i32(3 < uint32(aq))|base.B2i32(aq == 1) != 0 {
		goto V
	}
	goto j
p:
	goto R
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	goto d
z:
	if uint32(aA) <= uint32(R) {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+R<<1))))
	if aV == 93 {
		goto W
	}
	goto o
	goto o
}
func Fn8321(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, b, E, n, F, o, p, G, c, h, i, j, q, H, r int32
	var s, t, I, u, v, k, J, f, l, w, x, K, y, z, A, L int32
	var B, C, D, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = e + 2
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < uint32(g) {
		goto c
	}
	if uint32(b) <= uint32(e) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = E + e
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if F != 45 {
		goto c
	}
	o = b - e
	if uint32(o) <= uint32(b) {
		goto f
	}
	p = 0
g:
	if p == 1 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if G != 45 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	c = e + 4
	h = g
h:
	i = 767
	if uint32(b) < uint32(c) {
		d = i
		goto a
	}
	if uint32(b) <= uint32(h) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = j + h
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = H - 48
	if 9 < uint32(r&255) {
		d = i
		goto a
	}
	s = b - h
	if uint32(s) <= uint32(b) {
		goto i
	}
	t = 0
j:
	if t == 1 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	u = I - 48
	if 9 < uint32(u&255) {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	v = u + r*10
	if 12 <= uint32((v-1)&255) {
		d = 773
		goto a
	}
	k = c + 1
	if uint32(b) < uint32(k) {
		f = c
		goto e
	}
	if uint32(b) <= uint32(c) {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	if J != 45 {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	f = k
e:
	l = 768
	w = f + 2
	if uint32(b) < uint32(w) {
		d = l
		goto a
	}
	if uint32(b) <= uint32(f) {
		goto b
	}
	x = f + j
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	y = K - 48
	if 9 < uint32(y&255) {
		d = l
		goto a
	}
	z = b - f
	if uint32(z) <= uint32(b) {
		goto k
	}
	A = 0
l:
	if A == 1 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	B = L - 48
	if 9 < uint32(B&255) {
		d = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	C = B + y*10
	if 31 <= uint32((C-1)&255) {
		d = 774
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	D = 255
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v & D
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C & D
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	return
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = g
	h = e
	goto h
f:
	p = o
	goto g
b:
	goto d
i:
	t = s
	goto j
k:
	A = z
	goto l
}
func Fn8495(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, A, b, B, C, D, n, o, l, p, q, E, j, r, s, F int32
	var t, u, G, k, H, f, d, v, I, w, J, x, y, i, K, h int32
	var L, z, g int32
	var N int64
	e = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < B {
		g = e
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch C {
	case 0:
		g = e
		goto a
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return g
d:
	p = 64
	m.StepsLeft = c - 1
	q = Fn1014(m, l, p)
	a = m.M
	c = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if E == p {
		goto g
	}
	j = 0
h:
	if j == 0 {
		g = e
		goto a
	}
	r = 61
	m.StepsLeft = c - 1
	s = Fn1014(m, l, r)
	a = m.M
	c = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if F == r {
		goto i
	}
	t = 0
j:
	if uint32(j) < uint32(t) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	g = e
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if n != 0 {
		goto l
	}
	o = 8637602
m:
	l = o
	goto d
e:
	l = l0 + 19
	goto d
l:
	o = n
	goto m
g:
	j = q
	goto h
i:
	t = s
	goto j
k:
	u = j + 1
	m.StepsLeft = c - 1
	G = Fn1018(m, u)
	a = m.M
	c = m.StepsLeft
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 17
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	N = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	m.StepsLeft = c - 1
	Fn8627(m, b, b - -64, k, l1)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k < H {
		h = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f == 0 {
		h = e
		goto c
	}
	m.StepsLeft = c - 1
	d = Fn1061(m, 120)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	h = e
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if L == 0 {
		g = h
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 25542640 {
		g = h
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, z)
	a = m.M
	c = m.StepsLeft
	g = h
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 32
	*(*int32)(unsafe.Add(a, uint32(d))) = 25544196
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 68
	if f == w {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < J {
		goto b
	}
	x = 0
	if x <= f {
		goto o
	}
	y = x
p:
	if y == 0 {
		goto q
	}
	m.StepsLeft = c - 1
	i = Fn1061(m, f+1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = i
	if i == 0 {
		goto r
	}
	if f != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = i
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(f+i))) = uint8(K)
b:
	h = d
	goto c
o:
	y = v
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
s:
	base.MemoryCopy(m, i, v, f)
	goto t
}
func Fn8561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, w, q, x, e, k, f, g, h, r, y, d, l, z, A, B int32
	var b, s, t, C, n, u, i, j, D, E, F, o, v int32
	p = 0
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if w <= p {
		goto d
	}
	v = p
e:
	m.StepsLeft = c
	return v
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	m.StepsLeft = c
	return 0
d:
	q = 3
	if l2&q|(base.B2i32(uint32(l1-q) < 4294967292)|base.B2i32(l3 <= 0)|base.B2i32(uint32(l0-2) < 4294967293)) != 0 {
		goto f
	}
	if uint32(l3) <= 15 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x != 1416784179 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if e&56 != 0 {
		goto a
	}
	k = int32(uint32(e)>>6) & 3
	if 1 < uint32(k) {
		goto a
	}
	f = e & 7
	g = 0
	if base.B2i32(3 <= uint32(f))|base.B2i32(base.B2i32(base.B2i32(l1 != f)&base.B2i32(g <= l1) == g)&(base.B2i32(l0 == k)|base.B2i32(l0 < g)) == g) != 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	r = h<<1 + 16
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	d = y | e<<4&983040
	switch f {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	l = d + r
b:
	if uint32(l3) < uint32(l) {
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+12)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+10)))
	m.StepsLeft = c - 1
	b = Fn1061(m, 40)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto i
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(k)
	t = z << 9
	C = int32(uint32(t+4095) >> 12)
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(s)
	n = e<<8&983040 | A
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(B)
	u = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	i = u + h<<1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if uint32(n) < uint32(d) {
		goto j
	}
	j = d - 2
k:
	switch f - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i+j<<1))))
	o = D
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	v = b
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = c
	return 0
h:
	l = d<<2 + r
	goto b
g:
	l = (d+h)<<1 + 16
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = c
	return 0
j:
	j = n
	goto k
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	o = F
	goto c
l:
	E = *(*int32)(unsafe.Add(a, uint32(i+j<<2)))
	o = E
	goto c
}
func Fn8609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, n, C, D, a3, af, ag, d, a4, a5, ah, ai, f, a6, aj, ak int32
	var al, E, am, an, ao, F, ap, G, aq, H, ar, as, k, o, v, at int32
	var au, av, I, aw, ax, J, w, ay, K, x, y, L, az, aA, aB, aC int32
	var N, r, c, l, aD, a7, p, O, z, q, P, Q, R, a8, a9, aE int32
	var aF, S, T, U, ba, bb, aG, aH, V, W, aI, bc, bd, be, bf, bg int32
	var A, X, g, bh, aJ, aK, bi, h, Y, s, aL, bj, aM, bk, bl, Z int32
	var bm, bn, bo, bp, bq, aN, aO, br, bs, bt, bu, aP, bv, bw, bx, aa int32
	var aQ, aR, aS, by, ab, t, bz, e, B, ac, i, bA, aT, aU, bB, j int32
	var ad, u, aV, bC, aW, bD, bE, ae, bF, bG, bH, bI, bJ, aX, aY, bK int32
	var bL, bM, bN, aZ, bO, bP, a0, bQ, bR int32
	var a1 int64
	_, _, _, _ = bm, bp, bF, bI
	a2 = l5
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = n
	C = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = C
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = C
	*(*uint16)(unsafe.Add(a, uint32(l0)+88)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l0 + 33
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l0 + 89
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = l0 + 145
	if l1 != 0 {
		r = l1
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[101]))
	a3 = *(*int32)(unsafe.Add(a, _consts[102]))
	if a3 != 0 {
		r = D
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = 1
	if D != 0 {
		r = D
		goto d
	}
	af = 8637602
	m.StepsLeft = b - 1
	ag = Fn926(m, 8572509)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto q
	}
	d = af
r:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a4 != 0 {
		goto s
	}
	N = af
t:
	*(*int32)(unsafe.Add(a, _consts[103])) = 3712
	*(*int32)(unsafe.Add(a, _consts[101])) = N
	r = N
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if l2 != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	bx = Fn1018(m, l3)
	a = m.M
	b = m.StepsLeft
	aa = bx + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 0
	if aa == aQ {
		ab = aQ
		goto x
	}
	aR = aa - 1
	aS = aR + l3
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if by != 47 {
		aa = aR
		goto w
	}
	ab = aS
x:
	if ab != 0 {
		goto y
	}
	t = l3
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	m.StepsLeft = b - 1
	bz = Fn1018(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bz
	if t != l3 {
		goto A
	}
	a0 = l0
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	if l4 != 0 {
		goto C
	}
	a1 = 8637602
D:
	*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a1
	m.StepsLeft = b
	return l0
q:
	d = ag
	goto r
s:
	m.StepsLeft = b - 1
	a5 = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	ah = a5 + 2
	if ah == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ai = Fn1061(m, ah)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		f = ai
		goto g
	}
	r = 0
	goto d
g:
	if (d^f)&3 != 0 {
		goto F
	}
	if d&3 == 0 {
		k = d
		o = f
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aj)
	if aj == 0 {
		goto c
	}
	ak = 1
	al = f + ak
	E = d + ak
	if E&3 == 0 {
		goto G
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	if am == 0 {
		goto c
	}
	an = 2
	ao = f + an
	F = d + an
	if F&3 == 0 {
		goto H
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	if ap == 0 {
		goto c
	}
	G = 3
	aq = f + G
	H = d + G
	if H&G == 0 {
		goto I
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ar)
	if ar == 0 {
		goto c
	}
	as = 4
	k = d + as
	o = f + as
e:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	at = -2139062144
	if (16843008-v|v)&at != at {
		K = k
		x = v
		y = o
		goto h
	}
	au = k
	av = v
	I = o
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = av
	aw = 4
	ax = I + aw
	J = au + aw
	w = *(*int32)(unsafe.Add(a, uint32(J)))
	ay = -2139062144
	if (16843008-w|w)&ay == ay {
		au = J
		av = w
		I = ax
		goto J
	}
	K = J
	x = w
	y = ax
h:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(x)
	if x&255 == 0 {
		goto c
	}
	L = K + 1
	az = y
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = az + aA
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aC)
	if aC != 0 {
		L = L + aA
		az = aB
		goto K
	}
c:
	N = f
	goto t
E:
	f = 25542640
	goto g
F:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	K = d
	x = a6
	y = f
	goto h
G:
	k = E
	o = al
	goto e
H:
	k = F
	o = ao
	goto e
I:
	k = H
	o = aq
	goto e
u:
	c = l0 + 136
	l = 2
	aD = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aD < a7 {
		V = aD
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l <= p {
		V = 1
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	z = O + 1
	q = l + p
	if base.B2i32(q <= l)|base.B2i32(q <= 0) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	P = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto i
	}
	if O < 0 {
		goto j
	}
	if z < p {
		goto L
	}
	Q = p
M:
	if Q < q {
		goto N
	}
	R = q
O:
	if R == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, P, a8, R)
j:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a9 == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
k:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	W = aF
l:
	if W != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	A = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	X = m.G0
	g = X + -64
	m.G0 = g
	bh = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bh {
		goto a
	}
	aJ = 0
	if l2|base.B2i32(A == aJ) != 0 {
		goto R
	}
	aK = aJ
S:
	if aK == 0 {
		goto T
	}
	if A < 0 {
		goto U
	}
	h = A
V:
	if h <= 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aL = Y + s
	if aL == l2 {
		goto W
	}
	if base.B2i32(uint32(l2) < uint32(Y))|base.B2i32(uint32(aL) <= uint32(l2)) != 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h < bl-s {
		goto m
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X + -47
	m.StepsLeft = b - 1
	bm = Fn8440(m, X+-56, l2, h, l6)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.StepsLeft = b - 1
	bp = Fn8440(m, c, bn, bo, l6)
	a = m.M
	b = m.StepsLeft
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bq == Z {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aN == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g - -64
	goto v
f:
	W = V
	goto l
i:
	m.StepsLeft = b - 1
	S = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto X
	}
	if O < 0 {
		goto n
	}
	if z < p {
		goto Y
	}
	T = p
Z:
	if T < l {
		goto aa
	}
	U = l
ab:
	if U == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, S, ba, U)
n:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bb == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
o:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	W = aH
	goto l
L:
	Q = z
	goto M
N:
	R = Q
	goto O
X:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	V = 0
	goto f
Y:
	T = z
	goto Z
aa:
	U = T
	goto ab
P:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = aI + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bd = 47
	*(*uint8)(unsafe.Add(a, uint32(aI+bc))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(be+bf))) = uint8(bg)
	goto Q
R:
	aK = base.B2i32(-1 <= A)
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
U:
	m.StepsLeft = b - 1
	bi = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	h = bi
	goto V
W:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(bj-s <= h) {
		aM = h + s
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
		bk = 0
		*(*uint8)(unsafe.Add(a, uint32(aM+Y))) = uint8(bk)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 5
	goto a
m:
	aO = 0
	m.StepsLeft = b - 1
	br = Fn8438(m, c, h+s+1, aO, l6)
	a = m.M
	b = m.StepsLeft
	if br == aO {
		goto a
	}
	if h != 0 {
		goto ac
	}
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = bu + h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aP
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(bv+aP))) = uint8(bw)
	goto a
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, bs+bt, l2, h)
	goto ad
y:
	t = ab + 1
	goto z
A:
	e = l0 + 24
	B = t - l3
	ac = m.G0
	i = ac + -64
	m.G0 = i
	bA = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bA {
		goto b
	}
	aT = 0
	if l3|base.B2i32(B == aT) != 0 {
		goto ae
	}
	aU = aT
af:
	if aU == 0 {
		goto ag
	}
	if B < 0 {
		goto ah
	}
	j = B
ai:
	if j <= 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aV = ad + u
	if aV == l3 {
		goto aj
	}
	if base.B2i32(uint32(l3) < uint32(ad))|base.B2i32(uint32(aV) <= uint32(l3)) != 0 {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j < bE-u {
		goto p
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac + -47
	m.StepsLeft = b - 1
	bF = Fn8440(m, ac+-56, l3, j, l6)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	bI = Fn8440(m, e, bG, bH, l6)
	a = m.M
	b = m.StepsLeft
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bJ == ae {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aX == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = i - -64
	a0 = e
	goto B
ae:
	aU = base.B2i32(-1 <= B)
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto b
ah:
	m.StepsLeft = b - 1
	bB = Fn1018(m, l3)
	a = m.M
	b = m.StepsLeft
	j = bB
	goto ai
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(bC-u <= j) {
		aW = j + u
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = aW
		bD = 0
		*(*uint8)(unsafe.Add(a, uint32(aW+ad))) = uint8(bD)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 5
	goto b
p:
	aY = 0
	m.StepsLeft = b - 1
	bK = Fn8438(m, e, j+u+1, aY, l6)
	a = m.M
	b = m.StepsLeft
	if bK == aY {
		goto b
	}
	if j != 0 {
		goto ak
	}
al:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aZ = bN + j
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aZ
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(bO+aZ))) = uint8(bP)
	goto b
ak:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, bL+bM, l3, j)
	goto al
C:
	m.StepsLeft = b - 1
	bR = Fn1018(m, l4)
	a = m.M
	b = m.StepsLeft
	a1 = base.I64_extend_i32_u(l4) | base.I64_extend_i32_u(bR)<<32
	goto D
}
func Fn8701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, L, e, N, y, z, t, n, A, g, B, h, C, c, i, D int32
	var O, E, o, p, F, u, G, P, Q, R, S, d, T, f, U, V int32
	var j, k, W, q, X, Y, Z, aa, ab, ac, ad, ae, af, ag, v, ah int32
	var r, s, l, ai, aj, ak, al, am, an, ao, ap, aq, H, ar, I, J int32
	var K, as, w int32
	_, _, _, _, _, _, _, _, _, _, _, _ = U, W, Y, aa, ac, ae, ag, ai, ak, am, ao, ar
	x = 0
	L = m.G0
	e = L - 16
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if N != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	as = Fn8702(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	w = as
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return w
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if y <= 0 {
		w = l1
		goto e
	}
	z = y
	t = x
	n = x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	g = n + A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(B+n<<(uint(A)%32)))))
	if h&64512 != 55296 {
		c = h
		i = g
		goto d
	}
	if g == z {
		c = h
		i = g
		goto d
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B+g<<1))))
	if C&64512 != 56320 {
		c = h
		i = g
		goto d
	}
	c = h<<10 + C - 56613888
	i = n + 2
d:
	if l2 != 0 {
		goto i
	}
	if uint32(c) < 32 {
		goto a
	}
	if uint32(c) < 127 {
		goto b
	}
	if uint32(c) < 160 {
		goto a
	}
	if uint32(c) < 55296 {
		goto b
	}
	D = 65534
	if base.B2i32(c&D == D)|base.B2i32(uint32(c) < 57344)|base.B2i32(uint32(c-64976) < 32) != 0 {
		goto a
	}
	if uint32(c) < 1114112 {
		goto j
	}
a:
	if t&-2147483647 != 1 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	o = base.I32_extend16_s(E)
	if o < 0 {
		goto k
	}
	p = o >> 5
l:
	F = 1
	u = p - F
	G = 0
	if u|base.B2i32(E&F == G) == G {
		goto m
	}
	if p == 0 {
		goto c
	}
	if p <= 1024 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	R = o | 65504
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(R)
c:
	S = m.G0
	d = S - 16
	m.G0 = d
	T = 92
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(T)
	f = d + 14
	m.StepsLeft = b - 1
	U = Fn8749(m, l1, f, 0, 1)
	a = m.M
	b = m.StepsLeft
	if 65536 <= uint32(c) {
		goto o
	}
	af = 117
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(af)
	m.StepsLeft = b - 1
	ag = Fn8749(m, l1, d+14, 0, 1)
	a = m.M
	b = m.StepsLeft
p:
	v = 30
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>11)&v)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(ah)
	r = d + 14
	s = 0
	l = 1
	m.StepsLeft = b - 1
	ai = Fn8749(m, l1, r, s, l)
	a = m.M
	b = m.StepsLeft
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>7)&v)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(aj)
	m.StepsLeft = b - 1
	ak = Fn8749(m, l1, r, s, l)
	a = m.M
	b = m.StepsLeft
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&v)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(al)
	m.StepsLeft = b - 1
	am = Fn8749(m, l1, r, s, l)
	a = m.M
	b = m.StepsLeft
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c&15<<(uint(l)%32))+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(an)
	m.StepsLeft = b - 1
	ao = Fn8749(m, l1, r, s, l)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	J = 0
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i < K {
		z = K
		t = J
		n = i
		goto h
	}
	w = l1
	goto e
f:
	m.StepsLeft = b - 1
	ar = Fn8749(m, l1, e+12, 0, H)
	a = m.M
	b = m.StepsLeft
	if c == 92 {
		goto r
	}
	I = 0
s:
	J = I
	goto q
b:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(c)
	H = 1
	goto f
j:
	if uint32(c) < 65536 {
		goto b
	}
	ap = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(ap)
	aq = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(aq)
	H = 2
	goto f
i:
	if uint32(c-127) < 4294967201 {
		goto a
	}
	goto b
k:
	p = O
	goto l
m:
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(P)
	goto c
n:
	Q = o&31 | u<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(Q)
	goto c
o:
	V = 85
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(V)
	j = 0
	k = 1
	m.StepsLeft = b - 1
	W = Fn8749(m, l1, f, j, k)
	a = m.M
	b = m.StepsLeft
	q = 30
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>27)&q)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(X)
	m.StepsLeft = b - 1
	Y = Fn8749(m, l1, f, j, k)
	a = m.M
	b = m.StepsLeft
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>23)&q)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(Z)
	m.StepsLeft = b - 1
	aa = Fn8749(m, l1, f, j, k)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>19)&q)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(ab)
	m.StepsLeft = b - 1
	ac = Fn8749(m, l1, f, j, k)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>15)&q)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(ad)
	m.StepsLeft = b - 1
	ae = Fn8749(m, l1, f, j, k)
	a = m.M
	b = m.StepsLeft
	goto p
r:
	I = t + 1
	goto s
}
func Fn8869(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, x, aD, g, y, u, d, S, h, bj, T, z, aE, bk, aF, bl int32
	var bm, U, bn, bo, bp, bq, br, aG, aH, bs, bt, bu, bv, aI, bw, bx int32
	var by, V, e, r, F, W, i, bz, aJ, aK, bA, j, X, A, aL, bB int32
	var aM, bC, bD, Y, bE, bF, bG, Z, bH, aN, aO, bI, bJ, bK, bL, aP int32
	var bM, bN, c, B, v, aa, k, bO, ab, C, aQ, bP, aR, bQ, bR, ac int32
	var bS, bT, bU, ad, bV, aS, aT, bW, bX, bY, bZ, aU, b0, b1, f, s int32
	var G, ae, l, b2, aV, aW, b3, n, af, D, aX, b4, aY, b5, b6, ag int32
	var b7, b8, b9, ca, cb, aZ, a0, cc, cd, ce, cf, a1, cg, ch, a2, a3 int32
	var H, ah, ci, I, a4, ai, a5, aj, ak, al, J, a6, am, an, K, cj int32
	var ck, ao, ap, L, cl, a7, a8, N, aq, cm, O, a9, ar, ba, as, at int32
	var au, P, bb, av, aw, Q, cn, co, ax, ay, q, az, cp, R, w, aA int32
	var o, cq, bc, bd, cr, p, aB, E, be, cs, bf, ct, cu, aC, cv, cw int32
	var cx, cy, cz, bg, bh, cA, cB, cC, cD, bi, cE, cF int32
	_, _, _, _, _, _, _, _, _, _ = bn, bq, bE, bS, b7, ca, ck, co, cv, cy
	t = 0
	x = m.G0
	aD = -64
	g = x + aD
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = t
	y = 8469593
	u = 4
	d = x + -4
	S = m.G0
	h = S + aD
	m.G0 = h
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if t < bj {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aE = T + z
	if aE == y {
		goto q
	}
	if base.B2i32(uint32(y) < uint32(T))|base.B2i32(uint32(aE) <= uint32(y)) != 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u < bm-z {
		goto f
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S + -47
	m.StepsLeft = b - 1
	bn = Fn8440(m, S+-56, y, u, d)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	bq = Fn8440(m, l0, bo, bp, d)
	a = m.M
	b = m.StepsLeft
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if br == U {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aG == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = h - -64
	by = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if by != 0 {
		goto r
	}
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 25847648
	aq = 25856176
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = base.I32_div_s((aq-N)>>2, int32(4))
	O = N + cm<<3
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[105]))))
	if base.B2i32(ar == 0)|base.B2i32(ar != ba) != 0 {
		av = ar
		aw = ba
		goto g
	}
	as = a8 + 1
	at = a9 + 25842737
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if P == 0 {
		av = P
		aw = au
		goto g
	}
	bb = 1
	if P == au {
		as = as + bb
		at = at + bb
		goto u
	}
	av = P
	aw = au
g:
	Q = av - aw
	if Q == 0 {
		goto v
	}
	co = base.B2i32(Q < 0)
	if Q < 0 {
		goto w
	}
	ax = O + 8
x:
	if Q < 0 {
		goto y
	}
	ay = aq
z:
	if uint32(ax) < uint32(ay) {
		N = ax
		aq = ay
		goto t
	}
h:
	m.G0 = g - -64
	m.StepsLeft = b
	return
q:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(bk-z <= u) {
		aF = u + z
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aF
		bl = 0
		*(*uint8)(unsafe.Add(a, uint32(aF+T))) = uint8(bl)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	goto d
f:
	aH = 0
	m.StepsLeft = b - 1
	bs = Fn8438(m, l0, z+5, aH, d)
	a = m.M
	b = m.StepsLeft
	if bs == aH {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, bt+bu, y, u)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aI = bv + u
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aI
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(bw+aI))) = uint8(bx)
	goto d
i:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = az
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(az)
	m.StepsLeft = b - 1
	R = Fn1018(m, q)
	a = m.M
	b = m.StepsLeft
	w = x + -4
	aA = m.G0
	o = aA + -64
	m.G0 = o
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if az < cq {
		goto a
	}
	bc = 0
	if q|base.B2i32(R == bc) != 0 {
		goto A
	}
	bd = bc
B:
	if bd == 0 {
		goto C
	}
	if R < 0 {
		goto D
	}
	p = R
E:
	if p <= 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	be = aB + E
	if be == q {
		goto F
	}
	if base.B2i32(uint32(q) < uint32(aB))|base.B2i32(uint32(be) <= uint32(q)) != 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p < cu-E {
		goto j
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aA + -47
	m.StepsLeft = b - 1
	cv = Fn8440(m, aA+-56, q, p, w)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+60))
	m.StepsLeft = b - 1
	cy = Fn8440(m, l0, cw, cx, w)
	a = m.M
	b = m.StepsLeft
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if cz == aC {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bg == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = o - -64
	goto h
r:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 40
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x + -51
	e = x + -60
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	W = m.G0
	i = W + -64
	m.G0 = i
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if V < bz {
		c = e
		goto b
	}
	aJ = 0
	if r|base.B2i32(F == aJ) != 0 {
		goto G
	}
	aK = aJ
H:
	if aK == 0 {
		goto I
	}
	if F < 0 {
		goto J
	}
	j = F
K:
	if j <= 0 {
		c = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aL = X + A
	if aL == r {
		goto L
	}
	if base.B2i32(uint32(r) < uint32(X))|base.B2i32(uint32(aL) <= uint32(r)) != 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j < bD-A {
		goto k
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W + -47
	m.StepsLeft = b - 1
	bE = Fn8440(m, W+-56, r, j, d)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	Z = Fn8440(m, e, bF, bG, d)
	a = m.M
	b = m.StepsLeft
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bH == Y {
		c = Z
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aN == 25542640 {
		c = Z
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	c = Z
b:
	m.G0 = i - -64
	B = 8539362
	v = 1
	aa = m.G0
	k = aa + -64
	m.G0 = k
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bO {
		f = c
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aQ = ab + C
	if aQ == B {
		goto M
	}
	if base.B2i32(uint32(B) < uint32(ab))|base.B2i32(uint32(aQ) <= uint32(B)) != 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v < bR-C {
		goto l
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa + -47
	m.StepsLeft = b - 1
	bS = Fn8440(m, aa+-56, B, v, d)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+60))
	m.StepsLeft = b - 1
	ad = Fn8440(m, c, bT, bU, d)
	a = m.M
	b = m.StepsLeft
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bV == ac {
		f = ad
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aS == 25542640 {
		f = ad
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	f = ad
e:
	m.G0 = k - -64
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	ae = m.G0
	l = ae + -64
	m.G0 = l
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < b2 {
		goto c
	}
	aV = 0
	if s|base.B2i32(G == aV) != 0 {
		goto N
	}
	aW = aV
O:
	if aW == 0 {
		goto P
	}
	if G < 0 {
		goto Q
	}
	n = G
R:
	if n <= 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aX = af + D
	if aX == s {
		goto S
	}
	if base.B2i32(uint32(s) < uint32(af))|base.B2i32(uint32(aX) <= uint32(s)) != 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n < b6-D {
		goto m
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae + -47
	m.StepsLeft = b - 1
	b7 = Fn8440(m, ae+-56, s, n, d)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+60))
	m.StepsLeft = b - 1
	ca = Fn8440(m, f, b8, b9, d)
	a = m.M
	b = m.StepsLeft
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if cb == ag {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aZ == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = l - -64
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if 0 < a2 {
		L = t
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = 25847648
	ah = 25856176
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = base.I32_div_s((ah-H)>>2, int32(4))
	I = H + ci<<3
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[105]))))
	if base.B2i32(ai == 0)|base.B2i32(ai != a5) != 0 {
		am = ai
		an = a5
		goto o
	}
	aj = a3 + 1
	ak = a4 + 25842737
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if J == 0 {
		am = J
		an = al
		goto o
	}
	a6 = 1
	if J == al {
		aj = aj + a6
		ak = ak + a6
		goto U
	}
	am = J
	an = al
o:
	K = am - an
	if K == 0 {
		goto V
	}
	ck = base.B2i32(K < 0)
	if K < 0 {
		goto W
	}
	ao = I + 8
X:
	if K < 0 {
		goto Y
	}
	ap = ah
Z:
	if uint32(ao) < uint32(ap) {
		H = ao
		ah = ap
		goto T
	}
	L = t
n:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if cl == 0 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a7 == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
p:
	if 0 < a2 {
		goto h
	}
	if L != 0 {
		q = L
		goto i
	}
	goto s
G:
	aK = base.B2i32(-1 <= F)
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = e
	goto b
J:
	m.StepsLeft = b - 1
	bA = Fn1018(m, r)
	a = m.M
	b = m.StepsLeft
	j = bA
	goto K
L:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(bB-A <= j) {
		aM = j + A
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = aM
		bC = 0
		*(*uint8)(unsafe.Add(a, uint32(aM+X))) = uint8(bC)
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	c = e
	goto b
k:
	aO = 0
	m.StepsLeft = b - 1
	bI = Fn8438(m, e, j+A+1, aO, d)
	a = m.M
	b = m.StepsLeft
	if bI == aO {
		c = e
		goto b
	}
	if j != 0 {
		goto aa
	}
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aP = bL + j
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aP
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+aP))) = uint8(bN)
	c = e
	goto b
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, bJ+bK, r, j)
	goto ab
M:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(bP-C <= v) {
		aR = v + C
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = aR
		bQ = 0
		*(*uint8)(unsafe.Add(a, uint32(aR+ab))) = uint8(bQ)
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	f = c
	goto e
l:
	aT = 0
	m.StepsLeft = b - 1
	bW = Fn8438(m, c, C+2, aT, d)
	a = m.M
	b = m.StepsLeft
	if bW == aT {
		f = c
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, bX+bY, B, v)
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = bZ + v
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aU
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b0+aU))) = uint8(b1)
	f = c
	goto e
N:
	aW = base.B2i32(-1 <= G)
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto c
Q:
	m.StepsLeft = b - 1
	b3 = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	n = b3
	goto R
S:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(b4-D <= n) {
		aY = n + D
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = aY
		b5 = 0
		*(*uint8)(unsafe.Add(a, uint32(aY+af))) = uint8(b5)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	goto c
m:
	a0 = 0
	m.StepsLeft = b - 1
	cc = Fn8438(m, f, n+D+1, a0, d)
	a = m.M
	b = m.StepsLeft
	if cc == a0 {
		goto c
	}
	if n != 0 {
		goto ac
	}
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(f)+52))
	a1 = cf + n
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = a1
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(cg+a1))) = uint8(ch)
	goto c
ac:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, cd+ce, s, n)
	goto ad
V:
	cj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	L = cj + 25847056
	goto n
W:
	ao = H
	goto X
Y:
	ap = I
	goto Z
v:
	cn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = cn + 25847056
	goto i
w:
	ax = N
	goto x
y:
	ay = O
	goto z
A:
	bd = base.B2i32(-1 <= R)
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto a
D:
	m.StepsLeft = b - 1
	cr = Fn1018(m, q)
	a = m.M
	b = m.StepsLeft
	p = cr
	goto E
F:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(cs-E <= p) {
		bf = p + E
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bf
		ct = 0
		*(*uint8)(unsafe.Add(a, uint32(bf+aB))) = uint8(ct)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 5
	goto a
j:
	bh = 0
	m.StepsLeft = b - 1
	cA = Fn8438(m, l0, p+E+1, bh, w)
	a = m.M
	b = m.StepsLeft
	if cA == bh {
		goto a
	}
	if p != 0 {
		goto ae
	}
af:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bi = cD + p
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bi
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(cE+bi))) = uint8(cF)
	goto a
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, cB+cC, q, p)
	goto af
}
func Fn8902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aL, i, N, aM, o, aN, aO, O, P, b, aP, l, aQ, Q, R, aR int32
	var S, t, T, aS, U, V, W, u, aT, X, Y, aU, Z, v, aa, aV int32
	var ab, ac, ad, w, aW, ae, af, aX, ag, x, aY, ah, ai, aZ, aj, y int32
	var ak, a0, al, am, an, z, a1, ao, ap, a2, aq, A, ar, a3, as, at int32
	var au, B, a4, av, aw, a5, ax, C, a6, ay, az, a7, aA, D, a8, aB int32
	var a9, aC, E, c, F, p, ba, q, G, aD, bb, j, H, aE, aF, aG int32
	var I, bc, f, aH, bd, k, J, be, g, h, bf, bg, aI, e, bh, aJ int32
	var bi, aK, r, s, n int32
	var K, L int64
	aL = m.G0
	i = aL - 608
	m.G0 = i
	if l4 != 0 {
		b = l4
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[106]))
	if N == 0 {
		goto k
	}
	o = N
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	switch aN {
	case 0:
		b = 8637602
		goto c
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	m.StepsLeft = d - 1
	Fn10871(m, 8630079)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aP != 0 {
		goto o
	}
	F = 1
p:
	p = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l5)))
	if p < ba {
		n = p
		goto d
	}
	q = 0
	if base.B2i32(l2 == q)|base.B2i32(l0 == q)&base.B2i32(l1 != q)|base.B2i32(l3 < -1)|base.B2i32(l1 < q) != 0 {
		r = p
		s = 1
		goto e
	}
	if l3 == -1 {
		goto q
	}
	j = l3
r:
	H = 0
	aE = 1
	aF = l1 << (uint(aE) % 32)
	if base.B2i32(l0 == H)|base.B2i32(base.B2i32(uint32(l2) < uint32(l0+aF))&base.B2i32(uint32(l0) <= uint32(l2)) == H)&(base.B2i32(uint32(l0) < uint32(l2))|base.B2i32(uint32(l2+j<<(uint(aE)%32)) <= uint32(l0))) == H {
		goto s
	}
	I = 0
	bc = m.G0
	f = bc - 32
	m.G0 = f
	K = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	m.StepsLeft = d - 1
	aH = Fn8898(m, F, I, l0, l1, l2, f+4, j, I, l5)
	a = m.M
	d = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(l5)))
	if I < bd {
		goto h
	}
	if aH <= l1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
h:
	m.G0 = f + 32
	e = aH
f:
	if e < 0 {
		n = e
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bh {
		n = e
		goto d
	}
	if uint32(e) < uint32(l1) {
		goto t
	}
	if l1 == e {
		goto u
	}
	aK = 15
v:
	r = e
	s = aK
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = s
	n = r
d:
	m.G0 = i + 608
	m.StepsLeft = d
	return n
k:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = d - 1
	aM = Fn8475(m, i)
	a = m.M
	d = m.StepsLeft
	o = aM
	goto l
m:
	b = o + 19
	goto c
n:
	aO = *(*int32)(unsafe.Add(a, uint32(o)+28))
	O = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if O != 0 {
		goto w
	}
	P = 8637602
x:
	b = P
	goto c
w:
	P = O
	goto x
o:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == 122 {
		c = 1
		goto b
	}
	if l == 101 {
		goto y
	}
	if 97 <= base.I32_extend8_s(l) {
		goto z
	}
	switch l - 65 {
	case 0:
		goto A
	default:
	case 4:
		goto B
	case 7:
		goto C
	case 11:
		goto D
	case 13:
		goto E
	case 19:
		goto F
	}
a:
	c = 1
b:
	F = c
	goto p
y:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aQ&223 != 76 {
		goto a
	}
	Q = 4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if R&223 == 76 {
		goto G
	}
	S = R
H:
	t = S & 255
	if base.B2i32(t == 0)|base.B2i32(t == 45) != 0 {
		c = Q
		goto b
	}
	if t != 95 {
		goto a
	}
	c = Q
	goto b
G:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	S = aR
	goto H
z:
	switch l - 97 {
	case 0:
		goto I
	default:
		goto a
	case 7:
	case 11:
		goto J
	case 13:
		goto K
	case 19:
		goto L
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aY&223 != 89 {
		goto a
	}
	ah = 6
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ai&223 == 69 {
		goto M
	}
	aj = ai
N:
	y = aj & 255
	if base.B2i32(y == 0)|base.B2i32(y == 45) != 0 {
		c = ah
		goto b
	}
	if y != 95 {
		goto a
	}
	c = ah
	goto b
K:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aW&223 != 76 {
		goto a
	}
	ae = 5
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if af&223 == 68 {
		goto O
	}
	ag = af
P:
	x = ag & 255
	if base.B2i32(x == 0)|base.B2i32(x == 45) != 0 {
		c = ae
		goto b
	}
	if x != 95 {
		goto a
	}
	c = ae
	goto b
J:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aa&223 != 73 {
		goto Q
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ab = aV
	ac = b + 3
R:
	if ab&223 != 84 {
		goto a
	}
	ad = 3
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(w == 0)|base.B2i32(w == 45) != 0 {
		c = ad
		goto b
	}
	if w != 95 {
		goto a
	}
	c = ad
	goto b
I:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aT&223 != 90 {
		goto a
	}
	X = 2
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Y&223 == 69 {
		goto S
	}
	Z = Y
T:
	v = Z & 255
	if base.B2i32(v == 0)|base.B2i32(v == 45) != 0 {
		c = X
		goto b
	}
	if v != 95 {
		goto a
	}
	c = X
	goto b
L:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if T&223 != 85 {
		goto U
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	U = aS
	V = b + 3
V:
	if U&223 != 82 {
		goto a
	}
	W = 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if base.B2i32(u == 0)|base.B2i32(u == 45) != 0 {
		c = W
		goto b
	}
	if u != 95 {
		goto a
	}
	c = W
	goto b
U:
	U = T
	V = b + 2
	goto V
S:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	Z = aU
	goto T
Q:
	ab = aa
	ac = b + 2
	goto R
O:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ag = aX
	goto P
M:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aj = aZ
	goto N
C:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a8&223 != 89 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aB&223 == 69 {
		goto W
	}
	aC = aB
X:
	E = aC & 255
	if base.B2i32(E == 0)|base.B2i32(E == 45)|base.B2i32(E == 95) != 0 {
		c = 6
		goto b
	}
	goto a
E:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a6&223 != 76 {
		goto a
	}
	ay = 5
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if az&223 == 68 {
		goto Y
	}
	aA = az
Z:
	D = aA & 255
	if base.B2i32(D == 0)|base.B2i32(D == 45) != 0 {
		c = ay
		goto b
	}
	if D != 95 {
		goto a
	}
	c = ay
	goto b
B:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a4&223 != 76 {
		goto a
	}
	av = 4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aw&223 == 76 {
		goto aa
	}
	ax = aw
ab:
	C = ax & 255
	if base.B2i32(C == 0)|base.B2i32(C == 45) != 0 {
		c = av
		goto b
	}
	if C != 95 {
		goto a
	}
	c = av
	goto b
D:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ar&223 != 73 {
		goto ac
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	as = a3
	at = b + 3
ad:
	if as&223 != 84 {
		goto a
	}
	au = 3
	B = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if base.B2i32(B == 0)|base.B2i32(B == 45) != 0 {
		c = au
		goto b
	}
	if B != 95 {
		goto a
	}
	c = au
	goto b
A:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a1&223 != 90 {
		goto a
	}
	ao = 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ap&223 == 69 {
		goto ae
	}
	aq = ap
af:
	A = aq & 255
	if base.B2i32(A == 0)|base.B2i32(A == 45) != 0 {
		c = ao
		goto b
	}
	if A != 95 {
		goto a
	}
	c = ao
	goto b
F:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ak&223 != 85 {
		goto ag
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	al = a0
	am = b + 3
ah:
	if al&223 != 82 {
		goto a
	}
	an = 2
	z = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if base.B2i32(z == 0)|base.B2i32(z == 45) != 0 {
		c = an
		goto b
	}
	if z != 95 {
		goto a
	}
	c = an
	goto b
ag:
	al = ak
	am = b + 2
	goto ah
ae:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aq = a2
	goto af
ac:
	as = ar
	at = b + 2
	goto ad
aa:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ax = a5
	goto ab
Y:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aA = a7
	goto Z
W:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aC = a9
	goto X
q:
	G = 0
ai:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aD = G + 2
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l2+G))))
	if bb != 0 {
		G = aD
		goto ai
	}
	j = (aD - 2) >> 1
	goto r
i:
	J = 0
	be = m.G0
	g = be - 32
	m.G0 = g
	L = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	m.StepsLeft = d - 1
	h = Fn8898(m, F, J, k, l1, l2, g+4, j, J, l5)
	a = m.M
	d = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(l5)))
	if J < bf {
		goto j
	}
	if h <= l1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
j:
	m.G0 = g + 32
	if l0 == k {
		e = h
		goto f
	}
	if base.B2i32(l1 < h)|base.B2i32(h <= 0) != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bg {
		goto g
	}
	aI = h << 1
	if aI == 0 {
		goto g
	}
	base.MemoryCopy(m, l0, k, aI)
g:
	if k == i {
		e = h
		goto f
	}
	m.StepsLeft = d - 1
	Fn1062(m, k)
	a = m.M
	d = m.StepsLeft
	e = h
	goto f
s:
	if uint32(l1) < 301 {
		k = i
		goto i
	}
	m.StepsLeft = d - 1
	aG = Fn1061(m, aF)
	a = m.M
	d = m.StepsLeft
	if aG != 0 {
		k = aG
		goto i
	}
	r = p
	s = 7
	goto e
t:
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0+e<<1))) = uint16(aJ)
	bi = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bi == -124 {
		r = e
		s = aJ
		goto e
	}
	n = e
	goto d
u:
	aK = -124
	goto v
}
func Fn8903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aE, f, G, aF, k, aG, aH, H, I, b, aI, i, aJ, J, K, aK int32
	var L, r, N, aL, O, P, Q, s, aM, R, S, aN, T, t, U, aO int32
	var V, W, X, u, aP, Y, Z, aQ, aa, v, aR, ab, ac, aS, ad, w int32
	var ae, aT, af, ag, ah, x, aU, ai, aj, aV, ak, y, al, aW, am, an int32
	var ao, z, aX, ap, aq, aY, ar, A, aZ, as, at, a0, au, B, a1, av int32
	var a2, aw, C, c, D, l, a3, n, E, ax, a4, o, F, ay, az, aA int32
	var a5, g, h, a6, aB, e, a7, aC, a8, aD, p, q, j int32
	aE = m.G0
	f = aE - 608
	m.G0 = f
	if l4 != 0 {
		b = l4
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[106]))
	if G == 0 {
		goto i
	}
	k = G
j:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	switch aG {
	case 0:
		b = 8637602
		goto c
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	m.StepsLeft = d - 1
	Fn10871(m, 8630079)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aI != 0 {
		goto m
	}
	D = 1
n:
	l = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l < a3 {
		j = l
		goto d
	}
	n = 0
	if base.B2i32(l2 == n)|base.B2i32(l0 == n)&base.B2i32(l1 != n)|base.B2i32(l3 < -1)|base.B2i32(l1 < n) != 0 {
		p = l
		q = 1
		goto e
	}
	if l3 == -1 {
		goto o
	}
	o = l3
p:
	F = 0
	ay = 1
	az = l1 << (uint(ay) % 32)
	if base.B2i32(l0 == F)|base.B2i32(base.B2i32(uint32(l2) < uint32(l0+az))&base.B2i32(uint32(l0) <= uint32(l2)) == F)&(base.B2i32(uint32(l0) < uint32(l2))|base.B2i32(uint32(l2+o<<(uint(ay)%32)) <= uint32(l0))) == F {
		goto q
	}
	m.StepsLeft = d - 1
	a5 = Fn8900(m, D, l0, l1, l2, o, l5)
	a = m.M
	d = m.StepsLeft
	e = a5
f:
	if e < 0 {
		j = e
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < a7 {
		j = e
		goto d
	}
	if uint32(e) < uint32(l1) {
		goto r
	}
	if l1 == e {
		goto s
	}
	aD = 15
t:
	p = e
	q = aD
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = q
	j = p
d:
	m.G0 = f + 608
	m.StepsLeft = d
	return j
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = d - 1
	aF = Fn8475(m, f)
	a = m.M
	d = m.StepsLeft
	k = aF
	goto j
k:
	b = k + 19
	goto c
l:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+28))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if H != 0 {
		goto u
	}
	I = 8637602
v:
	b = I
	goto c
u:
	I = H
	goto v
m:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i == 122 {
		c = 1
		goto b
	}
	if i == 101 {
		goto w
	}
	if 97 <= base.I32_extend8_s(i) {
		goto x
	}
	switch i - 65 {
	case 0:
		goto y
	default:
	case 4:
		goto z
	case 7:
		goto A
	case 11:
		goto B
	case 13:
		goto C
	case 19:
		goto D
	}
a:
	c = 1
b:
	D = c
	goto n
w:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aJ&223 != 76 {
		goto a
	}
	J = 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if K&223 == 76 {
		goto E
	}
	L = K
F:
	r = L & 255
	if base.B2i32(r == 0)|base.B2i32(r == 45) != 0 {
		c = J
		goto b
	}
	if r != 95 {
		goto a
	}
	c = J
	goto b
E:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	L = aK
	goto F
x:
	switch i - 97 {
	case 0:
		goto G
	default:
		goto a
	case 7:
	case 11:
		goto H
	case 13:
		goto I
	case 19:
		goto J
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aR&223 != 89 {
		goto a
	}
	ab = 6
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ac&223 == 69 {
		goto K
	}
	ad = ac
L:
	w = ad & 255
	if base.B2i32(w == 0)|base.B2i32(w == 45) != 0 {
		c = ab
		goto b
	}
	if w != 95 {
		goto a
	}
	c = ab
	goto b
I:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aP&223 != 76 {
		goto a
	}
	Y = 5
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Z&223 == 68 {
		goto M
	}
	aa = Z
N:
	v = aa & 255
	if base.B2i32(v == 0)|base.B2i32(v == 45) != 0 {
		c = Y
		goto b
	}
	if v != 95 {
		goto a
	}
	c = Y
	goto b
H:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if U&223 != 73 {
		goto O
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	V = aO
	W = b + 3
P:
	if V&223 != 84 {
		goto a
	}
	X = 3
	u = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(u == 0)|base.B2i32(u == 45) != 0 {
		c = X
		goto b
	}
	if u != 95 {
		goto a
	}
	c = X
	goto b
G:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aM&223 != 90 {
		goto a
	}
	R = 2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if S&223 == 69 {
		goto Q
	}
	T = S
R:
	t = T & 255
	if base.B2i32(t == 0)|base.B2i32(t == 45) != 0 {
		c = R
		goto b
	}
	if t != 95 {
		goto a
	}
	c = R
	goto b
J:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if N&223 != 85 {
		goto S
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	O = aL
	P = b + 3
T:
	if O&223 != 82 {
		goto a
	}
	Q = 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(s == 0)|base.B2i32(s == 45) != 0 {
		c = Q
		goto b
	}
	if s != 95 {
		goto a
	}
	c = Q
	goto b
S:
	O = N
	P = b + 2
	goto T
Q:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = aN
	goto R
O:
	V = U
	W = b + 2
	goto P
M:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aa = aQ
	goto N
K:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ad = aS
	goto L
A:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a1&223 != 89 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if av&223 == 69 {
		goto U
	}
	aw = av
V:
	C = aw & 255
	if base.B2i32(C == 0)|base.B2i32(C == 45)|base.B2i32(C == 95) != 0 {
		c = 6
		goto b
	}
	goto a
C:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aZ&223 != 76 {
		goto a
	}
	as = 5
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if at&223 == 68 {
		goto W
	}
	au = at
X:
	B = au & 255
	if base.B2i32(B == 0)|base.B2i32(B == 45) != 0 {
		c = as
		goto b
	}
	if B != 95 {
		goto a
	}
	c = as
	goto b
z:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aX&223 != 76 {
		goto a
	}
	ap = 4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aq&223 == 76 {
		goto Y
	}
	ar = aq
Z:
	A = ar & 255
	if base.B2i32(A == 0)|base.B2i32(A == 45) != 0 {
		c = ap
		goto b
	}
	if A != 95 {
		goto a
	}
	c = ap
	goto b
B:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if al&223 != 73 {
		goto aa
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	am = aW
	an = b + 3
ab:
	if am&223 != 84 {
		goto a
	}
	ao = 3
	z = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if base.B2i32(z == 0)|base.B2i32(z == 45) != 0 {
		c = ao
		goto b
	}
	if z != 95 {
		goto a
	}
	c = ao
	goto b
y:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aU&223 != 90 {
		goto a
	}
	ai = 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aj&223 == 69 {
		goto ac
	}
	ak = aj
ad:
	y = ak & 255
	if base.B2i32(y == 0)|base.B2i32(y == 45) != 0 {
		c = ai
		goto b
	}
	if y != 95 {
		goto a
	}
	c = ai
	goto b
D:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ae&223 != 85 {
		goto ae
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	af = aT
	ag = b + 3
af:
	if af&223 != 82 {
		goto a
	}
	ah = 2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if base.B2i32(x == 0)|base.B2i32(x == 45) != 0 {
		c = ah
		goto b
	}
	if x != 95 {
		goto a
	}
	c = ah
	goto b
ae:
	af = ae
	ag = b + 2
	goto af
ac:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ak = aV
	goto ad
aa:
	am = al
	an = b + 2
	goto ab
Y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ar = aY
	goto Z
W:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	au = a0
	goto X
U:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aw = a2
	goto V
o:
	E = 0
ag:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ax = E + 2
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2+E))))
	if a4 != 0 {
		E = ax
		goto ag
	}
	o = (ax - 2) >> 1
	goto p
h:
	m.StepsLeft = d - 1
	h = Fn8900(m, D, g, l1, l2, o, l5)
	a = m.M
	d = m.StepsLeft
	if l0 == g {
		e = h
		goto f
	}
	if base.B2i32(l1 < h)|base.B2i32(h <= 0) != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < a6 {
		goto g
	}
	aB = h << 1
	if aB == 0 {
		goto g
	}
	base.MemoryCopy(m, l0, g, aB)
g:
	if g == f {
		e = h
		goto f
	}
	m.StepsLeft = d - 1
	Fn1062(m, g)
	a = m.M
	d = m.StepsLeft
	e = h
	goto f
q:
	if uint32(l1) < 301 {
		g = f
		goto h
	}
	m.StepsLeft = d - 1
	aA = Fn1061(m, az)
	a = m.M
	d = m.StepsLeft
	if aA != 0 {
		g = aA
		goto h
	}
	p = l
	q = 7
	goto e
r:
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(l0+e<<1))) = uint16(aC)
	a8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if a8 == -124 {
		p = e
		q = aC
		goto e
	}
	j = e
	goto d
s:
	aD = -124
	goto t
}
func Fn8965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, n, c, aG, aH, s, aI, G, g, t, aJ, aK, H, I, J, K int32
	var aL, ak, aM, aN, o, p, aO, L, N, j, aP, q, O, al, P, am int32
	var aQ, an, aR, aS, d, ao, ap, aq, Q, R, u, v, S, ar, T, U int32
	var w, x, V, as, y, W, z, A, X, at, Y, au, e, h, f, l int32
	var aT, Z, B, C, aa, av, ab, aw, ax, ac, D, ad, E, ay, az, aA int32
	var ae, af, F, aB, ag, aC, aD, ah, i, k, aU, aE, ai, aj, aV, aF int32
	var aW, aX int32
	r = 0
	n = m.G0
	c = n + -64
	m.G0 = c
	m.StepsLeft = b - 1
	aG = Fn9121(m, l3)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r < aH {
		goto c
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25861476
	m.StepsLeft = b - 1
	Fn8478(m, n+-40, l0+4)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s < aI {
		j = r
		goto e
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	m.StepsLeft = b - 1
	Fn9128(m, aG, n+-56, n+-8, n+-4)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if t <= G {
		goto j
	}
	if g == 0 {
		L = t
		N = r
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = aK - 1
	I = 0
k:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	if H != 0 {
		o = t
		p = I
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J != 0 {
		goto l
	}
	K = g
m:
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	if J != 0 {
		goto n
	}
	ak = 4
o:
	aM = *(*int32)(unsafe.Add(a, uint32(aL+ak)))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	o = aN
	p = I
g:
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aO == 0 {
		L = o
		N = p
		goto f
	}
	if o <= 0 {
		j = p
		goto e
	}
	L = o
	N = p
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	j = N
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25861476
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aP != 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if q == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = 0
	if base.B2i32(O == al)|base.B2i32(O == 25542640) == al {
		goto p
	}
q:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = 0
	if base.B2i32(P == am)|base.B2i32(P == 25542640) == am {
		goto r
	}
s:
	if q == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aQ {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	m.StepsLeft = b - 1
	d = m.T0[aS].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	b = m.StepsLeft
	if (l1^d)&3 != 0 {
		goto t
	}
	ao = 0
	ap = base.B2i32(l2 != ao)
	if d&3 == ao {
		goto u
	}
	if l2 == 0 {
		goto v
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aq)
	if aq == 0 {
		goto w
	}
	Q = 1
	R = l1 + Q
	u = l2 - Q
	v = 0
	S = d + Q
	if base.B2i32(S&3 == v)|base.B2i32(u == v) == v {
		goto x
	}
	e = u
	h = S
	f = R
	l = base.B2i32(u != v)
b:
	if l == 0 {
		ah = f
		goto h
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aT == 0 {
		goto y
	}
	if uint32(e) < 4 {
		D = e
		ad = h
		E = f
		goto i
	}
	Z = e
	B = h
	C = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	av = -2139062144
	if (16843008-aa|aa)&av != av {
		ay = Z
		az = B
		aA = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	ab = 4
	aw = C + ab
	ax = B + ab
	ac = Z - ab
	if 3 < uint32(ac) {
		Z = ac
		B = ax
		C = aw
		goto z
	}
	D = ac
	ad = ax
	E = aw
i:
	if D == 0 {
		ah = E
		goto h
	}
	ay = D
	az = ad
	aA = E
A:
	ae = ay
	af = az
	F = aA
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aB)
	if aB == 0 {
		goto C
	}
	ag = 1
	aC = F + ag
	aD = ae - ag
	if aD != 0 {
		ae = aD
		af = af + ag
		F = aC
		goto B
	}
	ah = aC
h:
	i = 0
	k = ah
a:
	if i != 0 {
		goto D
	}
E:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = aU - 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aE
	if aE == 0 {
		goto F
	}
G:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	if aX == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
j:
	if g == 0 {
		o = t
		p = r
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = aJ
	I = g
	goto k
l:
	K = J
	goto m
n:
	ak = 12
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	D = l2
	ad = d
	E = l1
	goto i
u:
	e = l2
	h = d
	f = l1
	l = ap
	goto b
v:
	e = l2
	h = d
	f = l1
	l = ap
	goto b
w:
	i = l2
	k = l1
	goto a
x:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ar)
	if ar == 0 {
		i = u
		k = R
		goto a
	}
	T = 2
	U = l1 + T
	w = l2 - T
	x = 0
	V = d + T
	if base.B2i32(V&3 == x)|base.B2i32(w == x) != x {
		e = w
		h = V
		f = U
		l = base.B2i32(w != x)
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(as)
	if as == 0 {
		i = w
		k = U
		goto a
	}
	y = 3
	W = l1 + y
	z = l2 - y
	A = 0
	X = d + y
	if base.B2i32(X&y == A)|base.B2i32(z == A) != A {
		e = z
		h = X
		f = W
		l = base.B2i32(z != A)
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(at)
	if at == 0 {
		i = z
		k = W
		goto a
	}
	Y = 4
	au = l2 - Y
	e = au
	h = d + Y
	f = l1 + Y
	l = base.B2i32(au != 0)
	goto b
y:
	i = e
	k = f
	goto a
C:
	i = ae
	k = F
	goto a
D:
	base.MemoryFill(m, k, int32(0), i)
	goto E
F:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ai != 0 {
		goto H
	}
	aj = j
I:
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai != 0 {
		goto J
	}
	aF = 4
K:
	aW = *(*int32)(unsafe.Add(a, uint32(aV+aF)))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, aj)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	aj = ai
	goto I
J:
	aF = 12
	goto K
}
func Fn8993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, bL, i, bM, bN, bO, j, bP, bQ, O, bR, bS, b, bT, bU, P int32
	var Q, l, e, n, bV, bW, bX, R, bY, S, bZ, c, k, b0, T, U int32
	var V, o, W, X, Y, Z, p, aa, ab, ac, ad, q, ae, af, ag, ah int32
	var r, ai, aj, ak, al, s, am, an, ao, ap, t, aq, ar, as, at, u int32
	var au, av, aw, ax, v, ay, az, aA, aB, w, aC, aD, aE, aF, x, aG int32
	var aH, aI, aJ, y, aK, aL, aM, aN, z, aO, aP, aQ, aR, A, aS, aT int32
	var aU, aV, B, aW, aX, aY, aZ, C, a0, a1, a2, a3, D, a4, a5, a6 int32
	var a7, E, a8, a9, ba, bb, F, bc, bd, be, bf, G, bg, bh, bi, bj int32
	var H, bk, bl, bm, bn, I, bo, bp, bq, br, J, bs, K, b1, bt, bu int32
	var bv, L, bw, bx, by, b2, b3, b4, N, b5, b6, b7, bz, b8, b9, ca int32
	var bA, cb, bB, bC, bD, cc, bE, cd, ce, cf, bF, cg, ch, ci, bG, cj int32
	var ck, f, bH, bI, cl, cm, bJ, cn, bK, g int32
	h = 0
	bL = m.G0
	i = bL - 16
	m.G0 = i
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < bM {
		g = h
		goto b
	}
	if 24 <= uint32(l1) {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	m.StepsLeft = d - 1
	j = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	d = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+56))
	m.StepsLeft = d - 1
	O = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	d = m.StepsLeft
	if j == O {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	m.StepsLeft = d - 1
	b = m.T0[bS].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	d = m.StepsLeft
	if b == 0 {
		goto e
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	bU = bT | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(bU)
	P = b + l1<<2 + 4
	l = j
	n = j
	Q = l
	e = n
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bV&8 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(P))) = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if R == 127 {
		goto i
	}
	N = R
j:
	b5 = N + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(b5)
	*(*uint8)(unsafe.Add(a, uint32(l1+b+100))) = uint8(N)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	b7 = b6 & 244
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(b7)
	bz = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bz < b8 {
		f = bz
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+124))
	m.StepsLeft = d - 1
	m.T0[ca].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	d = m.StepsLeft
	bA = 0
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bA < cb {
		f = bA
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bB&20 == 4 {
		goto k
	}
	bC = -12
l:
	bD = bC & bB
	cc = bD | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cc)
	bE = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bE < cd {
		f = bE
		goto a
	}
	if bD&2 == 0 {
		goto m
	}
n:
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	f = ck
a:
	if f != e {
		bI = Q
		goto o
	}
	bH = e - 1
	if O < e {
		l = e
		n = bH
		Q = l
		e = n
		goto f
	}
	bI = bH + 1
o:
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = d - 1
	m.T0[cm].(func(*base.Module, int32))(m, b)
	a = m.M
	d = m.StepsLeft
	bJ = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cn <= bJ {
		goto p
	}
	bK = bJ
q:
	g = bK
b:
	m.G0 = i + 16
	m.StepsLeft = d
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	g = h
	goto b
d:
	g = j
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	g = h
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+128))
	m.StepsLeft = d - 1
	m.T0[bX].(func(*base.Module, int32, int32))(m, b, i+12)
	a = m.M
	d = m.StepsLeft
	goto h
i:
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(bY)
	S = 24
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	c = base.I32_extend8_s(bZ)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	b0 = base.B2i32(base.I32_extend8_s(k) <= c)
	T = 127
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+101)))
	V = base.I32_extend8_s(U)
	if base.I32_extend8_s(k) <= c {
		goto s
	}
	o = k
t:
	W = base.B2i32(c < V) & base.B2i32(V < base.I32_extend8_s(o))
	if W != 0 {
		goto u
	}
	X = 0 - (b0 | base.B2i32(k == T))
v:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	Z = base.I32_extend8_s(Y)
	if W != 0 {
		goto w
	}
	p = o
x:
	aa = base.B2i32(c < Z) & base.B2i32(Z < base.I32_extend8_s(p))
	if aa != 0 {
		goto y
	}
	ab = X
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	ad = base.I32_extend8_s(ac)
	if aa != 0 {
		goto A
	}
	q = p
B:
	ae = base.B2i32(c < ad) & base.B2i32(ad < base.I32_extend8_s(q))
	if ae != 0 {
		goto C
	}
	af = ab
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	ah = base.I32_extend8_s(ag)
	if ae != 0 {
		goto E
	}
	r = q
F:
	ai = base.B2i32(c < ah) & base.B2i32(ah < base.I32_extend8_s(r))
	if ai != 0 {
		goto G
	}
	aj = af
H:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	al = base.I32_extend8_s(ak)
	if ai != 0 {
		goto I
	}
	s = r
J:
	am = base.B2i32(c < al) & base.B2i32(al < base.I32_extend8_s(s))
	if am != 0 {
		goto K
	}
	an = aj
L:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	ap = base.I32_extend8_s(ao)
	if am != 0 {
		goto M
	}
	t = s
N:
	aq = base.B2i32(c < ap) & base.B2i32(ap < base.I32_extend8_s(t))
	if aq != 0 {
		goto O
	}
	ar = an
P:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	at = base.I32_extend8_s(as)
	if aq != 0 {
		goto Q
	}
	u = t
R:
	au = base.B2i32(c < at) & base.B2i32(at < base.I32_extend8_s(u))
	if au != 0 {
		goto S
	}
	av = ar
T:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	ax = base.I32_extend8_s(aw)
	if au != 0 {
		goto U
	}
	v = u
V:
	ay = base.B2i32(c < ax) & base.B2i32(ax < base.I32_extend8_s(v))
	if ay != 0 {
		goto W
	}
	az = av
X:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	aB = base.I32_extend8_s(aA)
	if ay != 0 {
		goto Y
	}
	w = v
Z:
	aC = base.B2i32(c < aB) & base.B2i32(aB < base.I32_extend8_s(w))
	if aC != 0 {
		goto aa
	}
	aD = az
ab:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+110)))
	aF = base.I32_extend8_s(aE)
	if aC != 0 {
		goto ac
	}
	x = w
ad:
	aG = base.B2i32(c < aF) & base.B2i32(aF < base.I32_extend8_s(x))
	if aG != 0 {
		goto ae
	}
	aH = aD
af:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	aJ = base.I32_extend8_s(aI)
	if aG != 0 {
		goto ag
	}
	y = x
ah:
	aK = base.B2i32(c < aJ) & base.B2i32(aJ < base.I32_extend8_s(y))
	if aK != 0 {
		goto ai
	}
	aL = aH
aj:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	aN = base.I32_extend8_s(aM)
	if aK != 0 {
		goto ak
	}
	z = y
al:
	aO = base.B2i32(c < aN) & base.B2i32(aN < base.I32_extend8_s(z))
	if aO != 0 {
		goto am
	}
	aP = aL
an:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	aR = base.I32_extend8_s(aQ)
	if aO != 0 {
		goto ao
	}
	A = z
ap:
	aS = base.B2i32(c < aR) & base.B2i32(aR < base.I32_extend8_s(A))
	if aS != 0 {
		goto aq
	}
	aT = aP
ar:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	aV = base.I32_extend8_s(aU)
	if aS != 0 {
		goto as
	}
	B = A
at:
	aW = base.B2i32(c < aV) & base.B2i32(aV < base.I32_extend8_s(B))
	if aW != 0 {
		goto au
	}
	aX = aT
av:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	aZ = base.I32_extend8_s(aY)
	if aW != 0 {
		goto aw
	}
	C = B
ax:
	a0 = base.B2i32(c < aZ) & base.B2i32(aZ < base.I32_extend8_s(C))
	if a0 != 0 {
		goto ay
	}
	a1 = aX
az:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	a3 = base.I32_extend8_s(a2)
	if a0 != 0 {
		goto aA
	}
	D = C
aB:
	a4 = base.B2i32(c < a3) & base.B2i32(a3 < base.I32_extend8_s(D))
	if a4 != 0 {
		goto aC
	}
	a5 = a1
aD:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+117)))
	a7 = base.I32_extend8_s(a6)
	if a4 != 0 {
		goto aE
	}
	E = D
aF:
	a8 = base.B2i32(c < a7) & base.B2i32(a7 < base.I32_extend8_s(E))
	if a8 != 0 {
		goto aG
	}
	a9 = a5
aH:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+118)))
	bb = base.I32_extend8_s(ba)
	if a8 != 0 {
		goto aI
	}
	F = E
aJ:
	bc = base.B2i32(c < bb) & base.B2i32(bb < base.I32_extend8_s(F))
	if bc != 0 {
		goto aK
	}
	bd = a9
aL:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+119)))
	bf = base.I32_extend8_s(be)
	if bc != 0 {
		goto aM
	}
	G = F
aN:
	bg = base.B2i32(c < bf) & base.B2i32(bf < base.I32_extend8_s(G))
	if bg != 0 {
		goto aO
	}
	bh = bd
aP:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	bj = base.I32_extend8_s(bi)
	if bg != 0 {
		goto aQ
	}
	H = G
aR:
	bk = base.B2i32(c < bj) & base.B2i32(bj < base.I32_extend8_s(H))
	if bk != 0 {
		goto aS
	}
	bl = bh
aT:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	bn = base.I32_extend8_s(bm)
	if bk != 0 {
		goto aU
	}
	I = H
aV:
	bo = base.B2i32(c < bn) & base.B2i32(bn < base.I32_extend8_s(I))
	if bo != 0 {
		goto aW
	}
	bp = bl
aX:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+122)))
	br = base.I32_extend8_s(bq)
	if bo != 0 {
		goto aY
	}
	J = I
aZ:
	bs = base.B2i32(c < br) & base.B2i32(br < base.I32_extend8_s(J))
	if bs != 0 {
		goto a0
	}
	K = bp
a1:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+123)))
	bt = base.I32_extend8_s(b1)
	if bs != 0 {
		goto a2
	}
	bu = J
a3:
	if bt < base.I32_extend8_s(bu) {
		goto a4
	}
	bv = K
a5:
	if c < bt {
		goto a6
	}
	L = K
a7:
	if 0 <= L {
		goto a8
	}
a9:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	b3 = b2 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(b3)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	N = b4
	goto j
s:
	o = T
	goto t
u:
	X = 1
	goto v
w:
	p = U
	goto x
y:
	ab = 2
	goto z
A:
	q = Y
	goto B
C:
	af = 3
	goto D
E:
	r = ac
	goto F
G:
	aj = 4
	goto H
I:
	s = ag
	goto J
K:
	an = 5
	goto L
M:
	t = ak
	goto N
O:
	ar = 6
	goto P
Q:
	u = ao
	goto R
S:
	av = 7
	goto T
U:
	v = as
	goto V
W:
	az = 8
	goto X
Y:
	w = aw
	goto Z
aa:
	aD = 9
	goto ab
ac:
	x = aA
	goto ad
ae:
	aH = 10
	goto af
ag:
	y = aE
	goto ah
ai:
	aL = 11
	goto aj
ak:
	z = aI
	goto al
am:
	aP = 12
	goto an
ao:
	A = aM
	goto ap
aq:
	aT = 13
	goto ar
as:
	B = aQ
	goto at
au:
	aX = 14
	goto av
aw:
	C = aU
	goto ax
ay:
	a1 = 15
	goto az
aA:
	D = aY
	goto aB
aC:
	a5 = 16
	goto aD
aE:
	E = a2
	goto aF
aG:
	a9 = 17
	goto aH
aI:
	F = a6
	goto aJ
aK:
	bd = 18
	goto aL
aM:
	G = ba
	goto aN
aO:
	bh = 19
	goto aP
aQ:
	H = be
	goto aR
aS:
	bl = 20
	goto aT
aU:
	I = bi
	goto aV
aW:
	bp = 21
	goto aX
aY:
	J = bm
	goto aZ
a0:
	K = 22
	goto a1
a2:
	bu = bq
	goto a3
a4:
	bv = 23
	goto a5
a6:
	L = bv
	goto a7
a8:
	bw = 1
	bx = c + bw
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(L+(b+100)))) = uint8(bx)
	by = S - bw
	if by != 0 {
		S = by
		goto r
	}
	goto a9
k:
	bC = -10
	goto l
m:
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+128))
	m.StepsLeft = d - 1
	m.T0[cf].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	d = m.StepsLeft
	bF = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bF < cg {
		f = bF
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	ci = ch | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(ci)
	bG = 0
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bG < cj {
		f = bG
		goto a
	}
	goto n
p:
	bK = bI
	goto q
}
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fa, f, fb, fc, fd, v, bF, w, x, y, g, bG, z, A, B, bH int32
	var C, D, E, h, bI, F, G, H, bJ, I, J, K, i, bK, L, N int32
	var O, bL, P, Q, R, j, bM, S, T, U, bN, V, W, X, k, bO int32
	var Y, Z, aa, bP, ab, ac, ad, l, bQ, ae, af, ag, bR, ah, ai, aj int32
	var n, bS, ak, al, am, bT, an, ao, ap, o, bU, aq, ar, as, bV, at int32
	var au, av, p, bW, aw, ax, ay, bX, az, aA, aB, q, bY, aC, aD, aE int32
	var bZ, aF, aG, aH, r, b0, aI, aJ, aK, b1, aL, aM, aN, s, b2, aO int32
	var aP, e, fe, ff, fg, b3, fh, b4, fi, c, t, fj, b5, b6, b7, aQ int32
	var b8, b9, ca, cb, aR, cc, cd, ce, cf, aS, cg, ch, ci, cj, aT, ck int32
	var cl, cm, cn, aU, co, cp, cq, cr, aV, cs, ct, cu, cv, aW, cw, cx int32
	var cy, cz, aX, cA, cB, cC, cD, aY, cE, cF, cG, cH, aZ, cI, cJ, cK int32
	var cL, a0, cM, cN, cO, cP, a1, cQ, cR, cS, cT, a2, cU, cV, cW, cX int32
	var a3, cY, cZ, c0, c1, a4, c2, c3, c4, c5, a5, c6, c7, c8, c9, a6 int32
	var da, db, dc, dd, a7, de, df, dg, dh, a8, di, dj, dk, dl, a9, dm int32
	var dn, do, dp, ba, dq, dr, ds, dt, bb, du, bc, fk, dv, dw, dx, bd int32
	var dy, dz, dA, fl, fm, fn, be, bf, fo, dB, fp, dC, fq, d, u, fr int32
	var dD, dE, dF, bg, dG, dH, dI, dJ, bh, dK, dL, dM, dN, bi, dO, dP int32
	var dQ, dR, bj, dS, dT, dU, dV, bk, dW, dX, dY, dZ, bl, d0, d1, d2 int32
	var d3, bm, d4, d5, d6, d7, bn, d8, d9, ea, eb, bo, ec, ed, ee, ef int32
	var bp, eg, eh, ei, ej, bq, ek, el, em, en, br, eo, ep, eq, er, bs int32
	var es, et, eu, ev, bt, ew, ex, ey, ez, bu, eA, eB, eC, eD, bv, eE int32
	var eF, eG, eH, bw, eI, eJ, eK, eL, bx, eM, eN, eO, eP, by, eQ, eR int32
	var eS, eT, bz, eU, eV, eW, eX, bA, eY, eZ, e0, e1, bB, e2, bC, fs int32
	var e3, e4, e5, bD, e6, e7, e8, ft, fu, fv, fw, bE, e9, fx int32
	fa = m.G0
	f = fa - 16
	m.G0 = f
	fb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fb {
		goto c
	}
	m.StepsLeft = b - 1
	fc = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	if fc != 3 {
		goto b
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fd != 77 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if base.B2i32(v == 0)|base.B2i32(v != bF) != 0 {
		z = v
		A = bF
		goto d
	}
	w = l1 + 1
	x = 8578497
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if g == 0 {
		z = g
		A = y
		goto d
	}
	bG = 1
	if g == y {
		w = w + bG
		x = x + bG
		goto q
	}
	z = g
	A = y
d:
	if z-A == 0 {
		goto r
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if base.B2i32(B == 0)|base.B2i32(B != bH) != 0 {
		F = B
		G = bH
		goto e
	}
	C = l1 + 1
	D = 8578220
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if h == 0 {
		F = h
		G = E
		goto e
	}
	bI = 1
	if h == E {
		C = C + bI
		D = D + bI
		goto s
	}
	F = h
	G = E
e:
	if F-G == 0 {
		goto t
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if base.B2i32(H == 0)|base.B2i32(H != bJ) != 0 {
		L = H
		N = bJ
		goto f
	}
	I = l1 + 1
	J = 8576872
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if i == 0 {
		L = i
		N = K
		goto f
	}
	bK = 1
	if i == K {
		I = I + bK
		J = J + bK
		goto u
	}
	L = i
	N = K
f:
	if L-N == 0 {
		goto v
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if base.B2i32(O == 0)|base.B2i32(O != bL) != 0 {
		S = O
		T = bL
		goto g
	}
	P = l1 + 1
	Q = 8576568
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if j == 0 {
		S = j
		T = R
		goto g
	}
	bM = 1
	if j == R {
		P = P + bM
		Q = Q + bM
		goto w
	}
	S = j
	T = R
g:
	if S-T == 0 {
		goto x
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if base.B2i32(U == 0)|base.B2i32(U != bN) != 0 {
		Y = U
		Z = bN
		goto h
	}
	V = l1 + 1
	W = 8574978
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if k == 0 {
		Y = k
		Z = X
		goto h
	}
	bO = 1
	if k == X {
		V = V + bO
		W = W + bO
		goto y
	}
	Y = k
	Z = X
h:
	if Y-Z == 0 {
		goto z
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if base.B2i32(aa == 0)|base.B2i32(aa != bP) != 0 {
		ae = aa
		af = bP
		goto i
	}
	ab = l1 + 1
	ac = 8574910
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if l == 0 {
		ae = l
		af = ad
		goto i
	}
	bQ = 1
	if l == ad {
		ab = ab + bQ
		ac = ac + bQ
		goto A
	}
	ae = l
	af = ad
i:
	if ae-af == 0 {
		goto B
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if base.B2i32(ag == 0)|base.B2i32(ag != bR) != 0 {
		ak = ag
		al = bR
		goto j
	}
	ah = l1 + 1
	ai = 8574504
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if n == 0 {
		ak = n
		al = aj
		goto j
	}
	bS = 1
	if n == aj {
		ah = ah + bS
		ai = ai + bS
		goto C
	}
	ak = n
	al = aj
j:
	if ak-al == 0 {
		goto D
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if base.B2i32(am == 0)|base.B2i32(am != bT) != 0 {
		aq = am
		ar = bT
		goto k
	}
	an = l1 + 1
	ao = 8574361
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if o == 0 {
		aq = o
		ar = ap
		goto k
	}
	bU = 1
	if o == ap {
		an = an + bU
		ao = ao + bU
		goto E
	}
	aq = o
	ar = ap
k:
	if aq-ar == 0 {
		goto F
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if base.B2i32(as == 0)|base.B2i32(as != bV) != 0 {
		aw = as
		ax = bV
		goto l
	}
	at = l1 + 1
	au = 8573672
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if p == 0 {
		aw = p
		ax = av
		goto l
	}
	bW = 1
	if p == av {
		at = at + bW
		au = au + bW
		goto G
	}
	aw = p
	ax = av
l:
	if aw-ax == 0 {
		goto H
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if base.B2i32(ay == 0)|base.B2i32(ay != bX) != 0 {
		aC = ay
		aD = bX
		goto m
	}
	az = l1 + 1
	aA = 8578923
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if q == 0 {
		aC = q
		aD = aB
		goto m
	}
	bY = 1
	if q == aB {
		az = az + bY
		aA = aA + bY
		goto I
	}
	aC = q
	aD = aB
m:
	if aC-aD == 0 {
		goto J
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if base.B2i32(aE == 0)|base.B2i32(aE != bZ) != 0 {
		aI = aE
		aJ = bZ
		goto n
	}
	aF = l1 + 1
	aG = 8578476
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if r == 0 {
		aI = r
		aJ = aH
		goto n
	}
	b0 = 1
	if r == aH {
		aF = aF + b0
		aG = aG + b0
		goto K
	}
	aI = r
	aJ = aH
n:
	if aI-aJ == 0 {
		goto L
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if base.B2i32(aK == 0)|base.B2i32(aK != b1) != 0 {
		aO = aK
		aP = b1
		goto o
	}
	aL = l1 + 1
	aM = 8578146
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if s == 0 {
		aO = s
		aP = aN
		goto o
	}
	b2 = 1
	if s == aN {
		aL = aL + b2
		aM = aM + b2
		goto M
	}
	aO = s
	aP = aN
o:
	if aO-aP != 0 {
		goto b
	}
	e = 11
a:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if fe&8 != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if b3 == 127 {
		goto P
	}
	be = b3
Q:
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	bf = be + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bf)
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	dB = fo & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(dB)
	if bf&255 == 127 {
		goto R
	}
	bE = bf
	e9 = dB
S:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(e9)
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(bE)
	fx = bE + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(fx)
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
r:
	e = 0
	goto a
t:
	e = 1
	goto a
v:
	e = 2
	goto a
x:
	e = 3
	goto a
z:
	e = 4
	goto a
B:
	e = 5
	goto a
D:
	e = 6
	goto a
F:
	e = 7
	goto a
H:
	e = 8
	goto a
J:
	e = 9
	goto a
L:
	e = 10
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+128))
	m.StepsLeft = b - 1
	m.T0[fg].(func(*base.Module, int32, int32))(m, l0, f+12)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	fh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(fh)
	b4 = 24
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	c = base.I32_extend8_s(fi)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	fj = base.B2i32(base.I32_extend8_s(t) <= c)
	b5 = 127
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	b7 = base.I32_extend8_s(b6)
	if base.I32_extend8_s(t) <= c {
		goto U
	}
	aQ = t
V:
	b8 = base.B2i32(c < b7) & base.B2i32(b7 < base.I32_extend8_s(aQ))
	if b8 != 0 {
		goto W
	}
	b9 = 0 - (fj | base.B2i32(t == b5))
X:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	cb = base.I32_extend8_s(ca)
	if b8 != 0 {
		goto Y
	}
	aR = aQ
Z:
	cc = base.B2i32(c < cb) & base.B2i32(cb < base.I32_extend8_s(aR))
	if cc != 0 {
		goto aa
	}
	cd = b9
ab:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	cf = base.I32_extend8_s(ce)
	if cc != 0 {
		goto ac
	}
	aS = aR
ad:
	cg = base.B2i32(c < cf) & base.B2i32(cf < base.I32_extend8_s(aS))
	if cg != 0 {
		goto ae
	}
	ch = cd
af:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	cj = base.I32_extend8_s(ci)
	if cg != 0 {
		goto ag
	}
	aT = aS
ah:
	ck = base.B2i32(c < cj) & base.B2i32(cj < base.I32_extend8_s(aT))
	if ck != 0 {
		goto ai
	}
	cl = ch
aj:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	cn = base.I32_extend8_s(cm)
	if ck != 0 {
		goto ak
	}
	aU = aT
al:
	co = base.B2i32(c < cn) & base.B2i32(cn < base.I32_extend8_s(aU))
	if co != 0 {
		goto am
	}
	cp = cl
an:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	cr = base.I32_extend8_s(cq)
	if co != 0 {
		goto ao
	}
	aV = aU
ap:
	cs = base.B2i32(c < cr) & base.B2i32(cr < base.I32_extend8_s(aV))
	if cs != 0 {
		goto aq
	}
	ct = cp
ar:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	cv = base.I32_extend8_s(cu)
	if cs != 0 {
		goto as
	}
	aW = aV
at:
	cw = base.B2i32(c < cv) & base.B2i32(cv < base.I32_extend8_s(aW))
	if cw != 0 {
		goto au
	}
	cx = ct
av:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	cz = base.I32_extend8_s(cy)
	if cw != 0 {
		goto aw
	}
	aX = aW
ax:
	cA = base.B2i32(c < cz) & base.B2i32(cz < base.I32_extend8_s(aX))
	if cA != 0 {
		goto ay
	}
	cB = cx
az:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	cD = base.I32_extend8_s(cC)
	if cA != 0 {
		goto aA
	}
	aY = aX
aB:
	cE = base.B2i32(c < cD) & base.B2i32(cD < base.I32_extend8_s(aY))
	if cE != 0 {
		goto aC
	}
	cF = cB
aD:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	cH = base.I32_extend8_s(cG)
	if cE != 0 {
		goto aE
	}
	aZ = aY
aF:
	cI = base.B2i32(c < cH) & base.B2i32(cH < base.I32_extend8_s(aZ))
	if cI != 0 {
		goto aG
	}
	cJ = cF
aH:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	cL = base.I32_extend8_s(cK)
	if cI != 0 {
		goto aI
	}
	a0 = aZ
aJ:
	cM = base.B2i32(c < cL) & base.B2i32(cL < base.I32_extend8_s(a0))
	if cM != 0 {
		goto aK
	}
	cN = cJ
aL:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	cP = base.I32_extend8_s(cO)
	if cM != 0 {
		goto aM
	}
	a1 = a0
aN:
	cQ = base.B2i32(c < cP) & base.B2i32(cP < base.I32_extend8_s(a1))
	if cQ != 0 {
		goto aO
	}
	cR = cN
aP:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	cT = base.I32_extend8_s(cS)
	if cQ != 0 {
		goto aQ
	}
	a2 = a1
aR:
	cU = base.B2i32(c < cT) & base.B2i32(cT < base.I32_extend8_s(a2))
	if cU != 0 {
		goto aS
	}
	cV = cR
aT:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	cX = base.I32_extend8_s(cW)
	if cU != 0 {
		goto aU
	}
	a3 = a2
aV:
	cY = base.B2i32(c < cX) & base.B2i32(cX < base.I32_extend8_s(a3))
	if cY != 0 {
		goto aW
	}
	cZ = cV
aX:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	c1 = base.I32_extend8_s(c0)
	if cY != 0 {
		goto aY
	}
	a4 = a3
aZ:
	c2 = base.B2i32(c < c1) & base.B2i32(c1 < base.I32_extend8_s(a4))
	if c2 != 0 {
		goto a0
	}
	c3 = cZ
a1:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	c5 = base.I32_extend8_s(c4)
	if c2 != 0 {
		goto a2
	}
	a5 = a4
a3:
	c6 = base.B2i32(c < c5) & base.B2i32(c5 < base.I32_extend8_s(a5))
	if c6 != 0 {
		goto a4
	}
	c7 = c3
a5:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	c9 = base.I32_extend8_s(c8)
	if c6 != 0 {
		goto a6
	}
	a6 = a5
a7:
	da = base.B2i32(c < c9) & base.B2i32(c9 < base.I32_extend8_s(a6))
	if da != 0 {
		goto a8
	}
	db = c7
a9:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	dd = base.I32_extend8_s(dc)
	if da != 0 {
		goto ba
	}
	a7 = a6
bb:
	de = base.B2i32(c < dd) & base.B2i32(dd < base.I32_extend8_s(a7))
	if de != 0 {
		goto bc
	}
	df = db
bd:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	dh = base.I32_extend8_s(dg)
	if de != 0 {
		goto be
	}
	a8 = a7
bf:
	di = base.B2i32(c < dh) & base.B2i32(dh < base.I32_extend8_s(a8))
	if di != 0 {
		goto bg
	}
	dj = df
bh:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	dl = base.I32_extend8_s(dk)
	if di != 0 {
		goto bi
	}
	a9 = a8
bj:
	dm = base.B2i32(c < dl) & base.B2i32(dl < base.I32_extend8_s(a9))
	if dm != 0 {
		goto bk
	}
	dn = dj
bl:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	dp = base.I32_extend8_s(do)
	if dm != 0 {
		goto bm
	}
	ba = a9
bn:
	dq = base.B2i32(c < dp) & base.B2i32(dp < base.I32_extend8_s(ba))
	if dq != 0 {
		goto bo
	}
	dr = dn
bp:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	dt = base.I32_extend8_s(ds)
	if dq != 0 {
		goto bq
	}
	bb = ba
br:
	du = base.B2i32(c < dt) & base.B2i32(dt < base.I32_extend8_s(bb))
	if du != 0 {
		goto bs
	}
	bc = dr
bt:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	dv = base.I32_extend8_s(fk)
	if du != 0 {
		goto bu
	}
	dw = bb
bv:
	if dv < base.I32_extend8_s(dw) {
		goto bw
	}
	dx = bc
bx:
	if c < dv {
		goto by
	}
	bd = bc
bz:
	if 0 <= bd {
		goto bA
	}
bB:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	fm = fl + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(fm)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	be = fn
	goto Q
U:
	aQ = b5
	goto V
W:
	b9 = 1
	goto X
Y:
	aR = b6
	goto Z
aa:
	cd = 2
	goto ab
ac:
	aS = ca
	goto ad
ae:
	ch = 3
	goto af
ag:
	aT = ce
	goto ah
ai:
	cl = 4
	goto aj
ak:
	aU = ci
	goto al
am:
	cp = 5
	goto an
ao:
	aV = cm
	goto ap
aq:
	ct = 6
	goto ar
as:
	aW = cq
	goto at
au:
	cx = 7
	goto av
aw:
	aX = cu
	goto ax
ay:
	cB = 8
	goto az
aA:
	aY = cy
	goto aB
aC:
	cF = 9
	goto aD
aE:
	aZ = cC
	goto aF
aG:
	cJ = 10
	goto aH
aI:
	a0 = cG
	goto aJ
aK:
	cN = 11
	goto aL
aM:
	a1 = cK
	goto aN
aO:
	cR = 12
	goto aP
aQ:
	a2 = cO
	goto aR
aS:
	cV = 13
	goto aT
aU:
	a3 = cS
	goto aV
aW:
	cZ = 14
	goto aX
aY:
	a4 = cW
	goto aZ
a0:
	c3 = 15
	goto a1
a2:
	a5 = c0
	goto a3
a4:
	c7 = 16
	goto a5
a6:
	a6 = c4
	goto a7
a8:
	db = 17
	goto a9
ba:
	a7 = c8
	goto bb
bc:
	df = 18
	goto bd
be:
	a8 = dc
	goto bf
bg:
	dj = 19
	goto bh
bi:
	a9 = dg
	goto bj
bk:
	dn = 20
	goto bl
bm:
	ba = dk
	goto bn
bo:
	dr = 21
	goto bp
bq:
	bb = do
	goto br
bs:
	bc = 22
	goto bt
bu:
	dw = ds
	goto bv
bw:
	dx = 23
	goto bx
by:
	bd = dx
	goto bz
bA:
	dy = 1
	dz = c + dy
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(bd+(l0+100)))) = uint8(dz)
	dA = b4 - dy
	if dA != 0 {
		b4 = dA
		goto T
	}
	goto bB
R:
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(fp)
	dC = 24
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	d = base.I32_extend8_s(fq)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	fr = base.B2i32(base.I32_extend8_s(u) <= d)
	dD = 127
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	dF = base.I32_extend8_s(dE)
	if base.I32_extend8_s(u) <= d {
		goto bD
	}
	bg = u
bE:
	dG = base.B2i32(d < dF) & base.B2i32(dF < base.I32_extend8_s(bg))
	if dG != 0 {
		goto bF
	}
	dH = 0 - (fr | base.B2i32(u == dD))
bG:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	dJ = base.I32_extend8_s(dI)
	if dG != 0 {
		goto bH
	}
	bh = bg
bI:
	dK = base.B2i32(d < dJ) & base.B2i32(dJ < base.I32_extend8_s(bh))
	if dK != 0 {
		goto bJ
	}
	dL = dH
bK:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	dN = base.I32_extend8_s(dM)
	if dK != 0 {
		goto bL
	}
	bi = bh
bM:
	dO = base.B2i32(d < dN) & base.B2i32(dN < base.I32_extend8_s(bi))
	if dO != 0 {
		goto bN
	}
	dP = dL
bO:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	dR = base.I32_extend8_s(dQ)
	if dO != 0 {
		goto bP
	}
	bj = bi
bQ:
	dS = base.B2i32(d < dR) & base.B2i32(dR < base.I32_extend8_s(bj))
	if dS != 0 {
		goto bR
	}
	dT = dP
bS:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	dV = base.I32_extend8_s(dU)
	if dS != 0 {
		goto bT
	}
	bk = bj
bU:
	dW = base.B2i32(d < dV) & base.B2i32(dV < base.I32_extend8_s(bk))
	if dW != 0 {
		goto bV
	}
	dX = dT
bW:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	dZ = base.I32_extend8_s(dY)
	if dW != 0 {
		goto bX
	}
	bl = bk
bY:
	d0 = base.B2i32(d < dZ) & base.B2i32(dZ < base.I32_extend8_s(bl))
	if d0 != 0 {
		goto bZ
	}
	d1 = dX
b0:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	d3 = base.I32_extend8_s(d2)
	if d0 != 0 {
		goto b1
	}
	bm = bl
b2:
	d4 = base.B2i32(d < d3) & base.B2i32(d3 < base.I32_extend8_s(bm))
	if d4 != 0 {
		goto b3
	}
	d5 = d1
b4:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	d7 = base.I32_extend8_s(d6)
	if d4 != 0 {
		goto b5
	}
	bn = bm
b6:
	d8 = base.B2i32(d < d7) & base.B2i32(d7 < base.I32_extend8_s(bn))
	if d8 != 0 {
		goto b7
	}
	d9 = d5
b8:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	eb = base.I32_extend8_s(ea)
	if d8 != 0 {
		goto b9
	}
	bo = bn
ca:
	ec = base.B2i32(d < eb) & base.B2i32(eb < base.I32_extend8_s(bo))
	if ec != 0 {
		goto cb
	}
	ed = d9
cc:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	ef = base.I32_extend8_s(ee)
	if ec != 0 {
		goto cd
	}
	bp = bo
ce:
	eg = base.B2i32(d < ef) & base.B2i32(ef < base.I32_extend8_s(bp))
	if eg != 0 {
		goto cf
	}
	eh = ed
cg:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	ej = base.I32_extend8_s(ei)
	if eg != 0 {
		goto ch
	}
	bq = bp
ci:
	ek = base.B2i32(d < ej) & base.B2i32(ej < base.I32_extend8_s(bq))
	if ek != 0 {
		goto cj
	}
	el = eh
ck:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	en = base.I32_extend8_s(em)
	if ek != 0 {
		goto cl
	}
	br = bq
cm:
	eo = base.B2i32(d < en) & base.B2i32(en < base.I32_extend8_s(br))
	if eo != 0 {
		goto cn
	}
	ep = el
co:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	er = base.I32_extend8_s(eq)
	if eo != 0 {
		goto cp
	}
	bs = br
cq:
	es = base.B2i32(d < er) & base.B2i32(er < base.I32_extend8_s(bs))
	if es != 0 {
		goto cr
	}
	et = ep
cs:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	ev = base.I32_extend8_s(eu)
	if es != 0 {
		goto ct
	}
	bt = bs
cu:
	ew = base.B2i32(d < ev) & base.B2i32(ev < base.I32_extend8_s(bt))
	if ew != 0 {
		goto cv
	}
	ex = et
cw:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	ez = base.I32_extend8_s(ey)
	if ew != 0 {
		goto cx
	}
	bu = bt
cy:
	eA = base.B2i32(d < ez) & base.B2i32(ez < base.I32_extend8_s(bu))
	if eA != 0 {
		goto cz
	}
	eB = ex
cA:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	eD = base.I32_extend8_s(eC)
	if eA != 0 {
		goto cB
	}
	bv = bu
cC:
	eE = base.B2i32(d < eD) & base.B2i32(eD < base.I32_extend8_s(bv))
	if eE != 0 {
		goto cD
	}
	eF = eB
cE:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	eH = base.I32_extend8_s(eG)
	if eE != 0 {
		goto cF
	}
	bw = bv
cG:
	eI = base.B2i32(d < eH) & base.B2i32(eH < base.I32_extend8_s(bw))
	if eI != 0 {
		goto cH
	}
	eJ = eF
cI:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	eL = base.I32_extend8_s(eK)
	if eI != 0 {
		goto cJ
	}
	bx = bw
cK:
	eM = base.B2i32(d < eL) & base.B2i32(eL < base.I32_extend8_s(bx))
	if eM != 0 {
		goto cL
	}
	eN = eJ
cM:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	eP = base.I32_extend8_s(eO)
	if eM != 0 {
		goto cN
	}
	by = bx
cO:
	eQ = base.B2i32(d < eP) & base.B2i32(eP < base.I32_extend8_s(by))
	if eQ != 0 {
		goto cP
	}
	eR = eN
cQ:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	eT = base.I32_extend8_s(eS)
	if eQ != 0 {
		goto cR
	}
	bz = by
cS:
	eU = base.B2i32(d < eT) & base.B2i32(eT < base.I32_extend8_s(bz))
	if eU != 0 {
		goto cT
	}
	eV = eR
cU:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	eX = base.I32_extend8_s(eW)
	if eU != 0 {
		goto cV
	}
	bA = bz
cW:
	eY = base.B2i32(d < eX) & base.B2i32(eX < base.I32_extend8_s(bA))
	if eY != 0 {
		goto cX
	}
	eZ = eV
cY:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	e1 = base.I32_extend8_s(e0)
	if eY != 0 {
		goto cZ
	}
	bB = bA
c0:
	e2 = base.B2i32(d < e1) & base.B2i32(e1 < base.I32_extend8_s(bB))
	if e2 != 0 {
		goto c1
	}
	bC = eZ
c2:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	e3 = base.I32_extend8_s(fs)
	if e2 != 0 {
		goto c3
	}
	e4 = bB
c4:
	if e3 < base.I32_extend8_s(e4) {
		goto c5
	}
	e5 = bC
c6:
	if d < e3 {
		goto c7
	}
	bD = bC
c8:
	if 0 <= bD {
		goto c9
	}
p:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	fu = ft + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(fu)
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bE = fv
	e9 = fw & -12
	goto S
bD:
	bg = dD
	goto bE
bF:
	dH = 1
	goto bG
bH:
	bh = dE
	goto bI
bJ:
	dL = 2
	goto bK
bL:
	bi = dI
	goto bM
bN:
	dP = 3
	goto bO
bP:
	bj = dM
	goto bQ
bR:
	dT = 4
	goto bS
bT:
	bk = dQ
	goto bU
bV:
	dX = 5
	goto bW
bX:
	bl = dU
	goto bY
bZ:
	d1 = 6
	goto b0
b1:
	bm = dY
	goto b2
b3:
	d5 = 7
	goto b4
b5:
	bn = d2
	goto b6
b7:
	d9 = 8
	goto b8
b9:
	bo = d6
	goto ca
cb:
	ed = 9
	goto cc
cd:
	bp = ea
	goto ce
cf:
	eh = 10
	goto cg
ch:
	bq = ee
	goto ci
cj:
	el = 11
	goto ck
cl:
	br = ei
	goto cm
cn:
	ep = 12
	goto co
cp:
	bs = em
	goto cq
cr:
	et = 13
	goto cs
ct:
	bt = eq
	goto cu
cv:
	ex = 14
	goto cw
cx:
	bu = eu
	goto cy
cz:
	eB = 15
	goto cA
cB:
	bv = ey
	goto cC
cD:
	eF = 16
	goto cE
cF:
	bw = eC
	goto cG
cH:
	eJ = 17
	goto cI
cJ:
	bx = eG
	goto cK
cL:
	eN = 18
	goto cM
cN:
	by = eK
	goto cO
cP:
	eR = 19
	goto cQ
cR:
	bz = eO
	goto cS
cT:
	eV = 20
	goto cU
cV:
	bA = eS
	goto cW
cX:
	eZ = 21
	goto cY
cZ:
	bB = eW
	goto c0
c1:
	bC = 22
	goto c2
c3:
	e4 = e0
	goto c4
c5:
	e5 = 23
	goto c6
c7:
	bD = e5
	goto c8
c9:
	e6 = 1
	e7 = d + e6
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(e7)
	*(*uint8)(unsafe.Add(a, uint32(bD+(l0+100)))) = uint8(e7)
	e8 = dC - e6
	if e8 != 0 {
		dC = e8
		goto bC
	}
	goto p
	goto p
}
func Fn9106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, bj, q, bk, g, ao, D, ap, z, E, V, bl, aq, F, bm, ar int32
	var as, G, bn, at, bo, r, H, I, au, A, bp, W, e, av, aw, u int32
	var bq, X, br, J, s, c, ax, h, j, v, K, Y, k, ay, Z, L int32
	var az, aA, aB, aC, aD, aa, bs, bt, bu, aE, aF, aG, ab, aH, ac, aI int32
	var bv, B, d, aJ, aK, aL, aM, ad, aN, aO, aP, aQ, ae, aR, aS, aT int32
	var aU, aV, af, w, aW, N, bw, bx, aX, ag, aY, C, l, O, aZ, by int32
	var a0, a1, n, ah, a2, P, a3, a4, t, ai, aj, ak, Q, a5, bz, a6 int32
	var bA, bB, bC, R, a7, a8, a9, ba, bb, o, bD, bE, bc, bF, al, bd int32
	var be, i, am, an, bG, S, bH, bI, bf, T, bJ, bK, bL, f, x, y int32
	var bM, p, bN, bg, bO, bh, bP, bi int32
	_ = bn
	U = 0
	bj = m.G0
	q = bj + -64
	m.G0 = q
	*(*int32)(unsafe.Add(b, uint32(q))) = 25837860
	bk = 2
	*(*uint16)(unsafe.Add(b, uint32(q)+4)) = uint16(bk)
	m.StepsLeft = a - 1
	g = Fn8750(m, q, l1, U)
	b = m.M
	a = m.StepsLeft
	ao = g + 6
	D = *(*int32)(unsafe.Add(b, uint32(g)+8))
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(q)+4)))
	z = base.I32_extend16_s(ap)
	E = z >> 5
	if z < U {
		goto s
	}
	V = E
t:
	if V <= 0 {
		r = z
		H = D
		I = E
		goto h
	}
	bl = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if ap&2 != 0 {
		goto u
	}
	aq = bl
v:
	F = U
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint16)(unsafe.Add(b, uint32(aq+F))))
	if bm != 47 {
		goto x
	}
	as = F >> 1
	if as < 0 {
		r = z
		H = D
		I = E
		goto h
	}
	G = 0
	m.StepsLeft = a - 1
	bn = Fn8759(m, g, G, as+1, G, G, G)
	b = m.M
	a = m.StepsLeft
	at = int32(*(*int16)(unsafe.Add(b, uint32(q)+4)))
	bo = *(*int32)(unsafe.Add(b, uint32(g)+8))
	r = at
	H = bo
	I = at >> 5
h:
	au = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+76)))
	if au&1 != 0 {
		goto y
	}
	A = 0
	bp = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	W = base.I32_extend16_s(au)
	if W < A {
		goto z
	}
	e = W >> 5
A:
	if e < 0 {
		p = A
		goto c
	}
	av = e >> 31 & e
	aw = e - av
	if uint32(e) < uint32(aw) {
		goto B
	}
	u = aw
C:
	if base.B2i32(u == 0)|r&1 != 0 {
		p = A
		goto c
	}
	bq = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if W&2 != 0 {
		goto D
	}
	X = bq
E:
	if X == 0 {
		p = A
		goto c
	}
	br = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if r&2 != 0 {
		goto F
	}
	J = br
G:
	if r < 0 {
		goto H
	}
	s = I
I:
	c = J + s>>31&s<<1
	ax = 0
	if ax < s {
		goto J
	}
	h = ax
K:
	j = X + av<<1
	if base.B2i32(j == 0)|base.B2i32(u < -1) != 0 {
		x = c
		goto e
	}
	if base.B2i32(c == 0)|base.B2i32(h < -1) != 0 {
		goto a
	}
	if h&u < 0 {
		goto L
	}
	if u < 0 {
		goto M
	}
	B = u
N:
	if B == 0 {
		x = c
		goto e
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if base.B2i32(d&-2048 == 55296)|base.B2i32(B != 1) == 0 {
		goto O
	}
	n = B << 1
	if h < 0 {
		goto P
	}
	if h < B {
		goto a
	}
	bd = h << 1
	if bd == n-2 {
		goto a
	}
	be = c + bd
	i = c
	am = c + n
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = i + 2
	bG = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if bG != d {
		goto i
	}
	if n != 2 {
		goto R
	}
	T = an
S:
	if base.B2i32(d&64512 != 56320)|base.B2i32(c == i) == 0 {
		goto T
	}
m:
	if T == be {
		f = i
		goto b
	}
	bK = int32(*(*uint16)(unsafe.Add(b, uint32(T-2))))
	if bK&-1024 != 55296 {
		f = i
		goto b
	}
	bL = int32(*(*uint16)(unsafe.Add(b, uint32(T))))
	if bL&64512 != 56320 {
		f = i
		goto b
	}
i:
	if an != be-n+2 {
		i = an
		am = am + 2
		goto Q
	}
a:
	f = 0
b:
	y = f
g:
	if base.B2i32(y == 0)|base.B2i32(J != y) != 0 {
		p = A
		goto c
	}
	if s == e {
		p = 1
		goto c
	}
	if uint32(s) <= uint32(e) {
		p = 0
		goto c
	}
	bM = int32(*(*uint16)(unsafe.Add(b, uint32(J+e<<1))))
	p = base.B2i32(bM == 95)
c:
	*(*int32)(unsafe.Add(b, uint32(g))) = 25837860
	if r&4 == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(b, uint32(g)+16))
	bg = bN - 4
	bO = *(*int32)(unsafe.Add(b, uint32(bg)))
	bh = bO - 1
	*(*int32)(unsafe.Add(b, uint32(bg))) = bh
	if bh != 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(b, uint32(g)+16))
	bi = bP - 4
	if bi == 25542640 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn1062(m, bi)
	b = m.M
	a = m.StepsLeft
j:
	m.G0 = q - -64
	m.StepsLeft = a
	return p
s:
	V = D
	goto t
u:
	aq = ao
	goto v
x:
	ar = F + 2
	if V<<1 != ar {
		F = ar
		goto w
	}
	r = z
	H = D
	I = E
	goto h
y:
	p = 0
	goto c
z:
	e = bp
	goto A
B:
	u = e
	goto C
D:
	X = l0 + 78
	goto E
F:
	J = ao
	goto G
H:
	s = H
	goto I
J:
	h = s
	goto K
e:
	y = x
	goto g
L:
	v = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if v == 0 {
		x = c
		goto e
	}
	K = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	Y = int32(*(*uint16)(unsafe.Add(b, uint32(j)+2)))
	if Y|base.B2i32(v&63488 == 55296) == 0 {
		goto U
	}
	if K&65535 == 0 {
		goto a
	}
	k = c
	ay = K
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = k + 2
	if ay&65535 != v {
		goto k
	}
	if Y != 0 {
		goto W
	}
	aa = Z
X:
	if base.B2i32(v&64512 != 56320)|base.B2i32(c == k) == 0 {
		goto Y
	}
Z:
	bt = int32(*(*uint16)(unsafe.Add(b, uint32(aa-2))))
	if bt&64512 != 55296 {
		f = k
		goto b
	}
	bu = int32(*(*uint16)(unsafe.Add(b, uint32(aa))))
	if bu&64512 != 56320 {
		f = k
		goto b
	}
k:
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(Z))))
	if aE != 0 {
		k = Z
		ay = aE
		goto V
	}
	goto a
aa:
	aF = c
	aG = K
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aG&65535 == 0 {
		goto a
	}
	ab = aF + 2
	aH = int32(*(*uint16)(unsafe.Add(b, uint32(ab))))
	if aH != v {
		aF = ab
		aG = aH
		goto ab
	}
	f = ab
	goto b
U:
	if K&65535 != v {
		goto aa
	}
	x = c
	goto e
W:
	L = 2
	az = Y
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(k+L))))
	if aA == 0 {
		goto a
	}
	if aA != az&65535 {
		goto k
	}
	aB = 2
	aC = L + aB
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(j+L+aB))))
	if aD != 0 {
		L = aC
		az = aD
		goto ac
	}
	aa = k + aC
	goto X
Y:
	bs = int32(*(*uint16)(unsafe.Add(b, uint32(k-2))))
	if bs&64512 == 55296 {
		goto k
	}
	goto Z
M:
	ac = 0
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = ac + 2
	bv = int32(*(*uint16)(unsafe.Add(b, uint32(j+ac))))
	if bv != 0 {
		ac = aI
		goto ad
	}
	B = (aI - 2) >> 1
	goto N
O:
	if h < 0 {
		goto ae
	}
	if h == 0 {
		goto a
	}
	O = c
	aZ = h << 1
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = int32(*(*uint16)(unsafe.Add(b, uint32(O))))
	if d == by {
		x = O
		goto e
	}
	a0 = 2
	a1 = aZ - a0
	if a1 != 0 {
		O = O + a0
		aZ = a1
		goto af
	}
	goto a
ae:
	if d&63488 != 55296 {
		goto ag
	}
	aO = 0
	if c == aO {
		l = aO
		goto d
	}
	aP = 0
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if aQ == aP {
		l = aP
		goto d
	}
	ae = c + 2
	if aQ == d {
		goto ah
	}
	aT = 0
	aU = int32(*(*uint16)(unsafe.Add(b, uint32(ae))))
	if aU == aT {
		l = aT
		goto d
	}
	aV = aU
	af = d & 56320
ai:
	w = c
	aW = aV
	N = ae
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aW != d {
		goto n
	}
	if af == 55296 {
		goto ak
	}
	if af != 56320 {
		l = N
		goto d
	}
	bw = int32(*(*uint16)(unsafe.Add(b, uint32(w))))
	if bw&64512 == 55296 {
		goto n
	}
	l = N
d:
	y = l
	goto g
f:
	l = C
	goto d
ag:
	aJ = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if aJ == d {
		C = c
		goto f
	}
	aK = c
	aL = aJ
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = 0
	if aL == aM {
		l = aM
		goto d
	}
	ad = aK + 2
	aN = int32(*(*uint16)(unsafe.Add(b, uint32(ad))))
	if aN != d {
		aK = ad
		aL = aN
		goto al
	}
	C = ad
	goto f
ah:
	aR = 55296
	if d&56320 != aR {
		C = c
		goto f
	}
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(ae))))
	if aS&64512 == 56320 {
		aV = aS
		af = aR
		goto ai
	}
	C = c
	goto f
am:
	l = 0
	goto d
o:
	aY = 2
	if ag != 0 {
		w = w + aY
		aW = ag
		N = N + aY
		goto aj
	}
	goto am
ak:
	aX = int32(*(*uint16)(unsafe.Add(b, uint32(w+4))))
	if aX&64512 == 56320 {
		ag = aX
		goto o
	}
	C = w + 2
	goto f
n:
	bx = int32(*(*uint16)(unsafe.Add(b, uint32(w+4))))
	ag = bx
	goto o
P:
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ah == 0 {
		goto a
	}
	a2 = 2
	P = c + a2
	if n != a2 {
		goto an
	}
	if ah == d {
		goto ao
	}
	a8 = int32(*(*uint16)(unsafe.Add(b, uint32(P))))
	if a8 != 0 {
		ba = a8
		goto p
	}
	goto a
an:
	a3 = c + n
	a4 = ah
	t = c
	ai = P
	aj = a3
	ak = a3 - 2
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a4&65535 != d {
		goto l
	}
	Q = 2
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint16)(unsafe.Add(b, uint32(t+Q))))
	if a5 == 0 {
		goto a
	}
	bz = int32(*(*uint16)(unsafe.Add(b, uint32(j+Q))))
	if a5 != bz {
		goto l
	}
	a6 = Q + 2
	if n != a6 {
		Q = a6
		goto aq
	}
	if base.B2i32(c == t)|base.B2i32(d&64512 != 56320) == 0 {
		goto ar
	}
as:
	bB = int32(*(*uint16)(unsafe.Add(b, uint32(ak))))
	if bB&64512 != 55296 {
		f = t
		goto b
	}
	bC = int32(*(*uint16)(unsafe.Add(b, uint32(aj))))
	if bC&64512 != 56320 {
		f = t
		goto b
	}
l:
	R = 2
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(ai))))
	if a7 != 0 {
		a4 = a7
		t = t + R
		ai = ai + R
		aj = aj + R
		ak = ak + R
		goto ap
	}
	goto a
ar:
	bA = int32(*(*uint16)(unsafe.Add(b, uint32(t-2))))
	if bA&64512 == 55296 {
		goto l
	}
	goto as
p:
	bb = ba
	o = P
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bb&65535 != d {
		goto q
	}
	if base.B2i32(d&64512 != 56320) == 0 {
		goto au
	}
av:
	bE = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	if bE&64512 != 55296 {
		goto aw
	}
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(o+2))))
	if bc&64512 == 56320 {
		al = bc
		goto r
	}
	y = o
	goto g
ax:
	a9 = int32(*(*uint16)(unsafe.Add(b, uint32(P))))
	if a9&64512 != 56320 {
		f = c
		goto b
	}
	ba = a9
	goto p
ao:
	if d&64512 == 55296 {
		goto ax
	}
	x = c
	goto e
r:
	if al&65535 != 0 {
		bb = al
		o = o + 2
		goto at
	}
	goto a
q:
	bF = int32(*(*uint16)(unsafe.Add(b, uint32(o+2))))
	al = bF
	goto r
au:
	bD = int32(*(*uint16)(unsafe.Add(b, uint32(o-2))))
	if bD&64512 == 55296 {
		goto q
	}
	goto av
aw:
	y = o
	goto g
R:
	S = 2
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = int32(*(*uint16)(unsafe.Add(b, uint32(i+S))))
	bI = int32(*(*uint16)(unsafe.Add(b, uint32(j+S))))
	if bH != bI {
		goto i
	}
	bf = S + 2
	if n != bf {
		S = bf
		goto ay
	}
	T = am
	goto S
T:
	bJ = int32(*(*uint16)(unsafe.Add(b, uint32(i-2))))
	if bJ&64512 == 55296 {
		goto i
	}
	goto m
	goto m
}
func Fn9129(m *base.Module, l0 float64) float64 {
	o := m.M
	var h int64
	var d, e, i int32
	var c, a, f, b, j, k, p, q, l, n, g float64
	h = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1141899264 <= uint32(d) {
		goto c
	}
	if uint32(d) <= 1071382527 {
		goto d
	}
	c = base.F64_abs(l0)
	if uint32(d) <= 1072889855 {
		goto e
	}
	if uint32(d) <= 1073971199 {
		goto f
	}
	a = base.F64_div(float64(-1), c)
	e = 3
a:
	f = base.F64_mul(a, a)
	b = base.F64_mul(f, f)
	j = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	k = base.F64_mul(f, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(d) <= 1071382527 {
		goto g
	}
	i = e << 3
	p = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[119])))
	q = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[120])))
	l = base.F64_sub(p, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(j, k)), q), a))
	if h < 0 {
		goto h
	}
	n = l
i:
	g = n
b:
	return g
c:
	if base.F64_ne(l0, l0) != 0 {
		g = l0
		goto b
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
d:
	if 1044381696 <= uint32(d) {
		a = l0
		e = -1
		goto a
	}
	g = l0
	goto b
e:
	if !(uint32(d) <= 1072037887) {
		a = base.F64_div(base.F64_add(c, float64(-1)), base.F64_add(c, float64(1)))
		e = 1
		goto a
	}
	a = base.F64_div(base.F64_add(base.F64_add(c, c), float64(-1)), base.F64_add(c, float64(2)))
	e = 0
	goto a
f:
	a = base.F64_div(base.F64_add(c, float64(-1.5)), base.F64_add(base.F64_mul(c, float64(1.5)), float64(1)))
	e = 2
	goto a
g:
	return base.F64_sub(a, base.F64_mul(a, base.F64_add(j, k)))
h:
	n = base.F64_neg(l)
	goto i
}
func Fn9152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, x, h, y, z, A, i, j, k, B, g, C, D, E, F, l int32
	var G, e, H, I, J, K, n, o, p, L, q, r, N, O, P, Q int32
	var R, S, T, U, V, s, t, u, W, v, w, X, Y, Z, aa, ab int32
	var ac, f, ad, ae, d int32
	c = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < x {
		d = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if h&1 == 0 {
		goto c
	}
	g = h
d:
	if g&2 == 0 {
		goto e
	}
	e = g
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if H != 0 {
		goto g
	}
	if e&1 == 0 {
		goto h
	}
	v = e
i:
	w = 25858208
	if v&2 != 0 {
		f = w
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+128))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Z {
		d = c
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ab = aa | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ac {
		d = c
		goto a
	}
	f = w
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f+ad<<2)))
	d = ae
a:
	m.StepsLeft = b
	return d
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+124))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < A {
		d = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if i&20 == 4 {
		goto j
	}
	j = -12
k:
	k = j&i | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(k)
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < B {
		d = c
		goto a
	}
	g = k
	goto d
j:
	j = -10
	goto k
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+128))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < E {
		d = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	l = F | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(l)
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < G {
		d = c
		goto a
	}
	e = l
	goto f
g:
	if e&1 == 0 {
		goto l
	}
	q = e
m:
	r = 25865888
	if q&2 != 0 {
		f = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+128))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < P {
		d = c
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	R = Q | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S <= 0 {
		f = r
		goto b
	}
	d = c
	goto a
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+124))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < K {
		d = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if n&20 == 4 {
		goto n
	}
	o = -12
o:
	p = o&n | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(p)
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < L {
		d = c
		goto a
	}
	q = p
	goto m
n:
	o = -10
	goto o
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+124))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < V {
		d = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if s&20 == 4 {
		goto p
	}
	t = -12
q:
	u = t&s | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(u)
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < W {
		d = c
		goto a
	}
	v = u
	goto i
p:
	t = -10
	goto q
}
func Fn9384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, J, b, t, K, u, L, i, c, N, v, O, d, e, P, w int32
	var Q, j, f, R, x, S, g, y, z, A, k, T, l, B, C, U int32
	var n, D, V, E, h, W, F, G, o, p, q, r, H, I, X, Y int32
	var Z int32
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(l6)))
	if s < J {
		k = s
		goto a
	}
	b = l0 + 719162
	if b < l0 {
		goto c
	}
	t = 146097
	K = base.I32_div_u_s(b, t)
	u = -1
	L = base.I32_div_u_s(b^u, t)
	if 0 <= b {
		goto d
	}
	i = L ^ u
e:
	c = i*-146097 + b
	if 0 <= c {
		goto f
	}
	v = -1
	O = base.I32_div_u_s(c^v, int32(36524))
	d = O ^ v
g:
	e = d*-36524 + c
	if 0 <= e {
		goto h
	}
	w = -1
	Q = base.I32_div_u_s(e^w, int32(1461))
	j = Q ^ w
i:
	f = j*-1461 + e
	if 0 <= f {
		goto j
	}
	x = -1
	S = base.I32_div_u_s(f^x, int32(365))
	g = S ^ x
k:
	y = 4
	z = base.B2i32(d != y) & base.B2i32(g != y)
	if z != 0 {
		goto l
	}
	A = 366
m:
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(A)
	k = d*100 + i*400 + j<<2 + g + z
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	if T <= 0 {
		goto n
	}
o:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	k = 0
	goto a
d:
	i = K
	goto e
f:
	N = base.I32_div_u_s(c, int32(36524))
	d = N
	goto g
h:
	P = base.I32_div_u_s(e, int32(1461))
	j = P
	goto i
j:
	R = base.I32_div_u_s(f, int32(365))
	g = R
	goto k
l:
	A = g*65171 + f + 1
	goto m
n:
	if l0+719162 < l0 {
		goto p
	}
	l = 0
	B = base.I32_rem_s(l0+719163, int32(7))
	if B < l {
		goto q
	}
	C = 1
r:
	U = C + B
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(U)
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n&3 != 0 {
		goto s
	}
	V = base.I32_rem_s(n, int32(100))
	if V != 0 {
		goto t
	}
	h = int32(*(*int16)(unsafe.Add(a, uint32(l5))))
	W = base.I32_rem_s(n, int32(400))
	if W != 0 {
		goto u
	}
	F = h
	G = base.B2i32(60 < h)
v:
	o = F
	p = G
	q = 12
	r = 1
b:
	if p != 0 {
		goto w
	}
	H = 0
x:
	I = base.I32_div_s((H+o)*12-6, int32(367))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(I)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q<<1+I<<24>>23)+uint32(_consts[121]))))
	Z = X - Y
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(Z)
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	return
q:
	C = 8
	goto r
s:
	D = int32(*(*int16)(unsafe.Add(a, uint32(l5))))
	o = D
	p = base.B2i32(59 < D)
	q = l
	r = 2
	goto b
t:
	E = int32(*(*int16)(unsafe.Add(a, uint32(l5))))
	F = E
	G = base.B2i32(60 < E)
	goto v
u:
	o = h
	p = base.B2i32(59 < h)
	q = l
	r = 2
	goto b
w:
	H = r
	goto x
}
func Fn9501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, p, b, K, L, f, N, O, P, Q, q, R, r, S, s, T int32
	var g, t, e, h, U, V, u, v, W, i, w, X, Y, x, y, Z int32
	var z, d, aa, A, j, k, l, n, ab, ac, B, ad, o, C, ae, D int32
	var af, E, ag, ah, F, G, H, I int32
	J = l6
	p = l5 - l4
	b = p + (l1 - l2)
	K = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < K {
		goto a
	}
	if 0 < b {
		goto c
	}
	s = 0 - b
	T = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	g = T + l1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	e = l1 - b
	h = (t - e) << 1
	if h != 0 {
		goto d
	}
	i = t
e:
	if e != i {
		goto f
	}
	z = e
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = z + b
	d = g
b:
	if p <= 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < aa {
		goto a
	}
	A = 1
	j = d << (uint(A) % 32)
	k = d
	l = l4
	n = l4 << (uint(A) % 32)
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ac != 0 {
		goto i
	}
	B = l0 + 4
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if o < 0 {
		goto k
	}
	C = o >> 5
l:
	if uint32(l) < uint32(C) {
		goto m
	}
	E = 65535
n:
	*(*uint16)(unsafe.Add(a, uint32(B+j))) = uint16(E)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ah != 0 {
		goto o
	}
	F = l0 + 84
p:
	*(*uint8)(unsafe.Add(a, uint32(F+k))) = uint8(J)
	G = 2
	H = 1
	I = l + H
	if l5 != I {
		j = j + G
		k = k + H
		l = I
		n = n + G
		goto h
	}
a:
	m.StepsLeft = c
	return b
c:
	if l1 != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	f = L - b
	if !(f < 0) {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = f
		N = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = N + b
		d = f
		goto b
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != O {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q != 0 {
		goto s
	}
	q = 40
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	r = R + l1
	if !(q-r < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + b
		d = r
		goto b
	}
r:
	m.StepsLeft = c - 1
	S = Fn9499(m, l0, l1, b, l7)
	a = m.M
	c = m.StepsLeft
	d = S
	goto b
s:
	q = P
	goto t
d:
	if h != 0 {
		goto u
	}
v:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	i = W
	goto e
u:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V != 0 {
		goto w
	}
	u = l0 + 4
x:
	v = g<<1 + u
	base.MemoryCopy(m, v, v+s<<1, h)
	goto v
w:
	u = U
	goto x
f:
	w = i - e
	if w != 0 {
		goto y
	}
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	z = Z
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 0 {
		goto A
	}
	x = l0 + 84
B:
	y = x + g
	base.MemoryCopy(m, y, y+s, w)
	goto z
A:
	x = X
	goto B
i:
	B = ab
	goto j
k:
	C = ad
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if o&2 != 0 {
		goto C
	}
	D = ae
D:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(D+n))))
	E = af
	goto n
C:
	D = l3 + 6
	goto D
o:
	F = ag
	goto p
}
func Fn9505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, g, i, e, o, p, j, k, q, D, l, r, E, s, c int32
	var F, d, t, u, n, v, w, G, H, x, I, h, J, y, z, K int32
	var A, L, B, N int32
	var O, P int64
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	g = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if g != 0 {
		goto f
	}
	i = 8637602
g:
	m.StepsLeft = b - 1
	e = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto h
	}
i:
	if g != 0 {
		goto a
	}
j:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = O
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D <= 0 {
		goto b
	}
	l = 0
	r = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(E+l)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == F {
		goto l
	}
m:
	m.StepsLeft = b - 1
	h = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(N+B<<2))) = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
b:
	m.StepsLeft = b
	return
c:
	if e != 0 {
		goto o
	}
p:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(q)
	if g == q {
		goto a
	}
	goto j
f:
	i = g
	goto g
h:
	o = e + 1
	if o == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	j = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	if j != 0 {
		k = j
		goto c
	}
	goto i
q:
	p = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p
	k = p
	goto c
o:
	base.MemoryCopy(m, k, i, e)
	goto p
l:
	if c == 8 {
		goto r
	}
	d = c << 1
s:
	if d <= 0 {
		goto a
	}
	t = d << 2
	if t == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	u = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto a
	}
	n = u
u:
	if c <= 0 {
		goto d
	}
	if uint32(c) < uint32(d) {
		goto v
	}
	v = d
w:
	w = v << 2
	if w == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, n, G, w)
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if H == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
e:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	goto m
r:
	d = 32
	goto s
t:
	n = 25542640
	goto u
v:
	v = c
	goto w
n:
	J = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	P = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(h))) = P
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y + z
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(K+y<<2))) = h
	A = r + z
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L <= A {
		goto b
	}
	l = l + 4
	r = A
	goto k
}
func Fn9571(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ar, c, D, j, E, as, at, au, F, o, av, G, aw, g, H int32
	var p, h, I, q, J, k, K, L, i, N, r, s, t, O, u, P int32
	var Q, l, R, S, T, ax, e, v, U, V, W, w, X, Y, ay, x int32
	var Z, az, y, aa, aA, ab, f, ac, d, ad, ae, aB, af, ag, aC, aD int32
	var ah, z, ai, aj, ak, A, al, am, aE, B, an, aF, C, ao, aG, ap int32
	var aq, aH, aI, aJ int64
	_ = as
	n = 0
	ar = m.G0
	c = ar - 80
	m.G0 = c
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(n)
	D = 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	j = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	E = c + D
	m.StepsLeft = b - 1
	as = Fn9564(m, E, l1, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9563(m, E, l2)
	a = m.M
	b = m.StepsLeft
	at = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(at)
	au = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879776
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if F != 0 {
		goto f
	}
	o = 8637602
g:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o
	m.StepsLeft = b - 1
	av = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = av
	aH = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c))) = aH
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	g = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 5 {
		f = 6
		goto a
	}
	H = 2
	p = *(*int32)(unsafe.Add(a, uint32(g<<(uint(H)%32))+uint32(_consts[122])))
	h = g + 1
	I = *(*int32)(unsafe.Add(a, uint32(h<<(uint(H)%32))+uint32(_consts[122])))
	if I <= p {
		f = h
		goto a
	}
	q = I
	J = p
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = J
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = k + q
	L = 2
	i = base.I32_div_s(K, L)
	N = *(*int32)(unsafe.Add(a, uint32(i<<(uint(L)%32))+uint32(_consts[123])))
	m.StepsLeft = b - 1
	r = Fn1018(m, N)
	a = m.M
	b = m.StepsLeft
	if r <= 0 {
		goto k
	}
	s = N
	t = G
	O = r
	u = aw
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto b
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if P < Q {
		goto m
	}
	if Q < P {
		goto b
	}
	l = 1
	R = O - l
	if R != 0 {
		s = s + l
		t = t - l
		O = R
		u = u + l
		goto l
	}
	S = r
n:
	if G <= S {
		goto o
	}
m:
	T = i + 1
	if T < q {
		k = T
		goto j
	}
	f = h
a:
	if f != 24 {
		g = f
		goto h
	}
	ac = 0
p:
	if ac == 0 {
		goto q
	}
r:
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ai = 0
	if base.B2i32(z == ai)|base.B2i32(z == 25542640) == ai {
		goto s
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < aj {
		goto u
	}
v:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aG == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ap == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
f:
	o = F
	goto g
o:
	if K < -1 {
		f = h
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(g)
	ax = i - p
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ax)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto w
	}
x:
	ac = 1
	goto p
y:
	if k < i {
		q = i
		J = k
		goto i
	}
	f = h
	goto a
b:
	goto y
k:
	S = 0
	goto n
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)+52))
	U = 0
	if base.B2i32(v == U)|base.B2i32(v == 25542640) == U {
		goto z
	}
A:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < V {
		goto B
	}
C:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aA == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
d:
	if e != 25542640 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	W = 0
	w = W
	X = W
	Y = V
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(ay+w)))
	Z = 0
	if base.B2i32(x == Z)|base.B2i32(x == 25542640) == Z {
		goto G
	}
	y = Y
H:
	aa = X + 1
	if aa < y {
		w = w + 4
		X = aa
		Y = y
		goto F
	}
	goto C
G:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = az
	goto H
D:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto E
q:
	m.StepsLeft = b - 1
	d = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto r
I:
	aI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = aI
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aB)
	if ad == j {
		goto K
	}
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
e:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aD
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aJ
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ah
	goto J
K:
	af = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	ag = ae << 2
	if ag == 0 {
		goto e
	}
	base.MemoryCopy(m, af, j, ag)
	goto e
s:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	ak = 0
	A = ak
	al = aj
	am = ak
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(aE+A)))
	an = 0
	if base.B2i32(B == an)|base.B2i32(B == 25542640) == an {
		goto M
	}
	C = al
N:
	ao = am + 1
	if ao < C {
		A = A + 4
		al = C
		am = ao
		goto L
	}
	goto v
M:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = aF
	goto N
}
func Fn9589(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, u, v, w, S, x, T, U, y, V, i, c, z, d, W int32
	var X, Y, A, B, C, j, f, k, D, e, Z, aa, ab, E, l, n int32
	var g, ac, ad, o, p, q, F, G, H, r, I, s, J, t, K, L int32
	var h, ae, N, O, af, P, ag, ah int32
	_ = ag
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Q {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u < v {
		goto f
	}
	w = u
g:
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = 0
	m.StepsLeft = b - 1
	Fn8607(m, T, x, 8, 5502, U, y, l1)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y < V {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 <= d {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c-d))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+(d^-1)))))
	A = 1 - d
	B = X | Y<<8
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C < 2 {
		t = i
		goto b
	}
	j = A + c
	f = B
	k = z + 8
	D = C - 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 <= e {
		goto m
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c-e))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+(e^-1)))))
	E = 1 - e
	l = aa | ab<<8
n:
	n = c + E
	if f != l {
		goto c
	}
	if f == 0 {
		goto d
	}
	g = f - 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+g))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n+g))))
	if ac != ad {
		goto c
	}
	o = 0
	if g == o {
		s = o
		goto e
	}
	p = j
	q = n
	F = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G == H {
		goto p
	}
	s = G - H
e:
	if s == 0 {
		goto d
	}
c:
	J = D - 1
	if J != 0 {
		j = n
		f = l
		k = k + 8
		D = J
		goto l
	}
	t = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	K = 1024
	L = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if L <= K {
		goto q
	}
	h = L
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae < h {
		goto s
	}
t:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = 0
	m.StepsLeft = b - 1
	ag = Fn9610(m, l0, P, af, P)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b
	return
f:
	w = R
	goto g
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = S
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8
	m.StepsLeft = b
	return
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d+c))))
	A = d + 1
	B = W
	goto k
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	E = e + 1
	l = Z
	goto n
p:
	r = 1
	I = F - r
	if I != 0 {
		p = p + r
		q = q + r
		F = I
		goto o
	}
	s = o
	goto e
q:
	h = K
	goto r
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N != 25542640 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	O = Fn1061(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	if O == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	m.StepsLeft = b
	return
}
func Fn9826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var V, h, i, W, n, j, X, o, D, c, E, F, G, e, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, f, b, ai, p, k, H, l, aj int32
	var I, J, ak, q, al, r, s, g, K, t, L, am, N, O, an, ao int32
	var u, P, v, Q, ap, R, w, x, aq, y, z, ar, A, S, B, T int32
	var as, U, C, at int32
	V = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if n < 0 {
		goto j
	}
	j = n >> 5
k:
	if h == j {
		goto f
	}
	if uint32(j) <= uint32(h) {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if n&2 != 0 {
		goto l
	}
	o = X
m:
	D = o + h<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if c&63488 != 55296 {
		e = c
		goto b
	}
	if c&1024 == 0 {
		goto n
	}
	if h <= 0 {
		e = c
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(D-2))))
	if G&64512 != 55296 {
		e = c
		goto b
	}
	e = c + G<<10 - 56613888
b:
	switch e - 35 {
	case 0, 7, 9, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 29:
		goto f
	case 1, 3, 4, 5, 6, 12, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128:
		goto a
	case 2:
		goto o
	case 8:
		goto p
	case 10:
		goto q
	case 129:
		goto r
	default:
	}
	if e != 8240 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+129)) = uint8(ab)
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if p < 0 {
		goto s
	}
	k = p >> 5
t:
	if f == k {
		goto u
	}
	if uint32(k) <= uint32(f) {
		goto c
	}
	H = f << 1
	l = b + 6
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = p & 2
	if I != 0 {
		goto v
	}
	J = aj
w:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(H+J))))
	if ak == 39 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if I != 0 {
		goto y
	}
	A = ar
z:
	S = A + H
	B = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if B&63488 != 55296 {
		goto c
	}
	if B&1024 == 0 {
		goto A
	}
	if f <= 0 {
		goto c
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(S-2))))
	if base.B2i32(U&64512 != 55296)|base.B2i32(uint32(B+U<<10-56613888) <= 65535) != 0 {
		goto c
	}
	C = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = C + f
e:
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at <= 0 {
		goto i
	}
B:
	m.StepsLeft = d
	return
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	goto B
f:
	goto C
j:
	j = W
	goto k
l:
	o = i + 6
	goto m
n:
	E = h + 1
	if j == E {
		e = c
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(o+E<<1))))
	if F&64512 != 56320 {
		e = c
		goto b
	}
	e = c<<10 + F - 56613888
	goto b
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+133)) = uint8(ah)
	goto a
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+132)) = uint8(af)
	goto a
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+130)) = uint8(ad)
	goto a
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+128)) = uint8(Z)
	goto a
s:
	k = ai
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65799
	goto e
c:
	C = 1
	goto g
v:
	J = l
	goto w
x:
	q = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = q
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if r < 0 {
		goto D
	}
	s = r >> 5
E:
	if s != q {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65799
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = g + 1
	goto e
D:
	s = al
	goto E
F:
	g = q
	K = r
	t = s
I:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(t) <= uint32(g) {
		goto d
	}
	L = g << 1
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = K & 2
	if N != 0 {
		goto J
	}
	O = am
K:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(L+O))))
	if an == 39 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if N != 0 {
		goto L
	}
	u = ao
M:
	P = L + u
	v = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if v&63488 != 55296 {
		goto d
	}
	if v&1024 == 0 {
		goto N
	}
	if g <= 0 {
		goto d
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P-2))))
	if base.B2i32(R&64512 != 55296)|base.B2i32(uint32(v+R<<10-56613888) <= 65535) != 0 {
		goto d
	}
	w = 2
h:
	x = w + g
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = x
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if y < 0 {
		goto O
	}
	z = y >> 5
P:
	if x != z {
		g = x
		K = y
		t = z
		goto I
	}
	goto G
d:
	w = 1
	goto h
J:
	O = l
	goto K
L:
	u = l
	goto M
N:
	Q = g + 1
	if Q == t {
		goto d
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(u+Q<<1))))
	if ap&64512 != 56320 {
		goto d
	}
	w = 2
	goto h
O:
	z = aq
	goto P
y:
	A = l
	goto z
A:
	T = f + 1
	if T == k {
		goto c
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(A+T<<1))))
	if as&64512 != 56320 {
		goto c
	}
	C = 2
	goto g
}
func Fn9880(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, o, p, q, z, r, A, h, B, s, t, u, i, e, j int32
	var C, k, D, E, v, F, f, w, l, G, H, I, x, J int32
	var n, d float64
	var g, K int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2)+396)) = c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+356))
	if c <= y {
		goto d
	}
	if c <= 0 {
		goto a
	}
	o = c << 3
	if o == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	p = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto a
	}
	q = p
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+360)))
	if z == 0 {
		h = c
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	if r == 25542640 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	h = A
c:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+360)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l2)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+352)) = q
	s = h
g:
	if s <= 0 {
		goto a
	}
	t = l1 + 8
	u = 0
	i = u
	e = u
	j = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(C+j)))
	D = *(*int32)(unsafe.Add(a, uint32(k)+32))
	switch D - 1 {
	case 0:
		goto i
	default:
	case 4:
		goto j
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
	return
d:
	s = c
	goto g
e:
	q = 25542640
	goto f
b:
	x = e + 1
	J = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	if x < J {
		i = i + 8
		e = x
		j = j + 4
		goto h
	}
	goto a
j:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	K = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(I+i))) = K
	goto b
i:
	n = *(*float64)(unsafe.Add(a, uint32(k)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if E == 1 {
		goto k
	}
l:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(t))) = g
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(f)
	if base.I64_reinterpret_f64(n) < g {
		goto m
	}
	l = f
	d = n
n:
	if base.F64_ne(d, d) != 0 {
		goto o
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto p
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = e
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if v != 25542640 {
		goto s
	}
t:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(F)
	goto l
s:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto t
m:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(w)
	l = w
	d = base.F64_neg(n)
	goto n
o:
	G = l | 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = e
	goto b
p:
	H = l | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = e
	goto b
q:
	m.StepsLeft = b - 1
	Fn9530(m, l1, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, l1)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn10012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, S, x, T, U, V, W, X, y, z, Y, k, l, Z, n, A int32
	var aa, B, ab, C, D, o, p, q, E, F, G, r, H, s, ac, I int32
	var ad, ae, af, ag, d, e, J, t, ah, K, f, u, ai, L, aj, ak int32
	var al, am, N, g, h, O, v, an, P, w, i, ao, Q, ap, aq, ar int32
	var as, R, c int32
	j = 0
	if l0 == l1 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 4
	T = *(*int32)(unsafe.Add(a, uint32(S-x)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(V-x)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if U != X {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if y&1 == 0 {
		goto g
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ac&1 == 0 {
		goto a
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, I, ad)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if d|e == 0 {
		goto c
	}
	J = 0
	if base.B2i32(d == J)|base.B2i32(e == J) != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t != ah {
		goto a
	}
	if t <= 0 {
		goto c
	}
	K = 0
	f = K
	u = K
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(ai+f)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+f)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+20))
	m.StepsLeft = b - 1
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, ak)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto j
	}
k:
	if N != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if g|h == 0 {
		goto l
	}
	O = 0
	if base.B2i32(g == O)|base.B2i32(h == O) != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v != an {
		goto a
	}
	if v <= 0 {
		c = 1
		goto b
	}
	P = 0
	w = P
	i = P
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(ao+i)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+i)))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	R = m.T0[as].(func(*base.Module, int32, int32) int32)(m, Q, aq)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto n
	}
d:
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return c
a:
	c = 0
	goto b
g:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if z&1 != 0 {
		c = j
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = base.I32_extend16_s(y)
	if k < 0 {
		goto o
	}
	l = k >> 5
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = base.I32_extend16_s(z)
	if n < 0 {
		goto q
	}
	A = n >> 5
r:
	if l != A {
		c = j
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k&2 != 0 {
		goto s
	}
	B = aa
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if n&2 != 0 {
		goto u
	}
	C = ab
v:
	D = l << 1
	o = 0
	if D == o {
		s = o
		goto e
	}
	p = B
	q = C
	E = D
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F == G {
		goto x
	}
	s = F - G
e:
	if s == 0 {
		goto h
	}
	c = j
	goto b
o:
	l = Y
	goto p
q:
	A = Z
	goto r
s:
	B = l0 + 10
	goto t
u:
	C = l1 + 10
	goto v
x:
	r = 1
	H = E - r
	if H != 0 {
		p = p + r
		q = q + r
		E = H
		goto w
	}
	s = o
	goto e
j:
	if u != t-1 {
		f = f + 4
		u = u + 1
		goto i
	}
	goto k
l:
	m.StepsLeft = b
	return 1
n:
	if w != v-1 {
		w = w + 1
		i = i + 4
		goto m
	}
	goto d
	goto d
}
func Fn10062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var k, K, d, L, g, N, O, P, h, l, Q, e, f, i, n, o int32
	var j, R, p, q, r, S, T, U, V, W, X, Y, Z, aa, s, t int32
	var u, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj int64
	var ak float64
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return -1
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto d
	}
	switch l1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4, 5:
		goto i
	case 6:
		goto j
	case 7, 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12, 20:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 21:
		goto w
	case 22:
		goto x
	case 23:
		goto y
	default:
	}
	switch l1 - 4096 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return -1
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	m.StepsLeft = b
	return ai
D:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+740)))
	m.StepsLeft = b
	return ah
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	m.StepsLeft = b
	return ag
x:
	af = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b
	return af
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if ad != 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b
	return ae
B:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	m.StepsLeft = b
	return ac
A:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+456)))
	m.StepsLeft = b
	return ab
r:
	s = *(*int32)(unsafe.Add(a, uint32(c)+736))
	t = 0
	if t < s {
		goto F
	}
	u = t
G:
	m.StepsLeft = b
	return u
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+224))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aa
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+208))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return X
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+136))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return U
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	q = 0
	if q < p {
		goto H
	}
	r = q
I:
	m.StepsLeft = b
	return r
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b
	return R
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k == 0 {
		goto J
	}
	i = k + 8
K:
	n = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if n != 1 {
		j = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if o == 0 {
		j = 1
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn1579(m, float64(10), base.F64_convert_i32_s(o))
	a = m.M
	b = m.StepsLeft
	j = base.I32_trunc_sat_f64_s(ak)
a:
	m.StepsLeft = b
	return j
t:
	J = *(*int32)(unsafe.Add(a, uint32(c)+3488))
	m.StepsLeft = b
	return J
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)+3468))
	m.StepsLeft = b
	return I
s:
	G = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if G != -1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b
	return base.B2i32(H != -1)
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b
	return F
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b
	return E
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b
	return D
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b
	return C
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	m.StepsLeft = b
	return B
f:
	A = int32(*(*int8)(unsafe.Add(a, uint32(l0)+76)))
	m.StepsLeft = b
	return A
e:
	z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+96)))
	m.StepsLeft = b
	return z
v:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+100))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return y
L:
	m.StepsLeft = b
	return 1
J:
	K = m.G0
	d = K - 32
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[124]))
	if L == 0 {
		goto M
	}
N:
	m.G0 = d + 32
	i = 25956896
	goto K
M:
	g = 1
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(g)
	N = 25956896
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(g)
	*(*int32)(unsafe.Add(a, _consts[124])) = g
	O = 17
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(O)
	*(*int64)(unsafe.Add(a, _consts[128])) = 377962889304
	P = 25956908
	*(*int32)(unsafe.Add(a, _consts[129])) = 25882852
	h = 0
	*(*uint16)(unsafe.Add(a, _consts[130])) = uint16(h)
	*(*int32)(unsafe.Add(a, _consts[131])) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 5789784
	l = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	m.StepsLeft = b - 1
	Q = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	aj = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	m.StepsLeft = b - 1
	Fn9512(m, P, d+8)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(g)
	e = 2
	*(*uint16)(unsafe.Add(a, _consts[133])) = uint16(e)
	f = 25837860
	*(*int32)(unsafe.Add(a, _consts[134])) = f
	*(*uint16)(unsafe.Add(a, _consts[135])) = uint16(e)
	*(*int32)(unsafe.Add(a, _consts[136])) = f
	*(*uint16)(unsafe.Add(a, _consts[137])) = uint16(e)
	*(*int32)(unsafe.Add(a, _consts[138])) = f
	*(*uint16)(unsafe.Add(a, _consts[139])) = uint16(e)
	*(*int32)(unsafe.Add(a, _consts[140])) = f
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(g)
	*(*uint16)(unsafe.Add(a, _consts[142])) = uint16(e)
	*(*int32)(unsafe.Add(a, _consts[143])) = f
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(g)
	*(*uint16)(unsafe.Add(a, _consts[145])) = uint16(e)
	*(*int32)(unsafe.Add(a, _consts[146])) = f
	*(*uint16)(unsafe.Add(a, _consts[147])) = uint16(e)
	*(*int32)(unsafe.Add(a, _consts[148])) = f
	*(*uint16)(unsafe.Add(a, _consts[149])) = uint16(e)
	*(*int32)(unsafe.Add(a, _consts[150])) = f
	*(*uint16)(unsafe.Add(a, _consts[151])) = uint16(e)
	*(*int32)(unsafe.Add(a, _consts[152])) = f
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(g)
	*(*int32)(unsafe.Add(a, _consts[154])) = h
	m.StepsLeft = b - 1
	Fn9834(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[155])) = h
	goto N
H:
	r = p
	goto I
F:
	u = s
	goto G
E:
	m.StepsLeft = b
	return 0
}
func Fn10237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, n, z, A, B, o, C, p, d, D, q, E, F int32
	var e, G, r, h, i, H, s, I, J, K, L, N, O, j, P, Q int32
	var R, f, t, k, S, T, U, u, v int32
	var V, l, W, g, X float64
	var Y int64
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	m.StepsLeft = b - 1
	V = m.T0[y].(func(*base.Module, int32, float64) float64)(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+80))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32))(m, j, l1, l8, l2)
	a = m.M
	b = m.StepsLeft
a:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if R != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9332(m, l8)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l8)+24)) = 2
	v = 0
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return v
c:
	m.StepsLeft = b - 1
	Fn10214(m, n, l1, l2, V, l6, l7, l8)
	a = m.M
	b = m.StepsLeft
	if l5 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+120)))
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = *(*int32)(unsafe.Add(a, _consts[106]))
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	C = Fn8475(m, c+12)
	a = m.M
	b = m.StepsLeft
	p = C
g:
	m.StepsLeft = b - 1
	d = Fn11024(m, p, c+8, 25895896)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < D {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.StepsLeft = b - 1
	e = m.T0[F].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = G - 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	if r == 0 {
		goto h
	}
i:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J <= 0 {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	p = o
	goto g
h:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto l
	}
	i = d
m:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if h != 0 {
		goto n
	}
	s = 4
o:
	I = *(*int32)(unsafe.Add(a, uint32(H+s)))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
l:
	i = h
	goto m
n:
	s = 12
	goto o
j:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+80))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32, int32, int32))(m, e, l1, l8, l2)
	a = m.M
	b = m.StepsLeft
	goto k
d:
	f = l8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = float64(0)
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t != 6 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k == 0 {
		g = l
		goto b
	}
	m.StepsLeft = b - 1
	S = Fn899(m, k, 25838104, 25879644, 0)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		f = k + 8
		goto p
	}
	g = l
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+44))
	m.StepsLeft = b - 1
	X = m.T0[U].(func(*base.Module, int32, float64, float64) float64)(m, l0, g, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9332(m, l8)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l8)+8)) = X
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l8)+24)) = u
	v = u
	goto e
r:
	W = *(*float64)(unsafe.Add(a, uint32(f)+8))
	g = W
	goto b
s:
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	g = base.F64_convert_i64_s(Y)
	goto b
q:
	switch t - 1 {
	case 0:
		goto r
	case 1, 4:
		goto s
	default:
		g = l
		goto b
	}
}
func Fn10397(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, f, l, g, n, z, d, h, o, i, p, A, B, q, C int32
	var r, D, s, E, e, j, t, k, u, F, G, v, H, w, I, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25901268
	m.StepsLeft = b - 1
	Fn10398(m, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = 25543456
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+548)))
	if y != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+572))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = 25543456
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+512)))
	if z != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+536))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 25837860
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+372)))
	if A&4 == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+384))
		q = B - 4
		C = *(*int32)(unsafe.Add(a, uint32(q)))
		r = C - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		if r != 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)+384))
			s = D - 4
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 25543456
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if E != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+360))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 25837860
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if F&4 == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+196))
		v = G - 4
		H = *(*int32)(unsafe.Add(a, uint32(v)))
		w = H - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(l0)+196))
			x = I - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10399(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, f, l, g, n, z, d, h, o, i, p, A, B, q, C int32
	var r, D, s, E, e, j, t, k, u, F, G, v, H, w, I, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25901268
	m.StepsLeft = b - 1
	Fn10398(m, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = 25543456
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+548)))
	if y != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+572))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = 25543456
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+512)))
	if z != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+536))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 25837860
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+372)))
	if A&4 == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+384))
		q = B - 4
		C = *(*int32)(unsafe.Add(a, uint32(q)))
		r = C - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		if r != 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)+384))
			s = D - 4
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 25543456
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if E != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+360))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 25837860
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if F&4 == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+196))
		v = G - 4
		H = *(*int32)(unsafe.Add(a, uint32(v)))
		w = H - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(l0)+196))
			x = I - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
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
func Fn10411(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, f, l, g, n, z, d, h, o, i, p, A, B, q, C int32
	var r, D, s, E, e, j, t, k, u, F, G, v, H, w, I, x int32
	m.StepsLeft = b - 1
	Fn10398(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = 25543456
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if y != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+556))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = 25543456
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+496)))
	if z != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+520))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 25837860
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+356)))
	if A&4 == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+368))
		q = B - 4
		C = *(*int32)(unsafe.Add(a, uint32(q)))
		r = C - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		if r != 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)+368))
			s = D - 4
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = 25543456
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+320)))
	if E != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+344))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 25837860
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if F&4 == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
		v = G - 4
		H = *(*int32)(unsafe.Add(a, uint32(v)))
		w = H - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(l0)+180))
			x = I - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10412(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, f, l, g, n, z, d, h, o, i, p, A, B, q, C int32
	var r, D, s, E, e, j, t, k, u, F, G, v, H, w, I, x int32
	m.StepsLeft = b - 1
	Fn10398(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = 25543456
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if y != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+556))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = 25543456
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+496)))
	if z != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+520))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 25837860
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+356)))
	if A&4 == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+368))
		q = B - 4
		C = *(*int32)(unsafe.Add(a, uint32(q)))
		r = C - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		if r != 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)+368))
			s = D - 4
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = 25543456
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+320)))
	if E != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+344))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 25837860
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if F&4 == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
		v = G - 4
		H = *(*int32)(unsafe.Add(a, uint32(v)))
		w = H - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(l0)+180))
			x = I - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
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
func Fn10424(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, c, I, J, q, K, r, L, s, t, N, d, h, u int32
	var i, v, O, P, w, Q, x, R, y, S, T, z, U, A, V, B int32
	var j, W, X, k, Y, Z, aa, e, l, C, n, D, ab, f, o, E int32
	var p, F int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25902720
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if g != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(g)))
		H = *(*int32)(unsafe.Add(a, uint32(G)+4))
		m.StepsLeft = b - 1
		m.T0[H].(func(*base.Module, int32))(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
		I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		if I&4 == 0 {
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(c)+20))
			q = J - 4
			K = *(*int32)(unsafe.Add(a, uint32(q)))
			r = K - 1
			*(*int32)(unsafe.Add(a, uint32(q))) = r
			if r != 0 {
			} else {
				L = *(*int32)(unsafe.Add(a, uint32(c)+20))
				s = L - 4
				if s == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, s)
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if t != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, t)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 25543456
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if N != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+260))
		if d == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)+8))
			u = 0
			if base.B2i32(h == u)|base.B2i32(h == 25542640) == u {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(d)+4))
			v = 0
			if base.B2i32(i == v)|base.B2i32(i == 25542640) == v {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 25837860
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	if O&4 == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		w = P - 4
		Q = *(*int32)(unsafe.Add(a, uint32(w)))
		x = Q - 1
		*(*int32)(unsafe.Add(a, uint32(w))) = x
		if x != 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(l0)+176))
			y = R - 4
			if y == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, y)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 25837860
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if S&4 == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		z = T - 4
		U = *(*int32)(unsafe.Add(a, uint32(z)))
		A = U - 1
		*(*int32)(unsafe.Add(a, uint32(z))) = A
		if A != 0 {
		} else {
			V = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			B = V - 4
			if B == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, B)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25868204
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if j != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(j)))
		X = *(*int32)(unsafe.Add(a, uint32(W)+4))
		m.StepsLeft = b - 1
		m.T0[X].(func(*base.Module, int32))(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if k != 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(k)))
		Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
		m.StepsLeft = b - 1
		m.T0[Z].(func(*base.Module, int32))(m, k)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if aa != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if e == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(e)+8))
			C = 0
			if base.B2i32(l == C)|base.B2i32(l == 25542640) == C {
				m.StepsLeft = b - 1
				Fn1062(m, l)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			n = *(*int32)(unsafe.Add(a, uint32(e)+4))
			D = 0
			if base.B2i32(n == D)|base.B2i32(n == 25542640) == D {
				m.StepsLeft = b - 1
				Fn1062(m, n)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab != 2 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if f == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(f)+8))
			E = 0
			if base.B2i32(o == E)|base.B2i32(o == 25542640) == E {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			p = *(*int32)(unsafe.Add(a, uint32(f)+4))
			F = 0
			if base.B2i32(p == F)|base.B2i32(p == 25542640) == F {
				m.StepsLeft = b - 1
				Fn1062(m, p)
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
	m.StepsLeft = b
	return l0
}
func Fn10506(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, T, c, U, V, i, W, v, w, x, y, X, Y, Z, j, aa int32
	var ab, d, ac, e, k, z, l, A, ad, f, n, B, o, C, ae, af int32
	var D, ag, E, ah, F, ai, g, p, G, q, H, aj, ak, I, al, J int32
	var am, K, L, r, an, ao, N, O, ap, aq, P, ar, as, at, Q, au int32
	var h, s, R, t, S int32
	var av, aw int64
	var ax float64
	u = 0
	T = m.G0
	c = T - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, c+28, l0+288)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+92))
	m.StepsLeft = b - 1
	i = m.T0[V].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8465092
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i
	if i != 0 {
		goto h
	}
	v = 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	av = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aw
	w = c + 24
	x = c + 60
	m.StepsLeft = b - 1
	Fn8497(m, w, c+16, c+8, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn10403(m, w, x)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < X {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if j != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if d == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10398(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+528)) = 25543456
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+532)))
	if ac != 2 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+556))
	if e == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = 0
	if base.B2i32(k == z)|base.B2i32(k == 25542640) == z {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = 0
	if base.B2i32(l == A)|base.B2i32(l == 25542640) == A {
		goto p
	}
q:
	if e == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d)+492)) = 25543456
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+496)))
	if ad != 2 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+520))
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = 0
	if base.B2i32(n == B)|base.B2i32(n == 25542640) == B {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = 0
	if base.B2i32(o == C)|base.B2i32(o == 25542640) == C {
		goto t
	}
u:
	if f == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = 25837860
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+356)))
	if ae&4 == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+368))
	D = af - 4
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ag - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+368))
	F = ah - 4
	if F == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = 25543456
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	if ai != 2 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+344))
	if g == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = 0
	if base.B2i32(p == G)|base.B2i32(p == 25542640) == G {
		goto v
	}
w:
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = 0
	if base.B2i32(q == H)|base.B2i32(q == 25542640) == H {
		goto x
	}
y:
	if g == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 25837860
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+168)))
	if aj&4 == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+180))
	I = ak - 4
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	J = al - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+180))
	K = am - 4
	if K == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
e:
	if d != 25542640 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = y
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto g
	}
	r = L
B:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+208))
	m.StepsLeft = b - 1
	N = m.T0[ao].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+352)) = uint8(N)
	if N != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = 4503599627370496
	Q = -1
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = Q
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25543456
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if au != 2 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = 0
	if base.B2i32(s == R)|base.B2i32(s == 25542640) == R {
		goto E
	}
F:
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = 0
	if base.B2i32(t == S)|base.B2i32(t == 25542640) == S {
		goto G
	}
H:
	if h == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c + 80
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	W = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	v = W
	goto i
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	goto g
k:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = y
	r = l1
	goto B
n:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto A
C:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+212))
	m.StepsLeft = b - 1
	ax = m.T0[aq].(func(*base.Module, int32) float64)(m, O)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l0)+328)) = ax
	P = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+216))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	b = m.StepsLeft
	Q = at
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto H
}
func Fn10520(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, Z, aa, H, I, f, ab, ac, J, K, g, n, L, N, o, p int32
	var q, h, O, r, s, t, ad, ae, u, af, ag, P, v, c, w, Q int32
	var x, R, ah, ai, S, aj, T, U, i, y, ak, j, k, al, am, d int32
	var z, V, A, W, B, l, an, ao, e, C, X, D, Y, E, ap, aq int32
	var F, ar, as int32
	_, _ = al, an
	G = 8637602
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch Z {
	case 0:
		f = G
		goto a
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
g:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b
	return
b:
	y = 0
	ak = m.G0
	j = ak - 48
	m.G0 = j
	m.StepsLeft = b - 1
	k = Fn8485(m, j+12, i, y, y, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	al = Fn8486(m, l0+4, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = 25543456
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if am != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if d == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = 0
	if base.B2i32(z == V)|base.B2i32(z == 25542640) == V {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = 0
	if base.B2i32(A == W)|base.B2i32(A == 25542640) == W {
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
	B = 0
	m.StepsLeft = b - 1
	l = Fn8485(m, j+12, i, B, B, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	an = Fn8486(m, l0+40, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = 25543456
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ao != 2 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if e == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = 0
	if base.B2i32(C == X)|base.B2i32(C == 25542640) == X {
		goto p
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = 0
	if base.B2i32(D == Y)|base.B2i32(D == 25542640) == Y {
		goto r
	}
s:
	if e == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = j + 48
	E = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if E != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if F != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 0
	goto h
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	T = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if T != 0 {
		goto y
	}
	U = 8637602
z:
	i = U
	goto b
A:
	i = l0 + 95
	goto b
a:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	switch ab {
	case 0:
		g = G
		goto e
	case 1:
		goto B
	case 2:
		goto C
	default:
		goto g
	}
j:
	f = l1 + 19
	goto a
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	H = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if H != 0 {
		goto D
	}
	I = 8637602
E:
	f = I
	goto a
D:
	I = H
	goto E
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(n == 0)|base.B2i32(n != L) != 0 {
		r = n
		s = L
		goto i
	}
	N = 1
	o = f + N
	p = g + N
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if h == 0 {
		r = h
		s = q
		goto i
	}
	O = 1
	if h == q {
		o = o + O
		p = p + O
		goto F
	}
	r = h
	s = q
i:
	if r-s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if t != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if u != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if l0+76 != l1 {
		goto K
	}
	S = P
L:
	switch S & 255 {
	case 0:
		i = 8637602
		goto b
	case 1:
		goto A
	case 2:
		goto x
	default:
		goto g
	}
B:
	g = l0 + 95
	goto e
C:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if J != 0 {
		goto M
	}
	K = 8637602
N:
	g = K
	goto e
M:
	K = J
	goto N
G:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	v = l0 + 80
	if P&255 != 2 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = 0
	if base.B2i32(w == Q)|base.B2i32(w == 25542640) == Q {
		goto O
	}
P:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = 0
	if base.B2i32(x == R)|base.B2i32(x == 25542640) == R {
		goto Q
	}
R:
	if c == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
f:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ah)
	m.StepsLeft = b - 1
	Fn8478(m, v, l1+4)
	a = m.M
	b = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	S = ai
	goto L
O:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto R
y:
	U = T
	goto z
l:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn10604(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, S, d, T, y, z, U, A, i, n, e, B, V, g, W, u int32
	var C, D, E, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, c int32
	var o, h, aj, p, ak, al, j, am, an, ao, ap, aq, ar, as, at, au int32
	var f, av, F, aw, ax, v, G, ay, az, q, w, H, aA, aB, aC, k int32
	var I, aD, aE, aF, J, aG, K, aH, L, N, r, aI, O, x, P, s int32
	var Q, R, aJ, aK, aL, t int32
	_ = aD
	l = 0
	S = m.G0
	d = S - 80
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < T {
		t = l
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if y == 0 {
		t = l
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if U <= z {
		t = l
		goto c
	}
	A = 2
	i = *(*int32)(unsafe.Add(a, uint32(y+z<<(uint(A)%32))))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = n
	m.StepsLeft = b - 1
	e = Fn8848(m, n, n, 8575778, A, l1)
	a = m.M
	b = m.StepsLeft
	B = 8445920
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	if l1 == n {
		c = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < W {
		c = e
		goto b
	}
	if e == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(u&-268435456 != 536870912)&base.B2i32(u&-536870912 != 1073741824) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	c = e
b:
	m.G0 = g + 16
	o = d + 76
	h = 0
	aj = m.G0
	p = aj - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	if l1 == h {
		f = h
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ak {
		f = h
		goto a
	}
	if c == 0 {
		goto m
	}
	if i < 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if al <= i {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch int32(uint32(j) >> 28) {
	case 0, 6:
		goto n
	case 1, 7, 14:
		goto o
	case 2, 4, 5:
		goto p
	case 3:
		goto q
	case 8, 9:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	f = h
a:
	m.G0 = p + 16
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < av {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25837860
	if f == 0 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if -1 <= q {
		goto u
	}
v:
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
h:
	m.StepsLeft = b - 1
	aD = Fn8750(m, l0+4, d+12, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25837860
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aE&4 == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	J = aF - 4
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aG - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	L = aH - 4
	if L == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
e:
	if c == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N != 0 {
		goto w
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = 0
	if base.B2i32(x == P)|base.B2i32(x == 25542640) == P {
		goto y
	}
z:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = 0
	if base.B2i32(s == 25542640)|base.B2i32(s == Q)|base.B2i32(s == c+20) == Q {
		goto A
	}
B:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(aJ != 19700503) != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aK != 19641227 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
f:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aL + 1
	t = l0 + 4
c:
	m.G0 = d + 80
	m.StepsLeft = b
	return t
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = e
	goto b
l:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = g + 8
	m.StepsLeft = b - 1
	E = Fn8891(m, C+20, u, g+4, D)
	a = m.M
	b = m.StepsLeft
	if E == -1 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	ai = Fn8846(m, C, E, af, -1, ag, ah, 0, e, l1)
	a = m.M
	b = m.StepsLeft
	c = ai
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	c = e
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if X == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Y = Fn8856(m, e, D, g+12, l1)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	ae = Fn8846(m, Y, aa, ab, -1, ac, ad, 0, e, l1)
	a = m.M
	b = m.StepsLeft
	c = ae
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	f = h
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	f = h
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	f = h
	goto a
q:
	m.StepsLeft = b - 1
	au = Fn8843(m, c, j, i, o, l1)
	a = m.M
	b = m.StepsLeft
	f = au
	goto a
r:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	as = Fn8894(m, ar+20, j, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	at = Fn8843(m, c, as, i, o, l1)
	a = m.M
	b = m.StepsLeft
	f = at
	goto a
p:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	ap = Fn8892(m, ao+20, j, i, p+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aq = Fn8843(m, c, ap, i, o, l1)
	a = m.M
	b = m.StepsLeft
	f = aq
	goto a
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	an = Fn8876(m, am+20, j, o)
	a = m.M
	b = m.StepsLeft
	f = an
	goto a
s:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if F&1 != 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = base.I32_extend16_s(F)
	if v < 0 {
		goto E
	}
	G = v >> 5
F:
	if G == 0 {
		goto e
	}
	ay = v & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ay)
	goto e
D:
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aw)
	goto e
E:
	G = ax
	goto F
t:
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(az)
	goto h
j:
	if k <= 1023 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	I = 65512
H:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k + 1
	goto h
u:
	if q == -1 {
		goto I
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(f+q<<1))))
	if aB == 0 {
		k = q
		goto j
	}
	goto v
I:
	w = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = w + 2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(w+f))))
	if aA != 0 {
		w = H
		goto J
	}
	k = (H - 2) >> 1
	goto j
G:
	I = k<<5 | 8
	goto H
w:
	r = N
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+64))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = aI - 1
	O = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if O != 0 {
		r = O
		goto K
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn10773(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var g, r, s, K, t, L, u, N, v, O, w, x, e float64
	var f, b, P, h, y, z, i, A, B, j, C, D, k, l, E, F int32
	var n, o, G, H, p, q, I, J, d int32
	g = base.F64_convert_i32_s(l2)
	f = *(*int32)(unsafe.Add(c, uint32(l0)+84))
	b = *(*int32)(unsafe.Add(c, uint32(l0)+80))
	P = *(*int32)(unsafe.Add(c, uint32(l0)+76))
	switch P {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	if l4 != 0 {
		goto e
	}
	k = 0
	if b <= k {
		d = k
		goto a
	}
	l = b<<3 + f - 8
	E = b + 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*float64)(unsafe.Add(c, uint32(l)))
	v = base.F64_sub(N, g)
	if base.F64_lt(v, l1) != 0 {
		e = v
		goto b
	}
	F = E - 1
	if 2 <= uint32(F) {
		l = l - 8
		E = F
		goto f
	}
	d = k
a:
	m.StepsLeft = a
	return d
b:
	*(*float64)(unsafe.Add(c, uint32(l5))) = e
	d = 1
	goto a
g:
	p = 0
	if b <= p {
		d = p
		goto a
	}
	q = b<<3 + f - 8
	I = b + 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*float64)(unsafe.Add(c, uint32(q)))
	if base.F64_lt(x, l1) != 0 {
		e = x
		goto b
	}
	J = I - 1
	if 2 <= uint32(J) {
		q = q - 8
		I = J
		goto h
	}
	d = p
	goto a
i:
	n = 0
	if b <= n {
		d = n
		goto a
	}
	o = b<<3 + f - 8
	G = b + 1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*float64)(unsafe.Add(c, uint32(o)))
	w = base.F64_sub(base.F64_sub(O, g), s)
	if base.F64_lt(w, l1) != 0 {
		e = w
		goto b
	}
	H = G - 1
	if 2 <= uint32(H) {
		o = o - 8
		G = H
		goto j
	}
	d = n
	goto a
c:
	s = base.F64_convert_i32_s(l3)
	if l4 == 0 {
		goto i
	}
	i = b<<3 + f - 8
	A = b + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A - 1
	if B <= 0 {
		goto l
	}
	K = *(*float64)(unsafe.Add(c, uint32(i)))
	t = base.F64_sub(base.F64_sub(K, g), s)
	if base.F64_le(t, l1) == 0 {
		i = i - 8
		A = B
		goto k
	}
	e = t
	goto b
d:
	if l4 == 0 {
		goto g
	}
	h = b<<3 + f - 8
	y = b + 1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = y - 1
	if z <= 0 {
		goto n
	}
	r = *(*float64)(unsafe.Add(c, uint32(h)))
	if base.F64_ge(l1, r) == 0 {
		h = h - 8
		y = z
		goto m
	}
	e = r
	goto b
n:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return 0
e:
	j = b<<3 + f - 8
	C = b + 1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = C - 1
	if D <= 0 {
		goto p
	}
	L = *(*float64)(unsafe.Add(c, uint32(j)))
	u = base.F64_sub(L, g)
	if base.F64_le(u, l1) == 0 {
		j = j - 8
		C = D
		goto o
	}
	e = u
	goto b
p:
	m.StepsLeft = a
	return 0
}
func Fn10777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, D, d, E, F, q, r, G, j, k, H, I, g, J, s, f int32
	var K, L, N, h, c, l, t, u, v, O, n, w, P, o, x, y int32
	var Q, z, p, R, S, A, T, B, U, C, e int32
	i = 0
	D = m.G0
	d = D - 80
	m.G0 = d
	if l2 == i {
		e = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < E {
		e = i
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[156]))
	if F == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[159]))
	j = G
f:
	if j == 0 {
		goto g
	}
	k = j
h:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+48))
	m.StepsLeft = b - 1
	g = m.T0[I].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto i
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	e = 0
a:
	m.G0 = d + 80
	m.StepsLeft = b
	return e
i:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	s = 0
	m.StepsLeft = b - 1
	f = Fn8750(m, d+16, g+4, s)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(d)+20)))
	if h < s {
		goto j
	}
	c = h >> 5
k:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto b
	}
	t = 1
	if l1 != 0 {
		goto l
	}
	u = t
m:
	v = 0
	if base.B2i32(u == v)|(h&1|base.B2i32(l1 < v)) != 0 {
		p = t
		goto c
	}
	if base.B2i32(l1 < c)|base.B2i32(c <= 0) != 0 {
		o = l
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if h&2 != 0 {
		goto n
	}
	n = O
o:
	if n == l0 {
		o = l
		goto d
	}
	w = c << 1
	if w != 0 {
		goto p
	}
q:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = P
d:
	x = 0
	if base.B2i32(c < x)|base.B2i32(x < o) != 0 {
		goto b
	}
	if uint32(c) < uint32(l1) {
		goto r
	}
	if l1 == c {
		goto s
	}
	z = 15
t:
	p = z
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if R&4 == 0 {
		e = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = S - 4
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	B = T - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		e = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = U - 4
	if C == 25542640 {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	e = c
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[157])) = 1363
	*(*int32)(unsafe.Add(a, _consts[156])) = 1
	*(*int32)(unsafe.Add(a, _consts[158])) = 1364
	q = *(*int32)(unsafe.Add(a, _consts[159]))
	if q != 0 {
		k = q
		goto h
	}
	m.StepsLeft = b - 1
	r = Fn10587(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[159])) = r
	j = r
	goto f
j:
	c = N
	goto k
l:
	u = l0
	goto m
n:
	n = f + 6
	goto o
p:
	base.MemoryCopy(m, l0, n, w)
	goto q
r:
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0+c<<1))) = uint16(y)
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == -124 {
		p = y
		goto c
	}
	goto b
s:
	z = -124
	goto t
}
func Fn10779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, F, b, G, f, q, l, r, s, H, g, I, J, t, K, u int32
	var L, v, w, j, N, k, d, x, O, n, y, P, o, z, A, Q int32
	var B, p, h, R, S, C, T, D, U, E, e int32
	_ = H
	i = 0
	F = m.G0
	b = F - 144
	m.G0 = b
	if l4 == i {
		e = i
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < G {
		e = i
		goto a
	}
	f = 0
	if base.B2i32(base.B2i32(l2 == f)|(base.B2i32(l0 == f)|base.B2i32(l1 == f)) == f)&base.B2i32(f < l3) == f {
		goto f
	}
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(q)
	l = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	r = b + 12
	s = 0
	m.StepsLeft = c - 1
	H = Fn8749(m, r, l0, s, l1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	g = Fn10601(m, r, b+80, b+79, l4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I&4 == s {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = J - 4
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	u = K - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = L - 4
	if v == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, v)
	a = m.M
	c = m.StepsLeft
b:
	w = 0
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if j <= w {
		goto g
	}
	h = w
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if R&4 == 0 {
		e = h
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = S - 4
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	D = T - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		e = h
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	E = U - 4
	if E == 25542640 {
		e = h
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, E)
	a = m.M
	c = m.StepsLeft
	e = h
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return e
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = i
	goto a
g:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(b)+84)))
	if k < 0 {
		goto i
	}
	d = k >> 5
j:
	if 0 < j {
		goto c
	}
	x = 1
	if k&x != 0 {
		p = x
		goto d
	}
	if base.B2i32(l3 < d)|base.B2i32(d <= 0) != 0 {
		o = j
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if k&2 != 0 {
		goto k
	}
	n = O
l:
	if n == l2 {
		o = j
		goto e
	}
	y = d << 1
	if y != 0 {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = P
e:
	z = 0
	if base.B2i32(d < z)|base.B2i32(z < o) != 0 {
		goto c
	}
	if uint32(d) < uint32(l3) {
		goto o
	}
	if l3 == d {
		goto p
	}
	B = 15
q:
	p = B
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	h = d
	goto h
i:
	d = N
	goto j
k:
	n = g + 6
	goto l
m:
	base.MemoryCopy(m, l2, n, y)
	goto n
o:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+d<<1))) = uint16(A)
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Q == -124 {
		p = A
		goto d
	}
	goto c
p:
	B = -124
	goto q
}
func Fn10835(m *base.Module, l0 float64) float64 {
	z := m.M
	var e int64
	var k, f, c, l, n, o, p int32
	var y, q, d, r, s, a, g, h, t, u, v, i, j, b, w, x float64
	e = base.I64_reinterpret_f64(l0)
	k = base.I32_wrap_i64(e)
	f = base.I32_wrap_i64(int64(uint64(e) >> 32))
	if f <= 1048575 {
		goto b
	}
	d = l0
	c = f
	l = 0
c:
	if 2146435072 <= c {
		goto d
	}
	if k == 0 {
		goto e
	}
a:
	n = 20
	o = c & 1048575
	p = o + 614244
	r = base.F64_convert_i32_s(c>>(uint(n)%32) + l + int32(uint32(p)>>(uint(n)%32)) - 1023)
	s = base.F64_mul(r, float64(0.30102999566361177))
	a = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(d)&4294967295|base.I64_extend_i32_u(p&1048576|o^1072693248)<<32), float64(-1))
	g = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(a, g)) & -4294967296)
	t = float64(0.4342944818781689)
	u = base.F64_mul(h, t)
	v = base.F64_add(s, u)
	i = base.F64_div(a, base.F64_add(a, float64(2)))
	j = base.F64_mul(i, i)
	b = base.F64_mul(j, j)
	w = base.F64_add(base.F64_sub(base.F64_sub(a, h), g), base.F64_mul(i, base.F64_add(g, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	x = base.F64_add(v, base.F64_add(base.F64_add(u, base.F64_sub(s, v)), base.F64_add(base.F64_mul(w, t), base.F64_add(base.F64_mul(r, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(w, h), float64(2.5082946711645275e-11))))))
f:
	return x
b:
	if f&2147483647|k == 0 {
		goto g
	}
	if e < 0 {
		goto h
	}
	q = base.F64_mul(l0, float64(1.8014398509481984e+16))
	d = q
	c = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(q)) >> 32))
	l = -54
	goto c
g:
	y = *(*float64)(unsafe.Add(z, _consts[160]))
	return base.F64_div(float64(-1.8014398509481984e+16), y)
h:
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
d:
	return base.F64_add(d, d)
e:
	if c == 1072693248 {
		x = float64(0)
		goto f
	}
	goto a
	goto a
}
func Fn10861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, z, g, h, i, A, j, B, C, k, l, D, n, f, e int32
	var o, p, E, q, F, G, r, H, s, I, t, c, J, u, K, v int32
	var L, w, N, x, y, O, P, Q, R, S int32
	b = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161])))
	if 14 <= d {
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[162]))))
		g = int32(int64(z) | int64(l3<<(uint(d)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[162]))) = uint16(g)
		h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		i = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + i
		A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(h+A))) = uint8(g)
		j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + i
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[163]))))
		*(*uint8)(unsafe.Add(a, uint32(j+B))) = uint8(C)
		k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161])))
		l = int32(uint32(l3&65535) >> (uint(16-k) % 32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[162]))) = uint16(l)
		f = l
		e = k - 13
	} else {
		D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[162]))))
		n = int32(int64(D) | int64(l3<<(uint(d)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[162]))) = uint16(n)
		f = n
		e = d + 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = e
	if 9 <= e {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		p = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + p
		E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(o+E))) = uint8(f)
		q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + p
		F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[163]))))
		*(*uint8)(unsafe.Add(a, uint32(q+F))) = uint8(G)
	} else {
		if e <= 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
			H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*uint8)(unsafe.Add(a, uint32(r+H))) = uint8(f)
		}
	}
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[162]))) = uint16(s)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + c
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[164]))) = (I-c)&7 + c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(t+J))) = uint8(b)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u + c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 8
	L = int32(uint32(b) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+K))) = uint8(L)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = b ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(w+N))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + c
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = int32(uint32(x) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y+O))) = uint8(P)
	if b != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		base.MemoryCopy(m, Q+R, l1, b)
	} else {
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + b
	return
}
func Fn11071(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, h, k, p, G, H, I, J, K, e, q, L, r, N, O, P int32
	var Q, R, S, c, l, T, s, U, t, u, V, W, v, w, X, Y int32
	var g, d, x, Z, aa, ab, y, z, ac, ad, ae, af, f, A, n int32
	var j, ag, i, B, C, D, E int64
	var o float64
	F = m.G0
	h = F - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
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
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	i = ag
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
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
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
	B = base.I64_trunc_sat_f64_s(o)
	C = base.I64_div_s(B, l3)
	D = 63
	E = base.I64_rem_s((B-l3*C)>>(uint(D)%64)+C, l2)
	*(*int64)(unsafe.Add(a, uint32(l1))) = (l2&(E>>(uint(D)%64))+E)&4294967295 | -541165879296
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l4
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
	*(*int64)(unsafe.Add(a, uint32(l1))) = 9221120237041090560
	goto A
}
func Fn11116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, c, Z, aa, F, G, i, f, d, k, ab, l, ac, n, ad int32
	var o, ae, p, H, q, x, I, J, r, y, af, z, s, A, B, g int32
	var K, ag, L, ah, N, C, O, P, Q, R, S, ai, aj, T, U, t int32
	var V, W, ak, al, am, an, h, ao, ap, D, X, u, v, aq, ar, Y int32
	var as, E, at, w, au int32
	_ = af
	j = m.G0
	e = j + -64
	m.G0 = e
	m.StepsLeft = b - 1
	c = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	G = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	i = l0 + 88
	f = *(*int32)(unsafe.Add(a, uint32(i)+532))
	d = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(f) < uint32(d) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10874(m, f, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G0
	w = at - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	m.StepsLeft = b - 1
	au = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = au
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+73)) = uint8(aa)
	goto a
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(K) <= uint32(g) {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	L = ag + g
	ah = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	N = *(*int32)(unsafe.Add(a, uint32(ah+g<<2)))
	m.StepsLeft = b - 1
	C = Fn3281(m, l0+24, g, l3, N, l3-N, l0+l4)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto h
	}
	R = 1073741823
	if uint32(C-R) < 3221225472 {
		t = R
		goto c
	}
	S = 1073741823
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	T = aj + C
	if uint32(S) <= uint32(T) {
		goto i
	}
	U = T
j:
	t = U
c:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	V = j + -11
	m.StepsLeft = b - 1
	Fn11121(m, V, 8406691, j+-32, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	W = j + -22
	m.StepsLeft = b - 1
	Fn11121(m, W, 8406691, j+-48, 10, 11)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	m.StepsLeft = b - 1
	am = Fn1116(m, c, al, ak, L, t, l2, e)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X != 0 {
		goto l
	}
	E = D
m:
	if E != G {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	m.StepsLeft = b - 1
	Fn10874(m, r, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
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
f:
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k+f<<2)))
	if uint32(ab) <= uint32(l3) {
		goto t
	}
	p = F
u:
	H = d - 2
	if uint32(H) <= uint32(p) {
		goto v
	}
	q = p
	x = H
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = int32(uint32(x-q)>>(uint(I)%32)) + q
	r = J + I
	if uint32(d) <= uint32(r) {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+r<<2)))
	af = base.B2i32(uint32(l3) < uint32(y))
	if uint32(l3) < uint32(y) {
		goto x
	}
	z = x
y:
	if uint32(l3) < uint32(y) {
		goto z
	}
	s = r
A:
	if uint32(s) < uint32(z) {
		q = s
		x = z
		goto w
	}
	A = s
B:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = A
	B = A
d:
	g = B
	goto b
t:
	l = f + 1
	if uint32(d) <= uint32(l) {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	if uint32(l3) < uint32(ac) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = l
	n = f + 2
	if uint32(d) <= uint32(n) {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	if uint32(l3) < uint32(ad) {
		B = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = n
	o = f + 3
	if uint32(d) <= uint32(o) {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k+o<<2)))
	if uint32(l3) < uint32(ae) {
		B = n
		goto d
	}
	p = o
	goto u
C:
	g = f
	goto b
v:
	A = p
	goto B
x:
	z = J
	goto y
z:
	s = q
	goto A
h:
	O = 1073741823
	P = C + 1
	if uint32(O) <= uint32(P) {
		goto D
	}
	Q = P
E:
	t = Q
	goto c
D:
	Q = O
	goto E
i:
	U = S
	goto j
k:
	an = m.G0
	h = an - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ao)
	m.StepsLeft = b - 1
	Fn2771(m, l0, c, h+4, l1, h+12)
	a = m.M
	b = m.StepsLeft
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if !(3 <= uint32(ap)) {
		m.G0 = h + 16
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = D
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	if v != 0 {
		goto G
	}
H:
	Y = u + 4
	if uint32(Y) < uint32(D+X<<2) {
		u = Y
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	E = as
	goto m
G:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if aq&1 != 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto J
n:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto o
}
