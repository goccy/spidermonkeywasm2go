//go:build !arm64 && !amd64

package p115

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p114"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn83(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, Z, c, aa, ab, l, ac, f, ad, ae, z, A, af, B, ag, d int32
	var ah, C, ai, aj, ak, D, al, am, an, ao, q, E, g, F, r, ap int32
	var aq, s, ar, as, at, au, n, av, G, aw, H, t, I, J, o, i int32
	var K, j, p, ax, u, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, e int32
	var L, h, N, aI, aJ, O, v, w, x, P, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, Q, R, S, aS, aT, T int32
	var U, V, W, X, Y, y int64
	_, _ = af, av
	k = 0
	Z = m.G0
	c = Z - 32
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if ab < k {
		goto g
	}
	l = l2
h:
	ac = m.G0
	f = ac - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0 + 24
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ad
	if l != 0 {
		goto i
	}
j:
	A = 1
	af = 8637760
	B = 0
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if C == B {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	ao = Fn5881(m, l0, 25515592, am, C, an, 0)
	a = m.M
	b = m.StepsLeft
	q = ao
l:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	if q != 0 {
		goto d
	}
	r = 0
e:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	m.G0 = d + 32
	s = r
m:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	m.G0 = f + 32
	if s != 0 {
		goto n
	}
	T = k
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return T
g:
	l = aa
	goto h
i:
	m.StepsLeft = b - 1
	ae = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = b - 1
	z = Fn6707(m, l0, l, ae, f+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	if z == 0 {
		s = k
		goto m
	}
	goto j
d:
	E = 0
	m.StepsLeft = b - 1
	g = Fn3237(m, l0, A, 1, d+20)
	a = m.M
	b = m.StepsLeft
	if g == E {
		r = E
		goto e
	}
	U = base.I64_extend_i32_u((int32(uint32(l4)>>2)&256|8)&65535 | l3<<16)
	*(*int64)(unsafe.Add(a, uint32(g+16))) = U | -541165879296
	if base.B2i32(U&96 == 0) == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(A)
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, d+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g+32))) = 0
q:
	F = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if F != 0 {
		goto r
	}
s:
	r = g
	goto e
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+56)))
	D = *(*int32)(unsafe.Add(a, uint32(ak+908)))
	if D == 0 {
		m.StepsLeft = b - 1
		al = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		q = al
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	goto d
p:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g+32))) = V
	W = int64(*(*uint32)(unsafe.Add(a, _consts[0])))
	if W == V {
		goto t
	}
	X = W | -498216206336
u:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = X
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, d+24)
	a = m.M
	b = m.StepsLeft
	goto q
t:
	X = -532575944704
	goto u
r:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(F) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, g, 3, d+24)
	a = m.M
	b = m.StepsLeft
	goto s
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	av = base.B2i32(n < 0)
	if n < 0 {
		goto v
	}
	G = l1
w:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n < 0 {
		goto x
	}
	H = n
y:
	m.StepsLeft = b - 1
	t = Fn5980(m, l0, G, H, 0)
	a = m.M
	b = m.StepsLeft
	I = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if t != 0 {
		goto z
	}
	Q = J
	R = I
	S = k
A:
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	T = S
	goto o
v:
	G = au
	goto w
x:
	H = aw
	goto y
z:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(t) | -489626271744
	i = 4
	K = o + 48
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	if uint64(Y) < 18446743571198377984 {
		goto b
	}
	j = base.I32_wrap_i64(Y)
	p = j & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if ax != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if ay == 0 {
		goto b
	}
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(az)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if aA == 1 {
		goto B
	}
C:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, aF, j, aH)
	a = m.M
	b = m.StepsLeft
b:
	y = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(K))) = y
	if uint64(y) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y)&-1048576)))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if L != o {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(i) < uint32(h) {
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	O = aJ + h
	if uint32(O) < uint32(i) {
		goto c
	}
	v = 5
	w = O
E:
	if uint32(i) < uint32(h) {
		goto F
	}
	x = h
G:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = x
	if uint32(v) < uint32(w) {
		goto H
	}
	P = v
I:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = P - x
J:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = aR
	R = aP
	S = aQ
	goto A
B:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD+172)))
	if aC != aE {
		goto b
	}
	goto C
K:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto J
c:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aK != 1 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if aL != 0 {
		goto a
	}
	if L != 0 {
		goto L
	}
f:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = o
	aN = *(*int32)(unsafe.Add(a, uint32(e)+172))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aN) < uint32(aO) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	N = 5
	if uint32(N) < uint32(h) {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+196))
	v = N
	w = aI + h
	goto E
F:
	x = i
	goto G
H:
	P = w
	goto I
L:
	m.StepsLeft = b - 1
	aM = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto K
	}
	goto f
	goto f
}
func Fn162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, O, h, v, k, w, x, l, y, z, n, c, o, d, P, A int32
	var Q, R, S, e, T, p, q, B, U, C, V, W, D, E, f, F int32
	var X, i, G, Y, r, s, H, Z, I, aa, ab, J, K, g, L, j int32
	var t, N, ac, ad int32
	var ae, af int64
	u = l0 + 24
	if l1 == 1 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 1
	if l1 == v {
		goto e
	}
	l = l1 + h
	if base.B2i32(uint32(l) < uint32(l1))|base.B2i32(134217727 < uint32(l)) != 0 {
		n = 0
		goto a
	}
	y = 1
	z = 3
	n = int32(uint32(y<<(uint(0-base.I32_clz(l<<(uint(z)%32)-y))%32)) >> (uint(z) % 32))
a:
	c = n
b:
	if c == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S != u {
		goto g
	}
	e = c
h:
	if 536870911 < uint32(e) {
		goto i
	}
	m.StepsLeft = b - 1
	T = Fn1061(m, e<<3)
	a = m.M
	b = m.StepsLeft
	p = T
j:
	if p != 0 {
		goto k
	}
	if 536870911 < uint32(e) {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 != 0 {
		goto m
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(W)
	D = 0
n:
	E = D
o:
	f = E
p:
	if f != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return base.B2i32(f != 0)
g:
	if 536870911 < uint32(c) {
		goto s
	}
	m.StepsLeft = b - 1
	Y = Fn1061(m, c<<3)
	a = m.M
	b = m.StepsLeft
	r = Y
t:
	if r != 0 {
		goto u
	}
	if 536870911 < uint32(c) {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s&1 != 0 {
		goto w
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+73)) = uint8(ab)
	J = 0
x:
	K = J
y:
	g = K
z:
	if g != 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return base.B2i32(g != 0)
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O == u {
		e = 16
		goto h
	}
	goto d
e:
	if h == 0 {
		n = v
		goto a
	}
	if 134217727 < uint32(h) {
		c = 0
		goto b
	}
	k = 1
	w = h << (uint(k) % 32)
	x = w << 3
	c = base.B2i32(7 < uint32(k<<(uint(0-base.I32_clz(x-k))%32)-x)) | w
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&1 != 0 {
		goto C
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+74)) = uint8(R)
D:
	m.StepsLeft = b
	return 0
C:
	d = o & -2
	if d != 0 {
		goto E
	}
F:
	goto D
E:
	P = *(*int32)(unsafe.Add(a, uint32(d)+160))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = P + A
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = Q - A
	goto F
i:
	p = 0
	goto j
k:
	f = p
	goto p
l:
	E = 0
	goto o
m:
	B = q & -2
	U = *(*int32)(unsafe.Add(a, uint32(B)+112))
	C = 0
	m.StepsLeft = b - 1
	V = Fn5610(m, U, C, e<<3, C, B)
	a = m.M
	b = m.StepsLeft
	D = V
	goto n
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = i + F
	if !(uint32(G) < uint32(F+X<<3)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
		goto r
	}
	ae = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(i+f))) = ae
	i = i + 8
	goto G
s:
	r = 0
	goto t
u:
	g = r
	goto z
v:
	K = 0
	goto y
w:
	H = s & -2
	Z = *(*int32)(unsafe.Add(a, uint32(H)+112))
	I = 0
	m.StepsLeft = b - 1
	aa = Fn5610(m, Z, I, c<<3, I, H)
	a = m.M
	b = m.StepsLeft
	J = aa
	goto x
A:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 0
	t = L
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = j + L
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(N) < uint32(t+ac<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, t)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
		goto B
	}
	af = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(j+g))) = af
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = j + 8
	t = ad
	goto H
}
func Fn219(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, H, c, p, I, d, q, J, e, r, s, K, f, t, L int32
	var g, u, N, v, O, h, w, P, i, x, Q, j, y, R, k, z int32
	var A, S, l, B, T, n, C, U, D, V, E int32
	var F, G int64
	if l0 <= 1501 {
		goto a
	}
	if 2488 <= uint32(l0) {
		goto b
	}
	b = 0
c:
	o = b + 19
	H = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[3])))
	if l0 < H {
		goto d
	}
	c = o
e:
	p = c + 10
	I = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[3])))
	if l0 < I {
		goto f
	}
	d = p
g:
	q = d + 5
	J = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[3])))
	if l0 < J {
		goto h
	}
	e = q
i:
	r = 2
	s = e + r
	K = *(*int32)(unsafe.Add(a, uint32(s<<(uint(r)%32))+uint32(_consts[3])))
	if l0 < K {
		goto j
	}
	f = s
k:
	t = f + 1
	L = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[3])))
	if l0 < L {
		goto l
	}
	g = t
m:
	u = g + 1
	N = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[3])))
	if l0 < N {
		goto n
	}
	v = u
o:
	O = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[3])))
	if l0 != O {
		goto p
	}
	E = 0
q:
	return E
a:
	F = 33
	G = base.I64_rem_s(base.I64_extend_i32_s(l0)*25+11, F)
	return base.B2i32(uint64(G>>63&F+G) < 8)
b:
	b = 39
	goto c
d:
	c = b
	goto e
f:
	d = c
	goto g
h:
	e = d
	goto i
j:
	f = e
	goto k
l:
	g = f
	goto m
n:
	v = g
	goto o
p:
	if l0 == 1502 {
		goto a
	}
	if 2489 <= uint32(l0) {
		goto r
	}
	h = 0
s:
	w = h + 19
	P = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[3])))
	if P < l0 {
		goto t
	}
	i = h
u:
	x = i + 10
	Q = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[3])))
	if Q < l0 {
		goto v
	}
	j = i
w:
	y = j + 5
	R = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[3])))
	if R < l0 {
		goto x
	}
	k = j
y:
	z = 2
	A = k + z
	S = *(*int32)(unsafe.Add(a, uint32(A<<(uint(z)%32))+uint32(_consts[3])))
	if S < l0 {
		goto z
	}
	l = k
A:
	B = l + 1
	T = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[3])))
	if T < l0 {
		goto B
	}
	n = l
C:
	C = n + 1
	U = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[3])))
	if U < l0 {
		goto D
	}
	D = n
E:
	V = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[3])))
	if V != l0-1 {
		goto a
	}
	E = 1
	goto q
r:
	h = 39
	goto s
t:
	i = w
	goto u
v:
	j = x
	goto w
x:
	k = y
	goto y
z:
	l = A
	goto A
B:
	n = B
	goto C
D:
	D = C
	goto E
}
func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, i, t, E, d, u, v, w, x, F, n, o, p, G, y, z int32
	var H, I, q, c, j, k, A, J, r, K, s, L, N, e, O, f int32
	var g, h int32
	var B, C, D int64
	l = 0
	if l2 != 0 {
		goto c
	}
	t = 0
	E = m.G0
	d = E - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	B = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+8) | B
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+12) | B
	m.StepsLeft = b - 1
	Fn197(m, 8389145, d+16, 21522492)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.StepsLeft = b
	return
d:
	q = l1 + 2
	c = l
	j = i
	k = l
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 128 <= uint32(j) {
		goto f
	}
	if uint32(l4) <= uint32(c) {
		g = c
		h = k
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l3+c))) = uint8(j)
	s = c + 1
g:
	if k != l2-1 {
		goto h
	}
	g = s
	h = l2
	goto a
i:
	if uint32(l4) < 3 {
		g = l
		h = l
		goto a
	}
	u = i + 10240
	if 2047 < uint32(u&65535) {
		goto j
	}
	v = 15
	w = 255
	x = 253
	if base.B2i32(l2 == 1)|base.B2i32(1023 < uint32(u&65535)) != 0 {
		n = v
		o = x
		p = w
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if F&64512 == 56320 {
		g = l
		h = 0
		goto a
	}
	n = v
	o = x
	p = w
b:
	G = n | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(G)
	y = 63
	z = 128
	H = o&y | z
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(H)
	I = p&y | z
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(I)
	g = 3
	h = 1
	goto a
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 2047 < uint32(i) {
		goto i
	}
	goto d
j:
	n = int32(uint32(i) >> 12)
	o = i
	p = int32(uint32(i) >> 6)
	goto b
k:
	O = m.G0
	f = O - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	D = 154618822656
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(f+8) | D
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(f+12) | D
	m.StepsLeft = b - 1
	Fn197(m, 8389145, f+16, 21522524)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	N = m.G0
	e = N - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	C = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+8) | C
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+12) | C
	m.StepsLeft = b - 1
	Fn197(m, 8389145, e+16, 21522508)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 2047 < uint32(j) {
		g = c
		h = k
		goto a
	}
	A = c + 2
	if uint32(l4) < uint32(A) {
		g = c
		h = k
		goto a
	}
	if uint32(l4) <= uint32(c) {
		goto l
	}
	J = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3+c))) = uint8(J)
	r = c + 1
	if uint32(l4) <= uint32(r) {
		goto k
	}
	K = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3+r))) = uint8(K)
	s = A
	goto g
h:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	q = q + 2
	c = s
	j = L
	k = k + 1
	goto e
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, q, G, b, g, i, e, j, k, r, l, s, t, u, v, w int32
	var x, n, y, o, z, A, B, C, p, D, h, H, I, J, E, f int32
	var F, K, L int32
	var N, O, P, Q, R, S int64
	d = l2
	q = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	g = int32(uint32(d&65280) >> 8)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch e {
	case 0:
		h = e
		goto d
	case 1:
		o = q
		goto e
	default:
	}
	j = e
	k = q
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = int32(uint32(j) >> 1)
	l = r + k
	s = i + l<<4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t != d&255 {
		v = d
		w = t
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if g != u {
		v = g
		w = u
		goto a
	}
	n = l
g:
	y = j - r
	if 1 < uint32(y) {
		j = y
		k = n
		goto f
	}
	o = n
e:
	z = i + o<<4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A == d&255 {
		goto h
	}
	C = d
	p = A
i:
	D = C & 255
	if p == D {
		goto b
	}
	h = o + base.B2i32(uint32(p) < uint32(D))
d:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = N
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == e {
		goto j
	}
	E = i
k:
	f = E + h<<4
	if uint32(e) <= uint32(h) {
		goto c
	}
	F = (e - h) << 4
	if F == 0 {
		goto c
	}
	base.MemoryCopy(m, f+16, f, F)
c:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(d)
	O = *(*int64)(unsafe.Add(a, uint32(b)+2))
	*(*int64)(unsafe.Add(a, uint32(f)+2)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + 1
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(K)
l:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(d)
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2))
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = R
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	goto l
a:
	if uint32(v&255) < uint32(w) {
		goto m
	}
	x = l
n:
	n = x
	goto g
m:
	x = k
	goto n
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if g == B {
		goto b
	}
	C = g
	p = B
	goto i
j:
	m.StepsLeft = c - 1
	Fn11168(m, l1, 16, 4)
	a = m.M
	c = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = J
	goto k
}
func Fn523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, h, n, c, B, o, i, p, e, j, w, q, x, y, C, d int32
	var r, z, k, l, s, t, u, v, f, g int32
	_ = B
	A = m.G0
	h = A - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	B = base.B2i32(32 < uint32(c))
	if 32 < uint32(c) {
		goto d
	}
	o = c
e:
	if uint32(o) <= uint32(l2) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn197(m, 25336048, 65, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = h + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	f = u
	g = -2147483647
	goto a
d:
	o = n
	goto e
f:
	if 32 < uint32(c) {
		goto g
	}
	i = 32
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 33 <= uint32(l2) {
		goto i
	}
	w = -2147483647
	if uint32(c) < 33 {
		s = c
		t = w
		goto c
	}
	q = n << 1
	if q != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = n
	x = i << 1
	if base.B2i32(uint32(x) < 2147483647)&base.B2i32(0 <= i) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	y = 8
	C = m.G0
	d = C - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25311832
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h + y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+y) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, d+16, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = c
	goto h
c:
	f = s
	g = t
	goto a
l:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	s = q
	t = w
	goto c
m:
	if 2147483646 < uint32(e) {
		goto n
	}
	if 33 <= uint32(c) {
		goto o
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto p
	}
q:
	f = e
	g = 2
	goto a
i:
	if l2 == c {
		s = c
		t = -2147483647
		goto c
	}
	e = l2 << 1
	j = 0
	if j <= l2 {
		goto m
	}
	f = e
	g = j
	goto a
j:
	base.MemoryCopy(m, l1, p, q)
	goto k
n:
	f = e
	g = j
	goto a
p:
	l = c << 1
	if l == 0 {
		u = l
		v = k
		goto b
	}
	base.MemoryCopy(m, k, l1, l)
	u = l
	v = k
	goto b
o:
	r = i << 1
	if base.B2i32(i < 0)|base.B2i32(2147483647 <= uint32(r)) != 0 {
		f = r
		g = j
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn1064(m, p, e)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto q
	}
	u = r
	v = z
	goto b
}
func Fn730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, C, D, E, l, F, G, H, n, I, o, g, p int32
	var J, q, K, L, e, N, h, O, r, s, d, i, t, u, P, Q int32
	var R, S, T, v, f, w, x, U, j, y, V, k int32
	_, _ = E, N
	z = m.G0
	c = z - 32
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if A&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	E = Fn805(m, c+20, l2+28)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = 25946984
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[4]))))
	if G != -1 {
		goto e
	}
f:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	n = H - 1
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32((I-o)>>2) <= uint32(n) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(o+n<<2)))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn806(m, c+20)
	a = m.M
	b = m.StepsLeft
	p = c + 8
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if l4 != 0 {
		goto g
	}
	q = 28
h:
	K = *(*int32)(unsafe.Add(a, uint32(J+q)))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, p, g)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = int32(*(*int8)(unsafe.Add(a, uint32(c)+19)))
	N = base.B2i32(e < 0)
	if e < 0 {
		goto i
	}
	h = e
j:
	if h != 0 {
		goto k
	}
	j = l1
	y = e
l:
	if 0 <= base.I32_extend8_s(y) {
		k = j
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	k = j
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	k = D
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 8
	m.StepsLeft = b - 1
	Fn605(m, 25946984, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	q = 24
	goto h
i:
	h = L
	goto j
k:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e < 0 {
		goto m
	}
	r = p
n:
	s = h
	d = l1
	i = r
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto p
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = *(*int32)(unsafe.Add(a, uint32(d)+24))
	P = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if u != P {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, t)
	a = m.M
	b = m.StepsLeft
	if T != -1 {
		goto r
	}
	v = 0
s:
	f = v
c:
	w = 1
	x = s - w
	if x != 0 {
		s = x
		d = f
		i = i + w
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	j = f
	y = U
	goto l
m:
	r = O
	goto n
p:
	f = 0
	goto c
q:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q + 1
	f = d
	goto c
r:
	v = d
	goto s
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, D, E, F, o, G, H, I, p, J, q, f, r int32
	var K, s, L, N, e, O, g, P, t, d, h, u, i, j, Q, R int32
	var S, T, v, w, k, x, y, U, l, z, V, n int32
	_, _ = F, O
	A = m.G0
	c = A - 32
	m.G0 = c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if B&1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn805(m, c+20, l2+28)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = 25946992
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if H != -1 {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	p = I - 1
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32((J-q)>>2) <= uint32(p) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(q+p<<2)))
	if f == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn806(m, c+20)
	a = m.M
	b = m.StepsLeft
	r = c + 8
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if l4 != 0 {
		goto f
	}
	s = 28
g:
	L = *(*int32)(unsafe.Add(a, uint32(K+s)))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, r, f)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = int32(*(*int8)(unsafe.Add(a, uint32(c)+19)))
	O = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	g = e
i:
	if g != 0 {
		goto j
	}
	l = l1
	z = e
k:
	if 0 <= base.I32_extend8_s(z) {
		n = l
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	n = l
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	n = E
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 8
	m.StepsLeft = b - 1
	Fn605(m, 25946992, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto e
f:
	s = 24
	goto g
h:
	g = N
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e < 0 {
		goto l
	}
	t = r
m:
	d = l1
	h = t
	u = g << 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto o
	}
	k = 0
p:
	x = 4
	y = u - x
	if y != 0 {
		d = k
		h = h + x
		u = y
		goto n
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	l = k
	z = U
	goto k
l:
	t = P
	goto m
o:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if j == Q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j + 4
	v = i
r:
	if v != -1 {
		goto s
	}
	w = 0
t:
	k = w
	goto p
q:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	b = m.StepsLeft
	v = T
	goto r
s:
	w = d
	goto t
}
func Fn867(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var di, dj, aD, dk, D, dl, dm, aE, bW, dn, do, aF, aG, dp, dq, bX int32
	var dr, ds, aH, dt, E, du, dv, aI, bY, dw, dx, aJ, aK, dy, dz, bZ int32
	var b0, b1, b2, b3, ae, dA, dB, b4, aL, b5, dC, b6, dD, c, dE, dF int32
	var dG, dH, dI, dJ, b7, aM, e, dK, b8, F, dL, af, dM, aN, b9, dN int32
	var dO, dP, aO, ca, aP, f, dQ, cb, G, dR, ag, dS, aQ, cc, dT, dU int32
	var dV, aR, cd, aS, g, dW, ce, H, dX, ah, dY, aT, cf, dZ, d0, d1 int32
	var aU, cg, aV, h, d2, ch, I, d3, ai, d4, aW, ci, d5, d6, d7, aX int32
	var cj, aY, i, d8, ck, J, d9, aj, ea, aZ, cl, eb, ec, ed, a0, cm int32
	var a1, j, ee, cn, K, ef, ak, eg, a2, co, eh, ei, ej, a3, cp, a4 int32
	var k, ek, cq, L, el, al, em, a5, cr, en, eo, ep, a6, cs, a7, l int32
	var eq, ct, N, er, am, es, a8, cu, et, eu, ev, a9, cv, ba, n, ew int32
	var cw, O, ex, an, ey, bb, cx, ez, eA, eB, bc, cy, bd, o, eC, cz int32
	var P, eD, ao, eE, be, cA, eF, eG, eH, bf, cB, bg, p, eI, cC, Q int32
	var eJ, ap, eK, bh, cD, eL, eM, eN, bi, cE, bj, q, eO, cF, R, eP int32
	var aq, eQ, bk, cG, eR, eS, eT, bl, cH, bm, r, eU, cI, S, eV, ar int32
	var eW, bn, cJ, eX, eY, eZ, bo, cK, bp, s, e0, cL, T, e1, as, e2 int32
	var bq, cM, e3, e4, e5, br, cN, bs, t, e6, cO, U, e7, at, e8, bt int32
	var cP, e9, fa, fb, bu, cQ, bv, u, fc, cR, V, fd, au, fe, bw, cS int32
	var ff, fg, fh, bx, cT, by, v, fi, cU, W, fj, av, fk, bz, cV, fl int32
	var fm, fn, bA, cW, bB, w, fo, cX, X, fp, aw, fq, bC, cY, fr, fs int32
	var ft, bD, cZ, bE, x, fu, c0, Y, fv, ax, fw, bF, c1, fx, fy, fz int32
	var bG, c2, bH, y, fA, c3, Z, fB, ay, fC, bI, c4, fD, fE, fF, bJ int32
	var c5, bK, z, fG, c6, aa, fH, az, fI, bL, c7, fJ, fK, fL, bM, c8 int32
	var bN, A, fM, c9, ab, fN, aA, fO, bO, da, fP, fQ, fR, bP, db, bQ int32
	var B, fS, dc, ac, fT, aB, fU, bR, dd, fV, fW, fX, bS, de, bT, C int32
	var fY, df, ad, fZ, aC, f0, bU, dg, f1, f2, f3, bV, f4, dh, f5, d int32
	var f6, f7, f8, f9, ga, gb, gc int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = do, dx, dA, dL, dR, dX, d3, d9, ef, el, er, ex, eD, eJ, eP, eV
	_, _, _, _, _, _, _, _, _, _, _ = e1, e7, fd, fj, fp, fv, fB, fH, fN, fT, fZ
	di = base.AtomicLoad32_8u(m, int32(25947028), int32(0))
	if di&1 != 0 {
		goto a
	}
	dj = 25947028
	aD = 0
	dk = m.G0
	D = dk - 32
	m.G0 = D
	dl = base.AtomicLoad32_8u(m, dj, aD)
	if dl == aD {
		goto d
	}
	bX = aD
e:
	m.G0 = D + 32
	if bX == 0 {
		goto a
	}
	dr = base.AtomicLoad32_8u(m, int32(25948096), int32(0))
	if dr&1 != 0 {
		goto b
	}
	ds = 25948096
	aH = 0
	dt = m.G0
	E = dt - 32
	m.G0 = E
	du = base.AtomicLoad32_8u(m, ds, aH)
	if du == aH {
		goto f
	}
	bZ = aH
g:
	m.G0 = E + 32
	if bZ == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, _consts[10]))
	if b0 == 0 {
		goto h
	}
	b2 = b0
i:
	b3 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b3 == 32 {
		goto j
	}
	b4 = b2
	aL = b3
k:
	*(*int32)(unsafe.Add(a, _consts[11])) = aL + 1
	b5 = b4 + aL<<2
	*(*int32)(unsafe.Add(a, uint32(b5+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(b5+4))) = 192
l:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	dC = 25948096
	b6 = 0
	dD = m.G0
	c = dD - 48
	m.G0 = c
	dE = 1
	base.AtomicStore32_8(m, dC, b6, dE)
	m.StepsLeft = b - 1
	dF = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dF == b6 {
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
	gc = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b
	return gc
n:
	*(*int32)(unsafe.Add(a, uint32(D))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, D)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, D+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	dm = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dm != 0 {
		goto o
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if aE&2 != 0 {
		goto p
	}
	aG = aE
q:
	if aG != 1 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	dq = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		goto n
	}
	bX = base.B2i32(aG != 1)
	goto e
p:
	bW = aE
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = bW | 4
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(dn)
	m.StepsLeft = b - 1
	do = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if aF&2 != 0 {
		bW = aF
		goto t
	}
	aG = aF
	goto q
r:
	dp = 2
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(dp)
	goto s
b:
	b7 = 25947808
	aM = 25349040
	m.StepsLeft = b - 1
	e = Fn1025(m, aM)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, _consts[12]))
	b8 = 1
	F = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	dL = base.B2i32(F < 0)
	if F < 0 {
		goto u
	}
	af = b8
v:
	if uint32(e) <= uint32(af) {
		goto w
	}
	dP = *(*int32)(unsafe.Add(a, _consts[14]))
	if F < 0 {
		goto x
	}
	aO = F
y:
	m.StepsLeft = b - 1
	Fn620(m, b7, af, e-af, aO, 0, aO, e, aM)
	a = m.M
	b = m.StepsLeft
z:
	ca = 25947820
	aP = 25349072
	m.StepsLeft = b - 1
	f = Fn1025(m, aP)
	a = m.M
	b = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, _consts[15]))
	cb = 1
	G = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	dR = base.B2i32(G < 0)
	if G < 0 {
		goto A
	}
	ag = cb
B:
	if uint32(f) <= uint32(ag) {
		goto C
	}
	dV = *(*int32)(unsafe.Add(a, _consts[17]))
	if G < 0 {
		goto D
	}
	aR = G
E:
	m.StepsLeft = b - 1
	Fn620(m, ca, ag, f-ag, aR, 0, aR, f, aP)
	a = m.M
	b = m.StepsLeft
F:
	cd = 25947832
	aS = 25349108
	m.StepsLeft = b - 1
	g = Fn1025(m, aS)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, _consts[18]))
	ce = 1
	H = int32(*(*int8)(unsafe.Add(a, _consts[19])))
	dX = base.B2i32(H < 0)
	if H < 0 {
		goto G
	}
	ah = ce
H:
	if uint32(g) <= uint32(ah) {
		goto I
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[20]))
	if H < 0 {
		goto J
	}
	aU = H
K:
	m.StepsLeft = b - 1
	Fn620(m, cd, ah, g-ah, aU, 0, aU, g, aS)
	a = m.M
	b = m.StepsLeft
L:
	cg = 25947844
	aV = 25349132
	m.StepsLeft = b - 1
	h = Fn1025(m, aV)
	a = m.M
	b = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, _consts[21]))
	ch = 1
	I = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	d3 = base.B2i32(I < 0)
	if I < 0 {
		goto M
	}
	ai = ch
N:
	if uint32(h) <= uint32(ai) {
		goto O
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[23]))
	if I < 0 {
		goto P
	}
	aX = I
Q:
	m.StepsLeft = b - 1
	Fn620(m, cg, ai, h-ai, aX, 0, aX, h, aV)
	a = m.M
	b = m.StepsLeft
R:
	cj = 25947856
	aY = 25349156
	m.StepsLeft = b - 1
	i = Fn1025(m, aY)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, _consts[24]))
	ck = 1
	J = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	d9 = base.B2i32(J < 0)
	if J < 0 {
		goto S
	}
	aj = ck
T:
	if uint32(i) <= uint32(aj) {
		goto U
	}
	ed = *(*int32)(unsafe.Add(a, _consts[26]))
	if J < 0 {
		goto V
	}
	a0 = J
W:
	m.StepsLeft = b - 1
	Fn620(m, cj, aj, i-aj, a0, 0, a0, i, aY)
	a = m.M
	b = m.StepsLeft
X:
	cm = 25947868
	a1 = 25349172
	m.StepsLeft = b - 1
	j = Fn1025(m, a1)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, _consts[27]))
	cn = 1
	K = int32(*(*int8)(unsafe.Add(a, _consts[28])))
	ef = base.B2i32(K < 0)
	if K < 0 {
		goto Y
	}
	ak = cn
Z:
	if uint32(j) <= uint32(ak) {
		goto aa
	}
	ej = *(*int32)(unsafe.Add(a, _consts[29]))
	if K < 0 {
		goto ab
	}
	a3 = K
ac:
	m.StepsLeft = b - 1
	Fn620(m, cm, ak, j-ak, a3, 0, a3, j, a1)
	a = m.M
	b = m.StepsLeft
ad:
	cp = 25947880
	a4 = 25349192
	m.StepsLeft = b - 1
	k = Fn1025(m, a4)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, _consts[30]))
	cq = 1
	L = int32(*(*int8)(unsafe.Add(a, _consts[31])))
	el = base.B2i32(L < 0)
	if L < 0 {
		goto ae
	}
	al = cq
af:
	if uint32(k) <= uint32(al) {
		goto ag
	}
	ep = *(*int32)(unsafe.Add(a, _consts[32]))
	if L < 0 {
		goto ah
	}
	a6 = L
ai:
	m.StepsLeft = b - 1
	Fn620(m, cp, al, k-al, a6, 0, a6, k, a4)
	a = m.M
	b = m.StepsLeft
aj:
	cs = 25947892
	a7 = 25349212
	m.StepsLeft = b - 1
	l = Fn1025(m, a7)
	a = m.M
	b = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, _consts[33]))
	ct = 1
	N = int32(*(*int8)(unsafe.Add(a, _consts[34])))
	er = base.B2i32(N < 0)
	if N < 0 {
		goto ak
	}
	am = ct
al:
	if uint32(l) <= uint32(am) {
		goto am
	}
	ev = *(*int32)(unsafe.Add(a, _consts[35]))
	if N < 0 {
		goto an
	}
	a9 = N
ao:
	m.StepsLeft = b - 1
	Fn620(m, cs, am, l-am, a9, 0, a9, l, a7)
	a = m.M
	b = m.StepsLeft
ap:
	cv = 25947904
	ba = 25349240
	m.StepsLeft = b - 1
	n = Fn1025(m, ba)
	a = m.M
	b = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, _consts[36]))
	cw = 1
	O = int32(*(*int8)(unsafe.Add(a, _consts[37])))
	ex = base.B2i32(O < 0)
	if O < 0 {
		goto aq
	}
	an = cw
ar:
	if uint32(n) <= uint32(an) {
		goto as
	}
	eB = *(*int32)(unsafe.Add(a, _consts[38]))
	if O < 0 {
		goto at
	}
	bc = O
au:
	m.StepsLeft = b - 1
	Fn620(m, cv, an, n-an, bc, 0, bc, n, ba)
	a = m.M
	b = m.StepsLeft
av:
	cy = 25947916
	bd = 25349280
	m.StepsLeft = b - 1
	o = Fn1025(m, bd)
	a = m.M
	b = m.StepsLeft
	eC = *(*int32)(unsafe.Add(a, _consts[39]))
	cz = 1
	P = int32(*(*int8)(unsafe.Add(a, _consts[40])))
	eD = base.B2i32(P < 0)
	if P < 0 {
		goto aw
	}
	ao = cz
ax:
	if uint32(o) <= uint32(ao) {
		goto ay
	}
	eH = *(*int32)(unsafe.Add(a, _consts[41]))
	if P < 0 {
		goto az
	}
	bf = P
aA:
	m.StepsLeft = b - 1
	Fn620(m, cy, ao, o-ao, bf, 0, bf, o, bd)
	a = m.M
	b = m.StepsLeft
aB:
	cB = 25947928
	bg = 25349312
	m.StepsLeft = b - 1
	p = Fn1025(m, bg)
	a = m.M
	b = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, _consts[42]))
	cC = 1
	Q = int32(*(*int8)(unsafe.Add(a, _consts[43])))
	eJ = base.B2i32(Q < 0)
	if Q < 0 {
		goto aC
	}
	ap = cC
aD:
	if uint32(p) <= uint32(ap) {
		goto aE
	}
	eN = *(*int32)(unsafe.Add(a, _consts[44]))
	if Q < 0 {
		goto aF
	}
	bi = Q
aG:
	m.StepsLeft = b - 1
	Fn620(m, cB, ap, p-ap, bi, 0, bi, p, bg)
	a = m.M
	b = m.StepsLeft
aH:
	cE = 25947940
	bj = 25349348
	m.StepsLeft = b - 1
	q = Fn1025(m, bj)
	a = m.M
	b = m.StepsLeft
	eO = *(*int32)(unsafe.Add(a, _consts[45]))
	cF = 1
	R = int32(*(*int8)(unsafe.Add(a, _consts[46])))
	eP = base.B2i32(R < 0)
	if R < 0 {
		goto aI
	}
	aq = cF
aJ:
	if uint32(q) <= uint32(aq) {
		goto aK
	}
	eT = *(*int32)(unsafe.Add(a, _consts[47]))
	if R < 0 {
		goto aL
	}
	bl = R
aM:
	m.StepsLeft = b - 1
	Fn620(m, cE, aq, q-aq, bl, 0, bl, q, bj)
	a = m.M
	b = m.StepsLeft
aN:
	cH = 25947952
	bm = 25349384
	m.StepsLeft = b - 1
	r = Fn1025(m, bm)
	a = m.M
	b = m.StepsLeft
	eU = *(*int32)(unsafe.Add(a, _consts[48]))
	cI = 1
	S = int32(*(*int8)(unsafe.Add(a, _consts[49])))
	eV = base.B2i32(S < 0)
	if S < 0 {
		goto aO
	}
	ar = cI
aP:
	if uint32(r) <= uint32(ar) {
		goto aQ
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[50]))
	if S < 0 {
		goto aR
	}
	bo = S
aS:
	m.StepsLeft = b - 1
	Fn620(m, cH, ar, r-ar, bo, 0, bo, r, bm)
	a = m.M
	b = m.StepsLeft
aT:
	cK = 25947964
	bp = 25349400
	m.StepsLeft = b - 1
	s = Fn1025(m, bp)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, _consts[51]))
	cL = 1
	T = int32(*(*int8)(unsafe.Add(a, _consts[52])))
	e1 = base.B2i32(T < 0)
	if T < 0 {
		goto aU
	}
	as = cL
aV:
	if uint32(s) <= uint32(as) {
		goto aW
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[53]))
	if T < 0 {
		goto aX
	}
	br = T
aY:
	m.StepsLeft = b - 1
	Fn620(m, cK, as, s-as, br, 0, br, s, bp)
	a = m.M
	b = m.StepsLeft
aZ:
	cN = 25947976
	bs = 25349416
	m.StepsLeft = b - 1
	t = Fn1025(m, bs)
	a = m.M
	b = m.StepsLeft
	e6 = *(*int32)(unsafe.Add(a, _consts[54]))
	cO = 1
	U = int32(*(*int8)(unsafe.Add(a, _consts[55])))
	e7 = base.B2i32(U < 0)
	if U < 0 {
		goto a0
	}
	at = cO
a1:
	if uint32(t) <= uint32(at) {
		goto a2
	}
	fb = *(*int32)(unsafe.Add(a, _consts[56]))
	if U < 0 {
		goto a3
	}
	bu = U
a4:
	m.StepsLeft = b - 1
	Fn620(m, cN, at, t-at, bu, 0, bu, t, bs)
	a = m.M
	b = m.StepsLeft
a5:
	cQ = 25947988
	bv = 25349432
	m.StepsLeft = b - 1
	u = Fn1025(m, bv)
	a = m.M
	b = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, _consts[57]))
	cR = 1
	V = int32(*(*int8)(unsafe.Add(a, _consts[58])))
	fd = base.B2i32(V < 0)
	if V < 0 {
		goto a6
	}
	au = cR
a7:
	if uint32(u) <= uint32(au) {
		goto a8
	}
	fh = *(*int32)(unsafe.Add(a, _consts[59]))
	if V < 0 {
		goto a9
	}
	bx = V
ba:
	m.StepsLeft = b - 1
	Fn620(m, cQ, au, u-au, bx, 0, bx, u, bv)
	a = m.M
	b = m.StepsLeft
bb:
	cT = 25948000
	by = 25349156
	m.StepsLeft = b - 1
	v = Fn1025(m, by)
	a = m.M
	b = m.StepsLeft
	fi = *(*int32)(unsafe.Add(a, _consts[60]))
	cU = 1
	W = int32(*(*int8)(unsafe.Add(a, _consts[61])))
	fj = base.B2i32(W < 0)
	if W < 0 {
		goto bc
	}
	av = cU
bd:
	if uint32(v) <= uint32(av) {
		goto be
	}
	fn = *(*int32)(unsafe.Add(a, _consts[62]))
	if W < 0 {
		goto bf
	}
	bA = W
bg:
	m.StepsLeft = b - 1
	Fn620(m, cT, av, v-av, bA, 0, bA, v, by)
	a = m.M
	b = m.StepsLeft
bh:
	cW = 25948012
	bB = 25349448
	m.StepsLeft = b - 1
	w = Fn1025(m, bB)
	a = m.M
	b = m.StepsLeft
	fo = *(*int32)(unsafe.Add(a, _consts[63]))
	cX = 1
	X = int32(*(*int8)(unsafe.Add(a, _consts[64])))
	fp = base.B2i32(X < 0)
	if X < 0 {
		goto bi
	}
	aw = cX
bj:
	if uint32(w) <= uint32(aw) {
		goto bk
	}
	ft = *(*int32)(unsafe.Add(a, _consts[65]))
	if X < 0 {
		goto bl
	}
	bD = X
bm:
	m.StepsLeft = b - 1
	Fn620(m, cW, aw, w-aw, bD, 0, bD, w, bB)
	a = m.M
	b = m.StepsLeft
bn:
	cZ = 25948024
	bE = 25349464
	m.StepsLeft = b - 1
	x = Fn1025(m, bE)
	a = m.M
	b = m.StepsLeft
	fu = *(*int32)(unsafe.Add(a, _consts[66]))
	c0 = 1
	Y = int32(*(*int8)(unsafe.Add(a, _consts[67])))
	fv = base.B2i32(Y < 0)
	if Y < 0 {
		goto bo
	}
	ax = c0
bp:
	if uint32(x) <= uint32(ax) {
		goto bq
	}
	fz = *(*int32)(unsafe.Add(a, _consts[68]))
	if Y < 0 {
		goto br
	}
	bG = Y
bs:
	m.StepsLeft = b - 1
	Fn620(m, cZ, ax, x-ax, bG, 0, bG, x, bE)
	a = m.M
	b = m.StepsLeft
bt:
	c2 = 25948036
	bH = 25349480
	m.StepsLeft = b - 1
	y = Fn1025(m, bH)
	a = m.M
	b = m.StepsLeft
	fA = *(*int32)(unsafe.Add(a, _consts[69]))
	c3 = 1
	Z = int32(*(*int8)(unsafe.Add(a, _consts[70])))
	fB = base.B2i32(Z < 0)
	if Z < 0 {
		goto bu
	}
	ay = c3
bv:
	if uint32(y) <= uint32(ay) {
		goto bw
	}
	fF = *(*int32)(unsafe.Add(a, _consts[71]))
	if Z < 0 {
		goto bx
	}
	bJ = Z
by:
	m.StepsLeft = b - 1
	Fn620(m, c2, ay, y-ay, bJ, 0, bJ, y, bH)
	a = m.M
	b = m.StepsLeft
bz:
	c5 = 25948048
	bK = 25349496
	m.StepsLeft = b - 1
	z = Fn1025(m, bK)
	a = m.M
	b = m.StepsLeft
	fG = *(*int32)(unsafe.Add(a, _consts[72]))
	c6 = 1
	aa = int32(*(*int8)(unsafe.Add(a, _consts[73])))
	fH = base.B2i32(aa < 0)
	if aa < 0 {
		goto bA
	}
	az = c6
bB:
	if uint32(z) <= uint32(az) {
		goto bC
	}
	fL = *(*int32)(unsafe.Add(a, _consts[74]))
	if aa < 0 {
		goto bD
	}
	bM = aa
bE:
	m.StepsLeft = b - 1
	Fn620(m, c5, az, z-az, bM, 0, bM, z, bK)
	a = m.M
	b = m.StepsLeft
bF:
	c8 = 25948060
	bN = 25349512
	m.StepsLeft = b - 1
	A = Fn1025(m, bN)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, _consts[75]))
	c9 = 1
	ab = int32(*(*int8)(unsafe.Add(a, _consts[76])))
	fN = base.B2i32(ab < 0)
	if ab < 0 {
		goto bG
	}
	aA = c9
bH:
	if uint32(A) <= uint32(aA) {
		goto bI
	}
	fR = *(*int32)(unsafe.Add(a, _consts[77]))
	if ab < 0 {
		goto bJ
	}
	bP = ab
bK:
	m.StepsLeft = b - 1
	Fn620(m, c8, aA, A-aA, bP, 0, bP, A, bN)
	a = m.M
	b = m.StepsLeft
bL:
	db = 25948072
	bQ = 25349528
	m.StepsLeft = b - 1
	B = Fn1025(m, bQ)
	a = m.M
	b = m.StepsLeft
	fS = *(*int32)(unsafe.Add(a, _consts[78]))
	dc = 1
	ac = int32(*(*int8)(unsafe.Add(a, _consts[79])))
	fT = base.B2i32(ac < 0)
	if ac < 0 {
		goto bM
	}
	aB = dc
bN:
	if uint32(B) <= uint32(aB) {
		goto bO
	}
	fX = *(*int32)(unsafe.Add(a, _consts[80]))
	if ac < 0 {
		goto bP
	}
	bS = ac
bQ:
	m.StepsLeft = b - 1
	Fn620(m, db, aB, B-aB, bS, 0, bS, B, bQ)
	a = m.M
	b = m.StepsLeft
bR:
	de = 25948084
	bT = 25349544
	m.StepsLeft = b - 1
	C = Fn1025(m, bT)
	a = m.M
	b = m.StepsLeft
	fY = *(*int32)(unsafe.Add(a, _consts[81]))
	df = 1
	ad = int32(*(*int8)(unsafe.Add(a, _consts[82])))
	fZ = base.B2i32(ad < 0)
	if ad < 0 {
		goto bS
	}
	aC = df
bT:
	if uint32(C) <= uint32(aC) {
		goto bU
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[83]))
	if ad < 0 {
		goto bV
	}
	bV = ad
bW:
	m.StepsLeft = b - 1
	Fn620(m, de, aC, C-aC, bV, 0, bV, C, bT)
	a = m.M
	b = m.StepsLeft
bX:
	*(*int32)(unsafe.Add(a, _consts[8])) = 25947808
	f4 = 25947028
	dh = 0
	f5 = m.G0
	d = f5 - 48
	m.G0 = d
	f6 = 1
	base.AtomicStore32_8(m, f4, dh, f6)
	m.StepsLeft = b - 1
	f7 = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if f7 == dh {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(E))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, E)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, E+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	dv = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dv != 0 {
		goto b0
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if aI&2 != 0 {
		goto b1
	}
	aK = aI
b2:
	if aK != 1 {
		goto b3
	}
b4:
	m.StepsLeft = b - 1
	dz = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dz != 0 {
		goto bZ
	}
	bZ = base.B2i32(aK != 1)
	goto g
b1:
	bY = aI
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = bY | 4
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(dw)
	m.StepsLeft = b - 1
	dx = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if aJ&2 != 0 {
		bY = aJ
		goto b5
	}
	aK = aJ
	goto b2
b3:
	dy = 2
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(dy)
	goto b4
h:
	b1 = 25948596
	*(*int32)(unsafe.Add(a, _consts[10])) = b1
	b2 = b1
	goto i
j:
	m.StepsLeft = b - 1
	ae = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto l
	}
	dA = 25948588
	dB = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ae))) = dB
	*(*int32)(unsafe.Add(a, _consts[10])) = ae
	b4 = ae
	aL = 0
	goto k
b6:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, c+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	dH = 1
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(dH)
	m.StepsLeft = b - 1
	dI = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		goto b7
	}
	if dG&4 != 0 {
		goto b8
	}
b9:
	m.G0 = c + 48
	goto b
b8:
	m.StepsLeft = b - 1
	dJ = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if dJ != 0 {
		goto b6
	}
	goto b9
u:
	af = dK&2147483647 - b8
	goto v
w:
	dM = *(*int32)(unsafe.Add(a, _consts[85]))
	if F < 0 {
		goto ca
	}
	aN = b7
cb:
	b9 = e << 2
	if b9 != 0 {
		goto cc
	}
cd:
	dN = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	if dN < 0 {
		goto ce
	}
	dO = e & 127
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(dO)
cf:
	*(*int32)(unsafe.Add(a, uint32(aN+e<<2))) = 0
	goto z
ca:
	aN = dM
	goto cb
cc:
	base.MemoryCopy(m, aN, aM, b9)
	goto cd
ce:
	*(*int32)(unsafe.Add(a, _consts[14])) = e
	goto cf
x:
	aO = dP
	goto y
A:
	ag = dQ&2147483647 - cb
	goto B
C:
	dS = *(*int32)(unsafe.Add(a, _consts[86]))
	if G < 0 {
		goto cg
	}
	aQ = ca
ch:
	cc = f << 2
	if cc != 0 {
		goto ci
	}
cj:
	dT = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	if dT < 0 {
		goto ck
	}
	dU = f & 127
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(dU)
cl:
	*(*int32)(unsafe.Add(a, uint32(aQ+f<<2))) = 0
	goto F
cg:
	aQ = dS
	goto ch
ci:
	base.MemoryCopy(m, aQ, aP, cc)
	goto cj
ck:
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	goto cl
D:
	aR = dV
	goto E
G:
	ah = dW&2147483647 - ce
	goto H
I:
	dY = *(*int32)(unsafe.Add(a, _consts[87]))
	if H < 0 {
		goto cm
	}
	aT = cd
cn:
	cf = g << 2
	if cf != 0 {
		goto co
	}
cp:
	dZ = int32(*(*int8)(unsafe.Add(a, _consts[19])))
	if dZ < 0 {
		goto cq
	}
	d0 = g & 127
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(d0)
cr:
	*(*int32)(unsafe.Add(a, uint32(aT+g<<2))) = 0
	goto L
cm:
	aT = dY
	goto cn
co:
	base.MemoryCopy(m, aT, aS, cf)
	goto cp
cq:
	*(*int32)(unsafe.Add(a, _consts[20])) = g
	goto cr
J:
	aU = d1
	goto K
M:
	ai = d2&2147483647 - ch
	goto N
O:
	d4 = *(*int32)(unsafe.Add(a, _consts[88]))
	if I < 0 {
		goto cs
	}
	aW = cg
ct:
	ci = h << 2
	if ci != 0 {
		goto cu
	}
cv:
	d5 = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	if d5 < 0 {
		goto cw
	}
	d6 = h & 127
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(d6)
cx:
	*(*int32)(unsafe.Add(a, uint32(aW+h<<2))) = 0
	goto R
cs:
	aW = d4
	goto ct
cu:
	base.MemoryCopy(m, aW, aV, ci)
	goto cv
cw:
	*(*int32)(unsafe.Add(a, _consts[23])) = h
	goto cx
P:
	aX = d7
	goto Q
S:
	aj = d8&2147483647 - ck
	goto T
U:
	ea = *(*int32)(unsafe.Add(a, _consts[89]))
	if J < 0 {
		goto cy
	}
	aZ = cj
cz:
	cl = i << 2
	if cl != 0 {
		goto cA
	}
cB:
	eb = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	if eb < 0 {
		goto cC
	}
	ec = i & 127
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(ec)
cD:
	*(*int32)(unsafe.Add(a, uint32(aZ+i<<2))) = 0
	goto X
cy:
	aZ = ea
	goto cz
cA:
	base.MemoryCopy(m, aZ, aY, cl)
	goto cB
cC:
	*(*int32)(unsafe.Add(a, _consts[26])) = i
	goto cD
V:
	a0 = ed
	goto W
Y:
	ak = ee&2147483647 - cn
	goto Z
aa:
	eg = *(*int32)(unsafe.Add(a, _consts[90]))
	if K < 0 {
		goto cE
	}
	a2 = cm
cF:
	co = j << 2
	if co != 0 {
		goto cG
	}
cH:
	eh = int32(*(*int8)(unsafe.Add(a, _consts[28])))
	if eh < 0 {
		goto cI
	}
	ei = j & 127
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(ei)
cJ:
	*(*int32)(unsafe.Add(a, uint32(a2+j<<2))) = 0
	goto ad
cE:
	a2 = eg
	goto cF
cG:
	base.MemoryCopy(m, a2, a1, co)
	goto cH
cI:
	*(*int32)(unsafe.Add(a, _consts[29])) = j
	goto cJ
ab:
	a3 = ej
	goto ac
ae:
	al = ek&2147483647 - cq
	goto af
ag:
	em = *(*int32)(unsafe.Add(a, _consts[91]))
	if L < 0 {
		goto cK
	}
	a5 = cp
cL:
	cr = k << 2
	if cr != 0 {
		goto cM
	}
cN:
	en = int32(*(*int8)(unsafe.Add(a, _consts[31])))
	if en < 0 {
		goto cO
	}
	eo = k & 127
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(eo)
cP:
	*(*int32)(unsafe.Add(a, uint32(a5+k<<2))) = 0
	goto aj
cK:
	a5 = em
	goto cL
cM:
	base.MemoryCopy(m, a5, a4, cr)
	goto cN
cO:
	*(*int32)(unsafe.Add(a, _consts[32])) = k
	goto cP
ah:
	a6 = ep
	goto ai
ak:
	am = eq&2147483647 - ct
	goto al
am:
	es = *(*int32)(unsafe.Add(a, _consts[92]))
	if N < 0 {
		goto cQ
	}
	a8 = cs
cR:
	cu = l << 2
	if cu != 0 {
		goto cS
	}
cT:
	et = int32(*(*int8)(unsafe.Add(a, _consts[34])))
	if et < 0 {
		goto cU
	}
	eu = l & 127
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(eu)
cV:
	*(*int32)(unsafe.Add(a, uint32(a8+l<<2))) = 0
	goto ap
cQ:
	a8 = es
	goto cR
cS:
	base.MemoryCopy(m, a8, a7, cu)
	goto cT
cU:
	*(*int32)(unsafe.Add(a, _consts[35])) = l
	goto cV
an:
	a9 = ev
	goto ao
aq:
	an = ew&2147483647 - cw
	goto ar
as:
	ey = *(*int32)(unsafe.Add(a, _consts[93]))
	if O < 0 {
		goto cW
	}
	bb = cv
cX:
	cx = n << 2
	if cx != 0 {
		goto cY
	}
cZ:
	ez = int32(*(*int8)(unsafe.Add(a, _consts[37])))
	if ez < 0 {
		goto c0
	}
	eA = n & 127
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(eA)
c1:
	*(*int32)(unsafe.Add(a, uint32(bb+n<<2))) = 0
	goto av
cW:
	bb = ey
	goto cX
cY:
	base.MemoryCopy(m, bb, ba, cx)
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, _consts[38])) = n
	goto c1
at:
	bc = eB
	goto au
aw:
	ao = eC&2147483647 - cz
	goto ax
ay:
	eE = *(*int32)(unsafe.Add(a, _consts[94]))
	if P < 0 {
		goto c2
	}
	be = cy
c3:
	cA = o << 2
	if cA != 0 {
		goto c4
	}
c5:
	eF = int32(*(*int8)(unsafe.Add(a, _consts[40])))
	if eF < 0 {
		goto c6
	}
	eG = o & 127
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(eG)
c7:
	*(*int32)(unsafe.Add(a, uint32(be+o<<2))) = 0
	goto aB
c2:
	be = eE
	goto c3
c4:
	base.MemoryCopy(m, be, bd, cA)
	goto c5
c6:
	*(*int32)(unsafe.Add(a, _consts[41])) = o
	goto c7
az:
	bf = eH
	goto aA
aC:
	ap = eI&2147483647 - cC
	goto aD
aE:
	eK = *(*int32)(unsafe.Add(a, _consts[95]))
	if Q < 0 {
		goto c8
	}
	bh = cB
c9:
	cD = p << 2
	if cD != 0 {
		goto da
	}
db:
	eL = int32(*(*int8)(unsafe.Add(a, _consts[43])))
	if eL < 0 {
		goto dc
	}
	eM = p & 127
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(eM)
dd:
	*(*int32)(unsafe.Add(a, uint32(bh+p<<2))) = 0
	goto aH
c8:
	bh = eK
	goto c9
da:
	base.MemoryCopy(m, bh, bg, cD)
	goto db
dc:
	*(*int32)(unsafe.Add(a, _consts[44])) = p
	goto dd
aF:
	bi = eN
	goto aG
aI:
	aq = eO&2147483647 - cF
	goto aJ
aK:
	eQ = *(*int32)(unsafe.Add(a, _consts[96]))
	if R < 0 {
		goto de
	}
	bk = cE
df:
	cG = q << 2
	if cG != 0 {
		goto dg
	}
dh:
	eR = int32(*(*int8)(unsafe.Add(a, _consts[46])))
	if eR < 0 {
		goto di
	}
	eS = q & 127
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(eS)
dj:
	*(*int32)(unsafe.Add(a, uint32(bk+q<<2))) = 0
	goto aN
de:
	bk = eQ
	goto df
dg:
	base.MemoryCopy(m, bk, bj, cG)
	goto dh
di:
	*(*int32)(unsafe.Add(a, _consts[47])) = q
	goto dj
aL:
	bl = eT
	goto aM
aO:
	ar = eU&2147483647 - cI
	goto aP
aQ:
	eW = *(*int32)(unsafe.Add(a, _consts[97]))
	if S < 0 {
		goto dk
	}
	bn = cH
dl:
	cJ = r << 2
	if cJ != 0 {
		goto dm
	}
dn:
	eX = int32(*(*int8)(unsafe.Add(a, _consts[49])))
	if eX < 0 {
		goto do
	}
	eY = r & 127
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(eY)
dp:
	*(*int32)(unsafe.Add(a, uint32(bn+r<<2))) = 0
	goto aT
dk:
	bn = eW
	goto dl
dm:
	base.MemoryCopy(m, bn, bm, cJ)
	goto dn
do:
	*(*int32)(unsafe.Add(a, _consts[50])) = r
	goto dp
aR:
	bo = eZ
	goto aS
aU:
	as = e0&2147483647 - cL
	goto aV
aW:
	e2 = *(*int32)(unsafe.Add(a, _consts[98]))
	if T < 0 {
		goto dq
	}
	bq = cK
dr:
	cM = s << 2
	if cM != 0 {
		goto ds
	}
dt:
	e3 = int32(*(*int8)(unsafe.Add(a, _consts[52])))
	if e3 < 0 {
		goto du
	}
	e4 = s & 127
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(e4)
dv:
	*(*int32)(unsafe.Add(a, uint32(bq+s<<2))) = 0
	goto aZ
dq:
	bq = e2
	goto dr
ds:
	base.MemoryCopy(m, bq, bp, cM)
	goto dt
du:
	*(*int32)(unsafe.Add(a, _consts[53])) = s
	goto dv
aX:
	br = e5
	goto aY
a0:
	at = e6&2147483647 - cO
	goto a1
a2:
	e8 = *(*int32)(unsafe.Add(a, _consts[99]))
	if U < 0 {
		goto dw
	}
	bt = cN
dx:
	cP = t << 2
	if cP != 0 {
		goto dy
	}
dz:
	e9 = int32(*(*int8)(unsafe.Add(a, _consts[55])))
	if e9 < 0 {
		goto dA
	}
	fa = t & 127
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(fa)
dB:
	*(*int32)(unsafe.Add(a, uint32(bt+t<<2))) = 0
	goto a5
dw:
	bt = e8
	goto dx
dy:
	base.MemoryCopy(m, bt, bs, cP)
	goto dz
dA:
	*(*int32)(unsafe.Add(a, _consts[56])) = t
	goto dB
a3:
	bu = fb
	goto a4
a6:
	au = fc&2147483647 - cR
	goto a7
a8:
	fe = *(*int32)(unsafe.Add(a, _consts[100]))
	if V < 0 {
		goto dC
	}
	bw = cQ
dD:
	cS = u << 2
	if cS != 0 {
		goto dE
	}
dF:
	ff = int32(*(*int8)(unsafe.Add(a, _consts[58])))
	if ff < 0 {
		goto dG
	}
	fg = u & 127
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(fg)
dH:
	*(*int32)(unsafe.Add(a, uint32(bw+u<<2))) = 0
	goto bb
dC:
	bw = fe
	goto dD
dE:
	base.MemoryCopy(m, bw, bv, cS)
	goto dF
dG:
	*(*int32)(unsafe.Add(a, _consts[59])) = u
	goto dH
a9:
	bx = fh
	goto ba
bc:
	av = fi&2147483647 - cU
	goto bd
be:
	fk = *(*int32)(unsafe.Add(a, _consts[101]))
	if W < 0 {
		goto dI
	}
	bz = cT
dJ:
	cV = v << 2
	if cV != 0 {
		goto dK
	}
dL:
	fl = int32(*(*int8)(unsafe.Add(a, _consts[61])))
	if fl < 0 {
		goto dM
	}
	fm = v & 127
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(fm)
dN:
	*(*int32)(unsafe.Add(a, uint32(bz+v<<2))) = 0
	goto bh
dI:
	bz = fk
	goto dJ
dK:
	base.MemoryCopy(m, bz, by, cV)
	goto dL
dM:
	*(*int32)(unsafe.Add(a, _consts[62])) = v
	goto dN
bf:
	bA = fn
	goto bg
bi:
	aw = fo&2147483647 - cX
	goto bj
bk:
	fq = *(*int32)(unsafe.Add(a, _consts[102]))
	if X < 0 {
		goto dO
	}
	bC = cW
dP:
	cY = w << 2
	if cY != 0 {
		goto dQ
	}
dR:
	fr = int32(*(*int8)(unsafe.Add(a, _consts[64])))
	if fr < 0 {
		goto dS
	}
	fs = w & 127
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(fs)
dT:
	*(*int32)(unsafe.Add(a, uint32(bC+w<<2))) = 0
	goto bn
dO:
	bC = fq
	goto dP
dQ:
	base.MemoryCopy(m, bC, bB, cY)
	goto dR
dS:
	*(*int32)(unsafe.Add(a, _consts[65])) = w
	goto dT
bl:
	bD = ft
	goto bm
bo:
	ax = fu&2147483647 - c0
	goto bp
bq:
	fw = *(*int32)(unsafe.Add(a, _consts[103]))
	if Y < 0 {
		goto dU
	}
	bF = cZ
dV:
	c1 = x << 2
	if c1 != 0 {
		goto dW
	}
dX:
	fx = int32(*(*int8)(unsafe.Add(a, _consts[67])))
	if fx < 0 {
		goto dY
	}
	fy = x & 127
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(fy)
dZ:
	*(*int32)(unsafe.Add(a, uint32(bF+x<<2))) = 0
	goto bt
dU:
	bF = fw
	goto dV
dW:
	base.MemoryCopy(m, bF, bE, c1)
	goto dX
dY:
	*(*int32)(unsafe.Add(a, _consts[68])) = x
	goto dZ
br:
	bG = fz
	goto bs
bu:
	ay = fA&2147483647 - c3
	goto bv
bw:
	fC = *(*int32)(unsafe.Add(a, _consts[104]))
	if Z < 0 {
		goto d0
	}
	bI = c2
d1:
	c4 = y << 2
	if c4 != 0 {
		goto d2
	}
d3:
	fD = int32(*(*int8)(unsafe.Add(a, _consts[70])))
	if fD < 0 {
		goto d4
	}
	fE = y & 127
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(fE)
d5:
	*(*int32)(unsafe.Add(a, uint32(bI+y<<2))) = 0
	goto bz
d0:
	bI = fC
	goto d1
d2:
	base.MemoryCopy(m, bI, bH, c4)
	goto d3
d4:
	*(*int32)(unsafe.Add(a, _consts[71])) = y
	goto d5
bx:
	bJ = fF
	goto by
bA:
	az = fG&2147483647 - c6
	goto bB
bC:
	fI = *(*int32)(unsafe.Add(a, _consts[105]))
	if aa < 0 {
		goto d6
	}
	bL = c5
d7:
	c7 = z << 2
	if c7 != 0 {
		goto d8
	}
d9:
	fJ = int32(*(*int8)(unsafe.Add(a, _consts[73])))
	if fJ < 0 {
		goto ea
	}
	fK = z & 127
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(fK)
eb:
	*(*int32)(unsafe.Add(a, uint32(bL+z<<2))) = 0
	goto bF
d6:
	bL = fI
	goto d7
d8:
	base.MemoryCopy(m, bL, bK, c7)
	goto d9
ea:
	*(*int32)(unsafe.Add(a, _consts[74])) = z
	goto eb
bD:
	bM = fL
	goto bE
bG:
	aA = fM&2147483647 - c9
	goto bH
bI:
	fO = *(*int32)(unsafe.Add(a, _consts[106]))
	if ab < 0 {
		goto ec
	}
	bO = c8
ed:
	da = A << 2
	if da != 0 {
		goto ee
	}
ef:
	fP = int32(*(*int8)(unsafe.Add(a, _consts[76])))
	if fP < 0 {
		goto eg
	}
	fQ = A & 127
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(fQ)
eh:
	*(*int32)(unsafe.Add(a, uint32(bO+A<<2))) = 0
	goto bL
ec:
	bO = fO
	goto ed
ee:
	base.MemoryCopy(m, bO, bN, da)
	goto ef
eg:
	*(*int32)(unsafe.Add(a, _consts[77])) = A
	goto eh
bJ:
	bP = fR
	goto bK
bM:
	aB = fS&2147483647 - dc
	goto bN
bO:
	fU = *(*int32)(unsafe.Add(a, _consts[107]))
	if ac < 0 {
		goto ei
	}
	bR = db
ej:
	dd = B << 2
	if dd != 0 {
		goto ek
	}
el:
	fV = int32(*(*int8)(unsafe.Add(a, _consts[79])))
	if fV < 0 {
		goto em
	}
	fW = B & 127
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(fW)
en:
	*(*int32)(unsafe.Add(a, uint32(bR+B<<2))) = 0
	goto bR
ei:
	bR = fU
	goto ej
ek:
	base.MemoryCopy(m, bR, bQ, dd)
	goto el
em:
	*(*int32)(unsafe.Add(a, _consts[80])) = B
	goto en
bP:
	bS = fX
	goto bQ
bS:
	aC = fY&2147483647 - df
	goto bT
bU:
	f0 = *(*int32)(unsafe.Add(a, _consts[108]))
	if ad < 0 {
		goto eo
	}
	bU = de
ep:
	dg = C << 2
	if dg != 0 {
		goto eq
	}
er:
	f1 = int32(*(*int8)(unsafe.Add(a, _consts[82])))
	if f1 < 0 {
		goto es
	}
	f2 = C & 127
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(f2)
et:
	*(*int32)(unsafe.Add(a, uint32(bU+C<<2))) = 0
	goto bX
eo:
	bU = f0
	goto ep
eq:
	base.MemoryCopy(m, bU, bT, dg)
	goto er
es:
	*(*int32)(unsafe.Add(a, _consts[83])) = C
	goto et
bV:
	bV = f3
	goto bW
eu:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	f8 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	f9 = 1
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(f9)
	m.StepsLeft = b - 1
	ga = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ga != 0 {
		goto ev
	}
	if f8&4 != 0 {
		goto ew
	}
c:
	m.G0 = d + 48
	goto a
ew:
	m.StepsLeft = b - 1
	gb = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if gb != 0 {
		goto eu
	}
	goto c
	goto c
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, d, k, v, l, n, g, w, x, J, o, K, L, p, N, q int32
	var y, z, r, e, A, h, B, C, c, D, i, O, E, f, s, F int32
	var t, u, j, G, P, H int32
	_ = N
	I = m.G0
	d = I - 496
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	if l1 <= 1 {
		goto a
	}
	k = l1
	v = l0
	l = d | 4
	n = 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = v - 16
	w = 2
	x = k - w
	J = *(*int32)(unsafe.Add(b, uint32(l2+x<<(uint(w)%32))))
	o = g - J
	m.StepsLeft = a - 1
	K = Fn1004(m, l0, o, 4775)
	b = m.M
	a = m.StepsLeft
	if 0 <= K {
		goto c
	}
d:
	m.StepsLeft = a - 1
	p = Fn1004(m, o, g, 4775)
	b = m.M
	a = m.StepsLeft
	N = base.B2i32(0 <= p)
	if 0 <= p {
		goto e
	}
	q = g
f:
	*(*int32)(unsafe.Add(b, uint32(l))) = q
	y = 1
	z = n + y
	if 0 <= p {
		goto g
	}
	r = x
h:
	if 1 < r {
		k = r
		v = q
		l = l + 4
		n = z
		goto b
	}
	e = z
i:
	if uint32(e) < 2 {
		goto a
	}
	A = d + e<<2
	*(*int32)(unsafe.Add(b, uint32(A))) = d + 240
	h = 16
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	C = 256
	if uint32(C) <= uint32(h) {
		goto k
	}
	c = h
l:
	D = 0
	i = base.B2i32(c == D)
	if i == D {
		goto m
	}
n:
	E = e & -2
	f = d
	s = B
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = f + 4
	t = *(*int32)(unsafe.Add(b, uint32(F)))
	if i == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(f))) = c + s
	u = f + 8
	j = *(*int32)(unsafe.Add(b, uint32(u)))
	if i == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(b, uint32(F))) = c + t
	G = E - 2
	if G != 0 {
		E = G
		f = u
		s = j
		goto o
	}
	if e&1 != 0 {
		goto t
	}
u:
	H = h - c
	if H != 0 {
		h = H
		goto j
	}
a:
	m.G0 = d + 496
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	L = Fn1004(m, l0, g, 4775)
	b = m.M
	a = m.StepsLeft
	if 0 <= L {
		e = n
		goto i
	}
	goto d
e:
	q = o
	goto f
g:
	r = k - y
	goto h
k:
	c = C
	goto l
m:
	O = *(*int32)(unsafe.Add(b, uint32(A)))
	base.MemoryCopy(m, O, B, c)
	goto n
p:
	base.MemoryCopy(m, s, t, c)
	goto q
r:
	base.MemoryCopy(m, t, j, c)
	goto s
t:
	if i == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(b, uint32(u))) = c + j
	goto u
v:
	P = *(*int32)(unsafe.Add(b, uint32(f+12)))
	base.MemoryCopy(m, j, P, c)
	goto w
}
func Fn1201(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, f, q, i, r, g, j, d, e, s, h, t, u, v int32
	var w, x, y, z, A, B, C, k, D, E, F, G, l, H, I int32
	var J, K, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(p-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	J = int64(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if J == 1 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	m.StepsLeft = c - 1
	g = Fn11045(m, l0, 8637760, b+8, 25358576)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	l = base.B2i32(g != 0)
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	m.G0 = b + 32
	m.StepsLeft = c
	return l
c:
	i = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 808, i, 1)
	a = m.M
	c = m.StepsLeft
	l = i
	goto f
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if uint64(n) < 18446743571198377984 {
		goto a
	}
	d = base.I32_wrap_i64(n)
	e = d & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+32))
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if t == 0 {
		goto a
	}
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(u)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if v == 1 {
		goto g
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	Fn3508(m, A, d, C)
	a = m.M
	c = m.StepsLeft
a:
	k = 16
	*(*int64)(unsafe.Add(a, uint32(j+k))) = -523986010112
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(D+24))) = -541165879295
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(E-k))) = base.I64_extend_i32_u(g) | -498216206336
	goto e
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+68))
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y+172)))
	if x != z {
		goto a
	}
	goto b
	goto b
}
func Fn1397(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, f, q, i, r, g, j, d, e, s, h, t, u, v int32
	var w, x, y, z, A, B, C, k, D, E, F, G, l, H, I int32
	var J, K, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(p-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	J = int64(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if J == 1 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	m.StepsLeft = c - 1
	g = Fn11045(m, l0, 8637760, b+8, 25361928)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	l = base.B2i32(g != 0)
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	m.G0 = b + 32
	m.StepsLeft = c
	return l
c:
	i = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 808, i, 1)
	a = m.M
	c = m.StepsLeft
	l = i
	goto f
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if uint64(n) < 18446743571198377984 {
		goto a
	}
	d = base.I32_wrap_i64(n)
	e = d & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+32))
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if t == 0 {
		goto a
	}
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(u)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if v == 1 {
		goto g
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	Fn3508(m, A, d, C)
	a = m.M
	c = m.StepsLeft
a:
	k = 16
	*(*int64)(unsafe.Add(a, uint32(j+k))) = -523986010112
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(D+24))) = -541165879295
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(E-k))) = base.I64_extend_i32_u(g) | -498216206336
	goto e
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+68))
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y+172)))
	if x != z {
		goto a
	}
	goto b
	goto b
}
func Fn1438(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, j, d, n, y, ad, e, f, g, z, o, ae, af, ag, ah, ai int32
	var aj, ak, al, am, A, p, B, h, an, ao, c, ap, i, C, q, D int32
	var k, E, F, G, H, r, I, J, K, aq, L, N, O, P, Q, s int32
	var t, u, R, ar, S, T, U, v, w, V, as, at, W, X, au, av int32
	var l, aw, Y, ax, x, Z, ay, aa, az, aA, aB int32
	var ab int64
	_, _, _ = aw, aA, aB
	ac = m.G0
	j = ac - 16
	m.G0 = j
	ab = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	if ab&-4294967296 == -523986010112 {
		goto b
	}
	d = base.I32_wrap_i64(ab)
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y != 0 {
		goto e
	}
	x = n
f:
	if d+12 != x {
		goto g
	}
h:
	Z = l1 & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ay == 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return
e:
	ad = m.G1
	e = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = f & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z == 0 {
		goto l
	}
	h = z
m:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if an != 1 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if ao == e {
		goto n
	}
	c = h + 128
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = -2
	q = *(*int32)(unsafe.Add(a, uint32(j+12)))
	D = q * -480352335
	if uint32(D) <= 1 {
		goto o
	}
	k = D & C
p:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = int32(uint32(k) >> (uint(E) % 32))
	G = F << 2
	H = i + G
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if r == 0 {
		goto a
	}
	I = 32 - E
	if i != 0 {
		goto q
	}
	J = 0
r:
	K = i + J<<2
	if k == r&-2 {
		goto s
	}
t:
	L = -1
	N = int32(int64(L<<(uint(I)%32)) ^ int64(L))
	O = N & (F + 1)
	P = i + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto a
	}
	s = 2
	t = Q
	u = O
	R = P
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == t&-2 {
		goto v
	}
w:
	S = (s + u) & N
	T = i + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		s = s + 1
		t = U
		u = S
		R = T
		goto u
	}
a:
	Y = e + 4
	if uint32(Y) < uint32(n+y<<2) {
		e = Y
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	x = ax
	goto f
l:
	o = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if ae == 0 {
		goto a
	}
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(af)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		p = g
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if ag == 1 {
		goto x
	}
y:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, ak, f, am)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == 0 {
		goto a
	}
	p = A & -1048576
c:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B == 0 {
		goto a
	}
	h = B
	goto m
x:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	aj = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ai != aj {
		p = g
		goto c
	}
	goto y
n:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto a
o:
	k = C
	goto p
q:
	J = int32(1) << (uint(I) % 32)
	goto r
d:
	if uint32(v) < 2 {
		goto a
	}
	if v&1 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
A:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = 1
	X = at - W
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av != 0 {
		goto B
	}
	l = 0
C:
	if base.B2i32(uint32(l) < 5)|base.B2i32(uint32(int32(uint32(l)>>2)) < uint32(X)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn1135(m, c, int32(uint32(l)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
s:
	aq = *(*int32)(unsafe.Add(a, uint32(G+K)))
	if aq == q {
		v = r
		w = H
		goto d
	}
	goto t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(K+u<<2)))
	if ar == q {
		v = t
		w = R
		goto d
	}
	goto w
z:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as + V
	goto A
B:
	l = W << (uint(32-au) % 32)
	goto C
g:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az == 5 {
		goto D
	}
E:
	aB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa)+48)), base.Ui32(int32(16))))
	goto j
D:
	aA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa)+56)), base.Ui32(int32(16))))
	goto E
}
func Fn1582(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var i, j, x, k, l int32
	var e, n int64
	var o, b, f, d, p, a, g, c, q, r, s, t, u, h, v, w float64
	i = 0
	e = base.I64_reinterpret_f64(l0)
	j = base.B2i32(uint64(e&9223372002495037440) < 4604249089280835585)
	if j == i {
		x = base.B2i32(0 <= e)
		if 0 <= e {
			o = l1
		} else {
			o = base.F64_neg(l1)
		}
		b = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), o))
		f = float64(0)
		k = x
	} else {
		b = l0
		f = l1
		k = i
	}
	d = base.F64_mul(b, b)
	p = base.F64_mul(b, d)
	a = base.F64_mul(d, d)
	g = base.F64_add(base.F64_mul(p, float64(0.3333333333333341)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(d, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), f)), f))
	c = base.F64_add(b, g)
	if j == 0 {
		l = 1
		q = base.F64_convert_i32_s(l - l2<<(uint(l)%32))
		r = base.F64_add(b, base.F64_sub(g, base.F64_div(base.F64_mul(c, c), base.F64_add(c, q))))
		s = base.F64_sub(q, base.F64_add(r, r))
		if k != 0 {
			t = s
		} else {
			t = base.F64_neg(s)
		}
		return t
	}
	if l2 != 0 {
		u = base.F64_div(float64(-1), c)
		n = -4294967296
		h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(u) & n)
		v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & n)
		w = base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(h, base.F64_sub(g, base.F64_sub(v, b))), base.F64_add(base.F64_mul(h, v), float64(1)))), h)
	} else {
		w = c
	}
	return w
}
func Fn1630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, q, A, r, s, c, f, ak, B, C, al, D, E, am, F int32
	var G, d, t, k, an, ao, g, H, I, J, h, u, K, L, N, O int32
	var P, Q, ap, v, R, aq, ar, l, as, S, at, T, au, av, aw, w int32
	var ax, e, U, ay, V, x, W, az, X, y, Y, n, z, o, p, Z int32
	var aA, aB, aC, aD, aE int32
	var i, aa, ab, ac, ad, ae, j, af, ag, ah int64
	_, _, _, _, _ = aq, ar, au, av, aw
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)))
	A = 32 - l2
	r = int32(4) << (uint(A) % 32)
	s = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(int32(1)<<(uint(A)%32)), float64(2.6666666666666665)))
	c = (int32(int64(r)+int64(s*24)) + 23) & -8
	if base.B2i32(q == 0)|base.B2i32(1024 < uint32(c)) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = B + c
	if uint32(ak) < uint32(C) {
		goto f
	}
	F = B
	G = C
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	z = F
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	i = *(*int64)(unsafe.Add(a, uint32(o)+288))
	aa = 26
	ab = *(*int64)(unsafe.Add(a, uint32(o)+280))
	ac = 23
	ad = ab<<(uint(ac)%64) ^ ab
	ae = 17
	j = int64(uint64(i)>>(uint(aa)%64)) ^ int64(uint64(ad)>>(uint(ae)%64)) ^ i ^ ad
	*(*int64)(unsafe.Add(a, uint32(o)+280)) = j
	af = i ^ i<<(uint(ac)%64)
	ag = int64(uint64(af)>>(uint(ae)%64)) ^ int64(uint64(j)>>(uint(aa)%64)) ^ af ^ j
	*(*int64)(unsafe.Add(a, uint32(o)+288)) = ag
	p = z + s*24
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = j + ag
	*(*int64)(unsafe.Add(a, uint32(p))) = j + i
	Z = p + 16
	if r != 0 {
		goto i
	}
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aA+16))) = base.I64_extend_i32_u(Z)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aB+24))) = base.I64_extend_i32_u(z)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = -541165879296
	*(*int64)(unsafe.Add(a, uint32(aC+40))) = base.I64_extend_i32_u(s) | ah
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aD+56))) = base.I64_extend_i32_u(l2) | ah
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aE+80))) = base.I64_extend_i32_u(p)
	m.StepsLeft = b
	return 1
a:
	d = ai + 996
	t = 0
	k = base.B2i32(q != t)
	if 1044481 <= uint32(c) {
		goto k
	}
	if uint32(c) <= 4080 {
		goto l
	}
	g = (c + 4095) & 2093056
	H = 28 - base.I32_clz(g-1)
	m.StepsLeft = b - 1
	I = Fn3409(m, d, g, H, 16, k)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto m
	}
	h = I
n:
	u = h & -1048576
	K = int32(uint32(h)>>15) & 28
	L = u | K
	N = 1
	O = 12
	P = int32(uint32(h) >> (uint(O) % 32))
	Q = N << (uint(P) % 32)
	ap = *(*int32)(unsafe.Add(a, uint32(L)+52))
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = int32(int64(Q) | int64(ap))
	v = P&255 + int32(uint32(g)>>(uint(O)%32)) - N
	R = int32(uint32(v) >> 5)
	if uint32(v) < 256 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10874(m, R, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	al = Fn3680(m, f)
	a = m.M
	b = m.StepsLeft
	if al != 99 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = D + c
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(am) < uint32(E) {
		goto a
	}
	F = D
	G = E
	goto g
b:
	if n != 0 {
		z = n
		goto h
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	an = Fn3407(m, d, c, k, 0)
	a = m.M
	b = m.StepsLeft
	n = an
	goto b
l:
	m.StepsLeft = b - 1
	ao = Fn3408(m, d, c, k, 0)
	a = m.M
	b = m.StepsLeft
	n = ao
	goto b
e:
	n = Y
	goto b
m:
	m.StepsLeft = b - 1
	J = Fn3410(m, d, g, H, k)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		Y = t
		goto e
	}
	h = J
	goto n
c:
	Y = h
	goto e
o:
	aq = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u+R<<2)+84)), base.Ui32(int32(1)<<(uint(v)%32))))
	if q != t {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = 48
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+48))))
	aw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(T)+48)), base.Ui32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+136))
	if ax != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+60))
	V = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if V == -1 {
		goto q
	}
	x = V
r:
	if uint32(x) <= uint32(U) {
		goto s
	}
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+72))))
	az = *(*int32)(unsafe.Add(a, uint32(e)+84))
	X = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if X == -1 {
		goto t
	}
	y = X
u:
	if uint32(W) < uint32(y) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3485(m, w, e, 29, W, y)
	a = m.M
	b = m.StepsLeft
d:
	goto c
p:
	ar = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u+K)+116)), base.Ui32(Q)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	S = as + g
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109]))) = S
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	if uint32(S) <= uint32(at<<3) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3683(m, l+4992)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	x = ay
	goto r
s:
	m.StepsLeft = b - 1
	Fn3485(m, w, e, 5, U, x)
	a = m.M
	b = m.StepsLeft
	goto c
t:
	y = az
	goto u
i:
	base.MemoryFill(m, Z, int32(0), r)
	goto j
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, q, A, B, r, s, c, f, al, C, D, am, E, F, an int32
	var G, H, d, t, k, ao, ap, g, I, J, K, h, u, L, N, O int32
	var P, Q, R, aq, v, S, ar, as, l, at, T, au, U, av, aw, ax int32
	var w, ay, e, V, az, W, x, X, aA, Y, y, Z, n, z, o, p int32
	var aa, aB, aC, aD, aE, aF int32
	var i, ab, ac, ad, ae, af, j, ag, ah, ai int64
	_, _, _, _, _ = ar, as, av, aw, ax
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(ak&-1048576)))
	A = 4
	B = 32 - l2
	r = A << (uint(B) % 32)
	s = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(int32(1)<<(uint(B)%32)), float64(2.6666666666666665)))
	c = (int32(int64(r)+int64(s<<(uint(A)%32))) + 23) & -8
	if base.B2i32(q == 0)|base.B2i32(1024 < uint32(c)) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = C + c
	if uint32(al) < uint32(D) {
		goto f
	}
	G = C
	H = D
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	z = G
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	i = *(*int64)(unsafe.Add(a, uint32(o)+288))
	ab = 26
	ac = *(*int64)(unsafe.Add(a, uint32(o)+280))
	ad = 23
	ae = ac<<(uint(ad)%64) ^ ac
	af = 17
	j = int64(uint64(i)>>(uint(ab)%64)) ^ int64(uint64(ae)>>(uint(af)%64)) ^ i ^ ae
	*(*int64)(unsafe.Add(a, uint32(o)+280)) = j
	ag = i ^ i<<(uint(ad)%64)
	ah = int64(uint64(ag)>>(uint(af)%64)) ^ int64(uint64(j)>>(uint(ab)%64)) ^ ag ^ j
	*(*int64)(unsafe.Add(a, uint32(o)+288)) = ah
	p = z + s<<4
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = j + ah
	*(*int64)(unsafe.Add(a, uint32(p))) = j + i
	aa = p + 16
	if r != 0 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aB+16))) = base.I64_extend_i32_u(aa)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aC+24))) = base.I64_extend_i32_u(z)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = -541165879296
	*(*int64)(unsafe.Add(a, uint32(aD+40))) = base.I64_extend_i32_u(s) | ai
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aE+56))) = base.I64_extend_i32_u(l2) | ai
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aF+80))) = base.I64_extend_i32_u(p)
	m.StepsLeft = b
	return 1
a:
	d = aj + 996
	t = 0
	k = base.B2i32(q != t)
	if 1044481 <= uint32(c) {
		goto k
	}
	if uint32(c) <= 4080 {
		goto l
	}
	g = (c + 4095) & 2093056
	I = 28 - base.I32_clz(g-1)
	m.StepsLeft = b - 1
	J = Fn3409(m, d, g, I, 16, k)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto m
	}
	h = J
n:
	u = h & -1048576
	L = int32(uint32(h)>>15) & 28
	N = u | L
	O = 1
	P = 12
	Q = int32(uint32(h) >> (uint(P) % 32))
	R = O << (uint(Q) % 32)
	aq = *(*int32)(unsafe.Add(a, uint32(N)+52))
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = int32(int64(R) | int64(aq))
	v = Q&255 + int32(uint32(g)>>(uint(P)%32)) - O
	S = int32(uint32(v) >> 5)
	if uint32(v) < 256 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10874(m, S, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	am = Fn3680(m, f)
	a = m.M
	b = m.StepsLeft
	if am != 99 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = E + c
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(an) < uint32(F) {
		goto a
	}
	G = E
	H = F
	goto g
b:
	if n != 0 {
		z = n
		goto h
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	ao = Fn3407(m, d, c, k, 0)
	a = m.M
	b = m.StepsLeft
	n = ao
	goto b
l:
	m.StepsLeft = b - 1
	ap = Fn3408(m, d, c, k, 0)
	a = m.M
	b = m.StepsLeft
	n = ap
	goto b
e:
	n = Z
	goto b
m:
	m.StepsLeft = b - 1
	K = Fn3410(m, d, g, I, k)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		Z = t
		goto e
	}
	h = K
	goto n
c:
	Z = h
	goto e
o:
	ar = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u+S<<2)+84)), base.Ui32(int32(1)<<(uint(v)%32))))
	if q != t {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = 48
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+48))))
	ax = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(U)+48)), base.Ui32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+136))
	if ay != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	az = *(*int32)(unsafe.Add(a, uint32(e)+60))
	W = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if W == -1 {
		goto q
	}
	x = W
r:
	if uint32(x) <= uint32(V) {
		goto s
	}
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+72))))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+84))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if Y == -1 {
		goto t
	}
	y = Y
u:
	if uint32(X) < uint32(y) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3485(m, w, e, 29, X, y)
	a = m.M
	b = m.StepsLeft
d:
	goto c
p:
	as = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u+L)+116)), base.Ui32(R)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	T = at + g
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109]))) = T
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	if uint32(T) <= uint32(au<<3) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3683(m, l+4992)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	x = az
	goto r
s:
	m.StepsLeft = b - 1
	Fn3485(m, w, e, 5, V, x)
	a = m.M
	b = m.StepsLeft
	goto c
t:
	y = aA
	goto u
i:
	base.MemoryFill(m, aa, int32(0), r)
	goto j
}
func Fn1722(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k int64
	var l, t, n, u, o, v, w, x, d, f, p, y, g, c, e, z int32
	var h, A, B, C, D, E, F, G, H, I, q, J, i, r, K, s int32
	var L, N, O int32
	_, _, _, _ = w, x, N, O
	j = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	if j&-4294967296 == -523986010112 {
		goto b
	}
	l = base.I32_wrap_i64(j)
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn1723(m, l)
	a = m.M
	b = m.StepsLeft
	n = l1 & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if u == 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
b:
	k = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	if k&-4294967296 == -523986010112 {
		goto c
	}
	d = base.I32_wrap_i64(k)
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p != 0 {
		goto f
	}
	i = f
g:
	if i != 4 {
		goto h
	}
i:
	r = l1 & -1048576
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if K == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 5 {
		goto l
	}
m:
	x = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(int32(168))))
	goto e
l:
	w = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+56)), base.Ui32(int32(168))))
	goto m
f:
	y = m.G1
	g = f
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto a
	}
	e = c & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+32))
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if A == 0 {
		goto a
	}
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(B)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if C == 1 {
		goto o
	}
p:
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, G, c, I)
	a = m.M
	b = m.StepsLeft
a:
	q = g + 4
	if uint32(q) < uint32(f+p<<2) {
		g = q
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	i = J
	goto g
o:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+68))
	F = *(*int32)(unsafe.Add(a, uint32(y+172)))
	if E != F {
		goto a
	}
	goto p
h:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(r)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 5 {
		goto q
	}
r:
	O = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(int32(12))))
	goto k
q:
	N = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+56)), base.Ui32(int32(12))))
	goto r
}
func Fn1736(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, d, t, u, v, w, x, g, y, z, i, A, j int32
	var k, l, e, f, B, h, C, D, E, F, G, H, I, J, K, L int32
	var N, n, o, p int64
	q = m.G0
	c = q - 16
	m.G0 = c
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l0+60))))
	if N<<32 == -523986010112 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111])))
	v = *(*int32)(unsafe.Add(a, uint32(u)+412))
	m.StepsLeft = b - 1
	Fn6986(m, c+8, d, v)
	a = m.M
	b = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = int32(uint32(x) >> 8)
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = int32(uint32(z)>>6) & 31
	if uint32(g) < uint32(i) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = A + (g-i)<<3
g:
	n = *(*int64)(unsafe.Add(a, uint32(j)))
	if n&-4294967296 != -498216206336 {
		goto a
	}
	k = base.I32_wrap_i64(n)
	if k == 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(k+48)))
	if o&-4294967296 != -541165879296 {
		goto a
	}
	if o&4294967295 != 2147483647 {
		goto h
	}
a:
	l = l0 + 16
	p = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(p) < 18446743571198377984 {
		goto b
	}
	e = base.I32_wrap_i64(p)
	f = e & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+32))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if C == 0 {
		goto b
	}
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(D)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if E == 1 {
		goto i
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, J, e, L)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(l))) = -523986010112
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if s < 3 {
		goto a
	}
	goto e
f:
	j = d + g<<3 + 16
	goto g
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+68))
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if G != I {
		goto b
	}
	goto c
	goto c
}
func Fn1768(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, s, t, u, f, v, d, w, l, x, n, g, o, y, z int32
	var h, A, i, p, j, B, k, q, C, e, D, E, F, G int32
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t+48)))
	f = *(*int32)(unsafe.Add(a, uint32(u)+152))
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
		v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
		d = 1
		w = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
		if w&d != 0 {
			l = 0
			x = m.G0
			n = 16
			g = x - n
			m.G0 = g
			*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
			o = 1
			m.StepsLeft = c - 1
			y = Fn6547(m, l0, o, 682, o, l)
			a = m.M
			c = m.StepsLeft
			m.G0 = g + n
			if y != 0 {
				e = d
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
				if z < 2 {
					e = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
					h = l0 + 1104
					A = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
					if h == A {
						*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
						i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
						*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = i + 3936
						p = *(*int32)(unsafe.Add(a, uint32(i)+3940))
						*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = p
						*(*int32)(unsafe.Add(a, uint32(p))) = h
						*(*int32)(unsafe.Add(a, uint32(i)+3940)) = h
					} else {
					}
					*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
					j = l0 + 1128
					B = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
					if j == B {
						*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
						k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
						*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = k + 3816
						q = *(*int32)(unsafe.Add(a, uint32(k)+3820))
						*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = q
						*(*int32)(unsafe.Add(a, uint32(q))) = j
						*(*int32)(unsafe.Add(a, uint32(k)+3820)) = j
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
					e = d
				}
			}
		} else {
			m.StepsLeft = c - 1
			C = Fn1951(m, l0, b+12, b+24)
			a = m.M
			c = m.StepsLeft
			e = C
		}
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		E = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(D))) = E
		F = *(*int32)(unsafe.Add(a, uint32(b)+16))
		G = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(F))) = G
		m.G0 = b + 32
		m.StepsLeft = c
		return e
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8583076
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, r, e, g, B, s, t, h, C, D, u, i, d, v, w int32
	var E, j, x, y, F, k, l, z, n, G, f, H, o int32
	var p, q int64
	var I, J float64
	A = m.G0
	b = A - 96
	m.G0 = b
	r = 1
	e = (l1 - l0) >> (uint(r) % 32)
	if l0 == l1 {
		goto a
	}
	g = l0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if B != 95 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 137438953472
	t = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	h = 0
	if 33 <= uint32(e) {
		goto e
	}
	u = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + e
	if uint32(l0) < uint32(l1) {
		goto g
	}
	y = h
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	m.StepsLeft = c - 1
	I = Fn10893(m, b+56, F, y, b+52)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l2))) = I
	l = 1
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == t {
		o = l
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, z)
	a = m.M
	c = m.StepsLeft
	o = l
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return o
j:
	G = m.G0
	f = G - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	m.StepsLeft = c - 1
	H = Fn10873(m, 8584077, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = H
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	m.StepsLeft = c - 1
	J = Fn10900(m, b+8, l0, e, b+56)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l2))) = J
	o = r
	goto b
d:
	s = g + 2
	if l1 != s {
		g = s
		goto c
	}
	goto a
e:
	m.StepsLeft = c - 1
	C = Fn11088(m, b+8, e, 64)
	a = m.M
	c = m.StepsLeft
	if C == 0 {
		l = h
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = D
	goto f
g:
	i = l0
	d = h
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if v != 95 {
		goto l
	}
	j = d
m:
	x = i + 2
	if uint32(x) < uint32(l1) {
		i = x
		d = j
		goto k
	}
	y = j
	goto h
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(w) <= uint32(d) {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(E+d))) = uint8(v)
	j = d + 1
	goto m
}
func Fn1776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, e, g, A, q, r, s, B, C, t, h, d, u, v, D int32
	var i, w, x, E, j, k, y, l, F, f, G, n int32
	var o, p int64
	var H, I float64
	z = m.G0
	b = z - 96
	m.G0 = b
	e = l1 - l0
	if l0 == l1 {
		goto a
	}
	g = l0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 95 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 137438953472
	r = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = 0
	if 33 <= uint32(e) {
		goto e
	}
	t = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + e
	if uint32(l0) < uint32(l1) {
		goto g
	}
	x = s
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	m.StepsLeft = c - 1
	H = Fn10893(m, b+56, E, x, b+52)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l2))) = H
	k = 1
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == r {
		n = k
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, y)
	a = m.M
	c = m.StepsLeft
	n = k
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return n
j:
	F = m.G0
	f = F - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	m.StepsLeft = c - 1
	G = Fn10873(m, 8584077, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = G
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	m.StepsLeft = c - 1
	I = Fn10893(m, b+8, l0, e, b+56)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l2))) = I
	n = 1
	goto b
d:
	q = g + 1
	if l1 != q {
		g = q
		goto c
	}
	goto a
e:
	m.StepsLeft = c - 1
	B = Fn11088(m, b+8, e, 64)
	a = m.M
	c = m.StepsLeft
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+12))
		t = C
		goto f
	}
	k = 0
	goto i
g:
	h = l0
	d = s
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u != 95 {
		goto l
	}
	i = d
m:
	w = h + 1
	if w != l1 {
		h = w
		d = i
		goto k
	}
	x = i
	goto h
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(v) <= uint32(d) {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(D+d))) = uint8(u)
	i = d + 1
	goto m
}
func Fn1794(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, U, d, e, V, c, s, B, W, X, Y, C, D, E, F, G int32
	var Z, t, u, H, j, I, J, K, aa, ab, L, N, ac, O, k, v int32
	var l, ad, ae, n, g, o, af, ag, ah, ai, aj, w, ak, h, al, am int32
	var x, P, an, ao, y, z, ap, aq, Q, ar, A, as, at, f, au, av int32
	var aw, ax, ay, az, R, S, aA, T, p, i int32
	var aB, aC float64
	var q int64
	_ = ao
	r = 0
	U = m.G0
	d = U - 48
	m.G0 = d
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == r)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807))|(base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == r)|base.F64_ne(l1, base.F64_trunc(l1))) == r {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	o = *(*int32)(unsafe.Add(a, uint32(g)+892))
	if o == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+888))
	if af != 10 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(g)+880))
	if base.F64_ne(l1, aC) != 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ag&8 != 0 {
		i = o
		goto a
	}
	m.StepsLeft = b - 1
	ah = Fn6706(m, l0, o)
	a = m.M
	b = m.StepsLeft
	i = ah
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return i
h:
	e = base.I32_trunc_sat_f64_s(l1)
	V = m.G0
	c = V - 32
	m.G0 = c
	if 256 <= uint32(e) {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114])))
	C = *(*int32)(unsafe.Add(a, uint32(Y+e<<2)+uint32(_consts[115])))
	if C != 0 {
		l = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	F = c + 28
	G = c + 16
j:
	t = F
	u = G
	H = 1
	j = e
k:
	I = t - u
	if I <= 9 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	ab = Fn622(m, u, j)
	a = m.M
	b = m.StepsLeft
	L = ab
n:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
	if H != 0 {
		goto o
	}
p:
	O = c + 16
	m.StepsLeft = b - 1
	k = Fn6707(m, l0, O, L-O, c+8)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		n = k
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+892)) = k
	*(*float64)(unsafe.Add(a, uint32(v)+880)) = base.F64_convert_i32_s(e)
	*(*int32)(unsafe.Add(a, uint32(v)+888)) = 10
	n = k
c:
	m.G0 = c + 32
	i = n
	goto a
f:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ad&8 != 0 {
		n = l
		goto c
	}
	m.StepsLeft = b - 1
	ae = Fn6706(m, l0, l)
	a = m.M
	b = m.StepsLeft
	n = ae
	goto c
q:
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Z)
	t = E
	u = c + 16 | 1
	H = 0
	j = 0 - e
	goto k
d:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	E = c + 28
	if e < D {
		goto q
	}
	F = E
	G = c + 16
	goto j
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = *(*int32)(unsafe.Add(a, uint32(s)+892))
	if B == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+888))
	if W != 10 {
		goto d
	}
	aB = *(*float64)(unsafe.Add(a, uint32(s)+880))
	if base.F64_ne(aB, base.F64_convert_i32_s(e)) != 0 {
		goto d
	}
	l = B
	goto f
l:
	J = 1
	K = int32(uint32((32-base.I32_clz(j|J))*1233) >> 12)
	aa = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[113])))
	if I < K-base.B2i32(uint32(j) < uint32(aa))+J {
		L = t
		goto n
	}
	goto m
o:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	goto p
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	ai = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ai&1 != 0 {
		goto e
	}
	aj = 25959620
	w = 0
	ak = m.G0
	h = ak - 32
	m.G0 = h
	al = base.AtomicLoad32_8u(m, aj, w)
	if al == w {
		goto r
	}
	Q = w
s:
	m.G0 = h + 32
	if Q == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[116])) = 6
	*(*int64)(unsafe.Add(a, _consts[117])) = 94489280506
	ar = 101
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(ar)
	*(*int32)(unsafe.Add(a, _consts[119])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[120])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[121])) = 9
	A = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = A
	as = 25959620
	at = m.G0
	f = at - 48
	m.G0 = f
	au = 1
	base.AtomicStore32_8(m, as, A, au)
	m.StepsLeft = b - 1
	av = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if av == A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d
	R = d + 32
	m.StepsLeft = b - 1
	Fn10886(m, l1, R)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(S+aA))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	m.StepsLeft = b - 1
	p = Fn6707(m, l0, d, S, R)
	a = m.M
	b = m.StepsLeft
	if p == T {
		i = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+892)) = p
	*(*float64)(unsafe.Add(a, uint32(g)+880)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+888)) = 10
	i = p
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, h+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	am = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto v
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if x&2 != 0 {
		goto w
	}
	z = x
x:
	if z != 1 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	aq = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto u
	}
	Q = base.B2i32(z != 1)
	goto s
w:
	P = x
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = P | 4
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(an)
	m.StepsLeft = b - 1
	ao = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	y = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if y&2 != 0 {
		P = y
		goto A
	}
	z = y
	goto x
y:
	ap = 2
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(ap)
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	ax = 1
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(ax)
	m.StepsLeft = b - 1
	ay = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto C
	}
	if aw&4 != 0 {
		goto D
	}
g:
	m.G0 = f + 48
	goto e
D:
	m.StepsLeft = b - 1
	az = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto B
	}
	goto g
	goto g
}
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ag, b, n, t, ah, u, ai, o, v, aj, ak, w, al, p, am, f int32
	var q, an, ao, ap, aq, ar, x, j, y, as, at, z, A, B, au, C int32
	var av, aw, ax, D, E, F, G, H, ay, I, az, d, J, k, g, aA int32
	var aB, aC, K, aD, L, N, O, P, aE, Q, aF, aG, aH, R, S, T int32
	var r, aI, aJ, aK, aL, aM, U, aN, V, aO, e, W, l, h, aP, aQ int32
	var aR, X, aS, Y, Z, aa, ab, aT, ac, aU, aV, aW, ad, ae, af, i int32
	var aX, s int64
	ag = m.G0
	b = ag - 48
	m.G0 = b
	n = l2 + 16
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX != -506806140923 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+l1<<3)))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t == ah {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 8
	v = b + 44
	m.StepsLeft = c - 1
	aj = Fn6852(m, l0, b+16, 1, v)
	a = m.M
	c = m.StepsLeft
	if aj == o {
		r = o
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ak != 0 {
		goto h
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	ay = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	I = b + 20
	az = m.G0
	d = az - 16
	m.G0 = d
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if J == 45 {
		goto i
	}
	k = J
j:
	switch k - 2 {
	case 0:
		g = H
		goto a
	default:
	case 3:
		goto k
	case 7:
		goto l
	case 11:
		goto m
	case 15:
		goto n
	case 19:
		goto o
	case 23:
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if i != 0 {
		goto q
	}
r:
	m.G0 = b + 48
	m.StepsLeft = c
	return base.B2i32(i != 0)
e:
	if l1 == 0 {
		goto f
	}
	s = *(*int64)(unsafe.Add(a, uint32(n)))
	if s&-17179869184 == -532575944704 {
		goto f
	}
	if s&-4294967296 == -498216206336 {
		goto s
	}
	m.StepsLeft = c - 1
	aM = Fn6871(m, l0, n)
	a = m.M
	c = m.StepsLeft
	i = aM
	goto c
d:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	i = r
	goto c
h:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	al = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	p = b + 20
	am = m.G0
	f = am - 16
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(v)))
	if q == w {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if q != aq {
		goto g
	}
	m.StepsLeft = c - 1
	ar = Fn5435(m, l0, p)
	a = m.M
	c = m.StepsLeft
	G = ar
t:
	m.G0 = f + 16
	r = G
	goto d
u:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if x == 45 {
		goto v
	}
	j = x
w:
	if base.B2i32(28 <= uint32(j))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(j)%32))&1 == 0) != 0 {
		goto u
	}
	y = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	at = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[124])))
	m.StepsLeft = c - 1
	z = Fn5881(m, l0, 25377512, as, q, at, y)
	a = m.M
	c = m.StepsLeft
	A = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	if z != 0 {
		goto x
	}
	D = y
	E = B
	F = A
y:
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	G = D
	goto t
v:
	j = 2
	goto w
x:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	C = 0
	m.StepsLeft = c - 1
	av = Fn1633(m, l0, j, base.B2i32(au != C), f+12, C)
	a = m.M
	c = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = av
	E = ax
	F = aw
	goto y
z:
	r = R
	goto d
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	K = *(*int32)(unsafe.Add(a, uint32(aC+g<<2)+876))
	if K != 0 {
		goto A
	}
	m.StepsLeft = c - 1
	L = Fn5434(m, l0, k)
	a = m.M
	c = m.StepsLeft
	N = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	if L == 0 {
		goto B
	}
	P = d + 12
C:
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	Q = 0
	m.StepsLeft = c - 1
	aF = Fn1633(m, l0, k, base.B2i32(aE != Q), P, Q)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = aF
	S = aH
	T = aG
D:
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	m.G0 = d + 16
	goto z
k:
	g = 1
	goto a
p:
	g = 6
	goto a
o:
	g = 5
	goto a
n:
	g = 4
	goto a
m:
	g = 3
	goto a
l:
	g = 2
	goto a
i:
	k = 2
	goto j
B:
	R = 0
	S = O
	T = N
	goto D
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 20
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	P = d + 12
	goto C
f:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	aN = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	V = b + 20
	aO = m.G0
	e = aO - 16
	m.G0 = e
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if W == 45 {
		goto E
	}
	l = W
F:
	switch l - 2 {
	case 0:
		h = U
		goto b
	default:
	case 3:
		goto G
	case 7:
		goto H
	case 11:
		goto I
	case 15:
		goto J
	case 19:
		goto K
	case 23:
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i = base.I32_wrap_i64(s)
	goto c
M:
	i = ad
	goto c
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+56)))
	X = *(*int32)(unsafe.Add(a, uint32(aR+h<<2)+876))
	if X != 0 {
		goto N
	}
	m.StepsLeft = c - 1
	Y = Fn5434(m, l0, l)
	a = m.M
	c = m.StepsLeft
	Z = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	if Y == 0 {
		goto O
	}
	ab = e + 12
P:
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	ac = 0
	m.StepsLeft = c - 1
	aU = Fn1633(m, l0, l, base.B2i32(aT != ac), ab, ac)
	a = m.M
	c = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = aU
	ae = aW
	af = aV
Q:
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	m.G0 = e + 16
	goto M
G:
	h = 1
	goto b
L:
	h = 6
	goto b
K:
	h = 5
	goto b
J:
	h = 4
	goto b
I:
	h = 3
	goto b
H:
	h = 2
	goto b
E:
	l = 2
	goto F
O:
	ad = 0
	ae = aa
	af = Z
	goto Q
N:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 20
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	ab = e + 12
	goto P
q:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -498216206336
	goto r
}
func Fn1873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f := m.M
	var v, g, k, l, w, n, h, o, p, x, q int32
	var i, r int64
	var s, y, a, j, c, b, t, e, u float64
	v = m.G0
	g = v - 16
	m.G0 = g
	if l1 == 0 {
		goto b
	}
	k = l2 + 16
	i = *(*int64)(unsafe.Add(f, uint32(k)))
	if uint64(i) <= 18446743536838639615 {
		goto c
	}
	l = 0
	m.StepsLeft = d - 1
	w = Fn1672(m, l0, k, g+8)
	f = m.M
	d = m.StepsLeft
	if w == l {
		q = l
		goto d
	}
	y = *(*float64)(unsafe.Add(f, uint32(g)+8))
	a = y
e:
	r = base.I64_reinterpret_f64(a)
	n = base.I32_wrap_i64(int64(uint64(r) >> 32))
	h = n & 2147483647
	if 2146435072 <= uint32(h) {
		goto f
	}
	if uint32(h) <= 1048575 {
		goto g
	}
	o = h
	p = 715094163
h:
	x = base.I32_div_u_s(o, int32(3))
	j = base.F64_reinterpret_i64(base.I64_extend_i32_u(p+x|n&-2147483648) << 32)
	c = base.F64_mul(base.F64_mul(j, j), base.F64_div(j, a))
	b = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(c, base.F64_mul(c, c)), base.F64_add(base.F64_mul(c, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177))), j))&-1073741824 + 2147483648)
	t = base.F64_div(a, base.F64_mul(b, b))
	e = base.F64_add(base.F64_mul(base.F64_div(base.F64_sub(t, b), base.F64_add(base.F64_add(b, b), t)), b), b)
a:
	if base.F64_ne(e, e) != 0 {
		goto i
	}
	u = e
j:
	*(*float64)(unsafe.Add(f, uint32(l2))) = u
k:
	q = 1
d:
	m.G0 = g + 16
	m.StepsLeft = d
	return q
b:
	*(*int64)(unsafe.Add(f, uint32(l2))) = 9221120237041090560
	goto k
c:
	if uint64(i) < 18446743528248705024 {
		goto l
	}
	s = base.F64_convert_i32_s(base.I32_wrap_i64(i))
m:
	a = s
	goto e
l:
	s = base.F64_reinterpret_i64(i)
	goto m
f:
	e = base.F64_add(a, a)
	goto a
g:
	if h|base.I32_wrap_i64(r) == 0 {
		e = a
		goto a
	}
	o = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(base.F64_mul(a, float64(1.8014398509481984e+16))))>>32)) & 2147483647
	p = 696219795
	goto h
i:
	u = math.Float64frombits(uint64(0x7ff8000000000000))
	goto j
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, S, B, C, T, D, n, U, i, k, V, o, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, E, af, F, G, c, l, ag, f, H, p, g int32
	var I, ah, ai, J, q, r, s, K, aj, ak, al, am, an, L, d, t int32
	var ao, u, j, N, v, h, O, ap, aq, P, w, x, y, Q, ar, as int32
	var at, au, av int32
	var R, z, A int64
	m.StepsLeft = b - 1
	e = Fn1181(m, l0, 2, base.B2i32(l4 == 1), 0)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return base.B2i32(e != 0)
i:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = S - 16
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if 3 <= uint32(C) {
		goto k
	}
	F = B
l:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 2
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(G))) = z
	if uint64(z) < 18446743571198377984 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&-1048576)))
	if c == 0 {
		goto b
	}
	l = 1
	ag = *(*int32)(unsafe.Add(a, uint32(G-16)))
	f = int32(uint32(ag) >> 21)
	H = *(*int32)(unsafe.Add(a, uint32(c)+188))
	p = e | l
	if H != p {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(f) < uint32(g) {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+196))
	J = ai + g
	if uint32(J) < uint32(f) {
		goto c
	}
	q = f + l
	r = J
n:
	if uint32(f) < uint32(g) {
		goto o
	}
	s = g
p:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = s
	if uint32(q) < uint32(r) {
		goto q
	}
	K = q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = K - s
b:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = A
	if uint64(A) < 18446743571198377984 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&-1048576)))
	if d == 0 {
		goto d
	}
	t = 1
	ao = *(*int32)(unsafe.Add(a, uint32(L-16)))
	u = int32(uint32(ao) >> 21)
	j = u + t
	N = *(*int32)(unsafe.Add(a, uint32(d)+188))
	v = e | t
	if N != v {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(j) < uint32(h) {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+196))
	P = aq + h
	if uint32(P) < uint32(j) {
		goto e
	}
	w = u + 2
	x = P
t:
	if uint32(j) < uint32(h) {
		goto u
	}
	y = h
v:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = y
	if uint32(w) < uint32(x) {
		goto w
	}
	Q = w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = Q - y
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(e) | -498216206336
	goto j
k:
	T = m.G1
	D = C - 2
	n = 16
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int64)(unsafe.Add(a, uint32(U+n)))
	if uint64(R) < 18446743571198377984 {
		goto a
	}
	i = base.I32_wrap_i64(R)
	k = i & -1048576
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+32))
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if W == 0 {
		goto a
	}
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(X)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if Y == 1 {
		goto z
	}
A:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, ac, i, ae)
	a = m.M
	b = m.StepsLeft
a:
	E = D - 1
	if E != 0 {
		D = E
		n = n + 8
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = af - 16
	goto l
z:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	ab = *(*int32)(unsafe.Add(a, uint32(T+172)))
	if aa != ab {
		goto a
	}
	goto A
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aj != 1 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if ak != 0 {
		goto f
	}
	if H != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = p
	am = *(*int32)(unsafe.Add(a, uint32(c)+172))
	an = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(am) < uint32(an) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
f:
	goto b
m:
	I = f + l
	if uint32(I) < uint32(g) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+196))
	q = I
	r = ah + g
	goto n
o:
	s = f
	goto p
q:
	K = r
	goto r
D:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	al = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto D
	}
	goto C
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if ar != 1 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if as != 0 {
		goto g
	}
	if N != 0 {
		goto E
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = v
	au = *(*int32)(unsafe.Add(a, uint32(d)+172))
	av = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(au) < uint32(av) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
g:
	goto d
s:
	O = u + 2
	if uint32(O) < uint32(h) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+196))
	w = O
	x = ap + h
	goto t
u:
	y = j
	goto v
w:
	Q = x
	goto x
F:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	at = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto F
	}
	goto h
	goto h
}
func Fn1949(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, r, b, s, d, t, l, n, o, u, v, w, g, x, y, z int32
	var A, B, p, e, q, h, C, D, E, F, i, j, k int32
	f = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = c - 1
	d = Fn6851(m, l0, 25380976, 8637760, b+16)
	a = m.M
	c = m.StepsLeft
	if d == f {
		goto c
	}
	l = d + 16
	*(*int64)(unsafe.Add(a, uint32(l))) = -541165879296
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if n&512 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	h = l
f:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(l1|C) | -541165879288
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = E
	j = D
	k = F
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	m.G0 = b + 32
	m.StepsLeft = c
	return k
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	i = t
	j = l0 + 12
	k = f
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	m.StepsLeft = c - 1
	y = Fn1962(m, l0, b+24)
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	p = 0
	if y != 0 {
		goto g
	}
	e = p
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if e == 0 {
		i = q
		j = g
		k = p
		goto b
	}
	h = e + 16
	goto f
d:
	if n&1024 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(o)+832)))
	if u&1 != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+961)))
	if v != 0 {
		goto a
	}
	goto e
g:
	e = z
	goto h
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, g, k, ae, aS, aT, aU, aV, aW, i, j, s, B, af, t, C int32
	var aX, G, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, c, ag, n, ah int32
	var a8, a9, ai, H, I, J, aj, ba, bb, bc, bd, be, u, ak, v, D int32
	var bf, K, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, d, al, o, am int32
	var bq, br, an, L, N, O, ao, bs, bt, bu, bv, bw, w, ap, x, E int32
	var bx, P, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, e, aq, p, ar int32
	var bI, bJ, as, Q, R, S, at, bK, bL, bM, bN, bO, y, au, z, F int32
	var bP, T, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, f, av, q, aw int32
	var b0, b1, ax, U, V, W, ay, b2, b3, b4, b5, b6, A, b7, b8, az int32
	var b9, r, aA, ca, cb, cc, cd, ce, cf, h, X, cg, aB, ch, aC, Y int32
	var ci, cj, aD, aE, ck, cl, aF, cm, aG, aH, cn, co, aI, cp, l, cq int32
	var cr, cs, Z, ct, aJ, cu, aK, cv, cw, aL int32
	var aM, aN, aa, aO, ab, aP, ac, aQ, ad int64
	aR = m.G0
	g = aR - 32
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(k+48)))
	if aM&-4294967296 == -523986010112 {
		goto q
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+20)) = uint32(aM)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0 + ae
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + ae
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if aT&96 != 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if aU != 1014 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k+56)))
	i = aV
	j = k
r:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -523986010112
	s = 4
	B = g + 24
	af = j + 48
	aN = *(*int64)(unsafe.Add(a, uint32(af)))
	if uint64(aN) < 18446743571198377984 {
		goto f
	}
	t = base.I32_wrap_i64(aN)
	C = t & -1048576
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if aX != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(C)+32))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if aY == 0 {
		goto f
	}
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(aZ)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if a0 == 1 {
		goto s
	}
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, a5, t, a7)
	a = m.M
	b = m.StepsLeft
f:
	aa = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(af))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if c == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ag != j {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(s) < uint32(n) {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ai = a9 + n
	if uint32(ai) < uint32(s) {
		goto j
	}
	H = 5
	I = ai
v:
	if uint32(s) < uint32(n) {
		goto w
	}
	J = n
x:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = J
	if uint32(H) < uint32(I) {
		goto y
	}
	aj = H
z:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aj - J
A:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -523986010112
	u = 5
	ak = j + 56
	aO = *(*int64)(unsafe.Add(a, uint32(ak)))
	if uint64(aO) < 18446743571198377984 {
		goto g
	}
	v = base.I32_wrap_i64(aO)
	D = v & -1048576
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if bf != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(D)+32))
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if bg == 0 {
		goto g
	}
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(bh)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if bi == 1 {
		goto B
	}
C:
	bn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, bn, v, bp)
	a = m.M
	b = m.StepsLeft
g:
	ab = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = ab
	if uint64(ab) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ab)&-1048576)))
	if d == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if al != j {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(u) < uint32(o) {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+196))
	an = br + o
	if uint32(an) < uint32(u) {
		goto k
	}
	L = 6
	N = an
E:
	if uint32(u) < uint32(o) {
		goto F
	}
	O = o
G:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = O
	if uint32(L) < uint32(N) {
		goto H
	}
	ao = L
I:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ao - O
J:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -523986010112
	w = 4
	ap = i + 48
	aP = *(*int64)(unsafe.Add(a, uint32(ap)))
	if uint64(aP) < 18446743571198377984 {
		goto h
	}
	x = base.I32_wrap_i64(aP)
	E = x & -1048576
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if bx != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(E)+32))
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if by == 0 {
		goto h
	}
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(bz)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if bA == 1 {
		goto K
	}
L:
	bF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, bF, x, bH)
	a = m.M
	b = m.StepsLeft
h:
	ac = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = ac
	if uint64(ac) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac)&-1048576)))
	if e == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aq != i {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(w) < uint32(p) {
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	as = bJ + p
	if uint32(as) < uint32(w) {
		goto l
	}
	Q = 5
	R = as
N:
	if uint32(w) < uint32(p) {
		goto O
	}
	S = p
P:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = S
	if uint32(Q) < uint32(R) {
		goto Q
	}
	at = Q
R:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = at - S
S:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -523986010112
	y = 5
	au = i + 56
	aQ = *(*int64)(unsafe.Add(a, uint32(au)))
	if uint64(aQ) < 18446743571198377984 {
		goto i
	}
	z = base.I32_wrap_i64(aQ)
	F = z & -1048576
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if bP != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)+32))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+8))))
	if bQ == 0 {
		goto i
	}
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(bR)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		goto i
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if bS == 1 {
		goto T
	}
U:
	bX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, bX, z, bZ)
	a = m.M
	b = m.StepsLeft
i:
	ad = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(au))) = ad
	if uint64(ad) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad)&-1048576)))
	if f == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if av != i {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(y) < uint32(q) {
		goto V
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ax = b1 + q
	if uint32(ax) < uint32(y) {
		goto m
	}
	U = 6
	V = ax
W:
	if uint32(y) < uint32(q) {
		goto X
	}
	W = q
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = W
	if uint32(U) < uint32(V) {
		goto Z
	}
	ay = U
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ay - W
ab:
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+4)))
	if b8&48 != 0 {
		Z = A
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if b9&48 != 0 {
		l = A
		goto n
	}
	r = A
	aA = az
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if cb != 25437567 {
		l = r
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r&-1048576)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+672))
	ce = *(*int32)(unsafe.Add(a, uint32(aA)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if cd == cf {
		l = r
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if h == 0 {
		goto e
	}
	X = h & -1048576
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if cg != 0 {
		goto e
	}
	aB = X - -64
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB+int32(uint32(h)>>6)&16380-256)))))
	aC = int32(uint32(h) >> 3)
	if int32(uint32(ch)>>(uint(aC)%32))&1 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+32))
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	if ci != 0 {
		goto ad
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cm == 1 {
		goto e
	}
	aG = 1
	aH = aC&131071 + aG
	cn = 0
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB+int32(uint32(aH)>>3)&32764-256)))))
	if int32(uint32(co)>>(uint(aH)%32))&aG == cn {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
e:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if cp&48 == 0 {
		r = h
		aA = aI
		goto ac
	}
	l = h
n:
	cq = *(*int32)(unsafe.Add(a, uint32(l)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	if cr&48 != 0 {
		Z = l
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cs == 25436536 {
		goto ae
	}
	Z = l
p:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if ct&1 != 0 {
		goto af
	}
ae:
	if l1 != 0 {
		goto ag
	}
	aJ = 8637704
ah:
	m.StepsLeft = b - 1
	cu = Fn1953(m, l0, g+20, aJ, 25355320)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		aK = 0
		goto ai
	}
af:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	aK = 1
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	aL = aK
aj:
	m.G0 = g + 32
	m.StepsLeft = b
	return aL
q:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	aL = 1
	goto aj
o:
	aW = *(*int32)(unsafe.Add(a, uint32(k+56)))
	i = k
	j = aW
	goto r
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+68))
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+172)))
	if a2 != a4 {
		goto f
	}
	goto t
ak:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto A
j:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ba != 1 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if bb != 0 {
		goto a
	}
	if ag != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = j
	bd = *(*int32)(unsafe.Add(a, uint32(c)+172))
	be = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(bd) < uint32(be) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	ah = 5
	if uint32(ah) < uint32(n) {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	H = ah
	I = a8 + n
	goto v
w:
	J = s
	goto x
y:
	aj = I
	goto z
al:
	m.StepsLeft = b - 1
	bc = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto ak
	}
	goto am
B:
	bj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+68))
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl+172)))
	if bk != bm {
		goto g
	}
	goto C
an:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto J
k:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bs != 1 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if bt != 0 {
		goto b
	}
	if al != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = j
	bv = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bv) < uint32(bw) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto b
D:
	am = 6
	if uint32(am) < uint32(o) {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+196))
	L = am
	N = bq + o
	goto E
F:
	O = u
	goto G
H:
	ao = N
	goto I
ao:
	m.StepsLeft = b - 1
	bu = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto an
	}
	goto ap
K:
	bB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+68))
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD+172)))
	if bC != bE {
		goto h
	}
	goto L
aq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto S
l:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bK != 1 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if bL != 0 {
		goto c
	}
	if aq != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = i
	bN = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bN) < uint32(bO) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
M:
	ar = 5
	if uint32(ar) < uint32(p) {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Q = ar
	R = bI + p
	goto N
O:
	S = w
	goto P
Q:
	at = R
	goto R
ar:
	m.StepsLeft = b - 1
	bM = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto aq
	}
	goto as
T:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+68))
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV+172)))
	if bU != bW {
		goto i
	}
	goto U
at:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto ab
m:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if b2 != 1 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if b3 != 0 {
		goto d
	}
	if av != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = i
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(b5) < uint32(b6) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto d
V:
	aw = 6
	if uint32(aw) < uint32(q) {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	U = aw
	V = b0 + q
	goto W
X:
	W = y
	goto Y
Z:
	ay = V
	goto aa
au:
	m.StepsLeft = b - 1
	b4 = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		goto at
	}
	goto av
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aD = 7
	aE = h & aD
	if aE == aD {
		goto aw
	}
	aF = aE
ax:
	m.StepsLeft = b - 1
	Fn3508(m, cj, h&-8, aF)
	a = m.M
	b = m.StepsLeft
	goto e
aw:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck<<2)+uint32(_consts[2])))
	aF = cl
	goto ax
ag:
	aJ = l2 + 16
	goto ah
}
func Fn1966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, g, k, ae, aS, aT, aU, aV, aW, i, j, s, B, af, t, C int32
	var aX, G, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, c, ag, n, ah int32
	var a8, a9, ai, H, I, J, aj, ba, bb, bc, bd, be, u, ak, v, D int32
	var bf, K, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, d, al, o, am int32
	var bq, br, an, L, N, O, ao, bs, bt, bu, bv, bw, w, ap, x, E int32
	var bx, P, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, e, aq, p, ar int32
	var bI, bJ, as, Q, R, S, at, bK, bL, bM, bN, bO, y, au, z, F int32
	var bP, T, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, f, av, q, aw int32
	var b0, b1, ax, U, V, W, ay, b2, b3, b4, b5, b6, A, b7, b8, az int32
	var b9, r, aA, ca, cb, cc, cd, ce, cf, h, X, cg, aB, ch, aC, Y int32
	var ci, cj, aD, aE, ck, cl, aF, cm, aG, aH, cn, co, aI, cp, l, cq int32
	var cr, cs, Z, ct, aJ, cu, aK, cv, cw, aL int32
	var aM, aN, aa, aO, ab, aP, ac, aQ, ad int64
	aR = m.G0
	g = aR - 32
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(k+48)))
	if aM&-4294967296 == -523986010112 {
		goto q
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+20)) = uint32(aM)
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0 + ae
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + ae
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if aT&96 != 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if aU != 1014 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k+56)))
	i = aV
	j = k
r:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -523986010112
	s = 4
	B = g + 24
	af = j + 48
	aN = *(*int64)(unsafe.Add(a, uint32(af)))
	if uint64(aN) < 18446743571198377984 {
		goto f
	}
	t = base.I32_wrap_i64(aN)
	C = t & -1048576
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if aX != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(C)+32))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if aY == 0 {
		goto f
	}
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(aZ)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if a0 == 1 {
		goto s
	}
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, a5, t, a7)
	a = m.M
	b = m.StepsLeft
f:
	aa = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(af))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if c == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ag != j {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(s) < uint32(n) {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ai = a9 + n
	if uint32(ai) < uint32(s) {
		goto j
	}
	H = 5
	I = ai
v:
	if uint32(s) < uint32(n) {
		goto w
	}
	J = n
x:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = J
	if uint32(H) < uint32(I) {
		goto y
	}
	aj = H
z:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aj - J
A:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -523986010112
	u = 5
	ak = j + 56
	aO = *(*int64)(unsafe.Add(a, uint32(ak)))
	if uint64(aO) < 18446743571198377984 {
		goto g
	}
	v = base.I32_wrap_i64(aO)
	D = v & -1048576
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if bf != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(D)+32))
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if bg == 0 {
		goto g
	}
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(bh)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if bi == 1 {
		goto B
	}
C:
	bn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, bn, v, bp)
	a = m.M
	b = m.StepsLeft
g:
	ab = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = ab
	if uint64(ab) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ab)&-1048576)))
	if d == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if al != j {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(u) < uint32(o) {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+196))
	an = br + o
	if uint32(an) < uint32(u) {
		goto k
	}
	L = 6
	N = an
E:
	if uint32(u) < uint32(o) {
		goto F
	}
	O = o
G:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = O
	if uint32(L) < uint32(N) {
		goto H
	}
	ao = L
I:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ao - O
J:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -523986010112
	w = 4
	ap = i + 48
	aP = *(*int64)(unsafe.Add(a, uint32(ap)))
	if uint64(aP) < 18446743571198377984 {
		goto h
	}
	x = base.I32_wrap_i64(aP)
	E = x & -1048576
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if bx != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(E)+32))
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if by == 0 {
		goto h
	}
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(bz)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if bA == 1 {
		goto K
	}
L:
	bF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, bF, x, bH)
	a = m.M
	b = m.StepsLeft
h:
	ac = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = ac
	if uint64(ac) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac)&-1048576)))
	if e == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aq != i {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(w) < uint32(p) {
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	as = bJ + p
	if uint32(as) < uint32(w) {
		goto l
	}
	Q = 5
	R = as
N:
	if uint32(w) < uint32(p) {
		goto O
	}
	S = p
P:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = S
	if uint32(Q) < uint32(R) {
		goto Q
	}
	at = Q
R:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = at - S
S:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -523986010112
	y = 5
	au = i + 56
	aQ = *(*int64)(unsafe.Add(a, uint32(au)))
	if uint64(aQ) < 18446743571198377984 {
		goto i
	}
	z = base.I32_wrap_i64(aQ)
	F = z & -1048576
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if bP != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)+32))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+8))))
	if bQ == 0 {
		goto i
	}
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(bR)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		goto i
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if bS == 1 {
		goto T
	}
U:
	bX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, bX, z, bZ)
	a = m.M
	b = m.StepsLeft
i:
	ad = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(au))) = ad
	if uint64(ad) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad)&-1048576)))
	if f == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if av != i {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(y) < uint32(q) {
		goto V
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ax = b1 + q
	if uint32(ax) < uint32(y) {
		goto m
	}
	U = 6
	V = ax
W:
	if uint32(y) < uint32(q) {
		goto X
	}
	W = q
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = W
	if uint32(U) < uint32(V) {
		goto Z
	}
	ay = U
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ay - W
ab:
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+4)))
	if b8&48 != 0 {
		Z = A
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if b9&48 != 0 {
		l = A
		goto n
	}
	r = A
	aA = az
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if cb != 25437567 {
		l = r
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r&-1048576)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+672))
	ce = *(*int32)(unsafe.Add(a, uint32(aA)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if cd == cf {
		l = r
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if h == 0 {
		goto e
	}
	X = h & -1048576
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if cg != 0 {
		goto e
	}
	aB = X - -64
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB+int32(uint32(h)>>6)&16380-256)))))
	aC = int32(uint32(h) >> 3)
	if int32(uint32(ch)>>(uint(aC)%32))&1 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+32))
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	if ci != 0 {
		goto ad
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cm == 1 {
		goto e
	}
	aG = 1
	aH = aC&131071 + aG
	cn = 0
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB+int32(uint32(aH)>>3)&32764-256)))))
	if int32(uint32(co)>>(uint(aH)%32))&aG == cn {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
e:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if cp&48 == 0 {
		r = h
		aA = aI
		goto ac
	}
	l = h
n:
	cq = *(*int32)(unsafe.Add(a, uint32(l)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	if cr&48 != 0 {
		Z = l
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cs == 25436536 {
		goto ae
	}
	Z = l
p:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if ct&1 != 0 {
		goto af
	}
ae:
	if l1 != 0 {
		goto ag
	}
	aJ = 8637704
ah:
	m.StepsLeft = b - 1
	cu = Fn1951(m, l0, g+20, aJ)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		aK = 0
		goto ai
	}
af:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	aK = 1
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	aL = aK
aj:
	m.G0 = g + 32
	m.StepsLeft = b
	return aL
q:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	aL = 1
	goto aj
o:
	aW = *(*int32)(unsafe.Add(a, uint32(k+56)))
	i = k
	j = aW
	goto r
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+68))
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+172)))
	if a2 != a4 {
		goto f
	}
	goto t
ak:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto A
j:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ba != 1 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if bb != 0 {
		goto a
	}
	if ag != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = j
	bd = *(*int32)(unsafe.Add(a, uint32(c)+172))
	be = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(bd) < uint32(be) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	ah = 5
	if uint32(ah) < uint32(n) {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	H = ah
	I = a8 + n
	goto v
w:
	J = s
	goto x
y:
	aj = I
	goto z
al:
	m.StepsLeft = b - 1
	bc = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto ak
	}
	goto am
B:
	bj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+68))
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl+172)))
	if bk != bm {
		goto g
	}
	goto C
an:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto J
k:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bs != 1 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if bt != 0 {
		goto b
	}
	if al != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = j
	bv = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bv) < uint32(bw) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto b
D:
	am = 6
	if uint32(am) < uint32(o) {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+196))
	L = am
	N = bq + o
	goto E
F:
	O = u
	goto G
H:
	ao = N
	goto I
ao:
	m.StepsLeft = b - 1
	bu = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto an
	}
	goto ap
K:
	bB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+68))
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD+172)))
	if bC != bE {
		goto h
	}
	goto L
aq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto S
l:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bK != 1 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if bL != 0 {
		goto c
	}
	if aq != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = i
	bN = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bN) < uint32(bO) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
M:
	ar = 5
	if uint32(ar) < uint32(p) {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Q = ar
	R = bI + p
	goto N
O:
	S = w
	goto P
Q:
	at = R
	goto R
ar:
	m.StepsLeft = b - 1
	bM = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto aq
	}
	goto as
T:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+68))
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV+172)))
	if bU != bW {
		goto i
	}
	goto U
at:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto ab
m:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if b2 != 1 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if b3 != 0 {
		goto d
	}
	if av != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = i
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(b5) < uint32(b6) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto d
V:
	aw = 6
	if uint32(aw) < uint32(q) {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	U = aw
	V = b0 + q
	goto W
X:
	W = y
	goto Y
Z:
	ay = V
	goto aa
au:
	m.StepsLeft = b - 1
	b4 = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		goto at
	}
	goto av
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aD = 7
	aE = h & aD
	if aE == aD {
		goto aw
	}
	aF = aE
ax:
	m.StepsLeft = b - 1
	Fn3508(m, cj, h&-8, aF)
	a = m.M
	b = m.StepsLeft
	goto e
aw:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck<<2)+uint32(_consts[2])))
	aF = cl
	goto ax
ag:
	aJ = l2 + 16
	goto ah
}
func Fn2033(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, e, v, w, f, x, y, g, z int64
	_, _ = j, p
	c = m.G0
	b = c + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = d - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	u = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if l == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		v = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == v {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = d - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	w = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if r == 0 {
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		x = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == x {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if t == 0 {
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(b)+24))
		z = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if g == z {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+48)) = g
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn2186(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, q, r, f, d, s, l, g, F, t, u, v, w, h int32
	var x, y, G, i, n, H, z, A, o, B, C, j, D, E, I, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == l0+12 {
		f = 4
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		f = 1
		goto b
	}
	if 268435455 < uint32(e) {
		goto d
	}
	k = 1
	q = 3
	r = e << (uint(q) % 32)
	f = e<<(uint(k)%32) | base.B2i32(uint32(q) < uint32(k<<(uint(0-base.I32_clz(r-k))%32)-r))
b:
	m.StepsLeft = a - 1
	d = Fn1061(m, f<<2)
	b = m.M
	a = m.StepsLeft
	if l0+12 == c {
		goto e
	}
	if d == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if G == 0 {
		p = c
		goto c
	}
	i = c
	n = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	*(*int32)(unsafe.Add(b, uint32(n))) = H
	z = 4
	A = i + z
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	C = o + B<<2
	if uint32(A) < uint32(C) {
		i = A
		n = n + z
		goto g
	}
	if B == 0 {
		goto h
	}
	j = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	if D != 0 {
		goto j
	}
k:
	E = j + 4
	if uint32(E) < uint32(C) {
		j = E
		goto i
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = I
c:
	m.StepsLeft = a - 1
	Fn1062(m, p)
	b = m.M
	a = m.StepsLeft
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a
	return 0
e:
	if d == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if s == 0 {
		goto a
	}
	l = d
	g = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	*(*int32)(unsafe.Add(b, uint32(l))) = F
	t = 4
	u = g + t
	if uint32(u) < uint32(c+s<<2) {
		l = l + t
		g = u
		goto m
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = w
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	if x != 0 {
		goto o
	}
p:
	y = h + 4
	if uint32(y) < uint32(w+v<<2) {
		h = y
		goto n
	}
	goto a
l:
	m.StepsLeft = a
	return 0
o:
	m.StepsLeft = a - 1
	Fn1062(m, x)
	b = m.M
	a = m.StepsLeft
	goto p
f:
	m.StepsLeft = a
	return 0
h:
	p = o
	goto c
j:
	m.StepsLeft = a - 1
	Fn1062(m, D)
	b = m.M
	a = m.StepsLeft
	goto k
}
func Fn2361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, d, n, o, ao, ap, aq, D, ar, h, E, p, as, F, i, G int32
	var H, I, q, at, J, K, L, l, r, s, t, N, O, P, u, Q int32
	var v, R, S, w, x, T, U, y, V, z, W, f, g, X, Y, au int32
	var Z, aa, av, aw, ax, ay, ab, az, c, aA, ac, ad, aB, aC, ae, A int32
	var af, aD, ag, aE, aF, aG, aH, e, ah, ai, j int32
	var B, aj, ak, al, aI, k, aJ, aK, aL, am, C int64
	an = m.G0
	d = an - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	n = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(base.B2i32(B == -506806140923))
	if B&-4294967296 != -498216206336 {
		goto f
	}
	o = base.I32_wrap_i64(B)
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == 25394792 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if ax&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ay = Fn5044(m, l0, 1301, 1303, d+4)
	a = m.M
	b = m.StepsLeft
	j = ay
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return j
i:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = d + 4
	az = m.G0
	c = az - 32
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aA - 16
	am = *(*int64)(unsafe.Add(a, uint32(ac)))
	if am&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	A = Fn6416(m, l0, 1, ac, 25355324)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = c + 32
	j = 0
	goto d
h:
	if l1 != 0 {
		goto l
	}
	D = 8637704
m:
	aj = *(*int64)(unsafe.Add(a, uint32(D)))
	ak = aj & -4294967296
	if ak == -498216206336 {
		goto g
	}
	if ak == -485331304448 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	j = 1
	goto d
g:
	al = *(*int64)(unsafe.Add(a, uint32(o+16)))
	if al&-4294967296 == -523986010112 {
		goto b
	}
	h = base.I32_wrap_i64(al)
	if h == 0 {
		goto b
	}
	if l1 == 0 {
		goto i
	}
	aI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aI
	E = d + 16
	p = 0
	as = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if as == p {
		f = p
		g = p
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(d+24)))
	F = base.I32_wrap_i64(k)
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	H = 32 - G
	if i != 0 {
		goto p
	}
	I = 0
q:
	q = i + I<<2
	if k&-4294967296 == -485331304448 {
		goto r
	}
	J = -1640531527
	K = (base.I32_wrap_i64(int64(uint64(k)>>32)) ^ base.I32_rotl(F*J, int32(5))) * J
s:
	L = K * -1640531527
	if uint32(L) <= 1 {
		goto t
	}
	l = L & -2
u:
	r = int32(uint32(l) >> (uint(G) % 32))
	s = q + r<<4
	t = i + r<<2
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if N == 0 {
		f = s
		g = t
		goto c
	}
	if l == N&-2 {
		goto v
	}
w:
	O = -1
	P = int32(int64(O<<(uint(H)%32)) ^ int64(O))
	u = P & (r + 1)
	Q = q + u<<4
	v = i + u<<2
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if R == 0 {
		f = Q
		g = v
		goto c
	}
	S = u
	w = 2
	x = Q
	T = R
	U = v
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == T&-2 {
		goto y
	}
z:
	y = (S + w) & P
	V = q + y<<4
	z = i + y<<2
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if W != 0 {
		S = y
		w = w + 1
		x = V
		T = W
		U = z
		goto x
	}
	f = V
	g = z
c:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(au) < 2 {
		goto b
	}
	Z = X + 8
	m.StepsLeft = b - 1
	Fn2363(m, h, Z)
	a = m.M
	b = m.StepsLeft
	aa = 1
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(av) <= uint32(aa) {
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aL
	j = aa
	goto d
l:
	D = n
	goto m
n:
	ar = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aj))+4))
	if ar != -2 {
		goto g
	}
	goto o
b:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	j = 1
	goto d
p:
	I = int32(1) << (uint(H) % 32)
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(F)+8))
	K = at
	goto s
t:
	l = -2
	goto u
v:
	aJ = *(*int64)(unsafe.Add(a, uint32(s)))
	if aJ == k {
		f = s
		g = t
		goto c
	}
	goto w
y:
	aK = *(*int64)(unsafe.Add(a, uint32(x)))
	if aK == k {
		f = x
		g = U
		goto c
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	af = Fn5683(m, l0, ad, c+28)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto B
	}
C:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	if ah == ai {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto e
j:
	ad = base.I32_wrap_i64(am)
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	ae = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(ae == 25515568)|base.B2i32(ae == 25515592) != 0 {
		goto A
	}
	goto k
B:
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = *(*int64)(unsafe.Add(a, uint32(aD-8)))
	if 18446743528248705024 <= uint64(C) {
		goto D
	}
	ag = 0
E:
	switch ag {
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
	*(*int32)(unsafe.Add(a, _consts[112])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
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
	aE = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C))))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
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
	ag = base.I32_wrap_i64(int64(uint64(C)>>32)) & 15
	goto E
}
func Fn2447(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var h, b, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, d, e, L, f, i int32
	var j, N, k int32
	var g int64
	h = 0
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.I32_wrap_i64(g) != 7 {
		goto a
	}
	b = base.I32_wrap_i64(int64(uint64(g) >> 32))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch l - 67 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 10:
		goto e
	case 13:
		goto f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.StepsLeft = c
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[125])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if L != 0 {
		goto g
	}
	k = h
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = c
	return
f:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if F != 83 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if G != 84 {
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if H != 56 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if I != 80 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if J != 68 {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if K != 84 {
		goto a
	}
	d = 3
	goto b
e:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if z != 83 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if A != 84 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if B != 55 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if C != 77 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if D != 68 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if E != 84 {
		goto a
	}
	d = 2
	goto b
d:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if t != 83 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if u != 84 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if v != 53 {
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if w != 69 {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if x != 68 {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if y != 84 {
		goto a
	}
	d = 1
	goto b
c:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if n != 83 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if o != 84 {
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if p != 54 {
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if q != 67 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if r != 68 {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if s != 84 {
		goto a
	}
	d = 0
	goto b
g:
	f = e + 2
	i = h
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = i + 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if N != 0 {
		f = f + 2
		i = j
		goto i
	}
	k = j
	goto h
}
func Fn2453(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, o, K, p, L, q, r, s, N, O, t, P, u, v, c, w int32
	var x, y, f, z, A, e, g, h, B, Q, C, D, i, E, F, j int32
	var G, k, H, R, l, I, J, d, S, T, U int32
	n = l0 & -1048576
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	K = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if K != 4 {
		goto b
	}
	p = n - -64
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(l0)>>6)&16380-256)))))
	q = int32(uint32(l0) >> 3)
	if int32(uint32(L)>>(uint(q)%32))&1 != 0 {
		goto b
	}
	r = 1
	s = q&131071 + r
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(s)>>3)&32764-256)))))
	if int32(uint32(N)>>(uint(s)%32))&r == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if O&8 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if t != 0 {
		goto e
	}
	u = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(o)+1324))
	c = *(*int32)(unsafe.Add(a, uint32(v)+48))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+40)))
	x = 32 - w
	if c != 0 {
		goto g
	}
	y = 0
h:
	f = c + y<<2
	z = -2
	A = l0 * -480352335
	if uint32(A) <= 1 {
		goto i
	}
	e = A & z
j:
	g = int32(uint32(e) >> (uint(w) % 32))
	h = f + g<<3
	B = *(*int32)(unsafe.Add(a, uint32(c+g<<2)))
	if B == 0 {
		d = h
		goto a
	}
	if e == B&-2 {
		goto k
	}
l:
	C = -1
	D = int32(int64(C<<(uint(x)%32)) ^ int64(C))
	i = D & (g + 1)
	E = f + i<<3
	F = *(*int32)(unsafe.Add(a, uint32(c+i<<2)))
	if F == 0 {
		d = E
		goto a
	}
	j = 2
	G = i
	k = E
	H = F
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == H&-2 {
		goto n
	}
c:
	l = (j + G) & D
	I = f + l<<3
	J = *(*int32)(unsafe.Add(a, uint32(c+l<<2)))
	if J != 0 {
		j = j + 1
		G = l
		k = I
		H = J
		goto m
	}
	d = I
a:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S+16)))
	U = *(*int32)(unsafe.Add(a, uint32(T+(l1-u)<<2)+16))
	m.StepsLeft = b
	return base.B2i32(U != 0)
d:
	m.StepsLeft = b
	return 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = P + 33
	goto f
g:
	y = int32(1) << (uint(x) % 32)
	goto h
i:
	e = z
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q == l0 {
		d = h
		goto a
	}
	goto l
n:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R == l0 {
		d = k
		goto a
	}
	goto c
	goto c
}
func Fn2539(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, h, d, e, Y, Z, w, aa, ab, ac, x, ad, ae, af, ag, ah int32
	var ai, aj, ak, f, i, y, n, al, am, an, ao, ap, aq, ar, as, at int32
	var au, z, c, av, aw, ax, g, A, o, B, j, C, D, E, F, p int32
	var G, H, I, ay, J, K, L, N, O, q, r, s, P, az, Q, R int32
	var S, t, u, T, aA, aB, U, V, aC, aD, k, aE int32
	var l, W, v int64
	_ = aE
	X = m.G0
	h = X - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	e = d & -1048576
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d-8)))
	w = Z & -4
f:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if ab == 0 {
		goto b
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ac)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if ad == 1 {
		goto g
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, ai, d, ak)
	a = m.M
	b = m.StepsLeft
b:
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(l) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(l)
	i = f & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y == 0 {
		goto i
	}
	c = y
j:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if av != 1 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l0 == aw {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = -2
	o = *(*int32)(unsafe.Add(a, uint32(h+12)))
	B = o * -480352335
	if uint32(B) <= 1 {
		goto l
	}
	j = B & A
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = int32(uint32(j) >> (uint(C) % 32))
	E = D << 2
	F = g + E
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if p == 0 {
		goto a
	}
	G = 32 - C
	if g != 0 {
		goto n
	}
	H = 0
o:
	I = g + H<<2
	if j == p&-2 {
		goto p
	}
q:
	J = -1
	K = int32(int64(J<<(uint(G)%32)) ^ int64(J))
	L = K & (D + 1)
	N = g + L<<2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto a
	}
	q = 2
	r = O
	s = L
	P = N
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == r&-2 {
		goto s
	}
t:
	Q = (q + s) & K
	R = g + Q<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		q = q + 1
		r = S
		s = Q
		P = R
		goto r
	}
a:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 16
	m.StepsLeft = b
	return
e:
	w = e + 32
	goto f
g:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if af != ah {
		goto b
	}
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if al == 0 {
		goto a
	}
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(am)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		v = l
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if an == 1 {
		goto u
	}
v:
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, as, f, au)
	a = m.M
	b = m.StepsLeft
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(W) < 18446743571198377984 {
		goto a
	}
	v = W
c:
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if z == 0 {
		goto a
	}
	c = z
	goto j
u:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq+172)))
	if ap != ar {
		v = l
		goto c
	}
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto a
l:
	j = A
	goto m
n:
	H = int32(1) << (uint(G) % 32)
	goto o
d:
	if uint32(t) < 2 {
		goto a
	}
	if t&1 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
x:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = 1
	V = aB - U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD != 0 {
		goto y
	}
	k = 0
z:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(V)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
p:
	ay = *(*int32)(unsafe.Add(a, uint32(E+I)))
	if ay == o {
		t = p
		u = F
		goto d
	}
	goto q
s:
	az = *(*int32)(unsafe.Add(a, uint32(I+s<<2)))
	if az == o {
		t = r
		u = P
		goto d
	}
	goto t
w:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA + T
	goto x
y:
	k = U << (uint(32-aC) % 32)
	goto z
}
func Fn2610(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, i, C, c, l, n, f, o, D, p, E, F, q, G, H, j int32
	var d, r, s, g, t, I, u, J, K, v, L, N, k, e, w, x int32
	var h, y, O, z, P, Q, A, R int32
	B = m.G0
	i = B - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = *(*int32)(unsafe.Add(a, uint32(l0)))
			l = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = l
			n = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = n
			if f != 0 {
				if f != 0 {
					*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
					o = *(*int32)(unsafe.Add(a, uint32(f)))
					*(*int32)(unsafe.Add(a, uint32(f))) = 0
					if o != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, o)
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
				D = *(*int32)(unsafe.Add(a, uint32(l0)))
				p = D
			} else {
				p = n
			}
			if p == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
			} else {
			}
			E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			F = *(*int32)(unsafe.Add(a, uint32(c)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E + (c - F)
			*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
			if c != 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
				if q != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, q)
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
			G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if G != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H != 0 {
		j = l0 + 8
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			d = *(*int32)(unsafe.Add(a, uint32(j)))
			r = 0
			*(*int32)(unsafe.Add(a, uint32(j))) = r
			s = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			g = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = s
			if g != 0 {
				if g != 0 {
					*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
					t = *(*int32)(unsafe.Add(a, uint32(g)))
					*(*int32)(unsafe.Add(a, uint32(g))) = 0
					if t != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, t)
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
				I = *(*int32)(unsafe.Add(a, uint32(j)))
				u = I
			} else {
				u = s
			}
			if u == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
			} else {
			}
			J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			K = *(*int32)(unsafe.Add(a, uint32(d)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J + (d - K)
			*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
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
			L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if L != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N != 0 {
		k = l0 + 16
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			e = *(*int32)(unsafe.Add(a, uint32(k)))
			w = 0
			*(*int32)(unsafe.Add(a, uint32(k))) = w
			x = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = w
			h = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = x
			if h != 0 {
				if h != 0 {
					*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
					y = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int32)(unsafe.Add(a, uint32(h))) = 0
					if y != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, y)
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
				O = *(*int32)(unsafe.Add(a, uint32(k)))
				z = O
			} else {
				z = x
			}
			if z == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
			} else {
			}
			P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P + (e - Q)
			*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
			if e != 0 {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
				A = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(e))) = 0
				if A != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, A)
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
			R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			if R != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = i + 16
	m.StepsLeft = b
	return
}
func Fn2629(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, p, t, e, u, v, f, h, i, j, w, x, k, y int32
	var z, d, A, l, B, C, D, g, q, E, F, G, H, I, J, K int32
	var L, N, O, P, n, Q, o int32
	var R, S int64
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	R = *(*int64)(unsafe.Add(a, uint32(l0+s<<5+628)))
	if l1 == 536870925 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	u = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(u) <= 23 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = (0-h)&7 + h
	j = i + 24
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(w) < uint32(j))|base.B2i32(uint32(j) < uint32(h)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	if i != 0 {
		d = i
		goto b
	}
a:
	m.StepsLeft = b - 1
	x = Fn2611(m, e, 24)
	a = m.M
	b = m.StepsLeft
	k = x
i:
	if k != 0 {
		d = k
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+73)) = uint8(z)
	o = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(p)+168))
	*(*int32)(unsafe.Add(a, uint32(p)+168)) = t + 1
	goto g
b:
	A = 1030
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = R
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	C = B & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if D != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&7 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if q != G {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+460))
	J = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if J == 0 {
		goto d
	}
e:
	K = *(*int32)(unsafe.Add(a, uint32(q)+24))
	L = *(*int32)(unsafe.Add(a, uint32(g)+160))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	S = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	n = 0
	m.StepsLeft = b - 1
	Q = Fn3150(m, O, N, l1, n, L, K, c)
	a = m.M
	b = m.StepsLeft
	if Q == n {
		o = n
		goto c
	}
d:
	o = d
	goto c
h:
	m.StepsLeft = b - 1
	v = Fn2612(m, e, 24)
	a = m.M
	b = m.StepsLeft
	k = v
	goto i
}
func Fn2667(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, f, r, y, z, A, g, k, h, B, C, s, l, t, u int32
	var v, D, E, i, F, G, j, n, o, p, H, I, q, J, K, c int32
	var L, N, O, e int32
	var w, P int64
	d = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	r = l0 + 628
	y = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = *(*int64)(unsafe.Add(a, uint32(r+y<<5)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	m.StepsLeft = b - 1
	z = Fn2692(m, l0, l1, f+12)
	a = m.M
	b = m.StepsLeft
	if z == d {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(A)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(w), 295, 0)
	a = m.M
	b = m.StepsLeft
	e = d
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b - 1
	D = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		e = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = *(*int64)(unsafe.Add(a, uint32(r+E<<5)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	F = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(F) <= 19 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = (0-n)&7 + n
	p = o + 20
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(H) < uint32(p))|base.B2i32(uint32(p) < uint32(n)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	if o != 0 {
		c = o
		goto d
	}
c:
	m.StepsLeft = b - 1
	I = Fn2611(m, i, 20)
	a = m.M
	b = m.StepsLeft
	q = I
i:
	if q != 0 {
		c = q
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+73)) = uint8(K)
	e = 0
	goto a
e:
	if g != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 238, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
j:
	h = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if B == 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if s != 0 {
		h = s
		goto l
	}
	goto k
m:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C == k {
		goto b
	}
	goto n
f:
	l = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if int32(1)<<(uint(t)%32)&212488 != 0 {
		goto p
	}
	u = 0
q:
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if v != 0 {
		l = v
		goto o
	}
	goto g
p:
	u = base.B2i32(uint32(t) <= 17)
	goto q
d:
	L = 1055
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = N & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = P&-4294967296 | w&4294967295
	e = c
	goto a
h:
	m.StepsLeft = b - 1
	G = Fn2612(m, i, 20)
	a = m.M
	b = m.StepsLeft
	q = G
	goto i
}
func Fn2798(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, q, r, G, V, W, X, ar, as, s, Y, H, I, Z, at, au int32
	var av, aa, aw, ax, ay, az, aA, J, f, ab, c, g, d, j, aB, k int32
	var aC, l, aD, t, aE, u, ac, v, K, ad, ae, w, L, aF, N, x int32
	var O, P, af, ag, h, i, e, n, aG, o, aH, p, aI, y, aJ, z int32
	var ah, A, Q, ai, aj, B, R, aK, S, C, T, U, ak, aL, al, am int32
	var an, D, aM, aN, ao, aO, E, aP, ap, F int32
	_, _ = aF, aK
	aq = m.G0
	q = aq - 16
	m.G0 = q
	r = l0 + 624
	G = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V = r + G<<5
	W = l0 + 936
	X = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if X != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ax = Fn3341(m, W, q+15, 1)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	az = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	J = aA
	f = az
	ab = ay + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (J - 1) & 3
	c = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(g) < uint32(d) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = q + 16
	m.StepsLeft = b
	return F
i:
	F = 0
	goto a
l:
	ap = 0
	m.StepsLeft = b - 1
	Fn11114(m, W, 134, ap, 1)
	a = m.M
	b = m.StepsLeft
	F = ap
	goto a
m:
	aO = m.G0
	E = aO - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	m.StepsLeft = b - 1
	aP = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = aP
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	aN = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto n
	}
	ao = 0
o:
	F = ao
	goto a
c:
	am = al & 255
	if int32(1)<<(uint(am)%32)&16391 != 0 {
		goto p
	}
	an = 0
q:
	if an != 0 {
		goto b
	}
	D = 0
	m.StepsLeft = b - 1
	aM = Fn2780(m, l0, D, l1, 1, D)
	a = m.M
	b = m.StepsLeft
	if aM == D {
		F = D
		goto a
	}
	goto b
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	s = ar - as
	Y = s + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(H) <= uint32(Y) {
		goto l
	}
	if uint32(H) <= uint32(s) {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(V)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	at = *(*int32)(unsafe.Add(a, uint32(Z+s<<2)))
	if uint32(I) < uint32(at) {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(Z+Y<<2)))
	if !(uint32(au) <= uint32(I)) {
		av = int32(*(*uint8)(unsafe.Add(a, uint32(r+(G+1)&3<<5))))
		al = av
		goto c
	}
r:
	aa = (G + 1) & 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r+aa<<5))))
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(aw)
	J = aa
	f = I
	ab = X
	goto j
d:
	ag = r + J<<5
	h = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(e) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn10874(m, w, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn10874(m, t, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, l, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, k, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(j+g<<2)))
	if uint32(aB) <= uint32(f) {
		goto x
	}
	u = 0
y:
	ac = d - 2
	if uint32(ac) <= uint32(u) {
		goto z
	}
	v = u
	K = ac
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = int32(uint32(K-v)>>(uint(ad)%32)) + v
	w = ae + ad
	if uint32(d) <= uint32(w) {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(j+w<<2)))
	aF = base.B2i32(uint32(f) < uint32(L))
	if uint32(f) < uint32(L) {
		goto B
	}
	N = K
C:
	if uint32(f) < uint32(L) {
		goto D
	}
	x = w
E:
	if uint32(x) < uint32(N) {
		v = x
		K = N
		goto A
	}
	O = x
F:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = O
	P = O
e:
	af = P
	goto d
x:
	k = g + 1
	if uint32(d) <= uint32(k) {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j+k<<2)))
	if uint32(f) < uint32(aC) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = k
	l = g + 2
	if uint32(d) <= uint32(l) {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j+l<<2)))
	if uint32(f) < uint32(aD) {
		P = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = l
	t = g + 3
	if uint32(d) <= uint32(t) {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j+t<<2)))
	if uint32(f) < uint32(aE) {
		P = l
		goto e
	}
	u = t
	goto y
G:
	af = g
	goto d
z:
	O = u
	goto F
B:
	N = ae
	goto C
D:
	x = v
	goto E
f:
	if af != ak {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	al = aL
	goto c
H:
	m.StepsLeft = b - 1
	Fn10874(m, B, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn10874(m, y, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn10874(m, p, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn10874(m, o, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(n+i<<2)))
	if uint32(aG) <= uint32(h) {
		goto L
	}
	z = 0
M:
	ah = e - 2
	if uint32(ah) <= uint32(z) {
		goto N
	}
	A = z
	Q = ah
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = int32(uint32(Q-A)>>(uint(ai)%32)) + A
	B = aj + ai
	if uint32(e) <= uint32(B) {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(n+B<<2)))
	aK = base.B2i32(uint32(h) < uint32(R))
	if uint32(h) < uint32(R) {
		goto P
	}
	S = Q
Q:
	if uint32(h) < uint32(R) {
		goto R
	}
	C = B
S:
	if uint32(C) < uint32(S) {
		A = C
		Q = S
		goto O
	}
	T = C
T:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = T
	U = T
g:
	ak = U
	goto f
L:
	o = i + 1
	if uint32(e) <= uint32(o) {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if uint32(h) < uint32(aH) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	p = i + 2
	if uint32(e) <= uint32(p) {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n+p<<2)))
	if uint32(h) < uint32(aI) {
		U = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = p
	y = i + 3
	if uint32(e) <= uint32(y) {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n+y<<2)))
	if uint32(h) < uint32(aJ) {
		U = p
		goto g
	}
	z = y
	goto M
U:
	ak = i
	goto f
N:
	T = z
	goto T
P:
	S = aj
	goto Q
R:
	C = A
	goto S
p:
	an = base.B2i32(uint32(am) <= 14)
	goto q
n:
	ao = 4
	goto o
}
func Fn2830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, p, q, r, s, e, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, f, G, H, g, h, i, j, I, J int32
	var k int32
	if l1 == 27 {
		goto e
	}
f:
	if (l1-21)&-7 != 0 {
		goto g
	}
	d = 0
h:
	if d == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if t != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if u == 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = x
b:
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if y != 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if z == 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = C
c:
	D = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if D == 1 {
		goto a
	}
	if uint32(l1-15) <= 4 {
		goto j
	}
	i = l1 & -2
	if i == 30 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = J
	if base.B2i32(i != 28)|l5 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = 158
a:
	m.StepsLeft = b
	return 1
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+33)))
	o = n & 65023
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(o)
	goto f
g:
	d = l4
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if p != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = 0
	m.StepsLeft = b - 1
	Fn2623(m, q, r, s, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return e
j:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if G&1 == 0 {
		goto m
	}
n:
	switch l1 - 16 {
	case 0:
		g = 172
		goto d
	default:
		goto a
	case 2:
		goto o
	}
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	if H&64 == 0 {
		goto a
	}
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = E
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = h
	m.StepsLeft = b
	return h
o:
	g = 173
	goto d
k:
	if l5 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = 158
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = j
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = I
	m.StepsLeft = b
	return j
l:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = 159
	m.StepsLeft = b
	return k
}
func Fn2831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, N, O, t, l, P, u, Q, e, v, w, x, i, j, R int32
	var S, k, n, y, z, T, U, V, o, W, f, A, B, X, Y, C int32
	var D, g, p, Z, E, aa, ab, ac, ad, ae, c, F, af, ag, ah, q int32
	var G, r, s, H, ai, I, h int32
	var J, K int64
	L = m.G0
	d = L - 32
	m.G0 = d
	switch l3 - 11 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	t = 28
	l = 255
	if base.B2i32(uint32((l3-t)&l) < uint32(t))|base.B2i32(uint32((l3-73)&l) < 6)|(base.B2i32(l3 == 17)|base.B2i32(uint32((l3-56)&l) < 16)) != 0 {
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
		goto j
	}
	u = 8573029
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	m.StepsLeft = b - 1
	Fn11114(m, l0, 258, d+16, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return h
i:
	m.StepsLeft = b - 1
	O = Fn2816(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	h = O
	goto a
h:
	m.StepsLeft = b - 1
	N = Fn2815(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	h = N
	goto a
c:
	Q = m.G0
	e = Q - 32
	m.G0 = e
	v = l0 + 624
	w = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = w << 5
	i = v + x
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((j-17)&255) <= 1 {
		goto l
	}
	m.StepsLeft = b - 1
	Y = Fn3364(m, j&255)
	a = m.M
	b = m.StepsLeft
	C = j
	D = x
	g = Y
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0+D+628)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if aa&1 == 0 {
		goto n
	}
o:
	if g == 536871040 {
		goto p
	}
	if g != 536870925 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8432773
	m.StepsLeft = b - 1
	ac = Fn2688(m, l0, p, 171, e)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto d
	}
	c = 536870925
e:
	m.G0 = e + 32
	if c == 0 {
		h = c
		goto a
	}
	if c == 536870925 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q = ah << 5
	J = *(*int64)(unsafe.Add(a, uint32(l0+q+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = c
	if c == 536870934 {
		goto r
	}
s:
	if c == 536871040 {
		goto t
	}
	G = 15
u:
	r = q
	s = G
g:
	K = *(*int64)(unsafe.Add(a, uint32(l0+r+628)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	H = 0
	m.StepsLeft = b - 1
	ai = Fn2806(m, l0, c, l1, d+8, H)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto v
	}
	I = H
w:
	h = I
	goto a
j:
	P = *(*int32)(unsafe.Add(a, uint32(l3<<2)+uint32(_consts[126])))
	u = P
	goto k
x:
	m.StepsLeft = b - 1
	Fn10874(m, n, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if k&-268435456 == 268435456 {
		goto y
	}
	o = k & -268238848
	if o != 537001984 {
		goto z
	}
	f = 2
b:
	if f != S-R {
		goto A
	}
	A = j
B:
	B = w << 5
	X = *(*int32)(unsafe.Add(a, uint32(v+B)+16))
	C = A
	D = B
	g = X
	goto m
y:
	n = k & 268435455
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+276))
	if uint32(z) <= uint32(n) {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+272))
	U = *(*int32)(unsafe.Add(a, uint32(T+n<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	f = V
	goto b
C:
	f = 3
	goto b
z:
	if o == 536936448 {
		f = 1
		goto b
	}
	if o != 536870912 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(k&65535*12)+uint32(_consts[127])))
	f = W
	goto b
A:
	A = 126
	goto B
d:
	c = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8482065
	m.StepsLeft = b - 1
	ae = Fn2688(m, l0, p, 171, e+16)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		c = 536871040
		goto e
	}
	goto d
f:
	m.StepsLeft = b - 1
	ad = Fn2679(m, l0, g, p, l2, C&255)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto d
	}
	c = g
	goto e
n:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(E)+33)))
	if ab&64 == 0 {
		goto f
	}
	goto o
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(F)+168))
	*(*int32)(unsafe.Add(a, uint32(F)+168)) = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	r = ag << 5
	s = 16
	goto g
r:
	if base.I32_wrap_i64(int64(uint64(J)>>32)) == base.I32_wrap_i64(J)+5 {
		r = q
		s = 19
		goto g
	}
	goto s
t:
	G = 18
	goto u
v:
	I = s
	goto w
}
func Fn2855(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, f, r, y, z, A, g, k, h, B, C, s, l, t, u int32
	var v, D, E, i, F, G, j, n, o, p, H, I, q, J, K, c int32
	var L, N, O, e int32
	var w, P int64
	d = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	r = l0 + 628
	y = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = *(*int64)(unsafe.Add(a, uint32(r+y<<5)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	m.StepsLeft = b - 1
	z = Fn2871(m, l0, l1, f+12)
	a = m.M
	b = m.StepsLeft
	if z == d {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(A)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(w), 295, 0)
	a = m.M
	b = m.StepsLeft
	e = d
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b - 1
	D = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		e = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = *(*int64)(unsafe.Add(a, uint32(r+E<<5)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	F = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(F) <= 19 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = (0-n)&7 + n
	p = o + 20
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(H) < uint32(p))|base.B2i32(uint32(p) < uint32(n)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	if o != 0 {
		c = o
		goto d
	}
c:
	m.StepsLeft = b - 1
	I = Fn2611(m, i, 20)
	a = m.M
	b = m.StepsLeft
	q = I
i:
	if q != 0 {
		c = q
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+73)) = uint8(K)
	e = 0
	goto a
e:
	if g != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 238, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
j:
	h = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if B == 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if s != 0 {
		h = s
		goto l
	}
	goto k
m:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C == k {
		goto b
	}
	goto n
f:
	l = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if int32(1)<<(uint(t)%32)&212488 != 0 {
		goto p
	}
	u = 0
q:
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if v != 0 {
		l = v
		goto o
	}
	goto g
p:
	u = base.B2i32(uint32(t) <= 17)
	goto q
d:
	L = 1055
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = N & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = P&-4294967296 | w&4294967295
	e = c
	goto a
h:
	m.StepsLeft = b - 1
	G = Fn2612(m, i, 20)
	a = m.M
	b = m.StepsLeft
	q = G
	goto i
}
func Fn2924(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, q, r, G, V, W, X, ar, as, s, Y, H, I, Z, at, au int32
	var av, aa, aw, ax, ay, az, aA, J, f, ab, c, g, d, j, aB, k int32
	var aC, l, aD, t, aE, u, ac, v, K, ad, ae, w, L, aF, N, x int32
	var O, P, af, ag, h, i, e, n, aG, o, aH, p, aI, y, aJ, z int32
	var ah, A, Q, ai, aj, B, R, aK, S, C, T, U, ak, aL, al, am int32
	var an, D, aM, aN, ao, aO, E, aP, ap, F int32
	_, _ = aF, aK
	aq = m.G0
	q = aq - 16
	m.G0 = q
	r = l0 + 624
	G = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V = r + G<<5
	W = l0 + 936
	X = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if X != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ax = Fn3359(m, W, q+15, 1)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	az = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	J = aA
	f = az
	ab = ay + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (J - 1) & 3
	c = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(g) < uint32(d) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = q + 16
	m.StepsLeft = b
	return F
i:
	F = 0
	goto a
l:
	ap = 0
	m.StepsLeft = b - 1
	Fn11114(m, W, 134, ap, 1)
	a = m.M
	b = m.StepsLeft
	F = ap
	goto a
m:
	aO = m.G0
	E = aO - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	m.StepsLeft = b - 1
	aP = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = aP
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	aN = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto n
	}
	ao = 0
o:
	F = ao
	goto a
c:
	am = al & 255
	if int32(1)<<(uint(am)%32)&16391 != 0 {
		goto p
	}
	an = 0
q:
	if an != 0 {
		goto b
	}
	D = 0
	m.StepsLeft = b - 1
	aM = Fn2906(m, l0, D, l1, 1, D)
	a = m.M
	b = m.StepsLeft
	if aM == D {
		F = D
		goto a
	}
	goto b
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	s = ar - as
	Y = s + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(H) <= uint32(Y) {
		goto l
	}
	if uint32(H) <= uint32(s) {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(V)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	at = *(*int32)(unsafe.Add(a, uint32(Z+s<<2)))
	if uint32(I) < uint32(at) {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(Z+Y<<2)))
	if !(uint32(au) <= uint32(I)) {
		av = int32(*(*uint8)(unsafe.Add(a, uint32(r+(G+1)&3<<5))))
		al = av
		goto c
	}
r:
	aa = (G + 1) & 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r+aa<<5))))
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(aw)
	J = aa
	f = I
	ab = X
	goto j
d:
	ag = r + J<<5
	h = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(e) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn10874(m, w, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn10874(m, t, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, l, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, k, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(j+g<<2)))
	if uint32(aB) <= uint32(f) {
		goto x
	}
	u = 0
y:
	ac = d - 2
	if uint32(ac) <= uint32(u) {
		goto z
	}
	v = u
	K = ac
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = int32(uint32(K-v)>>(uint(ad)%32)) + v
	w = ae + ad
	if uint32(d) <= uint32(w) {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(j+w<<2)))
	aF = base.B2i32(uint32(f) < uint32(L))
	if uint32(f) < uint32(L) {
		goto B
	}
	N = K
C:
	if uint32(f) < uint32(L) {
		goto D
	}
	x = w
E:
	if uint32(x) < uint32(N) {
		v = x
		K = N
		goto A
	}
	O = x
F:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = O
	P = O
e:
	af = P
	goto d
x:
	k = g + 1
	if uint32(d) <= uint32(k) {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j+k<<2)))
	if uint32(f) < uint32(aC) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = k
	l = g + 2
	if uint32(d) <= uint32(l) {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j+l<<2)))
	if uint32(f) < uint32(aD) {
		P = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = l
	t = g + 3
	if uint32(d) <= uint32(t) {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j+t<<2)))
	if uint32(f) < uint32(aE) {
		P = l
		goto e
	}
	u = t
	goto y
G:
	af = g
	goto d
z:
	O = u
	goto F
B:
	N = ae
	goto C
D:
	x = v
	goto E
f:
	if af != ak {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	al = aL
	goto c
H:
	m.StepsLeft = b - 1
	Fn10874(m, B, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn10874(m, y, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn10874(m, p, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn10874(m, o, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(n+i<<2)))
	if uint32(aG) <= uint32(h) {
		goto L
	}
	z = 0
M:
	ah = e - 2
	if uint32(ah) <= uint32(z) {
		goto N
	}
	A = z
	Q = ah
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = int32(uint32(Q-A)>>(uint(ai)%32)) + A
	B = aj + ai
	if uint32(e) <= uint32(B) {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(n+B<<2)))
	aK = base.B2i32(uint32(h) < uint32(R))
	if uint32(h) < uint32(R) {
		goto P
	}
	S = Q
Q:
	if uint32(h) < uint32(R) {
		goto R
	}
	C = B
S:
	if uint32(C) < uint32(S) {
		A = C
		Q = S
		goto O
	}
	T = C
T:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = T
	U = T
g:
	ak = U
	goto f
L:
	o = i + 1
	if uint32(e) <= uint32(o) {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if uint32(h) < uint32(aH) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	p = i + 2
	if uint32(e) <= uint32(p) {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n+p<<2)))
	if uint32(h) < uint32(aI) {
		U = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = p
	y = i + 3
	if uint32(e) <= uint32(y) {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n+y<<2)))
	if uint32(h) < uint32(aJ) {
		U = p
		goto g
	}
	z = y
	goto M
U:
	ak = i
	goto f
N:
	T = z
	goto T
P:
	S = aj
	goto Q
R:
	C = A
	goto S
p:
	an = base.B2i32(uint32(am) <= 14)
	goto q
n:
	ao = 4
	goto o
}
func Fn2948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, N, O, t, l, P, u, Q, e, v, w, x, i, j, R int32
	var S, k, n, y, z, T, U, V, o, W, f, A, B, X, Y, C int32
	var D, g, p, Z, E, aa, ab, ac, ad, ae, c, F, af, ag, ah, q int32
	var G, r, s, H, ai, I, h int32
	var J, K int64
	L = m.G0
	d = L - 32
	m.G0 = d
	switch l3 - 11 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	t = 28
	l = 255
	if base.B2i32(uint32((l3-t)&l) < uint32(t))|base.B2i32(uint32((l3-73)&l) < 6)|(base.B2i32(l3 == 17)|base.B2i32(uint32((l3-56)&l) < 16)) != 0 {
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
		goto j
	}
	u = 8573029
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	m.StepsLeft = b - 1
	Fn11114(m, l0, 258, d+16, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return h
i:
	m.StepsLeft = b - 1
	O = Fn2939(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	h = O
	goto a
h:
	m.StepsLeft = b - 1
	N = Fn2938(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	h = N
	goto a
c:
	Q = m.G0
	e = Q - 32
	m.G0 = e
	v = l0 + 624
	w = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = w << 5
	i = v + x
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((j-17)&255) <= 1 {
		goto l
	}
	m.StepsLeft = b - 1
	Y = Fn3364(m, j&255)
	a = m.M
	b = m.StepsLeft
	C = j
	D = x
	g = Y
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0+D+628)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if aa&1 == 0 {
		goto n
	}
o:
	if g == 536871040 {
		goto p
	}
	if g != 536870925 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8432773
	m.StepsLeft = b - 1
	ac = Fn2688(m, l0, p, 171, e)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto d
	}
	c = 536870925
e:
	m.G0 = e + 32
	if c == 0 {
		h = c
		goto a
	}
	if c == 536870925 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q = ah << 5
	J = *(*int64)(unsafe.Add(a, uint32(l0+q+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = c
	if c == 536870934 {
		goto r
	}
s:
	if c == 536871040 {
		goto t
	}
	G = 15
u:
	r = q
	s = G
g:
	K = *(*int64)(unsafe.Add(a, uint32(l0+r+628)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	H = 0
	m.StepsLeft = b - 1
	ai = Fn2867(m, l0, c, l1, d+8, H)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto v
	}
	I = H
w:
	h = I
	goto a
j:
	P = *(*int32)(unsafe.Add(a, uint32(l3<<2)+uint32(_consts[126])))
	u = P
	goto k
x:
	m.StepsLeft = b - 1
	Fn10874(m, n, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if k&-268435456 == 268435456 {
		goto y
	}
	o = k & -268238848
	if o != 537001984 {
		goto z
	}
	f = 2
b:
	if f != S-R {
		goto A
	}
	A = j
B:
	B = w << 5
	X = *(*int32)(unsafe.Add(a, uint32(v+B)+16))
	C = A
	D = B
	g = X
	goto m
y:
	n = k & 268435455
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+276))
	if uint32(z) <= uint32(n) {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+272))
	U = *(*int32)(unsafe.Add(a, uint32(T+n<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	f = V
	goto b
C:
	f = 3
	goto b
z:
	if o == 536936448 {
		f = 1
		goto b
	}
	if o != 536870912 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(k&65535*12)+uint32(_consts[127])))
	f = W
	goto b
A:
	A = 126
	goto B
d:
	c = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8482065
	m.StepsLeft = b - 1
	ae = Fn2688(m, l0, p, 171, e+16)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		c = 536871040
		goto e
	}
	goto d
f:
	m.StepsLeft = b - 1
	ad = Fn2679(m, l0, g, p, l2, C&255)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto d
	}
	c = g
	goto e
n:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(E)+33)))
	if ab&64 == 0 {
		goto f
	}
	goto o
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(F)+168))
	*(*int32)(unsafe.Add(a, uint32(F)+168)) = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	r = ag << 5
	s = 16
	goto g
r:
	if base.I32_wrap_i64(int64(uint64(J)>>32)) == base.I32_wrap_i64(J)+5 {
		r = q
		s = 19
		goto g
	}
	goto s
t:
	G = 18
	goto u
v:
	I = s
	goto w
}
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, r, b, g, s, h, t, u, v, w, i, j, x, y, z, d int32
	var k, A, B, C, D, E, l, F, n, o, G, H, p, q int32
	var e int64
	_, _, _, _, _, _ = B, C, D, E, F, G
	f = 0
	r = m.G0
	b = r - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 25380828
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(f)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	g = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	h = 25396552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 25398364
	m.StepsLeft = c - 1
	t = Fn2963(m, l0, l1, l0+1044, b+72, b, l3, l4, f, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 25380828
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if uint32(z) < 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto c
d:
	m.StepsLeft = c - 1
	Fn1062(m, j)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d == 0 {
		goto a
	}
	k = 1
	A = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(k)))
	if A != k {
		goto a
	}
	m.StepsLeft = c - 1
	B = Fn5928(m, d+76)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	C = Fn5928(m, d+72)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	D = Fn5928(m, d+68)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	E = Fn5928(m, d+60)
	a = m.M
	c = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if l != 0 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	n = Fn932(m, d+20)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		goto i
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(H+40))) = n
	m.StepsLeft = c - 1
	Fn990(m, 8529987)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p != 4 {
		goto j
	}
k:
	m.G0 = b + 128
	if t != 0 {
		goto l
	}
	q = 0
m:
	m.StepsLeft = c
	return q
n:
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
	goto a
g:
	if uint32(l) <= 2 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	goto h
o:
	m.StepsLeft = c - 1
	F = Fn5928(m, d+48)
	a = m.M
	c = m.StepsLeft
	goto p
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 8 <= uint32(o) {
		goto q
	}
	m.StepsLeft = c - 1
	G = Fn5928(m, d+8)
	a = m.M
	c = m.StepsLeft
r:
	goto n
q:
	if uint32(o) < 11 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = c - 1
	Fn1062(m, p)
	a = m.M
	c = m.StepsLeft
	goto k
l:
	q = u
	goto m
}
func Fn3040(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, z, A, B, C, g, p, q, c, h, r, D, E, s int32
	var n, t, d, i, F, j, G, u, H, o, v, I, J, K, L, N int32
	var O, w, P, x, Q, y, R, e int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l&2 != 0 {
		goto b
	}
	f = 1
	if l&f != 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if A == 0 {
		e = f
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if B == 1077 {
		goto h
	}
	g = l1
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if p&5 != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = p | 4
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if q == 0 {
		goto d
	}
	c = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if D&1 != 0 {
		goto k
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(r)+33)))
	if E&64 != 0 {
		goto l
	}
	if h != 1026 {
		d = c
		i = h
		goto c
	}
	s = c
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(s)+24))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if t == 1026 {
		s = n
		goto m
	}
	d = n
	i = t
c:
	if i != 1047 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if F != 1 {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	G = Fn3021(m, l0, d, j, j)
	a = m.M
	b = m.StepsLeft
	if G == j {
		e = j
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 0 {
		c = u
		goto j
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if H != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = o + 5
	if v < 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(L-o) <= 4 {
		goto o
	}
	w = v
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = P + o
	*(*int32)(unsafe.Add(a, uint32(x)+1)) = K - 1
	Q = 221
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Q)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(y) <= uint32(R) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = y
b:
	e = 1
a:
	m.StepsLeft = b
	return e
f:
	if l&256 != 0 {
		e = f
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(k)+33)))
	if z&64 != 0 {
		e = f
		goto a
	}
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = C
	goto i
k:
	d = c
	i = h
	goto c
l:
	d = c
	i = h
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+74)) = uint8(J)
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	N = Fn11124(m, l0+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		w = O + 5
		goto p
	}
	m.StepsLeft = b
	return 0
}
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, L, N, d, n, o, e, p, g, h, q, r, s, t, O, u int32
	var v, w, x, i, j, k, y, P, z, A, B, f, C, Q, D, E int32
	var F, G, H, l, I, R, J, S, K, T int32
	var U, V int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	if L != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		goto a
	}
	f = c + 8
	C = B << 4
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == l2 {
		H = f
		l = 0
		goto b
	}
	D = 16
	E = C - D
	if E != 0 {
		f = f + D
		C = E
		goto e
	}
a:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	K = 0
	if base.B2i32(S == K)|base.B2i32(l2 == 536871015) == K {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
b:
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(I)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(I)
	if l != 0 {
		goto g
	}
	J = H
h:
	U = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.StepsLeft = b
	return
c:
	if uint32(F) < 2 {
		goto a
	}
	H = 0
	l = G
	goto b
d:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = -2
	o = l2 * -1640531527
	if uint32(o) <= 1 {
		goto i
	}
	e = o & n
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g = int32(uint32(e) >> (uint(p) % 32))
	h = *(*int32)(unsafe.Add(a, uint32(d+g<<2)))
	if h == 0 {
		goto a
	}
	q = 32 - p
	if d != 0 {
		goto k
	}
	r = 0
l:
	s = d + r<<2
	if e == h&-2 {
		goto m
	}
n:
	u = -1
	v = int32(int64(u<<(uint(q)%32)) ^ int64(u))
	w = v & (g + 1)
	x = *(*int32)(unsafe.Add(a, uint32(d+w<<2)))
	if x == 0 {
		goto a
	}
	i = 2
	j = w
	k = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == k&-2 {
		goto p
	}
q:
	z = (i + j) & v
	A = *(*int32)(unsafe.Add(a, uint32(d+z<<2)))
	if A != 0 {
		i = i + 1
		j = z
		k = A
		goto o
	}
	goto a
i:
	e = n
	goto j
k:
	r = int32(1) << (uint(q) % 32)
	goto l
m:
	t = s + g<<4
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == O {
		F = h
		G = t
		goto c
	}
	goto n
p:
	y = s + j<<4
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if l2 == P {
		F = k
		G = y
		goto c
	}
	goto q
g:
	J = l
	goto h
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	V = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.StepsLeft = b
	return
}
func Fn3215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, K, L, N, n, u, O, P, o, v, Q, R, c int32
	var w, S, p, x, d, y, e, q, z, A, r, T, B, C, D, E int32
	var s, f, t, U, F, G, H, I, J, g, V, h, W int32
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if uint32(j) < uint32(K) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G0
	h = V - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	m.StepsLeft = b - 1
	W = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = W
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l)+80))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+j*20)+18)))
	if N&4 == 0 {
		goto f
	}
	o = l
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if uint32(Q) <= uint32(v) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R == 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = -2
	S = *(*int32)(unsafe.Add(a, uint32(o)+112))
	p = *(*int32)(unsafe.Add(a, uint32(S+v<<2)))
	x = p * -480352335
	if uint32(x) <= 1 {
		goto i
	}
	d = x & w
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	e = int32(uint32(d) >> (uint(y) % 32))
	q = *(*int32)(unsafe.Add(a, uint32(c+e<<2)))
	if q == 0 {
		g = i
		goto a
	}
	z = 32 - y
	if c != 0 {
		goto k
	}
	A = 0
l:
	r = c + A<<2
	if d == q&-2 {
		goto m
	}
n:
	B = -1
	C = int32(int64(B<<(uint(z)%32)) ^ int64(B))
	D = C & (e + 1)
	E = *(*int32)(unsafe.Add(a, uint32(c+D<<2)))
	if E == 0 {
		g = i
		goto a
	}
	s = E
	f = D
	t = 2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == s&-2 {
		goto p
	}
q:
	F = (f + t) & C
	G = *(*int32)(unsafe.Add(a, uint32(c+F<<2)))
	if G != 0 {
		s = G
		f = F
		t = t + 1
		goto o
	}
	g = i
a:
	m.StepsLeft = b
	return g
f:
	n = j - 1
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(u) <= uint32(n) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+n<<2)))))
	o = P
	goto g
h:
	m.StepsLeft = b
	return 0
i:
	d = w
	goto j
k:
	A = int32(1) << (uint(z) % 32)
	goto l
b:
	if 1 < uint32(H) {
		goto r
	}
	J = 0
s:
	g = J
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(r+e*48)))
	if T == p {
		H = q
		I = e
		goto b
	}
	goto n
p:
	U = *(*int32)(unsafe.Add(a, uint32(r+f*48)))
	if U == p {
		H = s
		I = f
		goto b
	}
	goto q
r:
	J = r + I*48 + 8
	goto s
}
func Fn3245(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, C, D, E, F, s, d, j, t, k, e, u, G, H, I int32
	var J, v, w, K, l, h, i, L, x, n, o, y, N, f, z, O int32
	var P, Q, R, A, B, p, q, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	switch c&3 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto a
	default:
	}
	r = 1
	C = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(r)))
	if C&2147483647 != r {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		g = c
		goto b
	}
	E = 0
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	if F < E {
		g = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		p = s
		q = c
		goto c
	}
	g = c
b:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	g = q
	goto b
i:
	h = c & -4
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == 0 {
		g = h
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = int32(1) << (uint(32-L) % 32)
	n = i
	o = x<<2 + i + 4
	y = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(N) < 2 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f == 0 {
		goto d
	}
	z = 1
	O = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(z)))
	if O&2147483647 != z {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P == 0 {
		goto e
	}
	Q = 0
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if R < Q {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
d:
	B = y - 1
	if B != 0 {
		n = n + 4
		o = o + 8
		y = B
		goto j
	}
	p = i
	q = h
	goto c
h:
	d = c & -4
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t != 0 {
		goto k
	}
	l = j
l:
	if l != 4 {
		p = l
		q = d
		goto c
	}
	g = d
	goto b
k:
	k = j
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		goto g
	}
	u = 1
	G = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(u)))
	if G&2147483647 != u {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto f
	}
	I = 0
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if J < I {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
g:
	w = k + 4
	if uint32(w) < uint32(j+t<<2) {
		k = w
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	l = K
	goto l
}
func Fn3250(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, e, t, c, k, u, f, v, g, l, w, x, n, S, y, z int32
	var A, B, h, o, p, T, C, D, E, F, U, d, G, V, W, X int32
	var Y, Z, H, aa, q, I, ab, ac, r, J, ad, ae, s, K, L, N int32
	var O, af, P, ag, ah, Q, ai, i, aj, ak, j, al int32
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = -2
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = k * -1640531527
	if uint32(u) <= 1 {
		goto e
	}
	f = u & t
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = int32(uint32(f) >> (uint(v) % 32))
	l = *(*int32)(unsafe.Add(a, uint32(e+g<<2)))
	if l == 0 {
		goto a
	}
	w = 32 - v
	if e != 0 {
		goto g
	}
	x = 0
h:
	n = e + x<<2
	if f == l&-2 {
		goto i
	}
j:
	y = -1
	z = int32(int64(y<<(uint(w)%32)) ^ int64(y))
	A = z & (g + 1)
	B = *(*int32)(unsafe.Add(a, uint32(e+A<<2)))
	if B == 0 {
		goto a
	}
	h = A
	o = B
	p = 2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == o&-2 {
		goto l
	}
m:
	C = (h + p) & z
	D = *(*int32)(unsafe.Add(a, uint32(e+C<<2)))
	if D != 0 {
		h = C
		o = D
		p = p + 1
		goto k
	}
a:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = t
	goto f
g:
	x = int32(1) << (uint(w) % 32)
	goto h
b:
	if uint32(F) <= 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(n+E<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = U - 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d) < uint32(G) {
		goto n
	}
	ai = m.G0
	i = ai - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	m.StepsLeft = b - 1
	aj = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = aj
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(n+g<<3)))
	if S == k {
		E = g
		F = l
		goto b
	}
	goto j
l:
	T = *(*int32)(unsafe.Add(a, uint32(n+h<<3)))
	if T == k {
		E = h
		F = o
		goto b
	}
	goto m
o:
	ak = m.G0
	j = ak - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	m.StepsLeft = b - 1
	al = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = al
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = 0
	X = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(V+d<<2))), base.Ui32(W), base.Ui32(c)))
	if X != 0 {
		goto q
	}
	Q = c
r:
	m.StepsLeft = b
	return Q
q:
	Y = 0
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	if Z == Y {
		goto p
	}
	H = 1
	aa = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(H)))
	if aa == H {
		goto s
	}
t:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(P) <= uint32(d) {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+d<<2)))))
	Q = ah
	goto r
s:
	q = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if q == 0 {
		goto c
	}
	I = 1
	ab = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(I)))
	if ab != I {
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn2132(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn3245(m, c+148)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if r == 0 {
		goto d
	}
	J = 1
	ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(J)))
	if ad != J {
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn1119(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
d:
	s = c + 20
	m.StepsLeft = b - 1
	Fn2610(m, s)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	if K != 0 {
		goto u
	}
v:
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if L != 0 {
		goto w
	}
x:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	if N != 0 {
		goto y
	}
z:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if O != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn2133(m, K)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	m.StepsLeft = b - 1
	Fn2133(m, L)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	m.StepsLeft = b - 1
	Fn2133(m, N)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	af = Fn2131(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, a4, k, p, V, W, X, Y, Z, a5, aa, v, w, ab, a6, a7 int32
	var ac, x, l, y, h, z, a8, ad, q, ae, af, a9, ba, ag, ah, r int32
	var ai, aj, ak, n, al, am, bb, an, bc, A, B, ao, o, C, ap, aq int32
	var ar, as, at, au, bd, D, av, be, bf, d, bg, aw, bh, ax, bi, bj int32
	var bk, bl, bm, E, ay, bn, bo, bp, F, bq, br, az, bs, bt, bu, c int32
	var bv, e, aA, bw, aB, G, bx, by, H, bz, bA, bB, aC, aD, bC, I int32
	var bD, bE, bF, aE, s, bG, aF, J, aG, K, aH, L, aI, bH, aJ, aK int32
	var aL, aM, f, bI, i, bJ, bK, bL, bM, bN, bO, bP, aN, bQ, bR, bS int32
	var bT, bU, N, bV, bW, aO, bX, aP, O, bY, bZ, P, b0, b1, b2, aQ int32
	var aR, b3, Q, b4, b5, b6, aS, t, b7, aT, R, aU, S, aV, T, aW int32
	var b8, aX, aY, aZ, a0, g, b9, j, ca, cb, cc, cd, ce, cf, cg, a1 int32
	var ch, ci, cj, ck, cl, U, cm, cn, co, u, cp, a2 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = be, bf, bq, bs, bt, bu, bG, bQ, bV, b7, ch, cm
	if 1044481 <= uint32(l1) {
		goto l
	}
	if uint32(l1) <= 4080 {
		goto m
	}
	k = (l1 + 4095) & 2093056
	p = 28 - base.I32_clz(k-1)
	V = 16
	if uint32(p) < 32 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(p)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	a3 = Fn3407(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return a3
m:
	m.StepsLeft = b - 1
	a4 = Fn3408(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return a4
d:
	m.StepsLeft = b
	return a2
e:
	if B == 0 {
		goto o
	}
	o = B
p:
	C = o & -1048576
	ap = int32(uint32(o)>>15) & 28
	aq = C | ap
	ar = 1
	as = 12
	at = int32(uint32(o) >> (uint(as) % 32))
	au = ar << (uint(at) % 32)
	bd = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = int32(int64(au) | int64(bd))
	D = at&255 + int32(uint32(k)>>(uint(as)%32)) - ar
	av = int32(uint32(D) >> 5)
	if uint32(D) < 256 {
		goto q
	}
	co = m.G0
	u = co - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	m.StepsLeft = b - 1
	cp = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = cp
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn10874(m, al, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, l, 17)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	W = -1
	X = W << (uint(p) % 32)
	if l2 != 0 {
		goto x
	}
	Y = 96
y:
	Z = l0 + Y
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	aa = X & a5
	if aa != 0 {
		goto z
	}
	v = -1
A:
	if uint32(V) < uint32(v) {
		goto B
	}
	w = v
C:
	if l2|base.B2i32(w != -1) == 0 {
		goto D
	}
	l = w
	y = Z
E:
	if l == -1 {
		goto F
	}
	if 17 <= uint32(l) {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(y+l<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if a8 == 1 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k + z
	m.StepsLeft = b - 1
	Fn3415(m, y, h, l)
	a = m.M
	b = m.StepsLeft
	A = z
f:
	B = A
	goto e
x:
	Y = 24
	goto y
z:
	v = base.I32_ctz(aa)
	goto A
B:
	w = W
	goto C
D:
	ab = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+299)))
	if a6 != 1 {
		A = ab
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ac = a7 & X
	if ac != 0 {
		goto I
	}
	x = -1
J:
	if uint32(V) < uint32(x) {
		A = ab
		goto f
	}
	l = x
	y = l0 + 24
	goto E
I:
	x = base.I32_ctz(ac)
	goto J
F:
	B = 0
	goto e
G:
	ad = z + 4095
	q = ad & -4096
	if q == 0 {
		goto v
	}
	ae = h & -4096
	if ae == q {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, _consts[128]))
	a9 = base.I32_rem_u_s(q, af)
	if a9 != 0 {
		goto t
	}
	ba = base.I32_rem_u_s(ae-q, af)
	if ba != 0 {
		goto s
	}
	ag = h & -1048576
	ah = 12
	r = int32(uint32(ad-ag) >> (uint(ah) % 32))
	ai = int32(uint32(h)>>(uint(ah)%32)) & 255
	if r != ai {
		goto K
	}
L:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bc)
	goto H
K:
	aj = 256
	if uint32(r) <= uint32(aj) {
		goto M
	}
	ak = r
N:
	n = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(uint32(n) >> 5)
	if n == ak {
		goto r
	}
	am = ag + 160 + al<<2
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bb & base.I32_rotl(int32(-2), n)
	an = n + 1
	if ai != an {
		n = an
		goto O
	}
	goto L
M:
	ak = aj
	goto N
o:
	m.StepsLeft = b - 1
	ao = Fn3410(m, l0, k, p, l2)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		a2 = 0
		goto d
	}
	o = ao
	goto p
b:
	a2 = o
	goto d
q:
	be = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C+av<<2)+84)), base.Ui32(int32(1)<<(uint(D)%32))))
	if l2 != 0 {
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = 48
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)+48))))
	bu = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(az)+48)), base.Ui32(k)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if bv != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+60))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aB == -1 {
		goto Q
	}
	G = aB
R:
	if uint32(G) <= uint32(aA) {
		goto S
	}
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+72))))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+84))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if aP == -1 {
		goto T
	}
	O = aP
U:
	if uint32(aO) < uint32(O) {
		goto a
	}
	bY = 29
	bZ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bZ+172)))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+968))
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2349)) = uint16(aQ)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2348)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(c)+2351)) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(c)+2340)) = base.I64_extend_i32_u(aO) | base.I64_extend_i32_u(O)<<32
	if b2 == aR {
		goto V
	}
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2316)) = uint8(cj)
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+3196))))
	if ck != 99 {
		goto a
	}
W:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+3196)), uint32(bY))
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(cl)+68))
	cm = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(U)+1260)), base.Ui32(int32(2))))
	cn = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U)+1276)), uint32(cn))
	m.StepsLeft = b - 1
	Fn7353(m, U)
	a = m.M
	b = m.StepsLeft
a:
	goto b
P:
	bf = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C+ap)+116)), base.Ui32(au)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	aw = bg + k
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109]))) = aw
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	if uint32(aw) <= uint32(bh<<3) {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	bi = *(*int32)(unsafe.Add(a, uint32(ax)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+968))
	if bj == 3 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	if bk != 99 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132]))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	E = bm - 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	if uint32(ay) <= uint32(E) {
		goto X
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+E<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130]))) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131]))) = bo - -1048576
	bp = *(*int32)(unsafe.Add(a, uint32(ax)))
	F = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	bq = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(F)+1260)), base.Ui32(int32(1))))
	br = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F)+1276)), uint32(br))
	m.StepsLeft = b - 1
	Fn7353(m, F)
	a = m.M
	b = m.StepsLeft
g:
	goto b
X:
	m.StepsLeft = b - 1
	Fn10874(m, E, ay)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	G = bw
	goto R
S:
	bx = 5
	by = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(by+172)))
	bz = *(*int32)(unsafe.Add(a, uint32(H)+112))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+968))
	if bA != 0 {
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2349)) = uint16(aC)
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2348)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(c)+2351)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(c)+2340)) = base.I64_extend_i32_u(aA) | base.I64_extend_i32_u(G)<<32
	if bB == aD {
		goto Y
	}
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2316)) = uint8(bS)
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+3196))))
	if bT != 99 {
		goto c
	}
Z:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+3196)), uint32(bx))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(bU)+68))
	bV = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(N)+1260)), base.Ui32(int32(2))))
	bW = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N)+1276)), uint32(bW))
	m.StepsLeft = b - 1
	Fn7353(m, N)
	a = m.M
	b = m.StepsLeft
c:
	goto b
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(bC)+68))
	if I != H {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)+112))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+968))
	if bE&-2 == 2 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)+112))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(bF)+3668)) = uint8(aE)
	s = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+944))
	if aF == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+940))
	aG = aF << 2
	K = aG - 4
	aH = 28
	if K&aH != aH {
		goto aa
	}
	aM = J
ab:
	if uint32(K) < 28 {
		goto i
	}
	f = aM
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(bI)+2316)) = uint8(i)
	bJ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(bJ)+2316)) = uint8(i)
	bK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(bK)+2316)) = uint8(i)
	bL = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(bL)+2316)) = uint8(i)
	bM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(bM)+2316)) = uint8(i)
	bN = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(bN)+2316)) = uint8(i)
	bO = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(bO)+2316)) = uint8(i)
	bP = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(bP)+2316)) = uint8(i)
	aN = f + 32
	if aN != J+aG {
		f = aN
		goto ac
	}
i:
	bQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(int32(1))))
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+3196))))
	if bR == 99 {
		goto Z
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	L = J
	aI = 0 - (int32(uint32(K)>>2)+1)&7
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(bH)+2316)) = uint8(aJ)
	aK = L + 4
	aL = aI + aJ
	if aL != 0 {
		L = aK
		aI = aL
		goto ad
	}
	aM = aK
	goto ab
T:
	O = bX
	goto U
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(b3)+68))
	if Q != P {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(P)+112))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+968))
	if b5&-2 == 2 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(b6)+3668)) = uint8(aS)
	t = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	b7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+4020)), base.Ui32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(t)+944))
	if aT == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+940))
	aU = aT << 2
	S = aU - 4
	aV = 28
	if S&aV != aV {
		goto ae
	}
	a0 = R
af:
	if uint32(S) < 28 {
		goto k
	}
	g = a0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b9)+2316)) = uint8(j)
	ca = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*uint8)(unsafe.Add(a, uint32(ca)+2316)) = uint8(j)
	cb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(cb)+2316)) = uint8(j)
	cc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(cc)+2316)) = uint8(j)
	cd = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*uint8)(unsafe.Add(a, uint32(cd)+2316)) = uint8(j)
	ce = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*uint8)(unsafe.Add(a, uint32(ce)+2316)) = uint8(j)
	cf = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*uint8)(unsafe.Add(a, uint32(cf)+2316)) = uint8(j)
	cg = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*uint8)(unsafe.Add(a, uint32(cg)+2316)) = uint8(j)
	a1 = g + 32
	if a1 != R+aU {
		g = a1
		goto ag
	}
k:
	ch = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+4020)), base.Ui32(int32(1))))
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+3196))))
	if ci == 99 {
		goto W
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	T = R
	aW = 0 - (int32(uint32(S)>>2)+1)&7
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(b8)+2316)) = uint8(aX)
	aY = T + 4
	aZ = aW + aX
	if aZ != 0 {
		T = aY
		aW = aZ
		goto ah
	}
	a0 = aY
	goto af
}
func Fn3414(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, n, o, p, q, r, s, c, t, u, v, w, d, h, H, x int32
	var y, i, z, j, k, A, I, J, K, B, C, e, D, l, L, E int32
	var N, f, O, F, P, g, Q int32
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l2
	if l0 == 0 {
		goto a
	}
	n = 16
	o = l1 + n
	p = o - G
	if uint32(p) <= 1044479 {
		goto b
	}
	c = n
c:
	t = o - l2
	if uint32(t) <= 1044479 {
		goto d
	}
	d = 16
e:
	if c == d {
		goto a
	}
	if 17 <= uint32(c) {
		goto f
	}
	h = l0 + c<<2
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H == l1 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = -2
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(i&z))) = j | i&k
	*(*int32)(unsafe.Add(a, uint32(j&z)+4)) = i | j&k
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	A = k << (uint(c) % 32)
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	B = K & int32(int64(A)^int64(int32(-1)))
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	if 17 <= uint32(d) {
		goto k
	}
	C = l0 + d<<2
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	if e == 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l&-2))) = l&1 | l1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
m:
	*(*int32)(unsafe.Add(a, uint32(C))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = int32(int64(L) | int64(int32(1)<<(uint(d)%32)))
a:
	m.StepsLeft = b
	return
k:
	F = 17
	P = m.G0
	g = P - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	m.StepsLeft = b - 1
	Q = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = Q
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = 17
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	m.StepsLeft = b - 1
	O = Fn10873(m, 8584077, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = O
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = 16
	r = 26 - base.I32_clz(p|1)
	if uint32(q) <= uint32(r) {
		goto n
	}
	s = r
o:
	c = s + 1
	goto c
n:
	s = q
	goto o
d:
	u = 16
	v = 26 - base.I32_clz(t|1)
	if uint32(u) <= uint32(v) {
		goto p
	}
	w = v
q:
	d = w + 1
	goto e
p:
	w = u
	goto q
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x&1 != 0 {
		goto r
	}
	y = x & -2
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	goto h
r:
	y = 0
	goto s
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	B = int32(int64(J) | int64(A))
	goto j
l:
	D = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto m
}
func Fn3415(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, i, C, o, p, j, q, k, l, r, D, E, F, s, d int32
	var t, u, v, w, x, e, y, f, z, n, G, A, H, g, I, J int32
	var h, K int32
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l1 - B + 16
	if int32(uint32(c)>>(uint(l2-base.B2i32(7 < uint32(l2))+5)%32)) != 0 {
		goto a
	}
	if 17 <= uint32(l2) {
		goto c
	}
	i = l0 + l2<<2
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C == l1 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = -2
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(j&q))) = k | j&l
	*(*int32)(unsafe.Add(a, uint32(k&q)+4)) = j | k&l
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	r = l << (uint(l2) % 32)
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = F & int32(int64(r)^int64(int32(-1)))
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s
	if uint32(c) < 32 {
		goto a
	}
	if 8 <= uint32(l2) {
		goto h
	}
i:
	d = 26 - base.I32_clz(c|1)
	if uint32(l2) <= 7 {
		goto j
	}
	v = 16
	if uint32(v) <= uint32(d) {
		goto k
	}
	w = d
l:
	x = w + 1
	if 2097152 <= uint32(c) {
		goto m
	}
	e = x
b:
	y = l0 + e<<2
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	if f == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(n&-2))) = n&1 | l1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
o:
	*(*int32)(unsafe.Add(a, uint32(y))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = int32(int64(G) | int64(int32(1)<<(uint(e)%32)))
a:
	m.StepsLeft = b
	return
m:
	J = m.G0
	h = J - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	m.StepsLeft = b - 1
	K = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = K
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = 17
	H = m.G0
	g = H - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	m.StepsLeft = b - 1
	I = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = I
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o&1 != 0 {
		goto p
	}
	p = o & -2
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	goto e
p:
	p = 0
	goto q
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = int32(int64(E) | int64(r))
	goto g
h:
	if 1044479 < uint32(c) {
		e = 16
		goto b
	}
	goto i
j:
	t = 7
	if uint32(t) <= uint32(d) {
		goto r
	}
	u = d
s:
	e = u
	goto b
r:
	u = t
	goto s
k:
	w = v
	goto l
n:
	z = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto o
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, I, x, y, e, J, K, z, k, A, l, L, N, d, h, B int32
	var O, n, f, o, P, Q, C, p, R, S, q, r, i, T, U, s int32
	var D, V, j, t, E, u, F, W, X, g, v, Y, Z, G, w, aa int32
	var ab, H, ac, ad, ae int32
	_, _, _, _, _, _ = I, S, ab, ac, ad, ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+4020)), base.Ui32(int32(1))))
	x = *(*int32)(unsafe.Add(a, uint32(c)+944))
	y = x << 2
	e = *(*int32)(unsafe.Add(a, uint32(c)+940))
	if x == 0 {
		d = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if K != 0 {
		d = e
		goto c
	}
	z = e
	k = y - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto a
	}
	A = 4
	l = z + A
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if N == 0 {
		z = l
		k = k - A
		goto h
	}
	d = l
c:
	h = e + y
	if d == h {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(B)+1756))
	if O == 0 {
		goto i
	}
	C = d
	p = B
j:
	R = *(*int32)(unsafe.Add(a, uint32(p)+1752))
	S = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+4020)), base.Ui32(int32(1))))
	q = C
	r = p
	i = R
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+85)) = uint8(U)
	s = i + 4
	D = *(*int32)(unsafe.Add(a, uint32(r)+1752))
	if uint32(D) <= uint32(s) {
		goto k
	}
l:
	j = q + 4
	t = q + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == h {
		goto b
	}
	E = 4
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	F = j + E
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if W == 0 {
		j = F
		t = t + E
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+1756))
	if X != 0 {
		goto n
	}
	g = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == h {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if Y != 0 {
		goto p
	}
e:
	g = g + 4
	goto o
b:
	H = 1
	ac = 4020
	ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+4020)), base.Ui32(H)))
	ae = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+4020)), base.Ui32(H)))
	m.StepsLeft = b
	return l0
a:
	ab = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+4020)), base.Ui32(int32(1))))
	goto b
i:
	n = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = n + 4
	if f == h {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if P == 0 {
		n = f
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+1756))
	if Q == 0 {
		n = f
		goto f
	}
	C = f
	p = o
	goto j
k:
	V = *(*int32)(unsafe.Add(a, uint32(r)+1756))
	if uint32(s) < uint32(D+V<<2) {
		i = s
		goto d
	}
	goto l
g:
	aa = *(*int32)(unsafe.Add(a, uint32(w)+1752))
	q = G
	r = w
	i = aa
	goto d
n:
	G = F - 4
	w = u
	goto g
p:
	Z = *(*int32)(unsafe.Add(a, uint32(v)+1756))
	if Z != 0 {
		G = g
		w = v
		goto g
	}
	goto e
	goto e
}
func Fn3500(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var J, c, K, x, y, e, L, N, z, k, A, l, O, P, d, h int32
	var B, Q, n, f, o, R, S, C, p, T, U, q, r, i, D, V int32
	var W, s, E, X, j, t, F, u, G, Y, Z, g, v, aa, ab, H int32
	var w, ac, ad, I, ae, af, ag int32
	_, _, _, _, _, _ = K, U, ad, ae, af, ag
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	K = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+4020)), base.Ui32(int32(1))))
	x = *(*int32)(unsafe.Add(a, uint32(c)+944))
	y = x << 2
	e = *(*int32)(unsafe.Add(a, uint32(c)+940))
	if x == 0 {
		d = e
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if N != 0 {
		d = e
		goto c
	}
	z = e
	k = y - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto a
	}
	A = 4
	l = z + A
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		z = l
		k = k - A
		goto h
	}
	d = l
c:
	h = e + y
	if d == h {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+1756))
	if Q == 0 {
		goto i
	}
	C = d
	p = B
j:
	T = *(*int32)(unsafe.Add(a, uint32(p)+1752))
	U = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+4020)), base.Ui32(int32(1))))
	q = C
	r = p
	i = T
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if V == 1 {
		goto k
	}
l:
	s = i + 4
	E = *(*int32)(unsafe.Add(a, uint32(r)+1752))
	if uint32(E) <= uint32(s) {
		goto m
	}
n:
	j = q + 4
	t = q + 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == h {
		goto b
	}
	F = 4
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	G = j + F
	Y = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if Y == 0 {
		j = G
		t = t + F
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)+1756))
	if Z != 0 {
		goto p
	}
	g = t
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == h {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aa != 0 {
		goto r
	}
e:
	g = g + 4
	goto q
b:
	I = 1
	ae = 4020
	af = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+4020)), base.Ui32(I)))
	ag = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+4020)), base.Ui32(I)))
	m.StepsLeft = b
	return
a:
	ad = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+4020)), base.Ui32(int32(1))))
	goto b
i:
	n = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = n + 4
	if f == h {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if R == 0 {
		n = f
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+1756))
	if S == 0 {
		n = f
		goto f
	}
	C = f
	p = o
	goto j
k:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+86)) = uint8(W)
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(r)+1756))
	if uint32(s) < uint32(E+X<<2) {
		i = s
		goto d
	}
	goto n
g:
	ac = *(*int32)(unsafe.Add(a, uint32(w)+1752))
	q = H
	r = w
	i = ac
	goto d
p:
	H = G - 4
	w = u
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+1756))
	if ab != 0 {
		H = g
		w = v
		goto g
	}
	goto e
	goto e
}
func Fn3575(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, X, u, v, f, n, d, Y, w, j, x, Z, e, aa, ab, y int32
	var z, A, ac, B, o, C, ad, ae, af, ag, ah, ai, D, E, aj, ak int32
	var al, am, an, c, F, ao, G, g, h, p, H, I, q, r, ap, J int32
	var K, L, N, s, O, P, Q, R, t, k, aq, S, T, U, V, i int32
	var ar, W, as, at, au, av int32
	_, _ = ad, al
	l = l1 & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(l)+32))
	u = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if u == 1 {
		goto d
	}
	v = int32(uint32(l1) >> 3)
	f = int32(1) << (uint(v) % 32)
	n = l - -64
	d = n + int32(uint32(l1)>>6)&16380 - 256
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if f&Y != 0 {
		goto d
	}
	w = v & 131071
	if int32(1)<<(uint(u)%32)&12 != 0 {
		goto h
	}
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if ai&f != 0 {
		goto a
	}
	D = 1
	E = w + D
	aj = 0
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(E)>>3)&32764-256)))))
	if int32(uint32(ak)>>(uint(E)%32))&D == aj {
		goto a
	}
	al = 0
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	an = int32(int64(am) | int64(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(an))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == ao {
		goto i
	}
	W = F
j:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(as+W<<2))) = l1 | 7
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at + 1
a:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(av)
d:
	m.StepsLeft = b
	return
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = *(*int32)(unsafe.Add(a, uint32(j)+104))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = Z
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if ab&f != 0 {
		goto c
	}
	if aa != 2 {
		goto k
	}
	o = d
	C = f
l:
	ad = 0
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	af = ae | C
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(af))
	if l1 != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn5552(m, l1, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = x
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = x
	goto a
k:
	y = 1
	z = w + y
	A = n + int32(uint32(z)>>3)&32764 - 256
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	B = y << (uint(z) % 32)
	if ac&B != 0 {
		goto c
	}
	o = A
	C = B
	goto l
o:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = ah
	m.StepsLeft = b - 1
	Fn5552(m, l1, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto c
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if ag == 0 {
		goto o
	}
	goto n
p:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(au)
	goto a
i:
	G = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 4 {
		goto q
	}
	m.StepsLeft = b - 1
	p = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != 0 {
		goto s
	}
e:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	i = L
b:
	if i == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = ar
	goto j
f:
	i = V
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	V = 1
	goto f
t:
	s = 1
	O = 0
	P = 3
	Q = h << (uint(P) % 32)
	R = h<<(uint(s)%32) | base.B2i32(uint32(P) < uint32(s<<(uint(O-base.I32_clz(Q-s))%32)-Q))
	m.StepsLeft = b - 1
	t = Fn1061(m, R<<2)
	a = m.M
	b = m.StepsLeft
	if t == O {
		V = G
		goto f
	}
	k = G
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+k)))
	*(*int32)(unsafe.Add(a, uint32(k+t))) = aq
	S = k + 4
	if uint32(g+S) < uint32(g+h<<2) {
		k = S
		goto u
	}
	T = t
	U = R
	goto g
v:
	m.StepsLeft = b - 1
	N = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		T = N
		U = 1
		goto g
	}
	i = 0
	goto b
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h == 0 {
		goto v
	}
	if uint32(h) < 268435456 {
		goto t
	}
	i = 0
	goto b
r:
	i = 0
	goto b
s:
	I = 4
	q = p
	r = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	J = 4
	K = r + J
	if uint32(K) < uint32(H<<2+I) {
		q = q + J
		r = K
		goto w
	}
	goto e
	goto e
}
func Fn3578(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ay, C, D, h, n, e, az, E, o, aA, aB, c, aC, aD, F int32
	var G, H, aE, I, p, J, aF, aG, aH, aI, f, K, aJ, aK, L, N int32
	var O, q, aL, aM, aN, aO, P, Q, r, aP, R, aQ, aR, aS, aT, s int32
	var S, aU, aV, T, aW, U, aX, g, V, aY, aZ, W, X, Y, t, a0 int32
	var a1, a2, a3, Z, aa, u, a4, ab, a5, a6, a7, a8, v, ac, a9, ba int32
	var ad, bb, ae, bc, bd, af, ag, be, bf, bg, bh, bi, d, ah, bj, ai int32
	var i, j, w, aj, ak, x, y, bk, al, am, an, ao, z, ap, aq, ar int32
	var as, A, l, bl, at, au, av, aw, k, bm, ax, bn, bo, bp, bq int32
	_, _, _, _, _, _ = aF, aM, aQ, a1, a5, bg
	B = l1 & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(B)+32))
	C = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if C == 1 {
		goto f
	}
	D = int32(uint32(l1) >> 3)
	h = int32(1) << (uint(D) % 32)
	n = B - -64
	e = n + int32(uint32(l1)>>6)&16380 - 256
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if h&az != 0 {
		goto f
	}
	E = D & 131071
	if int32(1)<<(uint(C)%32)&12 != 0 {
		goto j
	}
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if bd&h != 0 {
		goto a
	}
	af = 1
	ag = E + af
	be = 0
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(ag)>>3)&32764-256)))))
	if int32(uint32(bf)>>(uint(ag)%32))&af == be {
		goto a
	}
	bg = 0
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	bi = int32(int64(bh) | int64(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bi))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah == bj {
		goto k
	}
	ax = ah
l:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bn+ax<<2))) = l1 | 7
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bo + 1
a:
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bq)
f:
	m.StepsLeft = b
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+104))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = aB
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if aD&h != 0 {
		goto b
	}
	if aC != 2 {
		goto m
	}
	p = e
	J = h
n:
	aF = 0
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	aH = aG | J
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(aH))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if f != 0 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) < 2 {
		goto b
	}
	V = g & -1048576
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	if aY != 0 {
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	W = int32(uint32(g) >> 3)
	X = int32(1) << (uint(W) % 32)
	Y = V - -64
	t = Y + int32(uint32(g)>>6)&16380 - 256
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if X&a0 != 0 {
		goto c
	}
	if aZ == 2 {
		goto q
	}
	Z = 1
	aa = W&131071 + Z
	u = Y + int32(uint32(aa)>>3)&32764 - 256
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	ab = Z << (uint(aa) % 32)
	if a4&ab != 0 {
		goto c
	}
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	a7 = int32(int64(a6) | int64(ab))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u))), uint32(a7))
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	v = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(a8) < uint32(v+1) {
		goto s
	}
	ad = v
t:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(bb+ad<<2))) = g | ae
	bc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bc + ae
b:
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = aA
	goto a
m:
	F = 1
	G = E + F
	H = n + int32(uint32(G)>>3)&32764 - 256
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	I = F << (uint(G) % 32)
	if aE&I != 0 {
		goto b
	}
	p = H
	J = I
	goto n
o:
	K = f & -1048576
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if aJ != 0 {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	L = int32(uint32(f) >> 3)
	N = int32(1) << (uint(L) % 32)
	O = K - -64
	q = O + int32(uint32(f)>>6)&16380 - 256
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if N&aL != 0 {
		goto d
	}
	if aK == 2 {
		goto u
	}
	P = 1
	Q = L&131071 + P
	r = O + int32(uint32(Q)>>3)&32764 - 256
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	R = P << (uint(Q) % 32)
	if aP&R != 0 {
		goto d
	}
	aQ = 0
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	aS = int32(int64(aR) | int64(R))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(aS))
v:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	s = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aT) < uint32(s+1) {
		goto w
	}
	T = s
x:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(aW+T<<2))) = f | U
	aX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX + U
y:
	goto p
d:
	goto y
u:
	aM = 0
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	aO = int32(int64(aN) | int64(N))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(aO))
	goto v
z:
	m.StepsLeft = b - 1
	Fn3529(m, c, f)
	a = m.M
	b = m.StepsLeft
	goto d
w:
	S = 0
	m.StepsLeft = b - 1
	aU = Fn3528(m, c+36, int32(1)<<(uint(S-base.I32_clz(s))%32))
	a = m.M
	b = m.StepsLeft
	if aU == S {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	T = aV
	goto x
c:
	goto b
q:
	a1 = 0
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	a3 = int32(int64(a2) | int64(X))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(a3))
	goto r
A:
	m.StepsLeft = b - 1
	Fn3529(m, c, g)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	ac = 0
	m.StepsLeft = b - 1
	a9 = Fn3528(m, c+36, int32(1)<<(uint(ac-base.I32_clz(v))%32))
	a = m.M
	b = m.StepsLeft
	if a9 == ac {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ad = ba
	goto t
B:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bp)
	goto a
k:
	ai = 0
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 4 {
		goto C
	}
	m.StepsLeft = b - 1
	w = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aj != 0 {
		goto E
	}
g:
	an = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	k = an
e:
	if k == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = bm
	goto l
h:
	k = aw
	goto e
i:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	aw = 1
	goto h
F:
	z = 1
	ap = 0
	aq = 3
	ar = j << (uint(aq) % 32)
	as = j<<(uint(z)%32) | base.B2i32(uint32(aq) < uint32(z<<(uint(ap-base.I32_clz(ar-z))%32)-ar))
	m.StepsLeft = b - 1
	A = Fn1061(m, as<<2)
	a = m.M
	b = m.StepsLeft
	if A == ap {
		aw = ai
		goto h
	}
	l = ai
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i+l)))
	*(*int32)(unsafe.Add(a, uint32(l+A))) = bl
	at = l + 4
	if uint32(i+at) < uint32(i+j<<2) {
		l = at
		goto G
	}
	au = A
	av = as
	goto i
H:
	m.StepsLeft = b - 1
	ao = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		au = ao
		av = 1
		goto i
	}
	k = 0
	goto e
C:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j == 0 {
		goto H
	}
	if uint32(j) < 268435456 {
		goto F
	}
	k = 0
	goto e
D:
	k = 0
	goto e
E:
	ak = 4
	x = w
	y = ak
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	al = 4
	am = y + al
	if uint32(am) < uint32(aj<<2+ak) {
		x = x + al
		y = am
		goto I
	}
	goto g
	goto g
}
func Fn3589(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, X, t, u, e, n, f, Y, v, j, w, Z, d, aa, ab, x int32
	var y, z, ac, A, B, C, ad, ae, af, ag, D, E, ah, ai, aj, c int32
	var F, ak, G, g, h, o, H, I, p, q, al, J, K, L, N, r int32
	var O, P, Q, R, s, k, am, S, T, U, V, i, an, W, ao, ap int32
	var aq, ar int32
	_, _ = ad, aj
	l = l1 & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(l)+32))
	t = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if t == 1 {
		goto d
	}
	u = int32(uint32(l1) >> 3)
	e = int32(1) << (uint(u) % 32)
	n = l - -64
	f = n + int32(uint32(l1)>>6)&16380 - 256
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if e&Y != 0 {
		goto d
	}
	v = u & 131071
	if int32(1)<<(uint(t)%32)&12 != 0 {
		goto h
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if ag&e != 0 {
		goto a
	}
	D = 1
	E = v + D
	ah = 0
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(E)>>3)&32764-256)))))
	if int32(uint32(ai)>>(uint(E)%32))&D == ah {
		goto a
	}
	aj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == ak {
		goto i
	}
	W = F
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ao+W<<2))) = l1 | 7
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap + 1
a:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ar)
d:
	m.StepsLeft = b
	return
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(j)+104))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = Z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if ab&e != 0 {
		goto c
	}
	if aa != 2 {
		goto k
	}
	B = f
	C = e
l:
	ad = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(C)))
	if l1 != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn5552(m, l1, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = w
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = w
	goto a
k:
	x = 1
	y = v + x
	z = n + int32(uint32(y)>>3)&32764 - 256
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	A = x << (uint(y) % 32)
	if ac&A != 0 {
		goto c
	}
	B = z
	C = A
	goto l
o:
	af = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = af
	m.StepsLeft = b - 1
	Fn5552(m, l1, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	goto c
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if ae == 0 {
		goto o
	}
	goto n
p:
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aq)
	goto a
i:
	G = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 4 {
		goto q
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != 0 {
		goto s
	}
e:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	i = L
b:
	if i == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = an
	goto j
f:
	i = V
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	V = 1
	goto f
t:
	r = 1
	O = 0
	P = 3
	Q = h << (uint(P) % 32)
	R = h<<(uint(r)%32) | base.B2i32(uint32(P) < uint32(r<<(uint(O-base.I32_clz(Q-r))%32)-Q))
	m.StepsLeft = b - 1
	s = Fn1061(m, R<<2)
	a = m.M
	b = m.StepsLeft
	if s == O {
		V = G
		goto f
	}
	k = G
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+k)))
	*(*int32)(unsafe.Add(a, uint32(k+s))) = am
	S = k + 4
	if uint32(g+S) < uint32(g+h<<2) {
		k = S
		goto u
	}
	T = s
	U = R
	goto g
v:
	m.StepsLeft = b - 1
	N = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		T = N
		U = 1
		goto g
	}
	i = 0
	goto b
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h == 0 {
		goto v
	}
	if uint32(h) < 268435456 {
		goto t
	}
	i = 0
	goto b
r:
	i = 0
	goto b
s:
	I = 4
	p = o
	q = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	J = 4
	K = q + J
	if uint32(K) < uint32(H<<2+I) {
		p = p + J
		q = K
		goto w
	}
	goto e
	goto e
}
func Fn3600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, h, i, o, D, p, E, F, j, q, G, r, s, k, l int32
	var n, H, I, t, J, K, L, N, u, O, P, v, e, w, x, Q int32
	var R, y, z, S, A, B, C, T, f, U, g, V int32
	_, _ = L, R
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto c
	}
	d = b & -1048576
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != 4 {
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(int32(1)<<(uint(i)%32)&28 == 0)|base.B2i32(E == -1) != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(F)+3752))
	if j == 0 {
		goto a
	}
	q = int32(uint32(b) >> 3)
	G = *(*int32)(unsafe.Add(a, uint32(b&-4096)+16))
	r = 5
	s = q&511 + G<<(uint(r)%32)
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(k<<(uint(r)%32)) <= uint32(s+1) {
		goto a
	}
	l = int32(uint32(s) >> 5)
	if uint32(k) <= uint32(l) {
		goto f
	}
	n = int32(1) << (uint(q) % 32)
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(H+l<<2)))
	if n&I == 0 {
		goto a
	}
	t = d + int32(uint32(b)>>6)&16380 - 192
	J = 0
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if K&n == J {
		goto g
	}
	u = h
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if P == 1 {
		goto i
	}
	v = O
j:
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if e == 0 {
		goto a
	}
	w = int32(1) << (uint(int32(uint32(e)>>3)) % 32)
	x = e&-1048576 | int32(uint32(e)>>6)&16380 - 192
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if w&Q != 0 {
		goto a
	}
	R = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(w)))
a:
	y = 1
	z = d - -64
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(b)>>6)&16380-256)))))
	A = int32(uint32(b) >> 3)
	if int32(uint32(S)>>(uint(A)%32))&y != 0 {
		f = y
		goto b
	}
	B = 1
	C = A&131071 + B
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(C)>>3)&32764-256)))))
	f = int32(uint32(T)>>(uint(C)%32)) & B
b:
	m.StepsLeft = c
	return f
c:
	m.StepsLeft = c
	return 1
f:
	U = m.G0
	g = U - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	m.StepsLeft = c - 1
	V = Fn10873(m, 8584077, g)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = V
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if D != o {
		f = o
		goto b
	}
	p = 1
	if p<<(uint(i)%32)&12 == 0 {
		f = p
		goto b
	}
	goto e
g:
	L = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	u = N
	goto h
i:
	v = b
	goto j
}
func Fn3689(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, p, L, q, i, N, r, s, t, O, u, j, P, v, w, Q int32
	var d, x, y, f, z, g, k, A, B, l, R, C, D, E, F, n int32
	var h, o, S, G, H, I, J, K, e, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c&1048575 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	u = t << 2
	j = O
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(c-P) <= 1048575 {
		goto c
	}
	v = 4
	w = u - v
	if w != 0 {
		u = w
		j = j + v
		goto g
	}
b:
	m.StepsLeft = b
	return
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	if Q == 0 {
		e = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	x = -2
	y = c * -480352335
	if uint32(y) <= 1 {
		goto h
	}
	f = y & x
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+776)))
	g = int32(uint32(f) >> (uint(z) % 32))
	k = *(*int32)(unsafe.Add(a, uint32(d+g<<2)))
	if k == 0 {
		e = c
		goto a
	}
	A = 32 - z
	if d != 0 {
		goto j
	}
	B = 0
k:
	l = d + B<<2
	if f == k&-2 {
		goto l
	}
m:
	C = -1
	D = int32(int64(C<<(uint(A)%32)) ^ int64(C))
	E = D & (g + 1)
	F = *(*int32)(unsafe.Add(a, uint32(d+E<<2)))
	if F == 0 {
		e = c
		goto a
	}
	n = F
	h = E
	o = 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == n&-2 {
		goto o
	}
p:
	G = (h + o) & D
	H = *(*int32)(unsafe.Add(a, uint32(d+G<<2)))
	if H != 0 {
		n = H
		h = G
		o = o + 1
		goto n
	}
	e = c
a:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	goto b
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = p << 2
	i = L
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c-N) <= 1048575 {
		goto c
	}
	r = 4
	s = q - r
	if s != 0 {
		q = s
		i = i + r
		goto q
	}
	goto f
h:
	f = x
	goto i
j:
	B = int32(1) << (uint(A) % 32)
	goto k
d:
	if 1 < uint32(I) {
		goto r
	}
	K = c
s:
	e = K
	goto a
l:
	R = *(*int32)(unsafe.Add(a, uint32(l+g<<3)))
	if R == c {
		I = k
		J = g
		goto d
	}
	goto m
o:
	S = *(*int32)(unsafe.Add(a, uint32(l+h<<3)))
	if S == c {
		I = n
		J = h
		goto d
	}
	goto p
r:
	K = l + J<<3 + 4
	goto s
}
func Fn3703(m *base.Module, l0 int32) int32 {
	var h uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, z, A, B, C, D, E, f, F, o, G, H, e, i, I, j int32
	var k, J, p, q, K, r, s, t, L, l, d, N, u, v, w, x int32
	var y, O, P, g, n, Q, R int32
	var S, T int64
	_, _ = E, K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25401252
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if uint32(A) < 5 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+52))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(f)
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+25)) = uint16(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25400680
	o = l0 + 128
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G == f {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if H == 0 {
		goto a
	}
	e = l0 + 140
f:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	I = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(i), base.Ui32(i|-2147483648)))
	if i != I {
		goto f
	}
	j = l0 + 136
g:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	J = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(k), base.Ui32(k+1)))
	if k != J {
		goto g
	}
	p = 2147483647
	q = 0
	K = base.AtomicNotify(m, j, q, p)
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r&p == q {
		goto a
	}
	s = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, e, 0, s)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t&2147483647 != 0 {
		s = t
		goto h
	}
a:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if 3 <= uint32(L) {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if l == N {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(l)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+48))
	w = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if v|w != 0 {
		goto i
	}
	if l != 2 {
		goto b
	}
	x = 0
	if u&1 == x {
		goto b
	}
	y = x
j:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = w
	S = *(*int64)(unsafe.Add(a, uint32(d)+36))
	T = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = S
	O = y & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(O)
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25400100
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if P != 0 {
		goto c
	}
	g = l0 + 4
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == g {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
c:
	m.StepsLeft = b
	return l0
i:
	y = u ^ 1
	goto j
}
func Fn3752(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, E, o, d, e, p, F, q, r, G, s, g, t, h, H, u int32
	var v, w, i, I, x, y, z, j, J, A, B, c, C, K, k, l int32
	var n, L, D int32
	var N int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1840))
	if f != 0 {
		goto e
	}
	s = 0
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+1844)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1848)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+1840)) = g
	N = *(*int64)(unsafe.Add(a, uint32(l0)+1832))
	*(*int64)(unsafe.Add(a, uint32(l0)+1832)) = N&-256 + 286
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1740))
	if t == g {
		goto a
	}
	h = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+20)), uint32(H))
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u&1 != 0 {
		goto a
	}
	v = u & -2
	if v != 0 {
		h = v
		goto g
	}
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1744))
	if w == 0 {
		goto b
	}
	i = w
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+20)), uint32(I))
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x&1 != 0 {
		goto b
	}
	y = x & -2
	if y != 0 {
		i = y
		goto h
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1748))
	if z == 0 {
		goto c
	}
	j = z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+20)), uint32(J))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if A&1 != 0 {
		goto j
	}
	B = A & -2
	if B != 0 {
		j = B
		goto i
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1748))
	if c == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1744))
	if C == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(C)+8))
	k = -2
	l = K & k
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	D = L & k
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(n&k)+8)) = n&1 | D
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+1748)) = 0
c:
	m.StepsLeft = b
	return
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1832)))
	o = int32(1) << (uint(32-E) % 32)
	d = f
	e = o<<2 + f + 16
	p = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(F) < 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if e == q {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	r = p - 1
	if r != 0 {
		d = d + 4
		e = e + 24
		p = r
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1840))
	s = G
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+1744)) = c
	goto l
}
func Fn3945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, aE, h, c, aF, y, L, i, n, z, N, e, aG, A, o, B int32
	var p, j, O, P, Q, R, S, q, T, aH, C, U, V, W, aI, aJ int32
	var X, Y, aK, Z, f, aL, D, r, E, s, k, aa, ab, ac, ad, ae int32
	var t, af, aM, F, ag, ah, ai, aN, aO, aj, ak, aP, aQ, aR, aS, al int32
	var u, am, an, l, ao, ap, aq, ar, d, as, at, au, G, v, aT, w int32
	var aU, aV, x, H, I, J, aW, aX, K, g, aY, aZ, a0, av, a1, aw int32
	var a2, a3, ax, ay, az, aA, aB, aC, a4, a5, a6 int32
	var a7, a8 int64
	aD = l1
	aE = m.G0
	h = aE - 16
	m.G0 = h
	c = l0 + 32
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	L = aF - y
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = i + 8
	if l3 != 0 {
		goto h
	}
	z = l0 + 72
i:
	if l2 != 0 {
		goto j
	}
	if uint32(L) < uint32(n) {
		goto k
	}
	aj = i
	ak = y
l:
	aP = 48
	*(*uint8)(unsafe.Add(a, uint32(ak+aj))) = uint8(aP)
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(aQ+aR+2))) = uint16(aD)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	al = aS + 4
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = al
	u = *(*int32)(unsafe.Add(a, uint32(z)))
	if u&1 != 0 {
		goto n
	}
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = al << (uint(aA) % 32)
	if uint32(u) < 4294967294 {
		goto o
	}
	aB = 0
p:
	aC = aB
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(a4+a5+4))) = aC
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a6 + 8
	m.G0 = h + 16
	m.StepsLeft = b
	return
h:
	z = l3
	goto i
j:
	if uint32(L) < uint32(n) {
		goto r
	}
	X = i
	Y = y
s:
	aK = 51
	*(*uint8)(unsafe.Add(a, uint32(Y+X))) = uint8(aK)
	goto m
r:
	N = 1024
	if uint32(n) < uint32(N) {
		e = N
		goto c
	}
	if uint32(n) <= 1048576 {
		e = int32(1) << (uint(0-base.I32_clz(i+7)) % 32)
		goto c
	}
	e = (i + 1048583) & -1048576
c:
	aG = m.G0
	A = aG - 32
	m.G0 = A
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = o - B
	if uint32(p) < uint32(e) {
		goto t
	}
	if uint32(p) <= uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + B
a:
	m.G0 = A + 32
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	X = aI
	Y = aJ
	goto s
u:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = e - p
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= uint32(O-o) {
		goto v
	}
	if e < 0 {
		goto u
	}
	P = O - B
	Q = P << 1
	if uint32(e) < uint32(Q) {
		goto w
	}
	R = e
x:
	if 1073741823 <= uint32(P) {
		goto y
	}
	S = R
z:
	m.StepsLeft = b - 1
	q = Fn3894(m, A+12, S, p, l0+48)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if j != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = T + j
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = aH + (C - U)
	W = U - C
	if W != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	a7 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	goto a
v:
	if j != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + j
	goto a
E:
	base.MemoryFill(m, o, int32(0), j)
	goto F
w:
	R = Q
	goto x
y:
	S = 2147483647
	goto z
A:
	base.MemoryFill(m, T, int32(0), j)
	goto B
C:
	base.MemoryCopy(m, V, C, W)
	goto D
k:
	Z = 1024
	if uint32(n) < uint32(Z) {
		f = Z
		goto d
	}
	if uint32(n) <= 1048576 {
		f = int32(1) << (uint(0-base.I32_clz(i+7)) % 32)
		goto d
	}
	f = (i + 1048583) & -1048576
d:
	aL = m.G0
	D = aL - 32
	m.G0 = D
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = r - E
	if uint32(s) < uint32(f) {
		goto G
	}
	if uint32(s) <= uint32(f) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f + E
b:
	m.G0 = D + 32
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = aN
	ak = aO
	goto l
H:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	k = f - s
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(k) <= uint32(aa-r) {
		goto I
	}
	if f < 0 {
		goto H
	}
	ab = aa - E
	ac = ab << 1
	if uint32(f) < uint32(ac) {
		goto J
	}
	ad = f
K:
	if 1073741823 <= uint32(ab) {
		goto L
	}
	ae = ad
M:
	m.StepsLeft = b - 1
	t = Fn3894(m, D+12, ae, s, l0+48)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if k != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af + k
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = aM + (F - ag)
	ai = ag - F
	if ai != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	a8 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a8
	goto b
I:
	if k != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + k
	goto b
R:
	base.MemoryFill(m, r, int32(0), k)
	goto S
J:
	ad = ac
	goto K
L:
	ae = 2147483647
	goto M
N:
	base.MemoryFill(m, af, int32(0), k)
	goto O
P:
	base.MemoryCopy(m, ah, F, ai)
	goto Q
n:
	am = int32(uint32(u) >> 1)
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	an = h + 8
	l = l0 + 56
	ao = h + 4
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ap == 0 {
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ao)))
	d = ap
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ar < as {
		goto U
	}
	if ar <= as {
		goto V
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au != 0 {
		d = au
		goto e
	}
	G = d
	v = d + 4
f:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	w = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if uint32(aU) <= 23 {
		goto W
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+4))
	I = (0-H)&7 + H
	J = I + 24
	aW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if base.B2i32(uint32(aW) < uint32(J))|base.B2i32(uint32(J) < uint32(H)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = J
	if I != 0 {
		g = I
		goto X
	}
g:
	m.StepsLeft = b - 1
	aX = Fn2611(m, w, 24)
	a = m.M
	b = m.StepsLeft
	K = aX
Y:
	if K == 0 {
		goto Z
	}
	g = K
X:
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(a0)))
	if av != 0 {
		goto aa
	}
	aw = g
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	Fn3977(m, a2, aw)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a3 + ax
	ay = g
	az = ax
ac:
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(an))) = ay
	aC = am
	goto q
Z:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aq = l0 + 60
	G = aq
	v = aq
	goto f
U:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 0 {
		d = at
		goto e
	}
	G = d
	v = d
	goto f
V:
	ay = d
	az = 0
	goto ac
W:
	m.StepsLeft = b - 1
	aV = Fn2612(m, w, 24)
	a = m.M
	b = m.StepsLeft
	K = aV
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = a1
	goto ab
o:
	aB = int32(uint32(u) >> (uint(aA) % 32))
	goto p
}
func Fn4102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, A, q, e, r, B, s, t, f, g, u, C, D int32
	var h, i, v, j, w, E, x, y, k, l, z, F, G, n int32
	o = 0
	c = l0
	d = o
	p = o
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		A = *(*int32)(unsafe.Add(a, uint32(c)))
		q = A - 1
		e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		if e < r {
			*(*int32)(unsafe.Add(a, uint32(l2)+8)) = e + 1
			B = *(*int32)(unsafe.Add(a, uint32(l2)))
			*(*int64)(unsafe.Add(a, uint32(B+e<<3))) = base.I64_extend_i32_u(d)&65535 | base.I64_extend_i32_u(q)<<32
		} else {
			s = 1
			t = r<<(uint(s)%32) | s
			m.StepsLeft = b - 1
			f = Fn11164(m, l3, t, 3, 536870911)
			a = m.M
			b = m.StepsLeft
			g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			if 0 < g {
				u = g << 3
				if u != 0 {
					C = *(*int32)(unsafe.Add(a, uint32(l2)))
					base.MemoryCopy(m, f, C, u)
				} else {
				}
				D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				h = D
			} else {
				h = g
			}
			*(*int32)(unsafe.Add(a, uint32(l2)+4)) = t
			*(*int32)(unsafe.Add(a, uint32(l2))) = f
			*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h + 1
			*(*int64)(unsafe.Add(a, uint32(f+h<<3))) = base.I64_extend_i32_u(d)&65535 | base.I64_extend_i32_u(q)<<32
		}
		i = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
		v = p + 2
		if uint32(v) < uint32(l1-1) {
			c = c + 8
			d = i
			p = v
			continue
		}
		break
		break
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if j < w {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = j + 1
		E = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(E+j<<3))) = base.I64_extend_i32_u(i) | 4785070309113856
		m.StepsLeft = b
		return
	}
	x = 1
	y = w<<(uint(x)%32) | x
	m.StepsLeft = b - 1
	k = Fn11164(m, l3, y, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < l {
		z = l << 3
		if z != 0 {
			F = *(*int32)(unsafe.Add(a, uint32(l2)))
			base.MemoryCopy(m, k, F, z)
		} else {
		}
		G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		n = G
	} else {
		n = l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n + 1
	*(*int64)(unsafe.Add(a, uint32(k+n<<3))) = base.I64_extend_i32_u(i) | 4785070309113856
	m.StepsLeft = b
	return
}
func Fn4103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, R, k, l, w, x, S, T, U, V, W, h, X, Y, i, n int32
	var o, p, Z, aa, q, c, ab, r, y, z, A, d, B, C, e, D int32
	var E, F, s, j, g, ac, ad, G, ae, H, af, ag, I, ah, ai, aj int32
	var t, J, ak, K, al, L, am, N, an, ao, ap, aq, O, P, ar, f int32
	var u, as, Q int32
	_, _ = am, ao
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = l2
	l = R
	w = v << 2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+24)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(x)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(X) <= 55 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = (0-n)&7 + n
	p = o + 56
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(Z) < uint32(p))|base.B2i32(uint32(p) < uint32(n)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	if o != 0 {
		c = o
		goto k
	}
b:
	m.StepsLeft = b - 1
	aa = Fn2611(m, h, 56)
	a = m.M
	b = m.StepsLeft
	q = aa
l:
	if q == 0 {
		goto m
	}
	c = q
k:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+36))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(V)
	y = 1
	z = T << (uint(y) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z | y
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407640
	A = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if A == r {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B == 0 {
		goto n
	}
	e = B
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(c) < uint32(D) {
		goto o
	}
	if uint32(c) <= uint32(D) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F != 0 {
		e = F
		goto c
	}
	s = e
	j = e + 4
e:
	m.StepsLeft = b - 1
	g = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return Q
h:
	Q = l2
	goto f
q:
	ar = m.G0
	f = ar - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8402548
	u = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, u, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	as = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	Fn973(m, as, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = u
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto q
j:
	m.StepsLeft = b - 1
	Y = Fn2612(m, h, 56)
	a = m.M
	b = m.StepsLeft
	q = Y
	goto l
a:
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if ai == 1 {
		goto r
	}
s:
	O = 4
	P = w - O
	if P != 0 {
		k = c
		l = l + O
		w = P
		goto i
	}
	Q = c
	goto f
d:
	goto a
n:
	C = d + 4
	s = C
	j = C
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E != 0 {
		e = E
		goto c
	}
	s = e
	j = e
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(ad)))
	if G != 0 {
		goto t
	}
	H = g
u:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn3977(m, af, H)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag + I
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah + I
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	H = ae
	goto u
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	t = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	J = 0
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	K = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	al = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if J < al {
		goto v
	}
g:
	m.StepsLeft = b - 1
	ao = Fn3887(m, K, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	m.StepsLeft = b - 1
	Fn4070(m, aq, c)
	a = m.M
	b = m.StepsLeft
	goto s
v:
	L = J
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	am = Fn3887(m, K, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	N = L + 1
	an = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if N < an {
		L = N
		goto w
	}
	goto g
	goto g
}
func Fn4118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, W, X, j, Y, Z, aa, J, x, q, ar, as, ab, at, t, y int32
	var au, z, c, av, g, A, K, aw, ax, o, L, ay, u, az, aA, ac int32
	var k, aB, aC, r, N, B, aD, aE, ad, ae, l, O, aF, v, aG, aH int32
	var af, n, aI, aJ, s, P, C, aK, aL, ag, aM, d, aN, D, f, E int32
	var Q, F, ah, R, aO, w, ai, aj, aP, h, ak, al, am, S, G, p int32
	var aQ, aR, an, aS, ao, aT, aU, ap, aV, T, aW, aX, aY, aZ, U, a0 int32
	var a1, a2, a3, a4, a5, a6, aq, a7, a8, a9, ba, bb, V, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, i, bx, H, I, by int32
	var bz, bA, bB, bC, bD, bE int64
	_, _, _, _, _, _, _, _, _, _, _ = aO, a4, a8, bg, bj, bl, bn, bp, br, bt, bv
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W == 0 {
		goto k
	}
	j = W
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(l1) < uint32(Y) {
		goto l
	}
	if uint32(l1) <= uint32(Y) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aa != 0 {
		j = aa
		goto d
	}
	J = j
	x = j + 4
e:
	m.StepsLeft = b - 1
	q = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(as)))
	if ab != 0 {
		goto n
	}
	t = q
o:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = base.B2i32(y == t)
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(au)
	if y == t {
		goto b
	}
	z = t
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(z)+8))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if av != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == c {
		goto q
	}
	if A == 0 {
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if aE != 0 {
		goto f
	}
	ad = A
r:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(base.B2i32(y == g))
	*(*uint8)(unsafe.Add(a, uint32(ad)+12)) = uint8(ae)
	if g != y {
		z = g
		goto p
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aL + ag
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aM + ag
c:
	d = l0 + 4
	aN = m.G0
	D = aN - 16
	m.G0 = D
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto g
	}
	E = f + 4
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Q == 0 {
		goto s
	}
	F = Q
	ah = E
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aO = base.B2i32(uint32(R) < uint32(l1))
	if uint32(R) < uint32(l1) {
		goto u
	}
	w = F
v:
	if uint32(R) < uint32(l1) {
		goto w
	}
	ai = 0
x:
	aj = *(*int32)(unsafe.Add(a, uint32(F+ai)))
	if aj != 0 {
		F = aj
		ah = w
		goto t
	}
	if w != E {
		goto y
	}
z:
	h = Q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(l1) < uint32(ak) {
		goto A
	}
	if uint32(l1) <= uint32(ak) {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if am != 0 {
		h = am
		goto h
	}
	S = h
	G = h + 4
i:
	m.StepsLeft = b - 1
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(aR)))
	if an != 0 {
		goto D
	}
	ao = p
E:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aT, ao)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aU + ap
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aV + ap
	T = p
j:
	aW = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if aX == 1 {
		goto F
	}
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(a6)
	aq = 1
	m.StepsLeft = b - 1
	a7 = Fn3887(m, a5, D+15, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a8 = Fn658(m, a7, aW)
	a = m.M
	b = m.StepsLeft
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if a9 != aq {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bb = Fn3887(m, ba, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	V = 1
	m.StepsLeft = b - 1
	bc = Fn3887(m, bb, 8578998, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bd = Fn3887(m, bc, 8573190, V)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bf = Fn658(m, bd, be)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bg = Fn3887(m, bf, 8478658, V)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = D + 16
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch bh {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	default:
	}
a:
	m.StepsLeft = b
	return 0
m:
	bw = m.G0
	i = bw + -64
	m.G0 = i
	bx = int32(*(*uint16)(unsafe.Add(a, _consts[139])))
	*(*uint16)(unsafe.Add(a, uint32(i)+48)) = uint16(bx)
	bz = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bE
	H = 24
	I = 32
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(i+I))) = uint8(by)
	if uint32(H) < 16 {
		goto P
	}
	if 17 < uint32(I) {
		H = int32(uint32(H) >> 4)
		I = I - 1
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn10871(m, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	X = e + 4
	J = X
	x = X
	goto e
l:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if Z != 0 {
		j = Z
		goto d
	}
	J = j
	x = j
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	t = at
	goto o
Q:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != z {
		goto R
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto S
	}
	v = g
T:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if aG == c {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
V:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = l
	n = aH
W:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+12)) = uint8(aI)
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(aJ)
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	if P != 0 {
		goto X
	}
Y:
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if aK == n {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
aa:
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	goto b
f:
	goto Q
q:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K == 0 {
		goto ab
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if aw == 0 {
		ad = K
		goto r
	}
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax == z {
		goto ac
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	if L != 0 {
		goto ad
	}
	u = g
ae:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if az == c {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
ag:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = o
	k = aA
ah:
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+12)) = uint8(aB)
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(aC)
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto ai
	}
aj:
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD == k {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
al:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	goto b
ac:
	ac = c
	k = g
	goto ah
ad:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = ay
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = k
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	goto al
R:
	af = c
	n = g
	goto W
S:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aF
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = n
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	goto aa
C:
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	S = E
	G = E
	goto i
u:
	w = ah
	goto v
w:
	ai = 4
	goto x
y:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if uint32(aP) <= uint32(l1) {
		T = w
		goto j
	}
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if al != 0 {
		h = al
		goto h
	}
	S = h
	G = h
	goto i
B:
	T = h
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = aS
	goto E
F:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aZ = Fn3887(m, aY, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	U = 1
	m.StepsLeft = b - 1
	a0 = Fn3887(m, aZ, 8578743, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a1 = Fn3887(m, a0, 8573190, U)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	a3 = Fn658(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a4 = Fn3887(m, a3, 8478658, U)
	a = m.M
	b = m.StepsLeft
	goto G
N:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bv = Fn3887(m, bu, 8572451, 2)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bt = Fn3887(m, bs, 8535698, 2)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	br = Fn3887(m, bq, 8483668, 3)
	a = m.M
	b = m.StepsLeft
	goto a
H:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bp = Fn3887(m, bo, 8483655, 3)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bn = Fn3887(m, bm, 8539942, 3)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bl = Fn3887(m, bk, 8487932, 3)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bj = Fn3887(m, bi, 8487928, 3)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn4119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, t, d, aa, ab, j, ac, ad, ae, K, y, q, aB, aC, af, aD int32
	var u, z, aE, A, c, aF, f, B, L, aG, aH, o, N, aI, v, aJ int32
	var aK, ag, k, aL, aM, r, O, C, aN, aO, ah, ai, l, P, aP, w int32
	var aQ, aR, aj, n, aS, aT, s, Q, D, aU, aV, ak, aW, g, aX, E int32
	var e, F, R, G, al, S, aY, x, am, an, aZ, h, ao, ap, aq, T int32
	var H, p, a0, a1, ar, a2, as, a3, a4, at, a5, U, a6, a7, a8, a9 int32
	var V, ba, bb, bc, bd, be, bf, bg, au, bh, bi, bj, bk, bl, W, bm int32
	var bn, bo, bp, bq, br, bs, av, bt, X, aw, bu, Y, Z, ax, ay, bv int32
	var bw, az, bx, by, bz, i, bA, I, J, bB int32
	var bC, bD, bE, bF, bG, bH int64
	_, _, _, _, _, _, _ = aY, be, bi, bq, bs, bw, by
	aA = m.G0
	t = aA - 16
	m.G0 = t
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa == 0 {
		goto j
	}
	j = aa
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(l1) < uint32(ac) {
		goto k
	}
	if uint32(l1) <= uint32(ac) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ae != 0 {
		j = ae
		goto c
	}
	K = j
	y = j + 4
d:
	m.StepsLeft = b - 1
	q = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(aC)))
	if af != 0 {
		goto m
	}
	u = q
n:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = base.B2i32(z == u)
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(aE)
	if z == u {
		goto a
	}
	A = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aF != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B == c {
		goto p
	}
	if B == 0 {
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if aO != 0 {
		goto e
	}
	ah = B
q:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(z == f))
	*(*uint8)(unsafe.Add(a, uint32(ah)+12)) = uint8(ai)
	if f != z {
		A = f
		goto o
	}
a:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV + ak
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aW + ak
b:
	g = l0 + 4
	aX = m.G0
	E = aX - 16
	m.G0 = E
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e == 0 {
		goto f
	}
	F = e + 4
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R == 0 {
		goto r
	}
	G = R
	al = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aY = base.B2i32(uint32(S) < uint32(l1))
	if uint32(S) < uint32(l1) {
		goto t
	}
	x = G
u:
	if uint32(S) < uint32(l1) {
		goto v
	}
	am = 0
w:
	an = *(*int32)(unsafe.Add(a, uint32(G+am)))
	if an != 0 {
		G = an
		al = x
		goto s
	}
	if x != F {
		goto x
	}
y:
	h = R
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(l1) < uint32(ao) {
		goto z
	}
	if uint32(l1) <= uint32(ao) {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aq != 0 {
		h = aq
		goto g
	}
	T = h
	H = h + 4
h:
	m.StepsLeft = b - 1
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ar != 0 {
		goto C
	}
	as = p
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, a3, as)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4 + at
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a5 + at
	U = p
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if a7 == 1 {
		goto E
	}
F:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(bg)
	au = 1
	m.StepsLeft = b - 1
	bh = Fn3887(m, bf, E+15, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bi = Fn658(m, bh, a6)
	a = m.M
	b = m.StepsLeft
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if bj != au {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bl = Fn3887(m, bk, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	W = 1
	m.StepsLeft = b - 1
	bm = Fn3887(m, bl, 8578998, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bn = Fn3887(m, bm, 8573190, W)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	bp = Fn658(m, bn, bo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bq = Fn3887(m, bp, 8478658, W)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = E + 16
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bs = Fn3887(m, br, 8627150, 1)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < av {
		goto G
	}
H:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	by = Fn3887(m, bx, 8627150, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + 16
	m.StepsLeft = b
	return 0
l:
	bz = m.G0
	i = bz + -64
	m.G0 = i
	bA = int32(*(*uint16)(unsafe.Add(a, _consts[139])))
	*(*uint16)(unsafe.Add(a, uint32(i)+48)) = uint16(bA)
	bC = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bH
	I = 24
	J = 32
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(I&15)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(i+J))) = uint8(bB)
	if uint32(I) < 16 {
		goto J
	}
	if 17 < uint32(J) {
		I = int32(uint32(I) >> 4)
		J = J - 1
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn10871(m, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ab = d + 4
	K = ab
	y = ab
	goto d
k:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad != 0 {
		j = ad
		goto c
	}
	K = j
	y = j
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	u = aD
	goto n
K:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != A {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto M
	}
	w = f
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if aQ == c {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
P:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aj = l
	n = aR
Q:
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+12)) = uint8(aS)
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(aT)
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Q
	if Q != 0 {
		goto R
	}
S:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if aU == n {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
U:
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	goto a
e:
	goto K
p:
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if L == 0 {
		goto V
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L)+12)))
	if aG == 0 {
		ah = L
		goto q
	}
V:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH == A {
		goto W
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	if N != 0 {
		goto X
	}
	v = f
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aJ == c {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
aa:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = o
	k = aK
ab:
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+12)) = uint8(aL)
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(aM)
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto ac
	}
ad:
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == k {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = r
af:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	goto a
W:
	ag = c
	k = f
	goto ab
X:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aI
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = k
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	goto af
L:
	aj = c
	n = f
	goto Q
M:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = c
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aP
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	goto U
B:
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = F
	H = F
	goto h
t:
	x = al
	goto u
v:
	am = 4
	goto w
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if uint32(aZ) <= uint32(l1) {
		U = x
		goto i
	}
	goto y
z:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if ap != 0 {
		h = ap
		goto g
	}
	T = h
	H = h
	goto h
A:
	U = h
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	as = a2
	goto D
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	a9 = Fn3887(m, a8, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	V = 1
	m.StepsLeft = b - 1
	ba = Fn3887(m, a9, 8578743, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bb = Fn3887(m, ba, 8573190, V)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	bd = Fn658(m, bb, bc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = Fn3887(m, bd, 8478658, V)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = bt
	aw = av
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	Z = t + 6
	if uint32(Y) < 256 {
		goto ah
	}
	ax = 8401501
ai:
	if uint32((Y-33)&65535) < 94 {
		goto aj
	}
	ay = ax
ak:
	m.StepsLeft = b - 1
	Fn11121(m, Z, ay, t, 9, 10)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bv = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bw = Fn3887(m, bu, Z, bv)
	a = m.M
	b = m.StepsLeft
	az = aw - 1
	if az != 0 {
		X = X + 2
		aw = az
		goto ag
	}
	goto H
ah:
	ax = 8401508
	goto ai
aj:
	ay = 8534825
	goto ak
}
func Fn4120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, X, Y, i, Z, aa, ab, J, x, q, ax, ay, ac, az, t, y int32
	var aA, z, c, aB, f, A, K, aC, aD, o, L, aE, u, aF, aG, ad int32
	var j, aH, aI, r, N, B, aJ, aK, ae, af, k, O, aL, v, aM, aN int32
	var ag, l, aO, aP, s, P, C, aQ, aR, ah, aS, n, aT, D, e, E int32
	var Q, F, ai, R, aU, w, aj, ak, aV, g, al, am, an, S, G, p int32
	var aW, aX, ao, aY, ap, aZ, a0, aq, a1, T, a2, a3, a4, a5, U, a6 int32
	var a7, a8, a9, ba, bb, bc, ar, bd, be, bf, bg, bh, V, bi, bj, bk int32
	var bl, bm, bn, bo, as, bp, bq, br, bs, bt, bu, at, W, bv, au, bw int32
	var bx, av, by, bz, bA, aw, bB, bC, bD, bE, h, bF, H, I, bG int32
	var bH, bI, bJ, bK, bL, bM int64
	_, _, _, _, _, _, _, _, _ = aU, ba, be, bm, br, bt, bw, bA, bD
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X == 0 {
		goto k
	}
	i = X
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(l1) < uint32(Z) {
		goto l
	}
	if uint32(l1) <= uint32(Z) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ab != 0 {
		i = ab
		goto c
	}
	J = i
	x = i + 4
d:
	m.StepsLeft = b - 1
	q = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ac != 0 {
		goto n
	}
	t = q
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = base.B2i32(y == t)
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(aA)
	if y == t {
		goto a
	}
	z = t
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aB != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A == c {
		goto q
	}
	if A == 0 {
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if aK != 0 {
		goto e
	}
	ae = A
r:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(y == f))
	*(*uint8)(unsafe.Add(a, uint32(ae)+12)) = uint8(af)
	if f != y {
		z = f
		goto p
	}
a:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR + ah
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS + ah
b:
	n = l0 + 4
	aT = m.G0
	D = aT - 16
	m.G0 = D
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if e == 0 {
		goto f
	}
	E = e + 4
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q == 0 {
		goto s
	}
	F = Q
	ai = E
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aU = base.B2i32(uint32(R) < uint32(l1))
	if uint32(R) < uint32(l1) {
		goto u
	}
	w = F
v:
	if uint32(R) < uint32(l1) {
		goto w
	}
	aj = 0
x:
	ak = *(*int32)(unsafe.Add(a, uint32(F+aj)))
	if ak != 0 {
		F = ak
		ai = w
		goto t
	}
	if w != E {
		goto y
	}
z:
	g = Q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(l1) < uint32(al) {
		goto A
	}
	if uint32(l1) <= uint32(al) {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if an != 0 {
		g = an
		goto g
	}
	S = g
	G = g + 4
h:
	m.StepsLeft = b - 1
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ao != 0 {
		goto D
	}
	ap = p
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aZ, ap)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a0 + aq
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a1 + aq
	T = p
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if a3 == 1 {
		goto F
	}
G:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(bc)
	ar = 1
	m.StepsLeft = b - 1
	bd = Fn3887(m, bb, D+15, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = Fn658(m, bd, a2)
	a = m.M
	b = m.StepsLeft
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if bf != ar {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	bh = Fn3887(m, bg, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	V = 1
	m.StepsLeft = b - 1
	bi = Fn3887(m, bh, 8578998, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn3887(m, bi, 8573190, V)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	bl = Fn658(m, bj, bk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bm = Fn3887(m, bl, 8478658, V)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = D + 16
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bn == 1 {
		goto H
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	bt = Fn3887(m, bs, 8628171, 2)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < bu {
		goto I
	}
j:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	bD = Fn3887(m, bC, 8623502, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
m:
	bE = m.G0
	h = bE + -64
	m.G0 = h
	bF = int32(*(*uint16)(unsafe.Add(a, _consts[139])))
	*(*uint16)(unsafe.Add(a, uint32(h)+48)) = uint16(bF)
	bH = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(h))) = bM
	H = 24
	I = 32
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(h+I))) = uint8(bG)
	if uint32(H) < 16 {
		goto K
	}
	if 17 < uint32(I) {
		H = int32(uint32(H) >> 4)
		I = I - 1
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn10871(m, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = d + 4
	J = Y
	x = Y
	goto d
l:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa != 0 {
		i = aa
		goto c
	}
	J = i
	x = i
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	t = az
	goto o
L:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != z {
		goto M
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto N
	}
	v = f
O:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM == c {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = k
	l = aN
R:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+12)) = uint8(aO)
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(aP)
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	if P != 0 {
		goto S
	}
T:
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aQ == l {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
V:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	goto a
e:
	goto L
q:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K == 0 {
		goto W
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if aC == 0 {
		ae = K
		goto r
	}
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD == z {
		goto X
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	if L != 0 {
		goto Y
	}
	u = f
Z:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if aF == c {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
ab:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = o
	j = aG
ac:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+12)) = uint8(aH)
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(aI)
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto ad
	}
ae:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == j {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
ag:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	goto a
X:
	ad = c
	j = f
	goto ac
Y:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = aE
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	goto ag
M:
	ag = c
	l = f
	goto R
N:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aL
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = l
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	goto V
C:
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	S = E
	G = E
	goto h
u:
	w = ai
	goto v
w:
	aj = 4
	goto x
y:
	aV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if uint32(aV) <= uint32(l1) {
		T = w
		goto i
	}
	goto z
A:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am != 0 {
		g = am
		goto g
	}
	S = g
	G = g
	goto h
B:
	T = g
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	ap = aY
	goto E
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	a5 = Fn3887(m, a4, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	U = 1
	m.StepsLeft = b - 1
	a6 = Fn3887(m, a5, 8578743, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn3887(m, a6, 8573190, U)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	a9 = Fn658(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ba = Fn3887(m, a9, 8478658, U)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(as)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, as, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
I:
	at = 0
	W = 8
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = 1
	m.StepsLeft = b - 1
	bw = Fn3887(m, bv, 8629913, au)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bx+W)))
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+8))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, av, l0, l2)
	a = m.M
	b = m.StepsLeft
	aw = at + au
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aw < bB {
		at = aw
		W = W + 12
		goto ah
	}
	goto j
	goto j
}
func Fn4121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, X, i, Y, Z, aa, J, x, q, ax, ay, ab, az, t, y int32
	var aA, z, c, aB, f, A, K, aC, aD, o, L, aE, u, aF, aG, ac int32
	var j, aH, aI, r, N, B, aJ, aK, ad, ae, k, O, aL, v, aM, aN int32
	var af, l, aO, aP, s, P, C, aQ, aR, ag, aS, n, aT, D, e, E int32
	var Q, F, ah, R, aU, w, ai, aj, aV, g, ak, al, am, S, G, p int32
	var aW, aX, an, aY, ao, aZ, a0, ap, a1, T, a2, a3, a4, a5, U, a6 int32
	var a7, a8, a9, ba, bb, bc, aq, bd, be, bf, bg, bh, V, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, ar, as, bs, bt, bu, bv, at, au, av int32
	var bw, aw, bx, by, bz, bA, bB, bC, h, bD, H, I, bE int32
	var bF, bG, bH, bI, bJ, bK int64
	_, _, _, _, _, _, _, _, _, _ = aU, ba, be, bm, br, bs, bu, bw, bz, bB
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
	q = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab != 0 {
		goto m
	}
	t = q
n:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = base.B2i32(y == t)
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(aA)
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
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aB != 0 {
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
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if aK != 0 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR + ag
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS + ag
b:
	n = l0 + 4
	aT = m.G0
	D = aT - 16
	m.G0 = D
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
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
	aU = base.B2i32(uint32(R) < uint32(l1))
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
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(aX)))
	if an != 0 {
		goto C
	}
	ao = p
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aZ, ao)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a0 + ap
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a1 + ap
	T = p
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if a3 == 1 {
		goto E
	}
F:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(bc)
	aq = 1
	m.StepsLeft = b - 1
	bd = Fn3887(m, bb, D+15, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = Fn658(m, bd, a2)
	a = m.M
	b = m.StepsLeft
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if bf != aq {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	bh = Fn3887(m, bg, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	V = 1
	m.StepsLeft = b - 1
	bi = Fn3887(m, bh, 8578998, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn3887(m, bi, 8573190, V)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	bl = Fn658(m, bj, bk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bm = Fn3887(m, bl, 8478658, V)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = D + 16
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	bo = Fn3887(m, bn, 8629146, 3)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	bq = Fn658(m, bo, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	br = Fn3887(m, bq, 8629913, 1)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if as == 2147483647 {
		goto G
	}
	m.StepsLeft = b - 1
	bt = Fn658(m, ar, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bu = Fn3887(m, bt, 8629913, 1)
	a = m.M
	b = m.StepsLeft
H:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if at == 2 {
		goto I
	}
	au = 8628475
J:
	if at != 0 {
		goto K
	}
	av = 8628571
L:
	m.StepsLeft = b - 1
	bw = Fn3887(m, bv, av, 2)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	m.StepsLeft = b - 1
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, aw, l0, l2)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bB = Fn3887(m, bA, 8623502, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
l:
	bC = m.G0
	h = bC + -64
	m.G0 = h
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[139])))
	*(*uint16)(unsafe.Add(a, uint32(h)+48)) = uint16(bD)
	bF = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(h))) = bK
	H = 24
	I = 32
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(h+I))) = uint8(bE)
	if uint32(H) < 16 {
		goto N
	}
	if 17 < uint32(I) {
		H = int32(uint32(H) >> 4)
		I = I - 1
		goto M
	}
N:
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
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	t = az
	goto n
O:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != z {
		goto P
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto Q
	}
	v = f
R:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM == c {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
T:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = k
	l = aN
U:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+12)) = uint8(aO)
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(aP)
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	if P != 0 {
		goto V
	}
W:
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aQ == l {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
Y:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	goto a
e:
	goto O
p:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K == 0 {
		goto Z
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if aC == 0 {
		ad = K
		goto q
	}
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD == z {
		goto aa
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	if L != 0 {
		goto ab
	}
	u = f
ac:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if aF == c {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
ae:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = o
	j = aG
af:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+12)) = uint8(aH)
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(aI)
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto ag
	}
ah:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == j {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
aj:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	goto a
aa:
	ac = c
	j = f
	goto af
ab:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = aE
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	goto aj
P:
	af = c
	l = f
	goto U
Q:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aL
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = l
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	goto Y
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
	aV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if uint32(aV) <= uint32(l1) {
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
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = aY
	goto D
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	a5 = Fn3887(m, a4, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	U = 1
	m.StepsLeft = b - 1
	a6 = Fn3887(m, a5, 8578743, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn3887(m, a6, 8573190, U)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	a9 = Fn658(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ba = Fn3887(m, a9, 8478658, U)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	m.StepsLeft = b - 1
	bs = Fn3887(m, ar, 8629136, 2)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	au = 8628437
	goto J
K:
	av = au
	goto L
}
func Fn4275(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, f, g, A, B, h, l, n, o, C, D, c, E, v, F, p int32
	var w, x, d, q, i, j, G, H, k, r, s, t, I, J, e, y int32
	var z int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u != l0+16 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(A) <= 63 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = (0-l)&7 + l
	o = n - -64
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(C) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	if n != 0 {
		c = n
		goto b
	}
a:
	m.StepsLeft = b - 1
	D = Fn2611(m, g, 64)
	a = m.M
	b = m.StepsLeft
	c = D
b:
	if c == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = E << 2
	if v != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return 1
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = d << 2
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(G) < uint32(i) {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = (0-r)&7 + r
	t = s + i
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(I) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	if s != 0 {
		e = s
		goto e
	}
d:
	m.StepsLeft = b - 1
	J = Fn2611(m, j, i)
	a = m.M
	b = m.StepsLeft
	e = J
e:
	if e == 0 {
		goto m
	}
	if q == 0 {
		goto f
	}
	if uint32(d) < uint32(q) {
		goto n
	}
	y = q
o:
	z = y << 2
	if z == 0 {
		goto f
	}
	base.MemoryCopy(m, e, u, z)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return 1
p:
	p = 1
	w = 3
	x = f << (uint(w) % 32)
	d = f<<(uint(p)%32) | base.B2i32(uint32(w) < uint32(p<<(uint(0-base.I32_clz(x-p))%32)-x))
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		d = 1
		goto c
	}
	if uint32(f) <= 268435455 {
		goto p
	}
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	B = Fn2612(m, g, 64)
	a = m.M
	b = m.StepsLeft
	c = B
	goto b
i:
	m.StepsLeft = b
	return 0
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, c, F, v)
	goto k
l:
	m.StepsLeft = b - 1
	H = Fn2612(m, j, i)
	a = m.M
	b = m.StepsLeft
	e = H
	goto e
m:
	m.StepsLeft = b
	return 0
n:
	y = d
	goto o
}
func Fn4287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, u, v, w, x, l, n, d, y, z, A, e, o, p, q int32
	var f, g, r, s, B, t, C, c, h, D int32
	var i, E int64
	j = l6
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l7)))
	i = 34359738368
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l0 + 28
	v = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = k
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l0 + 76
	w = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l0 + 140
	x = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0)+196)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = x
	l = l0 + 204
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = l
	if l1 != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
c:
	C = m.G0
	c = C - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8409047
	h = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, h, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	D = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	Fn973(m, D, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = h
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	if 2 <= uint32(d) {
		goto d
	}
	e = 0
	if d == e {
		t = e
		goto e
	}
	o = e
	p = l
f:
	q = 3
	f = p + o<<(uint(q)%32)
	g = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	r = 8
	s = g + r
	if uint32(s) < uint32(n+d<<(uint(q)%32)) {
		f = f + r
		g = s
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	t = B
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = t + d
	goto b
d:
	m.StepsLeft = b - 1
	y = Fn4247(m, l0+188, d)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	o = z
	p = A
	goto f
}
func Fn4297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, J, K, f, i, j, k, L, N, l, c, O, p, P, n, q int32
	var r, g, s, t, u, v, Q, R, w, x, y, z, h, A, S, T int32
	var B, C, D, E, U, V, F, G, H, I, W, d, o, X int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(J) <= 19 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = (0-i)&7 + i
	k = j + 20
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(L) < uint32(k))|base.B2i32(uint32(k) < uint32(i)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	if j != 0 {
		c = j
		goto d
	}
a:
	m.StepsLeft = b - 1
	N = Fn2611(m, e, 20)
	a = m.M
	b = m.StepsLeft
	l = N
e:
	if l == 0 {
		goto f
	}
	c = l
d:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = 25408856
	if p == 1 {
		goto g
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if r == q {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	s = r << 2
	t = 4
	u = s - t
	if u&t == 0 {
		goto h
	}
	z = g
i:
	if u == 0 {
		goto b
	}
	h = z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+32))
	m.StepsLeft = b - 1
	B = m.T0[T].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		goto k
	}
	D = B
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(h+4)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+32))
	m.StepsLeft = b - 1
	F = m.T0[V].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F < G {
		goto m
	}
	H = F
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	I = h + 8
	if I != g+s {
		h = I
		goto j
	}
b:
	m.StepsLeft = b
	return c
f:
	W = m.G0
	d = W - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8402548
	o = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, o, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	X = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	Fn973(m, X, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = o
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	K = Fn2612(m, e, 20)
	a = m.M
	b = m.StepsLeft
	l = K
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	m.StepsLeft = b
	return c
h:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	m.StepsLeft = b - 1
	w = m.T0[R].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w < x {
		goto o
	}
	y = w
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	z = g + 4
	goto i
o:
	y = x
	goto p
k:
	D = C
	goto l
m:
	H = G
	goto n
}
func Fn4437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, D, E, F, G, o, H, p, I, t, u, J, g, K, e int32
	var h, j, L, q, N, O, P, Q, R, S, T, U, V, W, r, X int32
	var i, Y, Z, aa, k, ab int32
	var l, n, v, w, x, y, f, s int64
	var z, A, c, B float64
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(D) < uint32(E) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G0
	k = aa - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	m.StepsLeft = b - 1
	ab = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8616914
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
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(G) <= uint32(F) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(n) {
		goto f
	}
	if uint64(l) < 18446743528248705024 {
		goto i
	}
	z = base.F64_convert_i32_s(base.I32_wrap_i64(l))
j:
	if uint64(n) < 18446743528248705024 {
		goto k
	}
	A = base.F64_convert_i32_s(base.I32_wrap_i64(n))
l:
	m.StepsLeft = b - 1
	c = Fn1677(m, z, A)
	a = m.M
	b = m.StepsLeft
	v = base.I64_reinterpret_f64(c)
	w = v & 9223372036854775807
	x = 9218868437227405312
	o = 0
	if base.B2i32(v == int64(-9223372036854775807-1))|base.B2i32(w == x)|base.B2i32(uint64(x) < uint64(w))|base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == o)|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == o)|base.F64_ne(c, base.F64_trunc(c))) == o {
		goto m
	}
	if base.F64_ne(c, c) != 0 {
		goto n
	}
	B = c
o:
	y = base.I64_reinterpret_f64(B)
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	H = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	p = H - 1
	I = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	t = *(*int32)(unsafe.Add(a, uint32(I)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(u) <= uint32(p) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	g = J + p<<3
	K = m.G0
	e = K - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	j = h & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+32))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if N == 0 {
		goto b
	}
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(O)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if P == 1 {
		goto q
	}
r:
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, U, h, W)
	a = m.M
	b = m.StepsLeft
b:
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = s
	if uint64(s) < 18446743571198377984 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)&-1048576)))
	if r == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(f) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, r, r, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
i:
	z = base.F64_reinterpret_i64(l)
	goto j
k:
	A = base.F64_reinterpret_i64(n)
	goto l
m:
	y = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c)) | -541165879296
	goto p
n:
	B = math.Float64frombits(uint64(0x7ff8000000000000))
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S+172)))
	if R != T {
		goto b
	}
	goto r
c:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if Y != 1 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == Z {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	X = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if X != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, f, r, z, A, B, C, l, D, n, E, s, t int32
	var F, g, G, d, h, j, H, o, I, J, K, L, N, O, P, Q int32
	var R, S, p, T, i, U, V, W, X, Y, Z, aa, k, ab int32
	var u, v, e, q int64
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(x) < uint32(y) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G0
	k = aa - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	m.StepsLeft = b - 1
	ab = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8618683
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8618683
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
	u = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if u&-4294967296 != -489626271744 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(u)
	r = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(B) <= uint32(A) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4698(m, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn4943(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	if v&-4294967296 != -489626271744 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(v)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	l = Fn2019(m, l1, c+16, c+28, 2147483647)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(l != 0)
i:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l) | -498216206336
	D = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	n = D - 1
	E = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	s = *(*int32)(unsafe.Add(a, uint32(E)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(t) <= uint32(n) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	g = F + n<<3
	G = m.G0
	d = G - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(e)
	j = h & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if I == 0 {
		goto b
	}
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(J)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if K == 1 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, Q, h, S)
	a = m.M
	b = m.StepsLeft
b:
	q = *(*int64)(unsafe.Add(a, uint32(c)))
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
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if N != P {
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
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if U != 1 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == V {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if T != 0 {
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, S, p, T, z, U, V, q, e, W, X, A, Y, Z int32
	var aa, r, d, B, i, ab, ac, C, s, D, t, E, F, ad, ae, af int32
	var ag, ah, ai, G, aj, ak, al, am, u, an, H, I, ao, j, J, ap int32
	var g, k, n, aq, v, ar, as, at, au, av, aw, ax, ay, az, aA, w int32
	var aB, l, aC, aD, aE, aF, aG, o, aH int32
	var K, aI, L, N, O, P, h, x int64
	var f, y float64
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(R) < uint32(S) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = m.G0
	o = aG - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	m.StepsLeft = b - 1
	aH = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = aH
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = c + 16
	m.StepsLeft = b - 1
	Fn4698(m, p, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn4943(m, l2, p, 0)
	a = m.M
	b = m.StepsLeft
	if K&-4294967296 != -498216206336 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + 12
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	z = base.I32_wrap_i64(K)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	q = 0
	m.StepsLeft = b - 1
	e = Fn1633(m, l1, 17, q, c+24, q)
	a = m.M
	b = m.StepsLeft
	if e == q {
		goto j
	}
	A = 24
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(Y+A))))
	*(*int64)(unsafe.Add(a, uint32(e+A))) = aI | -541165879296
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z - -64)))
	f = base.F64_convert_i32_s(aa)
	r = 0
	L = base.I64_reinterpret_f64(f)
	N = L & 9223372036854775807
	O = 9218868437227405312
	if base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == r)|(base.B2i32(L == int64(-9223372036854775807-1))|base.B2i32(N == O)|base.B2i32(uint64(O) < uint64(N)))|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == r)|base.F64_ne(f, base.F64_trunc(f))) == r {
		goto k
	}
	if base.F64_ne(f, f) != 0 {
		goto l
	}
	y = f
m:
	*(*float64)(unsafe.Add(a, uint32(e - -64))) = y
	P = base.I64_reinterpret_f64(y)
	if uint64(P) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&-1048576)))
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if B != e {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if 7 <= uint32(i) {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+196))
	C = ac + i
	if uint32(C) < 6 {
		goto d
	}
	s = C
o:
	D = 6
	if uint32(D) <= uint32(i) {
		goto p
	}
	t = i
q:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = t
	E = 7
	if uint32(s) <= uint32(E) {
		goto r
	}
	F = s
s:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = F - t
e:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = 72
	aj = *(*int32)(unsafe.Add(a, uint32(ai+G)))
	m.StepsLeft = b - 1
	Fn11190(m, e, aj, 4294967303, 8, 7, -489626271744, G)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e) | -498216206336
	am = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	u = am - 1
	an = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	H = *(*int32)(unsafe.Add(a, uint32(an)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(I) <= uint32(u) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	j = ao + u<<3
	J = 16
	ap = m.G0
	g = ap - J
	m.G0 = g
	h = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(h) < 18446743571198377984 {
		goto c
	}
	k = base.I32_wrap_i64(h)
	n = k & -1048576
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if aq != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if ar == 0 {
		goto c
	}
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(as)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if at == 1 {
		goto t
	}
u:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, ay, k, aA)
	a = m.M
	b = m.StepsLeft
c:
	x = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(j))) = x
	if uint64(x) < 18446743571198377984 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&-1048576)))
	if w == 0 {
		goto f
	}
	if 18446743571198377984 <= uint64(h) {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	m.StepsLeft = b - 1
	Fn1422(m, w, w, g+8, 19)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
x:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(e != 0)
j:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	goto x
k:
	*(*int64)(unsafe.Add(a, uint32(e - -64))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(f)) | -541165879296
	goto e
l:
	y = math.Float64frombits(uint64(0x7ff8000000000000))
	goto m
y:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto e
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if ad != 1 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if ae != 0 {
		goto a
	}
	if B != 0 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967302
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(ag) < uint32(ah) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	if i != 7 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+196))
	s = ab + 7
	goto o
p:
	t = D
	goto q
r:
	F = E
	goto s
z:
	m.StepsLeft = b - 1
	af = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto y
	}
	goto A
t:
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+68))
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw+172)))
	if av != ax {
		goto c
	}
	goto u
f:
	if uint64(h) < 18446743571198377984 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if aC != 1 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if j == aD {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1413(m, l, g+12)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	aB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if aB != 0 {
		goto b
	}
	goto w
B:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	goto b
}
func Fn4487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var d, G, n, o, H, p, I, q, J, f, e, r, g, c, s, t int32
	var h, u, i, v, K, w, L, N, x, y, z, j, k, A, l, B int32
	var C, D, E, O int32
	var F int64
	d = 0
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = n + l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + (H - n)
	p = G + o
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	I = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	q = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32(I)>>(uint(q)%32)) + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(J) >> (uint(q) % 32))
	f = d
	e = p + 4
	r = d
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = e - 3
		g = 1
		c = e + g
		s = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
		t = int32(int64(int32(uint32(s)>>(uint(g)%32))<<(uint(f)%32)) | int64(r))
		if s&g != 0 {
			f = f + 7
			e = c
			r = t
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	h = c - 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(u)
	if u == 0 {
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(i)
		*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(i)
		x = h
		y = i
	} else {
		v = c - 2
		*(*int32)(unsafe.Add(a, uint32(l0))) = v
		K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		w = c - 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(K)
		L = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(L)
		N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		x = c
		y = N
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(y)
	z = 0
	j = x
	k = z
	A = z
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		l = 1
		B = j + l
		*(*int32)(unsafe.Add(a, uint32(l0))) = B
		C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
		D = int32(int64(int32(uint32(C)>>(uint(l)%32))<<(uint(k)%32)) | int64(A))
		if C&l != 0 {
			j = B
			k = k + 7
			A = D
			continue
		}
		break
		break
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = D
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(O)
	m.StepsLeft = b
	return
}
func Fn4489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, f, c, g, u, h, i, v, w, x, y, z, A, d, B, C int32
	var j, D, E, k, F, l, n, G, H, I, J, K, o, p, L, U int32
	var N, q, O, r, s, P, Q, R, S, T, t int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f - 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == e {
		g = c
		u = e
		h = e
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = 1
			v = g + i
			*(*int32)(unsafe.Add(a, uint32(l0))) = v
			w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			x = int32(int64(int32(uint32(w)>>(uint(i)%32))<<(uint(h)%32)) | int64(u))
			if w&i != 0 {
				g = v
				u = x
				h = h + 7
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
		y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		z = 2
		A = c + z
		*(*int32)(unsafe.Add(a, uint32(l0))) = A
		d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		B = int32(uint32(d)>>(uint(z)%32)) & 7
		C = 31
		j = int32(uint32(y|d<<8)>>5) & C
		D = 3
		if uint32(d) <= uint32(C) {
			o = j<<(uint(D)%32) | D
		} else {
			if j == 31 {
				E = 0
				k = E
				F = E
				l = A
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					n = 1
					G = l + n
					*(*int32)(unsafe.Add(a, uint32(l0))) = G
					H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					I = int32(int64(int32(uint32(H)>>(uint(n)%32))<<(uint(k)%32)) | int64(F))
					if H&n != 0 {
						k = k + 7
						F = I
						l = G
						continue
					}
					break
					break
				}
				J = I
			} else {
				J = j
			}
			K = J << 3
			if d&224 == 32 {
				o = K | 5
			} else {
				o = K | 7
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = o
		p = y & 31
		L = 3
		if B == 0 {
			t = p<<(uint(L)%32) | L
		} else {
			if p == 31 {
				U = *(*int32)(unsafe.Add(a, uint32(l0)))
				N = 0
				q = U
				O = N
				r = N
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					s = 1
					P = q + s
					*(*int32)(unsafe.Add(a, uint32(l0))) = P
					Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
					R = int32(int64(int32(uint32(Q)>>(uint(s)%32))<<(uint(r)%32)) | int64(O))
					if Q&s != 0 {
						q = P
						O = R
						r = r + 7
						continue
					}
					break
					break
				}
				S = R
			} else {
				S = p
			}
			T = S << 3
			if B == 1 {
				t = T | 5
			} else {
				t = T | 7
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = t
	}
	m.StepsLeft = b
	return base.B2i32(f != 0)
}
func Fn4721(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, y, S, T, U, z, f, j, h, k, l, A, B, n, C int32
	var D, E, F, G, o, p, q, H, I, V, J, c, i, e, K, r int32
	var g, L, W, X, N, s, t, u, O, Y, Z, aa, ab, ac, P, ad int32
	var ae, af, v, w, x int32
	var Q int64
	R = m.G0
	d = R - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 25515544 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8621729
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = *(*int64)(unsafe.Add(a, uint32(y+16)))
	z = base.I32_wrap_i64(Q)
	f = *(*int32)(unsafe.Add(a, uint32(z)+28))
	j = 0
	m.StepsLeft = b - 1
	h = Fn1181(m, l0, f, j, j)
	a = m.M
	b = m.StepsLeft
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if h == j {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A-12)))
	if uint32(B) < uint32(f) {
		goto g
	}
	if f == 0 {
		v = h
		w = l
		x = k
		goto c
	}
h:
	E = 40
	if Q&-4294967296 == -523986010112 {
		goto i
	}
	F = z + E
j:
	G = 0
	o = F
	p = G
	q = G
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	V = *(*int32)(unsafe.Add(a, uint32(I-16)))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(p+I))) = base.I64_extend_i32_u(J&-2) | -489626271744
	c = *(*int32)(unsafe.Add(a, uint32(J&-1048576)))
	if c != 0 {
		goto l
	}
m:
	P = q + 1
	if f != P {
		o = o + 4
		p = p + 8
		q = P
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = af
	w = ae
	x = ad
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	m.G0 = d + 16
	m.StepsLeft = b
	return v
f:
	v = 0
	w = l
	x = k
	goto c
g:
	n = A + B<<3
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = -506806140927
	C = n + 8
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C != D+f<<3 {
		n = C
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(D-12))) = f
	goto h
i:
	F = E
	goto j
l:
	i = 1
	e = q + int32(uint32(V)>>21)
	K = *(*int32)(unsafe.Add(a, uint32(c)+188))
	r = H | i
	if K != r {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(g) {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+196))
	N = X + g
	if uint32(N) < uint32(e) {
		goto a
	}
	s = e + i
	t = N
p:
	if uint32(e) < uint32(g) {
		goto q
	}
	u = g
r:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = u
	if uint32(s) < uint32(t) {
		goto s
	}
	O = s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = O - u
u:
	goto m
a:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if Y != 1 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if Z != 0 {
		goto b
	}
	if K != 0 {
		goto v
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(ab) < uint32(ac) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
b:
	goto u
o:
	L = e + i
	if uint32(L) < uint32(g) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+196))
	s = L
	t = W + g
	goto p
q:
	u = e
	goto r
s:
	O = t
	goto t
w:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	aa = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto w
	}
	goto d
	goto d
}
func Fn4728(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, p, f, g, q, h, r, i, B, C, D, j, E, F, d, G int32
	var H, s, I, J, K, b, t, L, u, N, k, v, l, O, P, Q int32
	var n, R, S, e, T, U, w, V, o, W, x, X, y, Y, z int32
	A = m.G0
	p = A - 16
	m.G0 = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if q == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	b = K
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t&3 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+24))
	u = base.B2i32(L != 0)
e:
	if u|q == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+60))
	v = k & 3
	if 2 <= uint32(v) {
		goto g
	}
	n = k & -4
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if R&1 != 0 {
		goto h
	}
	e = n
i:
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if T&1 != 0 {
		goto j
	}
	w = e
k:
	V = *(*int32)(unsafe.Add(a, uint32(w+32)))
	o = V
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	x = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if x != 0 {
		goto l
	}
	y = 0
m:
	m.StepsLeft = c - 1
	Y = Fn4983(m, g, b, W-y)
	a = m.M
	c = m.StepsLeft
	z = Y
n:
	m.G0 = p + 16
	m.StepsLeft = c
	return z
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)+60))
	r = h & 3
	if 2 <= uint32(r) {
		goto o
	}
	j = h & -4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if E&1 != 0 {
		goto p
	}
	d = j
q:
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if G&1 != 0 {
		goto r
	}
	s = d
s:
	I = *(*int32)(unsafe.Add(a, uint32(s+32)))
	b = I
	goto a
t:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if r == 3 {
		goto t
	}
	i = h & -4
	B = 0
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if C&1 == B {
		b = i
		goto a
	}
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	b = D & -8
	goto a
p:
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	d = F & -8
	goto q
r:
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	s = H & -8
	goto s
u:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = 0
	goto e
f:
	N = *(*int32)(unsafe.Add(a, uint32(b&-1048576)+32))
	z = N + 1400
	goto n
g:
	if v == 3 {
		goto u
	}
	l = k & -4
	O = 0
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if P&1 == O {
		o = l
		goto b
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	o = Q & -8
	goto b
h:
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	e = S & -8
	goto i
j:
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	w = U & -8
	goto k
l:
	X = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = X + 33
	goto m
}
func Fn4766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, s, b, j, t, u, v, g, w, k, x, y, z, A, B, C int32
	var l, h, D, n, d, o, E, F, i, p, G, f int32
	var q, r int64
	e = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if t&16 == e {
		f = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if g == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if w == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if k == 0 {
		f = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
	m.StepsLeft = c - 1
	z = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, y, l2, l1)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		f = e
		goto a
	}
d:
	m.StepsLeft = c - 1
	Fn6985(m, b+8, l1, l0, l2)
	a = m.M
	c = m.StepsLeft
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if A != 0 {
		f = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(uint32(l) < 25493792)|base.B2i32(25494656 <= uint32(l)) == 0 {
		goto f
	}
g:
	f = 1
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return f
f:
	if l2&1 != 0 {
		goto h
	}
	if l2&6 != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if h == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n&64 != 0 {
		goto j
	}
	d = D
k:
	o = n & 1024
	if o != 0 {
		goto l
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	i = F
m:
	if uint32((i-48)&65535) < 10 {
		goto c
	}
	p = i & 65535
	switch p - 73 {
	case 0, 5:
		goto c
	case 1, 2, 3, 4:
		goto e
	default:
	}
	if p == 45 {
		goto c
	}
e:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if G != 0 {
		f = e
		goto a
	}
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	goto b
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	goto b
c:
	if o != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + h<<1
	m.StepsLeft = c - 1
	Fn6193(m, b+8, b+24)
	a = m.M
	c = m.StepsLeft
	goto b
j:
	d = l2 + 8
	goto k
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = E
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + h
	m.StepsLeft = c - 1
	Fn6195(m, b+8, b+24)
	a = m.M
	c = m.StepsLeft
	goto b
}
func Fn4835(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, I, k, J, l, K, L, N, n, O, P, Q, o, R, S, f int32
	var T, U, V, p, W, X, Y, Z, aa, q, d, r, ab, ac, ad, s int32
	var ae, af, ag, t, ah, ai, aj, u, ak, al, am, v, an, ao, g, ap int32
	var aq, ar, w, as, at, au, av, aw, ax, ay, h, x, az, aA, aB, y int32
	var aC, aD, aE, z, aF, aG, i, aH, aI, aJ, A, aK, aL, aM, aN, aO int32
	var B, e, C, aP, aQ, aR, D, aS, aT, aU, E, aV, aW, aX, F, aY int32
	var aZ, a0, G, a1, a2, j, a3, a4, a5, H, a6, a7, a8, a9, ba int32
	c = l0 + 16
	I = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == K {
		goto a
	}
	n = l
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 108
	*(*uint8)(unsafe.Add(a, uint32(n+O))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	f = o
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T == f {
		goto d
	}
	p = f
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(p+W))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y + 1
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa + q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d + q
	m.StepsLeft = b - 1
	Fn4706(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == ab {
		goto g
	}
	s = r
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(s+ae))) = uint8(J)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + 1
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == ah {
		goto j
	}
	u = t
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(u+ak))) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = am + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	g = v
l:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ap == g {
		goto m
	}
	w = g
n:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(w+as))) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + 1
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aw + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, d)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	Fn11176(m, l0, d, k, ax, 6, 58)
	a = m.M
	b = m.StepsLeft
	ay = 0
	h = l0 + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == az {
		goto p
	}
	y = x
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = 108
	*(*uint8)(unsafe.Add(a, uint32(y+aC))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	i = z
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aH == i {
		goto s
	}
	A = i
t:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(A+aK))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aM + 1
u:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aO + B
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e + B
	m.StepsLeft = b - 1
	Fn4706(m, l0, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == aP {
		goto v
	}
	D = C
w:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(D+aS))) = uint8(ay)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aT + 1
x:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == aV {
		goto y
	}
	F = E
z:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(F+aY))) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	j = G
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a3 == j {
		goto B
	}
	H = j
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(H+a6))) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a8 + 1
D:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ba + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return e
E:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = S
	goto c
a:
	m.StepsLeft = b - 1
	L = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = N
	goto b
F:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto f
d:
	m.StepsLeft = b - 1
	U = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = V
	goto e
G:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	goto i
g:
	m.StepsLeft = b - 1
	ac = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = ad
	goto h
H:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = ao
	goto l
j:
	m.StepsLeft = b - 1
	ai = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = aj
	goto k
I:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(av)
	goto o
m:
	m.StepsLeft = b - 1
	aq = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = ar
	goto n
J:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = aG
	goto r
p:
	m.StepsLeft = b - 1
	aA = Fn1773(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = aB
	goto q
K:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	goto u
s:
	m.StepsLeft = b - 1
	aI = Fn1773(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = aJ
	goto t
L:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	goto x
v:
	m.StepsLeft = b - 1
	aQ = Fn1773(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = aR
	goto w
M:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = a2
	goto A
y:
	m.StepsLeft = b - 1
	aW = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = aX
	goto z
N:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a9)
	goto D
B:
	m.StepsLeft = b - 1
	a4 = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = a5
	goto C
}
func Fn4881(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var f, g, q, r, s, h, t, u, v, i, w, x, c, y, z, A int32
	var j, B, C, D, E, F, k, l, G, H, I, n, J, K, L, o int32
	var N, O, d, P, Q, R, p, S, T, U, V, W, X, Y int32
	e = l2 & -4294967296
	if e != -532575944704 {
		goto a
	}
	k = l0 + 16
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == G {
		goto b
	}
	n = l
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(n+J))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = L + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	d = o
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if P == d {
		goto e
	}
	p = d
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(p+S))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U + 1
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn11179(m, l0, 64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return X
h:
	m.StepsLeft = b - 1
	Y = Fn11177(m, l0, l1, 0, 13)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return Y
a:
	if e != -541165879296 {
		goto h
	}
	f = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == q {
		goto i
	}
	h = g
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 11
	*(*uint8)(unsafe.Add(a, uint32(h+t))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	c = i
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == c {
		goto l
	}
	j = c
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(j+B))) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D + 1
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = F + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l1
o:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = x
	goto k
i:
	m.StepsLeft = b - 1
	r = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = s
	goto j
p:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(E)
	goto n
l:
	m.StepsLeft = b - 1
	z = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = A
	goto m
q:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = O
	goto d
b:
	m.StepsLeft = b - 1
	H = Fn11088(m, k, 1, 64)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = I
	goto c
r:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(V)
	goto g
e:
	m.StepsLeft = b - 1
	Q = Fn11088(m, k, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = R
	goto f
}
func Fn4951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, aj, d, a1, e, a2, a3, a4, a5, ak, a6, a7, u, al, v, a8 int32
	var a9, ba, w, bb, bc, f, bd, be, am, bf, x, bg, an, bh, y, bi int32
	var bj, bk, bl, bm, bn, g, bo, bp, bq, br, ao, bs, bt, z, ap, A int32
	var bu, bv, bw, B, bx, by, h, bz, bA, aq, bB, C, bC, ar, bD, D int32
	var bE, bF, bG, i, bH, bI, bJ, bK, as, bL, bM, E, at, F, bN, bO int32
	var bP, G, bQ, bR, j, bS, bT, au, bU, H, bV, av, bW, I, bX, bY int32
	var aw, J, k, bZ, K, L, N, ax, ay, az, c, b0, l, b1, b2, b3 int32
	var b4, aA, b5, b6, O, aB, P, b7, b8, b9, Q, ca, cb, n, cc, cd int32
	var aC, ce, R, cf, aD, cg, S, ch, T, ci, o, cj, ck, cl, cm, aE int32
	var cn, co, U, aF, V, cp, cq, cr, W, cs, ct, p, cu, cv, aG, cw int32
	var X, cx, aH, cy, Y, cz, cA, aI, cB, q, cC, Z, aJ, aa, ab, aK int32
	var aL, r, cD, cE, cF, cG, cH, cI, cJ, aM, cK, cL, s, cM, cN, cO int32
	var cP, aN, cQ, cR, ac, aO, ad, cS, cT, cU, ae, cV, cW, t, cX, cY int32
	var aP, cZ, af, c0, aQ, c1, aR, aS, c2, aT, aU, ag, aV, ah, c3, aW int32
	var aX, c4 int32
	var aY, ai, aZ int64
	_ = c4
	a0 = m.G0
	aj = 16
	d = a0 - aj
	m.G0 = d
	a1 = m.G0
	e = a1 - aj
	m.G0 = e
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 == 7 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	ak = e + 12
	m.StepsLeft = b - 1
	a6 = Fn4930(m, l1, ak)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	al = u & 3
	if 2 <= uint32(al) {
		goto j
	}
	w = u & -4
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if bb&1 != 0 {
		goto k
	}
	f = w
l:
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if bd&1 != 0 {
		goto m
	}
	am = f
n:
	bf = *(*int32)(unsafe.Add(a, uint32(am+32)))
	x = bf
a:
	bg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	an = bg&-4 + 28
o:
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	y = bh
p:
	m.G0 = e + 16
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bi == 7 {
		goto q
	}
	aS = m.G0
	m.G0 = aS + -64
	m.StepsLeft = b - 1
	c2 = Fn4935(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aT == 0 {
		goto r
	}
	aX = aT
s:
	m.StepsLeft = b - 1
	Fn4487(m, aS+-56, c2, aX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c4 = Fn4935(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+120))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	y = a5
	goto p
i:
	an = ak
	goto o
j:
	if al == 3 {
		goto t
	}
	v = u & -4
	a8 = 0
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if a9&1 == a8 {
		x = v
		goto a
	}
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	x = ba & -8
	goto a
k:
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	f = bc & -8
	goto l
m:
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	am = be & -8
	goto n
q:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+120))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bn = m.G0
	g = bn - 16
	m.G0 = g
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bo == 7 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ao = g + 12
	m.StepsLeft = b - 1
	bs = Fn4930(m, l1, ao)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ap = z & 3
	if 2 <= uint32(ap) {
		goto w
	}
	B = z & -4
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if bx&1 != 0 {
		goto x
	}
	h = B
y:
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if bz&1 != 0 {
		goto z
	}
	aq = h
A:
	bB = *(*int32)(unsafe.Add(a, uint32(aq+32)))
	C = bB
b:
	bC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ar = bC&-4 + 28
B:
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	D = bD
C:
	m.G0 = g + 16
	bE = *(*int32)(unsafe.Add(a, uint32(D)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(D)+32))
	bG = m.G0
	i = bG - 16
	m.G0 = i
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bH == 7 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	as = i + 12
	m.StepsLeft = b - 1
	bL = Fn4930(m, l1, as)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto E
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	at = E & 3
	if 2 <= uint32(at) {
		goto F
	}
	G = E & -4
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if bQ&1 != 0 {
		goto G
	}
	j = G
H:
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if bS&1 != 0 {
		goto I
	}
	au = j
J:
	bU = *(*int32)(unsafe.Add(a, uint32(au+32)))
	H = bU
c:
	bV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	av = bV&-4 + 28
K:
	bW = *(*int32)(unsafe.Add(a, uint32(av)))
	I = bW
L:
	m.G0 = i + 16
	bX = *(*int32)(unsafe.Add(a, uint32(I)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aw
	J = y + bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = bl + J
	k = J + (bX - bY)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + (bE - bF)
	if J != 0 {
		goto M
	}
N:
	c = l0 + 40
	b0 = m.G0
	l = b0 - 16
	m.G0 = l
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b1 == 7 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aA = l + 12
	m.StepsLeft = b - 1
	b5 = Fn4930(m, l1, aA)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		goto P
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aB = O & 3
	if 2 <= uint32(aB) {
		goto Q
	}
	Q = O & -4
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if ca&1 != 0 {
		goto R
	}
	n = Q
S:
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if cc&1 != 0 {
		goto T
	}
	aC = n
U:
	ce = *(*int32)(unsafe.Add(a, uint32(aC+32)))
	R = ce
d:
	cf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aD = cf&-4 + 28
V:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	S = cg
W:
	m.G0 = l + 16
	ch = *(*int32)(unsafe.Add(a, uint32(S)+36))
	T = S + ch
	ci = m.G0
	o = ci - 16
	m.G0 = o
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cj == 7 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	aE = o + 12
	m.StepsLeft = b - 1
	cn = Fn4930(m, l1, aE)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aF = U & 3
	if 2 <= uint32(aF) {
		goto Z
	}
	W = U & -4
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	if cs&1 != 0 {
		goto aa
	}
	p = W
ab:
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if cu&1 != 0 {
		goto ac
	}
	aG = p
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(aG+32)))
	X = cw
e:
	cx = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aH = cx&-4 + 28
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(aH)))
	Y = cy
af:
	m.G0 = o + 16
	cz = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	aI = 0
	cB = m.G0
	q = cB - 16
	m.G0 = q
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aZ
	if T != 0 {
		goto ag
	}
ah:
	m.G0 = q + 16
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cH == 7 {
		goto ai
	}
	aM = l1
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cK
	cL = m.G0
	s = cL - 16
	m.G0 = s
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cM == 7 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	aN = s + 12
	m.StepsLeft = b - 1
	cQ = Fn4930(m, l1, aN)
	a = m.M
	b = m.StepsLeft
	if cQ != 0 {
		goto al
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aO = ac & 3
	if 2 <= uint32(aO) {
		goto am
	}
	ae = ac & -4
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	if cV&1 != 0 {
		goto an
	}
	t = ae
ao:
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if cX&1 != 0 {
		goto ap
	}
	aP = t
aq:
	cZ = *(*int32)(unsafe.Add(a, uint32(aP+32)))
	af = cZ
f:
	c0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aQ = c0&-4 + 28
ar:
	c1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = c1
as:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aR
	m.G0 = d + 16
	m.StepsLeft = b
	return l0
at:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+120))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+24))
	D = br
	goto C
v:
	ar = ao
	goto B
w:
	if ap == 3 {
		goto at
	}
	A = z & -4
	bu = 0
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if bv&1 == bu {
		C = A
		goto b
	}
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	C = bw & -8
	goto b
x:
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	h = by & -8
	goto y
z:
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	aq = bA & -8
	goto A
au:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+120))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	I = bK
	goto L
E:
	av = as
	goto K
F:
	if at == 3 {
		goto au
	}
	F = E & -4
	bN = 0
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if bO&1 == bN {
		H = F
		goto c
	}
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	H = bP & -8
	goto c
G:
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	j = bR & -8
	goto H
I:
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	au = bT & -8
	goto J
M:
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8463534, 0)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = bZ
	L = aw
	aY = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	ax = K + N
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ai = base.I64_extend_i32_u(int32(uint32(ay)>>(uint(N)%32)))<<(uint(base.I64_extend_i32_u(L))%64) | aY
	if ay&N != 0 {
		K = ax
		L = L + 7
		aY = ai
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(uint64(ai) >> 6)
	az = base.I32_wrap_i64(ai) & 63
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8406582, d)
	a = m.M
	b = m.StepsLeft
	goto N
aw:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+120))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+24))
	S = b4
	goto W
P:
	aD = aA
	goto V
Q:
	if aB == 3 {
		goto aw
	}
	P = O & -4
	b7 = 0
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if b8&1 == b7 {
		R = P
		goto d
	}
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	R = b9 & -8
	goto d
R:
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	n = cb & -8
	goto S
T:
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	aC = cd & -8
	goto U
ax:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+120))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+24))
	Y = cm
	goto af
Y:
	aH = aE
	goto ae
Z:
	if aF == 3 {
		goto ax
	}
	V = U & -4
	cp = 0
	cq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if cq&1 == cp {
		X = V
		goto e
	}
	cr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	X = cr & -8
	goto e
aa:
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	p = ct & -8
	goto ab
ac:
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	aG = cv & -8
	goto ad
ay:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8616483
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8609656
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T + (cz - cA)
	Z = cC + T
	aJ = 0
	aa = aI
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	aK = Z + ab
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	r = int32(int64(int32(uint32(aL)>>(uint(ab)%32))<<(uint(aa)%32)) | int64(aJ))
	if aL&ab != 0 {
		Z = aK
		aJ = r
		aa = aa + 7
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if r == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8406537, q)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cE) <= uint32(cD) {
		goto ay
	}
	m.StepsLeft = b - 1
	cF = Fn4375(m, c, l0+56)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cG + 1
	goto ah
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+120))
	aM = cJ + 20
	goto aj
aB:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+120))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+24))
	aR = cP
	goto as
al:
	aQ = aN
	goto ar
am:
	if aO == 3 {
		goto aB
	}
	ad = ac & -4
	cS = 0
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if cT&1 == cS {
		af = ad
		goto f
	}
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	af = cU & -8
	goto f
an:
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	t = cW & -8
	goto ao
ap:
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	aP = cY & -8
	goto aq
g:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8613057
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	aU = Fn4935(m, l1)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(ag) < uint32(ah) {
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if uint32(ah+c3) < uint32(ag) {
		goto g
	}
	m.StepsLeft = b - 1
	aW = Fn4922(m, aU, ag-ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aW
	aX = aW
	goto s
}
func Fn4970(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, e, v, w, f, x, y, g, z int64
	_, _ = j, t
	c = m.G0
	b = c + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = d - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	u = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if l == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		v = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == v {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	w = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if o == 0 {
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		x = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == x {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	y = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if q == 0 {
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(b)+24))
		z = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if g == z {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = g
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = d - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+48, l2)
	a = m.M
	d = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn5059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, i, v, j, w, k, l, x, n, y, d, z, e, A int32
	var o, p, q, B, f, C, D, E, F, g, G, H, I, J, K, r int32
	var L, N, O, h, P, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	i = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = base.B2i32(uint32(v) <= uint32(i))
	if j == 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if k != 0 {
		goto i
	}
j:
	d = 1
c:
	if j == 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1304)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(o)
	p = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, p, o)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(q < 2)|base.B2i32(q == 3) == 0 {
		goto m
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(A)
	h = p
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = P - s
	m.G0 = c + 16
	m.StepsLeft = b
	return h & s
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25436380
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if C == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	g = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, l0, l1, 25513652, 8, 1, c+13)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(g)
	if g != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if G&1 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < H {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if I != 0 {
		goto b
	}
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	h = J
	goto d
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(w) < uint32(c) {
		goto e
	}
	goto h
i:
	l = 2
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	n = *(*int32)(unsafe.Add(a, uint32(x)+568))
	if n == 0 {
		d = l
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+296))
	if y != n {
		d = l
		goto c
	}
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0+92+d<<2)))
	if uint32(z) < uint32(c) {
		goto e
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto n
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	h = O
	goto d
o:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(D)
	goto b
a:
	if g != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn5124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, i, O, f, v, w, x, y, z, A, e, B, j, P, g, d int32
	var C, k, l, n, Q, D, o, p, q, R, E, F, G, h, r, S int32
	var H, I, T, s, J, K, L, N, U, V, c, t, W int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l2 >> 5
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = i + O
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v <= f {
		goto b
	}
	e = u
c:
	if 7 < e {
		goto a
	}
	B = l0 + e<<2
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	if j == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	d = j
d:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	C = d + 20
	if 0 < i {
		goto e
	}
	l = C
f:
	n = l1 + 20
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = n + Q<<2
	o = l2 & 31
	if o == 0 {
		goto g
	}
	G = 0
	h = n
	r = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(r))) = int32(int64(S<<(uint(o)%32)) | int64(G))
	H = 4
	I = r + H
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	s = int32(uint32(T) >> (uint(32-o) % 32))
	J = h + H
	if uint32(J) < uint32(D) {
		G = s
		h = J
		r = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	K = f + base.B2i32(s != 0)
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 8 <= L {
		goto j
	}
	N = l0 + L<<2
	U = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	*(*int32)(unsafe.Add(a, uint32(N))) = l1
	m.StepsLeft = b
	return d
b:
	w = u
	x = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = w + y
	A = x << (uint(y) % 32)
	if A <= f {
		w = z
		x = A
		goto k
	}
	e = z
	goto c
l:
	V = m.G0
	c = V - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8533250
	t = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, t, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	W = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	Fn973(m, W, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = t
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	g = Fn1061(m, int32(int64(int32(4)<<(uint(e)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = int32(1) << (uint(e) % 32)
	d = g
	goto d
e:
	k = i << 2
	if k != 0 {
		goto m
	}
n:
	l = k + d + 20
	goto f
m:
	base.MemoryFill(m, C, int32(0), k)
	goto n
g:
	p = n
	q = l
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	E = 4
	F = p + E
	if uint32(F) < uint32(D) {
		p = F
		q = q + E
		goto o
	}
	K = f
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
}
func Fn5273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, d, g, Y, Z, j, s, t, k, aa, u, ab, v, w, ac, ad int32
	var ae, x, af, c, ag, y, z, ah, ai, A, l, B, aj, C, ak, al int32
	var am, an, e, D, E, h int32
	var n, F, o, G, p, H, I, J, K, f, L, N, O, q, P, ao int64
	var i, Q, R, S, T, U, V, r int64
	var W float64
	X = m.G0
	d = X - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2 + 16
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(base.B2i32(n == -506806140923))
	if n&-4294967296 != -498216206336 {
		goto d
	}
	g = base.I32_wrap_i64(n)
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	s = 0
	if base.B2i32(base.B2i32(j == 25454080)|base.B2i32(j == 25454032) == s)&base.B2i32(j != 25454056) == s {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ad&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn5044(m, l0, 2963, 2965, d+20)
	a = m.M
	b = m.StepsLeft
	h = ae
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return h
f:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = d + 20
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ag - 16
	V = *(*int64)(unsafe.Add(a, uint32(y)))
	if V&-4294967296 == -498216206336 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	l = Fn6416(m, l0, 1, y, 25355324)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	h = 0
	goto b
e:
	t = g + 16
	F = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if F&23 == 20 {
		goto j
	}
	if F&16 == 0 {
		goto k
	}
	v = 32
l:
	T = *(*int64)(unsafe.Add(a, uint32(t+v)))
	w = base.I32_wrap_i64(T)
	if w < 0 {
		goto m
	}
	U = T&4294967295 | -541165879296
n:
	*(*int64)(unsafe.Add(a, uint32(l2))) = U
	h = 1
	goto b
j:
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k-16))))
	if aa == 0 {
		goto g
	}
	u = 1
	o = *(*int64)(unsafe.Add(a, uint32(k-32)))
	G = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k-24))))
	p = base.I64_extend_i32_u(u << (uint(ab) % 32))
	H = 4294967295
	I = p & H
	J = o & H
	K = I * J
	f = 32
	L = int64(uint64(p) >> (uint(f) % 64))
	N = J * L
	O = int64(uint64(o) >> (uint(f) % 64))
	q = N + I*O
	P = K + q<<(uint(f)%64)
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(P) < uint64(K))) + (L*O + (base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(N)))<<(uint(f)%64) | int64(uint64(q)>>(uint(f)%64)))) + (o*G + G*p)
	ao = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(ao == 0) == 0 {
		goto f
	}
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	W = base.F64_convert_i64_u(i)
	Q = base.I64_reinterpret_f64(W)
	if base.F64_ne(W, base.F64_convert_i32_s(base.I32_wrap_i64(i))) != 0 {
		goto o
	}
	R = i | -541165879296
p:
	if 2147483647 < uint64(i) {
		goto q
	}
	S = R
r:
	*(*int64)(unsafe.Add(a, uint32(l2))) = S
	h = u
	goto b
o:
	R = Q
	goto p
q:
	S = Q
	goto r
k:
	v = 8
	goto l
m:
	U = base.I64_reinterpret_f64(base.F64_convert_i32_u(w))
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	B = Fn5683(m, l0, z, c+28)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto t
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	if D == E {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto c
h:
	z = base.I32_wrap_i64(V)
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(A == 25515568)|base.B2i32(A == 25515592) != 0 {
		goto s
	}
	goto i
t:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	r = *(*int64)(unsafe.Add(a, uint32(aj-8)))
	if 18446743528248705024 <= uint64(r) {
		goto v
	}
	C = 0
w:
	switch C {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto x
	case 6:
		goto y
	case 8:
		goto z
	case 10:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto u
z:
	e = 8477382
	goto a
A:
	e = 8534366
	goto a
B:
	ak = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	e = an
	goto a
C:
	e = 8411591
	goto a
E:
	e = 8479425
	goto a
D:
	e = 8493787
	goto a
x:
	e = 8480040
	goto a
y:
	e = 8529440
	goto a
v:
	C = base.I32_wrap_i64(int64(uint64(r)>>32)) & 15
	goto w
}
func Fn5353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	a := m.M
	var t, u, v, U, w, x, y, z, A, V, B, C, D, E int64
	var W, c, f, d, F, X, e, g, h, i, j, G, k, l, H, I int32
	var n, J, K, o, p, L, q, N, O, P, Q, R, r, s, S, T int32
	t = 0
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(c) < 3 {
		goto d
	}
	f = W
e:
	if f != 0 {
		goto f
	}
	d = 4
g:
	F = 0
	if l3 == F {
		r = l2
		s = F
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < 3 {
		goto h
	}
	g = X
i:
	if g != 0 {
		goto j
	}
	h = 4
k:
	u = base.I64_extend_i32_u(l1)
	if uint32(c) < uint32(e) {
		goto l
	}
	o = h
	p = d
	L = l2
	q = e
	A = t
	N = l3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto c
	}
	V = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	B = V * u
	C = A + base.I64_extend_i32_u(L) + B&4294967295
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(C)
	D = 32
	O = base.I32_wrap_i64(int64(uint64(C) >> (uint(D) % 64)))
	P = 1
	Q = 4
	E = int64(uint64(B) >> (uint(D) % 64))
	R = N - P
	if R != 0 {
		o = o + Q
		p = p + Q
		L = O
		q = q - P
		A = E
		N = R
		goto m
	}
	r = O
	s = base.I32_wrap_i64(E)
b:
	if uint32(c) <= uint32(l3) {
		goto a
	}
	S = d + l3<<2
	*(*int32)(unsafe.Add(a, uint32(S))) = s + r
	if uint32(c) <= uint32(l3+1) {
		goto a
	}
	T = (c + (l3 ^ -1)) << 2
	if T == 0 {
		goto a
	}
	base.MemoryFill(m, S+4, int32(0), T)
a:
	m.StepsLeft = b
	return
d:
	f = l4 + 8
	goto e
f:
	d = f
	goto g
c:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = l0 + 8
	goto i
j:
	h = g
	goto k
l:
	i = h
	j = c
	G = l2
	k = e
	v = t
	l = d
	H = l3
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto c
	}
	if j != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
p:
	r = I
	s = base.I32_wrap_i64(z)
	goto b
o:
	U = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	w = U * u
	x = v + base.I64_extend_i32_u(G) + w&4294967295
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(x)
	y = 32
	I = base.I32_wrap_i64(int64(uint64(x) >> (uint(y) % 64)))
	n = 1
	J = 4
	z = int64(uint64(w) >> (uint(y) % 64))
	K = H - n
	if K == 0 {
		goto p
	}
	i = i + J
	j = j - n
	G = I
	k = k - n
	v = z
	l = l + J
	H = K
	goto n
}
func Fn5367(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ao, c, j, ap, r, F, G, aq, H, I, ar, s, as, k, J int32
	var t, K, L, at, au, N, av, aw, ax, ay, f, az, u, O, P, aA int32
	var Q, aB, v, R, S, aC, aD, T, U, aE, p, w, V, aF, x, aG int32
	var g, W, l, aH, d, n, aI, y, X, Y, aJ, Z, aa, aK, z, aL int32
	var o, ab, A, ac, ad, aM, aN, ae, aO, aP, aQ, aR, h, aS, B, af int32
	var ag, aT, ah, aU, C, ai, aj, aV, aW, ak, al, aX, q, D, am, aY int32
	var E, aZ, e, a0, an int32
	if l1 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1313)))
	if aH != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aZ = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = aZ
e:
	if e == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	a0 = int32(uint32(l1)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(a0))
	an = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1 ^ an - an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	m.StepsLeft = b
	return e
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1313)))
	if ao != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aG = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	g = aG
f:
	if g == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	W = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(W))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	m.StepsLeft = b
	return g
l:
	c = i + 1424
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	F = r + 24
	if uint32(F) <= uint32(ap) {
		goto n
	}
	s = 1
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	J = Fn3680(m, k)
	a = m.M
	b = m.StepsLeft
	if J == 99 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aw+832, J)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, _consts[147]))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(as+ax))))
	if ay != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	O = u + 8
	P = u + 24
	if uint32(P) <= uint32(az) {
		goto p
	}
	m.StepsLeft = b - 1
	aB = Fn3680(m, f)
	a = m.M
	b = m.StepsLeft
	if aB != 99 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	R = v + 8
	S = v + 24
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(aC) < uint32(S) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(v))) = s | c
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	if T != 200 {
		p = R
		goto b
	}
	U = R
q:
	w = f
	V = U
r:
	aF = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = c
	x = V
g:
	g = x
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	G = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c | G
	aq = *(*int32)(unsafe.Add(a, uint32(i)+1440))
	H = aq + G
	*(*int32)(unsafe.Add(a, uint32(i)+1440)) = H
	I = r + 8
	if H != 200 {
		g = I
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+1432)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = c
	g = I
	goto f
b:
	x = p
	goto g
o:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	K = t + 8
	L = t + 24
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(at) < uint32(L) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	*(*int32)(unsafe.Add(a, uint32(t))) = s | c
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = au + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	if N != 200 {
		p = K
		goto b
	}
	w = k
	V = K
	goto r
s:
	x = 0
	goto g
a:
	m.StepsLeft = b - 1
	aE = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	p = aE
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	*(*int32)(unsafe.Add(a, uint32(u))) = s | c
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = aA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	if Q == 200 {
		U = O
		goto q
	}
	p = O
	goto b
m:
	m.StepsLeft = b
	return 0
j:
	d = l + 1424
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	X = y + 24
	if uint32(X) <= uint32(aI) {
		goto t
	}
	z = 1
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	ab = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if ab == 99 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aO != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aP+832, ab)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, _consts[147]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aQ))))
	if aR != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	af = B + 8
	ag = B + 24
	if uint32(ag) <= uint32(aS) {
		goto v
	}
	m.StepsLeft = b - 1
	aU = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if aU != 99 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = C + 8
	aj = C + 24
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aV) < uint32(aj) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	*(*int32)(unsafe.Add(a, uint32(C))) = z | d
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = aW + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	if ak != 200 {
		q = ai
		goto d
	}
	al = ai
w:
	D = h
	am = al
x:
	aY = *(*int32)(unsafe.Add(a, uint32(D)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = d
	E = am
h:
	e = E
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = d | Y
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+1440))
	Z = aJ + Y
	*(*int32)(unsafe.Add(a, uint32(l)+1440)) = Z
	aa = y + 8
	if Z != 200 {
		e = aa
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+156))
	*(*int32)(unsafe.Add(a, uint32(l)+1432)) = aK
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = d
	e = aa
	goto e
d:
	E = q
	goto h
u:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = A + 8
	ad = A + 24
	aM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(aM) < uint32(ad) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	*(*int32)(unsafe.Add(a, uint32(A))) = z | d
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	if ae != 200 {
		q = ac
		goto d
	}
	D = o
	am = ac
	goto x
y:
	E = 0
	goto h
c:
	m.StepsLeft = b - 1
	aX = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	q = aX
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	*(*int32)(unsafe.Add(a, uint32(B))) = z | d
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = aT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	if ah == 200 {
		al = af
		goto w
	}
	q = af
	goto d
k:
	m.StepsLeft = b
	return 0
}
func Fn5398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, S, u, e, T, U, v, V, W, w, x, y, X, c, Y, z int32
	var Z, aa, ab, ac, ad, ae, A, af, ag, B, ah, ai, aj, ak, C, D int32
	var E, f, i, al, am, F, an, ao, ap, G, aq, ar, as, at, au, av int32
	var aw, ax, p, ay, az, aA, aB, q, aC, aD, aE, aF, r, aG, d, aH int32
	var H, aI, aJ, aK, aL, aM, aN, I, aO, aP, J, aQ, aR, aS, aT, K int32
	var L, N, g, j, aU, aV, O, aW, aX, aY, P, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, s, a7, a8, a9, ba, bb, l, bc, bd, be, bf, t, bg int32
	var h, k, bh, bi, Q, bj, bk, bl, R, bm, bn, bo, bp, bq, br, bs int32
	var bt, n int32
	o = 0
	S = m.G0
	u = 16
	e = S - u
	m.G0 = e
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[111])))
	v = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	V = *(*int32)(unsafe.Add(a, uint32(U)+1004))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	x = 12
	y = e + x
	X = m.G0
	c = X - 32
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 44
	aa = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + u
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae & 15
	A = c + 24
	m.StepsLeft = b - 1
	af = Fn5464(m, l0, A, c+x, y, 1, 6, c+28)
	a = m.M
	b = m.StepsLeft
	if af == o {
		p = o
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = 0
	m.StepsLeft = b - 1
	D = Fn5880(m, l0, ah, int32(uint32(ai)>>6)&31, A, aj, ak, C)
	a = m.M
	b = m.StepsLeft
	if D == C {
		p = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == 0 {
		goto a
	}
	i = f & -1048576
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if al == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(f-8)))
	F = am & -4
i:
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+8))))
	if ao == 0 {
		goto a
	}
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(ap)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if aq == 1 {
		goto j
	}
k:
	av = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, av, f, ax)
	a = m.M
	b = m.StepsLeft
a:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E))), uint32(D))
	p = 1
e:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	m.G0 = c + 32
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	q = 0
	if p == q {
		n = q
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+1212))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	r = 0
	aG = m.G0
	d = aG - 32
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 44
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN & 15
	I = d + 24
	m.StepsLeft = b - 1
	aO = Fn5464(m, l0, I, d+12, y, 1, 7, d+28)
	a = m.M
	b = m.StepsLeft
	if aO == r {
		s = r
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	aR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	K = 0
	m.StepsLeft = b - 1
	L = Fn5880(m, l0, aQ, int32(uint32(aR)>>6)&31, I, aS, aT, K)
	a = m.M
	b = m.StepsLeft
	if L == K {
		s = r
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	if g == 0 {
		goto b
	}
	j = g & -1048576
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if aU == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g-8)))
	O = aV & -4
m:
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)+8))))
	if aX == 0 {
		goto b
	}
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(aY)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if aZ == 1 {
		goto n
	}
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, a4, g, a6)
	a = m.M
	b = m.StepsLeft
b:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N))), uint32(L))
	s = 1
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	m.G0 = d + 32
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if s == 0 {
		n = q
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+72))
	t = *(*int32)(unsafe.Add(a, uint32(bf+56)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bd != bg {
		n = l
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)+912))
	if h == 0 {
		goto c
	}
	k = h & -1048576
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if bh == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h-8)))
	Q = bi & -4
q:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)+8))))
	if bk == 0 {
		goto c
	}
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(bl)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if bm == 1 {
		goto r
	}
g:
	br = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, br, h, bt)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(t)+912)) = l
	n = l
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return n
h:
	F = i + 32
	goto i
j:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+68))
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at+172)))
	if as != au {
		goto a
	}
	goto k
l:
	O = j + 32
	goto m
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+68))
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+172)))
	if a1 != a3 {
		goto b
	}
	goto o
p:
	Q = k + 32
	goto q
r:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+68))
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp+172)))
	if bo != bq {
		goto c
	}
	goto g
	goto g
}
func Fn5401(m *base.Module, l0 int32, l1 float64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, o, f, A, B, p, h, q, i, r, s, C, D, E, F int32
	var G, H, t, I, J, d, u, K, L, N, O, P, j, v, Q, R int32
	var S, k, T, U, V, e, l, W int32
	var w, x, y, z int64
	var n float64
	_, _ = J, T
	g = 0
	w = base.I64_reinterpret_f64(l1)
	x = w & 9223372036854775807
	y = 9218868437227405312
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == g)|(base.B2i32(w == int64(-9223372036854775807-1))|base.B2i32(x == y)|base.B2i32(uint64(y) < uint64(x)))|(base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == g)|base.F64_ne(l1, base.F64_trunc(l1))) == g {
		goto d
	}
	if base.F64_ne(l1, l1) != 0 {
		goto e
	}
	n = l1
f:
	*(*float64)(unsafe.Add(a, uint32(l0 - -64))) = n
	z = base.I64_reinterpret_f64(n)
	if uint64(z) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&-1048576)))
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if o != l0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if 7 <= uint32(f) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+196))
	p = B + f
	if uint32(p) < 6 {
		goto b
	}
	h = p
h:
	q = 6
	if uint32(q) <= uint32(f) {
		goto i
	}
	i = f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i
	r = 7
	if uint32(h) <= uint32(r) {
		goto k
	}
	s = h
l:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s - i
	m.StepsLeft = c
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0 - -64))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(l1)) | -541165879296
	m.StepsLeft = c
	return
e:
	n = math.Float64frombits(uint64(0x7ff8000000000000))
	goto f
m:
	V = m.G0
	e = V - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	l = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, l, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	W = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = c - 1
	Fn973(m, W, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = l
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if C != 1 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if D != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967302
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	G = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(F) < uint32(G) {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if H == 0 {
		goto p
	}
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	u = *(*int32)(unsafe.Add(a, uint32(d)+144))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+968))
	if L == 3 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if N != 99 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = P - 1
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(v) <= uint32(j) {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(Q+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = R - -1048576
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	k = *(*int32)(unsafe.Add(a, uint32(S)+68))
	T = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(k)+1260)), base.Ui32(int32(1))))
	U = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+1276)), uint32(U))
	m.StepsLeft = c - 1
	Fn7353(m, k)
	a = m.M
	c = m.StepsLeft
c:
	goto a
g:
	if f != 7 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+196))
	h = A + 7
	goto h
i:
	i = q
	goto j
k:
	s = r
	goto l
n:
	m.StepsLeft = c - 1
	E = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if E == 0 {
		goto m
	}
	goto o
p:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(t)
	I = *(*int32)(unsafe.Add(a, uint32(b)+252))
	J = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(I)+2284)), base.Ui32(t)))
	goto q
r:
	m.StepsLeft = c - 1
	Fn10874(m, j, v)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, Y, Z, s, t, aa, f, u, v, ab, w, g, h, x, i int32
	var y, z, ac, ad, A, B, C, D, E, j, F, G, d, H, I, e int32
	var k, J, K, l, L, N, O, n, P, o, p, q, ae, Q, R, S int32
	var T, U, af, V, W, ag, ah, X int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = c & 7
	if r != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	s = 192
	if Z&s == s {
		goto c
	}
	t = 20
d:
	aa = *(*int32)(unsafe.Add(a, uint32(c+t)))
	f = aa
a:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = 32 - w
	h = int32(1) << (uint(g) % 32)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto e
	}
	i = u
f:
	if uint32(int32(uint32(i*3)>>2)) <= uint32(v+ab) {
		goto g
	}
	C = w
	D = g
	E = h
	j = x
h:
	F = -2
	G = f * -1640531527
	if uint32(G) <= 1 {
		goto i
	}
	d = G & F
j:
	H = int32(uint32(d) >> (uint(C) % 32))
	I = 2
	e = j + H<<(uint(I)%32)
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(k) < uint32(I) {
		goto k
	}
	K = -1
	l = 1
	L = e
	N = H
	O = k
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = O | n
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = (l + N) & int32(int64(K<<(uint(D)%32))^int64(K))
	p = P + o<<2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(n) < uint32(q) {
		l = l + n
		L = p
		N = o
		O = q
		goto l
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Q = 2
	R = p
	S = q
	T = P + int32(1)<<(uint(32-ae)%32)<<(uint(Q)%32) + o<<(uint(Q)%32)
m:
	U = 1
	if S == U {
		goto n
	}
	W = d
o:
	*(*int32)(unsafe.Add(a, uint32(R))) = W
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah + 1
	X = U
p:
	m.StepsLeft = b
	return X
b:
	if r != 4 {
		f = c * -1640531527
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c^4)+8))
	f = Y
	goto a
c:
	t = 28
	goto d
e:
	i = h
	goto f
g:
	y = 2
	if uint32(v) < uint32(int32(uint32(i)>>(uint(y)%32))) {
		goto q
	}
	z = h
r:
	m.StepsLeft = b - 1
	ac = Fn1135(m, l0, z)
	a = m.M
	b = m.StepsLeft
	if ac == 2 {
		X = u
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	B = 32 - A
	C = A
	D = B
	E = int32(1) << (uint(B) % 32)
	j = ad
	goto h
q:
	z = y << (uint(g) % 32)
	goto r
i:
	d = F
	goto j
k:
	if j != 0 {
		goto s
	}
	J = 0
t:
	R = e
	S = k
	T = e + J<<2
	goto m
s:
	J = E
	goto t
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = af - V
	W = d | V
	goto o
}
func Fn5519(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, j, k, t, u, v, l, d, w, x, y, z, A, B, C int32
	var e, D, f, n, g, E, h, o, F, i, G, H, I, J, p, q int32
	var r int32
	s = m.G0
	b = s - 32
	m.G0 = b
	j = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	t = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	v = *(*int32)(unsafe.Add(a, uint32(u+56)))
	l = *(*int32)(unsafe.Add(a, uint32(v)+776))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 4
	d = 1
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1 + 48
		w = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
		x = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
		z = *(*int32)(unsafe.Add(a, uint32(y)+1584))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
		*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b + 20
		A = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(A)
		m.StepsLeft = c - 1
		B = Fn6849(m, l1, b+12, b+28, b+19)
		a = m.M
		c = m.StepsLeft
		if B == 0 {
			C = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
			if C < 2 {
				i = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
				e = l1 + 1104
				D = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
				if e == D {
					*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
					f = *(*int32)(unsafe.Add(a, uint32(l1)+112))
					*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = f + 3936
					n = *(*int32)(unsafe.Add(a, uint32(f)+3940))
					*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = n
					*(*int32)(unsafe.Add(a, uint32(n))) = e
					*(*int32)(unsafe.Add(a, uint32(f)+3940)) = e
				} else {
				}
				*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
				g = l1 + 1128
				E = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
				if g == E {
					*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
					h = *(*int32)(unsafe.Add(a, uint32(l1)+112))
					*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = h + 3816
					o = *(*int32)(unsafe.Add(a, uint32(h)+3820))
					*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = o
					*(*int32)(unsafe.Add(a, uint32(o))) = g
					*(*int32)(unsafe.Add(a, uint32(h)+3820)) = g
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
				i = d
			}
		} else {
			F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
			i = F ^ 1
		}
		G = *(*int32)(unsafe.Add(a, uint32(b)+20))
		H = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(G))) = H
		I = *(*int32)(unsafe.Add(a, uint32(b)+8))
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		p = I
		q = i
		r = J
	} else {
		p = k
		q = d
		r = j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	m.G0 = b + 32
	m.StepsLeft = c
	return q & 1
}
func Fn5520(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, j, k, t, u, v, l, d, w, x, y, z, A, B, C int32
	var e, D, f, n, g, E, h, o, F, i, G, H, I, J, p, q int32
	var r int32
	s = m.G0
	b = s - 32
	m.G0 = b
	j = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	t = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	v = *(*int32)(unsafe.Add(a, uint32(u+56)))
	l = *(*int32)(unsafe.Add(a, uint32(v)+660))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 4
	d = 1
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1 + 48
		w = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
		x = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
		z = *(*int32)(unsafe.Add(a, uint32(y)+1584))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
		*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b + 20
		A = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(A)
		m.StepsLeft = c - 1
		B = Fn6849(m, l1, b+12, b+28, b+19)
		a = m.M
		c = m.StepsLeft
		if B == 0 {
			C = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
			if C < 2 {
				i = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
				e = l1 + 1104
				D = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
				if e == D {
					*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
					f = *(*int32)(unsafe.Add(a, uint32(l1)+112))
					*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = f + 3936
					n = *(*int32)(unsafe.Add(a, uint32(f)+3940))
					*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = n
					*(*int32)(unsafe.Add(a, uint32(n))) = e
					*(*int32)(unsafe.Add(a, uint32(f)+3940)) = e
				} else {
				}
				*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
				g = l1 + 1128
				E = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
				if g == E {
					*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
					h = *(*int32)(unsafe.Add(a, uint32(l1)+112))
					*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = h + 3816
					o = *(*int32)(unsafe.Add(a, uint32(h)+3820))
					*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = o
					*(*int32)(unsafe.Add(a, uint32(o))) = g
					*(*int32)(unsafe.Add(a, uint32(h)+3820)) = g
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
				i = d
			}
		} else {
			F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
			i = F ^ 1
		}
		G = *(*int32)(unsafe.Add(a, uint32(b)+20))
		H = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(G))) = H
		I = *(*int32)(unsafe.Add(a, uint32(b)+8))
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		p = I
		q = i
		r = J
	} else {
		p = k
		q = d
		r = j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	m.G0 = b + 32
	m.StepsLeft = c
	return q & 1
}
func Fn5523(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, j, k, t, u, v, l, d, w, x, y, z, A, B, C int32
	var e, D, f, n, g, E, h, o, F, i, G, H, I, J, p, q int32
	var r int32
	s = m.G0
	b = s - 32
	m.G0 = b
	j = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	t = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	v = *(*int32)(unsafe.Add(a, uint32(u+56)))
	l = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 4
	d = 1
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1 + 48
		w = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
		x = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
		z = *(*int32)(unsafe.Add(a, uint32(y)+1584))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
		*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b + 20
		A = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(A)
		m.StepsLeft = c - 1
		B = Fn6849(m, l1, b+12, b+28, b+19)
		a = m.M
		c = m.StepsLeft
		if B == 0 {
			C = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
			if C < 2 {
				i = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
				e = l1 + 1104
				D = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
				if e == D {
					*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
					f = *(*int32)(unsafe.Add(a, uint32(l1)+112))
					*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = f + 3936
					n = *(*int32)(unsafe.Add(a, uint32(f)+3940))
					*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = n
					*(*int32)(unsafe.Add(a, uint32(n))) = e
					*(*int32)(unsafe.Add(a, uint32(f)+3940)) = e
				} else {
				}
				*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
				g = l1 + 1128
				E = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
				if g == E {
					*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
					h = *(*int32)(unsafe.Add(a, uint32(l1)+112))
					*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = h + 3816
					o = *(*int32)(unsafe.Add(a, uint32(h)+3820))
					*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = o
					*(*int32)(unsafe.Add(a, uint32(o))) = g
					*(*int32)(unsafe.Add(a, uint32(h)+3820)) = g
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
				i = d
			}
		} else {
			F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
			i = F ^ 1
		}
		G = *(*int32)(unsafe.Add(a, uint32(b)+20))
		H = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(G))) = H
		I = *(*int32)(unsafe.Add(a, uint32(b)+8))
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		p = I
		q = i
		r = J
	} else {
		p = k
		q = d
		r = j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	m.G0 = b + 32
	m.StepsLeft = c
	return q & 1
}
func Fn5815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, P, Q, r, f, s, R, t, S, T, U, V, W, X, d, o int32
	var Y, u, Z, v, w, aa, ab, x, y, ac, ad, h, e, ae, af, z int32
	var c, A, i, ag, ah, B, ai, aj, ak, al, g, C, am, an, D, E int32
	var ao, ap, aq, ar, as, at, au, av, aw, j, F, G, H, p, ax, I int32
	var ay, k, J, az int32
	var K, L, q, N, l, O int64
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(25493792 <= uint32(r))&base.B2i32(uint32(r) < 25494656) != 0 {
		c = n
		goto f
	}
	f = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if R&48 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if S != 25437567 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+672))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if U == W {
		goto k
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if X != 0 {
		h = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		h = d
		goto b
	}
	o = d & -1048576
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if Y != 0 {
		h = d
		goto b
	}
	u = o - -64
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(d)>>6)&16380-256)))))
	v = int32(uint32(d) >> 3)
	if int32(uint32(Z)>>(uint(v)%32))&1 != 0 {
		h = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if aa != 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ab == 1 {
		h = d
		goto b
	}
	x = 1
	y = v&131071 + x
	ac = 0
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(y)>>3)&32764-256)))))
	if int32(uint32(ad)>>(uint(y)%32))&x == ac {
		h = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	h = d
b:
	e = h
c:
	if e != 0 {
		goto m
	}
n:
	if e != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if A == 0 {
		goto p
	}
	k = A
q:
	if k < 0 {
		goto r
	}
	N = base.I64_extend_i32_u(k) | -541165879296
s:
	l = N
e:
	*(*int64)(unsafe.Add(a, uint32(l2))) = l
	m.StepsLeft = b
	return 1
i:
	e = f
	goto c
j:
	e = f
	goto c
k:
	e = f
	goto c
l:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	e = d
	goto c
m:
	if f != e {
		f = e
		goto h
	}
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 25493792 <= uint32(z) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if uint32(z) < 25494656 {
		c = e
		goto f
	}
	goto u
v:
	if D != 0 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if O&-4294967296 == -515396075520 {
		goto d
	}
	J = base.I32_wrap_i64(O)
	if J == 0 {
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(J+40))))
	if az&8 == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879296
	m.StepsLeft = b
	return 1
p:
	i = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag-16))))
	if ah&8 != 0 {
		g = i
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if K&-4294967296 == -515396075520 {
		g = i
		goto a
	}
	B = base.I32_wrap_i64(K)
	if B == 0 {
		g = i
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(B+40)))
	if base.B2i32(L&8 == 0) == 0 {
		goto w
	}
	if L&16 == 0 {
		g = i
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if ai != 0 {
		g = i
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aj != 0 {
		g = i
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if ak != 0 {
		g = 1
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	g = base.B2i32(al != 0)
a:
	C = g
x:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am-16)))
	D = an & 8
	if C != 0 {
		goto v
	}
	q = -541165879296
	if D == 0 {
		l = q
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq != 25489056 {
		l = q
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if ar == 0 {
		l = q
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(E+16)))
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)+8))))
	au = *(*int32)(unsafe.Add(a, uint32(c+32)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(uint32(j) < 25493792)|base.B2i32(25494656 <= uint32(j)) != 0 {
		goto y
	}
	F = 25494368
	if uint32(j) < uint32(F) {
		goto z
	}
	G = F
A:
	if uint32(j) < 25494080 {
		goto B
	}
	H = G
C:
	p = base.I32_div_s(j-H, int32(24))
	if base.B2i32(14 < uint32(p))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(p)%32))&1 == 0) != 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[148])))
	I = ax
E:
	ay = base.I32_div_u_s(at-au, I)
	k = ay
	goto q
w:
	C = 1
	goto x
D:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
y:
	I = 1
	goto E
z:
	G = 25494080
	goto A
B:
	H = 25493792
	goto C
r:
	N = base.I64_reinterpret_f64(base.F64_convert_i32_u(k))
	goto s
d:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 605, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn5855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, al, f, am, b, an, ao, i, ap, aq, ar, as, at, au, F, av int32
	var aw, ax, ay, G, H, I, az, J, aA, aB, aC, aD, aE, t, aF, aG int32
	var aH, aI, aJ, k, aK, aL, K, L, l, aM, d, n, aN, u, N, aO int32
	var O, P, aP, v, aQ, o, Q, w, R, S, aR, aS, T, aT, aU, aV int32
	var aW, h, aX, x, U, V, aY, W, aZ, y, X, Y, a0, a1, Z, aa int32
	var a2, q, z, ab, a3, A, a4, e, a5, a6, ac, a7, a8, a9, B, ad int32
	var ba, g, bb, ae, af, p, bc, C, j, D, bd, be, ag, ah, bf, bg int32
	var bh, bi, bj, bk, E, bl, bm, r, ai, aj int32
	var ak int64
	s = 0
	al = m.G0
	f = al - 16
	m.G0 = f
	am = m.G0
	b = am - 48
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	i = Fn5881(m, l0, 25358736, an, ao, s, 512)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	if i == s {
		k = s
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aq&15 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[111])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	F = 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + F
	av = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax & 15
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	G = 0
	H = b + 32
	I = 20
	m.StepsLeft = c - 1
	az = Fn5466(m, l0, H, b+I, b+F, I, b+16)
	a = m.M
	c = m.StepsLeft
	if az != 0 {
		goto j
	}
	t = G
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if t == 0 {
		k = G
		goto c
	}
	m.StepsLeft = c - 1
	Fn5903(m, l0, b+12)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = aJ
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	m.G0 = b + 48
	K = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1311)))
	if aM != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	a4 = Fn3396(m, l0, 17)
	a = m.M
	c = m.StepsLeft
	e = a4
d:
	if e == 0 {
		goto e
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(a5))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 32
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 6
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25516624
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)+796))
	if a7 == a6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+248)) = e
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+796))
	if a9 != 0 {
		goto n
	}
o:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = e
	ai = bm
	aj = bl
p:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	m.G0 = f + 16
	if r != 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return base.B2i32(r != 0)
i:
	k = i
	goto c
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	aB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	aE = Fn5880(m, l0, aA, int32(uint32(aB)>>6)&31, H, aC, aD, 0)
	a = m.M
	c = m.StepsLeft
	t = aE
	goto k
l:
	r = 0
	ai = L
	aj = K
	goto p
m:
	d = l + 1400
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	N = u + 88
	if uint32(N) <= uint32(aN) {
		goto s
	}
	v = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	Q = Fn3680(m, o)
	a = m.M
	c = m.StepsLeft
	if Q == 99 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn3483(m, aU+832, Q)
	a = m.M
	c = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, _consts[149]))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aV))))
	if aW != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	U = x + 8
	V = x + 88
	if uint32(V) <= uint32(aX) {
		goto u
	}
	m.StepsLeft = c - 1
	aZ = Fn3680(m, h)
	a = m.M
	c = m.StepsLeft
	if aZ != 99 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	X = y + 8
	Y = y + 88
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(a0) < uint32(Y) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	*(*int32)(unsafe.Add(a, uint32(y))) = v | d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	if Z != 200 {
		q = X
		goto b
	}
	aa = X
v:
	z = h
	ab = aa
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = d
	A = ab
f:
	e = A
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	aO = *(*int32)(unsafe.Add(a, uint32(l)+1416))
	O = aO + 1
	*(*int32)(unsafe.Add(a, uint32(l)+1416)) = O
	P = u + 8
	if O != 200 {
		e = P
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+156))
	*(*int32)(unsafe.Add(a, uint32(l)+1408)) = aP
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = d
	e = P
	goto d
b:
	A = q
	goto f
t:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	R = w + 8
	S = w + 88
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(aR) < uint32(S) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	*(*int32)(unsafe.Add(a, uint32(w))) = v | d
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = aS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	if T != 200 {
		q = R
		goto b
	}
	z = o
	ab = R
	goto w
x:
	A = 0
	goto f
a:
	m.StepsLeft = c - 1
	a2 = Fn3396(m, l0, 17)
	a = m.M
	c = m.StepsLeft
	q = a2
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	*(*int32)(unsafe.Add(a, uint32(x))) = v | d
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = aY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	if W == 200 {
		aa = U
		goto v
	}
	q = U
	goto b
n:
	B = f + 12
	ad = 0
	ba = m.G0
	g = ba - 16
	m.G0 = g
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	ae = *(*int32)(unsafe.Add(a, uint32(bb)+88))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+248))
	*(*int32)(unsafe.Add(a, uint32(ae)+248)) = ad
	if af == ad {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(B)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < bc {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = C + 1
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(j)+84))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1304)))
	if bd != 0 {
		E = C
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if be == 4 {
		E = C
		goto h
	}
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+1304)) = uint8(ag)
	ah = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j + ah
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = af
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bg, j, g+ah)
	a = m.M
	c = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+1304)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(p)+160))
	E = bk - ag
h:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = E
g:
	m.G0 = g + 16
	goto o
q:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(r) | -498216206336
	goto r
}
func Fn5914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, g, V, W, f, k, l, X, t, Y, Z, aa, ab, ac, u int32
	var ad, c, ae, v, w, af, ag, x, n, y, ah, z, ai, aj, ak, al int32
	var e, A, B, C, i int32
	var o, p, D, q, E, F, G, H, h, I, J, K, r, L, am, j int64
	var N, O, P, Q, s, R, S int64
	var T float64
	U = m.G0
	d = U - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2 + 16
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(base.B2i32(o == -506806140923))
	if o&-4294967296 != -498216206336 {
		goto e
	}
	g = base.I32_wrap_i64(o)
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	if base.B2i32(f != 25489032)&base.B2i32(f != 25489056) == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if ab&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn5044(m, l0, 3423, 3425, d+20)
	a = m.M
	b = m.StepsLeft
	i = ac
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return i
c:
	R = *(*int64)(unsafe.Add(a, uint32(g+24)))
	C = base.I32_wrap_i64(R)
	if C < 0 {
		goto g
	}
	S = R&4294967295 | -541165879296
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = S
	i = k
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = d + 20
	ad = m.G0
	c = ad - 32
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ae - 16
	Q = *(*int64)(unsafe.Add(a, uint32(v)))
	if Q&-4294967296 == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, v, 25355324)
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
	i = 0
	goto b
f:
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(g+16)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if X != k {
		goto c
	}
	t = 0
	if base.B2i32(base.B2i32(f == 25454080)|base.B2i32(f == 25454032) == t)&base.B2i32(f != 25454056) == t {
		goto l
	}
	if f != 25489056 {
		goto c
	}
m:
	p = *(*int64)(unsafe.Add(a, uint32(l)+72))
	D = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+80)))
	q = base.I64_extend_i32_u(int32(1) << (uint(Z) % 32))
	E = 4294967295
	F = q & E
	G = p & E
	H = F * G
	h = 32
	I = int64(uint64(q) >> (uint(h) % 64))
	J = G * I
	K = int64(uint64(p) >> (uint(h) % 64))
	r = J + F*K
	L = H + r<<(uint(h)%64)
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(H))) + (I*K + (base.I64_extend_i32_u(base.B2i32(uint64(r) < uint64(J)))<<(uint(h)%64) | int64(uint64(r)>>(uint(h)%64)))) + (p*D + D*q)
	am = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(am == 0) == 0 {
		goto i
	}
	j = *(*int64)(unsafe.Add(a, uint32(d)))
	T = base.F64_convert_i64_u(j)
	N = base.I64_reinterpret_f64(T)
	if base.F64_ne(T, base.F64_convert_i32_s(base.I32_wrap_i64(j))) != 0 {
		goto n
	}
	O = j | -541165879296
o:
	if 2147483647 < uint64(j) {
		goto p
	}
	P = O
q:
	*(*int64)(unsafe.Add(a, uint32(l2))) = P
	i = k
	goto b
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g+40))))
	if Y&16 != 0 {
		goto m
	}
	goto c
n:
	O = N
	goto o
p:
	P = N
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	y = Fn5683(m, l0, w, c+28)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto s
	}
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	if A == B {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto d
j:
	w = base.I32_wrap_i64(Q)
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	x = *(*int32)(unsafe.Add(a, uint32(ag)))
	if base.B2i32(x == 25515568)|base.B2i32(x == 25515592) != 0 {
		goto r
	}
	goto k
s:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	s = *(*int64)(unsafe.Add(a, uint32(ah-8)))
	if 18446743528248705024 <= uint64(s) {
		goto u
	}
	z = 0
v:
	switch z {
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
	*(*int32)(unsafe.Add(a, _consts[112])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = y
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
	ai = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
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
	z = base.I32_wrap_i64(int64(uint64(s)>>32)) & 15
	goto v
g:
	S = base.I64_reinterpret_f64(base.F64_convert_i32_u(C))
	goto h
}
func Fn5953(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, p, q, r, g, F, s, d, t, j, u, G, H, I int32
	var J, K, v, L, N, w, O, h, i, x, P, k, y, Q, z, A int32
	var B, R, l, C, S, D, E, n, T, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&8 != 0 {
		goto f
	}
	q = 192
	if f&q == q {
		goto g
	}
	r = 16
h:
	g = r
c:
	F = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if F != 0 {
		goto i
	}
	s = g
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&48 != 16 {
		goto a
	}
	if d&984 == 272 {
		goto k
	}
	if d&64 != 0 {
		goto a
	}
	if d&4096 != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if w == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(w)+256))
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if x != 0 {
		goto n
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if B == 0 {
		n = h
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+80))
	l = R
	C = B << 2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(h-S) <= 1048575 {
		goto a
	}
	D = 4
	E = C - D
	if E != 0 {
		l = l + D
		C = E
		goto o
	}
	n = h
e:
	m.StepsLeft = b - 1
	T = m.T0[l1].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	e = T
b:
	m.StepsLeft = b
	return base.I64_extend_i32_u(s + e)
f:
	if f&64 == 0 {
		g = 24
		goto c
	}
	o = 192
	if f&o == o {
		goto p
	}
	p = 24
q:
	g = p
	goto c
p:
	p = 32
	goto q
g:
	r = 32
	goto h
i:
	s = g + 8
	goto j
a:
	e = 0
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if d&1024 == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(u)+12))
		m.StepsLeft = b - 1
		J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, j, t, l1)
		a = m.M
		b = m.StepsLeft
		e = J
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, j, t, l1)
	a = m.M
	b = m.StepsLeft
	e = H
	goto b
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = K - 8
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if 1 < uint32(L) {
		goto a
	}
	m.StepsLeft = b - 1
	N = m.T0[l1].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	e = N
	goto b
m:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = O
	goto e
n:
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = P
	y = x << 2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(h-Q) <= 1048575 {
		goto a
	}
	z = 4
	A = y - z
	if A != 0 {
		k = k + z
		y = A
		goto r
	}
	goto d
	goto d
}
func Fn5963(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, aY, O, h, c, P, e, Q, i, R, o, j, aZ, a0, a1, a2 int32
	var p, q, S, T, U, r, V, a3, W, X, Y, Z, k, aa, s, a4 int32
	var ab, ac, l, ad, t, ae, af, ag, ah, u, ai, n, aj, a5, a6, a7 int32
	var a8, v, w, ak, al, am, x, an, a9, ao, ap, aq, y, z, d, ar int32
	var as, f, at, au, ba, av, bb, bc, bd, A, B, aw, ax, C, ay, az int32
	var be, aA, aB, aC, D, aD, aE, E, aF, bf, aG, aH, F, G, aI, H int32
	var aJ, aK, g, aL, aM, bg, bh, aN, bi, bj, I, J, aO, aP, aQ, K int32
	var aR, aS, bk, aT, aU, L, aV, aW, aX int32
	N = 0
	aY = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	if O&64 != 0 {
		goto f
	}
	h = aY
g:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if O&1024 != 0 {
		goto h
	}
	if h != 0 {
		goto i
	}
	d = 2
j:
	if uint32(c) <= 15 {
		goto k
	}
	D = 0
	aD = c << 1
	aE = aD & 2147483616
	if aE == D {
		goto a
	}
	E = d
	aF = aE
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bf = Fn326(m, E)
	b = m.M
	a = m.StepsLeft
	if bf != 0 {
		goto m
	}
	aW = 0
n:
	aX = aW
o:
	m.StepsLeft = a
	return aX
f:
	h = l0 + 8
	goto g
h:
	P = 1
	if h != 0 {
		goto p
	}
	e = P
q:
	if uint32(c) <= 15 {
		goto r
	}
	k = c & 2147483632
	if k == 0 {
		goto b
	}
	aa = k
	s = e
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a4 = Fn311(m, s)
	b = m.M
	a = m.StepsLeft
	if a4 != 0 {
		goto t
	}
	z = 0
c:
	m.StepsLeft = a
	return z
p:
	e = h
	goto q
r:
	if c == 0 {
		aX = P
		goto o
	}
	Q = c & 3
	i = 0
	if 4 <= uint32(c) {
		goto u
	}
	S = i
	T = i
v:
	U = S
	r = e + T
	V = Q
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	W = a3 | U
	X = 1
	Y = V - X
	if Y != 0 {
		U = W
		r = r + X
		V = Y
		goto w
	}
	Z = W
x:
	m.StepsLeft = a
	return base.B2i32(0 <= base.I32_extend8_s(Z))
u:
	R = i
	o = i
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = e + o
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(j+3))))
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(j+2))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(j+1))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	p = aZ | (a0 | (a1 | (a2 | R)))
	q = o + 4
	if c&12 != q {
		R = p
		o = q
		goto y
	}
	if Q == 0 {
		Z = p
		goto x
	}
	S = p
	T = q
	goto v
b:
	l = c & 15
	if l == 0 {
		goto z
	}
	ad = e + k
	t = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if l == 1 {
		y = t
		goto d
	}
	ae = l - 1
	af = 3
	ag = ae & af
	ah = 0
	if uint32(af) <= uint32(l-2) {
		goto A
	}
	ak = ah
	al = t
B:
	am = ag
	x = ak + k + e + 1
	an = al
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ao = a9 | an
	ap = 1
	aq = am - ap
	if aq != 0 {
		am = aq
		x = x + ap
		an = ao
		goto C
	}
	y = ao
d:
	z = base.B2i32(0 <= base.I32_extend8_s(y))
	goto c
t:
	ab = 16
	ac = aa - ab
	if ac != 0 {
		aa = ac
		s = s + ab
		goto s
	}
	goto b
z:
	z = 1
	goto c
A:
	u = ah
	ai = t
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = u + ad
	aj = 4
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(n+aj))))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(n+3))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(n+2))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(n+1))))
	v = a5 | (a6 | (a7 | (a8 | ai)))
	w = u + aj
	if ae&-4 != w {
		u = w
		ai = v
		goto D
	}
	if ag == 0 {
		y = v
		goto d
	}
	ak = w
	al = v
	goto B
i:
	d = h
	goto j
k:
	if c == 0 {
		goto E
	}
	ar = c & 3
	as = 0
	if 4 <= uint32(c) {
		goto F
	}
	aw = as
	ax = N
G:
	C = d + aw<<1
	ay = ax
	az = ar
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint16)(unsafe.Add(b, uint32(C))))
	aA = be | ay
	aB = az - 1
	if aB != 0 {
		C = C + 2
		ay = aA
		az = aB
		goto H
	}
	aC = aA
I:
	m.StepsLeft = a
	return base.B2i32(uint32(aC&65535) < 128)
E:
	m.StepsLeft = a
	return 1
F:
	f = d
	at = as
	au = N
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint16)(unsafe.Add(b, uint32(f+6))))
	av = 4
	bb = int32(*(*uint16)(unsafe.Add(b, uint32(f+av))))
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(f+2))))
	bd = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	A = ba | (bb | (bc | (bd | au)))
	B = at + av
	if c&12 != B {
		f = f + 8
		at = B
		au = A
		goto J
	}
	if ar == 0 {
		aC = A
		goto I
	}
	aw = B
	ax = A
	goto G
a:
	F = aD & 30
	if F != 0 {
		goto K
	}
	aV = 1
L:
	aW = aV
	goto n
m:
	aG = 32
	aH = aF - aG
	if aH != 0 {
		E = E + aG
		aF = aH
		goto l
	}
	goto a
K:
	G = int32(*(*uint16)(unsafe.Add(b, uint32(d+c&1073741808<<1))))
	if F == 2 {
		L = G
		goto e
	}
	aI = 1
	H = int32(uint32(F-2) >> (uint(aI) % 32))
	aJ = 3
	aK = H & aJ
	if uint32(aJ) <= uint32(H-aI) {
		goto M
	}
	aO = G
	aP = D
N:
	aQ = 1
	K = c<<(uint(aQ)%32)&2147483616 + aP<<(uint(aQ)%32) + d + 2
	aR = aO
	aS = aK
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	aT = bk | aR
	aU = aS - 1
	if aU != 0 {
		K = K + 2
		aR = aT
		aS = aU
		goto O
	}
	L = aT
e:
	aV = base.B2i32(uint32(L&65535) < 128)
	goto L
M:
	g = c<<1&2147483616 + d + 8
	aL = G
	aM = D
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	bh = int32(*(*uint16)(unsafe.Add(b, uint32(g-2))))
	aN = 4
	bi = int32(*(*uint16)(unsafe.Add(b, uint32(g-aN))))
	bj = int32(*(*uint16)(unsafe.Add(b, uint32(g-6))))
	I = bg | (bh | (bi | (bj | aL)))
	J = aM + aN
	if H&2147483644 != J {
		g = g + 8
		aL = I
		aM = J
		goto P
	}
	if aK == 0 {
		L = I
		goto e
	}
	aO = I
	aP = J
	goto N
}
func Fn5981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, v, f, w, x, aj, y, ak, al, am, j, k, z, A, l int32
	var B, C, an, D, E, F, i, ao, G, H, I, J, K, L, n, N int32
	var O, c, P, ap, d, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, Q, R, o, p, S, q, T, U, g, V, W, aF int32
	var aG, X, aH, aI, r, s, Y, Z, aa, t, ab, ac, aJ, ad, ae, u int32
	var af, ag, aK, ah, aL, ai, aM, aN int32
	h = 0
	if l1 != 0 {
		goto e
	}
	e = 2
f:
	if uint32(l2) <= 15 {
		goto g
	}
	n = 0
	N = l2 << 1
	O = N & 2147483616
	if O == n {
		goto c
	}
	c = e
	P = O
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	d = 256
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if base.B2i32(uint32(ap) < uint32(d))&base.B2i32(uint32(aq) < uint32(d))&base.B2i32(uint32(ar) < uint32(d))&base.B2i32(uint32(as) < uint32(d))&base.B2i32(uint32(at) < uint32(d))&base.B2i32(uint32(au) < uint32(d))&base.B2i32(uint32(av) < uint32(d))&base.B2i32(uint32(aw) < uint32(d))&base.B2i32(uint32(ax) < uint32(d))&base.B2i32(uint32(ay) < uint32(d))&base.B2i32(uint32(az) < uint32(d))&base.B2i32(uint32(aA) < uint32(d))&base.B2i32(uint32(aB) < uint32(d))&base.B2i32(uint32(aC) < uint32(d))&base.B2i32(uint32(aD) < uint32(d))&base.B2i32(uint32(aE) < uint32(d)) != 0 {
		goto i
	}
	ag = 0
j:
	if ag != 0 {
		goto b
	}
	if uint32(l2) < 1073741823 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aK + ah
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, ah)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aL - 1
	ai = h
k:
	m.StepsLeft = b
	return ai
e:
	e = l1
	goto f
b:
	m.StepsLeft = b - 1
	aN = Fn5975(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aN
a:
	m.StepsLeft = b - 1
	aM = Fn5976(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aM
g:
	if l2 == 0 {
		goto b
	}
	v = l2 & 3
	if 4 <= uint32(l2) {
		goto l
	}
	z = h
	A = h
m:
	l = e + A<<1
	B = z
	C = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	D = an | B
	E = C - 1
	if E != 0 {
		l = l + 2
		B = D
		C = E
		goto n
	}
	F = D
o:
	if uint32(F&65535) <= 255 {
		goto b
	}
	if 2 < uint32(l2) {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	G = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[114])))
	if l2 == 1 {
		goto p
	}
	if 127 < uint32(i) {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[150]))))
	if H == 255 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if 127 < uint32(I) {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[150]))))
	if J == 255 {
		goto a
	}
	K = G + H<<8 + J<<2
q:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		ai = L
		goto k
	}
	goto a
l:
	f = e
	w = h
	x = h
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f+6))))
	y = 4
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(f+y))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	j = aj | (ak | (al | (am | w)))
	k = x + y
	if l2&12 != k {
		f = f + 8
		w = j
		x = k
		goto r
	}
	if v == 0 {
		F = j
		goto o
	}
	z = j
	A = k
	goto m
p:
	if 255 < uint32(i) {
		goto a
	}
	K = G + i<<2 + 16384
	goto q
c:
	o = N & 30
	if o != 0 {
		goto s
	}
	af = 1
t:
	ag = af
	goto j
i:
	Q = 32
	R = P - Q
	if R != 0 {
		c = c + Q
		P = R
		goto h
	}
	goto c
s:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e+l2&1073741808<<1))))
	if o == 2 {
		u = p
		goto d
	}
	S = 1
	q = int32(uint32(o-2) >> (uint(S) % 32))
	T = 3
	U = q & T
	if uint32(T) <= uint32(q-S) {
		goto u
	}
	Y = p
	Z = n
v:
	aa = 1
	t = l2<<(uint(aa)%32)&2147483616 + Z<<(uint(aa)%32) + e + 2
	ab = Y
	ac = U
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	ad = aJ | ab
	ae = ac - 1
	if ae != 0 {
		t = t + 2
		ab = ad
		ac = ae
		goto w
	}
	u = ad
d:
	af = base.B2i32(uint32(u&65535) < 256)
	goto t
u:
	g = l2<<1&2147483616 + e + 8
	V = p
	W = n
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(g-2))))
	X = 4
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(g-X))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(g-6))))
	r = aF | (aG | (aH | (aI | V)))
	s = W + X
	if q&2147483644 != s {
		g = g + 8
		V = r
		W = s
		goto x
	}
	if U == 0 {
		u = r
		goto d
	}
	Y = r
	Z = s
	goto v
}
func Fn5987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, n, B, C, D, h, c, E, o, p, F, q, r, G, s, t int32
	var u, v, i, H, I, J, K, L, N, O, P, e, j, d, w, Q int32
	var x, f, g, R, S, T, k, y, U, V, z, l int32
	_ = V
	if uint32(l2) < 25 {
		l = 1
		goto e
	}
	if 1073741823 <= uint32(l2) {
		goto i
	}
	if l3 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1308)))
	if D != 1 {
		goto a
	}
	h = (l2 + 7) & 2147483640
	if 1024 < uint32(h) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = o + h
	if uint32(E) < uint32(p) {
		goto j
	}
	s = o
	t = p
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	f = s
	g = 1
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch R - 2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l2
	l = 1
e:
	m.StepsLeft = b
	return l
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = A + n
	m.StepsLeft = b - 1
	Fn11038(m, l1, 129, 0, n)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = B - 1
	m.StepsLeft = b
	return 0
a:
	if uint32(l2) <= 513 {
		goto n
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, l2+9)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	w = 1
	Q = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(w))
	x = d + 8
	*(*uint8)(unsafe.Add(a, uint32(x+l2))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2 + w
	f = x
	g = 3
	goto b
j:
	m.StepsLeft = b - 1
	F = Fn3680(m, c)
	a = m.M
	b = m.StepsLeft
	if F != 99 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q + h
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(G) < uint32(r) {
		goto a
	}
	s = q
	t = r
	goto k
n:
	u = 2
	m.StepsLeft = b - 1
	v = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		f = v
		g = u
		goto b
	}
	i = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I+172)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+112))
	L = *(*int32)(unsafe.Add(a, uint32(K)+968))
	if L != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, H+832)
	a = m.M
	b = m.StepsLeft
	switch i {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if j != 0 {
		f = j
		g = u
		goto b
	}
	l = i
	goto e
g:
	goto s
c:
	j = 0
	goto g
d:
	if e != 0 {
		j = e
		goto g
	}
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	m.StepsLeft = b - 1
	P = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	e = P
	goto d
r:
	m.StepsLeft = b - 1
	O = Fn1064(m, i, l2)
	a = m.M
	b = m.StepsLeft
	e = O
	goto d
q:
	m.StepsLeft = b - 1
	N = Fn1063(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	e = N
	goto d
o:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto f
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = T - 8
	y = 1
	U = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(y)))
	if U != y {
		goto f
	}
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	z = k
	goto h
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = S
	goto h
}
func Fn5988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, o, C, D, E, i, c, F, p, q, G, r, s, H, t, u int32
	var v, e, w, I, x, J, K, L, N, O, P, Q, f, j, k, d int32
	var R, S, y, g, h, T, U, V, l, z, W, X, A, n int32
	_ = X
	if uint32(l2) < 13 {
		n = 1
		goto e
	}
	if 1073741823 <= uint32(l2) {
		goto i
	}
	if l3 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1308)))
	if E != 1 {
		goto a
	}
	i = (l2<<1 + 7) & -8
	if 1024 < uint32(i) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p + i
	if uint32(F) < uint32(q) {
		goto j
	}
	t = p
	u = q
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	g = t
	h = 1
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch T - 2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l2
	n = 1
e:
	m.StepsLeft = b
	return n
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = B + o
	m.StepsLeft = b - 1
	Fn11038(m, l1, 129, 0, o)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = C - 1
	m.StepsLeft = b
	return 0
a:
	if uint32(l2) <= 256 {
		goto n
	}
	k = l2 << 1
	m.StepsLeft = b - 1
	d = Fn1061(m, k+10)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	R = 1
	S = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(R))
	y = d + 8
	*(*uint16)(unsafe.Add(a, uint32(y+k))) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k + 2
	g = y
	h = 3
	goto b
j:
	m.StepsLeft = b - 1
	G = Fn3680(m, c)
	a = m.M
	b = m.StepsLeft
	if G != 99 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r + i
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(H) < uint32(s) {
		goto a
	}
	t = r
	u = s
	goto k
n:
	v = 2
	e = l2 << 1
	m.StepsLeft = b - 1
	w = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		g = w
		h = v
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	x = 0
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J+172)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+112))
	N = *(*int32)(unsafe.Add(a, uint32(L)+968))
	if N != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, I+832)
	a = m.M
	b = m.StepsLeft
	switch x {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if j != 0 {
		g = j
		h = v
		goto b
	}
	n = 0
	goto e
g:
	goto s
c:
	j = 0
	goto g
d:
	if f != 0 {
		j = f
		goto g
	}
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	m.StepsLeft = b - 1
	Q = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	f = Q
	goto d
r:
	m.StepsLeft = b - 1
	P = Fn1064(m, x, e)
	a = m.M
	b = m.StepsLeft
	f = P
	goto d
q:
	m.StepsLeft = b - 1
	O = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	f = O
	goto d
o:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto f
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = V - 8
	z = 1
	W = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(z)))
	if W != z {
		goto f
	}
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	A = l
	goto h
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = U
	goto h
}
func Fn6054(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, h int64
	var i, C, D, e, E, j, k, F, G, l, f, n, H, I, J, b int32
	var o, p, q, c, r, s, t, u, v, w, g, x, y, z, A, K int32
	var d int32
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l0+20))))
	if B<<32 == -498216206336 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if h&-4294967296 != -523986010112 {
		goto e
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	y = I
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	if uint32(z) <= 16 {
		A = z
		goto b
	}
	d = 27
a:
	return d & 255
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>6)&31)+uint32(_consts[151]))))
	e = 0
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == e {
		f = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if F == 0 {
		f = e
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if G&128 != 0 {
		goto h
	}
	l = 1
i:
	f = l
c:
	d = f + D
	goto a
h:
	l = 2
	goto i
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[151]))))
	d = K + 2
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	b = *(*int32)(unsafe.Add(a, uint32(J)))
	o = 25494368
	if uint32(b) < uint32(o) {
		goto k
	}
	p = o
l:
	if uint32(b) < 25494080 {
		goto m
	}
	q = p
n:
	c = base.I32_div_s(b-q, int32(24))
	r = 0
	s = base.B2i32(int32(base.Ui32(int32(28671))>>(uint(c)%32))&1 == r)
	if base.B2i32(14 < uint32(c))|s == r {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.I32_wrap_i64(h) == l0+48 {
		goto j
	}
	goto f
p:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
k:
	p = 25494080
	goto l
m:
	q = 25493792
	goto n
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[152])))
	if 96 < uint32(t*u) {
		y = b
		goto g
	}
	if base.B2i32(14 < uint32(c))|s != 0 {
		goto p
	}
	v = 1
	w = t * u
	if uint32(w) <= uint32(v) {
		goto q
	}
	g = w
r:
	x = (0-g)&7 + g
	if 103 < uint32(x) {
		d = 27
		goto a
	}
	A = int32(uint32(x)>>3) + 4
	goto b
q:
	g = v
	goto r
}
func Fn6196(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, F, d, i, h, q, ah, e, j, r, ai, G, f, s, H, I int32
	var J, t, l, aj, ak, k, K, u, al, g, L, v, am, n, w, N int32
	var O, P, an, ao, x, ap, aq, ar, as, Q, at, au, R, av, aw, y int32
	var ax, z, A, B, S, T, U, C, V, D, W, X, ay, Y, az int32
	var Z, aA, aa, o, ab, ac, p, ad int64
	var aB, ae, c, E, af float64
	ag = m.G0
	F = 48
	d = ag - F
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = d + 44
	ah = m.G0
	e = ah - F
	m.G0 = e
	if uint32(h) <= uint32(i) {
		f = i
		goto b
	}
	j = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= r {
		goto h
	}
	if r != -96 {
		f = j
		goto b
	}
i:
	G = j + 1
	if G != h {
		j = G
		goto g
	}
	f = h
b:
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(s)
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Z
	H = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	I = h - f
	m.StepsLeft = b - 1
	aB = Fn10893(m, e+8, f, I, e+H)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s < J {
		goto j
	}
	if uint32(I) < 8 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	l = f + (base.B2i32(t == 45) | base.B2i32(t == 43))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(aj != 73)|base.B2i32(uint32(h-l) < 8) != 0 {
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l)))
	if aA != 8751735898823355977 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = l + 8
	if t == 45 {
		goto k
	}
	ae = math.Float64frombits(uint64(0x7ff0000000000000))
l:
	c = ae
d:
	m.G0 = e + 48
	ak = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ak != h {
		goto m
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	k = d + 8
	K = d + 4
	u = 0
	al = m.G0
	g = al - 16
	m.G0 = g
	if base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == u)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(c)&9223372036854775807))|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == u)|base.F64_ne(c, base.F64_trunc(c))) == u {
		goto n
	}
	aq = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if aq&1 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[116])) = 6
	*(*int64)(unsafe.Add(a, _consts[117])) = 94489280506
	as = 101
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(as)
	*(*int32)(unsafe.Add(a, _consts[119])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[120])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[121])) = 9
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	m.StepsLeft = b - 1
	Fn10886(m, c, g+4)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+at))) = uint8(au)
	R = Q
o:
	if K != 0 {
		goto p
	}
q:
	m.G0 = g + 16
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = av - aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == ax {
		goto r
	}
s:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[153]))))
	if ai != 0 {
		goto i
	}
	f = j
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = f + J
	c = aB
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	c = float64(0)
	goto d
k:
	ae = math.Float64frombits(uint64(0xfff0000000000000))
	goto l
m:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto a
n:
	L = d + 39
	v = base.I32_trunc_sat_f64_s(c)
	if 0 <= v {
		goto t
	}
	am = 45
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
	n = 0 - v
	w = d + 9
u:
	N = L - w
	if N <= 9 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	ao = Fn622(m, w, n)
	a = m.M
	b = m.StepsLeft
	x = ao
x:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ap)
	R = x - k
	goto o
t:
	n = v
	w = k
	goto u
v:
	O = 1
	P = int32(uint32((32-base.I32_clz(n|O))*1233) >> 12)
	an = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[113])))
	if N < P-base.B2i32(uint32(n) < uint32(an))+O {
		x = L
		goto x
	}
	goto w
p:
	*(*int32)(unsafe.Add(a, uint32(K))) = R
	goto q
y:
	ac = base.I64_reinterpret_f64(c)
	p = ac & 9223372036854775807
	W = base.B2i32(ac < 0)
	ad = 9218868437227405312
	E = float64(0)
	if base.F64_eq(c, E) != 0 {
		goto z
	}
	af = base.F64_add(base.F64_trunc(c), E)
A:
	if base.B2i32(base.B2i32(uint64(p-1) < 4503599627370495)&W|base.B2i32(p == ad)|base.B2i32(uint64(ad) < uint64(p))|base.B2i32(uint64(p-4503599627370496) < 9214364837600034816)&W == 0)&base.F64_eq(af, c) == 0 {
		goto B
	}
	if base.F64_ge(c, float64(9.007199254740992e+15)) != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_trunc_sat_f64_u(c)
	goto a
r:
	z = 0
	if y == z {
		D = z
		goto f
	}
	A = i
	B = k
	S = y
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if T == U {
		goto E
	}
	D = T - U
f:
	if D == 0 {
		goto y
	}
	goto s
E:
	C = 1
	V = S - C
	if V != 0 {
		A = A + C
		B = B + C
		S = V
		goto D
	}
	D = z
	goto f
z:
	af = E
	goto A
B:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = X
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	goto a
C:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = Y
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	goto a
}
func Fn6370(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, h, b, L, g, r, N, O, s, P, t, u, Q, i, v int32
	var w, x, R, j, n, S, y, z, A, B, o, C, p, D, E, k int32
	var F, T, G, H, q, U, I, J, V, l, K, W, X, e, Y int32
	d = l1
	f = 0
	h = m.G0
	b = h + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25397120
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(f)
	L = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(base.B2i32(l0 != f))
	m.StepsLeft = c - 1
	g = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == f {
		goto d
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(g)+63)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 64
	if uint32((d-32)&65535) <= 94 {
		goto e
	}
	if 254 < uint32((d-1)&65535) {
		I = d
		goto b
	}
	i = d
f:
	v = 25455824
	w = 19
	x = i & 255
	R = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if base.B2i32(x == R)|0 == 0 {
		goto g
	}
	C = v
	p = w
h:
	if p == 0 {
		goto i
	}
	D = C
	E = p
j:
	k = D
	F = E
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if i&255 == T {
		goto l
	}
	G = 1
	H = F - G
	if H != 0 {
		k = k + G
		F = H
		goto k
	}
i:
	q = 0
m:
	if q == 0 {
		I = i
		goto b
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(q)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	m.StepsLeft = c - 1
	Fn5445(m, h+-36, 8534728, h+-48)
	a = m.M
	c = m.StepsLeft
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if V == 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	e = X
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25455760
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	Fn1062(m, Y)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = c
	return e
d:
	r = h + -36
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if N == 0 {
		goto o
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == 0 {
		e = f
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if P&1 == 0 {
		e = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn6684(m, s)
	a = m.M
	c = m.StepsLeft
	e = f
	goto a
o:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(O)
	goto p
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if uint32(d) < 256 {
		goto q
	}
	J = 8541750
r:
	m.StepsLeft = c - 1
	Fn5445(m, h+-36, J, b)
	a = m.M
	c = m.StepsLeft
	goto c
e:
	u = 92
	if d == u {
		i = u
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d)
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	goto c
g:
	j = v
	n = w
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	y = S ^ x*16843009
	z = -2139062144
	if (16843008-y|y)&z != z {
		D = j
		E = n
		goto j
	}
	A = 4
	B = j + A
	o = n - A
	if 3 < uint32(o) {
		j = B
		n = o
		goto s
	}
	C = B
	p = o
	goto h
l:
	q = k
	goto m
q:
	J = 8541764
	goto r
n:
	l = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K == l {
		e = l
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if W&1 == 0 {
		e = l
		goto a
	}
	m.StepsLeft = c - 1
	Fn6684(m, K)
	a = m.M
	c = m.StepsLeft
	e = l
	goto a
}
func Fn6549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ar, c, as, d, at, o, q, K, L, N, r, O, P, A, au int32
	var av, B, g, aw, ax, ay, Q, s, az, j, R, t, C, D, S, aA int32
	var T, U, u, V, W, v, aB, X, aC, aD, w, Y, Z, aE, aa, ab int32
	var aF, aG, E, h, aH, k, ac, aI, e, aJ, aK, ad, aL, aM, aN, aO int32
	var aP, aQ, F, ae, G, aR, aS, aT, H, aU, aV, x, aW, aX, af, aY int32
	var p, aZ, a0, ag, a1, ah, ai, a2, a3, a4, a5, a6, a7, a8, a9, aj int32
	var ak, ba, al, f, bb, am, bc, bd, an, l, I, ao, y, z, be, bf int32
	var ap, bg, J, bh, bi, bj, bk int32
	var i, aq int64
	n = 0
	ar = m.G0
	c = ar - 80
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+71)) = n
	as = m.G0
	d = as - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25437588
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	m.StepsLeft = b - 1
	at = Fn10906(m, d+12, l1, l3)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if at == n {
		B = o
		g = n
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	K = *(*int32)(unsafe.Add(a, uint32(d)+28))
	L = K - o
	if uint32(q-L) <= 1 {
		goto f
	}
	P = K
g:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(A)
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = av + 1
	B = A
	g = au
b:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 32
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 128
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(aw)
	if l2&-3 == 1 {
		goto i
	}
	m.StepsLeft = b - 1
	ay = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay + g
	Q = 16
	s = c + Q
	az = m.G0
	j = az - Q
	m.G0 = j
	R = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	C = R - t
	if C != 0 {
		goto j
	}
	u = 0
k:
	V = u + 1
	m.StepsLeft = b - 1
	W = Fn1061(m, V)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto l
	}
	w = W
	Y = C
m:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	if t != 0 {
		goto n
	}
	Z = 1
o:
	m.StepsLeft = b - 1
	Fn317(m, Z, j+12, w, j+8)
	a = m.M
	b = m.StepsLeft
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(w+u))) = uint8(aE)
	aa = w
p:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aa
	m.G0 = j + 16
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab == 0 {
		al = g
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	aG = aF | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(aG)
	E = g
r:
	h = c + 24
	aH = m.G0
	k = aH - 400
	m.G0 = k
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ac != 0 {
		goto s
	}
t:
	m.G0 = k + 400
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+74)))
	if a8&2 != 0 {
		goto u
	}
	ak = 0
	m.StepsLeft = b - 1
	ba = Fn6539(m, l0, c+24, ak)
	a = m.M
	b = m.StepsLeft
	if ba != ak {
	}
c:
	if E == 0 {
		goto d
	}
	al = E
q:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
d:
	f = c + 24
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	if bb&4 == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if am == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	bd = bc & 251
	*(*uint8)(unsafe.Add(a, uint32(f)+50)) = uint8(bd)
e:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = an
	l = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = an
	if l != 0 {
		goto v
	}
w:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bh&1 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	m.G0 = c + 80
	m.StepsLeft = b
	return
f:
	N = q + 32
	m.StepsLeft = b - 1
	r = Fn1061(m, N)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		B = o
		g = n
		goto b
	}
	if q != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	O = r + L
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	P = O
	goto g
z:
	base.MemoryCopy(m, r, o, q)
	goto A
h:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	E = 0
	goto r
j:
	D = t
	S = C
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	T = S + int32(uint32(aA)>>7)
	U = D + 1
	if uint32(U) < uint32(R) {
		D = U
		S = T
		goto B
	}
	u = T
	goto k
l:
	v = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	X = Fn5610(m, aB, v, V, v, l0)
	a = m.M
	b = m.StepsLeft
	if X == v {
		aa = v
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	w = X
	Y = aC - aD
	goto m
n:
	Z = t
	goto o
C:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aI = *(*int32)(unsafe.Add(a, uint32(ac)+296))
	m.StepsLeft = b - 1
	e = Fn6592(m, k+8, l0, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6603(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aJ != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 25432296
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+388)))
	if 3 <= uint32(a5) {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+128))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+124))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	goto t
F:
	m.StepsLeft = b - 1
	aK = Fn6597(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aK
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ad == 2 {
		goto H
	}
I:
	if ad == 1 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if aO == 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	F = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ae = F & 3
	if 2 <= uint32(ae) {
		goto L
	}
	H = F & -4
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if aU&1 != 0 {
		goto M
	}
	x = H
N:
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if aW&1 != 0 {
		goto O
	}
	af = x
P:
	aY = *(*int32)(unsafe.Add(a, uint32(af+32)))
	p = aY
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aq = *(*int64)(unsafe.Add(a, uint32(aZ+24)))
	if aq&-4294967296 == -523986010112 {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aq))+4))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a0
Q:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ag
	m.StepsLeft = b - 1
	a1 = Fn6598(m, e, k+4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a1
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ah < 0 {
		goto R
	}
	ai = ah
S:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ai
	m.StepsLeft = b - 1
	a2 = Fn6599(m, e)
	a = m.M
	b = m.StepsLeft
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+50)))
	a4 = a2 | a3&254
	*(*uint8)(unsafe.Add(a, uint32(h)+50)) = uint8(a4)
	goto G
H:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if aL == 2 {
		goto Q
	}
	goto I
J:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	p = aN
	goto a
K:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+360))
	p = aP
	goto a
L:
	if ae == 3 {
		goto E
	}
	G = F & -4
	aR = 0
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if aS&1 == aR {
		p = G
		goto a
	}
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	p = aT & -8
	goto a
M:
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	x = aV & -8
	goto N
O:
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	af = aX & -8
	goto P
R:
	ai = ag
	goto S
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+360))
	if aj == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32, int32))(m, l0, h)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ao != 0 {
		goto T
	}
	J = I
U:
	if l+12 != J {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto w
T:
	y = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if z != 0 {
		goto Y
	}
Z:
	ap = y + 4
	if uint32(ap) < uint32(I+ao<<2) {
		y = ap
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	J = bg
	goto U
Y:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	if be&1 != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto ab
V:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto W
x:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	bk = bj & 254
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(bk)
	goto y
}
func Fn6590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, A, B, i, j, C, D, E, F, G, k, l, H, I, n int32
	var J, K, o, L, e, N, p, O, q, P, r, Q, R, f, S, T int32
	var U, V, s, c, t, W, X, Y, Z, u, aa, g, ab, v, ac, w int32
	var ad, ae, af, x, y, ag, ah, z, ai int32
	_, _ = P, ad
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	h = l0 + 4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if A&1 == d {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 2
	m.StepsLeft = b - 1
	D = Fn7120(m, h, l1, 0)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	switch E - 1 {
	case 0:
		goto d
	case 1:
		goto i
	default:
	}
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r != 2 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Q == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	switch R - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != 8 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 1 {
		goto m
	}
	q = o
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 2
	m.StepsLeft = b - 1
	P = Fn7120(m, h, q, e)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if j == i {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	goto d
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if G&1 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 1 {
		goto o
	}
	n = k
p:
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = l
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = I
	goto p
m:
	if e != 0 {
		goto q
	}
	p = 0
r:
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = p
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = O
	goto n
q:
	p = e | 1
	goto r
s:
	m.StepsLeft = b
	return l0
e:
	goto s
j:
	if uint32(r) < 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto a
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	switch Y - 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
c:
	goto f
g:
	m.StepsLeft = b - 1
	Fn4934(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, l0+4, X)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	f = l0 + 4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S != 1 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch T {
	case 0, 1:
		s = f
	default:
		goto g
	case 7:
		goto v
	}
w:
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4934(m, f)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if W == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(c-4))) = 9
	goto b
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = *(*int32)(unsafe.Add(a, uint32(U)+120))
	s = V + 20
	goto w
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ae != 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if af&1 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag == 1 {
		goto x
	}
	z = x
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 1
	goto c
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 8 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 1 {
		goto z
	}
	w = u
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 2
	m.StepsLeft = b - 1
	ad = Fn7120(m, l0+4, w, g)
	a = m.M
	b = m.StepsLeft
	goto f
z:
	if g != 0 {
		goto B
	}
	v = 0
C:
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = v
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = ac
	goto A
B:
	v = g | 1
	goto C
x:
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = y
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = ah
	goto y
}
func Fn6596(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, v, w, x, y, n, e, z, A, b, B, C, o, p, f, D int32
	var E, q, F, r, g, s, G, H, I, h, t, i, J, K, L, j int32
	var N, O, c, P, Q, u, R, S, d, T, U, V, W, k int32
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch v - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return k
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+40)))
	k = int32(uint32(W&4) >> 2)
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if w != 1 {
		k = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch x {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = *(*int32)(unsafe.Add(a, uint32(I)+12))
	t = h & 3
	if 2 <= uint32(t) {
		goto h
	}
	j = h & -4
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if N&1 != 0 {
		goto i
	}
	c = j
j:
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	if P&1 != 0 {
		goto k
	}
	u = c
l:
	R = *(*int32)(unsafe.Add(a, uint32(u+32)))
	d = R
b:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	return int32(uint32(T&4) >> 2)
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	d = S
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if n&2 != 0 {
		k = l
		goto a
	}
	e = n & -4
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if z&1 != 0 {
		goto m
	}
	b = e
n:
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	if B&1 != 0 {
		goto o
	}
	o = b
p:
	p = *(*int32)(unsafe.Add(a, uint32(o+32)))
	f = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if f == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+52))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	q = *(*int32)(unsafe.Add(a, uint32(E)+20))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(F) <= uint32(q) {
		goto c
	}
	r = f + 8
	if r != 0 {
		goto q
	}
	g = 4
r:
	if g != 0 {
		goto s
	}
	s = 4
t:
	G = *(*int32)(unsafe.Add(a, uint32(q<<2+s)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G&-8)+4)))
	return base.B2i32(H != 14)
m:
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	b = A & -8
	goto n
o:
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	o = C & -8
	goto p
q:
	g = r
	goto r
s:
	s = g
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if t == 3 {
		goto u
	}
	i = h & -4
	J = 0
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if K&1 == J {
		d = i
		goto b
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	d = L & -8
	goto b
i:
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	c = O & -8
	goto j
k:
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	u = Q & -8
	goto l
}
func Fn6598(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var aD, i, u, K, aE, aF, aG, L, aH, aI, aJ, aK, aL, v, N, w int32
	var aM, aN, aO, x, aP, aQ, k, aR, aS, O, aT, f, P, l, Q, aU int32
	var n, R, S, T, y, aV, aW, U, V, W, j, b, g, X, h, aX int32
	var Y, Z, o, z, aY, aZ, a0, aa, A, a1, a2, a3, ab, ac, ad, p int32
	var B, a4, a5, a6, ae, af, C, a7, a8, a9, D, ba, bb, bc, ag, ah int32
	var d, e, ai, E, aj, ak, q, F, al, am, an, ao, bd, ap, aq, ar int32
	var G, as, H, at, be, au, av, bf, aw, ax, bg, ay, az, bh, aA, aB int32
	var aC, r, s, t, I, bi, J int32
	_ = aX
	aD = m.G0
	i = aD - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = 1
	if uint32(u-K) <= uint32(K) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if u != 2 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if aE != 2 {
		goto d
	}
	if l1 != 0 {
		goto h
	}
i:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	J = aG
e:
	m.G0 = i + 16
	m.StepsLeft = c
	return J
j:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	if u == L {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aJ == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	N = v & 3
	if 2 <= uint32(N) {
		goto m
	}
	x = v & -4
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if aP&1 != 0 {
		goto n
	}
	k = x
o:
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if aR&1 != 0 {
		goto p
	}
	O = k
q:
	aT = *(*int32)(unsafe.Add(a, uint32(O+32)))
	f = aT
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P != 0 {
		goto r
	}
	I = 0
s:
	if l1 == 0 {
		J = I
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bi
	J = I
	goto e
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF | -2147483648
	goto i
k:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	f = aI
	goto b
l:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	f = aK
	goto b
m:
	if N == 3 {
		goto j
	}
	w = v & -4
	aM = 0
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if aN&1 == aM {
		f = w
		goto b
	}
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	f = aO & -8
	goto b
n:
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	k = aQ & -8
	goto o
p:
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	O = aS & -8
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(f)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+52))
	n = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	R = 33
	S = n + R
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = S + T
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n+32))))
	U = 12
	V = y + (aV - (T + int32(uint32(aW)>>2)&U)) - R
	W = i + U
	if y == V {
		goto t
	}
	j = Q
	b = y
	g = l
	X = 0
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if h == -128 {
		s = j
		t = g
		goto c
	}
	aX = base.B2i32(h < 0)
	if h < 0 {
		goto v
	}
	Y = 15
w:
	Z = X + Y&h
	if P-S < Z {
		s = j
		t = g
		goto c
	}
	if h < 0 {
		goto x
	}
	o = int32(uint32(h&240) >> 4)
y:
	switch o {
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
		d = j
		e = g
	}
a:
	ai = 1
	E = b + ai
	if ai<<(uint(o)%32)&482 != 0 {
		r = E
		goto f
	}
	aj = 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o<<(uint(aj)%32))+uint32(_consts[156]))))
	q = base.I32_extend8_s(ak)
	if ak&aj != 0 {
		goto E
	}
	G = E
	as = q
F:
	if uint32(q-1) < 3 {
		r = G
		goto f
	}
	H = G
	at = as
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if be < 0 {
		goto H
	}
	au = 1
I:
	av = H + au
	bf = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if bf < 0 {
		goto J
	}
	aw = 1
K:
	ax = av + aw
	bg = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if bg < 0 {
		goto L
	}
	ay = 1
M:
	az = ax + ay
	bh = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	if bh < 0 {
		goto N
	}
	aA = 1
O:
	aB = az + aA
	aC = at - 4
	if aC != 0 {
		H = aB
		at = aC
		goto G
	}
	r = aB
f:
	if r != V {
		j = d
		b = r
		g = e
		X = Z
		goto u
	}
	s = d
	t = e
c:
	if W != 0 {
		goto P
	}
Q:
	I = t
	goto s
t:
	s = Q
	t = l
	goto c
v:
	Y = 127
	goto w
z:
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if D < 0 {
		goto R
	}
	ag = D
S:
	ah = 1073741824
	d = j + (ag ^ ah) - ah
	e = g
	goto a
B:
	af = g + 1
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= C {
		d = C
		e = af
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	d = a7 | (a8<<16 | C&127<<24 | a9<<8)
	e = af
	goto a
A:
	ae = 1
	d = ae
	e = g + ae
	goto a
D:
	A = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if A < 0 {
		goto T
	}
	ab = A
	ac = 1
U:
	ad = l + ab
	p = b + 1 + ac
	B = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= B {
		d = B
		e = ad
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	d = a4 | (a5<<16 | B&127<<24 | a6<<8)
	e = ad
	goto a
C:
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if z < 0 {
		goto V
	}
	aa = z
W:
	d = 1
	e = aa + l
	goto a
x:
	o = 8
	goto y
V:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aa = aY | (aZ<<16 | z&127<<24 | a0<<8)
	goto W
T:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ab = a1 | (a2<<16 | A&127<<24 | a3<<8)
	ac = 4
	goto U
R:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ag = ba | (bb<<16 | D&127<<24 | bc<<8)
	goto S
E:
	F = E
	al = q
	am = q & 3
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = 1
	ao = al - an
	bd = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if bd < 0 {
		goto Y
	}
	ap = an
Z:
	aq = F + ap
	ar = am - 1
	if ar != 0 {
		F = aq
		al = ao
		am = ar
		goto X
	}
	G = aq
	as = ao
	goto F
Y:
	ap = 4
	goto Z
H:
	au = 4
	goto I
J:
	aw = 4
	goto K
L:
	ay = 4
	goto M
N:
	aA = 4
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	goto Q
}
func Fn6638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, f, aE, aF, r, aG, aH, aI, w, aJ, aK, Q, aL, R, h, aM int32
	var S, x, T, y, U, V, aN, l, W, n, s, aO, z, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, d, X, i, Y, aZ, a0, Z, A, B int32
	var C, aa, a1, a2, a3, a4, a5, D, a6, a7, E, F, o, ab, a8, p int32
	var ac, ad, t, ae, u, G, af, ag, H, a9, ah, ai, aj, ak, I, v int32
	var J, ba, al, am, an, ao, ap, bb, bc, bd, be, bf, aq, bg, c, bh int32
	var bi, bj, bk, bl, bm, ar, g, j, bn, bo, as, bp, at, e, au, k int32
	var av, bq, br, aw, K, L, N, ax, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, ay, q int32
	var az, aA, aB, aC, O, bB, P int64
	aD = m.G0
	f = aD - 16
	m.G0 = f
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+56)))
	r = *(*int32)(unsafe.Add(a, uint32(aF)+844))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn6985(m, f, r, l0, aG)
	a = m.M
	b = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aH != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1304)))
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+1304)) = uint8(a7)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = E
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+64))
	if ab != 0 {
		o = ab
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+396))
	if a8 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+392))
	ac = -2
	ad = F * -480352335
	if uint32(ad) <= 1 {
		goto m
	}
	t = ad & ac
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+384)))
	u = int32(uint32(t) >> (uint(ae) % 32))
	G = *(*int32)(unsafe.Add(a, uint32(p+u<<2)))
	if G == 0 {
		goto d
	}
	af = 32 - ae
	if p != 0 {
		goto o
	}
	ag = 0
p:
	H = p + ag<<2
	if t == G&-2 {
		goto q
	}
r:
	ah = -1
	ai = int32(int64(ah<<(uint(af)%32)) ^ int64(ah))
	aj = ai & (u + 1)
	ak = *(*int32)(unsafe.Add(a, uint32(p+aj<<2)))
	if ak == 0 {
		goto d
	}
	I = 2
	v = aj
	J = ak
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == J&-2 {
		goto t
	}
u:
	al = (I + v) & ai
	am = *(*int32)(unsafe.Add(a, uint32(p+al<<2)))
	if am != 0 {
		I = I + 1
		v = al
		J = am
		goto s
	}
d:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
v:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bc == 0 {
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)+376))
	be = *(*int32)(unsafe.Add(a, uint32(E)+372))
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aq = Fn3241(m, bd, l0, be+8, bf, l3)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto x
	}
	ay = 0
y:
	*(*uint8)(unsafe.Add(a, uint32(D)+1304)) = uint8(a6)
	q = ay
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return q
w:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(uint32(aI) >> 8)
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	Q = int32(uint32(aK)>>6) & 31
	if uint32(w) < uint32(Q) {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	R = aL + (w-Q)<<3
A:
	az = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = az
	h = base.I32_wrap_i64(az)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h+17))))
	if aM&24 == 0 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T != 0 {
		y = T
		U = 0
		goto h
	}
	q = 1
	goto e
z:
	R = r + w<<3 + 16
	goto A
h:
	V = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U != aN {
		q = V
		goto e
	}
	if y != 0 {
		goto C
	}
	aB = -523986010112
D:
	*(*int64)(unsafe.Add(a, uint32(f))) = aB
	l = 3
	W = h + 40
	aC = *(*int64)(unsafe.Add(a, uint32(W)))
	if uint64(aC) < 18446743571198377984 {
		goto c
	}
	n = base.I32_wrap_i64(aC)
	s = n & -1048576
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if aO != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if aP == 0 {
		goto c
	}
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(aQ)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if aR == 1 {
		goto E
	}
F:
	aW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, aW, n, aY)
	a = m.M
	b = m.StepsLeft
c:
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(W))) = O
	if uint64(O) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&-1048576)))
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if X != h {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(l) < uint32(i) {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	Z = a0 + i
	if uint32(Z) < uint32(l) {
		goto f
	}
	A = 4
	B = Z
H:
	if uint32(l) < uint32(i) {
		goto I
	}
	C = i
J:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = C
	if uint32(A) < uint32(B) {
		goto K
	}
	aa = A
L:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aa - C
M:
	q = V
	goto e
B:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if aA&-4294967296 != -523986010112 {
		goto N
	}
	x = 0
O:
	if S != x {
		y = S
		U = x
		goto h
	}
	q = 1
	goto e
N:
	x = base.I32_wrap_i64(aA)
	goto O
C:
	aB = base.I64_extend_i32_u(y) | -489626271744
	goto D
E:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU+172)))
	if aT != aV {
		goto c
	}
	goto F
P:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto M
f:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if a1 != 1 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if a2 != 0 {
		goto b
	}
	if X != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = h
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(a4) < uint32(a5) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto b
G:
	Y = 4
	if uint32(Y) < uint32(i) {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	A = Y
	B = aZ + i
	goto H
I:
	C = l
	goto J
K:
	aa = B
	goto L
Q:
	m.StepsLeft = b - 1
	a3 = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto P
	}
	goto R
m:
	t = ac
	goto n
o:
	ag = int32(1) << (uint(af) % 32)
	goto p
i:
	if uint32(ao) < 2 {
		goto d
	}
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+9)) = uint16(ap)
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(ap)
	bB = *(*int64)(unsafe.Add(a, uint32(H+an*12)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = bB
	goto v
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(H+u*12)))
	if a9 == F {
		an = u
		ao = G
		goto i
	}
	goto r
t:
	ba = *(*int32)(unsafe.Add(a, uint32(H+v*12)))
	if ba == F {
		an = v
		ao = J
		goto i
	}
	goto u
x:
	*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(aq) | -498216206336
	bg = m.G0
	c = bg - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+56)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+844))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 48
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bm
	m.StepsLeft = b - 1
	ar = Fn5893(m, l0, c+28, c+16, 5, c+4)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	as = int32(uint32(bo)>>6) & 31
	if uint32(g) < uint32(as) {
		goto S
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = bp + (g-as)<<3
T:
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(at))) = P
	if uint64(P) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&-1048576)))
	if e == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if au != j {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(g) < uint32(k) {
		goto U
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aw = br + k
	if uint32(aw) < uint32(g) {
		goto g
	}
	K = g + 1
	L = aw
V:
	if uint32(g) < uint32(k) {
		goto W
	}
	N = k
X:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = N
	if uint32(K) < uint32(L) {
		goto Y
	}
	ax = K
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ax - N
a:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	m.G0 = c + 32
	ay = ar
	goto y
aa:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	at = j + g<<3 + 16
	goto T
g:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bs != 1 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if bt != 0 {
		goto a
	}
	if au != 0 {
		goto ab
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = j
	bv = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bv) < uint32(bw) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto a
U:
	av = g + 1
	if uint32(av) < uint32(k) {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+196))
	K = av
	L = bq + k
	goto V
W:
	N = g
	goto X
Y:
	ax = L
	goto Z
ab:
	m.StepsLeft = b - 1
	bu = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto aa
	}
	goto j
	goto j
}
func Fn6677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, g, v, d, h, e, i, f, w, x, y, z, A, j, B int32
	var C, D, k, E, l, F, n, o, p, q, r int32
	var s, t int64
	u = m.G0
	c = u - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = v
	h = g * 12
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if f == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = *(*int64)(unsafe.Add(a, uint32(f)+88))
	if w != base.I32_wrap_i64(s) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if x != base.I32_wrap_i64(int64(uint64(s)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, c+16)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, _consts[157]))
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[158]))
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[159]))
	if A == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[160]))
	if j == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[161]))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if C < 4 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = *(*int64)(unsafe.Add(a, uint32(D+24)))
	if t&-4294967296 == -523986010112 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t))+60))
	if k != 0 {
		goto e
	}
	l = 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, j, 4, 8451795, c)
	a = m.M
	b = m.StepsLeft
a:
	n = 12
	o = h - n
	if o != 0 {
		d = d + n
		h = o
		goto c
	}
b:
	p = 1
	m.StepsLeft = b - 1
	Fn4917(m, l1, l0, p, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = l0 + 12
	if q != r {
		goto g
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto i
e:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	l = E
	goto f
g:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto h
}
func Fn6775(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, g, h, r, s, i, e, j, t, k, u, v, w, x int32
	var d, l, n int32
	var o, f int64
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = q - 16
	o = *(*int64)(unsafe.Add(a, uint32(g)))
	if o&-4294967296 == -498216206336 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	e = Fn6416(m, l0, 1, g, 25355324)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn11038(m, l0, 12, c+16, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	j = Fn5683(m, l0, h, c+28)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if l == n {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	h = base.I32_wrap_i64(o)
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(i == 25515568)|base.B2i32(i == 25515592) != 0 {
		goto e
	}
	goto d
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(t-8)))
	if 18446743528248705024 <= uint64(f) {
		goto h
	}
	k = 0
i:
	switch k {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto j
	case 6:
		goto k
	case 8:
		goto l
	case 10:
		goto m
	case 12:
		goto n
	case 13:
		goto o
	case 14:
		goto p
	case 15:
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn11038(m, l0, 46, c, 3)
	a = m.M
	b = m.StepsLeft
	goto g
l:
	d = 8477382
	goto a
m:
	d = 8534366
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	d = x
	goto a
o:
	d = 8411591
	goto a
q:
	d = 8479425
	goto a
p:
	d = 8493787
	goto a
j:
	d = 8480040
	goto a
k:
	d = 8529440
	goto a
h:
	k = base.I32_wrap_i64(int64(uint64(f)>>32)) & 15
	goto i
}
func Fn6817(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, i, r, s, P, e, t, Q, j, u, v, w, k, x, y int32
	var R, f, z, S, l, A, B, C, D, c, n, E, F, G, d, T int32
	var U, H, g, I, J, V, K, o, L, N, O, W, h, X int32
	var Y int64
	p = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if q != 0 {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if v != 0 {
		goto e
	}
f:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if B != l0+92 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if C != l0+56 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(D)+112))
	n = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[162])))
	if n == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[163])))
	F = n << 3
	G = F
	d = E
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(d)))
	if T != 669 {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if U != l0+28 {
		goto b
	}
	H = d + 8
	if uint32(H) < uint32(E+F) {
		goto l
	}
	o = n
m:
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[162]))) = o - 1
	m.StepsLeft = a
	return
c:
	i = p
	r = q
	s = p
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	e = *(*int32)(unsafe.Add(b, uint32(P+i)))
	if e != 0 {
		goto p
	}
	j = r
q:
	u = s + 1
	if uint32(u) < uint32(j) {
		i = i + 4
		r = j
		s = u
		goto o
	}
	goto d
p:
	t = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if t != e+24 {
		goto r
	}
s:
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	j = Q
	goto q
r:
	m.StepsLeft = a - 1
	Fn1062(m, t)
	b = m.M
	a = m.StepsLeft
	goto s
e:
	w = 0
	k = w
	x = v
	y = w
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	f = *(*int32)(unsafe.Add(b, uint32(R+k)))
	if f != 0 {
		goto u
	}
	l = x
v:
	A = y + 1
	if uint32(A) < uint32(l) {
		k = k + 4
		x = l
		y = A
		goto t
	}
	goto f
u:
	z = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if z != f+24 {
		goto w
	}
x:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	S = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	l = S
	goto v
w:
	m.StepsLeft = a - 1
	Fn1062(m, z)
	b = m.M
	a = m.StepsLeft
	goto x
g:
	m.StepsLeft = a - 1
	Fn1062(m, B)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn1062(m, C)
	b = m.M
	a = m.StepsLeft
	goto j
n:
	O = 0
	W = m.G0
	h = W - 16
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(b, uint32(h))) = O
	m.StepsLeft = a - 1
	X = Fn10873(m, 8584077, h)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[112])) = X
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
b:
	L = 8
	N = G - L
	if N != 0 {
		G = N
		d = d + L
		goto k
	}
	goto a
l:
	g = H
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 8
	Y = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(g-I))) = Y
	J = g + I
	V = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[163])))
	K = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[162])))
	if uint32(J) < uint32(V+K<<3) {
		g = J
		goto y
	}
	o = K
	goto m
}
func Fn6911(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, D, t, l, n, i, E, d, o, F, j, f, g, p, u int32
	var e, G, v, H, I, J, K, w, L, x, N, O, y, q, z, h int32
	var k, A, P, Q, B, C, R, r, S, T, U int32
	_ = U
	s = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 0 {
		goto d
	}
	t = s
e:
	l = t << 2
	n = c + l
	i = n + l
	if c == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < uint32(E) {
		j = c
		f = n
		goto b
	}
	d = c + 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = d + l
	if uint32(i) <= uint32(o) {
		j = d
		f = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(F) < 2 {
		d = d + 4
		goto g
	}
	j = d
	f = o
b:
	if f == i {
		goto a
	}
	g = j
	p = f
	u = s
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if G&2147483647 == 1 {
		goto i
	}
	q = u
j:
	z = 4
	h = p + z
	k = g + z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(h) {
		goto l
	}
	A = 4
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(P) < 2 {
		h = h + A
		k = k + A
		goto k
	}
l:
	if h != i {
		g = k
		p = h
		u = q
		goto h
	}
	if q == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Q << 2
	if 12 <= uint32(B) {
		goto m
	}
	r = 4
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S == 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if int32(uint32(r)>>(uint(32-T)%32)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn1135(m, l0, r)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
d:
	t = int32(1) << (uint(32-D) % 32)
	goto e
f:
	j = 0
	f = n
	goto b
i:
	v = 1
	H = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(v)))
	if H&2147483647 == v {
		goto o
	}
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
r:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O - y
	q = y
	goto j
o:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I == 0 {
		goto c
	}
	J = 0
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if K < J {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	x = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N + x
	goto r
m:
	C = 1
	R = base.I32_div_u_s(B|2, int32(3))
	r = C << (uint(0-base.I32_clz(R-C)) % 32)
	goto n
}
func Fn6938(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, f, g, z, i, A, B, C, D, E, F, G, H, I, J, b int32
	var q, h, K, L, r, j, s, t, u, N, O, P, Q, R, S, v int32
	var T, U, d, w, V, W, X, Y, Z, k, x, aa, ab, ac, l, ad int32
	var ae, af, e, n, ag int32
	var y, o int64
	_, _ = U, ad
	p = l0 + 24
	y = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(y) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(y)
	g = f & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+32))
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if A == 0 {
		goto b
	}
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(B)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if C == 1 {
		goto e
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	Fn3508(m, H, f, J)
	a = m.M
	c = m.StepsLeft
b:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(p))) = o
	if uint64(o) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if b == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if q != l0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if 2 <= uint32(h) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+196))
	r = L + h
	if r == 0 {
		goto c
	}
	j = r
h:
	s = base.B2i32(h != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = s
	t = 2
	if uint32(j) <= uint32(t) {
		goto i
	}
	u = j
j:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u - s
	m.StepsLeft = c
	return
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+68))
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if E != G {
		goto b
	}
	goto f
k:
	af = m.G0
	e = af - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	n = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, n, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	ag = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = c - 1
	Fn973(m, ag, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = n
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if N != 1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if O != 0 {
		goto a
	}
	if q != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+172))
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(Q) < uint32(R) {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if S == 0 {
		goto n
	}
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	w = *(*int32)(unsafe.Add(a, uint32(d)+144))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+968))
	if W == 3 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if X != 99 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = Z - 1
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(x) <= uint32(k) {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+k<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = ab - -1048576
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	l = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	ad = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(l)+1260)), base.Ui32(int32(1))))
	ae = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+1276)), uint32(ae))
	m.StepsLeft = c - 1
	Fn7353(m, l)
	a = m.M
	c = m.StepsLeft
d:
	goto a
g:
	if h != 2 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+196))
	j = K + 2
	goto h
i:
	u = t
	goto j
l:
	m.StepsLeft = c - 1
	P = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if P == 0 {
		goto k
	}
	goto m
n:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(v)
	T = *(*int32)(unsafe.Add(a, uint32(b)+252))
	U = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(T)+2284)), base.Ui32(v)))
	goto o
p:
	m.StepsLeft = c - 1
	Fn10874(m, k, x)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, e, t, k, u, g, v, l, w, n, x, y, z, A, ag, B int32
	var C, D, E, F, o, G, p, q, H, ah, I, J, K, h, i, L int32
	var c, ai, d, N, aj, f, O, r, P, s, ak, al, am, an, ao, Q int32
	var ap, aq, ar, R, as, S, at, T, U, V, W, X, Y, au, Z, av int32
	var aa, aw, ab, ac, ax, ay, j int32
	var ad, ae int64
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = -2
	k = int32(uint32(l2) >> 8)
	u = k * -1640531527
	if uint32(u) <= 1 {
		goto e
	}
	g = u & t
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(uint32(g) >> (uint(v) % 32))
	w = e + l<<2
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	if n == 0 {
		goto b
	}
	x = 32 - v
	if e != 0 {
		goto g
	}
	y = 0
h:
	z = e + y<<2
	if g == n&-2 {
		goto i
	}
j:
	B = -1
	C = int32(int64(B<<(uint(x)%32)) ^ int64(B))
	D = C & (l + 1)
	E = e + D<<2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto b
	}
	o = 2
	G = E
	p = F
	q = D
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == p&-2 {
		goto l
	}
m:
	I = (o + q) & C
	J = e + I<<2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		o = o + 1
		G = J
		p = K
		q = I
		goto k
	}
b:
	m.StepsLeft = b
	return
e:
	g = t
	goto f
g:
	y = int32(1) << (uint(x) % 32)
	goto h
c:
	if uint32(L) < 2 {
		goto b
	}
	c = i + 4
	ai = m.G0
	d = ai - 32
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	f = aj
	O = N * 12
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if P&3 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if s == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ad = *(*int64)(unsafe.Add(a, uint32(s)+88))
	if ak != base.I32_wrap_i64(ad) {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if al != base.I32_wrap_i64(int64(uint64(ad)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, d+16)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, _consts[157]))
	if am == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[158]))
	if an == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[159]))
	if ao == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[160]))
	if Q == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[161]))
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if aq < 4 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ae = *(*int64)(unsafe.Add(a, uint32(ar+24)))
	if ae&-4294967296 == -523986010112 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ae))+60))
	if R != 0 {
		goto q
	}
	S = 0
r:
	at = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, Q, 4, 8451795, d)
	a = m.M
	b = m.StepsLeft
a:
	T = 12
	U = O - T
	if U != 0 {
		f = f + T
		O = U
		goto o
	}
n:
	V = 1
	m.StepsLeft = b - 1
	Fn4917(m, l1, c, V, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = i + 16
	if W != X {
		goto s
	}
t:
	m.G0 = d + 32
	Y = i + 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if au&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y == aa {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = 1
	ac = aw - ab
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ac
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ay != 0 {
		goto v
	}
	j = 0
w:
	if base.B2i32(uint32(j) < 5)|base.B2i32(uint32(int32(uint32(j)>>2)) < uint32(ac)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7020(m, l0+16, int32(uint32(j)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
i:
	A = z + l<<5
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if ag == k {
		h = w
		i = A
		L = n
		goto c
	}
	goto j
l:
	H = z + q<<5
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if ah == k {
		h = G
		i = H
		L = p
		goto c
	}
	goto m
x:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto x
q:
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	S = as
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != Z {
		goto y
	}
z:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = av + 1
	goto d
y:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto z
v:
	j = ab << (uint(32-ax) % 32)
	goto w
}
func Fn7079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, z, r, ab, ac, s, ad, A, t, B, C, D, g, u, E int32
	var j, k, ae, d, l, af, ag, ah, n, F, G, H, h, I, J, o int32
	var K, ai, aj, p, L, N, O, ak, v, P, al, i, am, an, ao, Q int32
	var R, S, ap, c, aq, ar, w, x, T, as, y, U, V, W, f int32
	var q, X, Y, at, au, Z int64
	aa = m.G0
	e = aa - 32
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == r {
		ab = *(*int32)(unsafe.Add(a, uint32(l0)))
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8518957
		*(*int32)(unsafe.Add(a, uint32(e))) = ac + z - ab
		s = 0
		ad = m.G0
		A = 16
		t = ad - A
		m.G0 = t
		*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
		m.StepsLeft = b - 1
		B = Fn5133(m, 8452102, e)
		a = m.M
		b = m.StepsLeft
		m.G0 = t + A
		if B == 0 {
			f = s
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			D = *(*int32)(unsafe.Add(a, uint32(C)))
			*(*int32)(unsafe.Add(a, uint32(C))) = B
			if D == 0 {
				f = s
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
				f = s
			}
		}
	} else {
		g = 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		E = r + g
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
		q = base.I64_extend_i32_u(u)
		switch u - 99 {
		case 0, 1:
			*(*int64)(unsafe.Add(a, uint32(e)+24)) = 510
			j = base.B2i32(u == 99)
			k = e + 24
			ae = m.G0
			d = ae - 48
			m.G0 = d
			l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if l == af {
				ag = *(*int32)(unsafe.Add(a, uint32(l0)))
				ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8518933
				*(*int32)(unsafe.Add(a, uint32(d))) = ah + l - ag
				n = 0
				m.StepsLeft = b - 1
				F = Fn5132(m, 8452102, d)
				a = m.M
				b = m.StepsLeft
				if F == n {
					c = n
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					H = *(*int32)(unsafe.Add(a, uint32(G)))
					*(*int32)(unsafe.Add(a, uint32(G))) = F
					if H == 0 {
						c = n
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, H)
						a = m.M
						b = m.StepsLeft
						c = n
					}
				}
			} else {
				h = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
				if h&192 == 64 {
					I = l + 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
					J = h - 105
					if uint32(J) <= 11 {
						o = 1
						K = o << (uint(J) % 32)
						if K&1854 == 0 {
							if K&192 != 0 {
								*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(h<<1|j) & 255
								c = o
							} else {
								*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(h<<1|j) & 255
								c = o
							}
						} else {
							*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(h<<1|j) & 255
							c = o
						}
					} else {
						ai = *(*int32)(unsafe.Add(a, uint32(l0)))
						aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+20)) = 8507669
						*(*int32)(unsafe.Add(a, uint32(d)+16)) = I + aj - ai
						p = 0
						m.StepsLeft = b - 1
						L = Fn5132(m, 8452102, d+16)
						a = m.M
						b = m.StepsLeft
						if L == p {
							c = p
						} else {
							N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
							O = *(*int32)(unsafe.Add(a, uint32(N)))
							*(*int32)(unsafe.Add(a, uint32(N))) = L
							if O == 0 {
								c = p
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, O)
								a = m.M
								b = m.StepsLeft
								c = p
							}
						}
					}
				} else {
					m.StepsLeft = b - 1
					ak = Fn7081(m, l0, d+44)
					a = m.M
					b = m.StepsLeft
					v = *(*int32)(unsafe.Add(a, uint32(d)+44))
					P = 0
					al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
					i = ak & base.B2i32(P <= v) & base.B2i32(uint32(v) < uint32(al))
					if i == P {
						am = *(*int32)(unsafe.Add(a, uint32(l0)))
						an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+36)) = 8400594
						*(*int32)(unsafe.Add(a, uint32(d)+32)) = an + ao - am
						m.StepsLeft = b - 1
						Q = Fn5132(m, 8452102, d+32)
						a = m.M
						b = m.StepsLeft
						if Q == 0 {
							c = i
						} else {
							R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
							S = *(*int32)(unsafe.Add(a, uint32(R)))
							*(*int32)(unsafe.Add(a, uint32(R))) = Q
							if S == 0 {
								c = i
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, S)
								a = m.M
								b = m.StepsLeft
								c = i
							}
						}
					} else {
						ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
						at = int64(*(*uint32)(unsafe.Add(a, uint32(ap+v<<2))))
						*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(j) | at<<9 | 200
						c = i
					}
				}
			}
			m.G0 = d + 48
			if c == 0 {
				f = c
			} else {
				au = *(*int64)(unsafe.Add(a, uint32(e)+24))
				*(*int64)(unsafe.Add(a, uint32(l2))) = au
				f = c
			}
		default:
			aq = *(*int32)(unsafe.Add(a, uint32(l0)))
			ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			*(*int32)(unsafe.Add(a, uint32(e)+20)) = 8508164
			*(*int32)(unsafe.Add(a, uint32(e)+16)) = ar + E - aq
			w = 0
			x = 16
			T = e + x
			as = m.G0
			y = as - x
			m.G0 = y
			*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
			m.StepsLeft = b - 1
			U = Fn5133(m, 8452102, T)
			a = m.M
			b = m.StepsLeft
			m.G0 = y + x
			if U == 0 {
				f = w
			} else {
				V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				W = *(*int32)(unsafe.Add(a, uint32(V)))
				*(*int32)(unsafe.Add(a, uint32(V))) = U
				if W == 0 {
					f = w
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, W)
					a = m.M
					b = m.StepsLeft
					f = w
				}
			}
		case 6, 17:
			Y = 1
			*(*int64)(unsafe.Add(a, uint32(l2))) = q<<(uint(Y)%64) | Y
			f = g
		case 7, 8, 9, 10, 11, 14, 15, 16:
			Z = 1
			*(*int64)(unsafe.Add(a, uint32(l2))) = q<<(uint(Z)%64) | Z
			f = g
		case 12, 13:
			X = 1
			*(*int64)(unsafe.Add(a, uint32(l2))) = q<<(uint(X)%64) | X
			f = g
		case 25, 26, 27, 28:
			*(*int64)(unsafe.Add(a, uint32(l2))) = q << 1
			f = g
		}
	}
	m.G0 = e + 32
	m.StepsLeft = b
	return f
}
func Fn7122(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, al, q, g, am, an, ao, ap, aq, k, r, ar, T, s, as, t int32
	var G, l, e, u, at, au, H, I, av, aw, v, J, d, ax, w, ay int32
	var x, K, c, y, az, L, N, n, h, o, aA, p, U, V, z, W int32
	var A, O, X, Y, P, aB, Z, aa, ab, ac, B, Q, R, aC, ad, ae int32
	var af, ag, aD, C, aE, aF, i, j, ah, ai, aj, ak, aG, aH, aI, aJ int32
	var aK, aL, S, aM, f, aN, D, aO, aP, E, aQ int32
	_, _, _, _ = ar, av, aw, az
	F = 0
	al = m.G0
	q = al - 32
	m.G0 = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+292))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+12)))
	if an != 1 {
		f = F
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if ao&1 != 0 {
		f = F
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+320))
	if uint32(ap) < uint32(aq) {
		f = F
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = 1
	ar = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+280)), base.Ui32(r)))
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+276))))
	s = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if s != 0 {
		goto f
	}
g:
	av = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+280)), base.Ui32(int32(1))))
	f = r
a:
	m.G0 = q + 32
	m.StepsLeft = b
	return f
h:
	aP = m.G0
	E = aP - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	m.StepsLeft = b - 1
	aQ = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = aQ
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aN = m.G0
	D = aN - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	m.StepsLeft = b - 1
	aO = Fn10873(m, 8584077, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = aO
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+280)), base.Ui32(int32(1))))
	v = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if v == 0 {
		f = r
		goto a
	}
	J = e + 84
	d = e + 104
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = k - ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+128))
	x = 0
	K = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(uint32(K-x)>>1) + x
	if uint32(v) <= uint32(c) {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(ay+c<<2)))
	if y != w {
		goto l
	}
	n = q + 12
	h = 0
	o = -1
	aA = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aA == h {
		i = o
		j = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+48))
	U = -2
	V = c * -1640531527
	if uint32(V) <= 1 {
		goto m
	}
	z = V & U
n:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	A = int32(uint32(z) >> (uint(W) % 32))
	O = *(*int32)(unsafe.Add(a, uint32(p+A<<2)))
	if O == 0 {
		i = o
		j = h
		goto b
	}
	X = 32 - W
	if p != 0 {
		goto o
	}
	Y = 0
p:
	P = p + Y<<2
	if z == O&-2 {
		goto q
	}
r:
	Z = -1
	aa = int32(int64(Z<<(uint(X)%32)) ^ int64(Z))
	ab = aa & (A + 1)
	ac = *(*int32)(unsafe.Add(a, uint32(p+ab<<2)))
	if ac == 0 {
		i = o
		j = h
		goto b
	}
	B = ab
	Q = ac
	R = 2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == Q&-2 {
		goto t
	}
d:
	ad = (B + R) & aa
	ae = *(*int32)(unsafe.Add(a, uint32(p+ad<<2)))
	if ae != 0 {
		B = ad
		Q = ae
		R = R + 1
		goto s
	}
	i = o
	j = h
b:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(ah) <= uint32(c) {
		S = ah
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(ai) <= uint32(c) {
		S = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(aj) <= uint32(c) {
		S = aj
		goto c
	}
	ak = c << 2
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ak+aG)))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak+aI)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+c))))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+20)))
	f = base.B2i32(aM != 7)
	goto a
f:
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	t = 0
	G = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(uint32(G-t)>>1) + t
	if uint32(s) <= uint32(l) {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(as+l<<2)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = base.B2i32(uint32(k) < uint32(u))
	if at == 0 {
		goto v
	}
w:
	if uint32(k) < uint32(u) {
		goto x
	}
	H = G
y:
	if uint32(k) < uint32(u) {
		goto z
	}
	I = l + 1
A:
	if H != I {
		t = I
		G = H
		goto u
	}
	goto g
v:
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(k) < uint32(u+au) {
		goto j
	}
	goto w
x:
	H = l
	goto y
z:
	I = t
	goto A
l:
	az = base.B2i32(uint32(w) < uint32(y))
	if uint32(w) < uint32(y) {
		goto B
	}
	L = K
C:
	if uint32(w) < uint32(y) {
		goto D
	}
	N = c + 1
E:
	if L != N {
		x = N
		K = L
		goto k
	}
	f = r
	goto a
B:
	L = c
	goto C
D:
	N = x
	goto E
c:
	m.StepsLeft = b - 1
	Fn10874(m, c, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8618556
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619786
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8607314
	base.Wasm_trap_unreachable()
	for {
	}
m:
	z = U
	goto n
o:
	Y = int32(1) << (uint(X) % 32)
	goto p
e:
	if uint32(ag) < 2 {
		i = o
		j = h
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if aD == 1 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(P+af<<3)+4))
	if C == -1 {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(aE) <= uint32(C) {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	i = C
	j = aF + C*28
	goto b
q:
	aB = *(*int32)(unsafe.Add(a, uint32(P+A<<3)))
	if aB == c {
		af = A
		ag = O
		goto e
	}
	goto r
t:
	aC = *(*int32)(unsafe.Add(a, uint32(P+B<<3)))
	if aC == c {
		af = B
		ag = Q
		goto e
	}
	goto d
	goto d
}
func Fn7167(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, i, w, e, f, j, o int64
	var x, y, p, q, z, b, r, s, A, k, B, C, D, l, t, u int32
	var v, E, n, F, h, G int32
	g = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(l1) < uint32(x) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8607545
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G0
	h = F - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	m.StepsLeft = c - 1
	G = Fn10873(m, 8584077, h)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = G
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p = *(*int32)(unsafe.Add(a, uint32(y)+288))
	q = *(*int32)(unsafe.Add(a, uint32(p)+144))
	if uint32(q) <= uint32(l1) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+140))
	b = z + l1*72
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 1 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = l0 + A + 176
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if B != 1 {
		l = k
		goto b
	}
	if r != 0 {
		goto f
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	l = D
b:
	j = *(*int64)(unsafe.Add(a, uint32(b)+48))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l2))) = j
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = o
	t = 0
	if 238 <= uint64(j&510) {
		goto h
	}
	u = t
i:
	v = u & 255
	if uint32(v) <= 16 {
		goto j
	}
	n = t
k:
	if n != 0 {
		goto l
	}
m:
	m.StepsLeft = c
	return
e:
	d = *(*int64)(unsafe.Add(a, uint32(b)+32))
	i = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(i&510) < 238 {
		goto n
	}
	s = int32(uint32(base.I32_wrap_i64(i)) >> 1)
o:
	switch s&255 - 111 {
	case 0:
		goto p
	default:
	case 12:
		goto q
	case 13, 15:
		e = d
		f = g
		goto a
	case 14:
		goto r
	case 16:
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l2))) = i
	m.StepsLeft = c
	return
s:
	e = d & 4294967295
	f = g
	goto a
p:
	e = d & 4294967295
	f = g
	goto a
q:
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	e = d
	f = w
	goto a
r:
	e = d & 4294967295
	f = g
	goto a
n:
	s = 111
	goto o
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	if C&1 == 0 {
		l = k
		goto b
	}
	goto g
h:
	u = base.I32_wrap_i64(int64(uint64(j)>>1)) - 111
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[164])))
	n = E
	goto k
l:
	base.MemoryCopy(m, l2+8, l, n)
	goto m
}
func Fn7247(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, s, b, t, u, d, i, j, v, f, w, x, k, y, l, z int32
	var A, B, C, n, o, D, E, F, G, H, g, I, J, p int32
	var K, q, r, e int64
	h = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t == h {
		u = m.G0
		d = u - 144
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
		i = d + 96
		m.StepsLeft = c - 1
		Fn1068(m, i, d+32)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
		j = d + 48
		m.StepsLeft = c - 1
		Fn1068(m, j, d+16)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8637602
		*(*int32)(unsafe.Add(a, uint32(d))) = 8457226
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
		m.StepsLeft = c - 1
		Fn1069(m, l0, 2, d)
		a = m.M
		c = m.StepsLeft
		m.G0 = d + 144
		p = h
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = *(*int32)(unsafe.Add(a, uint32(v-8)))
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 12
		w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 60
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
		x = *(*int32)(unsafe.Add(a, uint32(f+16)))
		if x == 0 {
			k = 0
			m.StepsLeft = c - 1
			Fn11038(m, l0, 420, k, 3)
			a = m.M
			c = m.StepsLeft
			g = k
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(f+24)))
			K = *(*int64)(unsafe.Add(a, uint32(y)))
			q = K & 510
			if base.B2i32(q != 232)&base.B2i32(q != 210) == 0 {
				l = 0
				m.StepsLeft = c - 1
				Fn11038(m, l0, 402, l, 3)
				a = m.M
				c = m.StepsLeft
				g = l
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
				*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 16 | 4
				r = 0
				*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25394872
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 56
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = 510
				A = *(*int32)(unsafe.Add(a, uint32(f+24)))
				e = *(*int64)(unsafe.Add(a, uint32(A)))
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
				B = *(*int32)(unsafe.Add(a, uint32(l1)))
				C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
				*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
				if C != 0 {
					n = B
				} else {
					n = 8637704
				}
				m.StepsLeft = c - 1
				o = Fn7431(m, l0, n, b+8, b+40, base.B2i32(e&506 == 248)&base.B2i32(237 < uint64(e&510)))
				a = m.M
				c = m.StepsLeft
				if o != 0 {
					D = *(*int32)(unsafe.Add(a, uint32(b)+68))
					E = *(*int32)(unsafe.Add(a, uint32(D+24)))
					m.StepsLeft = c - 1
					Fn7174(m, E, b+32)
					a = m.M
					c = m.StepsLeft
					F = *(*int32)(unsafe.Add(a, uint32(l1)))
					*(*int64)(unsafe.Add(a, uint32(F-16))) = -523986010112
				} else {
				}
				G = *(*int32)(unsafe.Add(a, uint32(b)+20))
				H = *(*int32)(unsafe.Add(a, uint32(b)+24))
				*(*int32)(unsafe.Add(a, uint32(G))) = H
				g = o
			}
		}
		I = *(*int32)(unsafe.Add(a, uint32(b)+60))
		J = *(*int32)(unsafe.Add(a, uint32(b)+64))
		*(*int32)(unsafe.Add(a, uint32(I))) = J
		p = g
	}
	m.G0 = b + 80
	m.StepsLeft = c
	return p
}
func Fn7255(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, F, e, c, G, g, H, r, I, j, s, h, k, J, t, K int32
	var L, u, f, v, N, O, P, Q, w, R, S, T, U, x, l, V int32
	var n, y, W, i, X, Y, z, Z, A, o, aa, d, B, ab, ac, ad int32
	var C, ae, p, D, E, af int32
	var ag, ah int64
	_ = G
	q = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l1+36))))
	if ag<<32 == -523986010112 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if c != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if H == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619528
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	G = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(int32(1))))
	goto g
c:
	if c == 0 {
		goto a
	}
	Y = 0
	z = 1
	Z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(z)))
	if Z == z {
		goto i
	}
j:
	goto a
k:
	W = m.G0
	i = W - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	m.StepsLeft = b - 1
	X = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = X
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if r == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	j = 0
	s = r
	h = q
	k = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(J+j)))
	if uint64(ah&510) <= 237 {
		goto m
	}
	n = s
n:
	y = h + 1
	if uint32(y) < uint32(n) {
		j = j + 8
		s = n
		h = y
		k = k + 4
		goto l
	}
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(t) <= uint32(h) {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K+k)))
	u = I + L
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f == 0 {
		goto b
	}
	v = 1
	switch f&(f<<(uint(v)%32)^-1)&3 - v {
	case 0:
		goto b
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+8, 8478581)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P != 0 {
		goto q
	}
	w = 0
r:
	l = w
s:
	if f == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = l
b:
	V = *(*int32)(unsafe.Add(a, uint32(g)+20))
	n = V
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f & -4
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+12, 8478581)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T != 0 {
		goto t
	}
	x = 0
u:
	l = x
	goto s
p:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = Q
	goto r
t:
	x = U | 2
	goto u
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != c+20 {
		goto v
	}
w:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	d = o - aa
	B = 1
	ab = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(B)))
	if ab != B {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac == 1 {
		goto x
	}
y:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != 0 {
		goto z
	}
A:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae != 0 {
		goto B
	}
e:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto j
v:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ad)
	m.StepsLeft = b - 1
	Fn3820(m, d)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto A
B:
	p = d + 16
	D = Y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, p)
	a = m.M
	b = m.StepsLeft
	E = D + 1
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(E) < uint32(af) {
		p = p + 312
		D = E
		goto C
	}
	goto e
	goto e
}
func Fn7258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, f, B, C, D, g, E, h, n, F, G, H, I, J, o int32
	var K, L, N, O, p, q, r, P, Q, R, S, T, U, d, V, s int32
	var t, W, X, u, i, v, Y, w, Z, aa, ab, ac, e, x, y, j int32
	var k, ad, z, l int64
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(k)
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 25520440 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if S&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	T = Fn5044(m, l0, 3865, 3866, b)
	a = m.M
	c = m.StepsLeft
	j = T
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return j
c:
	U = m.G0
	d = U - 32
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	s = V - 16
	z = *(*int64)(unsafe.Add(a, uint32(s)))
	if z&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	i = Fn6416(m, l0, 1, s, 25355324)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	j = 0
	goto d
e:
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = b + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	n = *(*int32)(unsafe.Add(a, uint32(f+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if n == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	m.StepsLeft = c - 1
	o = Fn5629(m, l0, I, b+32, b+20)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = o
	q = N
	r = O
k:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	j = p
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	p = 1
	q = g
	r = h
	goto k
i:
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ad | -489626271744
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	v = Fn5683(m, l0, t, d+28)
	a = m.M
	c = m.StepsLeft
	if v != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	if x == y {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, x)
	a = m.M
	c = m.StepsLeft
	goto b
f:
	t = base.I32_wrap_i64(z)
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(u == 25515568)|base.B2i32(u == 25515592) != 0 {
		goto l
	}
	goto g
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int64)(unsafe.Add(a, uint32(Y-8)))
	if 18446743528248705024 <= uint64(l) {
		goto o
	}
	w = 0
p:
	switch w {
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
	*(*int32)(unsafe.Add(a, _consts[112])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto n
s:
	e = 8477382
	goto a
t:
	e = 8534366
	goto a
u:
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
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
	w = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto p
}
func Fn7414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, z, r, ab, ac, s, ad, A, t, B, C, D, g, u, E int32
	var j, k, ae, d, l, af, ag, ah, n, F, G, H, h, I, J, o int32
	var K, ai, aj, p, L, N, O, ak, v, P, al, i, am, an, ao, Q int32
	var R, S, ap, c, aq, ar, w, x, T, as, y, U, V, W, f int32
	var q, X, Y, at, au, Z int64
	aa = m.G0
	e = aa - 32
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == r {
		ab = *(*int32)(unsafe.Add(a, uint32(l0)))
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8518957
		*(*int32)(unsafe.Add(a, uint32(e))) = ac + z - ab
		s = 0
		ad = m.G0
		A = 16
		t = ad - A
		m.G0 = t
		*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
		m.StepsLeft = b - 1
		B = Fn5133(m, 8452102, e)
		a = m.M
		b = m.StepsLeft
		m.G0 = t + A
		if B == 0 {
			f = s
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			D = *(*int32)(unsafe.Add(a, uint32(C)))
			*(*int32)(unsafe.Add(a, uint32(C))) = B
			if D == 0 {
				f = s
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
				f = s
			}
		}
	} else {
		g = 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		E = r + g
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
		q = base.I64_extend_i32_u(u)
		switch u - 99 {
		case 0, 1:
			*(*int64)(unsafe.Add(a, uint32(e)+24)) = 510
			j = base.B2i32(u == 99)
			k = e + 24
			ae = m.G0
			d = ae - 48
			m.G0 = d
			l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if l == af {
				ag = *(*int32)(unsafe.Add(a, uint32(l0)))
				ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8518933
				*(*int32)(unsafe.Add(a, uint32(d))) = ah + l - ag
				n = 0
				m.StepsLeft = b - 1
				F = Fn5132(m, 8452102, d)
				a = m.M
				b = m.StepsLeft
				if F == n {
					c = n
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					H = *(*int32)(unsafe.Add(a, uint32(G)))
					*(*int32)(unsafe.Add(a, uint32(G))) = F
					if H == 0 {
						c = n
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, H)
						a = m.M
						b = m.StepsLeft
						c = n
					}
				}
			} else {
				h = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
				if h&192 == 64 {
					I = l + 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
					J = h - 105
					if uint32(J) <= 11 {
						o = 1
						K = o << (uint(J) % 32)
						if K&1854 == 0 {
							if K&192 != 0 {
								*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(h<<1|j) & 255
								c = o
							} else {
								*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(h<<1|j) & 255
								c = o
							}
						} else {
							*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(h<<1|j) & 255
							c = o
						}
					} else {
						ai = *(*int32)(unsafe.Add(a, uint32(l0)))
						aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+20)) = 8507669
						*(*int32)(unsafe.Add(a, uint32(d)+16)) = I + aj - ai
						p = 0
						m.StepsLeft = b - 1
						L = Fn5132(m, 8452102, d+16)
						a = m.M
						b = m.StepsLeft
						if L == p {
							c = p
						} else {
							N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
							O = *(*int32)(unsafe.Add(a, uint32(N)))
							*(*int32)(unsafe.Add(a, uint32(N))) = L
							if O == 0 {
								c = p
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, O)
								a = m.M
								b = m.StepsLeft
								c = p
							}
						}
					}
				} else {
					m.StepsLeft = b - 1
					ak = Fn7081(m, l0, d+44)
					a = m.M
					b = m.StepsLeft
					v = *(*int32)(unsafe.Add(a, uint32(d)+44))
					P = 0
					al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
					i = ak & base.B2i32(P <= v) & base.B2i32(uint32(v) < uint32(al))
					if i == P {
						am = *(*int32)(unsafe.Add(a, uint32(l0)))
						an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+36)) = 8400594
						*(*int32)(unsafe.Add(a, uint32(d)+32)) = an + ao - am
						m.StepsLeft = b - 1
						Q = Fn5132(m, 8452102, d+32)
						a = m.M
						b = m.StepsLeft
						if Q == 0 {
							c = i
						} else {
							R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
							S = *(*int32)(unsafe.Add(a, uint32(R)))
							*(*int32)(unsafe.Add(a, uint32(R))) = Q
							if S == 0 {
								c = i
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, S)
								a = m.M
								b = m.StepsLeft
								c = i
							}
						}
					} else {
						ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
						at = int64(*(*uint32)(unsafe.Add(a, uint32(ap+v<<2))))
						*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(j) | at<<9 | 200
						c = i
					}
				}
			}
			m.G0 = d + 48
			if c == 0 {
				f = c
			} else {
				au = *(*int64)(unsafe.Add(a, uint32(e)+24))
				*(*int64)(unsafe.Add(a, uint32(l2))) = au
				f = c
			}
		default:
			aq = *(*int32)(unsafe.Add(a, uint32(l0)))
			ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			*(*int32)(unsafe.Add(a, uint32(e)+20)) = 8508164
			*(*int32)(unsafe.Add(a, uint32(e)+16)) = ar + E - aq
			w = 0
			x = 16
			T = e + x
			as = m.G0
			y = as - x
			m.G0 = y
			*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
			m.StepsLeft = b - 1
			U = Fn5133(m, 8452102, T)
			a = m.M
			b = m.StepsLeft
			m.G0 = y + x
			if U == 0 {
				f = w
			} else {
				V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				W = *(*int32)(unsafe.Add(a, uint32(V)))
				*(*int32)(unsafe.Add(a, uint32(V))) = U
				if W == 0 {
					f = w
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, W)
					a = m.M
					b = m.StepsLeft
					f = w
				}
			}
		case 6, 17:
			Y = 1
			*(*int64)(unsafe.Add(a, uint32(l2))) = q<<(uint(Y)%64) | Y
			f = g
		case 7, 8, 9, 10, 11, 14, 15, 16:
			Z = 1
			*(*int64)(unsafe.Add(a, uint32(l2))) = q<<(uint(Z)%64) | Z
			f = g
		case 12, 13:
			X = 1
			*(*int64)(unsafe.Add(a, uint32(l2))) = q<<(uint(X)%64) | X
			f = g
		case 20, 21, 25, 26, 27, 28:
			*(*int64)(unsafe.Add(a, uint32(l2))) = q << 1
			f = g
		}
	}
	m.G0 = e + 32
	m.StepsLeft = b
	return f
}
func Fn7614(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, l, aC, Q, o, aD, R, S, v, aE, T, n, w, aF, U, i int32
	var V, x, aG, j, p, aH, y, aI, aJ, q, W, X, aK, z, Y, aL int32
	var r, Z, aM, aa, aN, e, ab, A, ac, B, C, D, s, ad, E, F int32
	var ae, af, aO, G, ag, ah, H, ai, aP, aQ, k, aR, aS, aj, aT, f int32
	var aU, aV, aW, aX, ak, al, aY, am, an, I, g, aZ, a0, J, a1, a2 int32
	var a3, ao, ap, a4, K, a5, a6, a7, aq, t, a8, ar, L, as, N, at int32
	var O, au, a9, av, aw, ax, ay, c, ba, h, bb, bc, bd, be, bf, bg int32
	var bh, az, bi, bj, bk, bl, bm, P, bn, bo, d int32
	var aA, u int64
	_, _, _, _, _, _, _ = aO, aU, aV, aW, a8, bi, bn
	aB = m.G0
	l = aB - 16
	m.G0 = l
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(aC+32)))
	if aA&-4294967296 != -523986010112 {
		goto g
	}
h:
	o = 0
	m.StepsLeft = b - 1
	aD = Fn10933(m, l0, l1, 4, 25528072, 25528064)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		d = o
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int64)(unsafe.Add(a, uint32(R+24)))
	S = 16
	v = *(*int32)(unsafe.Add(a, uint32(R+S)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aE&S == 0 {
		goto i
	}
	n = v
j:
	w = 0
	aF = m.G0
	U = 16
	i = aF - U
	m.G0 = i
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if V&U == w {
		goto k
	}
	j = n
	p = V
l:
	if p&1024 == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	W = q + 1
	m.StepsLeft = b - 1
	X = Fn1061(m, W)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto n
	}
	r = X
	Z = p
o:
	if q != 0 {
		goto p
	}
q:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(r+q))) = uint8(aN)
	e = r
b:
	m.G0 = i + 16
	if e == 0 {
		d = o
		goto a
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	if base.B2i32(A == ab)|base.B2i32(A != ac) != 0 {
		E = A
		F = ac
		goto d
	}
	B = e + 1
	C = 8522473
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if s == 0 {
		E = s
		F = D
		goto d
	}
	ad = 1
	if s == D {
		B = B + ad
		C = C + ad
		goto r
	}
	E = s
	F = D
d:
	if E-F != 0 {
		goto s
	}
	ae = 8637602
t:
	af = base.I32_wrap_i64(u)
	aO = base.B2i32(u&-4294967296 == -523986010112)
	if u&-4294967296 == -523986010112 {
		goto u
	}
	G = af & 3
v:
	if G == 2 {
		goto w
	}
	ag = base.B2i32(G == 1)
x:
	ah = 2
	if u&-4294967296 == -523986010112 {
		goto y
	}
	H = int32(uint32(af)>>(uint(ah)%32)) & 3
z:
	if H == 2 {
		goto A
	}
	ai = base.B2i32(H == 1)
B:
	m.StepsLeft = b - 1
	aP = Fn10790(m, ae, ag, ai, l+12)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 0 < aQ {
		goto C
	}
	m.StepsLeft = b - 1
	k = Fn909(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aR+32))) = base.I64_extend_i32_u(k)
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = aS & -1048576
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aT != 0 {
		d = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	aU = 48
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	aW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32(int32(24))))
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if uint32(aX) < uint32(ak) {
		d = k
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = *(*int32)(unsafe.Add(a, uint32(al)+968))
	if aY != 0 {
		d = k
		goto a
	}
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	an = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if an == -1 {
		goto D
	}
	I = an
E:
	if uint32(am) < uint32(I) {
		d = k
		goto a
	}
	g = al + 832
	aZ = 5
	a0 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(a0+172)))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+112))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+968))
	if a2 != 0 {
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2349)) = uint16(ao)
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2348)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(g)+2351)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(g)+2340)) = base.I64_extend_i32_u(am) | base.I64_extend_i32_u(I)<<32
	if a3 == ap {
		goto F
	}
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2316)) = uint8(bk)
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bl != 99 {
		goto c
	}
G:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+3196)), uint32(aZ))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(bm)+68))
	bn = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(P)+1260)), base.Ui32(int32(2))))
	bo = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+1276)), uint32(bo))
	m.StepsLeft = b - 1
	Fn7353(m, P)
	a = m.M
	b = m.StepsLeft
c:
	d = k
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return d
g:
	Q = base.I32_wrap_i64(aA)
	if Q != 0 {
		d = Q
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	T = Fn5955(m, v, l0)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		d = o
		goto a
	}
	n = T
	goto j
k:
	m.StepsLeft = b - 1
	x = Fn5955(m, n, l0)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		e = w
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	j = x
	p = aG
	goto l
m:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if p&64 != 0 {
		goto H
	}
	y = aH
I:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y + aI<<1
	m.StepsLeft = b - 1
	Fn6423(m, i+12, l0, i+4)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = aJ
	goto b
H:
	y = j + 8
	goto I
n:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = 0
	m.StepsLeft = b - 1
	Y = Fn5610(m, aK, z, W, z, l0)
	a = m.M
	b = m.StepsLeft
	if Y == z {
		e = w
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	r = Y
	Z = aL
	goto o
p:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Z&64 != 0 {
		goto J
	}
	aa = aM
K:
	base.MemoryCopy(m, r, aa, q)
	goto q
J:
	aa = j + 8
	goto K
s:
	ae = e
	goto t
u:
	G = 0
	goto v
w:
	ag = 2
	goto x
y:
	H = 0
	goto z
A:
	ai = ah
	goto B
C:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	d = o
	goto a
D:
	I = ak
	goto E
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	if K != J {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+112))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+968))
	if a6&-2 == 2 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+112))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+3668)) = uint8(aq)
	t = *(*int32)(unsafe.Add(a, uint32(K)+112))
	a8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+4020)), base.Ui32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+944))
	if ar == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+940))
	as = ar << 2
	N = as - 4
	at = 28
	if N&at != at {
		goto L
	}
	ay = L
M:
	if uint32(N) < 28 {
		goto f
	}
	c = ay
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+2316)) = uint8(h)
	bb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*uint8)(unsafe.Add(a, uint32(bb)+2316)) = uint8(h)
	bc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*uint8)(unsafe.Add(a, uint32(bc)+2316)) = uint8(h)
	bd = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*uint8)(unsafe.Add(a, uint32(bd)+2316)) = uint8(h)
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*uint8)(unsafe.Add(a, uint32(be)+2316)) = uint8(h)
	bf = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*uint8)(unsafe.Add(a, uint32(bf)+2316)) = uint8(h)
	bg = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*uint8)(unsafe.Add(a, uint32(bg)+2316)) = uint8(h)
	bh = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(bh)+2316)) = uint8(h)
	az = c + 32
	if az != L+as {
		c = az
		goto N
	}
f:
	bi = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+4020)), base.Ui32(int32(1))))
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bj == 99 {
		goto G
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
L:
	O = L
	au = 0 - (int32(uint32(N)>>2)+1)&7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+2316)) = uint8(av)
	aw = O + 4
	ax = au + av
	if ax != 0 {
		O = aw
		au = ax
		goto O
	}
	ay = aw
	goto M
}
func Fn7688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var x, k, b, y, l, z, A, n, o, h, B, C, D, E, p, q int32
	var F, G, H, I, J, K, L, N, O, P, Q, c, R, S, T, U int32
	var V, W, X, Y, r, Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, e, i, t, u, am, an int32
	var ao, v, w, j, ap, f, g int64
	x = m.G0
	k = 48
	b = x - k
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	l = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	n = b + 44
	o = b + 24
	h = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	p = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if p != 0 {
		goto f
	}
g:
	m.StepsLeft = d - 1
	F = Fn6978(m, l0, l1, o, n, h)
	a = m.M
	d = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if F != 0 {
		goto b
	}
c:
	u = 0
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	m.G0 = b + 48
	m.StepsLeft = d
	return u
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	u = 1
	goto h
b:
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = v & -4294967296
	if w == -523986010112 {
		goto i
	}
	if w == -489626271744 {
		goto j
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	j = *(*int64)(unsafe.Add(a, uint32(h)))
	if j&-4294967296 == -498216206336 {
		goto k
	}
	f = j
l:
	g = f & -4294967296
	if g != -541165879296 {
		goto m
	}
	m.StepsLeft = d - 1
	V = Fn1778(m, l0, base.I32_wrap_i64(f), 0)
	a = m.M
	d = m.StepsLeft
	e = V
a:
	m.G0 = c + 16
	i = e
n:
	if i != 0 {
		t = i
		goto d
	}
	goto c
o:
	m.StepsLeft = d - 1
	K = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, o, n, h)
	a = m.M
	d = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if K == 0 {
		goto c
	}
	goto b
f:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != 0 {
		goto o
	}
	goto g
i:
	t = 0
	goto d
j:
	i = base.I32_wrap_i64(v)
	goto n
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[111])))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+1300))
	e = al
	goto a
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	e = 0
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	m.StepsLeft = d - 1
	S = Fn6869(m, l0, 3, c+8)
	a = m.M
	d = m.StepsLeft
	if S == 0 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	f = ap
	goto l
r:
	if uint64(f) <= 18446743528248705023 {
		goto s
	}
	if g <= -493921239041 {
		goto t
	}
	if g != -493921239040 {
		goto u
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	m.StepsLeft = d - 1
	ab = Fn5390(m, l0, c+8, 10)
	a = m.M
	d = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	e = ab
	goto a
m:
	if g != -489626271744 {
		goto r
	}
	e = base.I32_wrap_i64(f)
	goto a
s:
	m.StepsLeft = d - 1
	W = Fn1790(m, l0, base.F64_reinterpret_i64(f), 10)
	a = m.M
	d = m.StepsLeft
	e = W
	goto a
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[111])))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+2112))
	e = ag
	goto a
t:
	if g == -532575944704 {
		goto p
	}
	if g != -515396075520 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[111])))
	if base.I32_wrap_i64(f) != 0 {
		goto v
	}
	r = 544
w:
	Z = *(*int32)(unsafe.Add(a, uint32(Y+r)))
	e = Z
	goto a
v:
	r = 1876
	goto w
u:
	if g != -485331304448 {
		goto e
	}
	s = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 634, s)
	a = m.M
	d = m.StepsLeft
	e = s
	goto a
}
func Fn7782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, j, W, X, e, Y, d, w, p, C, D, Z, aa, ab, ac int32
	var E, x, ad, k, y, ae, F, G, H, z, af, ag, ah, f, I, g int32
	var J, q, K, r, L, s, ai, h, N, A, aj, t, B, O, P, Q int32
	var ak, al, R, am, an, ao, ap, aq, ar, as, at, au, av, S, l, aw int32
	var ax, T, ay, az, n, aA, U, aB, aC, o int32
	var aD, aE, u, v int64
	var i float64
	V = m.G0
	c = V - 48
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(j-5) < 11 {
		goto f
	}
	switch j {
	case 0:
		goto h
	case 1, 3:
		goto f
	case 2, 4:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return o
f:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_extend8_s(j)<<2)+uint32(_consts[166])))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(W)+4)))
	if aD<<32 == 4294967296 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae < 1873 {
		goto k
	}
	F = 13
l:
	if j == 13 {
		goto m
	}
	G = j
n:
	H = 2
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_extend8_s(G)<<(uint(H)%32))+uint32(_consts[167])))
	af = *(*int32)(unsafe.Add(a, uint32(z<<(uint(H)%32))+uint32(_consts[168])))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[169]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[170]))))
	m.StepsLeft = b - 1
	f = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	o = 1
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	o = 1
	goto b
j:
	X = m.G0
	e = X - 48
	m.G0 = e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch Y {
	case 0:
		goto p
	case 1:
		d = 2
		goto a
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
E:
	o = y
	goto b
c:
	m.G0 = e + 48
	goto E
a:
	m.StepsLeft = b - 1
	w = Fn352(m, d)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = p >> 31
	if 300001 <= uint32(p^C-C) {
		goto F
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, e+16, p, aa, ab, w)
	a = m.M
	b = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if ac == 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if x == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	ad = Fn360(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(ad) | -541165879296
	m.StepsLeft = b - 1
	Fn358(m, x)
	a = m.M
	b = m.StepsLeft
	k = 1
d:
	if w == 0 {
		y = k
		goto c
	}
	m.StepsLeft = b - 1
	Fn353(m, w)
	a = m.M
	b = m.StepsLeft
	y = k
	goto c
q:
	d = 10
	goto a
D:
	d = 17
	goto a
C:
	d = 16
	goto a
B:
	d = 3
	goto a
A:
	d = 15
	goto a
z:
	d = 14
	goto a
y:
	d = 12
	goto a
x:
	d = 7
	goto a
w:
	d = 11
	goto a
v:
	d = 1
	goto a
u:
	d = 6
	goto a
t:
	d = 5
	goto a
s:
	d = 9
	goto a
r:
	d = 8
	goto a
p:
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aE | -541165879296
	y = 1
	goto c
F:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	D = 0
	m.StepsLeft = b - 1
	Z = Fn1788(m, e+16, base.F64_convert_i32_s(p), D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464644
	m.StepsLeft = b - 1
	Fn1069(m, l0, 746, e)
	a = m.M
	b = m.StepsLeft
	k = D
	goto d
G:
	E = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 752, E)
	a = m.M
	b = m.StepsLeft
	k = E
	goto d
H:
	k = 0
	goto d
k:
	F = 7
	goto l
m:
	G = F
	goto n
I:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = q >> 31
	if 300001 <= uint32(q^K-K) {
		goto J
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, c+16, q, at, au, g)
	a = m.M
	b = m.StepsLeft
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if av == 0 {
		goto K
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	aw = Fn11149(m, l, 20)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(aw) | -541165879296
	ax = *(*int32)(unsafe.Add(a, uint32(l)+16))
	T = 1
	ay = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ax))), base.Ui32(T)))
	if ay == T {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	n = 1
e:
	if g == 0 {
		o = n
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	U = 1
	aB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aA))), base.Ui32(U)))
	if aB == U {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	o = n
	goto b
Q:
	J = 4
	m.StepsLeft = b - 1
	Fn193(m, J, J)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = af
	I = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	m.StepsLeft = b - 1
	g = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if g == I {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	goto I
J:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	r = 0
	L = 16
	s = c + L
	i = base.F64_convert_i32_s(q)
	ai = m.G0
	h = ai - L
	m.G0 = h
	if base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == r)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == r)|base.F64_ne(i, base.F64_trunc(i))) == r {
		goto R
	}
	an = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if an&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ao = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, _consts[116])) = 6
	*(*int64)(unsafe.Add(a, _consts[117])) = 94489280506
	ap = 101
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(ap)
	*(*int32)(unsafe.Add(a, _consts[119])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[120])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[121])) = 9
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	m.StepsLeft = b - 1
	Fn10886(m, i, h+4)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+ar))) = uint8(as)
S:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c, 1)
	a = m.M
	b = m.StepsLeft
	n = r
	goto e
R:
	N = c + 47
	A = base.I32_trunc_sat_f64_s(i)
	if 0 <= A {
		goto T
	}
	aj = 45
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aj)
	t = 0 - A
	B = c + 17
U:
	O = N - B
	if O <= 9 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	al = Fn622(m, B, t)
	a = m.M
	b = m.StepsLeft
	R = al
X:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(am)
	goto S
T:
	t = A
	B = s
	goto U
V:
	P = 1
	Q = int32(uint32((32-base.I32_clz(t|P))*1233) >> 12)
	ak = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[113])))
	if O < Q-base.B2i32(uint32(t) < uint32(ak))+P {
		R = N
		goto X
	}
	goto W
K:
	S = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, S, 1)
	a = m.M
	b = m.StepsLeft
	n = S
	goto e
L:
	n = 0
	goto e
M:
	az = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	Fn349(m, az)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn349(m, aC)
	a = m.M
	b = m.StepsLeft
	goto P
}
func Fn7806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, i, j, k, t, u, l, n, o, p, b, v, c, q, d int32
	var r, e, s, f int32
	switch l1 {
	case 0, 1, 7, 13, 15:
		goto c
	case 2, 4:
		goto d
	case 3, 5, 6:
		goto e
	case 8:
		goto f
	case 9:
		goto g
	case 10, 11:
		goto h
	case 12:
		goto b
	case 14:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 128849018909
	return
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 128849018910
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 128849018909
	return
i:
	s = 13
	if s < l2 {
		goto j
	}
	f = l2
k:
	if f <= 6 {
		goto l
	}
	if uint32(f) <= 11 {
		goto a
	}
	goto b
h:
	r = 13
	if r < l2 {
		goto m
	}
	e = l2
n:
	if e&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 29
	if e <= 11 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 30
	return
g:
	q = 13
	if q < l2 {
		goto p
	}
	d = l2
q:
	if d == 1 {
		goto r
	}
	if d <= 6 {
		goto s
	}
	goto a
f:
	b = 13
	v = base.B2i32(b < l2)
	if b < l2 {
		goto t
	}
	c = l2
u:
	if c&-2 == 2 {
		goto b
	}
	if v|c&1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 124554051613
	return
e:
	o = 13
	if o < l2 {
		goto v
	}
	p = l2
w:
	if p <= 12 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 25769803781
	return
c:
	g = 31
	h = 13
	if h < l2 {
		goto x
	}
	i = l2
y:
	j = i - 2
	if uint32(j) <= 9 {
		goto z
	}
	l = g
	n = g
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	return
x:
	i = l2 - h
	goto y
z:
	k = j << 2
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	u = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	l = u
	n = t
	goto A
v:
	p = l2 - o
	goto w
t:
	c = l2 - b
	goto u
p:
	d = l2 - q
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 133143986206
	return
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 133143986207
	return
m:
	e = l2 - r
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 29
	return
j:
	f = l2 - s
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 133143986207
	return
}
func Fn7814(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aV, c, w, K, aW, L, x, aX, l, n, aY, g, N, y, aZ, o int32
	var z, O, P, Q, a0, a1, R, a2, a3, a4, a5, a6, a7, a8, A, S int32
	var a9, T, U, e, V, W, ba, X, b, bb, bc, Y, B, bd, be, bf int32
	var Z, bg, bh, C, bi, aa, ab, ac, ad, bj, bk, D, bl, ae, af, ag int32
	var ah, bm, bn, E, bo, ai, aj, ak, F, bp, al, am, an, ao, bq, br int32
	var p, bs, ap, aq, ar, bt, as, at, au, av, bu, bv, G, bw, aw, ax int32
	var ay, q, bx, az, aA, aB, by, aC, aD, aE, aF, bz, bA, k, bB, aG int32
	var aH, aI, bC, aJ, aK, aL, bD, aM, aN, aO, aP, bE, bF, f, r, s int32
	var bG, h, aQ, H, bH, t, I, aR, aS, aT, bI, bJ, aU, bK, bL, bM int32
	var bN, bO, bP, bQ, J int32
	var u, v int64
	var i, j float64
	aV = m.G0
	c = aV - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 12 <= uint32(w-1) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = base.I32_rem_s(S, int32(100))
	if a9 != 0 {
		goto g
	}
	T = 15
h:
	if T&S != 0 {
		goto i
	}
	U = 25534637
j:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(w+U))))
	if base.B2i32(0 < A)&base.B2i32(A <= e) != 0 {
		J = 1
		goto b
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	W = c + 80
	ba = 49
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ba)
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c+81))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	b = c - -64
	if uint32(e) <= 999999 {
		goto k
	}
	if uint32(e) <= 99999999 {
		goto l
	}
	G = base.I32_div_u_s(e, int32(100000000))
	if uint32(e) <= 999999999 {
		goto m
	}
	k = 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(G<<(uint(k)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bB)
	aG = e - G*100000000
	aH = 1000000
	aI = base.I32_div_u_s(aG, aH)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<(uint(k)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bC)
	aJ = aG - aI*aH
	aK = 10000
	aL = base.I32_div_u_s(aJ, aK)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<(uint(k)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bD)
	aM = aJ - aL*aK
	aN = 65535
	aO = 100
	aP = base.I32_div_u_s(aM&aN, aO)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<(uint(k)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bE)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32((aM-aP*aO)&aN<<(uint(k)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bF)
	f = b + 10
a:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(r)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	s = c + 32
	j = base.F64_convert_i32_s(A)
	bG = m.G0
	h = bG - 16
	m.G0 = h
	if base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == r)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807))|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == r)|base.F64_ne(j, base.F64_trunc(j))) == r {
		goto n
	}
	bL = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bL&1 != 0 {
		goto c
	}
	m.StepsLeft = d - 1
	bM = Fn894(m, 25959620)
	a = m.M
	d = m.StepsLeft
	if bM == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[116])) = 6
	*(*int64)(unsafe.Add(a, _consts[117])) = 94489280506
	bN = 101
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(bN)
	*(*int32)(unsafe.Add(a, _consts[119])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[120])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[121])) = 9
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	m.StepsLeft = d - 1
	Fn895(m, 25959620)
	a = m.M
	d = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	m.StepsLeft = d - 1
	Fn10886(m, j, h+4)
	a = m.M
	d = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(bO+bP))) = uint8(bQ)
o:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	m.StepsLeft = d - 1
	Fn11038(m, l0, 754, c, 1)
	a = m.M
	d = m.StepsLeft
	J = V
b:
	m.G0 = c + 96
	m.StepsLeft = d
	return J
f:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	K = c + 80
	aW = 49
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aW)
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c+81))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	x = c - -64
	aX = int32(*(*uint16)(unsafe.Add(a, _consts[173])))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aX)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(x+2))) = uint8(l)
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	n = c + 32
	i = base.F64_convert_i32_s(w)
	aY = m.G0
	g = aY - 16
	m.G0 = g
	if base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == l)|base.F64_ne(i, base.F64_trunc(i))) == l {
		goto p
	}
	a3 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if a3&1 != 0 {
		goto d
	}
	m.StepsLeft = d - 1
	a4 = Fn894(m, 25959620)
	a = m.M
	d = m.StepsLeft
	if a4 == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[116])) = 6
	*(*int64)(unsafe.Add(a, _consts[117])) = 94489280506
	a5 = 101
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(a5)
	*(*int32)(unsafe.Add(a, _consts[119])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[120])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[121])) = 9
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	m.StepsLeft = d - 1
	Fn895(m, 25959620)
	a = m.M
	d = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	m.StepsLeft = d - 1
	Fn10886(m, i, g+4)
	a = m.M
	d = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+a7))) = uint8(a8)
q:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	m.StepsLeft = d - 1
	Fn11038(m, l0, 754, c+16, 1)
	a = m.M
	d = m.StepsLeft
	J = 0
	goto b
p:
	N = c + 63
	y = base.I32_trunc_sat_f64_s(i)
	if 0 <= y {
		goto r
	}
	aZ = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aZ)
	o = 0 - y
	z = c + 33
s:
	O = N - z
	if O <= 9 {
		goto t
	}
u:
	m.StepsLeft = d - 1
	a1 = Fn622(m, z, o)
	a = m.M
	d = m.StepsLeft
	R = a1
v:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(a2)
	goto q
r:
	o = y
	z = n
	goto s
t:
	P = 1
	Q = int32(uint32((32-base.I32_clz(o|P))*1233) >> 12)
	a0 = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[113])))
	if O < Q-base.B2i32(uint32(o) < uint32(a0))+P {
		R = N
		goto v
	}
	goto u
g:
	T = 3
	goto h
i:
	U = 25534624
	goto j
k:
	if uint32(e) <= 9999 {
		goto w
	}
	C = base.I32_div_u_s(e, int32(10000))
	if uint32(e) <= 99999 {
		goto x
	}
	D = 1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(D)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bl)
	ae = e - C*10000
	af = 65535
	ag = 100
	ah = base.I32_div_u_s(ae&af, ag)
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<(uint(D)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bm)
	bn = int32(*(*uint16)(unsafe.Add(a, uint32((ae-ah*ag)&af<<(uint(D)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bn)
	f = b + 6
	goto a
w:
	if uint32(e) <= 99 {
		goto y
	}
	Y = e & 65535
	B = base.I32_div_u_s(Y, int32(100))
	if uint32(e) <= 999 {
		goto z
	}
	Z = 1
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(Z)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bg)
	bh = int32(*(*uint16)(unsafe.Add(a, uint32((e-B*100)&65535<<(uint(Z)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bh)
	f = b + 4
	goto a
y:
	if !(uint32(e) <= 9) {
		bc = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[174]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bc)
		f = b + 2
		goto a
	}
	bb = e | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bb)
	f = b + 1
	goto a
z:
	bd = B | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bd)
	be = base.I32_rem_u_s(Y, int32(100))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bf)
	f = b + 3
	goto a
x:
	bi = C | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bi)
	aa = base.I32_rem_u_s(e, int32(10000))
	ab = 100
	ac = base.I32_div_u_s(aa, ab)
	ad = 1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(ad)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bj)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32((aa-ac*ab)&65535<<(uint(ad)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bk)
	f = b + 5
	goto a
l:
	E = base.I32_div_u_s(e, int32(1000000))
	if !(uint32(e) <= 9999999) {
		p = 1
		bs = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(p)%32))+uint32(_consts[174]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bs)
		ap = e - E*1000000
		aq = 10000
		ar = base.I32_div_u_s(ap, aq)
		bt = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<(uint(p)%32))+uint32(_consts[174]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bt)
		as = ap - ar*aq
		at = 65535
		au = 100
		av = base.I32_div_u_s(as&at, au)
		bu = int32(*(*uint16)(unsafe.Add(a, uint32(av<<(uint(p)%32))+uint32(_consts[174]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bu)
		bv = int32(*(*uint16)(unsafe.Add(a, uint32((as-av*au)&at<<(uint(p)%32))+uint32(_consts[174]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bv)
		f = b + 8
		goto a
	}
	bo = E + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bo)
	ai = base.I32_rem_u_s(e, int32(1000000))
	aj = 10000
	ak = base.I32_div_u_s(ai, aj)
	F = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<(uint(F)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bp)
	al = ai - ak*aj
	am = 65535
	an = 100
	ao = base.I32_div_u_s(al&am, an)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<(uint(F)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bq)
	br = int32(*(*uint16)(unsafe.Add(a, uint32((al-ao*an)&am<<(uint(F)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(br)
	f = b + 7
	goto a
m:
	bw = G | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bw)
	aw = base.I32_rem_u_s(e, int32(100000000))
	ax = 1000000
	ay = base.I32_div_u_s(aw, ax)
	q = 1
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<(uint(q)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bx)
	az = aw - ay*ax
	aA = 10000
	aB = base.I32_div_u_s(az, aA)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<(uint(q)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(by)
	aC = az - aB*aA
	aD = 65535
	aE = 100
	aF = base.I32_div_u_s(aC&aD, aE)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<(uint(q)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bz)
	bA = int32(*(*uint16)(unsafe.Add(a, uint32((aC-aF*aE)&aD<<(uint(q)%32))+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(bA)
	f = b + 9
	goto a
n:
	aQ = c + 63
	H = base.I32_trunc_sat_f64_s(j)
	if 0 <= H {
		goto A
	}
	bH = 45
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bH)
	t = 0 - H
	I = c + 33
B:
	aR = aQ - I
	if aR <= 9 {
		goto C
	}
e:
	m.StepsLeft = d - 1
	bJ = Fn622(m, I, t)
	a = m.M
	d = m.StepsLeft
	aU = bJ
D:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bK)
	goto o
A:
	t = H
	I = s
	goto B
C:
	aS = 1
	aT = int32(uint32((32-base.I32_clz(t|aS))*1233) >> 12)
	bI = *(*int32)(unsafe.Add(a, uint32(aT<<2)+uint32(_consts[113])))
	if aR < aT-base.B2i32(uint32(t) < uint32(bI))+aS {
		aU = aQ
		goto D
	}
	goto e
	goto e
}
func Fn7876(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, q, b, C, c, e, D int32
	var f, g, h, i, j, k, l, n, o, p int64
	var r, s, t, u, v, w, x, y, z, A float64
	B = m.G0
	q = 80
	b = B - q
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(C-8)))
	f = *(*int64)(unsafe.Add(a, uint32(c+16)))
	g = *(*int64)(unsafe.Add(a, uint32(c+24)))
	h = *(*int64)(unsafe.Add(a, uint32(c+32)))
	i = *(*int64)(unsafe.Add(a, uint32(c+40)))
	j = *(*int64)(unsafe.Add(a, uint32(c+48)))
	k = *(*int64)(unsafe.Add(a, uint32(c+56)))
	l = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	n = *(*int64)(unsafe.Add(a, uint32(c+72)))
	o = *(*int64)(unsafe.Add(a, uint32(c+q)))
	p = *(*int64)(unsafe.Add(a, uint32(c+88)))
	if uint64(p) < 18446743528248705024 {
		r = base.F64_reinterpret_i64(p)
	} else {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(p))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = base.F64_abs(r)
	if uint64(o) < 18446743528248705024 {
		s = base.F64_reinterpret_i64(o)
	} else {
		s = base.F64_convert_i32_s(base.I32_wrap_i64(o))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_abs(s)
	if uint64(n) < 18446743528248705024 {
		t = base.F64_reinterpret_i64(n)
	} else {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(n))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_abs(t)
	if uint64(l) < 18446743528248705024 {
		u = base.F64_reinterpret_i64(l)
	} else {
		u = base.F64_convert_i32_s(base.I32_wrap_i64(l))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_abs(u)
	if uint64(k) < 18446743528248705024 {
		v = base.F64_reinterpret_i64(k)
	} else {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(k))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_abs(v)
	if uint64(j) < 18446743528248705024 {
		w = base.F64_reinterpret_i64(j)
	} else {
		w = base.F64_convert_i32_s(base.I32_wrap_i64(j))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_abs(w)
	if uint64(i) < 18446743528248705024 {
		x = base.F64_reinterpret_i64(i)
	} else {
		x = base.F64_convert_i32_s(base.I32_wrap_i64(i))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_abs(x)
	if uint64(h) < 18446743528248705024 {
		y = base.F64_reinterpret_i64(h)
	} else {
		y = base.F64_convert_i32_s(base.I32_wrap_i64(h))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_abs(y)
	if uint64(g) < 18446743528248705024 {
		z = base.F64_reinterpret_i64(g)
	} else {
		z = base.F64_convert_i32_s(base.I32_wrap_i64(g))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_abs(z)
	if uint64(f) < 18446743528248705024 {
		A = base.F64_reinterpret_i64(f)
	} else {
		A = base.F64_convert_i32_s(base.I32_wrap_i64(f))
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_abs(A)
	m.StepsLeft = d - 1
	e = Fn7832(m, l0, b)
	a = m.M
	d = m.StepsLeft
	if e != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(D-16))) = base.I64_extend_i32_u(e) | -498216206336
	} else {
	}
	m.G0 = b + 80
	m.StepsLeft = d
	return base.B2i32(e != 0)
}
func Fn7960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, l, i, Q, R, S, T, w, n, U, d, V, g, j, o int32
	var x, y, z, W, X, Y, Z, aa, ab, A, ac, B, p, ad, h, ae int32
	var af, ag, k, q, ah, ai, aj, ak, al, C, am, e, an, D, E, ao int32
	var ap, F, r, G, aq, H, ar, as, at, au, f, I, J, s int32
	var t, av, u, aw, ax, ay, az, aA, aB, aC, K, L, aD, N, v int64
	var O float64
	P = m.G0
	c = P - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	l = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto f
	}
	i = base.I32_wrap_i64(t)
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 25536320 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if ak&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	al = Fn5044(m, l0, 4263, 4266, c+8)
	a = m.M
	b = m.StepsLeft
	s = al
g:
	m.G0 = c + 80
	m.StepsLeft = b
	return s
f:
	C = c + 8
	am = m.G0
	e = am - 32
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	D = an - 16
	N = *(*int64)(unsafe.Add(a, uint32(D)))
	if N&-4294967296 == -498216206336 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, D, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = e + 32
	s = 0
	goto g
j:
	av = *(*int64)(unsafe.Add(a, uint32(i+24)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + w | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0 + w
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T
	n = *(*int32)(unsafe.Add(a, uint32(i+16)))
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n & 255
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n >> 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = int32(uint32(n)>>8) & 15
	if l1 == 0 {
		goto e
	}
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	if aw<<32 == -523986010112 {
		goto e
	}
	m.StepsLeft = b - 1
	U = Fn8035(m, l0, l, 8637704, c+32)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto e
	}
	q = 0
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	s = q
	goto g
e:
	d = c + 20
	V = m.G0
	g = V - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(j+271820) < 547580 {
		goto a
	}
	if j < 0 {
		goto m
	}
	if j != 275760 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A == 9 {
		goto n
	}
	if A < 10 {
		goto a
	}
c:
	B = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 755, B)
	a = m.M
	b = m.StepsLeft
	k = B
i:
	m.G0 = g + 16
	if k == 0 {
		q = 0
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(k) | -498216206336
	q = 1
	goto h
a:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	ad = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	h = Fn6851(m, l0, 25540488, 8637760, g)
	a = m.M
	b = m.StepsLeft
	if h == p {
		k = p
		goto i
	}
	ax = int64(*(*int32)(unsafe.Add(a, uint32(d)+32)))
	ay = int64(*(*int32)(unsafe.Add(a, uint32(d)+28)))
	az = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	aA = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = base.I64_extend_i32_u(ae|(af<<8|ag<<12)) | -541165879296
	K = ax | (aB<<36 | aC<<42 | aA<<30 | az<<20 | ay<<10)
	O = base.F64_reinterpret_i64(K)
	if base.F64_ne(O, O) != 0 {
		goto o
	}
	L = K
p:
	*(*int64)(unsafe.Add(a, uint32(h+24))) = L
	aD = *(*int64)(unsafe.Add(a, uint32(c+72)))
	*(*int64)(unsafe.Add(a, uint32(h+32))) = aD
	k = h
	goto i
m:
	if j != -271821 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(o == 4)&base.B2i32(x == 19) == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ab != 0 {
		goto a
	}
	goto c
q:
	y = 4
	if o == y {
		goto r
	}
	z = base.B2i32(y < o)
s:
	if z != 0 {
		goto a
	}
	goto c
r:
	z = base.B2i32(19 < x)
	goto s
n:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 14 <= ac {
		goto c
	}
	goto a
o:
	L = 9221120237041090560
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	G = Fn5683(m, l0, E, e+28)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto u
	}
v:
	I = *(*int32)(unsafe.Add(a, uint32(e)+28))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	if I == J {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto d
k:
	E = base.I32_wrap_i64(N)
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	F = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(F == 25515568)|base.B2i32(F == 25515592) != 0 {
		goto t
	}
	goto l
u:
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	v = *(*int64)(unsafe.Add(a, uint32(aq-8)))
	if 18446743528248705024 <= uint64(v) {
		goto w
	}
	H = 0
x:
	switch H {
	case 0, 2:
		f = 8463970
		goto b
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
	*(*int32)(unsafe.Add(a, _consts[112])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto v
A:
	f = 8477382
	goto b
B:
	f = 8534366
	goto b
C:
	ar = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v))))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	f = au
	goto b
D:
	f = 8411591
	goto b
F:
	f = 8479425
	goto b
E:
	f = 8493787
	goto b
y:
	f = 8480040
	goto b
z:
	f = 8529440
	goto b
w:
	H = base.I32_wrap_i64(int64(uint64(v)>>32)) & 15
	goto x
}
func Fn7970(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, r, k, s, e, t, u, v, l, w, i, d, f, n, j int32
	var x, g, o, y, p, h, z, A int32
	var B int64
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 8
	s = *(*int32)(unsafe.Add(a, uint32(r-k)))
	e = *(*int32)(unsafe.Add(a, uint32(s+16)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + k | 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v != 0 {
		goto d
	}
	l = 8637704
e:
	m.StepsLeft = c - 1
	w = Fn7778(m, l0, l, b+24)
	a = m.M
	c = m.StepsLeft
	if w == 0 {
		h = 0
		goto c
	}
	i = e & 255
	d = int32(uint32(e)>>8) & 15
	f = e >> 12
	if uint32(f+271820) < 547580 {
		goto a
	}
	if f < 0 {
		goto f
	}
	if f != 275760 {
		goto b
	}
	if d == 9 {
		goto g
	}
	n = base.B2i32(uint32(d) < 10)
h:
	if n != 0 {
		goto a
	}
b:
	p = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 753, p, 1)
	a = m.M
	c = m.StepsLeft
	h = p
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	m.G0 = b + 48
	m.StepsLeft = c
	return h
d:
	l = u
	goto e
a:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	x = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	m.StepsLeft = c - 1
	g = Fn6851(m, l0, 25536320, 8637760, b+32)
	a = m.M
	c = m.StepsLeft
	if g == j {
		h = j
		goto c
	}
	o = 16
	*(*int64)(unsafe.Add(a, uint32(g+o))) = base.I64_extend_i32_u(e&-4096|d<<8|i) | -541165879296
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g+24))) = B
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(y-o))) = base.I64_extend_i32_u(g) | -498216206336
	h = 1
	goto c
g:
	if 14 <= uint32(i) {
		goto b
	}
	goto a
i:
	if uint32(i) <= 18 {
		goto b
	}
	goto a
f:
	if f != -271821 {
		goto b
	}
	if d == 4 {
		goto i
	}
	n = base.B2i32(3 < uint32(d))
	goto h
}
func Fn8027(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	F := m.M
	var x, y, z, h, A, c, a, d, b, B, i, j, k, l, C, n int64
	var o, p, q, e, f, r, s, t, u, v, w, D, E, g int64
	switch l2 {
	case 0:
		goto b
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
		goto h
	case 7:
		goto i
	case 8:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(F, _consts[112])) = 8602373
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return g
b:
	D = base.I64_rem_s(l0, l1)
	E = base.I64_div_s(l0, l1)
	g = base.I64_extend_i32_u(base.B2i32(0 < D)) + E
	goto a
j:
	if l0 <= 0 {
		goto k
	}
	e = 1
l:
	f = base.I64_div_s(l0, l1)
	r = l0 - f*l1
	s = r >> 63
	t = (r ^ s - s) << 1
	if uint64(l1) < uint64(t) {
		goto m
	}
	u = 0
n:
	if l1 == t {
		goto o
	}
	v = 0
p:
	if base.I32_wrap_i64(f)&1 != 0 {
		goto q
	}
	w = 0
r:
	return u + f + w
i:
	C = base.I64_div_s(l0, l1)
	if l0 <= 0 {
		goto s
	}
	n = 1
t:
	o = base.I64_rem_s(l0, l1)
	p = o >> 63
	if uint64(l1) < uint64((o^p-p)<<1) {
		goto u
	}
	q = 0
v:
	return C + q
h:
	B = base.I64_div_s(l0, l1)
	if l0 <= 0 {
		goto w
	}
	i = 1
x:
	j = base.I64_rem_s(l0, l1)
	k = j >> 63
	if uint64(l1) <= uint64((j^k-k)<<1) {
		goto y
	}
	l = 0
z:
	return B + l
g:
	d = base.I64_div_s(l0, l1)
	b = base.I64_rem_s(l0, l1)
	if b < 0 {
		goto A
	}
	if b == 0 {
		g = d
		goto a
	}
	return d + base.I64_extend_i32_u(base.B2i32(uint64(l1) < uint64(b<<1)))
f:
	c = base.I64_div_s(l0, l1)
	a = base.I64_rem_s(l0, l1)
	if 0 < a {
		goto B
	}
	if 0 <= a {
		g = c
		goto a
	}
	return c - base.I64_extend_i32_u(base.B2i32(uint64(l1) < uint64(0-a<<1)))
e:
	A = base.I64_div_s(l0, l1)
	return A
d:
	z = base.I64_div_s(l0, l1)
	h = base.I64_rem_s(l0, l1)
	return z + h>>63 + base.I64_extend_i32_u(base.B2i32(0 < h))
c:
	x = base.I64_div_s(l0, l1)
	y = base.I64_rem_s(l0, l1)
	return x + y>>63
B:
	return c + base.I64_extend_i32_u(base.B2i32(uint64(l1) <= uint64(a<<1)))
A:
	return d - base.I64_extend_i32_u(base.B2i32(uint64(l1) <= uint64(0-b<<1)))
w:
	i = -1
	goto x
y:
	l = i
	goto z
s:
	n = -1
	goto t
u:
	q = n
	goto v
k:
	e = -1
	goto l
m:
	u = e
	goto n
o:
	v = e
	goto p
q:
	w = v
	goto r
}
func Fn8057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, k, f, h, q, l, d, r, s, n, e, t, u, v, w, x int32
	var y, o, c, z, A, B, C, D, E, F, G, i, j, g int32
	var H int64
	p = m.G0
	k = 16
	f = p - k
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q&k != 0 {
		d = h
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn5955(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		d = l
		goto d
	}
	g = 0
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch r - 4 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
a:
	m.StepsLeft = b - 1
	j = Fn5450(m, l0, d, 34)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = 8472022
	m.StepsLeft = b - 1
	Fn11038(m, l0, 540, f, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	g = 1
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o&64 != 0 {
		goto h
	}
	c = y
i:
	if o&1024 == 0 {
		goto j
	}
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	if H != 8319678385385468528 {
		goto a
	}
	i = 1
	goto c
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n&64 != 0 {
		goto k
	}
	e = s
l:
	if n&1024 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x != 1954047342 {
		goto a
	}
n:
	i = 0
	goto c
k:
	e = d + 8
	goto l
m:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if t != 110 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if u != 101 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if v != 120 {
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if w == 116 {
		goto n
	}
	goto a
h:
	c = d + 8
	goto i
j:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if z != 112 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if A != 114 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if B != 101 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if C != 118 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if D != 105 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if E != 111 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if F != 117 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if G != 115 {
		goto a
	}
	i = 1
	goto c
g:
	g = 0
	goto b
}
func Fn8094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, d, h, W, X, Y, v, k, w, l, n, o, x, p, Z, aa int32
	var c, q, y, z, A, ab, ac, ad, ae, B, C, af, D, E, ag, ah int32
	var ai, aj, i, ak, F, G, al, H, am, an, ao, g, ap, I, J, K int32
	var aq, ar, as, at, au, L, av, e, aw, N, O, ax, ay, P, r, Q int32
	var az, R, aA, aB, aC, aD, f, S, T, s int32
	var t, j, aE, aF, U, u int64
	V = m.G0
	d = V - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto e
	}
	h = base.I32_wrap_i64(t)
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 25540488 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if at&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	au = Fn5044(m, l0, 4400, 4412, d+4)
	a = m.M
	b = m.StepsLeft
	s = au
f:
	m.G0 = d + 80
	m.StepsLeft = b
	return s
e:
	L = d + 4
	av = m.G0
	e = av - 32
	m.G0 = e
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aw - 16
	U = *(*int64)(unsafe.Add(a, uint32(N)))
	if U&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn6416(m, l0, 1, N, 25355324)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = e + 32
	s = 0
	goto f
h:
	v = 16
	k = *(*int32)(unsafe.Add(a, uint32(h+v)))
	w = 255
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k & w
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k >> 12
	l = 8
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = int32(uint32(k)>>(uint(l)%32)) & 15
	j = *(*int64)(unsafe.Add(a, uint32(h+24)))
	n = base.I32_wrap_i64(j)
	o = 1023
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = n & o
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = int32(uint32(n)>>10) & o
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = int32(uint32(n)>>20) & o
	x = 63
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = base.I32_wrap_i64(int64(uint64(j)>>30)) & x
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = base.I32_wrap_i64(int64(uint64(j)>>36)) & x
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = base.I32_wrap_i64(int64(uint64(j)>>42)) & 31
	p = 32
	aE = *(*int64)(unsafe.Add(a, uint32(h+p)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + v | 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	aa = m.G0
	c = aa - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25954168
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 137438953473
	q = c + p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	y = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 | y
	m.StepsLeft = b - 1
	Fn8295(m, c+l, d+44)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ab == y {
		goto k
	}
	ad = 84
	*(*uint16)(unsafe.Add(a, uint32(A+z<<1))) = uint16(ad)
l:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae + 1
	B = c + 8
	m.StepsLeft = b - 1
	Fn8296(m, B, d+56, w)
	a = m.M
	b = m.StepsLeft
	C = 0
	aF = *(*int64)(unsafe.Add(a, uint32(d+p)))
	m.StepsLeft = b - 1
	af = Fn8299(m, B, aF, 0)
	a = m.M
	b = m.StepsLeft
	if af == C {
		g = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if D == E {
		goto m
	}
	if 1073741823 <= uint32(D-E) {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if am == 1 {
		goto o
	}
	m.StepsLeft = b - 1
	ao = Fn5138(m, c+8, H, 0)
	a = m.M
	b = m.StepsLeft
	g = ao
b:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+112))
	switch ap - 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
d:
	m.G0 = c + 128
	if g != 0 {
		goto r
	}
s:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	s = base.B2i32(g != 0)
	goto f
k:
	ac = 84
	*(*uint8)(unsafe.Add(a, uint32(z+A))) = uint8(ac)
	goto l
m:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[111])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+448))
	g = aj
	goto b
n:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+160))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = ak + F
	G = 0
	m.StepsLeft = b - 1
	Fn1069(m, i, 129, G)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(i)+160))
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = al - F
	g = G
	goto b
o:
	m.StepsLeft = b - 1
	an = Fn5137(m, c+8, H, 0)
	a = m.M
	b = m.StepsLeft
	g = an
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto d
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if J == q {
		goto d
	}
	K = J
	goto g
p:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if I != q {
		K = I
		goto g
	}
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -489626271744
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	Q = Fn5683(m, l0, O, e+28)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto u
	}
v:
	S = *(*int32)(unsafe.Add(a, uint32(e)+28))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T
	if S == T {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	O = base.I32_wrap_i64(U)
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	P = *(*int32)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(P == 25515568)|base.B2i32(P == 25515592) != 0 {
		goto t
	}
	goto j
u:
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	u = *(*int64)(unsafe.Add(a, uint32(az-8)))
	if 18446743528248705024 <= uint64(u) {
		goto w
	}
	R = 0
x:
	switch R {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[112])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto v
A:
	f = 8477382
	goto a
B:
	f = 8534366
	goto a
C:
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	f = aD
	goto a
D:
	f = 8411591
	goto a
F:
	f = 8479425
	goto a
E:
	f = 8493787
	goto a
y:
	f = 8480040
	goto a
z:
	f = 8529440
	goto a
w:
	R = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto x
}
func Fn8241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, k, b, B, e, C, l, D, E, F, n, G, H, o, p, I int32
	var d int32
	var q, r, s, J, K, t, h, u, v, i, w, f, x int64
	var L, j, y, z, g float64
	A = m.G0
	k = 16
	b = A - k
	m.G0 = b
	B = m.G0
	e = B - k
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = c - 1
	l = Fn918(m, C, 1, e+8)
	a = m.M
	c = m.StepsLeft
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	r = 1000000000
	s = base.I64_div_u_s(q, r)
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	J = q - s*r
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(J)
d:
	m.G0 = e + 16
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = base.I32_div_s(E, int32(1000))
	K = *(*int64)(unsafe.Add(a, uint32(b)))
	t = base.I64_extend_i32_s(F) + K*1000000
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+67)))
	if G != 1 {
		goto b
	}
	H = 0
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[176]))))
	if o == H {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n)+64)))
	if uint32(p) <= 255 {
		goto e
	}
	m.StepsLeft = c - 1
	L = m.T0[o].(func(*base.Module, float64, int32, int32) float64)(m, base.F64_convert_i64_s(t), p, l0)
	a = m.M
	c = m.StepsLeft
	j = base.F64_div(L, float64(1000))
	if base.F64_le(base.F64_abs(j), float64(8.64e+15)) == 0 {
		g = math.Float64frombits(uint64(0xffffffffffffffff))
		goto a
	}
	y = float64(0)
	if base.F64_eq(j, y) != 0 {
		g = y
		goto a
	}
	g = base.F64_add(base.F64_trunc(j), float64(0))
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	I = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = c - 1
	d = Fn6851(m, l0, 25536296, 8637760, b)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
g:
	m.G0 = b + 16
	m.StepsLeft = c
	return base.B2i32(d != 0)
c:
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(D+40))) = l
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = base.I64_div_s(t, int64(1000))
	u = h >> 63
	if 8640000000000000 < uint64(h^u-u) {
		goto h
	}
	z = base.F64_convert_i64_s(h)
i:
	g = z
	goto a
h:
	z = math.Float64frombits(uint64(0xffffffffffffffff))
	goto i
f:
	v = base.I64_trunc_sat_f64_s(g)
	i = 1000
	w = base.I64_div_s(v, i)
	f = v - w*i
	*(*float64)(unsafe.Add(a, uint32(d+16))) = base.F64_convert_i64_s(f>>63 + w)
	if f < 0 {
		goto j
	}
	x = f
k:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = x*1000000&4294967232 | -541165879296
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(d) | -498216206336
	goto g
j:
	x = f + i
	goto k
}
func Fn8283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, v, b, w, x, y, z, A, e, B, C, k, l, n, D, o int32
	var p, q, r, E, s, t, h, F, i, G, H, f int32
	var d, I, J, u, j, K int64
	g = 0
	v = m.G0
	b = v - 128
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	m.StepsLeft = c - 1
	x = Fn8284(m, l0, l1, b+88, b+48)
	a = m.M
	c = m.StepsLeft
	if x == g {
		f = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	C = base.I32_rem_s(e, int32(100))
	if C != 0 {
		goto c
	}
	k = 15
d:
	if k&e != 0 {
		goto e
	}
	l = 25534708
f:
	n = 4
	D = *(*int32)(unsafe.Add(a, uint32(B<<2+l-n)))
	o = e - 1601
	p = 400
	q = base.I32_div_s(o, p)
	r = e - 1901
	E = base.I32_div_s(r, int32(-100))
	s = e - 1969
	t = base.I32_div_s(s, n)
	h = 31
	F = base.I32_rem_s(r, int32(100))
	u = 86400
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_s(A+(e*365+D+q+E+t)+(o-q*p)>>(uint(h)%32)+int32(uint32(F)>>(uint(h)%32))+(s-t<<2)>>(uint(h)%32)-719051)*u - u
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	m.StepsLeft = c - 1
	i = Fn8281(m, l0, l1, b+32, b+8)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		f = i
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if G == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = H
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = K
	f = i
a:
	m.G0 = b + 128
	m.StepsLeft = c
	return f
g:
	*(*int32)(unsafe.Add(a, _consts[112])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z
	J = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l3))) = J
	f = 1
	goto a
c:
	k = 3
	goto d
e:
	l = 25534656
	goto f
}
func Fn8298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, v, b, w, f, i, j, g, k, l, x, y, n, o, z, A int32
	var B, C, d, D, p, q, E, r, F, G, H, e, I, s, t, u int32
	var J int64
	h = 0
	v = m.G0
	b = v - 144
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f & 255
	i = 12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f >> (uint(i) % 32)
	j = 8
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = int32(uint32(f)>>(uint(j)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25954168
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(j)
	g = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 55834574849
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 | k
	l = b + i
	m.StepsLeft = c - 1
	Fn8295(m, l, b+132)
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(x+24)))
	m.StepsLeft = c - 1
	y = Fn8299(m, l, J, l2)
	a = m.M
	c = m.StepsLeft
	if y == h {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if n == o {
		goto d
	}
	if 1073741823 <= uint32(n-o) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 1 {
		goto f
	}
	m.StepsLeft = c - 1
	H = Fn5138(m, b+12, r, 0)
	a = m.M
	c = m.StepsLeft
	e = H
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch I - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return e
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+112))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[111])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+448))
	e = C
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+160))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = D + p
	q = 0
	m.StepsLeft = c - 1
	Fn11038(m, d, 129, q, p)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = E - 1
	e = q
	goto a
f:
	m.StepsLeft = c - 1
	G = Fn5137(m, b+12, r, 0)
	a = m.M
	c = m.StepsLeft
	e = G
	goto a
c:
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == g {
		goto b
	}
	u = t
	goto c
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s != g {
		u = s
		goto c
	}
	goto b
	goto b
}
func Fn8464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, y, b, z, f, i, o, p, A, B, C, D, g, c, j, q int32
	var E, k, r, F, l, s, t, G, u, n, H, I, v, J, w, K int32
	var x, e int32
	_ = C
	h = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < z {
		e = h
		goto a
	}
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f)|base.B2i32(l3 < f) == f {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = h
a:
	m.G0 = b + 80
	m.StepsLeft = d
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if l2 != 0 {
		goto h
	}
	p = 2
i:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(p)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = d - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, b+16)
	a = m.M
	d = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if g < 0 {
		goto j
	}
	c = g >> 5
k:
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j {
		goto b
	}
	q = 1
	if o&base.B2i32(l3 != 0)|g&q != 0 {
		n = q
		goto c
	}
	if base.B2i32(l3 < c)|base.B2i32(c <= 0) != 0 {
		l = j
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g&2 != 0 {
		goto l
	}
	k = E
m:
	if k == l2 {
		l = j
		goto d
	}
	r = c << 1
	if r != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = F
d:
	s = 0
	if base.B2i32(c < s)|base.B2i32(s < l) != 0 {
		goto b
	}
	if uint32(c) < uint32(l3) {
		goto p
	}
	if l3 == c {
		goto q
	}
	u = 15
r:
	n = u
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if H&4 == 0 {
		e = c
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = I - 4
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	w = J - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		e = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = K - 4
	if x == 25542640 {
		e = c
		goto a
	}
	m.StepsLeft = d - 1
	Fn1062(m, x)
	a = m.M
	d = m.StepsLeft
	e = c
	goto a
e:
	i = 0
	o = base.B2i32(l2 == i)
	if o&base.B2i32(i < l3) == i {
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	p = 0
	goto i
j:
	c = D
	goto k
l:
	k = b + 22
	goto m
n:
	base.MemoryCopy(m, l2, k, r)
	goto o
p:
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+c<<1))) = uint16(t)
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G == -124 {
		n = t
		goto c
	}
	goto b
q:
	u = -124
	goto r
}
func Fn8465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, y, b, z, f, i, o, p, A, B, C, D, g, c, j, q int32
	var E, k, r, F, l, s, t, G, u, n, H, I, v, J, w, K int32
	var x, e int32
	_ = C
	h = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < z {
		e = h
		goto a
	}
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f)|base.B2i32(l3 < f) == f {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = h
a:
	m.G0 = b + 80
	m.StepsLeft = d
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if l2 != 0 {
		goto h
	}
	p = 2
i:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(p)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+44))
	m.StepsLeft = d - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, b+16)
	a = m.M
	d = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if g < 0 {
		goto j
	}
	c = g >> 5
k:
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j {
		goto b
	}
	q = 1
	if o&base.B2i32(l3 != 0)|g&q != 0 {
		n = q
		goto c
	}
	if base.B2i32(l3 < c)|base.B2i32(c <= 0) != 0 {
		l = j
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g&2 != 0 {
		goto l
	}
	k = E
m:
	if k == l2 {
		l = j
		goto d
	}
	r = c << 1
	if r != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = F
d:
	s = 0
	if base.B2i32(c < s)|base.B2i32(s < l) != 0 {
		goto b
	}
	if uint32(c) < uint32(l3) {
		goto p
	}
	if l3 == c {
		goto q
	}
	u = 15
r:
	n = u
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if H&4 == 0 {
		e = c
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = I - 4
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	w = J - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		e = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = K - 4
	if x == 25542640 {
		e = c
		goto a
	}
	m.StepsLeft = d - 1
	Fn1062(m, x)
	a = m.M
	d = m.StepsLeft
	e = c
	goto a
e:
	i = 0
	o = base.B2i32(l2 == i)
	if o&base.B2i32(i < l3) == i {
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	p = 0
	goto i
j:
	c = D
	goto k
l:
	k = b + 22
	goto m
n:
	base.MemoryCopy(m, l2, k, r)
	goto o
p:
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+c<<1))) = uint16(t)
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G == -124 {
		n = t
		goto c
	}
	goto b
q:
	u = -124
	goto r
}
func Fn8466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, y, b, z, f, i, o, p, A, B, C, D, g, c, j, q int32
	var E, k, r, F, l, s, t, G, u, n, H, I, v, J, w, K int32
	var x, e int32
	_ = C
	h = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < z {
		e = h
		goto a
	}
	f = 0
	if base.B2i32(l0 == f)|(base.B2i32(l1 == f)|base.B2i32(l3 < f)) == f {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = h
a:
	m.G0 = b + 80
	m.StepsLeft = d
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if l2 != 0 {
		goto h
	}
	p = 2
i:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(p)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+56))
	m.StepsLeft = d - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 8465092, l1, b+16)
	a = m.M
	d = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if g < 0 {
		goto j
	}
	c = g >> 5
k:
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j {
		goto b
	}
	q = 1
	if o&base.B2i32(l3 != 0)|g&q != 0 {
		n = q
		goto c
	}
	if base.B2i32(l3 < c)|base.B2i32(c <= 0) != 0 {
		l = j
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g&2 != 0 {
		goto l
	}
	k = E
m:
	if k == l2 {
		l = j
		goto d
	}
	r = c << 1
	if r != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = F
d:
	s = 0
	if base.B2i32(c < s)|base.B2i32(s < l) != 0 {
		goto b
	}
	if uint32(c) < uint32(l3) {
		goto p
	}
	if l3 == c {
		goto q
	}
	u = 15
r:
	n = u
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if H&4 == 0 {
		e = c
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = I - 4
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	w = J - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		e = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = K - 4
	if x == 25542640 {
		e = c
		goto a
	}
	m.StepsLeft = d - 1
	Fn1062(m, x)
	a = m.M
	d = m.StepsLeft
	e = c
	goto a
e:
	i = 0
	o = base.B2i32(l2 == i)
	if o&base.B2i32(i < l3) == i {
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	p = 0
	goto i
j:
	c = D
	goto k
l:
	k = b + 22
	goto m
n:
	base.MemoryCopy(m, l2, k, r)
	goto o
p:
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+c<<1))) = uint16(t)
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G == -124 {
		n = t
		goto c
	}
	goto b
q:
	u = -124
	goto r
}
func Fn8700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, e, o, r, d, s, f, t, u, g, h, v, j, w, x int32
	var y, z, A, B, C, D, E, F, n, G, k, l, i, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, p, W int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = t, v, x, z, B, D, F, H, J, L, O, Q, T, W
	c = l1
	q = m.G0
	e = q - 16
	m.G0 = e
	if l2 != 0 {
		goto d
	}
	if c < 32 {
		goto b
	}
	if uint32(c) < 127 {
		goto c
	}
	if uint32(c) < 160 {
		goto b
	}
	if uint32(c) < 55296 {
		goto c
	}
	o = 65534
	if base.B2i32(c&o == o)|base.B2i32(uint32(c) < 57344)|base.B2i32(uint32(c-64976) < 32) != 0 {
		goto b
	}
	if uint32(c) < 1114112 {
		goto c
	}
b:
	r = m.G0
	d = r - 16
	m.G0 = d
	s = 92
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(s)
	f = d + 14
	m.StepsLeft = b - 1
	t = Fn8749(m, l0, f, 0, 1)
	a = m.M
	b = m.StepsLeft
	if 65536 <= uint32(c) {
		goto e
	}
	E = 117
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(E)
	m.StepsLeft = b - 1
	F = Fn8749(m, l0, d+14, 0, 1)
	a = m.M
	b = m.StepsLeft
f:
	n = 30
	G = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>11)&n)+uint32(_consts[177]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(G)
	k = d + 14
	l = 0
	i = 1
	m.StepsLeft = b - 1
	H = Fn8749(m, l0, k, l, i)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>7)&n)+uint32(_consts[177]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(I)
	m.StepsLeft = b - 1
	J = Fn8749(m, l0, k, l, i)
	a = m.M
	b = m.StepsLeft
	K = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&n)+uint32(_consts[177]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(K)
	m.StepsLeft = b - 1
	L = Fn8749(m, l0, k, l, i)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c&15<<(uint(i)%32))+uint32(_consts[177]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(N)
	m.StepsLeft = b - 1
	O = Fn8749(m, l0, k, l, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
g:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	switch c - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto h
	default:
	}
	if uint32(c) <= 255 {
		goto i
	}
	if 27 < uint32(c-8206) {
		goto j
	}
	if uint32(c-8208) < 24 {
		goto a
	}
k:
	S = 92
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(S)
	m.StepsLeft = b - 1
	T = Fn8749(m, l0, e+10, 0, 1)
	a = m.M
	b = m.StepsLeft
a:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(c)
	p = 1
l:
	m.StepsLeft = b - 1
	W = Fn8749(m, l0, e+12, 0, p)
	a = m.M
	b = m.StepsLeft
	goto g
d:
	if uint32(c-127) < 4294967201 {
		goto b
	}
	goto c
e:
	u = 85
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(u)
	g = 0
	h = 1
	m.StepsLeft = b - 1
	v = Fn8749(m, l0, f, g, h)
	a = m.M
	b = m.StepsLeft
	j = 30
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>27)&j)+uint32(_consts[177]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(w)
	m.StepsLeft = b - 1
	x = Fn8749(m, l0, f, g, h)
	a = m.M
	b = m.StepsLeft
	y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>23)&j)+uint32(_consts[177]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(y)
	m.StepsLeft = b - 1
	z = Fn8749(m, l0, f, g, h)
	a = m.M
	b = m.StepsLeft
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>19)&j)+uint32(_consts[177]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(A)
	m.StepsLeft = b - 1
	B = Fn8749(m, l0, f, g, h)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>15)&j)+uint32(_consts[177]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(C)
	m.StepsLeft = b - 1
	D = Fn8749(m, l0, f, g, h)
	a = m.M
	b = m.StepsLeft
	goto f
m:
	U = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(U)
	V = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(V)
	p = 2
	goto l
h:
	P = 92
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(P)
	m.StepsLeft = b - 1
	Q = Fn8749(m, l0, e+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if 65535 < uint32(c) {
		goto m
	}
	goto a
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))))
	if R&4 != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, aR, U, aS, aT, V, W, n, aU, X, z, Y, o, Z, aa, c int32
	var A, B, d, C, aV, g, e, aW, ab, ac, D, ad, ae, E, af, ag int32
	var ah, F, ai, h, j, p, aj, ak, al, G, am, an, H, q, ao, I int32
	var r, s, J, ap, aq, ar, as, f, aX, at, au, av, K, aw, ax, ay int32
	var L, az, N, aA, O, aB, aC, i, k, t, aD, aE, aF, P, aG, aH int32
	var Q, u, aI, R, v, w, S, aJ, aK, aL, aM, aN, aO, x, aY, aP int32
	var y, aZ, aQ, l int32
	T = 0
	if base.B2i32(l1 == T)|base.B2i32(l0 == l1) != 0 {
		l = l0
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aR {
		l = l0
		goto c
	}
	if l0 == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aS == 19700503 {
		goto i
	}
	V = 1
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = 0
	if base.B2i32(z == Y)|base.B2i32(z == 25542640) == Y {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = 0
	if base.B2i32(o == 25542640)|base.B2i32(o == Z)|base.B2i32(o == l0+20) == Z {
		goto o
	}
p:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	c = l0
	A = V
q:
	base.MemoryCopy(m, c, l1, int32(112))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d == B {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = C
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aV)
	g = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if 63 <= C {
		goto r
	}
	f = g
s:
	if (d^f)&3 != 0 {
		goto t
	}
	if d&3 == 0 {
		i = d
		k = f
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(at)
	if at == 0 {
		goto a
	}
	au = 1
	av = f + au
	K = d + au
	if K&3 == 0 {
		goto u
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	if aw == 0 {
		goto a
	}
	ax = 2
	ay = f + ax
	L = d + ax
	if L&3 == 0 {
		goto v
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(az)
	if az == 0 {
		goto a
	}
	N = 3
	aA = f + N
	O = d + N
	if O&N == 0 {
		goto w
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aB)
	if aB == 0 {
		goto a
	}
	aC = 4
	i = d + aC
	k = f + aC
d:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = -2139062144
	if (16843008-t|t)&aD != aD {
		R = i
		v = t
		w = k
		goto f
	}
	aE = i
	aF = t
	P = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	aG = 4
	aH = P + aG
	Q = aE + aG
	u = *(*int32)(unsafe.Add(a, uint32(Q)))
	aI = -2139062144
	if (16843008-u|u)&aI == aI {
		aE = Q
		aF = u
		P = aH
		goto x
	}
	R = Q
	v = u
	w = aH
f:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	if v&255 == 0 {
		goto a
	}
	S = R + 1
	aJ = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 1
	aL = aJ + aK
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aM)
	if aM != 0 {
		S = S + aK
		aJ = aL
		goto y
	}
a:
	if A != 0 {
		goto z
	}
	aN = 19641227
A:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aN
	if A != 0 {
		goto B
	}
	aO = 19700503
C:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aO
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		l = c
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)+64))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = aY + 1
	aP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aP == 0 {
		l = c
		goto c
	}
	y = aP
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+64))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = aZ + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if aQ != 0 {
		y = aQ
		goto D
	}
	l = c
c:
	m.StepsLeft = b
	return l
h:
	m.StepsLeft = b - 1
	U = Fn1061(m, 112)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		c = U
		A = T
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return 0
i:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	V = base.B2i32(aT != 19641227)
	goto j
k:
	n = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+64))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = aU - 1
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if X != 0 {
		n = X
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto p
r:
	m.StepsLeft = b - 1
	e = Fn1061(m, C+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if e == 0 {
		goto F
	}
	if (g^e)&3 != 0 {
		goto G
	}
	if g&3 == 0 {
		h = g
		j = e
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ab)
	if ab == 0 {
		goto b
	}
	ac = e + 1
	D = c + 21
	if D&3 == 0 {
		goto H
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ad)
	if ad == 0 {
		goto b
	}
	ae = e + 2
	E = c + 22
	if E&3 == 0 {
		goto I
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(af)
	if af == 0 {
		goto b
	}
	ag = 3
	ah = e + ag
	F = c + 23
	if F&ag == 0 {
		goto J
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto b
	}
	h = c + 24
	j = e + 4
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = -2139062144
	if (16843008-p|p)&aj != aj {
		I = h
		r = p
		s = j
		goto g
	}
	ak = h
	al = p
	G = j
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	am = 4
	an = G + am
	H = ak + am
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	ao = -2139062144
	if (16843008-q|q)&ao == ao {
		ak = H
		al = q
		G = an
		goto K
	}
	I = H
	r = q
	s = an
g:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(r)
	if r&255 == 0 {
		goto b
	}
	J = I + 1
	ap = s
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 1
	ar = ap + aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(as)
	if as != 0 {
		J = J + aq
		ap = ar
		goto L
	}
b:
	f = e
	goto s
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
G:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	I = g
	r = aW
	s = e
	goto g
H:
	h = D
	j = ac
	goto e
I:
	h = E
	j = ae
	goto e
J:
	h = F
	j = ah
	goto e
t:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	R = d
	v = aX
	w = f
	goto f
u:
	i = K
	k = av
	goto d
v:
	i = L
	k = ay
	goto d
w:
	i = O
	k = aA
	goto d
z:
	aN = 0
	goto A
B:
	aO = 0
	goto C
}
func Fn9011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, c, aa, H, o, e, ab, p, I, ac, s, t, ad, h, u int32
	var J, v, K, ae, af, f, ag, q, L, ah, w, x, ai, i, y, N int32
	var z, O, aj, ak, al, am, an, ao, ap, P, A, aq, d, ar, as, Q int32
	var R, B, at, au, av, aw, ax, r, ay, S, az, T, C, aA, U, aB int32
	var g, aC, j, D, V, E, W, aD, k, F, X, G, Y, l int32
	var aE int64
	_, _ = am, ap
	n = 0
	Z = m.G0
	c = Z - 240
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n < aa {
		l = n
		goto a
	}
	H = 0
	m.StepsLeft = b - 1
	o = Fn899(m, l1, 25862796, 25863612, H)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 25543456
	e = c + 204
	ab = m.G0
	p = ab - 32
	m.G0 = p
	I = *(*int32)(unsafe.Add(a, _consts[179]))
	if I == 0 {
		goto i
	}
	s = I
j:
	if e == s {
		goto k
	}
	t = c + 208
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ad != 2 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if h == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = 0
	if base.B2i32(u == J)|base.B2i32(u == 25542640) == J {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = 0
	if base.B2i32(v == K)|base.B2i32(v == 25542640) == K {
		goto n
	}
o:
	if h == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
c:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ae)
	m.StepsLeft = b - 1
	Fn8478(m, t, s+4)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = p + 32
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 25543456
	f = c + 168
	ag = m.G0
	q = ag - 32
	m.G0 = q
	L = *(*int32)(unsafe.Add(a, _consts[179]))
	if L == 0 {
		goto p
	}
	w = L
q:
	if f == w {
		goto r
	}
	x = c + 172
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ai != 2 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if i == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = 0
	if base.B2i32(y == N)|base.B2i32(y == 25542640) == N {
		goto s
	}
t:
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = 0
	if base.B2i32(z == O)|base.B2i32(z == 25542640) == O {
		goto u
	}
v:
	if i == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
d:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aj)
	m.StepsLeft = b - 1
	Fn8478(m, x, w+4)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = q + 32
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, o, e)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+44))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, o, f)
	a = m.M
	b = m.StepsLeft
	P = 25857811
	A = 157
	aq = m.G0
	d = aq - 48
	m.G0 = d
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch ar {
	case 0:
		B = 8637602
		goto e
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 240
	m.StepsLeft = b
	return l
i:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	m.StepsLeft = b - 1
	ac = Fn8475(m, p+28)
	a = m.M
	b = m.StepsLeft
	s = ac
	goto j
l:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	m.StepsLeft = b - 1
	ah = Fn8475(m, q+28)
	a = m.M
	b = m.StepsLeft
	w = ah
	goto q
s:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto v
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aA {
		g = n
		goto g
	}
	m.StepsLeft = b - 1
	U = Fn8963(m, c)
	a = m.M
	b = m.StepsLeft
	if U == -1 {
		g = n
		goto g
	}
	m.StepsLeft = b - 1
	aB = Fn8948(m, U, f, l3)
	a = m.M
	b = m.StepsLeft
	g = aB
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25543456
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	if aC != 2 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if j == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = 0
	if base.B2i32(D == V)|base.B2i32(D == 25542640) == V {
		goto z
	}
A:
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W = 0
	if base.B2i32(E == W)|base.B2i32(E == 25542640) == W {
		goto B
	}
C:
	if j == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25543456
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	if aD != 2 {
		l = g
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if k == 0 {
		l = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = 0
	if base.B2i32(F == X)|base.B2i32(F == 25542640) == X {
		goto D
	}
E:
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = 0
	if base.B2i32(G == Y)|base.B2i32(G == 25542640) == Y {
		goto F
	}
G:
	if k == 25542640 {
		l = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	l = g
	goto a
e:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < at {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if au != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
b:
	m.G0 = d + 48
	goto y
w:
	B = c + 223
	goto e
x:
	as = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if Q != 0 {
		goto I
	}
	R = 8637602
J:
	B = R
	goto e
I:
	R = Q
	goto J
H:
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25543348
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = P
	m.StepsLeft = b - 1
	aw = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aw
	aE = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aE
	m.StepsLeft = b - 1
	Fn8629(m, B, d+8, d+16, l3)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ax {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if ay != 0 {
		C = 15
		goto h
	}
	if r < 0 {
		goto b
	}
	if r < A {
		goto K
	}
	if r == A {
		goto L
	}
	T = 15
M:
	C = T
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	goto b
K:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(r+c))) = uint8(S)
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	if az == -124 {
		C = S
		goto h
	}
	goto b
L:
	T = -124
	goto M
z:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn9135(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, r, b, s, k, t, u, v, w, x, l, n, y, o, z, A int32
	var B, C, D, g int32
	var h, p, i, j, d float64
	var q, e int64
	f = 0
	r = m.G0
	b = r - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < s {
		g = f
		goto b
	}
	h = base.F64_mul(l1, float64(8.64e+07))
	if l0 != 0 {
		goto c
	}
	p = base.F64_add(h, float64(-2.88e+07))
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	e = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 25866208
	i = float64(0)
	n = b + 76
	m.StepsLeft = c - 1
	j = Fn9161(m, b+8, n, i, float64(29.530588853), l2)
	a = m.M
	c = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l < y {
		d = i
		goto a
	}
	if l0 != 0 {
		goto e
	}
	d = base.F64_floor(base.F64_div(base.F64_add(j, float64(2.88e+07)), float64(8.64e+07)))
a:
	g = base.I32_trunc_sat_f64_s(d)
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return g
c:
	k = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = c - 1
	m.T0[u].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, h, k, b+8, b+76, l3)
	a = m.M
	c = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < v {
		g = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = base.F64_sub(h, base.F64_convert_i32_s(w+x))
	goto d
e:
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, j, o, n, b+72, l3)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o < B {
		d = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = base.F64_floor(base.F64_div(base.F64_add(j, base.F64_convert_i32_s(C+D)), float64(8.64e+07)))
	goto a
}
func Fn9156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, c, n, o, b, p, g, q, h, e, r, s, t, i, u, j int32
	var v, k, w int32
	var f int64
	_ = r
	l = m.G0
	c = l - 80
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if n == 0 {
		o = 1
		*(*uint8)(unsafe.Add(a, _consts[181])) = uint8(o)
		m.StepsLeft = d - 1
		b = Fn1061(m, 136)
		a = m.M
		d = m.StepsLeft
		if b == 0 {
			*(*int32)(unsafe.Add(a, _consts[182])) = 0
		} else {
			p = 2
			*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(p)
			g = 25837860
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
			*(*int32)(unsafe.Add(a, uint32(b))) = 25906288
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25865980
			q = 328
			*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(q)
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = 11
			h = 4
			e = 0
			m.StepsLeft = d - 1
			r = Fn8750(m, b+h, c+16, e)
			a = m.M
			d = m.StepsLeft
			f = 0
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
			*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(e)
			*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(b))) = 25903012
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+79)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
			*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(e)
			*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3600000
			*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4294967297
			*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(e)
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = 28800000
			*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
			*(*int32)(unsafe.Add(a, _consts[182])) = b
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
			if s&h == e {
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)+32))
				i = t - 4
				u = *(*int32)(unsafe.Add(a, uint32(i)))
				j = u - 1
				*(*int32)(unsafe.Add(a, uint32(i))) = j
				if j != 0 {
				} else {
					v = *(*int32)(unsafe.Add(a, uint32(c)+32))
					k = v - 4
					if k == 25542640 {
					} else {
						m.StepsLeft = d - 1
						Fn1062(m, k)
						a = m.M
						d = m.StepsLeft
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25865980
		}
		*(*int32)(unsafe.Add(a, _consts[183])) = 5113
		*(*int32)(unsafe.Add(a, _consts[184])) = 1363
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25956608
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25956604
	w = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = c + 80
	m.StepsLeft = d
	return
}
func Fn9726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, h, n, i, o, p, y, z, W, k, A, X, Y, B, C, d int32
	var l, q, c, r, e, Z, D, E, aa, f, s, j, F, ab, G, ac int32
	var ad, t, ae, af, ag, ah, ai, H, I, aj, ak, al, am, J, an, ao int32
	var K, L, g, u, N, O, v, P, Q, ap, w, R, aq, x, S, ar int32
	var T, as, at, au, av int32
	var U int64
	_, _, _, _ = ae, ah, at, av
	V = m.G0
	h = V - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25879776
	n = 12
	m.StepsLeft = b - 1
	i = Fn9504(m, h+n, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = 25882852
	o = l1 + n
	p = i + n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(y)
	z = 2
	if y != 0 {
		o = o + z
		p = p + z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25879776
	m.StepsLeft = b - 1
	W = Fn9504(m, l0+4, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W))) = 25882852
	k = 12
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(h+12+k))))
	*(*uint16)(unsafe.Add(a, uint32(l0+k+4))) = uint16(A)
	if A != 0 {
		k = k + 2
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch X {
	case 0:
		d = 8637602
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
b:
	m.StepsLeft = b - 1
	l = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l0 + 33
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(q)
	c = l0 + 24
	r = m.G0
	e = r + -64
	m.G0 = e
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if q < Z {
		goto a
	}
	D = 0
	if d|base.B2i32(l == D) != 0 {
		goto i
	}
	E = D
j:
	if E == 0 {
		goto k
	}
	if l < 0 {
		goto l
	}
	f = l
m:
	if f <= 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+52))
	F = s + j
	if F == d {
		goto n
	}
	if base.B2i32(uint32(d) < uint32(s))|base.B2i32(uint32(F) <= uint32(d)) != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f < ad-j {
		goto c
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r + -47
	m.StepsLeft = b - 1
	ae = Fn8440(m, r+-56, d, f, l4)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+60))
	m.StepsLeft = b - 1
	ah = Fn8440(m, c, af, ag, l4)
	a = m.M
	b = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ai == t {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e - -64
	K = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = K
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(L)
	*(*uint16)(unsafe.Add(a, uint32(l0)+148)) = uint16(L)
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = U
	*(*int32)(unsafe.Add(a, uint32(i))) = 25879776
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g != 0 {
		goto o
	}
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2424)))
	if as != 0 {
		goto q
	}
r:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2425)))
	if au != 0 {
		goto s
	}
t:
	m.G0 = h + 32
	m.StepsLeft = b
	return l0
g:
	d = l2 + 19
	goto b
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	B = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if B != 0 {
		goto u
	}
	C = 8637602
v:
	d = C
	goto b
u:
	C = B
	goto v
i:
	E = base.B2i32(-1 <= l)
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
l:
	m.StepsLeft = b - 1
	aa = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	f = aa
	goto m
n:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(ab-j <= f) {
		G = f + j
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = G
		ac = 0
		*(*uint8)(unsafe.Add(a, uint32(G+s))) = uint8(ac)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto a
c:
	I = 0
	m.StepsLeft = b - 1
	aj = Fn8438(m, c, f+j+1, I, l4)
	a = m.M
	b = m.StepsLeft
	if aj == I {
		goto a
	}
	if f != 0 {
		goto w
	}
x:
	am = *(*int32)(unsafe.Add(a, uint32(c)+52))
	J = am + f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(an+J))) = uint8(ao)
	goto a
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, ak+al, d, f)
	goto x
o:
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	N = 0
	if base.B2i32(u == N)|base.B2i32(u == 25542640) == N {
		goto y
	}
z:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 0 < O {
		goto A
	}
B:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ar == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if T == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
d:
	if g != 25542640 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto p
y:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	v = 0
	P = O
	Q = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(ap+v)))
	R = 0
	if base.B2i32(w == R)|base.B2i32(w == 25542640) == R {
		goto F
	}
	x = P
G:
	S = Q + 1
	if S < x {
		v = v + 4
		P = x
		Q = S
		goto E
	}
	goto B
F:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = aq
	goto G
C:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto D
q:
	m.StepsLeft = b - 1
	at = Fn8750(m, l0+80, l3+516, 0)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	av = Fn8750(m, l0+144, l3+580, 0)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn9874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, T, j, U, e, f, V, x, W, s, y, z, k, A, B int32
	var t, u, g, C, D, E, v, l, F, G, n, H, I, d, h, o int32
	var p, q, i, J, r, K, L, N, O, P, X, Y, Q, w, Z, R int32
	S = m.G0
	c = S - 80
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(T+l1<<3)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if e < 0 {
		goto f
	}
	f = e >> 5
g:
	if uint32(j) < uint32(f) {
		goto h
	}
	s = 65535
i:
	y = j + 1
	if y < f {
		goto j
	}
	z = f
k:
	if -1 <= j {
		goto l
	}
	k = 0
m:
	if e&17 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	C = l0 + k<<1 + 14
p:
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(D)
	E = 0
	l = D
	F = E
	G = C
	n = E
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	if l&2 != 0 {
		goto r
	}
	H = n
s:
	if l&17 != 0 {
		goto t
	}
	I = H
u:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	o = h + l3
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if o <= p {
		goto v
	}
	q = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = q << 1
	if i <= o {
		q = i
		goto w
	}
	if q == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	J = Fn1061(m, q<<2)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto y
	}
	r = J
z:
	if h <= 0 {
		goto b
	}
	K = h << 1
	if K == 0 {
		goto b
	}
	L = 1
	base.MemoryCopy(m, r+(i-h)<<(uint(L)%32), d+(p-h)<<(uint(L)%32), K)
b:
	if d != 25542640 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = r
	N = r
	O = i
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = o
	if l3 <= 0 {
		goto a
	}
	P = l3 << 1
	if P == 0 {
		goto a
	}
	base.MemoryCopy(m, N+(O-o)<<1, l2<<1+I, P)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Q = X
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	if l&4 == 0 {
		goto c
	}
	w = n - 4
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	R = Z - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	if R != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return Q
f:
	f = U
	goto g
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e&2 != 0 {
		goto E
	}
	x = V
F:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+x))))
	s = W
	goto i
E:
	x = l0 + 14
	goto F
j:
	z = y
	goto k
l:
	k = z
	goto m
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(v)
	l = v
	F = g
	G = t
	n = t
	goto q
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	v = 65512
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	t = B + k<<1
	u = f - k
	if u < 0 {
		C = t
		goto p
	}
	if s < u {
		goto H
	}
	g = u
I:
	if 1023 < uint32(g) {
		goto G
	}
	v = g<<5 | 8
	goto d
n:
	if e&2 != 0 {
		goto J
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		B = A
		goto e
	}
	goto o
J:
	B = l0 + 14
	goto e
H:
	g = s
	goto I
r:
	H = c + 22
	goto s
t:
	I = 0
	goto u
a:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Q = Y
	goto D
y:
	if d != 25542640 {
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto a
v:
	N = d
	O = p
	goto C
x:
	r = 25542640
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto B
K:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto L
}
func Fn9891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, f, g, W, X, C, D, q, i, c, E, Y, j, k, d, Z int32
	var aa, F, r, ab, ac, ad, G, ae, af, ag, ah, s, ai, H, aj, ak int32
	var t, I, u, v, w, l, J, x, y, z, K, n, e, al, am, A int32
	var an, ao, ap, L, aq, ar, as, at, N, au, O, av, P, h, Q, o int32
	var aw, R, B, S, p, T, U, ax, ay int32
	_, _, _, _, _, _, _, _ = Z, ab, ac, ae, al, an, ao, aq
	V = m.G0
	f = V - 16
	m.G0 = f
	if 5 <= uint32(l2) {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[185])))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch W {
	case 0:
		q = 8637602
		goto b
	case 1:
		goto h
	case 2:
		goto i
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
b:
	i = 0
	m.StepsLeft = b - 1
	c = Fn8848(m, i, i, q, i, l3)
	a = m.M
	b = m.StepsLeft
	E = 25891414
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i < Y {
		h = E
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	k = m.G0
	d = k + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k + -47
	m.StepsLeft = b - 1
	Z = Fn8440(m, k+-56, 8579026, 15, l3)
	a = m.M
	b = m.StepsLeft
	if l1 != 0 {
		goto j
	}
	F = j
k:
	r = k + -56
	m.StepsLeft = b - 1
	ab = Fn8440(m, r, l1, F, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ac = Fn8440(m, r, 8579049, 10, l3)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto l
	}
	G = 0
m:
	m.StepsLeft = b - 1
	ae = Fn8440(m, r, g, G, l3)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	if af <= 0 {
		goto n
	}
	s = 25891414
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ai == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = d - -64
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aj {
		h = E
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ak <= 0 {
		goto p
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(t == 0)|base.B2i32(t != I) != 0 {
		x = t
		y = I
		goto e
	}
	u = 8469586
	v = l1 + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if l == 0 {
		x = l
		y = w
		goto e
	}
	J = 1
	if l == w {
		u = u + J
		v = v + J
		goto q
	}
	x = l
	y = w
e:
	if x-y == 0 {
		h = s
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	K = 8469585
	n = m.G0
	e = n + -64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n + -47
	m.StepsLeft = b - 1
	al = Fn8440(m, n+-56, 8579026, 15, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	A = n + -56
	m.StepsLeft = b - 1
	an = Fn8440(m, A, K, am, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn8440(m, A, 8579049, 10, l3)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto r
	}
	L = 0
s:
	m.StepsLeft = b - 1
	aq = Fn8440(m, A, g, L, l3)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar <= 0 {
		goto t
	}
	N = 25891414
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if au == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = e - -64
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < av {
		goto v
	}
	P = N
w:
	h = P
a:
	if c == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q != 0 {
		goto x
	}
y:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = 0
	if base.B2i32(B == S)|base.B2i32(B == 25542640) == S {
		goto z
	}
A:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = 0
	if base.B2i32(p == 25542640)|base.B2i32(p == T)|base.B2i32(p == c+20) == T {
		goto B
	}
C:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	ax = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(ax != 19700503) != 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if ay != 19641227 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
h:
	q = l0 + 19
	goto b
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if C != 0 {
		goto D
	}
	D = 8637602
E:
	q = D
	goto b
D:
	D = C
	goto E
j:
	m.StepsLeft = b - 1
	aa = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	F = aa
	goto k
l:
	m.StepsLeft = b - 1
	ad = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	G = ad
	goto m
n:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	ah = Fn8849(m, c, ag, 0, f+12)
	a = m.M
	b = m.StepsLeft
	s = ah
	goto o
p:
	h = s
	goto a
r:
	m.StepsLeft = b - 1
	ap = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	L = ap
	goto s
t:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	at = Fn8849(m, c, as, 0, f+12)
	a = m.M
	b = m.StepsLeft
	N = at
	goto u
v:
	P = 25891414
	goto w
x:
	o = Q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+64))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = aw - 1
	R = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if R != 0 {
		o = R
		goto F
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto C
}
func Fn9927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ac, f, ad, p, c, q, ae, af, ag, ah, B, ai, aj, r, ak int32
	var C, al, am, an, D, s, E, t, ao, u, v, F, G, d, H, ap int32
	var aq, ar, I, e, k, w, x, J, as, at, K, L, au, av, N, h int32
	var O, P, l, aw, Q, y, z, R, ax, i, S, g, T, ay, az, aA int32
	var aB, U, aC, aD, aE, aF, V, aG, W, aH, aI, aJ, n int32
	var A, X, Y, Z, aK, aL, aM, aN, aO, aP, j, aa int64
	var ab float64
	o = 0
	ac = m.G0
	f = ac - 16
	m.G0 = f
	ad = *(*int32)(unsafe.Add(a, uint32(l8)))
	if o < ad {
		n = o
		goto b
	}
	p = 0
	if base.B2i32(base.B2i32(1 < uint32(l1))|base.B2i32(11 < uint32(l3))|(base.B2i32(uint32(l7-32) < 4294967292)|base.B2i32(l4 <= p))|(base.B2i32(uint32((l5-8)&255) < 249)|base.B2i32(86399999 < uint32(l6))) == p)&base.B2i32(l4 <= l7) == p {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	c = 0 - l2
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if q == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c < ae {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, q, l1, c, l3, l4, l5, l6, l7, l8)
	a = m.M
	b = m.StepsLeft
	n = ah
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
g:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	n = o
	goto b
h:
	c = l2
	goto i
c:
	A = base.I64_extend_i32_s(c) - 1
	X = A * 365
	if 0 < c {
		goto j
	}
	r = 0 - c
	ak = base.I32_div_u_s(r, int32(400))
	C = -1
	al = base.I32_div_u_s(r, int32(100))
	Y = base.I64_extend_i32_s(1721422-int32(uint32(r)>>2)) + base.I64_extend_i32_s(ak^C) + X
	Z = base.I64_extend_i32_s(al ^ C)
k:
	if c&3 != 0 {
		s = 0
		goto d
	}
	am = base.I32_rem_s(c, int32(100))
	if am != 0 {
		s = 12
		goto d
	}
	an = base.I32_rem_s(c, int32(400))
	if an != 0 {
		goto l
	}
	D = 12
m:
	s = D
d:
	E = 1
	aK = int64(*(*int16)(unsafe.Add(a, uint32(s<<(uint(E)%32)+l3<<(uint(E)%32))+uint32(_consts[187]))))
	t = f + 12
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	F = base.I32_extend16_s(ao + (u + v))
	if 0 < F {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aD * 1000
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	W = aE + 4
o:
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aH * 1000
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = aI + aJ
	goto b
j:
	B = base.I32_wrap_i64(A)
	ai = base.I32_div_u_s(B, int32(400))
	aj = base.I32_div_u_s(B, int32(100))
	Y = base.I64_extend_i32_u(ai) + (X + int64(uint64(A)>>2)&1073741823) + 1721423
	Z = base.I64_extend_i32_u(aj)
	goto k
l:
	D = 0
	goto m
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	W = aG + V<<2
	goto o
p:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aF * 1000
	V = 1
	goto e
n:
	ab = base.F64_floor(base.F64_div(base.F64_convert_i64_s(base.I64_extend_i32_u(l6)+(aK+(base.I64_extend_i32_u(l4)+Y-Z))*86400000-210866630400000), float64(1000)))
	G = F & 65535
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	I = H - 2
	e = G
	k = G<<3 + ar - 8
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e <= 0 {
		goto p
	}
	w = e - 1
	if e <= v {
		goto r
	}
	x = base.I32_extend16_s(w - v)
	if x < u {
		goto s
	}
	J = aq + base.I32_extend16_s(x-u)<<3
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(J+4))))
	j = aO<<32 | aP
f:
	if base.F64_le(base.F64_convert_i64_s(j-86400), ab) != 0 {
		goto t
	}
	aa = j
u:
	if base.F64_ge(ab, base.F64_convert_i64_s(aa)) == 0 {
		e = w
		k = k - 8
		goto q
	}
	T = w & 65535
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(H+T))))
	az = *(*int32)(unsafe.Add(a, uint32(d+ay<<3)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az * 1000
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+T))))
	U = 1
	V = aB<<(uint(U)%32) | U
	goto e
r:
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(k+4))))
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	j = aL | aM<<32
	goto f
s:
	aN = int64(*(*int32)(unsafe.Add(a, uint32(ap+x<<2))))
	j = aN
	goto f
t:
	if e == 1 {
		goto v
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e+I))))
	L = d + K<<3
	au = *(*int32)(unsafe.Add(a, uint32(L)+4))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 1
	h = au + av
	O = K<<(uint(N)%32) | N
w:
	P = *(*int32)(unsafe.Add(a, uint32(d+O<<2)))
	l = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+I+1))))
	Q = d + aw<<3
	y = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	z = base.B2i32(P == l) & base.B2i32(y != l)
	R = base.B2i32(y == l) & base.B2i32(P != l)
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = y + ax
	if h <= i {
		goto x
	}
	if R&1 != 0 {
		goto y
	}
	if z&0 != 0 {
		goto z
	}
	if z != 0 {
		goto A
	}
	S = i
B:
	g = S
a:
	aa = j + base.I64_extend_i32_s(g)
	goto u
v:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	h = as + at
	O = 1
	goto w
x:
	if 0&R != 0 {
		g = h
		goto a
	}
	if 1&z != 0 {
		g = h
		goto a
	}
	g = i
	goto a
y:
	g = i
	goto a
z:
	g = i
	goto a
A:
	S = h
	goto B
}
func Fn10058(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, t, u, v, e, w, f, x, g, y, z, h, A, i int32
	var B, j, C, D, k, E, l, F, n, G, H, o, I, p, J, q int32
	var d, K, L int32
	_ = t
	m.StepsLeft = b - 1
	Fn9704(m, l0+3392)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+3388))
	if c != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		s = *(*int32)(unsafe.Add(a, uint32(r)+4))
		m.StepsLeft = b - 1
		m.T0[s].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b - 1
	t = Fn9544(m, l0+1268)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+1200)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+1004)) = 25886168
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1204)))
	if u&4 == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+1216))
		e = v - 4
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		f = w - 1
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if f != 0 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)+1216))
			g = x - 4
			if g == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1136)) = 25837860
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1140)))
	if y&4 == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(l0)+1152))
		h = z - 4
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		i = A - 1
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if i != 0 {
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(l0)+1152))
			j = B - 4
			if j == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1072)) = 25837860
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1076)))
	if C&4 == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+1088))
		k = D - 4
		E = *(*int32)(unsafe.Add(a, uint32(k)))
		l = E - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = l
		if l != 0 {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(l0)+1088))
			n = F - 4
			if n == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, n)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1008)) = 25837860
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1012)))
	if G&4 == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+1024))
		o = H - 4
		I = *(*int32)(unsafe.Add(a, uint32(o)))
		p = I - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = p
		if p != 0 {
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(l0)+1024))
			q = J - 4
			if q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	Fn9547(m, l0+752)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	if d != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(d)))
		L = *(*int32)(unsafe.Add(a, uint32(K)+4))
		m.StepsLeft = b - 1
		m.T0[L].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b - 1
	Fn9704(m, l0+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l0
}
func Fn10118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, h, w, i, x, j, y, e, z, A, B, d int32
	var C, D, E, F, G, k, H, l, I, n, f, g, o, J, p, K int32
	var q, L, r, N int32
	var O int64
	s = m.G0
	c = s - 80
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == 0 {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		if u&4 == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			h = v - 4
			w = *(*int32)(unsafe.Add(a, uint32(h)))
			i = w - 1
			*(*int32)(unsafe.Add(a, uint32(h))) = i
			if i != 0 {
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				j = x - 4
				if j == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, j)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		y = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(y)
		*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	} else {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25542748
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		A = *(*int32)(unsafe.Add(a, uint32(z)+272))
		m.StepsLeft = b - 1
		B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		d = Fn8750(m, l1, B, e)
		a = m.M
		b = m.StepsLeft
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		D = *(*int32)(unsafe.Add(a, uint32(C)+156))
		m.StepsLeft = b - 1
		E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn9830(m, c+8, d, E, 1, c+76)
		a = m.M
		b = m.StepsLeft
		F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
		if F&4 == e {
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(d)+16))
			k = G - 4
			H = *(*int32)(unsafe.Add(a, uint32(k)))
			l = H - 1
			*(*int32)(unsafe.Add(a, uint32(k))) = l
			if l != 0 {
			} else {
				I = *(*int32)(unsafe.Add(a, uint32(d)+16))
				n = I - 4
				if n == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, n)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
		*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(f)
		g = base.I32_extend16_s(f)
		if f&2 != 0 {
			if d == c+8 {
			} else {
				o = g >> 5 << 1
				if o == 0 {
				} else {
					base.MemoryCopy(m, d+6, c+14, o)
				}
			}
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
			if g&4 == 0 {
			} else {
				J = *(*int32)(unsafe.Add(a, uint32(c)+24))
				p = J - 4
				K = *(*int32)(unsafe.Add(a, uint32(p)))
				q = K - 1
				*(*int32)(unsafe.Add(a, uint32(p))) = q
				if q != 0 {
				} else {
					L = *(*int32)(unsafe.Add(a, uint32(c)+24))
					r = L - 4
					if r == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, r)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
		} else {
			O = *(*int64)(unsafe.Add(a, uint32(c)+20))
			*(*int64)(unsafe.Add(a, uint32(d)+12)) = O
			if 0 <= g {
			} else {
				N = *(*int32)(unsafe.Add(a, uint32(c)+16))
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
			}
		}
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return l1
}
func Fn10405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, d, h, q, r, Z, c, i, aa, e, k, ab, l, ac, n, s int32
	var o, p, t, ad, u, v, w, x, y, z, A, f, g, B, ae, C int32
	var af, D, ag, E, ah, j, ai, aj, ak, al, F, G, H, am, an, ao int32
	var I, ap, J, aq, K, ar, as, L, N, at, au, O, av, aw, ax, P int32
	var ay, Q, az, R, aA, aB, aC, S, aD, T, aE, U, aF, aG, V, aH int32
	var W, aI, X int32
	_ = av
	Y = m.G0
	d = Y - 144
	m.G0 = d
	h = l0 + l1<<6
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if q&1 != 0 {
		goto f
	}
	r = q & 30
g:
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(r)
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Z {
		goto a
	}
	c = d + 80
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if i != 0 {
		goto h
	}
c:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	m.StepsLeft = b - 1
	L = Fn8593(m, as, c)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aF&4 == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = aG - 4
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aH - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = aI - 4
	if X == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 144
	m.StepsLeft = b
	return
f:
	r = 2
	goto g
h:
	m.StepsLeft = b - 1
	e = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	k = 0
	m.StepsLeft = b - 1
	ab = Fn8754(m, c, e, e, k, k, k)
	a = m.M
	b = m.StepsLeft
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ab != 0 {
		goto j
	}
	if l&4 == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = ao - 4
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ap - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = aq - 4
	if K == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
d:
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
j:
	if 0 < e {
		goto k
	}
	H = l
l:
	am = H&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(am)
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	an = G | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(an)
	goto c
k:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l&2 != 0 {
		goto n
	}
	n = ac
o:
	s = e & 7
	if s == 0 {
		goto p
	}
	o = i
	p = n
	t = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ad)
	u = p + 2
	v = 1
	w = o + v
	x = t - v
	if x != 0 {
		o = w
		p = u
		t = x
		goto q
	}
	y = w
	z = u
	A = e & -8
r:
	if 8 <= uint32(e) {
		goto s
	}
t:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(e) {
		goto m
	}
	H = G
	goto l
n:
	n = d + 86
	goto o
p:
	y = i
	z = n
	A = e
	goto r
s:
	f = y
	g = z
	B = A + 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ae)
	C = 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+C))) = uint16(af)
	D = 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+C))))
	*(*uint16)(unsafe.Add(a, uint32(g+D))) = uint16(ag)
	E = 6
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+E))) = uint16(ah)
	j = 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+D))))
	*(*uint16)(unsafe.Add(a, uint32(g+j))) = uint16(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+E))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(al)
	F = B - j
	if j < F {
		f = f + j
		g = g + 16
		B = F
		goto u
	}
	goto t
i:
	N = 25902488
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = N
	at = 136
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	O = Fn8593(m, au, d+16)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto v
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aw&4 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	P = ax - 4
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ay - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+16))
	R = az - 4
	if R == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
e:
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aA)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
w:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if aB&4 == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	S = aC - 4
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aD - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	U = aE - 4
	if U == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	m.StepsLeft = b - 1
	av = Fn8750(m, h, O, 1)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn10532(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, U, c, D, g, q, E, F, r, G, s, V, H, f, W, X int32
	var h, I, J, Y, i, Z, d, t, u, K, v, w, j, L, x, aa int32
	var ab, k, ac, ad, ae, af, N, O, P, ag, l, ah, e, y, z, Q int32
	var A, B, n, R, C, ai, aj, o, S, T int32
	p = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	if l1 < p {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	g = p
	q = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto g
	}
	r = 0
h:
	G = r
	s = D + 16 + r<<4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	H = 1
	f = G + H
	switch V - H {
	case 0:
	default:
		G = f
		s = s + 16
		goto i
	case 4:
		goto j
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	m.StepsLeft = b - 1
	h = m.T0[X].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if J == I {
		goto l
	}
	N = J
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	m.StepsLeft = b - 1
	Fn8594(m, c+28, N, c+12, c+8, 2, c+16)
	a = m.M
	b = m.StepsLeft
n:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if O == 0 {
		goto o
	}
	S = O
p:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	T = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	m.StepsLeft = b - 1
	Fn8594(m, c+28, S, c+4, c, 0, c+16)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(D+g<<4)+12))
	if g < E {
		goto q
	}
	F = g
r:
	r = F
	goto h
q:
	F = E
	goto r
j:
	if f-1 < -1 {
		goto a
	}
	if l1 != q {
		g = f
		q = q + 1
		goto f
	}
	goto k
l:
	Y = 4
	i = c + 16
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z <= 0 {
		goto s
	}
t:
	k = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = k
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < ac {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 4771
	af = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	N = af
	goto m
s:
	m.StepsLeft = b - 1
	d = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 6326
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1056964608
	t = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	u = t * 12
	if u == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		goto x
	}
	w = v
y:
	j = w
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 0
	L = j + 12
	if uint32(L) < uint32(u+w) {
		j = L
		goto z
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(t), float32(0.5)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if x < ab {
		goto c
	}
	k = d
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	k = 0
	goto b
c:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto t
x:
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	goto c
w:
	K = 25542640
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	w = K
	goto y
u:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	P = 0
	ag = 4
	l = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if ah <= P {
		goto A
	}
B:
	o = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = o
	S = o
	goto p
A:
	m.StepsLeft = b - 1
	e = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1056964608
	y = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	z = y * 12
	if z == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	A = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A == 0 {
		goto E
	}
	B = A
F:
	n = B
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 0
	R = n + 12
	if uint32(R) < uint32(z+B) {
		n = R
		goto G
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+49)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(y), float32(0.5)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if C < aj {
		goto e
	}
	o = e
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
	o = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto B
E:
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
	goto e
D:
	Q = 25542640
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	B = Q
	goto F
}
func Fn10590(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, A, B, C, n, D, h, E, F, G, H, I, o, d, J int32
	var K, p, i, L, N, O, q, r, s, P, j, Q, t, R, S, T int32
	var U, u, e, V, W, v, k, X, Y, Z, aa, ab int32
	var l, w, f, x, y, g float64
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < A {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(l0)))
		C = *(*int32)(unsafe.Add(a, uint32(B)+32))
		m.StepsLeft = c - 1
		n = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l3))) = n
		if l2 != 0 {
			l = l1
		} else {
			l = base.F64_add(l1, base.F64_convert_i32_s(n))
		}
		D = m.G0
		h = D - 16
		m.G0 = h
		E = *(*int32)(unsafe.Add(a, uint32(l5)))
		if 0 < E {
		} else {
			w = float64(8.64e+07)
			f = base.F64_floor(base.F64_div(l, w))
			*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(l), base.F64_mul(f, w)))
			if base.F64_lt(f, float64(-2.147483648e+09))|base.F64_gt(f, float64(2.147483647e+09)) != 0 {
				*(*int32)(unsafe.Add(a, uint32(l5))) = 1
			} else {
				m.StepsLeft = c - 1
				Fn9384(m, base.I32_trunc_sat_f64_s(f), b+12, b+7, b+6, b+5, h+14, l5)
				a = m.M
				c = m.StepsLeft
			}
		}
		m.G0 = h + 16
		F = *(*int32)(unsafe.Add(a, uint32(l5)))
		if 0 < F {
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(b)+8))
			H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
			I = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
			o = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
			d = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if d&3 != 0 {
				i = 0
			} else {
				J = base.I32_rem_s(d, int32(100))
				if J != 0 {
					i = 12
				} else {
					K = base.I32_rem_s(d, int32(400))
					if K != 0 {
						p = 0
					} else {
						p = 12
					}
					i = p
				}
			}
			L = int32(*(*int8)(unsafe.Add(a, uint32(o+i)+uint32(_consts[189]))))
			N = *(*int32)(unsafe.Add(a, uint32(l0)))
			O = *(*int32)(unsafe.Add(a, uint32(N)+20))
			m.StepsLeft = c - 1
			q = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, d, o, I, H, G, L, l5)
			a = m.M
			c = m.StepsLeft
			r = *(*int32)(unsafe.Add(a, uint32(l3)))
			s = q - r
			*(*int32)(unsafe.Add(a, uint32(l4))) = s
			if base.B2i32(l2 == 0)|base.B2i32(q == r) != 0 {
			} else {
				x = base.F64_sub(l1, base.F64_convert_i32_s(s))
				P = m.G0
				j = P - 16
				m.G0 = j
				Q = *(*int32)(unsafe.Add(a, uint32(l5)))
				if 0 < Q {
				} else {
					y = float64(8.64e+07)
					g = base.F64_floor(base.F64_div(x, y))
					*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(x), base.F64_mul(g, y)))
					if base.F64_lt(g, float64(-2.147483648e+09))|base.F64_gt(g, float64(2.147483647e+09)) != 0 {
						*(*int32)(unsafe.Add(a, uint32(l5))) = 1
					} else {
						m.StepsLeft = c - 1
						Fn9384(m, base.I32_trunc_sat_f64_s(g), b+12, b+7, b+6, b+5, j+14, l5)
						a = m.M
						c = m.StepsLeft
					}
				}
				m.G0 = j + 16
				t = 0
				R = *(*int32)(unsafe.Add(a, uint32(l5)))
				if t < R {
				} else {
					S = *(*int32)(unsafe.Add(a, uint32(b)+8))
					T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
					U = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
					u = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
					e = *(*int32)(unsafe.Add(a, uint32(b)+12))
					if e&3 != 0 {
						k = t
					} else {
						V = base.I32_rem_s(e, int32(100))
						if V != 0 {
							k = 12
						} else {
							W = base.I32_rem_s(e, int32(400))
							if W != 0 {
								v = 0
							} else {
								v = 12
							}
							k = v
						}
					}
					X = int32(*(*int8)(unsafe.Add(a, uint32(k+u)+uint32(_consts[189]))))
					Y = *(*int32)(unsafe.Add(a, uint32(l0)))
					Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
					m.StepsLeft = c - 1
					aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, e, u, U, T, S, X, l5)
					a = m.M
					c = m.StepsLeft
					ab = *(*int32)(unsafe.Add(a, uint32(l3)))
					*(*int32)(unsafe.Add(a, uint32(l4))) = aa - ab
				}
			}
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn10784(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, e, o, J, K, L, p, c, h, N, q, O, r, P, s, Q int32
	var R, t, S, u, T, v, U, V, w, W, x, X, y, Y, f, Z int32
	var i, d, j, z, A, aa, k, B, ab, l, C, D, ac, E, n, ad int32
	var ae, F, af, G, ag, H, g int32
	I = m.G0
	e = I - 80
	m.G0 = e
	o = -1
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < J {
		g = o
		goto a
	}
	if l2 == 0 {
		goto j
	}
	if 0 <= l3 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	g = o
a:
	m.G0 = e + 80
	m.StepsLeft = b
	return g
g:
	m.StepsLeft = b - 1
	f = Fn9228(m, l0, l1, e+16, l4, l5)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if i < 0 {
		goto m
	}
	d = i >> 5
n:
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < j {
		goto b
	}
	z = 1
	A = 0
	if base.B2i32(l2 == A)&base.B2i32(l3 != A)|i&z != 0 {
		n = z
		goto h
	}
	if base.B2i32(l3 < d)|base.B2i32(d <= 0) != 0 {
		l = j
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if i&2 != 0 {
		goto o
	}
	k = aa
p:
	if k == l2 {
		l = j
		goto i
	}
	B = d << 1
	if B != 0 {
		goto q
	}
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l5)))
	l = ab
i:
	C = 0
	if base.B2i32(d < C)|base.B2i32(C < l) != 0 {
		goto b
	}
	if uint32(d) < uint32(l3) {
		goto s
	}
	if l3 == d {
		goto t
	}
	E = 15
u:
	n = E
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ad&4 == 0 {
		g = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	F = ae - 4
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	G = af - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		g = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	H = ag - 4
	if H == 25542640 {
		g = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	g = d
	goto a
k:
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25837860
	p = 16
	c = e + p
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if h&p == 0 {
		goto v
	}
c:
	goto g
j:
	if l3 != 0 {
		goto l
	}
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25837860
	goto g
v:
	if l2 == 0 {
		goto w
	}
	if l3 < 0 {
		goto x
	}
	if h&4 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = V - 4
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	x = W - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = X - 4
	if y == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	goto c
w:
	if h&4 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = N - 4
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = P - 4
	if s == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
e:
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Q)
	goto c
x:
	if h&4 == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = R - 4
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = T - 4
	if v == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
f:
	U = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
m:
	d = Z
	goto n
o:
	k = f + 6
	goto p
q:
	base.MemoryCopy(m, l2, k, B)
	goto r
s:
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+d<<1))) = uint16(D)
	ac = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ac == -124 {
		n = D
		goto h
	}
	goto b
t:
	E = -124
	goto u
}
func Fn10803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aH, c, aI, aJ, aK, aL, aM, e, H, aN, aO, aP, u, aQ, aR int32
	var aS, I, aT, aU, v, aV, J, K, aW, w, L, N, O, P, aX, Q int32
	var R, x, aY, S, f, T, aZ, a0, a1, y, a2, a3, a4, U, a5, a6 int32
	var z, a7, V, W, a8, A, X, Y, Z, aa, a9, ab, ac, B, ba, ad int32
	var i, j, ae, bb, bc, C, D, af, E, ag, ah, ai, k, aj, ak, al int32
	var h, l, F, n, am, an, o, G, p, ao, ap, aq, ar, d int32
	var bd, be, q, r, bf, as, at, au, av, aw, ax, ay, bg, bh, s, t float64
	var bi, az, aA, aB, aC, aD, aE, aF, bj, bk, bl, bm, aG float64
	g = 0
	aH = m.G0
	c = aH - 192
	m.G0 = c
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g < aI {
		d = g
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ != 2 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
	d = g
a:
	m.G0 = c + 192
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b - 1
	aL = Fn10799(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aM {
		d = g
		goto a
	}
	if aL&1 == 0 {
		goto m
	}
	e = c + 184
	H = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H < aN {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aQ == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aR != 1 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aS == 30 {
		goto d
	}
b:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
e:
	f = c + 176
	T = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T < aZ {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a0 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if a3 != 1 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if a4 == 30 {
		goto f
	}
c:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+180))
	j = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if j == 0 {
		goto n
	}
	if i == 0 {
		goto o
	}
	ae = 0
	if ae < j {
		goto p
	}
	ak = 0
q:
	if ak < i {
		goto r
	}
	al = ae
s:
	d = al
	goto a
j:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aK != 2 {
		goto l
	}
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
	d = g
	goto a
d:
	aT = *(*int32)(unsafe.Add(a, _consts[190]))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(aT+aU<<2)))
	if v != 0 {
		goto t
	}
	J = H
u:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if K == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = aW
	L = K
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O != 0 {
		goto w
	}
	P = 8637602
x:
	m.StepsLeft = b - 1
	aX = Fn1019(m, P, v, J)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if R != 0 {
		goto z
	}
	x = 8637602
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	m.StepsLeft = b - 1
	aY = Fn1018(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aY
	goto e
t:
	m.StepsLeft = b - 1
	aV = Fn1018(m, v)
	a = m.M
	b = m.StepsLeft
	J = aV
	goto u
h:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	goto e
w:
	P = O
	goto x
y:
	Q = L - 1
	if Q != 0 {
		w = w + 4
		L = Q
		goto v
	}
	goto h
z:
	x = R
	goto A
f:
	a5 = *(*int32)(unsafe.Add(a, _consts[190]))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(a5+a6<<2)))
	if z != 0 {
		goto B
	}
	V = T
C:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = a8
	X = W
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z != 0 {
		goto E
	}
	aa = 8637602
F:
	m.StepsLeft = b - 1
	a9 = Fn1019(m, aa, z, V)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if ac != 0 {
		goto H
	}
	B = 8637602
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	m.StepsLeft = b - 1
	ba = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ba
	goto g
B:
	m.StepsLeft = b - 1
	a7 = Fn1018(m, z)
	a = m.M
	b = m.StepsLeft
	V = a7
	goto C
i:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ad
	goto g
E:
	aa = Z
	goto F
G:
	ab = X - 1
	if ab != 0 {
		A = A + 4
		X = ab
		goto D
	}
	goto i
H:
	B = ac
	goto I
J:
	h = c + 88
	m.StepsLeft = b - 1
	Fn10802(m, h, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10802(m, c, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bd = *(*float64)(unsafe.Add(a, uint32(h)+8))
	be = *(*float64)(unsafe.Add(a, uint32(h)))
	l = c + 116
	F = -120
	q = bd
	r = be
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto L
	}
	ax = q
	ay = r
M:
	an = F + 8
	if an != 0 {
		l = l + 4
		F = an
		q = ax
		r = ay
		goto K
	}
	bg = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bh = *(*float64)(unsafe.Add(a, uint32(c)))
	o = c + 28
	G = -120
	s = bg
	t = bh
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		goto O
	}
	aE = s
	aF = t
P:
	ap = G + 8
	if ap != 0 {
		o = o + 4
		G = ap
		s = aE
		t = aF
		goto N
	}
	bj = *(*float64)(unsafe.Add(a, uint32(c)+88))
	bk = *(*float64)(unsafe.Add(a, uint32(c)+96))
	bl = *(*float64)(unsafe.Add(a, uint32(c)))
	bm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aG = base.F64_sub(base.F64_div(bj, bk), base.F64_div(bl, bm))
	if base.F64_lt(aG, float64(0)) != 0 {
		goto Q
	}
	aq = 0
R:
	if base.F64_gt(aG, float64(0)) != 0 {
		goto S
	}
	ar = aq
T:
	d = ar
	goto a
n:
	if i == 0 {
		goto J
	}
	d = -1
	goto a
o:
	d = 1
	goto a
p:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+176))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+184))
	C = bb
	D = bc
	af = j
	E = i
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	if E == 0 {
		d = ag
		goto a
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if ah < ai {
		goto V
	}
	if ai < ah {
		d = ag
		goto a
	}
	k = 1
	aj = af - k
	if aj != 0 {
		C = C + k
		D = D + k
		af = aj
		E = E - k
		goto U
	}
	ak = j
	goto q
V:
	d = -1
	goto a
r:
	al = -1
	goto s
L:
	bf = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	am = n >> 31
	m.StepsLeft = b - 1
	as = Fn1579(m, bf, base.F64_convert_i32_u(n^am-am))
	a = m.M
	b = m.StepsLeft
	if n < 0 {
		goto W
	}
	au = base.F64_mul(r, as)
	*(*float64)(unsafe.Add(a, uint32(h))) = au
	av = q
	aw = au
X:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	ax = av
	ay = aw
	goto M
W:
	at = base.F64_mul(q, as)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = at
	av = at
	aw = r
	goto X
O:
	bi = *(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[191])))
	ao = p >> 31
	m.StepsLeft = b - 1
	az = Fn1579(m, bi, base.F64_convert_i32_u(p^ao-ao))
	a = m.M
	b = m.StepsLeft
	if p < 0 {
		goto Y
	}
	aB = base.F64_mul(t, az)
	*(*float64)(unsafe.Add(a, uint32(c))) = aB
	aC = s
	aD = aB
Z:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	aE = aC
	aF = aD
	goto P
Y:
	aA = base.F64_mul(s, az)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aA
	aC = aA
	aD = t
	goto Z
Q:
	aq = -1
	goto R
S:
	ar = 1
	goto T
}
func Fn10805(m *base.Module, l0 int32, l1 float64) float64 {
	b := m.StepsLeft
	a := m.M
	var C, h, N, i, D, j, k, l, d, E, n, o, F, p, q, G int32
	var r, s, t, e, H, u, v, w, x, f, I, y, z, O int32
	var P, Q, J, K, L, R, S, c, g, T, U, V, W, X, Y, Z float64
	var aa, A, B float64
	C = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if h == C {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	if base.B2i32(i == 0)|base.B2i32(i != D) != 0 {
		n = i
		o = D
		goto b
	}
	j = h + 1
	k = 8408991
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if d == 0 {
		n = d
		o = l
		goto b
	}
	E = 1
	if d == l {
		j = j + E
		k = k + E
		goto f
	}
	n = d
	o = l
b:
	if n-o != 0 {
		c = l1
		goto c
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto g
	}
	J = l1
h:
	K = base.F64_add(J, float64(0.5))
	if base.F64_gt(K, float64(17)) != 0 {
		goto i
	}
	L = K
j:
	F = base.I32_trunc_sat_f64_s(L) << 3
	R = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[193])))
	S = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[194])))
	c = base.F64_mul(base.F64_add(R, S), float64(0.5))
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if p != 0 {
		goto k
	}
	V = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	W = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b
	return base.F64_div(base.F64_mul(c, V), W)
a:
	m.StepsLeft = b
	return B
l:
	X = *(*float64)(unsafe.Add(a, uint32(l0)+168))
	Y = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	Z = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	aa = *(*float64)(unsafe.Add(a, uint32(l0)+176))
	A = base.F64_sub(base.F64_mul(base.F64_add(l1, X), base.F64_div(Y, Z)), aa)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if O != 1 {
		B = A
		goto a
	}
	if base.F64_eq(A, float64(0)) != 0 {
		goto m
	}
	B = base.F64_div(float64(1), A)
	goto a
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if N == 0 {
		goto l
	}
	P = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	Q = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	c = base.F64_div(base.F64_mul(l1, P), Q)
	goto c
g:
	J = base.F64_neg(l1)
	goto h
i:
	L = float64(17)
	goto j
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	if base.B2i32(q == 0)|base.B2i32(q != G) != 0 {
		u = q
		v = G
		goto d
	}
	r = p + 1
	s = 8408991
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if e == 0 {
		u = e
		v = t
		goto d
	}
	H = 1
	if e == t {
		r = r + H
		s = s + H
		goto n
	}
	u = e
	v = t
d:
	if u-v != 0 {
		B = c
		goto a
	}
	if base.F64_lt(c, float64(0)) != 0 {
		goto o
	}
	g = c
p:
	if base.F64_ge(g, float64(55.8)) != 0 {
		goto q
	}
	w = 18
	x = C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(uint32(w+x) >> 1)
	T = *(*float64)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[193])))
	if base.F64_lt(g, T) == 0 {
		goto s
	}
	y = f
	z = x
t:
	if z < y {
		w = y
		x = z
		goto r
	}
u:
	m.StepsLeft = b
	return base.F64_convert_i32_u(f)
o:
	g = base.F64_neg(c)
	goto p
q:
	m.StepsLeft = b
	return float64(17)
s:
	I = f + 1
	U = *(*float64)(unsafe.Add(a, uint32(I<<3)+uint32(_consts[193])))
	if base.F64_gt(g, U) == 0 {
		goto u
	}
	y = w
	z = I
	goto t
m:
	m.StepsLeft = b
	return math.Float64frombits(uint64(0x7ff0000000000000))
}
func Fn10806(m *base.Module, l0 int32, l1 float64) float64 {
	b := m.StepsLeft
	a := m.M
	var d, e, j, A, k, l, n, f, B, o, p, C, q, D, r, s int32
	var t, g, E, u, v, w, x, h, F, y, z, L int32
	var G, H, I, N, O, P, Q, c, i, R, S, T, U, J, V, W float64
	var X, Y, K float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if d|e != 0 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if L == 1 {
		goto e
	}
	J = l1
f:
	V = *(*float64)(unsafe.Add(a, uint32(l0)+176))
	W = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	X = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	Y = *(*float64)(unsafe.Add(a, uint32(l0)+168))
	K = base.F64_sub(base.F64_mul(base.F64_add(J, V), base.F64_div(W, X)), Y)
g:
	m.StepsLeft = b
	return K
d:
	if e != 0 {
		goto h
	}
	P = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	Q = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	c = base.F64_div(base.F64_mul(l1, P), Q)
a:
	if d != 0 {
		goto i
	}
	T = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	U = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b
	return base.F64_div(base.F64_mul(c, T), U)
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	if base.B2i32(j == 0)|base.B2i32(j != A) != 0 {
		o = j
		p = A
		goto b
	}
	k = e + 1
	l = 8408991
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if f == 0 {
		o = f
		p = n
		goto b
	}
	B = 1
	if f == n {
		k = k + B
		l = l + B
		goto j
	}
	o = f
	p = n
b:
	if o-p != 0 {
		c = l1
		goto a
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto k
	}
	G = l1
l:
	H = base.F64_add(G, float64(0.5))
	if base.F64_gt(H, float64(17)) != 0 {
		goto m
	}
	I = H
n:
	C = base.I32_trunc_sat_f64_s(I) << 3
	N = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	O = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[194])))
	c = base.F64_mul(base.F64_add(N, O), float64(0.5))
	goto a
k:
	G = base.F64_neg(l1)
	goto l
m:
	I = float64(17)
	goto n
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	if base.B2i32(q == 0)|base.B2i32(q != D) != 0 {
		u = q
		v = D
		goto c
	}
	r = d + 1
	s = 8408991
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if g == 0 {
		u = g
		v = t
		goto c
	}
	E = 1
	if g == t {
		r = r + E
		s = s + E
		goto o
	}
	u = g
	v = t
c:
	if u-v != 0 {
		K = c
		goto g
	}
	if base.F64_lt(c, float64(0)) != 0 {
		goto p
	}
	i = c
q:
	if base.F64_ge(i, float64(55.8)) != 0 {
		goto r
	}
	w = 0
	x = 18
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(uint32(w+x) >> 1)
	R = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[193])))
	if base.F64_lt(i, R) == 0 {
		goto t
	}
	y = h
	z = w
u:
	if z < y {
		w = z
		x = y
		goto s
	}
v:
	m.StepsLeft = b
	return base.F64_convert_i32_u(h)
p:
	i = base.F64_neg(c)
	goto q
r:
	m.StepsLeft = b
	return float64(17)
t:
	F = h + 1
	S = *(*float64)(unsafe.Add(a, uint32(F<<3)+uint32(_consts[193])))
	if base.F64_gt(i, S) == 0 {
		goto v
	}
	y = x
	z = F
	goto u
e:
	if base.F64_eq(l1, float64(0)) == 0 {
		J = base.F64_div(float64(1), l1)
		goto f
	}
	m.StepsLeft = b
	return math.Float64frombits(uint64(0x7ff0000000000000))
}
func Fn10846(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var h, i int64
	var j, k int32
	var l, b, e, d, n, a, f, c, o, p, q, r, g, s float64
	h = base.I64_reinterpret_f64(l0)
	j = base.I32_wrap_i64(int64(uint64(h) >> 32))
	k = base.B2i32(uint32(j&2147483640) < 1072010280)
	if k == 0 {
		if h < 0 {
			l = base.F64_neg(l1)
		} else {
			l = l1
		}
		b = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), l))
		e = float64(0)
	} else {
		b = l0
		e = l1
	}
	d = base.F64_mul(b, b)
	n = base.F64_mul(b, d)
	a = base.F64_mul(d, d)
	f = base.F64_add(base.F64_mul(n, float64(0.3333333333333341)), base.F64_add(e, base.F64_mul(d, base.F64_add(e, base.F64_mul(n, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(d, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605)))))))))
	c = base.F64_add(b, f)
	if k == 0 {
		o = base.F64_convert_i32_s(l2)
		p = base.F64_sub(b, base.F64_sub(base.F64_div(base.F64_mul(c, c), base.F64_add(c, o)), f))
		return base.F64_mul(base.F64_sub(o, base.F64_add(p, p)), base.F64_convert_i32_s(1-int32(uint32(j)>>30)&2))
	}
	if l2 != 1 {
		q = base.F64_div(float64(-1), c)
		i = -4294967296
		r = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & i)
		g = base.F64_reinterpret_i64(base.I64_reinterpret_f64(q) & i)
		s = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_add(base.F64_mul(r, g), float64(1)), base.F64_mul(base.F64_sub(f, base.F64_sub(r, b)), g))), g)
	} else {
		s = c
	}
	return s
}
func Fn10916(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, c, f, q, r, g, s, j, t, u, v, w, d, k, x int32
	var y, h, l, z, n, o, A, e int32
	i = 0
	p = m.G0
	c = p - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(base.B2i32(g == 25454080)|base.B2i32(g == 25454032) == i)&base.B2i32(g != 25454056) == i {
		goto d
	}
	if g == 25489056 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+24)))
	d = w
b:
	if l3 == -1 {
		goto f
	}
	if uint64(base.I64_extend_i32_u(d)) < uint64(l3<<(uint(l10)%64)+l2) {
		goto g
	}
	o = base.I32_wrap_i64(l3)
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(A)
	e = 1
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f+40))))
	if s&8 == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(f+24)))
		d = t
		goto b
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 602, j, 1)
	a = m.M
	b = m.StepsLeft
	e = j
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(f+16)))
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	d = v
	goto b
c:
	if l9&d != 0 {
		goto i
	}
	o = int32(uint32(d-base.I32_wrap_i64(l2)) >> (uint(l6) % 32))
	goto h
f:
	if uint64(base.I64_extend_i32_u(d)) < uint64(l2) {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	l = 0
	if base.B2i32(base.B2i32(h == 25454080)|base.B2i32(h == 25454032) == l)&base.B2i32(h != 25454056) == l {
		goto k
	}
	if h != 25489056 {
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(n)
	e = n
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = l7
	m.StepsLeft = b - 1
	Fn11038(m, l0, 608, c, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k+40))))
	if z&16 != 0 {
		goto l
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l7
	m.StepsLeft = b - 1
	Fn11038(m, l0, 609, c+32, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l7
	m.StepsLeft = b - 1
	Fn11038(m, l0, 607, c+16, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
}
func Fn11067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, h, k, o, B, C, D, E, F, e, p, G, q, H, I, J int32
	var K, L, N, c, l, O, r, P, s, t, Q, R, u, v, S, T int32
	var g, d, w, U, V, W, x, y, X, Y, Z, aa, f, z, n int32
	var j, ab, i, ac int64
	A = m.G0
	h = A - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j&-4294967296 != -498216206336 {
		i = j
		goto d
	}
	k = base.I32_wrap_i64(j)
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 25361976 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if D&48 != 0 {
		i = j
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F != 25437567 {
		i = j
		goto d
	}
	e = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if G&48 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if H != 25437567 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+672))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if J == L {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if N != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	l = c & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O != 0 {
		g = c
		goto b
	}
	r = l - -64
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(c)>>6)&16380-256)))))
	s = int32(uint32(c) >> 3)
	if int32(uint32(P)>>(uint(s)%32))&1 != 0 {
		g = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+32))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if Q != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if R == 1 {
		g = c
		goto b
	}
	u = 1
	v = s&131071 + u
	S = 0
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(T)>>(uint(v)%32))&u == S {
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
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 25361976 {
		z = d
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	i = ab
d:
	x = 0
	if 18446743528248705024 <= uint64(i) {
		goto p
	}
	y = x
q:
	switch y {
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
	*(*int32)(unsafe.Add(a, _consts[112])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return n
f:
	ac = *(*int64)(unsafe.Add(a, uint32(z+16)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	n = 1
	goto e
g:
	z = k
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
	w = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, w, 1)
	a = m.M
	b = m.StepsLeft
	n = w
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(h))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, h, 2)
	a = m.M
	b = m.StepsLeft
	n = x
	goto e
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	X = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = aa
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
	y = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto q
}
func Fn11139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	a := m.M
	var x, b, y, z, A, B, C, e, D, f, g, q, r, c, n, s int32
	var t, u, h, i, v, j, o, p, w, k, l int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = x
	b = l0 - l3
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+764)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = C
	e = l0 - l2
	D = *(*int32)(unsafe.Add(a, uint32(b)+752))
	f = e + D<<5
	E = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	g = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if g == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+752))
	r = 0
	if g != 1 {
		goto b
	}
	p = r
c:
	w = 5
	k = e + (p+q+1)&3<<(uint(w)%32)
	l = l1 - -64 + p<<(uint(w)%32)
	R = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = U
a:
	m.StepsLeft = d
	return
b:
	c = l1 + 96
	n = r
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	s = n + q
	t = 3
	u = 5
	h = e + (s+1)&t<<(uint(u)%32)
	i = c - 32
	I = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = L
	v = 2
	j = e + (s+v)&t<<(uint(u)%32)
	N = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(j))) = Q
	o = n + v
	if g&-2 != o {
		c = c - -64
		n = o
		goto d
	}
	if g&1 == 0 {
		goto a
	}
	p = o
	goto c
}
