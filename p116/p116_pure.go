//go:build !arm64 && !amd64

package p116

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p115"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn381(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, f, g, c, h, w, x, y, i, j, z, A, B, C int32
	var D, E, k, l, d, n, F, G, H, o, I, J, K, L, p, q int32
	var e, r, N, O, P, s, Q int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	switch t - 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
a:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if C != 1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto k
	}
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != 0 {
		goto m
	}
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if J == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if K == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if q != 0 {
		goto o
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Q != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = g + 8
	h = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if w == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if x == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
f:
	i = h - 1
	if i != 0 {
		c = c + 16
		h = i
		goto s
	}
	j = g
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = v
	goto e
k:
	d = k + 8
	n = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if F == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if G == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
g:
	o = n - 1
	if o != 0 {
		d = d + 16
		n = o
		goto t
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	e = p
	r = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if N == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if O == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
h:
	s = r - 1
	if s != 0 {
		e = e + 16
		r = s
		goto u
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn440(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, h, Y, t, i, u, A, B, c, Z, j, aa, ab, C, ac, e int32
	var D, v, ad, ae, E, af, n, ag, ah, o, F, G, ai, w, H, I int32
	var J, aj, k, x, d, f, l, p, q, K, y, g, L, N, O, P int32
	var Q, R, S, r, T, s, ak, al, z, U, V, W, am int32
	_, _ = Y, ai
	X = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	Y = base.B2i32(10 < uint32(h))
	if 10 < uint32(h) {
		goto h
	}
	t = h
i:
	if t == 0 {
		goto j
	}
	i = l1 + 120
	u = l1 + 196
	if 10 < uint32(h) {
		goto k
	}
	A = u
l:
	B = t - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	c = l1 + 116
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(h) {
		goto m
	}
	j = c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = B << 3
	if C != 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if 10 < uint32(e) {
		goto q
	}
	D = e
r:
	if D != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if v == ad {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = v + 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	af = *(*int32)(unsafe.Add(a, uint32(E)+16))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag+int32(uint32(n)>>5)&6))))
	o = *(*int32)(unsafe.Add(a, uint32(af+(n&63+ah)<<2)))
	if o&1073741568 == 55552 {
		goto s
	}
	if o&1073741312 == 55296 {
		goto t
	}
	F = 0
u:
	G = F | n
v:
	ai = base.B2i32(10 < uint32(e))
	if 10 < uint32(e) {
		goto w
	}
	w = u
x:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 10 < uint32(e) {
		goto y
	}
	I = 10
z:
	if H != I {
		goto A
	}
	aj = m.G0
	k = aj - 16
	m.G0 = k
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(d) {
		goto B
	}
	f = d
C:
	if f == -1 {
		goto f
	}
	if f != 0 {
		goto D
	}
	l = 0
E:
	if l == -1 {
		goto f
	}
	p = l + 1
	if uint32(p) < uint32(f) {
		goto F
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	K = 10
	if uint32(d) <= uint32(K) {
		goto G
	}
	y = d
H:
	if 10 <= uint32(l) {
		goto I
	}
	if 11 <= uint32(d) {
		goto J
	}
c:
	m.G0 = k + 16
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	z = i
	U = ak
	V = al
K:
	W = V + U<<3
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	m.StepsLeft = b
	return
h:
	t = X
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
k:
	A = i
	goto l
m:
	j = Z
	goto n
o:
	base.MemoryCopy(m, j, j+8, C)
	goto p
q:
	D = ac
	goto r
s:
	G = n | -16777216
	goto v
t:
	F = o << 24
	goto u
w:
	w = i
	goto x
y:
	I = e
	goto z
A:
	if 10 < uint32(e) {
		goto L
	}
	J = c
M:
	z = w
	U = H
	V = J
	goto K
L:
	J = ae
	goto M
a:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto c
g:
	T = d << 3
	if T == 0 {
		s = r
		goto a
	}
	base.MemoryCopy(m, r, c, T)
	s = r
	goto a
J:
	R = x << 3
	if R != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	S = y << 3
	if base.B2i32(536870911 < uint32(d))|base.B2i32(2147483645 <= uint32(S)) == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, k+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	f = x
	goto C
D:
	l = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(f)) % 32))
	goto E
G:
	y = K
	goto H
I:
	if d == p {
		goto c
	}
	if 536870910 < uint32(l) {
		goto d
	}
	g = p << 3
	if 2147483644 < uint32(g) {
		goto d
	}
	if uint32(d) < 11 {
		goto Q
	}
	if 536870911 < uint32(d) {
		goto d
	}
	if uint32(y<<3) < 2147483645 {
		goto R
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
	Fn193(m, 4, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Q = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		r = Q
		goto g
	}
	goto b
R:
	if g == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	P = Fn1064(m, q, g)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto b
	}
	s = P
	goto a
Q:
	if g == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	L = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto b
	}
	r = L
	goto g
T:
	N = 0
	m.StepsLeft = b - 1
	O = Fn10868(m, 4, N)
	a = m.M
	b = m.StepsLeft
	if O == N {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	s = O
	goto a
N:
	base.MemoryCopy(m, c, q, R)
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, o, p, i, q, ai, R, aj, r, z, S, A, T, U, V, W int32
	var j, s, ak, X, al, t, B, Y, C, D, Z, aa, k, u, am, ab int32
	var an, v, E, ac, F, G, ad, e, ao, l, H, c, ap, I, n, J int32
	var f, w, ae, K, af, L, ag, x, y, N, O, P, Q, g, h, aq int32
	var d int32
	_, _, _, _ = ai, ak, am, ap
	ah = m.G0
	o = ah - 16
	m.G0 = o
	p = 1
	if uint32(l1) < 33 {
		d = p
		goto a
	}
	switch l0 - 1 {
	case 0:
		goto f
	case 1, 2:
		goto g
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	q = 32
	ai = base.B2i32(uint32(q) < uint32(i))
	if uint32(q) < uint32(i) {
		goto h
	}
	R = q
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(q) < uint32(i) {
		goto j
	}
	r = i
k:
	if uint32(l1) <= uint32(R-r) {
		d = p
		goto a
	}
	z = r + l1
	if uint32(z) < uint32(r) {
		goto l
	}
	S = 0
	if 2 <= uint32(z) {
		goto m
	}
	A = S
n:
	if A != -1 {
		G = A
		goto c
	}
	d = S
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return d
c:
	ad = o + 8
	e = G + 1
	ao = m.G0
	l = ao - 16
	m.G0 = l
	H = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	ap = base.B2i32(32 < uint32(c))
	if 32 < uint32(c) {
		goto o
	}
	I = c
p:
	if uint32(I) <= uint32(e) {
		goto q
	}
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if uint32(l2) < 1025 {
		goto r
	}
	D = int32(uint32(l2) >> 3)
s:
	if uint32(D) <= 16 {
		goto t
	}
	Z = D
u:
	aa = Z + l1
	k = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	u = 32
	am = base.B2i32(uint32(u) < uint32(k))
	if uint32(u) < uint32(k) {
		goto v
	}
	ab = u
w:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(u) < uint32(k) {
		goto x
	}
	v = k
y:
	if uint32(aa) <= uint32(ab-v) {
		d = p
		goto a
	}
	E = v + aa
	if uint32(E) < uint32(v) {
		goto z
	}
	ac = 0
	if 2 <= uint32(E) {
		goto A
	}
	F = ac
B:
	if F == -1 {
		d = ac
		goto a
	}
	G = F
	goto c
f:
	T = 8
	U = int32(uint32(l2) >> 4)
	if uint32(U) <= uint32(T) {
		goto C
	}
	V = U
D:
	W = V + l1
	j = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	s = 32
	ak = base.B2i32(uint32(s) < uint32(j))
	if uint32(s) < uint32(j) {
		goto E
	}
	X = s
F:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(s) < uint32(j) {
		goto G
	}
	t = j
H:
	if uint32(W) <= uint32(X-t) {
		d = p
		goto a
	}
	B = t + W
	if uint32(B) < uint32(t) {
		goto I
	}
	Y = 0
	if 2 <= uint32(B) {
		goto J
	}
	C = Y
K:
	if C != -1 {
		G = C
		goto c
	}
	d = Y
	goto a
h:
	R = i
	goto i
j:
	r = aj
	goto k
l:
	d = 0
	goto a
m:
	A = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(z-1)) % 32))
	goto n
C:
	V = T
	goto D
E:
	X = j
	goto F
G:
	t = al
	goto H
I:
	d = 0
	goto a
J:
	C = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(B-1)) % 32))
	goto K
r:
	D = l2
	goto s
t:
	Z = 16
	goto u
v:
	ab = k
	goto w
x:
	v = an
	goto y
z:
	d = 0
	goto a
A:
	F = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(E-1)) % 32))
	goto B
L:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = base.B2i32(aq == -2147483647)
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	m.G0 = l + 16
	goto L
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l3))) = Q
	g = P
	h = -2147483647
	goto b
o:
	I = H
	goto p
q:
	if 32 < uint32(c) {
		goto M
	}
	n = 32
N:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 33 <= uint32(e) {
		goto O
	}
	ae = -2147483647
	if uint32(c) < 33 {
		N = c
		O = ae
		goto e
	}
	K = H << 1
	if K != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = H
	af = n << 1
	if base.B2i32(uint32(af) < 2147483647)&base.B2i32(0 <= n) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, l+8, 25311832, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	n = c
	goto N
e:
	g = N
	h = O
	goto b
R:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	N = K
	O = ae
	goto e
S:
	if 2147483646 < uint32(f) {
		goto T
	}
	if 33 <= uint32(c) {
		goto U
	}
	m.StepsLeft = b - 1
	x = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto V
	}
W:
	g = f
	h = 2
	goto b
O:
	if e == c {
		N = c
		O = -2147483647
		goto e
	}
	f = e << 1
	w = 0
	if w <= e {
		goto S
	}
	g = f
	h = w
	goto b
P:
	base.MemoryCopy(m, l3, J, K)
	goto Q
T:
	g = f
	h = w
	goto b
V:
	y = c << 1
	if y == 0 {
		P = y
		Q = x
		goto d
	}
	base.MemoryCopy(m, x, l3, y)
	P = y
	Q = x
	goto d
U:
	L = n << 1
	if base.B2i32(n < 0)|base.B2i32(2147483647 <= uint32(L)) != 0 {
		g = L
		h = w
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn1064(m, J, f)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto W
	}
	P = L
	Q = ag
	goto d
}
func Fn623(m *base.Module, l0 int32, l1 int64) {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var by, b, c, bz, bA, F, r, bB, bC, bD, G, bE, bF, s, bG, H int32
	var I, J, K, bH, bI, t, bJ, L, N, O, P, bK, bL, u, bM, Q int32
	var R, S, v, bN, T, U, V, W, bO, bP, n, bQ, X, Y, Z, bR int32
	var aa, ab, ac, ad, bS, bT, w, bU, ae, af, ag, o, bV, ah, ai, aj int32
	var bW, ak, al, am, an, bX, bY, j, bZ, ao, ap, aq, b0, ar, as, at int32
	var b1, au, av, aw, ax, b2, b3, e, d, b4, b5, ay, x, b6, b7, b8 int32
	var az, b9, ca, y, cb, aA, aB, aC, aD, cc, cd, z, ce, aE, aF, aG int32
	var aH, cf, cg, A, ch, aI, aJ, aK, B, ci, aL, aM, aN, aO, cj, ck int32
	var p, cl, aP, aQ, aR, cm, aS, aT, aU, aV, cn, co, C, cp, aW, aX int32
	var aY, q, cq, aZ, a0, a1, cr, a2, a3, a4, a5, cs, ct, k, cu, a6 int32
	var a7, a8, cv, a9, ba, bb, cw, bc, bd, be, bf, cx, cy, f, i, l int32
	var cz, bg, bh, bi, cA, bj, bk, bl, cB, bm, bn, bo, bp, cC, cD, bq int32
	var g, br, bs, bt, D, cE int32
	var bu, bv, E, bw, bx int64
	by = m.G0
	b = by - 32
	m.G0 = b
	if uint64(l1) <= 4294967295 {
		c = base.I32_wrap_i64(l1)
		if uint32(c) <= 999999 {
			if uint32(c) <= 9999 {
				if uint32(c) <= 99 {
					if uint32(c) <= 9 {
						bz = c | 48
						*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bz)
						e = b + 1
					} else {
						bA = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bA)
						e = b + 2
					}
				} else {
					F = c & 65535
					r = base.I32_div_u_s(F, int32(100))
					if uint32(c) <= 999 {
						bB = r | 48
						*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bB)
						bC = base.I32_rem_u_s(F, int32(100))
						bD = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<1)+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bD)
						e = b + 3
					} else {
						G = 1
						bE = int32(*(*uint16)(unsafe.Add(a, uint32(r<<(uint(G)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bE)
						bF = int32(*(*uint16)(unsafe.Add(a, uint32((c-r*100)&65535<<(uint(G)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bF)
						e = b + 4
					}
				}
			} else {
				s = base.I32_div_u_s(c, int32(10000))
				if uint32(c) <= 99999 {
					bG = s | 48
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bG)
					H = base.I32_rem_u_s(c, int32(10000))
					I = 100
					J = base.I32_div_u_s(H, I)
					K = 1
					bH = int32(*(*uint16)(unsafe.Add(a, uint32(J<<(uint(K)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bH)
					bI = int32(*(*uint16)(unsafe.Add(a, uint32((H-J*I)&65535<<(uint(K)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bI)
					e = b + 5
				} else {
					t = 1
					bJ = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(t)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bJ)
					L = c - s*10000
					N = 65535
					O = 100
					P = base.I32_div_u_s(L&N, O)
					bK = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(t)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bK)
					bL = int32(*(*uint16)(unsafe.Add(a, uint32((L-P*O)&N<<(uint(t)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bL)
					e = b + 6
				}
			}
		} else {
			if uint32(c) <= 99999999 {
				u = base.I32_div_u_s(c, int32(1000000))
				if uint32(c) <= 9999999 {
					bM = u + 48
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bM)
					Q = base.I32_rem_u_s(c, int32(1000000))
					R = 10000
					S = base.I32_div_u_s(Q, R)
					v = 1
					bN = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(v)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bN)
					T = Q - S*R
					U = 65535
					V = 100
					W = base.I32_div_u_s(T&U, V)
					bO = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(v)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bO)
					bP = int32(*(*uint16)(unsafe.Add(a, uint32((T-W*V)&U<<(uint(v)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bP)
					e = b + 7
				} else {
					n = 1
					bQ = int32(*(*uint16)(unsafe.Add(a, uint32(u<<(uint(n)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bQ)
					X = c - u*1000000
					Y = 10000
					Z = base.I32_div_u_s(X, Y)
					bR = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(n)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bR)
					aa = X - Z*Y
					ab = 65535
					ac = 100
					ad = base.I32_div_u_s(aa&ab, ac)
					bS = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<(uint(n)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bS)
					bT = int32(*(*uint16)(unsafe.Add(a, uint32((aa-ad*ac)&ab<<(uint(n)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bT)
					e = b + 8
				}
			} else {
				w = base.I32_div_u_s(c, int32(100000000))
				if uint32(c) <= 999999999 {
					bU = w | 48
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bU)
					ae = base.I32_rem_u_s(c, int32(100000000))
					af = 1000000
					ag = base.I32_div_u_s(ae, af)
					o = 1
					bV = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<(uint(o)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bV)
					ah = ae - ag*af
					ai = 10000
					aj = base.I32_div_u_s(ah, ai)
					bW = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<(uint(o)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bW)
					ak = ah - aj*ai
					al = 65535
					am = 100
					an = base.I32_div_u_s(ak&al, am)
					bX = int32(*(*uint16)(unsafe.Add(a, uint32(an<<(uint(o)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bX)
					bY = int32(*(*uint16)(unsafe.Add(a, uint32((ak-an*am)&al<<(uint(o)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(bY)
					e = b + 9
				} else {
					j = 1
					bZ = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(j)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bZ)
					ao = c - w*100000000
					ap = 1000000
					aq = base.I32_div_u_s(ao, ap)
					b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(j)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(b0)
					ar = ao - aq*ap
					as = 10000
					at = base.I32_div_u_s(ar, as)
					b1 = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(j)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(b1)
					au = ar - at*as
					av = 65535
					aw = 100
					ax = base.I32_div_u_s(au&av, aw)
					b2 = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<(uint(j)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(b2)
					b3 = int32(*(*uint16)(unsafe.Add(a, uint32((au-ax*aw)&av<<(uint(j)%32))+uint32(_consts[0]))))
					*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(b3)
					e = b + 10
				}
			}
		}
		bq = e
	} else {
		if 10000000000 <= uint64(l1) {
			bu = 10000000000
			bv = base.I64_div_u_s(l1, bu)
			d = base.I32_wrap_i64(bv)
			if uint32(d) <= 999999 {
				if uint32(d) <= 9999 {
					if uint32(d) <= 99 {
						if uint32(d) <= 9 {
							b4 = d | 48
							*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b4)
							f = b + 1
						} else {
							b5 = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[0]))))
							*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(b5)
							f = b + 2
						}
					} else {
						ay = d & 65535
						x = base.I32_div_u_s(ay, int32(100))
						if uint32(d) <= 999 {
							b6 = x | 48
							*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b6)
							b7 = base.I32_rem_u_s(ay, int32(100))
							b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[0]))))
							*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(b8)
							f = b + 3
						} else {
							az = 1
							b9 = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(az)%32))+uint32(_consts[0]))))
							*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(b9)
							ca = int32(*(*uint16)(unsafe.Add(a, uint32((d-x*100)&65535<<(uint(az)%32))+uint32(_consts[0]))))
							*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ca)
							f = b + 4
						}
					}
				} else {
					y = base.I32_div_u_s(d, int32(10000))
					if uint32(d) <= 99999 {
						cb = y | 48
						*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cb)
						aA = base.I32_rem_u_s(d, int32(10000))
						aB = 100
						aC = base.I32_div_u_s(aA, aB)
						aD = 1
						cc = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(aD)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(cc)
						cd = int32(*(*uint16)(unsafe.Add(a, uint32((aA-aC*aB)&65535<<(uint(aD)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(cd)
						f = b + 5
					} else {
						z = 1
						ce = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(z)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ce)
						aE = d - y*10000
						aF = 65535
						aG = 100
						aH = base.I32_div_u_s(aE&aF, aG)
						cf = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(z)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cf)
						cg = int32(*(*uint16)(unsafe.Add(a, uint32((aE-aH*aG)&aF<<(uint(z)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cg)
						f = b + 6
					}
				}
			} else {
				if uint32(d) <= 99999999 {
					A = base.I32_div_u_s(d, int32(1000000))
					if uint32(d) <= 9999999 {
						ch = A + 48
						*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ch)
						aI = base.I32_rem_u_s(d, int32(1000000))
						aJ = 10000
						aK = base.I32_div_u_s(aI, aJ)
						B = 1
						ci = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(B)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ci)
						aL = aI - aK*aJ
						aM = 65535
						aN = 100
						aO = base.I32_div_u_s(aL&aM, aN)
						cj = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(B)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(cj)
						ck = int32(*(*uint16)(unsafe.Add(a, uint32((aL-aO*aN)&aM<<(uint(B)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(ck)
						f = b + 7
					} else {
						p = 1
						cl = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(p)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(cl)
						aP = d - A*1000000
						aQ = 10000
						aR = base.I32_div_u_s(aP, aQ)
						cm = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(p)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cm)
						aS = aP - aR*aQ
						aT = 65535
						aU = 100
						aV = base.I32_div_u_s(aS&aT, aU)
						cn = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<(uint(p)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cn)
						co = int32(*(*uint16)(unsafe.Add(a, uint32((aS-aV*aU)&aT<<(uint(p)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(co)
						f = b + 8
					}
				} else {
					C = base.I32_div_u_s(d, int32(100000000))
					if uint32(d) <= 999999999 {
						cp = C | 48
						*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cp)
						aW = base.I32_rem_u_s(d, int32(100000000))
						aX = 1000000
						aY = base.I32_div_u_s(aW, aX)
						q = 1
						cq = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(q)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(cq)
						aZ = aW - aY*aX
						a0 = 10000
						a1 = base.I32_div_u_s(aZ, a0)
						cr = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<(uint(q)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(cr)
						a2 = aZ - a1*a0
						a3 = 65535
						a4 = 100
						a5 = base.I32_div_u_s(a2&a3, a4)
						cs = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<(uint(q)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(cs)
						ct = int32(*(*uint16)(unsafe.Add(a, uint32((a2-a5*a4)&a3<<(uint(q)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(ct)
						f = b + 9
					} else {
						k = 1
						cu = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(k)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(cu)
						a6 = d - C*100000000
						a7 = 1000000
						a8 = base.I32_div_u_s(a6, a7)
						cv = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<(uint(k)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cv)
						a9 = a6 - a8*a7
						ba = 10000
						bb = base.I32_div_u_s(a9, ba)
						cw = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<(uint(k)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cw)
						bc = a9 - bb*ba
						bd = 65535
						be = 100
						bf = base.I32_div_u_s(bc&bd, be)
						cx = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<(uint(k)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(cx)
						cy = int32(*(*uint16)(unsafe.Add(a, uint32((bc-bf*be)&bd<<(uint(k)%32))+uint32(_consts[0]))))
						*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(cy)
						f = b + 10
					}
				}
			}
			E = l1 - bv*bu
			i = f
		} else {
			E = l1
			i = b
		}
		bw = 100000000
		bx = base.I64_div_u_s(E, bw)
		l = 1
		cz = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bx)<<(uint(l)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cz)
		bg = base.I32_wrap_i64(E - bx*bw)
		bh = 1000000
		bi = base.I32_div_u_s(bg, bh)
		cA = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<(uint(l)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(cA)
		bj = bg - bi*bh
		bk = 10000
		bl = base.I32_div_u_s(bj, bk)
		cB = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<(uint(l)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cB)
		bm = bj - bl*bk
		bn = 65535
		bo = 100
		bp = base.I32_div_u_s(bm&bn, bo)
		cC = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(l)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(cC)
		cD = int32(*(*uint16)(unsafe.Add(a, uint32((bm-bp*bo)&bn<<(uint(l)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(cD)
		bq = i + 10
	}
	g = bq - b
	if uint32(g) < 2147483639 {
		if uint32(g) <= 10 {
			*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(g)
			D = l0
		} else {
			br = 2147483640
			bs = g & br
			m.StepsLeft = h - 1
			bt = Fn909(m, bs+8)
			a = m.M
			h = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bs - br
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
			*(*int32)(unsafe.Add(a, uint32(l0))) = bt
			D = bt
		}
		if g != 0 {
			base.MemoryCopy(m, D, b, g)
		} else {
		}
		cE = 0
		*(*uint8)(unsafe.Add(a, uint32(D+g))) = uint8(cE)
		m.G0 = b + 32
		m.StepsLeft = h
		return
	}
	m.StepsLeft = h - 1
	Fn155(m, 8493326)
	a = m.M
	h = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn975(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, c, h, i, j, f, q, k, r, l, g, n, s, o, t int32
	var u, v, d int32
	e = l1
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(e)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i - 1 | i
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + q
	k = 0
e:
	if k != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = r
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == g {
		goto b
	}
	n = e & 255
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if n == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	d = n
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	o = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+15, o)
	a = m.M
	b = m.StepsLeft
	if u != o {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	d = v
	goto a
c:
	l = h
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j | 32
	k = -1
	goto e
f:
	d = -1
	goto a
h:
	d = -1
	goto a
}
func Fn1044(m *base.Module, l0 int32) int32 {
	var o uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aV, D, aW, aX, l, X, Y, aY, aZ, E, a0, Z, a1, i, f int32
	var aa, ab, c, w, a2, ac, F, ad, a3, a4, ae, af, a5, ag, a6, ah int32
	var a7, ai, aj, G, ak, al, H, p, q, I, r, am, a8, a9, x, ba int32
	var bb, bc, J, bd, an, be, ao, bf, j, g, ap, aq, d, y, bg, ar int32
	var K, as, bh, bi, at, au, bj, av, bk, aw, bl, ax, ay, L, az, aA int32
	var N, s, t, O, bm, z, aB, aC, bn, P, bo, aD, aE, bp, bq, A int32
	var Q, aF, aG, B, br, R, bs, bt, aH, bu, k, h, aI, aJ, e, C int32
	var bv, aK, S, aL, bw, bx, aM, aN, by, aO, bz, aP, bA, aQ, aR, T int32
	var aS, aT, U, u, v, V, n, aU int32
	_, _, _ = ba, bd, bp
	W = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aV&15 == W {
		goto t
	}
u:
	aX = m.G0
	l = aX - 16
	m.G0 = l
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X&15 == 0 {
		goto v
	}
	E = X
w:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a0&15 == 0 {
		goto x
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = f & 1073741823
	ab = m.G1
	c = ab + 52
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aa != w {
		goto k
	}
	if i&8 == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= a2 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	ah = f & 1073741824
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a7 == 0 {
		aj = ah
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	if i&4 != 0 {
		goto z
	}
	ai = 10
A:
	q = ai
e:
	I = q
B:
	if I != 10 {
		n = I
		goto a
	}
	r = l0 + 4
	am = -100
C:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a8 == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a9 != 0 {
		goto f
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	ba = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l)+12)), base.Ui32(x), base.Ui32(x)))
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if bb == x {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bc != 0 {
		goto f
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	bd = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l)+12)), base.Ui32(J), base.Ui32(J)))
	an = am + 2
	if an != 0 {
		am = an
		goto C
	}
f:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if be&15 == 0 {
		goto D
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = g & 1073741823
	aq = m.G1
	d = aq + 52
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ap != y {
		goto n
	}
	if j&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= bg {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aw = g & 1073741824
E:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bl == 0 {
		ay = aw
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	if j&4 != 0 {
		goto F
	}
	ax = 10
G:
	t = ax
g:
	O = t
H:
	if O != 10 {
		n = O
		goto a
	}
	bm = m.G1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	aB = z & 1073741823
	aC = 0
	if aB|base.B2i32(z != aC)&base.B2i32(E&4 == 0) == aC {
		goto i
	}
	if E&3 != 2 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm+52)+20))
	if aB != bn {
		goto j
	}
	n = 16
a:
	m.G0 = l + 16
	aU = n
J:
	m.StepsLeft = b
	return aU
t:
	D = 0
	aW = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+4)), base.Ui32(D), base.Ui32(int32(10))))
	if aW == D {
		aU = D
		goto J
	}
	goto u
v:
	Y = 0
	aY = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+4)), base.Ui32(Y), base.Ui32(int32(10))))
	if aY == Y {
		n = W
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aZ
	goto w
x:
	Z = 10
	a1 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+4)), base.Ui32(int32(0)), base.Ui32(Z)))
	I = a1 & Z
	goto B
b:
	q = p
	goto e
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	ak = ab + 124
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	al = l0 + 16
	if G != ak {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = al
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = H
	if aj == H {
		p = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = 62
	goto b
k:
	F = 10
	if i&4 != 0 {
		goto M
	}
	ad = f
N:
	if ad|aa != 0 {
		p = F
		goto b
	}
	if i&128 != 0 {
		goto O
	}
	af = w
P:
	a5 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+4)), base.Ui32(f), base.Ui32(af|f&1073741824)))
	if f != a5 {
		goto Q
	}
	if i&8 == 0 {
		aj = f
		goto m
	}
	ah = f
	goto y
l:
	if i&3 != 1 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(ac) {
		q = 6
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac + 1
	q = 0
	goto e
M:
	ad = 0
	goto N
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a3 == 0 {
		goto R
	}
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 16
	if a4 != 0 {
		goto T
	}
	ae = w
U:
	af = ae
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = -12
	goto S
T:
	ae = w | -2147483648
	goto U
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	ag = 12
	if i&ag != ag {
		p = F
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a6 == 0 {
		p = F
		goto b
	}
	q = 56
	goto e
z:
	ai = 56
	goto A
K:
	*(*int32)(unsafe.Add(a, uint32(G-4))) = al
	goto L
D:
	ao = 10
	bf = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+4)), base.Ui32(int32(0)), base.Ui32(ao)))
	O = bf & ao
	goto H
c:
	t = s
	goto g
p:
	L = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	az = aq + 124
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az
	aA = l0 + 16
	if L != az {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aA
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = N
	if ay == N {
		s = N
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	s = 62
	goto c
n:
	K = 10
	if j&4 != 0 {
		goto X
	}
	as = g
Y:
	if as|ap != 0 {
		s = K
		goto c
	}
	if j&128 != 0 {
		goto Z
	}
	au = y
aa:
	bj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+4)), base.Ui32(g), base.Ui32(au|g&1073741824)))
	if g != bj {
		goto ab
	}
	if j&8 == 0 {
		ay = g
		goto p
	}
	aw = g
	goto E
o:
	if j&3 != 1 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(ar) {
		t = 6
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar + 1
	t = 0
	goto g
X:
	as = 0
	goto Y
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if bh == 0 {
		goto ac
	}
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l0 + 16
	if bi != 0 {
		goto ae
	}
	at = y
af:
	au = at
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = -12
	goto ad
ae:
	at = y | -2147483648
	goto af
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	av = 12
	if j&av != av {
		s = K
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bk == 0 {
		s = K
		goto c
	}
	t = 56
	goto g
F:
	ax = 56
	goto G
V:
	*(*int32)(unsafe.Add(a, uint32(L-4))) = aA
	goto W
ag:
	n = V
	goto a
i:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bt&15 == 0 {
		goto ah
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = h & 1073741823
	aJ = m.G1
	e = aJ + 52
	C = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aI != C {
		goto q
	}
	if k&8 == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= bv {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aP = h & 1073741824
ai:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bA == 0 {
		aR = aP
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
	if k&4 != 0 {
		goto aj
	}
	aQ = 10
ak:
	v = aQ
h:
	V = v
al:
	if V == 10 {
		goto I
	}
	goto ag
j:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bo = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+8)), base.Ui32(P), base.Ui32(P+1)))
	if P != bo {
		goto j
	}
	aD = z | -2147483648
	aE = 0
	bp = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(z), base.Ui32(aD)))
	bq = m.G0
	A = bq - 32
	m.G0 = A
	m.StepsLeft = b - 1
	Fn1036(m, 1, A+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn1031(m, r, aD, -1)
	a = m.M
	b = m.StepsLeft
	aF = aE - Q
	if Q&-17 == -27 {
		goto am
	}
	aG = aE
an:
	if Q != -73 {
		goto ao
	}
	B = aF
ap:
	br = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	Fn1036(m, br, 0)
	a = m.M
	b = m.StepsLeft
	m.G0 = A + 32
aq:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bs = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+8)), base.Ui32(R), base.Ui32(R-1)))
	if R != bs {
		goto aq
	}
	if B == 27 {
		goto i
	}
	if B != 0 {
		n = B
		goto a
	}
	goto i
am:
	aG = aF
	goto an
ao:
	B = aG
	goto ap
ah:
	aH = 10
	bu = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+4)), base.Ui32(int32(0)), base.Ui32(aH)))
	V = bu & aH
	goto al
d:
	v = u
	goto h
s:
	T = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	aS = aJ + 124
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS
	aT = l0 + 16
	if T != aS {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aT
	U = 0
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = U
	if aR == U {
		u = U
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	u = 62
	goto d
q:
	S = 10
	if k&4 != 0 {
		goto at
	}
	aL = h
au:
	if aL|aI != 0 {
		u = S
		goto d
	}
	if k&128 != 0 {
		goto av
	}
	aN = C
aw:
	by = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+4)), base.Ui32(h), base.Ui32(aN|h&1073741824)))
	if h != by {
		goto ax
	}
	if k&8 == 0 {
		aR = h
		goto s
	}
	aP = h
	goto ai
r:
	if k&3 != 1 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(aK) {
		v = 6
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aK + 1
	v = 0
	goto h
at:
	aL = 0
	goto au
av:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if bw == 0 {
		goto ay
	}
az:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = l0 + 16
	if bx != 0 {
		goto aA
	}
	aM = C
aB:
	aN = aM
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = -12
	goto az
aA:
	aM = C | -2147483648
	goto aB
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
	aO = 12
	if k&aO != aO {
		u = S
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bz == 0 {
		u = S
		goto d
	}
	v = 56
	goto h
aj:
	aQ = 56
	goto ak
ar:
	*(*int32)(unsafe.Add(a, uint32(T-4))) = aT
	goto as
}
func Fn1149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, e, c, T, i, j, x, U, V, W, y, o, z, X, Y int32
	var Z, aa, ab, A, B, ac, p, C, ad, g, k, ae, q, af, ag, ah int32
	var ai, aj, ak, al, am, an, D, ao, E, ap, aq, ar, F, as, at, r int32
	var s, au, av, aw, ax, ay, h, t, l, u, G, H, az, aA, I, aB int32
	var f, v, aC, J, aD, w, K, aE, aF, aG, L, aH, N, O, P, aI int32
	var aJ, aK, aL, aM, aN, Q int32
	var n, aO, R int64
	_ = aD
	S = m.G0
	d = S - 48
	m.G0 = d
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	if n&-4294967296 != -541165879296 {
		goto a
	}
	e = base.I32_wrap_i64(n)
	if e < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = T - 16
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j&2 != 0 {
		goto a
	}
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	if uint64(aO) <= uint64(n&2147483647) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if U&4 != 0 {
		goto a
	}
	if j&256 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	y = *(*int32)(unsafe.Add(a, uint32(W)))
	o = *(*int32)(unsafe.Add(a, uint32(y)+96))
	z = y + 92
	if o == z {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if j&32|base.B2i32(X != z) != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Y != c {
		goto f
	}
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	aK = 117
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	m.StepsLeft = b - 1
	aL = Fn1148(m, l0, l1, d+24, l3)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	Q = aL
i:
	m.G0 = d + 48
	m.StepsLeft = b
	return Q
c:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aI-4))) = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	Q = 1
	goto i
f:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(e) < uint32(aa) {
		goto j
	}
k:
	if uint32(Z) <= uint32(e) {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if ax&2 != 0 {
		goto c
	}
	ay = m.G0
	h = ay - 16
	m.G0 = h
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(t == 25516576)|base.B2i32(t == 25516600) != 0 {
		goto d
	}
	l = t - 16
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if u&1 != 0 {
		goto d
	}
	if uint32(u) < 2097152 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = int32(uint32(u) >> 21)
	az = base.I32_div_u_s(G+H+2, int32(3))
	if uint32(az) <= uint32(G) {
		f = H
		v = l
		goto g
	}
	m.StepsLeft = b - 1
	Fn6982(m, c)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = aA - 16
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	f = int32(uint32(aB) >> 21)
	v = I
g:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	m.StepsLeft = b - 1
	aD = Fn6990(m, l0, e+f, J, h+12)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = f + aC + 2
	if w == K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = aG - 16
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 3
	m.StepsLeft = b - 1
	O = Fn3686(m, aE, aF, c, L-int32(uint32(aH)>>18)&16376, K<<(uint(N)%32), w<<(uint(N)%32))
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto m
	}
	P = O + f<<3
	*(*int32)(unsafe.Add(a, uint32(P+8))) = w - f - 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P + 16
d:
	m.G0 = h + 16
	goto c
e:
	if j&32 != 0 {
		goto a
	}
	goto f
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = ab - 16
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(e) < uint32(B) {
		goto n
	}
	E = A
o:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if aq&2 == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = ar - 16
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 2097152 <= uint32(as) {
		goto p
	}
	r = F
q:
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	au = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s == au {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6983(m, c, l0, s)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(av-8))) = s
h:
	goto k
n:
	ac = m.G1
	p = e << 3
	C = B - e
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int64)(unsafe.Add(a, uint32(ad+p)))
	if uint64(R) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(R)
	k = g & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+32))
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if af == 0 {
		goto b
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(ag)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if ah == 1 {
		goto s
	}
t:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, al, g, an)
	a = m.M
	b = m.StepsLeft
b:
	D = C - 1
	if D != 0 {
		p = p + 8
		C = D
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = ao - 16
	goto o
s:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if aj != ak {
		goto b
	}
	goto t
p:
	m.StepsLeft = b - 1
	Fn6982(m, c)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = at - 16
	goto q
l:
	f = 0
	v = l
	goto g
m:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6687(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn1187(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, z, b, A, B, d, C, D, E, F, G, H, n, I, J, K int32
	var L, o, k, p, q, r, h, N, s, O, P, Q, t, u, f, g int32
	var v, w, R, e, S, T, U, x, V, y, W, X, Y, Z, aa, l int32
	var ab, ac, ad, ae, af, i, ag, ah int32
	j = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	d = Fn5881(m, l0, 25358736, A, B, j, 512)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	if d == j {
		i = j
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&15 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	n = 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + n
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K & 15
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	o = 0
	k = b + 32
	p = b + 20
	q = b + n
	r = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	if h != 0 {
		goto d
	}
	u = -256
e:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if g&1 == 0 {
		goto f
	}
g:
	e = f | 4
a:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+1476))
	if g == U {
		goto h
	}
	x = e | 512
i:
	*(*int32)(unsafe.Add(a, uint32(r))) = x | 0
	m.StepsLeft = c - 1
	V = Fn5461(m, l0, k, p, q, u|20)
	a = m.M
	c = m.StepsLeft
	if V != 0 {
		goto j
	}
	l = o
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l == 0 {
		i = o
		goto b
	}
	m.StepsLeft = c - 1
	Fn5903(m, l0, b+12)
	a = m.M
	c = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = af
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	m.G0 = b + 48
	m.StepsLeft = c
	return i
c:
	i = d
	goto b
d:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	s = N - 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if O&8 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h+s<<2)+44))
	t = Q
m:
	u = t & -256
	goto e
l:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h+s<<1)+36)))
	t = P
	goto m
f:
	v = g & 6
	if v != 0 {
		goto n
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if R&2 == 0 {
		e = f
		goto a
	}
	goto g
n:
	if v != 4 {
		e = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g&-8)+4))
	if base.B2i32(9 < uint32(w))|base.B2i32(int32(1)<<(uint(w)%32)&769 == 0) != 0 {
		e = f
		goto a
	}
	e = f | 8
	goto a
h:
	x = e
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	aa = Fn5880(m, l0, W, int32(uint32(X)>>6)&31, k, Y, Z, 0)
	a = m.M
	c = m.StepsLeft
	l = aa
	goto k
}
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, g, I, J, h, o, K, L, p, q, r, f, s, t, u int32
	var v, w, N, O, P, Q, R, x, S, d, T, y, z, U, V, A int32
	var i, B, W, C, X, Y, Z, aa, e, D, E, j int32
	var k, F, l int64
	var n, G float64
	H = m.G0
	c = H - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto c
	}
	g = base.I32_wrap_i64(k)
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	o = 0
	if base.B2i32(base.B2i32(h == 25358440)|base.B2i32(h == 25358528) == o)&base.B2i32(h != 25358416) == o {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if Q&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	R = Fn5044(m, l0, 498, 507, c+4)
	a = m.M
	b = m.StepsLeft
	j = R
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
c:
	x = c + 4
	S = m.G0
	d = S - 32
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	y = T - 16
	F = *(*int64)(unsafe.Add(a, uint32(y)))
	if F&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	i = Fn6416(m, l0, 1, y, 25355324)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	j = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(L)
	m.StepsLeft = b - 1
	p = Fn1244(m, l0, c+28, c+4, c+18)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	j = p
	goto d
h:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	r = q << 16 & -2147483648
	f = q & 32767
	if f != 0 {
		goto j
	}
	w = r
k:
	n = base.F64_reinterpret_i64(base.I64_extend_i32_u(w) << 32)
	if base.F64_ne(n, n) != 0 {
		goto l
	}
	G = n
m:
	*(*float64)(unsafe.Add(a, uint32(l2))) = G
	goto i
j:
	s = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(f)))%32)) | int64(r))
	if uint32(f) <= 1023 {
		goto n
	}
	u = f
	v = s
o:
	w = v + u<<10
	goto k
n:
	t = base.I32_clz(f) - 21
	u = f << (uint(t) % 32)
	v = s - t<<20
	goto o
l:
	G = math.Float64frombits(uint64(0x7ff8000000000000))
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	B = Fn5683(m, l0, z, d+28)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	if D == E {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	z = base.I32_wrap_i64(F)
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	A = *(*int32)(unsafe.Add(a, uint32(V)))
	if base.B2i32(A == 25515568)|base.B2i32(A == 25515592) != 0 {
		goto p
	}
	goto g
q:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	l = *(*int64)(unsafe.Add(a, uint32(W-8)))
	if 18446743528248705024 <= uint64(l) {
		goto s
	}
	C = 0
t:
	switch C {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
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
	X = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	e = aa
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
	C = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto t
}
func Fn1351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var t, k, f, h, l, n, u, g, i, j int32
	var e, o, p, q, r int64
	var v, b, s, a float64
	t = m.G0
	k = 16
	f = t - k
	m.G0 = f
	if l1 != 0 {
		goto d
	}
	h = 8637704
e:
	e = *(*int64)(unsafe.Add(d, uint32(h)))
	o = e & -4294967296
	if o == -541165879296 {
		goto f
	}
	if uint64(e) < 18446743528248705024 {
		goto g
	}
	if o != -489626271744 {
		goto b
	}
	l = *(*int32)(unsafe.Add(d, uint32(base.I32_wrap_i64(e))))
	if l&2048 == 0 {
		goto b
	}
	a = base.F64_convert_i32_u(int32(uint32(l) >> 16))
a:
	g = 0
	if base.B2i32(base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == g)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(a)&9223372036854775807))|base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == g) == g)&base.F64_eq(a, base.F64_trunc(a)) == g {
		goto h
	}
	i = base.I32_trunc_sat_f64_s(a)
i:
	p = -515396075520
	if i&15 != 0 {
		goto j
	}
	q = p
k:
	if base.I32_popcnt(i) != 1 {
		goto l
	}
	r = q
m:
	*(*int64)(unsafe.Add(d, uint32(l2))) = r
	j = 1
c:
	m.G0 = f + 16
	m.StepsLeft = c
	return j
d:
	h = l2 + k
	goto e
f:
	i = base.I32_wrap_i64(e)
	goto i
g:
	b = base.F64_reinterpret_i64(e)
n:
	if base.F64_eq(b, float64(0)) != 0 {
		a = float64(0)
		goto a
	}
	if base.F64_eq(b, b) != 0 {
		goto o
	}
	s = float64(0)
p:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		a = s
		goto a
	}
	a = base.F64_add(base.F64_trunc(b), float64(0))
	goto a
b:
	n = 0
	m.StepsLeft = c - 1
	u = Fn1672(m, l0, h, f+8)
	d = m.M
	c = m.StepsLeft
	if u == n {
		j = n
		goto c
	}
	v = *(*float64)(unsafe.Add(d, uint32(f)+8))
	b = v
	goto n
o:
	s = b
	goto p
h:
	*(*int64)(unsafe.Add(d, uint32(l2))) = -515396075520
	j = 1
	goto c
j:
	q = -515396075519
	goto k
l:
	r = p
	goto m
}
func Fn1424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, o, p, H, I, J, q, K, L, N, O, r, i, P, d, s int32
	var t, f, u, g, j, v, w, k, Q, x, y, z, A, h, l, n int32
	var R, B, C, D, E, e int32
	var F, S, G int64
	c = 0
	o = l0 & -1048576
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == c {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	q = J & 3
g:
	if q != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if L&16 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int64)(unsafe.Add(a, uint32(N-8)))
	if 1 < uint64(F) {
		G = F
		goto c
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return e
c:
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	e = 1
	goto a
b:
	if p != 0 {
		goto h
	}
	r = o + 32
i:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	P = *(*int32)(unsafe.Add(a, uint32(i)+1724))
	if P == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+1720))
	s = -2
	t = l0 * -480352335
	if uint32(t) <= 1 {
		goto k
	}
	f = t & s
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1712)))
	g = int32(uint32(f) >> (uint(u) % 32))
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2)))
	if j == 0 {
		e = c
		goto a
	}
	v = 32 - u
	if d != 0 {
		goto m
	}
	w = 0
n:
	k = d + w<<2
	if f == j&-2 {
		goto o
	}
p:
	x = -1
	y = int32(int64(x<<(uint(v)%32)) ^ int64(x))
	z = y & (g + 1)
	A = *(*int32)(unsafe.Add(a, uint32(d+z<<2)))
	if A == 0 {
		e = c
		goto a
	}
	h = z
	l = A
	n = 2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == l&-2 {
		goto r
	}
d:
	B = (h + n) & y
	C = *(*int32)(unsafe.Add(a, uint32(d+B<<2)))
	if C != 0 {
		h = B
		l = C
		n = n + 1
		goto q
	}
	e = c
	goto a
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0&-4096)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[4])))
	q = I
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	r = O & -4
	goto i
j:
	m.StepsLeft = b
	return 0
k:
	f = s
	goto l
m:
	w = int32(1) << (uint(v) % 32)
	goto n
e:
	if uint32(E) < 2 {
		e = c
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(k+D<<4)+8))
	G = S
	goto c
o:
	Q = *(*int32)(unsafe.Add(a, uint32(k+g<<4)))
	if Q == l0 {
		D = g
		E = j
		goto e
	}
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(k+h<<4)))
	if R == l0 {
		D = h
		E = l
		goto e
	}
	goto d
	goto d
}
func Fn1428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, s, b, e, t, u, v, d, w, h, f, i, x, y, j, k int32
	var l, n, z, A, o, B, C, D, E, p int32
	var q, F, r int64
	g = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q&-4294967296 == -498216206336 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8480946
	m.StepsLeft = c - 1
	Fn11038(m, l0, 700, b, 1)
	a = m.M
	c = m.StepsLeft
	p = g
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return p
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	h = b + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if l1 != 0 {
		goto e
	}
	f = 8637704
f:
	F = int64(*(*uint32)(unsafe.Add(a, uint32(f)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 36
	if F<<32 != -523986010112 {
		goto g
	}
	j = h
	k = e
h:
	r = *(*int64)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 12
	if r&-4294967296 != -523986010112 {
		goto i
	}
	l = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	m.StepsLeft = c - 1
	n = Fn1429(m, l0, b+20, b+32)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	o = n
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	p = o
	goto c
a:
	e = base.I32_wrap_i64(q)
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 25361904 {
		goto d
	}
	goto b
e:
	f = l2 + 16
	goto f
g:
	m.StepsLeft = c - 1
	i = Fn5153(m, l0, f, -1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		o = g
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	j = y
	k = x
	goto h
i:
	l = base.I32_wrap_i64(r)
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto l
}
func Fn1464(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, q, b, r, h, i, j, k, s, l, t, n, u, v, w, x int32
	var o, y, c, z, g, A, B int32
	var e int64
	var p float64
	f = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	i = 12
	j = l0 + i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	k = b + i
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s&1 == f {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l+t<<3)))
	u = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if n == u {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	m.StepsLeft = d - 1
	v = Fn6852(m, l0, b+24, 7, k)
	a = m.M
	d = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if v == 0 {
		g = f
		goto b
	}
a:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	y = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = d - 1
	c = Fn6851(m, l0, 25361976, k, b+16)
	a = m.M
	d = m.StepsLeft
	if c == o {
		g = f
		goto b
	}
	e = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c+72))) = e
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = e
	*(*int64)(unsafe.Add(a, uint32(c+56))) = e
	*(*int64)(unsafe.Add(a, uint32(c+48))) = e
	*(*int64)(unsafe.Add(a, uint32(c+40))) = e
	*(*int64)(unsafe.Add(a, uint32(c+32))) = e
	if base.F64_ne(l2, l2) != 0 {
		goto c
	}
	p = l2
d:
	*(*float64)(unsafe.Add(a, uint32(c+16))) = p
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(z-16))) = base.I64_extend_i32_u(c) | -498216206336
	g = 1
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	m.G0 = b + 32
	m.StepsLeft = d
	return g
c:
	p = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
}
func Fn1543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, e, l, n, o, p, g, h, q, r, s, t, i, f, u int32
	var v, w, x int32
	var y, j, z, A, k, B int64
	c = m.G0
	b = c + -64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch e & 7 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	y = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if v == 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if j == z {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	A = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if x == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+24))
	B = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if k == B {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
c:
	m.G0 = b - -64
	m.StepsLeft = d
	return
d:
	if f == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	goto a
f:
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e ^ h
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = d - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+-40, l2)
	a = m.M
	d = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s != 0 {
		goto g
	}
	i = 2
h:
	f = i
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = d - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+-40, l2)
	a = m.M
	d = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 0 {
		goto i
	}
	g = 2
j:
	f = g
	goto d
i:
	g = p
	goto j
g:
	i = t | h
	goto h
}
func Fn1700(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, d, x, j, p, k, y, e, f, z, g, l, h, r int32
	var A, B, C, n, D, E, F, G, s, t, H, I, J, K, u, q int32
	var o, i, L int32
	_ = C
	v = m.G0
	c = v - 16
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if w == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if d != 0 {
		goto e
	}
	j = 0
f:
	p = d + j<<2
	k = p + j*12
	if d == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	if 1 < uint32(y) {
		g = p
		l = d
		goto a
	}
	e = j<<2 + d + 12
	f = d + 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) <= uint32(e) {
		g = e
		l = f
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	if uint32(z) < 2 {
		e = e + 12
		f = f + 4
		goto h
	}
	g = e
	l = f
a:
	if g == k {
		goto b
	}
	h = g
	r = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	m.StepsLeft = a - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, h+4, 8412773)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	switch n & 7 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
c:
	o = r + 4
	i = h + 12
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) <= uint32(i) {
		goto m
	}
	L = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(L) < 2 {
		o = o + 4
		i = i + 12
		goto l
	}
m:
	if i != k {
		h = i
		r = o
		goto i
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	j = int32(1) << (uint(32-x) % 32)
	goto f
g:
	g = p
	l = 0
	goto a
d:
	if q == n {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = q
	goto c
k:
	t = 4
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n ^ t
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	I = *(*int32)(unsafe.Add(b, uint32(H)+28))
	m.StepsLeft = a - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8511533)
	b = m.M
	a = m.StepsLeft
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if J != 0 {
		goto n
	}
	u = 2
o:
	q = u
	goto d
j:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	E = *(*int32)(unsafe.Add(b, uint32(D)+24))
	m.StepsLeft = a - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, 8511533)
	b = m.M
	a = m.StepsLeft
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if F != 0 {
		goto p
	}
	s = 2
q:
	q = s
	goto d
p:
	s = G
	goto q
n:
	u = K | t
	goto o
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, l, d, v, n, w, o, f, p, x, y, g, z, h int32
	var q, i, A, j, r, B, e, C, D, E, F, G, s int32
	var k int64
	t = m.G0
	c = t - 16
	m.G0 = c
	k = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	if base.B2i32(k&-4294967296 == -523986010112)|base.B2i32(k&4294967295 == 0) == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + 12
		u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
		l = base.I32_wrap_i64(k)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
		d = 1
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
		if v&d != 0 {
			n = 0
			w = m.G0
			o = 16
			f = w - o
			m.G0 = f
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
			p = 1
			m.StepsLeft = b - 1
			x = Fn6547(m, l1, p, 681, p, n)
			a = m.M
			b = m.StepsLeft
			m.G0 = f + o
			if x != 0 {
				e = d
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
				if y < 2 {
					e = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
					g = l1 + 1104
					z = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
					if g == z {
						*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
						h = *(*int32)(unsafe.Add(a, uint32(l1)+112))
						*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = h + 3936
						q = *(*int32)(unsafe.Add(a, uint32(h)+3940))
						*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = q
						*(*int32)(unsafe.Add(a, uint32(q))) = g
						*(*int32)(unsafe.Add(a, uint32(h)+3940)) = g
					} else {
					}
					*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
					i = l1 + 1128
					A = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
					if i == A {
						*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
						j = *(*int32)(unsafe.Add(a, uint32(l1)+112))
						*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = j + 3816
						r = *(*int32)(unsafe.Add(a, uint32(j)+3820))
						*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = r
						*(*int32)(unsafe.Add(a, uint32(r))) = i
						*(*int32)(unsafe.Add(a, uint32(j)+3820)) = i
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
					e = d
				}
			}
		} else {
			m.StepsLeft = b - 1
			B = Fn1950(m, l1, c+12, l3, 2, 25355320)
			a = m.M
			b = m.StepsLeft
			e = B
		}
		C = *(*int32)(unsafe.Add(a, uint32(c)+4))
		D = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(C))) = D
		s = e
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		F = *(*int32)(unsafe.Add(a, uint32(E)+28))
		m.StepsLeft = b - 1
		G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
		a = m.M
		b = m.StepsLeft
		s = G
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return s
}
func Fn1780(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var aC, d, n, w, aD, aE, aF, x, y, z, A, B, aG, o, b, C int32
	var c, D, E, F, aH, aI, aJ, G, p, aK, aL, aM, H, aN, aO, q int32
	var aP, I, J, K, L, aQ, aR, r, aS, N, O, P, Q, aT, aU, s int32
	var aV, R, S, T, t, aW, U, V, W, X, aX, aY, h, aZ, Y, Z int32
	var aa, a0, ab, ac, ad, ae, a1, a2, u, a3, af, ag, ah, i, a4, ai int32
	var aj, ak, a5, al, am, an, ao, a6, a7, g, a8, ap, aq, ar, a9, as int32
	var at, au, ba, av, aw, ax, ay, bb, bc, e, az, aA, bd, aB, j, v int32
	var k, be, bf, l int32
	var bg float64
	aC = m.G0
	d = aC - 32
	m.G0 = d
	if 256 <= uint32(l1) {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6])))
	x = *(*int32)(unsafe.Add(a, uint32(aF+l1<<2)+uint32(_consts[7])))
	if x != 0 {
		k = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	A = d + 28
	B = d + 16
f:
	o = A
	b = B
	C = 1
	c = l1
g:
	D = o - b
	if D <= 9 {
		goto h
	}
i:
	if uint32(c) <= 999999 {
		goto j
	}
	if uint32(c) <= 99999999 {
		goto k
	}
	u = base.I32_div_u_s(c, int32(100000000))
	if uint32(c) <= 999999999 {
		goto l
	}
	g = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(u<<(uint(g)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(a8)
	ap = c - u*100000000
	aq = 1000000
	ar = base.I32_div_u_s(ap, aq)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<(uint(g)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(a9)
	as = ap - ar*aq
	at = 10000
	au = base.I32_div_u_s(as, at)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(au<<(uint(g)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ba)
	av = as - au*at
	aw = 65535
	ax = 100
	ay = base.I32_div_u_s(av&aw, ax)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<(uint(g)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bb)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32((av-ay*ax)&aw<<(uint(g)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bc)
	e = b + 10
a:
	az = e
m:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aA)
	if C != 0 {
		goto n
	}
o:
	aB = d + 16
	m.StepsLeft = f - 1
	j = Fn6707(m, l0, aB, az-aB, d+8)
	a = m.M
	f = m.StepsLeft
	if j == 0 {
		l = j
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+892)) = j
	*(*float64)(unsafe.Add(a, uint32(v)+880)) = base.F64_convert_i32_s(l1)
	*(*int32)(unsafe.Add(a, uint32(v)+888)) = 10
	l = j
b:
	m.G0 = d + 32
	m.StepsLeft = f
	return l
d:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if be&8 != 0 {
		l = k
		goto b
	}
	m.StepsLeft = f - 1
	bf = Fn6706(m, l0, k)
	a = m.M
	f = m.StepsLeft
	l = bf
	goto b
p:
	aG = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aG)
	o = z
	b = d + 16 | 1
	C = 0
	c = 0 - l1
	goto g
c:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	z = d + 28
	if l1 < y {
		goto p
	}
	A = z
	B = d + 16
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(n)+892))
	if w == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+888))
	if aD != 10 {
		goto c
	}
	bg = *(*float64)(unsafe.Add(a, uint32(n)+880))
	if base.F64_ne(bg, base.F64_convert_i32_s(l1)) != 0 {
		goto c
	}
	k = w
	goto d
h:
	E = 1
	F = int32(uint32((32-base.I32_clz(c|E))*1233) >> 12)
	aH = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[5])))
	if D < F-base.B2i32(uint32(c) < uint32(aH))+E {
		az = o
		goto m
	}
	goto i
j:
	if uint32(c) <= 9999 {
		goto q
	}
	q = base.I32_div_u_s(c, int32(10000))
	if uint32(c) <= 99999 {
		goto r
	}
	r = 1
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(q<<(uint(r)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aS)
	N = c - q*10000
	O = 65535
	P = 100
	Q = base.I32_div_u_s(N&O, P)
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<(uint(r)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aT)
	aU = int32(*(*uint16)(unsafe.Add(a, uint32((N-Q*P)&O<<(uint(r)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aU)
	e = b + 6
	goto a
q:
	if uint32(c) <= 99 {
		goto s
	}
	G = c & 65535
	p = base.I32_div_u_s(G, int32(100))
	if uint32(c) <= 999 {
		goto t
	}
	H = 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(H)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32((c-p*100)&65535<<(uint(H)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aO)
	e = b + 4
	goto a
s:
	if !(uint32(c) <= 9) {
		aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aJ)
		e = b + 2
		goto a
	}
	aI = c | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	e = b + 1
	goto a
t:
	aK = p | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aK)
	aL = base.I32_rem_u_s(G, int32(100))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aM)
	e = b + 3
	goto a
r:
	aP = q | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aP)
	I = base.I32_rem_u_s(c, int32(10000))
	J = 100
	K = base.I32_div_u_s(I, J)
	L = 1
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(K<<(uint(L)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32((I-K*J)&65535<<(uint(L)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aR)
	e = b + 5
	goto a
k:
	s = base.I32_div_u_s(c, int32(1000000))
	if !(uint32(c) <= 9999999) {
		h = 1
		aZ = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(h)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aZ)
		Y = c - s*1000000
		Z = 10000
		aa = base.I32_div_u_s(Y, Z)
		a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<(uint(h)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(a0)
		ab = Y - aa*Z
		ac = 65535
		ad = 100
		ae = base.I32_div_u_s(ab&ac, ad)
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<(uint(h)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a1)
		a2 = int32(*(*uint16)(unsafe.Add(a, uint32((ab-ae*ad)&ac<<(uint(h)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a2)
		e = b + 8
		goto a
	}
	aV = s + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aV)
	R = base.I32_rem_u_s(c, int32(1000000))
	S = 10000
	T = base.I32_div_u_s(R, S)
	t = 1
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(t)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aW)
	U = R - T*S
	V = 65535
	W = 100
	X = base.I32_div_u_s(U&V, W)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(t)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aX)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32((U-X*W)&V<<(uint(t)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aY)
	e = b + 7
	goto a
l:
	a3 = u | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a3)
	af = base.I32_rem_u_s(c, int32(100000000))
	ag = 1000000
	ah = base.I32_div_u_s(af, ag)
	i = 1
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<(uint(i)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(a4)
	ai = af - ah*ag
	aj = 10000
	ak = base.I32_div_u_s(ai, aj)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<(uint(i)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(a5)
	al = ai - ak*aj
	am = 65535
	an = 100
	ao = base.I32_div_u_s(al&am, an)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<(uint(i)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(a6)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32((al-ao*an)&am<<(uint(i)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(a7)
	e = b + 9
	goto a
n:
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	goto o
}
func Fn1788(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aB, g, A, n, aC, d, b, B, C, D, aD, aE, aF, E, o int32
	var aG, aH, aI, F, aJ, aK, p, aL, G, H, I, J, aM, aN, q, aO int32
	var K, L, N, O, aP, aQ, r, aR, P, Q, R, s, aS, S, T, U int32
	var V, aT, aU, j, aV, W, X, Y, aW, Z, aa, ab, ac, aX, aY, t int32
	var aZ, ad, ae, af, k, a0, ag, ah, ai, a1, aj, ak, al, am, a2, a3 int32
	var i, a4, an, ao, ap, a5, aq, ar, as, a6, at, au, av, aw, a7, a8 int32
	var e, u, a9, ba, bb, v, bc, h, bd, be, w, ax, bf, bg, x, y int32
	var bh, bi, ay, bj, z, bk, bl, f, bm, bn, bo, bp, bq, br, az, bs int32
	var bt, aA int32
	_ = bg
	l = 0
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807))|(base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == l)|base.F64_ne(l1, base.F64_trunc(l1))) == l {
		goto d
	}
	ba = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ba&1 != 0 {
		goto b
	}
	bb = 25959620
	v = 0
	bc = m.G0
	h = bc - 32
	m.G0 = h
	bd = base.AtomicLoad32_8u(m, bb, v)
	if bd == v {
		goto e
	}
	ay = v
f:
	m.G0 = h + 32
	if ay == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[8])) = 6
	*(*int64)(unsafe.Add(a, _consts[9])) = 94489280506
	bj = 101
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(bj)
	*(*int32)(unsafe.Add(a, _consts[11])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[12])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[13])) = 9
	z = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = z
	bk = 25959620
	bl = m.G0
	f = bl - 48
	m.G0 = f
	bm = 1
	base.AtomicStore32_8(m, bk, z, bm)
	m.StepsLeft = c - 1
	bn = Fn1044(m, 25948476)
	a = m.M
	c = m.StepsLeft
	if bn == z {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8505338
	m.StepsLeft = c - 1
	Fn897(m, 8399959, f+32)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l2 != 0 {
		goto h
	}
i:
	m.G0 = g + 16
	m.StepsLeft = c
	return l0
d:
	A = l0 + 31
	n = base.I32_trunc_sat_f64_s(l1)
	if 0 <= n {
		goto j
	}
	aC = 45
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aC)
	d = 0 - n
	b = l0 + 1
k:
	B = A - b
	if B <= 9 {
		goto l
	}
m:
	if uint32(d) <= 999999 {
		goto n
	}
	if uint32(d) <= 99999999 {
		goto o
	}
	t = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto p
	}
	i = 1
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(t<<(uint(i)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(a4)
	an = d - t*100000000
	ao = 1000000
	ap = base.I32_div_u_s(an, ao)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<(uint(i)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(a5)
	aq = an - ap*ao
	ar = 10000
	as = base.I32_div_u_s(aq, ar)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(i)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a6)
	at = aq - as*ar
	au = 65535
	av = 100
	aw = base.I32_div_u_s(at&au, av)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<(uint(i)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a7)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32((at-aw*av)&au<<(uint(i)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(a8)
	e = b + 10
a:
	u = e
q:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a9)
	aA = u - l0
	goto c
j:
	d = n
	b = l0
	goto k
l:
	C = 1
	D = int32(uint32((32-base.I32_clz(d|C))*1233) >> 12)
	aD = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[5])))
	if B < D-base.B2i32(uint32(d) < uint32(aD))+C {
		u = A
		goto q
	}
	goto m
n:
	if uint32(d) <= 9999 {
		goto r
	}
	p = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto s
	}
	q = 1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(q)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aO)
	K = d - p*10000
	L = 65535
	N = 100
	O = base.I32_div_u_s(K&L, N)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(q)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aP)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32((K-O*N)&L<<(uint(q)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aQ)
	e = b + 6
	goto a
r:
	if uint32(d) <= 99 {
		goto t
	}
	E = d & 65535
	o = base.I32_div_u_s(E, int32(100))
	if uint32(d) <= 999 {
		goto u
	}
	F = 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(o<<(uint(F)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aJ)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((d-o*100)&65535<<(uint(F)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aK)
	e = b + 4
	goto a
t:
	if !(uint32(d) <= 9) {
		aF = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aF)
		e = b + 2
		goto a
	}
	aE = d | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aE)
	e = b + 1
	goto a
u:
	aG = o | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aG)
	aH = base.I32_rem_u_s(E, int32(100))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aI)
	e = b + 3
	goto a
s:
	aL = p | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aL)
	G = base.I32_rem_u_s(d, int32(10000))
	H = 100
	I = base.I32_div_u_s(G, H)
	J = 1
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(J)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32((G-I*H)&65535<<(uint(J)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aN)
	e = b + 5
	goto a
o:
	r = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		j = 1
		aV = int32(*(*uint16)(unsafe.Add(a, uint32(r<<(uint(j)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aV)
		W = d - r*1000000
		X = 10000
		Y = base.I32_div_u_s(W, X)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(j)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aW)
		Z = W - Y*X
		aa = 65535
		ab = 100
		ac = base.I32_div_u_s(Z&aa, ab)
		aX = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(j)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aX)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32((Z-ac*ab)&aa<<(uint(j)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aY)
		e = b + 8
		goto a
	}
	aR = r + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aR)
	P = base.I32_rem_u_s(d, int32(1000000))
	Q = 10000
	R = base.I32_div_u_s(P, Q)
	s = 1
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(s)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aS)
	S = P - R*Q
	T = 65535
	U = 100
	V = base.I32_div_u_s(S&T, U)
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(s)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(aT)
	aU = int32(*(*uint16)(unsafe.Add(a, uint32((S-V*U)&T<<(uint(s)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aU)
	e = b + 7
	goto a
p:
	aZ = t | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aZ)
	ad = base.I32_rem_u_s(d, int32(100000000))
	ae = 1000000
	af = base.I32_div_u_s(ad, ae)
	k = 1
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(af<<(uint(k)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(a0)
	ag = ad - af*ae
	ah = 10000
	ai = base.I32_div_u_s(ag, ah)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<(uint(k)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(a1)
	aj = ag - ai*ah
	ak = 65535
	al = 100
	am = base.I32_div_u_s(aj&ak, al)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(am<<(uint(k)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(a2)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32((aj-am*al)&ak<<(uint(k)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(a3)
	e = b + 9
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0
	m.StepsLeft = c - 1
	Fn10886(m, l1, g+4)
	a = m.M
	c = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(az+bs))) = uint8(bt)
	aA = az
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8505995
	m.StepsLeft = c - 1
	Fn897(m, 8399932, h)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8505995
	m.StepsLeft = c - 1
	Fn897(m, 8399959, h+16)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = c - 1
	be = Fn1044(m, 25948476)
	a = m.M
	c = m.StepsLeft
	if be != 0 {
		goto w
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if w&2 != 0 {
		goto x
	}
	y = w
y:
	if y != 1 {
		goto z
	}
A:
	m.StepsLeft = c - 1
	bi = Fn1046(m, 25948476)
	a = m.M
	c = m.StepsLeft
	if bi != 0 {
		goto v
	}
	ay = base.B2i32(y != 1)
	goto f
x:
	ax = w
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = ax | 4
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(bf)
	m.StepsLeft = c - 1
	bg = Fn1040(m, 25948500, 25948476)
	a = m.M
	c = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if x&2 != 0 {
		ax = x
		goto B
	}
	y = x
	goto y
z:
	bh = 2
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(bh)
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505338
	m.StepsLeft = c - 1
	Fn897(m, 8408540, f)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505338
	m.StepsLeft = c - 1
	Fn897(m, 8399932, f+16)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	bp = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(bp)
	m.StepsLeft = c - 1
	bq = Fn1046(m, 25948476)
	a = m.M
	c = m.StepsLeft
	if bq != 0 {
		goto D
	}
	if bo&4 != 0 {
		goto E
	}
F:
	m.G0 = f + 48
	goto b
E:
	m.StepsLeft = c - 1
	br = Fn1033(m, 25948500)
	a = m.M
	c = m.StepsLeft
	if br != 0 {
		goto C
	}
	goto F
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aA
	goto i
}
func Fn1792(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aa, c, e, ab, d, k, C, ac, D, t, ad, u, l, E, F int32
	var G, H, ae, af, ag, ah, ai, I, g, J, aj, n, h, K, ak, L int32
	var al, am, v, an, i, ao, ap, w, N, aq, ar, x, y, as, at, O int32
	var au, z, av, aw, f, ax, ay, az, aA, aB, aC, j, aD, aE, P, Q int32
	var A, R, S, T, U, V, aF, W, X, aG, Y, aH, B, o, p int32
	var Z, aI, aJ float64
	var q, r int64
	_ = ar
	s = 0
	aa = m.G0
	c = aa - 48
	m.G0 = c
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == s)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807))|(base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == s)|base.F64_ne(l1, base.F64_trunc(l1))) == s {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	K = *(*int32)(unsafe.Add(a, uint32(h)+892))
	if K == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+888))
	if ak != 10 {
		goto f
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+880))
	if base.F64_eq(l1, aJ) != 0 {
		p = K
		goto b
	}
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	L = 0
	al = base.AtomicLoad32_8u(m, int32(25959620), L)
	if al&1 != 0 {
		goto c
	}
	am = 25959620
	v = 0
	an = m.G0
	i = an - 32
	m.G0 = i
	ao = base.AtomicLoad32_8u(m, am, v)
	if ao == v {
		goto k
	}
	O = v
l:
	m.G0 = i + 32
	if O == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[8])) = 6
	*(*int64)(unsafe.Add(a, _consts[9])) = 94489280506
	au = 101
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(au)
	*(*int32)(unsafe.Add(a, _consts[11])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[12])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[13])) = 9
	z = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = z
	av = 25959620
	aw = m.G0
	f = aw - 48
	m.G0 = f
	ax = 1
	base.AtomicStore32_8(m, av, z, ax)
	m.StepsLeft = b - 1
	ay = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ay == z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return p
j:
	e = base.I32_trunc_sat_f64_s(l1)
	ab = m.G0
	d = ab - 48
	m.G0 = d
	if 256 <= uint32(e) {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[6])))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+e<<2)+uint32(_consts[7])))
	n = ai
d:
	m.G0 = d + 48
	p = n
	goto b
g:
	m.StepsLeft = b - 1
	g = Fn5978(m, l0, d, I-d)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		n = g
		goto d
	}
	if base.B2i32(e < 0)|base.B2i32(65535 < uint32(e)) != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J&2048 != 0 {
		goto h
	}
	aj = e<<16 | J | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aj))
h:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*float64)(unsafe.Add(a, uint32(t))) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 10
	n = g
	goto d
n:
	Z = base.F64_convert_i32_s(e)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = *(*int32)(unsafe.Add(a, uint32(k)+892))
	if C == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+888))
	if ac != 10 {
		goto i
	}
	aI = *(*float64)(unsafe.Add(a, uint32(k)+880))
	if base.F64_eq(aI, Z) != 0 {
		n = C
		goto d
	}
i:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(D)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	t = k + 880
	if e < D {
		goto o
	}
	u = d
	l = e
p:
	E = d + 33
	F = E - u
	if F <= 9 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	af = Fn622(m, u, l)
	a = m.M
	b = m.StepsLeft
	I = af
	goto g
o:
	ad = 45
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	u = d | 1
	l = 0 - e
	goto p
q:
	G = 1
	H = int32(uint32((32-base.I32_clz(l|G))*1233) >> 12)
	ae = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[5])))
	if F < H-base.B2i32(uint32(l) < uint32(ae))+G {
		I = E
		goto g
	}
	goto r
c:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c
	m.StepsLeft = b - 1
	Fn10886(m, l1, c+36)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(j+aD))) = uint8(aE)
	if uint32(j) <= 2 {
		goto s
	}
	if uint32(j) < 1073741823 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aF + W
	X = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, X)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aG - W
	o = X
t:
	if o == 0 {
		p = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+892)) = o
	*(*float64)(unsafe.Add(a, uint32(h)+880)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+888)) = 10
	p = o
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, i+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	ap = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto v
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if w&2 != 0 {
		goto w
	}
	y = w
x:
	if y != 1 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	at = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto u
	}
	O = base.B2i32(y != 1)
	goto l
w:
	N = w
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = N | 4
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(aq)
	m.StepsLeft = b - 1
	ar = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if x&2 != 0 {
		N = x
		goto A
	}
	y = x
	goto x
y:
	as = 2
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(as)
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
m:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	aA = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(aA)
	m.StepsLeft = b - 1
	aB = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto C
	}
	if az&4 != 0 {
		goto D
	}
E:
	m.G0 = f + 48
	goto c
D:
	m.StepsLeft = b - 1
	aC = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto B
	}
	goto E
e:
	o = B
	goto t
a:
	m.StepsLeft = b - 1
	aH = Fn5978(m, l0, c, j)
	a = m.M
	b = m.StepsLeft
	B = aH
	goto e
F:
	Y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	if Y != 0 {
		B = Y
		goto e
	}
	goto a
s:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j == 1 {
		goto G
	}
	if base.I32_extend8_s(A) < 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[17]))))
	if R == 255 {
		goto a
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if S < 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[17]))))
	if T == 255 {
		goto a
	}
	U = Q + R<<8 + T<<2
H:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto a
	}
	B = V
	goto e
G:
	U = Q + A<<2 + 16384
	goto H
}
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, h, k, l, A, d, B, n, o, C, D, p, i, q, E int32
	var r, F, G, H, I, e, s, t, u, J, v, K, w, x, L, N int32
	var O, P, f int32
	var g, y, j, Q, R int64
	z = m.G0
	b = z - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	h = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(base.B2i32(g == -506806140923))
	if g&-17179869184 == -532575944704 {
		goto e
	}
	if g&-4294967296 != -498216206336 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(h)))
	if Q&-38654705664 != -532575944704 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(g)
	u = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	R = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	m.StepsLeft = c - 1
	K = Fn6863(m, l0, b+28, b+16, b+44)
	a = m.M
	c = m.StepsLeft
	if K != 0 {
		goto i
	}
d:
	x = 0
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	f = x
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return f
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = 32
	l = b + k
	A = m.G0
	d = A - k
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 16
	y = *(*int64)(unsafe.Add(a, uint32(n)))
	if y&-4294967296 == -498216206336 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	i = Fn6416(m, l0, 1, n, 25355324)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto c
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
c:
	m.G0 = d + 32
	f = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	q = Fn5683(m, l0, o, d+28)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	if s == t {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, s)
	a = m.M
	c = m.StepsLeft
	goto c
k:
	o = base.I32_wrap_i64(y)
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto m
	}
	goto l
n:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	j = *(*int64)(unsafe.Add(a, uint32(E-8)))
	if 18446743528248705024 <= uint64(j) {
		goto p
	}
	r = 0
q:
	switch r {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto o
t:
	e = 8477382
	goto a
u:
	e = 8534366
	goto a
v:
	F = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	e = I
	goto a
w:
	e = 8411591
	goto a
y:
	e = 8479425
	goto a
x:
	e = 8493787
	goto a
r:
	e = 8480040
	goto a
s:
	e = 8529440
	goto a
p:
	r = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto q
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	f = 1
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	f = 1
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	x = 1
	goto j
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w == 0 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, w, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto d
	goto d
}
func Fn1867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	r := m.StepsLeft
	if r < 0 {
		r = base.StepsOut(m, r)
	}
	e := m.M
	var aG, s, O, P, aH, t, D, u, l, aI, Q, E, h, R, F, v int32
	var n, aJ, S, G, i, T, U int32
	var w, H, V, W int64
	var X, aK, o, Y, I, a, Z, aa, aL, aM, aN, ab, ac, ad, x, y float64
	var ae, b, J, af, j, ag, ah, ai, p, aj, ak, K, al, am, an, ao float64
	var g, c, ap, aq, aO, aP, aQ, ar, as, at, z, A, au, d, L, av float64
	var k, aw, ax, ay, q, az, aA, N, aB, aC, aD, aE, f, aR, B, aF float64
	var C float64
	_, _ = aI, aJ
	aG = m.G0
	s = aG - 16
	m.G0 = s
	if l1 == 0 {
		goto m
	}
	O = l2 + 16
	w = *(*int64)(unsafe.Add(e, uint32(O)))
	if uint64(w) <= 18446743536838639615 {
		goto n
	}
	P = 0
	m.StepsLeft = r - 1
	aH = Fn1672(m, l0, O, s+8)
	e = m.M
	r = m.StepsLeft
	if aH == P {
		U = P
		goto o
	}
	aK = *(*float64)(unsafe.Add(e, uint32(s)+8))
	o = aK
p:
	H = base.I64_reinterpret_f64(o)
	t = base.I32_wrap_i64(int64(uint64(H)>>32)) & 2147483647
	if 2146435072 <= uint32(t) {
		goto q
	}
	if uint32(t) <= 1077280767 {
		goto r
	}
	aR = *(*float64)(unsafe.Add(e, _consts[18]))
	B = base.F64_sub(float64(1), aR)
h:
	if H < 0 {
		goto s
	}
	aF = B
t:
	C = aF
c:
	*(*float64)(unsafe.Add(e, uint32(l2))) = C
u:
	U = 1
o:
	m.G0 = s + 16
	m.StepsLeft = r
	return U
m:
	*(*int64)(unsafe.Add(e, uint32(l2))) = 9221120237041090560
	goto u
n:
	if uint64(w) < 18446743528248705024 {
		goto v
	}
	X = base.F64_convert_i32_s(base.I32_wrap_i64(w))
w:
	o = X
	goto p
v:
	X = base.F64_reinterpret_i64(w)
	goto w
q:
	Y = base.F64_div(float64(1), o)
	if !(0 <= H) {
		C = base.F64_add(Y, float64(-1))
		goto c
	}
	C = base.F64_add(Y, float64(1))
	goto c
r:
	if base.B2i32(uint32(t) < 1043333120)&base.F64_gt(base.F64_add(o, float64(1e+300)), float64(1)) != 0 {
		C = o
		goto c
	}
	I = base.F64_abs(o)
	if 1072693248 <= uint32(t) {
		goto x
	}
	c = base.F64_mul(I, float64(-2))
	W = base.I64_reinterpret_f64(c)
	F = base.I32_wrap_i64(int64(uint64(W) >> 32))
	v = F & -2147483648
	n = F & 2147483647
	if 1078159482 <= uint32(n) {
		goto y
	}
	if 1071001155 <= uint32(n) {
		goto z
	}
	if 1016070143 < uint32(n) {
		goto A
	}
	aQ = *(*float64)(unsafe.Add(e, _consts[19]))
	ar = base.F64_add(c, aQ)
	f = base.F64_sub(c, base.F64_sub(ar, ar))
a:
	B = base.F64_div(base.F64_neg(f), base.F64_add(f, float64(2)))
	goto h
x:
	a = base.F64_add(I, I)
	V = base.I64_reinterpret_f64(a)
	D = base.I32_wrap_i64(int64(uint64(V) >> 32))
	u = D & -2147483648
	l = D & 2147483647
	if 1078159482 <= uint32(l) {
		goto B
	}
	if 1071001155 <= uint32(l) {
		goto C
	}
	if 1016070143 < uint32(l) {
		goto D
	}
	aN = *(*float64)(unsafe.Add(e, _consts[19]))
	ab = base.F64_add(a, aN)
	g = base.F64_sub(a, base.F64_sub(ab, ab))
b:
	B = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(g, float64(2))))
	goto h
i:
	g = ao
	goto b
j:
	af = base.F64_mul(b, float64(0.5))
	j = base.F64_mul(b, af)
	ag = base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	ah = base.F64_sub(float64(3), base.F64_mul(af, ag))
	ai = base.F64_mul(j, base.F64_div(base.F64_sub(ag, ah), base.F64_sub(float64(6), base.F64_mul(b, ah))))
	if h == 0 {
		goto E
	}
	p = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(ai, J)), J), j)
	switch h + 1 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	}
	R = h << 20
	ak = base.F64_reinterpret_i64(base.I64_extend_i32_u(R+1072693248) << 32)
	if uint32(h-57) <= 4294967237 {
		goto H
	}
	if uint32(h) <= 19 {
		goto I
	}
	am = base.F64_add(p, base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-R)<<32))
	an = float64(1)
J:
	ao = base.F64_mul(base.F64_add(base.F64_sub(b, am), an), ak)
	goto i
d:
	ae = base.F64_sub(y, x)
	b = ae
	J = base.F64_sub(base.F64_sub(y, ae), x)
	h = E
	goto j
e:
	if u != 0 {
		goto K
	}
	ac = float64(0.5)
L:
	Q = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), ac))
	ad = base.F64_convert_i32_s(Q)
	x = base.F64_mul(ad, float64(1.9082149292705877e-10))
	E = Q
	y = base.F64_add(a, base.F64_mul(ad, float64(-0.6931471803691238)))
	goto d
B:
	if uint32(l) < 1082535490 {
		goto M
	}
	if 2146435072 <= uint32(l) {
		goto N
	}
	if base.F64_gt(a, float64(709.782712893384)) != 0 {
		aI = 25936976
		aL = *(*float64)(unsafe.Add(e, _consts[19]))
		aM = *(*float64)(unsafe.Add(e, _consts[19]))
		g = base.F64_mul(aL, aM)
		goto b
	}
M:
	if base.F64_lt(base.F64_add(a, float64(1e-300)), float64(0)) == 0 {
		goto e
	}
	if u != 0 {
		ao = float64(-1)
		goto i
	}
	goto e
N:
	if u != 0 {
		goto O
	}
	Z = a
P:
	if base.I32_wrap_i64(V)|D&1048575 != 0 {
		goto Q
	}
	aa = Z
R:
	g = aa
	goto b
O:
	Z = float64(-1)
	goto P
Q:
	aa = base.F64_add(a, a)
	goto R
C:
	if 1072734897 < uint32(l) {
		goto e
	}
	if u != 0 {
		x = float64(-1.9082149292705877e-10)
		E = -1
		y = base.F64_add(a, float64(0.6931471803691238))
		goto d
	}
	x = float64(1.9082149292705877e-10)
	E = 1
	y = base.F64_add(a, float64(-0.6931471803691238))
	goto d
D:
	b = a
	J = float64(0)
	h = 0
	goto j
K:
	ac = float64(-0.5)
	goto L
E:
	g = base.F64_sub(b, base.F64_sub(base.F64_mul(b, ai), j))
	goto b
G:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto S
	}
	aj = base.F64_sub(b, p)
	g = base.F64_add(base.F64_add(aj, aj), float64(1))
	goto b
F:
	g = base.F64_add(base.F64_mul(base.F64_sub(b, p), float64(0.5)), float64(-0.5))
	goto b
S:
	g = base.F64_mul(base.F64_sub(p, base.F64_add(b, float64(0.5))), float64(-2))
	goto b
H:
	K = base.F64_add(base.F64_sub(b, p), float64(1))
	if h == 1024 {
		goto T
	}
	al = base.F64_mul(K, ak)
U:
	g = base.F64_add(al, float64(-1))
	goto b
T:
	al = base.F64_mul(base.F64_add(K, K), float64(8.98846567431158e+307))
	goto U
I:
	am = p
	an = base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-int32(base.Ui32(int32(2097152))>>(uint(h)%32))) << 32)
	goto J
k:
	f = aE
	goto a
l:
	av = base.F64_mul(d, float64(0.5))
	k = base.F64_mul(d, av)
	aw = base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	ax = base.F64_sub(float64(3), base.F64_mul(av, aw))
	ay = base.F64_mul(k, base.F64_div(base.F64_sub(aw, ax), base.F64_sub(float64(6), base.F64_mul(d, ax))))
	if i == 0 {
		goto V
	}
	q = base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_sub(ay, L)), L), k)
	switch i + 1 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
	T = i << 20
	aA = base.F64_reinterpret_i64(base.I64_extend_i32_u(T+1072693248) << 32)
	if uint32(i-57) <= 4294967237 {
		goto Y
	}
	if uint32(i) <= 19 {
		goto Z
	}
	aC = base.F64_add(q, base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-T)<<32))
	aD = float64(1)
aa:
	aE = base.F64_mul(base.F64_add(base.F64_sub(d, aC), aD), aA)
	goto k
f:
	au = base.F64_sub(A, z)
	d = au
	L = base.F64_sub(base.F64_sub(A, au), z)
	i = G
	goto l
g:
	if v != 0 {
		goto ab
	}
	as = float64(0.5)
ac:
	S = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(c, float64(1.4426950408889634)), as))
	at = base.F64_convert_i32_s(S)
	z = base.F64_mul(at, float64(1.9082149292705877e-10))
	G = S
	A = base.F64_add(c, base.F64_mul(at, float64(-0.6931471803691238)))
	goto f
y:
	if uint32(n) < 1082535490 {
		goto ad
	}
	if 2146435072 <= uint32(n) {
		goto ae
	}
	if base.F64_gt(c, float64(709.782712893384)) != 0 {
		aJ = 25936976
		aO = *(*float64)(unsafe.Add(e, _consts[19]))
		aP = *(*float64)(unsafe.Add(e, _consts[19]))
		f = base.F64_mul(aO, aP)
		goto a
	}
ad:
	if base.F64_lt(base.F64_add(c, float64(1e-300)), float64(0)) == 0 {
		goto g
	}
	if v != 0 {
		aE = float64(-1)
		goto k
	}
	goto g
ae:
	if v != 0 {
		goto af
	}
	ap = c
ag:
	if base.I32_wrap_i64(W)|F&1048575 != 0 {
		goto ah
	}
	aq = ap
ai:
	f = aq
	goto a
af:
	ap = float64(-1)
	goto ag
ah:
	aq = base.F64_add(c, c)
	goto ai
z:
	if 1072734897 < uint32(n) {
		goto g
	}
	if v != 0 {
		z = float64(-1.9082149292705877e-10)
		G = -1
		A = base.F64_add(c, float64(0.6931471803691238))
		goto f
	}
	z = float64(1.9082149292705877e-10)
	G = 1
	A = base.F64_add(c, float64(-0.6931471803691238))
	goto f
A:
	d = c
	L = float64(0)
	i = 0
	goto l
ab:
	as = float64(-0.5)
	goto ac
V:
	f = base.F64_sub(d, base.F64_sub(base.F64_mul(d, ay), k))
	goto a
X:
	if base.F64_lt(d, float64(-0.25)) != 0 {
		goto aj
	}
	az = base.F64_sub(d, q)
	f = base.F64_add(base.F64_add(az, az), float64(1))
	goto a
W:
	f = base.F64_add(base.F64_mul(base.F64_sub(d, q), float64(0.5)), float64(-0.5))
	goto a
aj:
	f = base.F64_mul(base.F64_sub(q, base.F64_add(d, float64(0.5))), float64(-2))
	goto a
Y:
	N = base.F64_add(base.F64_sub(d, q), float64(1))
	if i == 1024 {
		goto ak
	}
	aB = base.F64_mul(N, aA)
al:
	f = base.F64_add(aB, float64(-1))
	goto a
ak:
	aB = base.F64_mul(base.F64_add(N, N), float64(8.98846567431158e+307))
	goto al
Z:
	aC = q
	aD = base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-int32(base.Ui32(int32(2097152))>>(uint(i)%32))) << 32)
	goto aa
s:
	aF = base.F64_neg(B)
	goto t
}
func Fn1901(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, F, q, n, r, s, c, g, t, G, u, v, w, x, H, h int32
	var o, I, J, i, j, y, K, e, k, z, l, A, p, B, C, D int32
	var L, E, N, f int32
	d = 0
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if F&16 == d {
		f = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = q & 15
	if n == 0 {
		f = d
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = 48
	if q&s == s {
		goto e
	}
	e = r
	k = n
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	l = e + k<<2
	A = k
	p = e + k<<1 + 34
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z&8 == 0 {
		goto h
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(p))))
	D = 0
	if base.B2i32(C&24 == D)|base.B2i32(C&2 == D) != 0 {
		goto b
	}
i:
	L = *(*int32)(unsafe.Add(b, uint32(l)))
	if L&7 != 4 {
		goto d
	}
b:
	E = A - 1
	if E != 0 {
		l = l - 4
		A = E
		p = p - 2
		goto g
	}
	if z&16 == 0 {
		f = d
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+36))
	e = N
	k = 8
	goto f
a:
	m.StepsLeft = a
	return f
d:
	f = 1
	goto a
e:
	c = r
	g = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = g - 1
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if G&8 != 0 {
		goto k
	}
	v = 2
	w = *(*int32)(unsafe.Add(b, uint32(c+t<<(uint(v)%32))+44))
	x = 0
	if base.B2i32(w&24 == x)|base.B2i32(w&v == x) != 0 {
		goto c
	}
l:
	H = *(*int32)(unsafe.Add(b, uint32(c+g<<2)))
	if H&7 != 4 {
		goto d
	}
c:
	h = c
	o = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(o) <= 1 {
		goto n
	}
	i = h
	j = o - 1
o:
	y = 2
	K = *(*int32)(unsafe.Add(b, uint32(j<<(uint(y)%32)+i)))
	if K == y {
		h = i
		o = j
		goto m
	}
	c = i
	g = j
	goto j
k:
	u = int32(*(*uint16)(unsafe.Add(b, uint32(c+t<<1)+36)))
	if u&24 == 0 {
		goto c
	}
	if u&2 != 0 {
		goto l
	}
	goto c
n:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I&16 == 0 {
		f = d
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(h)+36))
	i = J
	j = 8
	goto o
h:
	B = *(*int32)(unsafe.Add(b, uint32(l+40)))
	if B&24 == 0 {
		goto b
	}
	if B&2 != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn2184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C int32
	var D, e, E, F, f, G int64
	_, _, _, _, _ = i, l, u, y, C
	d = m.G0
	b = d + -64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = c - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	c = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = c - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	D = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if o == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		E = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == E {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	F = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if q == 0 {
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		G = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == G {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(s)+12))
		m.StepsLeft = c - 1
		u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+40, 8505056)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l1)))
		x = *(*int32)(unsafe.Add(a, uint32(w)+12))
		m.StepsLeft = c - 1
		y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+44, 8499449)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l1)))
		B = *(*int32)(unsafe.Add(a, uint32(A)+12))
		m.StepsLeft = c - 1
		C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+48, 8425557)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn2238(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, A, g, B, C, h, D, i, j, k, l, E, d, F, G, n int32
	var H, I, o, p, J, e, K, L, N, q, O, r, s, t, u, P int32
	var v, Q, R, w, S, T, U, x, V, W, y, z, X, c int32
	f = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < A {
		c = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&1 == 0 {
		goto b
	}
	d = g
c:
	if d&2 == 0 {
		goto d
	}
	e = d
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e&1 == 0 {
		goto f
	}
	v = e
g:
	if v&2 == 0 {
		goto h
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if W != 0 {
		goto j
	}
	y = 0
k:
	z = y + K
	if 25 <= uint32(z) {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[20])))
	c = X
a:
	m.StepsLeft = b
	return c
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+124))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	h = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < D {
		c = h
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if i&20 == 4 {
		goto m
	}
	j = -12
n:
	k = j&i | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(k)
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < E {
		c = l
		goto a
	}
	d = k
	goto c
m:
	j = -10
	goto n
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+128))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < H {
		c = n
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	o = I | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(o)
	p = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p < J {
		c = p
		goto a
	}
	e = o
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+124))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < O {
		c = q
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if r&20 == 4 {
		goto o
	}
	s = -12
p:
	t = s&r | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(t)
	u = 0
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u < P {
		c = u
		goto a
	}
	v = t
	goto g
o:
	s = -10
	goto p
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w < S {
		c = w
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	U = T | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(U)
	x = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x < V {
		c = x
		goto a
	}
	goto i
j:
	y = 12
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b
	return 0
}
func Fn2393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, c, e, y, z, ab, ac, d, A, n, ad, B, h, C, D, E int32
	var o, ae, F, G, H, k, p, q, r, I, J, K, s, L, t, N int32
	var O, u, v, P, Q, w, R, x, S, f, g, T, U, af, ag, ah int32
	var i, V, W, ai, aj, l, ak, al, am int32
	var X, Y, Z, an, j, ao, ap, aq int64
	_ = al
	aa = m.G0
	c = aa - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y != 0 {
		goto f
	}
	z = 8637704
g:
	X = *(*int64)(unsafe.Add(a, uint32(z)))
	Y = X & -4294967296
	if Y == -498216206336 {
		goto c
	}
	if Y == -485331304448 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(e-16))) = -515396075520
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
j:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(e-8)))
	Z = *(*int64)(unsafe.Add(a, uint32(ac+16)))
	if Z&-4294967296 == -523986010112 {
		i = e
		goto b
	}
	d = base.I32_wrap_i64(Z)
	if d == 0 {
		i = e
		goto b
	}
	if y == 0 {
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	A = c + 8
	n = 0
	ad = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ad == n {
		f = n
		g = n
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(c+16)))
	B = base.I32_wrap_i64(j)
	h = *(*int32)(unsafe.Add(a, uint32(d)+48))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	D = 32 - C
	if h != 0 {
		goto k
	}
	E = 0
l:
	o = h + E<<2
	if j&-4294967296 == -485331304448 {
		goto m
	}
	F = -1640531527
	G = (base.I32_wrap_i64(int64(uint64(j)>>32)) ^ base.I32_rotl(B*F, int32(5))) * F
n:
	H = G * -1640531527
	if uint32(H) <= 1 {
		goto o
	}
	k = H & -2
p:
	p = int32(uint32(k) >> (uint(C) % 32))
	q = o + p<<4
	r = h + p<<2
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		f = q
		g = r
		goto a
	}
	if k == I&-2 {
		goto q
	}
r:
	J = -1
	K = int32(int64(J<<(uint(D)%32)) ^ int64(J))
	s = K & (p + 1)
	L = o + s<<4
	t = h + s<<2
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if N == 0 {
		f = L
		g = t
		goto a
	}
	O = s
	u = 2
	v = L
	P = N
	Q = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == P&-2 {
		goto t
	}
u:
	w = (O + u) & K
	R = o + w<<4
	x = h + w<<2
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S != 0 {
		O = w
		u = u + 1
		v = R
		P = S
		Q = x
		goto s
	}
	f = R
	g = x
a:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T == 0 {
		i = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(af) < 2 {
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn2363(m, d, T+8)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1 < uint32(ag) {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = ah
b:
	*(*int64)(unsafe.Add(a, uint32(i-16))) = -515396075520
	goto d
f:
	z = e
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(X))+4))
	if ab != -2 {
		goto c
	}
	goto i
v:
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq
	V = 32
	W = d + V
	m.StepsLeft = b - 1
	Fn2366(m, W, c+24)
	a = m.M
	b = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aj != 0 {
		goto w
	}
	l = 0
x:
	if uint32(l) < 5 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(int32(uint32(l)>>2)) < uint32(ak) {
		goto e
	}
	m.StepsLeft = b - 1
	al = Fn2367(m, W, int32(uint32(l)>>1))
	a = m.M
	b = m.StepsLeft
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(am-16))) = -515396075519
	goto d
k:
	E = int32(1) << (uint(D) % 32)
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(B)+8))
	G = ae
	goto n
o:
	k = -2
	goto p
q:
	ao = *(*int64)(unsafe.Add(a, uint32(q)))
	if ao == j {
		f = q
		g = r
		goto a
	}
	goto r
t:
	ap = *(*int64)(unsafe.Add(a, uint32(v)))
	if ap == j {
		f = v
		g = Q
		goto a
	}
	goto u
w:
	l = int32(1) << (uint(V-ai) % 32)
	goto x
}
func Fn2438(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, z, n, A, B, o, p, C, D, E, k, q, F, r int32
	var ah, c, g, h, ai, aj, f, G, H, I, i, s, J, K, L, N int32
	var O, P, ak, t, Q, al, am, l, an, R, ao, S, ap, aq, ar, u int32
	var as, d, T, at, U, v, V, au, W, w, X, j, Y, av, x, y int32
	var Z, aa, ab, aw, e, ax, ac, ay, ad int32
	var az, aA int64
	_, _, _, _, _ = al, am, ap, aq, ar
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ae == 8 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto h
	}
	r = 1
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = ah + 996
	g = r << 3
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if 1044481 <= uint32(g) {
		goto j
	}
	if uint32(g) <= 4080 {
		goto k
	}
	f = (g + 4095) & 2093056
	G = 28 - base.I32_clz(f-1)
	m.StepsLeft = b - 1
	H = Fn3409(m, c, f, G, 16, h)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto l
	}
	i = H
m:
	s = i & -1048576
	J = int32(uint32(i)>>15) & 28
	K = s | J
	L = 1
	N = 12
	O = int32(uint32(i) >> (uint(N) % 32))
	P = L << (uint(O) % 32)
	ak = *(*int32)(unsafe.Add(a, uint32(K)+52))
	*(*int32)(unsafe.Add(a, uint32(K)+52)) = int32(int64(P) | int64(ak))
	t = O&255 + int32(uint32(f)>>(uint(N)%32)) - L
	Q = int32(uint32(t) >> 5)
	if uint32(t) < 256 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10874(m, Q, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b
	return ad
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	z = 0
	m.StepsLeft = b - 1
	n = Fn3408(m, af+996, 8, ag, z)
	a = m.M
	b = m.StepsLeft
	if n == z {
		ad = 0
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A != 0 {
		goto o
	}
p:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	m.StepsLeft = b
	return E
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = n
	p = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = az
	C = 8
	D = p + C
	if uint32(D) < uint32(B+A<<3) {
		o = o + C
		p = D
		goto q
	}
	goto p
h:
	if !(134217727 < uint32(k)) {
		q = 1
		F = k << 4
		r = k<<(uint(q)%32) | base.B2i32(7 < uint32(q<<(uint(0-base.I32_clz(F-q))%32)-F))
		goto i
	}
	m.StepsLeft = b
	return 0
a:
	if j == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if av == 0 {
		goto s
	}
	x = j
	y = Y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(x))) = aA
	Z = 8
	aa = y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aa) < uint32(ab+aw<<3) {
		x = x + Z
		y = aa
		goto t
	}
	e = ab
u:
	if e == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = ax + 996
	if e&1048575 == 0 {
		goto v
	}
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e&-1048576|int32(uint32(e)>>17)&4)+192))))
	if int32(uint32(ay)>>(uint(int32(uint32(e)>>14))%32))&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3417(m, ac, e)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	ad = 1
	goto e
j:
	m.StepsLeft = b - 1
	ai = Fn3407(m, c, g, h, 0)
	a = m.M
	b = m.StepsLeft
	j = ai
	goto a
k:
	m.StepsLeft = b - 1
	aj = Fn3408(m, c, g, h, 0)
	a = m.M
	b = m.StepsLeft
	j = aj
	goto a
f:
	j = X
	goto a
l:
	m.StepsLeft = b - 1
	I = Fn3410(m, c, f, G, h)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		X = 0
		goto f
	}
	i = I
	goto m
c:
	X = i
	goto f
n:
	al = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(s+Q<<2)+84)), base.Ui32(int32(1)<<(uint(t)%32))))
	if h != 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = 48
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+48))))
	ar = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(S)+48)), base.Ui32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(u)+136))
	if as != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	at = *(*int32)(unsafe.Add(a, uint32(d)+60))
	U = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if U == -1 {
		goto x
	}
	v = U
y:
	if uint32(v) <= uint32(T) {
		goto z
	}
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+72))))
	au = *(*int32)(unsafe.Add(a, uint32(d)+84))
	W = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if W == -1 {
		goto A
	}
	w = W
B:
	if uint32(V) < uint32(w) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3485(m, u, d, 29, V, w)
	a = m.M
	b = m.StepsLeft
d:
	goto c
w:
	am = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(s+J)+116)), base.Ui32(P)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	R = an + f
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21]))) = R
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	if uint32(R) <= uint32(ao<<3) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3683(m, l+4992)
	a = m.M
	b = m.StepsLeft
	goto c
x:
	v = at
	goto y
z:
	m.StepsLeft = b - 1
	Fn3485(m, u, d, 5, T, v)
	a = m.M
	b = m.StepsLeft
	goto c
A:
	w = au
	goto B
r:
	m.StepsLeft = b
	return 0
s:
	e = Y
	goto u
v:
	m.StepsLeft = b - 1
	Fn3416(m, ac, e)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn2505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bk, d, T, k, l, U, bl, V, q, W, bm, w, X, bn, Y, Z int32
	var aa, bo, x, ab, bp, ac, ad, bq, br, bs, bt, bu, y, ae, bv, f int32
	var r, af, bw, bx, by, bz, bA, ag, bB, ah, ai, aj, bC, bD, ak, bE int32
	var al, am, z, A, bF, g, bG, an, B, ao, ap, aq, C, bH, bI, ar int32
	var bJ, bK, as, bL, bM, bN, bO, at, D, bP, bQ, bR, au, av, h, i int32
	var E, bS, c, bT, aw, bU, ax, ay, az, s, aA, aB, aC, n, aD, aE int32
	var F, aF, aG, bV, bW, bX, aH, aI, bY, aJ, aK, aL, aM, G, aN, aO int32
	var H, I, aP, aQ, aR, J, aS, aT, bZ, b0, b1, aU, aV, t, b2, aW int32
	var aX, j, b3, K, aY, o, b4, b5, e, b6, p, aZ, L, a0, u, a1 int32
	var a2, a3, a4, N, a5, a6, a7, b7, a8, a9, ba, bb, bc, O, P, Q int32
	var bd, b8, be, bf, bg, R, S, bh, b9, ca, bi, bj, cb, cc, v, cd int32
	var ce, cf, cg, ch, ci int64
	_, _ = bP, cd
	bk = m.G0
	d = bk - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	if l1 == 0 {
		goto b
	}
	T = l1 & -1048576
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	if k != 0 {
		goto j
	}
	f = l1
	r = T
k:
	af = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)+8))))
	if bw != 0 {
		goto l
	}
	ag = r - -64
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(f)>>6)&16380-256)))))
	ah = int32(uint32(f) >> 3)
	if int32(uint32(bB)>>(uint(ah)%32))&1 != 0 {
		goto b
	}
	ai = 1
	aj = ah&131071 + ai
	bC = 0
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(aj)>>3)&32764-256)))))
	if int32(uint32(bD)>>(uint(aj)%32))&ai == bC {
		goto b
	}
	ak = 7
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bE<<2)+uint32(_consts[1])))
	if uint32(ak) <= uint32(al) {
		goto m
	}
	am = al
n:
	z = f | am
	A = 0
	bF = m.G0
	g = bF - 16
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(A)
	bG = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bG+172)))
	if an != 0 {
		goto o
	}
	aq = A
p:
	C = z & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if bH == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z&-8-8)))
	ar = bI & -4
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if bK != 1 {
		goto s
	}
	at = aq
t:
	if at == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D == 0 {
		goto g
	}
	bP = 8
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	bR = bQ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(D)+8)), uint32(bR))
g:
	m.G0 = g + 16
b:
	av = 16
	h = l0 + av
	i = d + 4
	E = 0
	bS = m.G0
	c = bS - av
	m.G0 = c
	bT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bT == E {
		K = E
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if aw != 0 {
		goto u
	}
	s = -2
v:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	aC = int32(uint32(s) >> (uint(aB) % 32))
	n = aA + aC<<2
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if aD == 0 {
		j = n
		goto c
	}
	if aD&-2 != s {
		goto e
	}
	if aA != 0 {
		goto w
	}
	aE = 0
x:
	F = *(*int32)(unsafe.Add(a, uint32(n+aE<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if F == aF {
		j = n
		goto c
	}
	aG = 0
	if base.B2i32(F == aG)|base.B2i32(aF == aG) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bV = Fn1424(m, F, c)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto e
	}
	cf = *(*int64)(unsafe.Add(a, uint32(c)))
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	bX = Fn1423(m, bW, c+8)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		goto y
	}
	cg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cf == cg {
		j = n
		goto c
	}
e:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = -1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	aJ = 32 - bY
	aK = int32(int64(aI<<(uint(aJ)%32)) ^ int64(aI))
	aL = aK & (aC + 1)
	aM = aL << 2
	G = aH + aM
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if aN == 0 {
		j = G
		goto c
	}
	aO = 2
	H = aO
	I = G
	aP = aN
	aQ = aH + int32(1)<<(uint(aJ)%32)<<(uint(aO)%32) + aM
	aR = aL
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP&-2 != s {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if J == aS {
		j = I
		goto c
	}
	aT = 0
	if base.B2i32(J == aT)|base.B2i32(aS == aT) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bZ = Fn1424(m, J, c)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto f
	}
	ch = *(*int64)(unsafe.Add(a, uint32(c)))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	b1 = Fn1423(m, b0, c+8)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto A
	}
	ci = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ch == ci {
		j = I
		goto c
	}
f:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = (H + aR) & aK
	t = aU + aV<<2
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aU != 0 {
		goto B
	}
	aW = 0
C:
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if aX != 0 {
		H = H + 1
		I = t
		aP = aX
		aQ = t + aW<<2
		aR = aV
		goto z
	}
	j = t
c:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	K = base.B2i32(1 < uint32(b3))
h:
	m.G0 = c + 16
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aY == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(aY&-1048576)))
	if o == 0 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	if b4 != 1 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if i == b5 {
		goto D
	}
	e = o + 128
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b6 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = -2
	L = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a0 = L * -480352335
	if uint32(a0) <= 1 {
		goto E
	}
	u = a0 & aZ
F:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a2 = int32(uint32(u) >> (uint(a1) % 32))
	a3 = a2 << 2
	a4 = p + a3
	N = *(*int32)(unsafe.Add(a, uint32(a4)))
	if N == 0 {
		goto a
	}
	a5 = 32 - a1
	if p != 0 {
		goto G
	}
	a6 = 0
H:
	a7 = p + a6<<2
	if u == N&-2 {
		goto I
	}
J:
	a8 = -1
	a9 = int32(int64(a8<<(uint(a5)%32)) ^ int64(a8))
	ba = a9 & (a2 + 1)
	bb = p + ba<<2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == 0 {
		goto a
	}
	O = 2
	P = bc
	Q = ba
	bd = bb
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == P&-2 {
		goto L
	}
M:
	be = (O + Q) & a9
	bf = p + be<<2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg != 0 {
		O = O + 1
		P = bg
		Q = be
		bd = bf
		goto K
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return K
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 4
	l = k + 128
	U = d + 8
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if bl != 1 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	q = *(*int32)(unsafe.Add(a, uint32(k)+256))
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W != 0 {
		goto N
	}
O:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if aa != 0 {
		goto P
	}
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if bq != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bt) < uint32(bu) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 20)
	a = m.M
	b = m.StepsLeft
d:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == 0 {
		goto b
	}
	ae = y & -1048576
	bv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bv != 0 {
		goto b
	}
	f = y
	r = ae
	goto k
T:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	w = bm
	X = W << 2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(V-bn) <= 1048575 {
		goto d
	}
	Y = 4
	Z = X - Y
	if Z != 0 {
		w = w + Y
		X = Z
		goto U
	}
	goto O
P:
	bo = *(*int32)(unsafe.Add(a, uint32(q)+80))
	x = bo
	ab = aa << 2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(V-bp) <= 1048575 {
		goto d
	}
	ac = 4
	ad = ab - ac
	if ad != 0 {
		x = x + ac
		ab = ad
		goto V
	}
	goto Q
R:
	m.StepsLeft = b - 1
	br = Fn1535(m, l, k+156)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto T
	}
	goto S
l:
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bx)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, by, f, bA)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	am = ak
	goto n
o:
	B = *(*int32)(unsafe.Add(a, uint32(an)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	if B != 0 {
		goto W
	}
X:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ap)
	aq = ap
	goto p
W:
	ao = 0
	m.StepsLeft = b - 1
	Fn1154(m, B, 8495374, ao, g+8, 31, ao)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	au = 0
	m.StepsLeft = b - 1
	Fn10874(m, au, au)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ar = C + 32
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(as)+3444))
	if bL == 0 {
		goto Y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(as)+3440))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.StepsLeft = b - 1
	Fn3524(m, bN, z)
	a = m.M
	b = m.StepsLeft
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	at = bO
	goto t
A:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	bU = Fn1424(m, aw, c+8)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		K = E
		goto h
	}
	ax = -2
	ce = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ay = base.I32_wrap_i64(ce) * -1640531527
	if uint32(ay) <= 1 {
		goto Z
	}
	az = ay & ax
aa:
	s = az
	goto v
Z:
	az = ax
	goto aa
w:
	aE = int32(1) << (uint(32-aB) % 32)
	goto x
B:
	aW = int32(1) << (uint(32-b2) % 32)
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = 0
	goto a
E:
	u = aZ
	goto F
G:
	a6 = int32(1) << (uint(a5) % 32)
	goto H
i:
	if uint32(R) < 2 {
		goto a
	}
	if R&1 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = 1
	bj = ca - bi
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bj
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cc != 0 {
		goto ad
	}
	v = 0
ae:
	if base.B2i32(uint32(v) < 5)|base.B2i32(uint32(int32(uint32(v)>>2)) < uint32(bj)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn1135(m, e, int32(uint32(v)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(a3+a7)))
	if b7 == L {
		R = N
		S = a4
		goto i
	}
	goto J
L:
	b8 = *(*int32)(unsafe.Add(a, uint32(a7+Q<<2)))
	if b8 == L {
		R = P
		S = bd
		goto i
	}
	goto M
ab:
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = bh
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b9 + bh
	goto ac
ad:
	v = bi << (uint(32-cb) % 32)
	goto ae
}
func Fn2609(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, i, D, c, n, o, f, p, E, q, r, F, G, j, d, s int32
	var t, g, u, H, v, w, I, J, k, e, x, y, h, z, K, A int32
	var B, L, l int32
	C = m.G0
	i = C - 16
	m.G0 = i
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = *(*int32)(unsafe.Add(a, uint32(l0)))
			n = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = n
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = o
			if f != 0 {
				if f != 0 {
					*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
					p = *(*int32)(unsafe.Add(a, uint32(f)))
					*(*int32)(unsafe.Add(a, uint32(f))) = 0
					if p != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, p)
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
				E = *(*int32)(unsafe.Add(a, uint32(l0)))
				q = E
			} else {
				q = o
			}
			if q == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
			if c != 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
				if r != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, r)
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
			F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if F != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G != 0 {
		j = l0 + 8
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			d = *(*int32)(unsafe.Add(a, uint32(j)))
			s = 0
			*(*int32)(unsafe.Add(a, uint32(j))) = s
			t = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			g = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = t
			if g != 0 {
				if g != 0 {
					*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
					u = *(*int32)(unsafe.Add(a, uint32(g)))
					*(*int32)(unsafe.Add(a, uint32(g))) = 0
					if u != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, u)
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
				H = *(*int32)(unsafe.Add(a, uint32(j)))
				v = H
			} else {
				v = t
			}
			if v == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
			if d != 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
				w = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(d))) = 0
				if w != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, w)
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
			I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if I != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if J != 0 {
		k = l0 + 16
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			e = *(*int32)(unsafe.Add(a, uint32(k)))
			x = 0
			*(*int32)(unsafe.Add(a, uint32(k))) = x
			y = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = x
			h = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = y
			if h != 0 {
				if h != 0 {
					*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
					z = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int32)(unsafe.Add(a, uint32(h))) = 0
					if z != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, z)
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
				K = *(*int32)(unsafe.Add(a, uint32(k)))
				A = K
			} else {
				A = y
			}
			if A == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
			if e != 0 {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
				B = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(e))) = 0
				if B != 0 {
					m.StepsLeft = b - 1
					Fn2133(m, B)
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
			L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			if L != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	m.G0 = i + 16
	m.StepsLeft = b
	return
}
func Fn2714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, f, i, u, v, w, q, x, y, j, z, A, k, B, C int32
	var D, g, E, F, h, l, n, o, G, H, p, I, J, d, K, r int32
	var L, N, O, P, Q, R, s, e int32
	var S int64
	c = 0
	t = m.G0
	f = t - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = c
	m.StepsLeft = b - 1
	i = Fn2660(m, l0, l2, c, c, l3)
	a = m.M
	b = m.StepsLeft
	if i == c {
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+40))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = *(*int32)(unsafe.Add(a, uint32(q)+60))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(q)+68)))
	if y&6144 != 0 {
		goto d
	}
	j = x
e:
	m.StepsLeft = b - 1
	z = Fn1766(m, w, j)
	a = m.M
	b = m.StepsLeft
	switch z {
	case 0:
		e = c
		goto a
	case 1:
		goto f
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	k = Fn3183(m, A+240, j)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	m.StepsLeft = b - 1
	Fn11114(m, l0, 213, f, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	e = c
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	S = *(*int64)(unsafe.Add(a, uint32(l0+D<<5+628)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	E = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(E) <= 19 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = (0-l)&7 + l
	o = n + 20
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(G) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	if n != 0 {
		d = n
		goto c
	}
b:
	m.StepsLeft = b - 1
	H = Fn2611(m, g, 20)
	a = m.M
	b = m.StepsLeft
	p = H
i:
	if p != 0 {
		d = p
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+73)) = uint8(J)
	e = c
	goto a
d:
	j = 0
	goto e
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+73)) = uint8(C)
	e = c
	goto a
c:
	K = 1086
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	N = L & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = base.I64_extend_i32_u(l1) | S&-4294967296
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+40))
	m.StepsLeft = b - 1
	R = Fn1762(m, Q, d)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto j
	}
	s = r
k:
	e = s
	goto a
h:
	m.StepsLeft = b - 1
	F = Fn2612(m, g, 20)
	a = m.M
	b = m.StepsLeft
	p = F
	goto i
j:
	s = d
	goto k
}
func Fn2880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, f, i, u, v, w, q, x, y, j, z, A, k, B, C int32
	var D, g, E, F, h, l, n, o, G, H, p, I, J, d, K, r int32
	var L, N, O, P, Q, R, s, e int32
	var S int64
	c = 0
	t = m.G0
	f = t - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = c
	m.StepsLeft = b - 1
	i = Fn2848(m, l0, l2, c, c, l3)
	a = m.M
	b = m.StepsLeft
	if i == c {
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+40))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = *(*int32)(unsafe.Add(a, uint32(q)+60))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(q)+68)))
	if y&6144 != 0 {
		goto d
	}
	j = x
e:
	m.StepsLeft = b - 1
	z = Fn1766(m, w, j)
	a = m.M
	b = m.StepsLeft
	switch z {
	case 0:
		e = c
		goto a
	case 1:
		goto f
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	k = Fn3183(m, A+240, j)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	m.StepsLeft = b - 1
	Fn11114(m, l0, 213, f, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	e = c
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	S = *(*int64)(unsafe.Add(a, uint32(l0+D<<5+628)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	E = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(E) <= 19 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = (0-l)&7 + l
	o = n + 20
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(G) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	if n != 0 {
		d = n
		goto c
	}
b:
	m.StepsLeft = b - 1
	H = Fn2611(m, g, 20)
	a = m.M
	b = m.StepsLeft
	p = H
i:
	if p != 0 {
		d = p
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+73)) = uint8(J)
	e = c
	goto a
d:
	j = 0
	goto e
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+73)) = uint8(C)
	e = c
	goto a
c:
	K = 1086
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	N = L & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = base.I64_extend_i32_u(l1) | S&-4294967296
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+40))
	m.StepsLeft = b - 1
	R = Fn1762(m, Q, d)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto j
	}
	s = r
k:
	e = s
	goto a
h:
	m.StepsLeft = b - 1
	F = Fn2612(m, g, 20)
	a = m.M
	b = m.StepsLeft
	p = F
	goto i
j:
	s = d
	goto k
}
func Fn2988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, k, e, p, f, d, q, w, x, y, g, r, s, l, z, n int32
	var t, c, u, A, B, C, h, v, D, E, i, F, G, j, H, I int32
	var J int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = k - o
	if base.B2i32(0 < o) == base.B2i32(e < k) {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+74)) = uint8(J)
	m.StepsLeft = b
	return 0
c:
	G = m.G0
	j = G - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	m.StepsLeft = b - 1
	H = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = H
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G0
	i = E - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	m.StepsLeft = b - 1
	F = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = F
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = k
	if 16 <= e {
		goto e
	}
	t = e
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	u = c + 1
	if u < 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c == A {
		goto g
	}
	h = u
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = h
	if uint32(h) <= uint32(c) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if v == 0 {
		goto i
	}
	D = t&15 | l1<<4
	*(*uint8)(unsafe.Add(a, uint32(v+c))) = uint8(D)
	if l2 != 0 {
		goto j
	}
k:
	if l1&253 == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	m.StepsLeft = b
	return 1
e:
	f = e
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	q = d + 1
	if q < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d == w {
		goto n
	}
	g = q
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g
	if uint32(g) <= uint32(d) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if r == 0 {
		goto p
	}
	s = 127
	if uint32(s) <= uint32(f) {
		goto q
	}
	l = f
r:
	z = l | 128
	*(*uint8)(unsafe.Add(a, uint32(r+d))) = uint8(z)
	n = f - l
	if 15 < n {
		f = n
		goto m
	}
	t = n
	goto f
n:
	m.StepsLeft = b - 1
	x = Fn3002(m, p, 1)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		g = y + 1
		goto o
	}
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
q:
	l = s
	goto r
g:
	m.StepsLeft = b - 1
	B = Fn3002(m, p, 1)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		h = C + 1
		goto h
	}
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = c
	m.StepsLeft = b
	return 1
}
func Fn2999(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, q, r, i, d, s, t, u, v, w, x, y, e, j int32
	var c, k, z, A, l, f, B, C, D, E, F, G, n, g, H, I int32
	var J, K, L int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if h != l0+192 {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if o != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		*(*int32)(unsafe.Add(a, uint32(p))) = q
	} else {
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if r != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		if i != 0 {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+132))
			s = *(*int32)(unsafe.Add(a, uint32(d)+140))
			t = *(*int32)(unsafe.Add(a, uint32(d)+144))
			*(*int32)(unsafe.Add(a, uint32(s+t<<2))) = i
			u = *(*int32)(unsafe.Add(a, uint32(d)+144))
			*(*int32)(unsafe.Add(a, uint32(d)+144)) = u + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
		} else {
		}
		v = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		w = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		*(*int32)(unsafe.Add(a, uint32(v))) = w
	} else {
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if x != 0 {
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
		if y == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			j = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+88)) = j
			if e == j {
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(e)+12))
				*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
				if c != 0 {
					k = *(*int32)(unsafe.Add(a, uint32(c)+32))
					if k != c+44 {
						m.StepsLeft = b - 1
						Fn1062(m, k)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					z = *(*int32)(unsafe.Add(a, uint32(c)))
					A = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(z))) = A
					m.StepsLeft = b - 1
					Fn1062(m, c)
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
		l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if l != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
			B = *(*int32)(unsafe.Add(a, uint32(f)+140))
			C = *(*int32)(unsafe.Add(a, uint32(f)+144))
			*(*int32)(unsafe.Add(a, uint32(B+C<<2))) = l
			D = *(*int32)(unsafe.Add(a, uint32(f)+144))
			*(*int32)(unsafe.Add(a, uint32(f)+144)) = D + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		} else {
		}
		E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		F = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		*(*int32)(unsafe.Add(a, uint32(E))) = F
	} else {
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if G != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		if n != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			H = *(*int32)(unsafe.Add(a, uint32(g)+140))
			I = *(*int32)(unsafe.Add(a, uint32(g)+144))
			*(*int32)(unsafe.Add(a, uint32(H+I<<2))) = n
			J = *(*int32)(unsafe.Add(a, uint32(g)+144))
			*(*int32)(unsafe.Add(a, uint32(g)+144)) = J + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		} else {
		}
		K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(K))) = L
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn3070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, d, Q, R, w, S, h, T, U, V, k, x, W, X int32
	var Y, Z, aa, y, ab, ac, z, A, ad, g, l, ae, af, e, n, B int32
	var ag, ah, ai, C, aj, ak, al, o, am, c, D, an, i, p, E, F int32
	var ao, ap, aq, ar, G, as, at, H, au, av, I, aw, ax, q, r, ay int32
	var f, s, J, az, aA, aB, K, aC, aD, aE, t, aF, j, aG, aH, aI int32
	var u, L, aJ, aK int32
	var aL, aM, N int64
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l3 != 0 {
		goto h
	}
	l = 0
	m.StepsLeft = b - 1
	ae = Fn3069(m, l0, v, l4, l)
	a = m.M
	b = m.StepsLeft
	if ae == l {
		u = l
		goto b
	}
i:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if af != 1020 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = n + 1
	if B < 0 {
		L = e
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n == ag {
		goto j
	}
	C = B
k:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = 52
	*(*uint8)(unsafe.Add(a, uint32(aj+n))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(e)+184))
	o = al + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = o
	am = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(am) < uint32(o) {
		goto l
	}
m:
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	D = 0
	m.StepsLeft = b - 1
	an = Fn2990(m, c, 155, l4+20)
	a = m.M
	b = m.StepsLeft
	if an == D {
		q = D
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if p != -1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = i
	F = i + 5
	if F < 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+300))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(ar-i) <= 4 {
		goto q
	}
	H = F
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = 151
	*(*uint8)(unsafe.Add(a, uint32(au+i))) = uint8(av)
	I = *(*int32)(unsafe.Add(a, uint32(c)+184))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(aw) < uint32(I) {
		goto s
	}
t:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ax+i)+1)) = aq
	r = 1
f:
	if r != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+74)) = uint8(aK)
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return u
h:
	O = *(*int32)(unsafe.Add(a, uint32(v)+16))
	P = m.G0
	d = P - 48
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	R = Fn2986(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, d+16, w, 536871021)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if S != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3088(m, d+8, w, l0, 536871021)
	a = m.M
	b = m.StepsLeft
	aM = *(*int64)(unsafe.Add(a, uint32(d)+8))
	N = aM
w:
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 536871021
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	m.StepsLeft = b - 1
	T = Fn3141(m, d+16)
	a = m.M
	b = m.StepsLeft
	if T == h {
		g = h
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+32)))
	if V != 3 {
		goto x
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = k + 1
	if x < 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == Y {
		goto z
	}
	y = x
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = 183
	*(*uint8)(unsafe.Add(a, uint32(ab+k))) = uint8(ac)
	z = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(A) <= uint32(ad) {
		g = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = A
	g = z
a:
	m.G0 = d + 48
	if g != 0 {
		goto i
	}
	m.StepsLeft = b
	return 0
u:
	g = 0
	goto a
v:
	aL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	N = aL
	goto w
x:
	g = 1
	goto a
y:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+74)) = uint8(X)
	g = h
	goto a
z:
	m.StepsLeft = b - 1
	Z = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		g = h
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = aa + 1
	goto A
d:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ay != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = s + 1
	if J < 0 {
		L = f
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if s == az {
		goto B
	}
	K = J
C:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = 228
	*(*uint8)(unsafe.Add(a, uint32(aC+s))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(f)+184))
	t = aE + 1
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = t
	aF = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(t) <= uint32(aF) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = t
g:
	j = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	aH = Fn3021(m, l0, aG, j, j)
	a = m.M
	b = m.StepsLeft
	if aH == j {
		u = j
		goto b
	}
	m.StepsLeft = b - 1
	aI = Fn3093(m, l2)
	a = m.M
	b = m.StepsLeft
	u = aI
	goto b
j:
	m.StepsLeft = b - 1
	ah = Fn11124(m, e+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
		C = ai + 1
		goto k
	}
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = o
	goto m
D:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = q
	goto f
n:
	E = p + 5
	if E < p {
		goto D
	}
	if i == E {
		q = 1
		goto c
	}
	goto o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+74)) = uint8(ap)
	r = 0
	goto f
q:
	G = 0
	m.StepsLeft = b - 1
	as = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if as == G {
		q = G
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = at + 5
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = I
	goto t
B:
	m.StepsLeft = b - 1
	aA = Fn11124(m, f+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(f)+20))
		K = aB + 1
		goto C
	}
	m.StepsLeft = b
	return 0
}
func Fn3074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ac, c, d, h, g, ad, ae, i, y, z, j, A, n, o, B int32
	var C, D, E, af, F, G, H, I, p, q, r, J, ag, K, L, N int32
	var k, O, ah, P, Q, R, S, T, s, U, ai, V, aj, W, ak, al int32
	var f, am, t, X, an, ao, Y, ap, aq, ar, Z, as, at, au, u, av int32
	var aw, v, aa, ax, ay, az, aA, aB, ab, aC, aD, aE, w, x, aF, e int32
	var aG, aH, aI int64
	l = 0
	ac = m.G0
	c = ac - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	d = c + 32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+392)))
	if ad != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N == 0 {
		goto b
	}
	k = g + 8
	O = N << 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah == l1 {
		T = k
		s = l
		goto c
	}
	P = 16
	Q = O - P
	if Q != 0 {
		k = k + P
		O = Q
		goto g
	}
b:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	W = 0
	if base.B2i32(aj == W)|base.B2i32(l1 == 536871015) == W {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
d:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if al != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+24, h, l0, l1)
	a = m.M
	b = m.StepsLeft
j:
	f = 0
	m.StepsLeft = b - 1
	am = Fn3142(m, c+4)
	a = m.M
	b = m.StepsLeft
	if am == f {
		e = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = t + 1
	if X < 0 {
		goto k
	}
	Y = l0 + 12
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == ap {
		goto l
	}
	Z = X
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(as+t))) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	u = au + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = u
	av = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(av) < uint32(u) {
		goto n
	}
o:
	m.StepsLeft = b - 1
	aw = Fn3143(m, c+4)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		e = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = v + 1
	if aa < 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == az {
		goto q
	}
	ab = aa
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ab
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = 226
	*(*uint8)(unsafe.Add(a, uint32(aC+v))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	w = 1
	x = aE - w
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = x
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(x) <= uint32(aF) {
		e = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = x
	e = w
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
c:
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(U)
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(U)
	if s != 0 {
		goto s
	}
	V = T
t:
	aG = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	goto d
e:
	if uint32(R) < 2 {
		goto b
	}
	T = 0
	s = S
	goto c
f:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ae == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = -2
	z = l1 * -1640531527
	if uint32(z) <= 1 {
		goto u
	}
	j = z & y
v:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = int32(uint32(j) >> (uint(A) % 32))
	o = *(*int32)(unsafe.Add(a, uint32(i+n<<2)))
	if o == 0 {
		goto b
	}
	B = 32 - A
	if i != 0 {
		goto w
	}
	C = 0
x:
	D = i + C<<2
	if j == o&-2 {
		goto y
	}
z:
	F = -1
	G = int32(int64(F<<(uint(B)%32)) ^ int64(F))
	H = G & (n + 1)
	I = *(*int32)(unsafe.Add(a, uint32(i+H<<2)))
	if I == 0 {
		goto b
	}
	p = 2
	q = H
	r = I
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == r&-2 {
		goto B
	}
C:
	K = (p + q) & G
	L = *(*int32)(unsafe.Add(a, uint32(i+K<<2)))
	if L != 0 {
		p = p + 1
		q = K
		r = L
		goto A
	}
	goto b
u:
	j = y
	goto v
w:
	C = int32(1) << (uint(B) % 32)
	goto x
y:
	E = D + n<<4
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == af {
		R = o
		S = E
		goto e
	}
	goto z
B:
	J = D + q<<4
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if l1 == ag {
		R = r
		S = J
		goto e
	}
	goto C
s:
	V = s
	goto t
h:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	aH = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	goto d
i:
	aI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aI
	goto j
k:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+74)) = uint8(ao)
	e = f
	goto a
l:
	m.StepsLeft = b - 1
	aq = Fn11124(m, Y, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		e = f
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = ar + 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	goto o
p:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+74)) = uint8(ay)
	e = f
	goto a
q:
	m.StepsLeft = b - 1
	aA = Fn11124(m, Y, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		e = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = aB + 1
	goto r
}
func Fn3091(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, n, x, e, o, y, L, N, O, P, Q, z, R, S, T, p int32
	var U, g, d, V, W, j, A, X, Y, Z, aa, ab, B, ac, ad, ae int32
	var af, q, C, ag, ah, D, ai, aj, r, ak, s, al, b, am, t, an int32
	var ao, E, k, ap, aq, ar, as, at, au, F, G, av, aw, h, ax, H int32
	var ay, az, aA, aB, aC, aD, l, f, u, I, aE, aF, aG, aH, aI, J int32
	var aJ, aK, aL, v, w, aM, i int32
	_ = ac
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if K == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(n)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(x)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = o + x
	if y < n {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == O {
		goto h
	}
	z = y
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = 228
	*(*uint8)(unsafe.Add(a, uint32(R+o))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(e)+184))
	p = T + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = p
	U = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(U) < uint32(p) {
		goto j
	}
k:
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 29
	W = 6
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = j + 3
	if A < g {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(Z-j) <= 2 {
		goto m
	}
	B = A
n:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	ac = 25497192
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if ad&1 != 0 {
		goto o
	}
p:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = af + j
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(V)
	C = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	if 0 <= C {
		D = C
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag+j)+1)))
	D = ah + 2
q:
	ai = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+184))
	r = ai + (aj - D)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = r
	ak = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(ak) < uint32(r) {
		goto r
	}
s:
	s = 1
c:
	if s == 0 {
		i = g
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if al == 0 {
		goto f
	}
	b = l0 + 4
	am = m.G0
	t = am - 16
	m.G0 = t
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an != 0 {
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if ao == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E != 0 {
		goto t
	}
u:
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(au)
d:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	av = Fn2990(m, G, 154, l0+8)
	a = m.M
	c = m.StepsLeft
	if av == 0 {
		l = F
		goto b
	}
	m.StepsLeft = c - 1
	aw = Fn2991(m, G, t+12)
	a = m.M
	c = m.StepsLeft
	if aw == 0 {
		l = F
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	H = 1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay != 0 {
		l = H
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if az != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 424
	aA = *(*int32)(unsafe.Add(a, uint32(h)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+424)) = l0 + 24
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+80))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	l = H
b:
	m.G0 = t + 16
	if l == 0 {
		i = g
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = u + 1
	if I < 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u == aG {
		goto x
	}
	J = I
y:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = 226
	*(*uint8)(unsafe.Add(a, uint32(aJ+u))) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(f)+184))
	v = 1
	w = aL - v
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = w
	aM = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(w) <= uint32(aM) {
		i = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = w
	i = v
a:
	m.StepsLeft = c
	return i
g:
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+74)) = uint8(N)
	m.StepsLeft = c
	return 0
h:
	m.StepsLeft = c - 1
	P = Fn11124(m, e+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if P != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
		z = Q + 1
		goto i
	}
	m.StepsLeft = c
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = p
	goto k
l:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+74)) = uint8(Y)
	s = 0
	goto c
m:
	m.StepsLeft = c - 1
	aa = Fn2959(m, d+12, 3)
	a = m.M
	c = m.StepsLeft
	if aa != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
		B = ab + 3
		goto n
	}
	s = 0
	goto c
o:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = ae + 1
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = r
	goto s
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+140))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+144))
	*(*int32)(unsafe.Add(a, uint32(ap+aq<<2))) = E
	ar = *(*int32)(unsafe.Add(a, uint32(k)+144))
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+74)) = uint8(aF)
	m.StepsLeft = c
	return 0
x:
	m.StepsLeft = c - 1
	aH = Fn11124(m, f+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if aH == 0 {
		i = g
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = aI + 1
	goto y
}
func Fn3138(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Q, h, k, i, R, S, T, U, v, V, W, X, Y, Z, aa int32
	var w, x, y, z, ab, l, c, A, f, ac, e, ad, B, p, C, ae int32
	var D, d, E, g, af, ag, ah, ai, F, aj, ak, al, am, an, G, q int32
	var n, H, I, J, r, s, ao, K, t, L, o, ap, aq, ar, N, as int32
	var at, au, av, O, aw, ax, P, ay, j int32
	_ = ad
	u = 0
	Q = m.G0
	h = Q - 48
	m.G0 = h
	k = l0 + 424
	i = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if R == 1 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if Y == i {
		goto e
	}
	w = i
f:
	x = w + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = x
	if uint32(x) < uint32(i) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	if y != 0 {
		goto h
	}
	z = 2
i:
	ab = 91
	*(*uint16)(unsafe.Add(a, uint32(i<<1+z))) = uint16(ab)
j:
	*(*float64)(unsafe.Add(a, uint32(h))) = l1
	l = 0
	c = l0 + 420
	A = 16
	f = h + A
	ac = m.G0
	e = ac - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 30
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	m.StepsLeft = b - 1
	ad = Fn10906(m, e+A, 8497246, h)
	a = m.M
	b = m.StepsLeft
	B = 29
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(B) <= uint32(p) {
		goto k
	}
	C = p
l:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(ae)
	m.G0 = e + 32
	D = p + f
	d = D - f
	E = l0 + 424
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if af == 1 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(al-g) < uint32(d) {
		goto n
	}
	G = g
o:
	q = G + d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	if uint32(q) < uint32(g) {
		goto p
	}
	if f != 0 {
		goto q
	}
	n = 1
r:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H != 0 {
		goto s
	}
	I = 2
t:
	J = g<<1 + I
	if uint32(d) <= 15 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn315(m, n, d, J, q-g)
	a = m.M
	b = m.StepsLeft
b:
	t = 1
c:
	if t == 0 {
		j = l
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if ap == 1 {
		goto v
	}
	if o == L {
		goto w
	}
	O = o
x:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	ax = 93
	*(*uint16)(unsafe.Add(a, uint32(aw+O<<1))) = uint16(ax)
y:
	P = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = ay + P
	j = P
a:
	m.G0 = h + 48
	m.StepsLeft = b
	return j
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if uint32(S) < uint32(i+1) {
		goto z
	}
	v = i
A:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	W = 91
	*(*uint8)(unsafe.Add(a, uint32(v+V))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = X + 1
	goto j
z:
	m.StepsLeft = b - 1
	T = Fn1105(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		j = u
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	v = U
	goto A
e:
	m.StepsLeft = b - 1
	Z = Fn1106(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		j = u
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	w = aa
	goto f
h:
	z = y
	goto i
k:
	C = B
	goto l
p:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ag) < uint32(d+g) {
		goto B
	}
	F = g
C:
	if d != 0 {
		goto D
	}
E:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak + d
	goto b
B:
	m.StepsLeft = b - 1
	ah = Fn1105(m, E, d)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
		F = ai
		goto C
	}
	t = 0
	goto c
D:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, aj+F, f, d)
	goto E
n:
	m.StepsLeft = b - 1
	am = Fn1106(m, E, d)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		an = *(*int32)(unsafe.Add(a, uint32(c)+16))
		G = an
		goto o
	}
	t = 0
	goto c
q:
	n = f
	goto r
s:
	I = H
	goto t
u:
	if f == D {
		goto b
	}
	r = J
	s = n
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ao)
	K = s + 1
	if uint32(K) < uint32(d+n) {
		r = r + 2
		s = K
		goto F
	}
	goto b
v:
	if o == L {
		goto G
	}
	N = o
H:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	at = 93
	*(*uint8)(unsafe.Add(a, uint32(N+as))) = uint8(at)
	goto y
G:
	m.StepsLeft = b - 1
	aq = Fn1105(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		j = l
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	N = ar
	goto H
w:
	m.StepsLeft = b - 1
	au = Fn1106(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		j = l
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	O = av
	goto x
}
func Fn3167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, n, o, p, q, r, s, e, t, u, f, g, h, i, v, w int32
	var j, b, x, y, k, z, A, B, C, D int32
	var l int64
	d = l0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if n != d {
		goto a
	}
	if d == 1147 {
		goto c
	}
	if 25 < uint32((d-1122)&65535) {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(q))) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2 + 12
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	m.StepsLeft = c
	return l1
a:
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(t) <= 31 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = (0-g)&7 + g
	i = h + 32
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(v) < uint32(i))|base.B2i32(uint32(i) < uint32(g)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	if h != 0 {
		b = h
		goto f
	}
b:
	m.StepsLeft = c - 1
	w = Fn2611(m, e, 32)
	a = m.M
	c = m.StepsLeft
	j = w
g:
	if j == 0 {
		goto h
	}
	b = j
f:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(d)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	y = x & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(y)
	l = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = l
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(k) < uint32(base.I32_wrap_i64(l)) {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2 + 12
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B + 1
	m.StepsLeft = c
	return b
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if o&1 == 0 {
		goto d
	}
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+73)) = uint8(D)
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	u = Fn2612(m, e, 32)
	a = m.M
	c = m.StepsLeft
	j = u
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	goto j
}
func Fn3171(m *base.Module, l0 int32) int32 {
	F := m.M
	var c, a, h, G, d, r, s, t, f, b, u, v, i, w, H, j int32
	var I, x, g, e, k, l, n, o, p, y, z, A, B, q, C, D int32
	var E int32
	c = 0
	a = *(*int32)(unsafe.Add(F, uint32(l0)))
	h = a & -268238848
	if h != 537001984 {
		goto e
	}
	d = int32(uint32(a) >> 6)
	r = d & 255
	if uint32(r) <= 9 {
		goto f
	}
	if uint32(r) <= 35 {
		f = d + 87
		goto a
	}
	s = d & 255
	if uint32(s) <= 61 {
		f = d + 29
		goto a
	}
	if s == 62 {
		goto g
	}
	t = 95
h:
	f = t
a:
	b = a & 63
	if uint32(b) <= 9 {
		goto i
	}
	if uint32(b) <= 35 {
		goto j
	}
	if uint32(b) <= 61 {
		goto k
	}
	if b == 62 {
		goto l
	}
	u = 95
m:
	g = u
b:
	e = f
	k = g
	l = c
	n = c
	o = 1
	p = 0
c:
	y = 0
	if p == y {
		goto n
	}
	B = e
	q = y
o:
	if l == 0 {
		E = q
		goto d
	}
	C = 5
	D = -1640531527
	return base.I32_rotl((B&255^base.I32_rotl(q, C))*D, C) * D
d:
	return E
p:
	x = 1
	e = a
	k = c
	l = x
	n = c
	o = c
	p = x
	goto c
q:
	v = a & 255
	i = 10
	w = base.I32_div_u_s(v, i)
	H = base.I32_rem_u_s(w, i)
	j = 48
	I = base.I32_div_u_s(v, int32(100))
	e = I | j
	k = H | j
	l = 1
	n = a - w*i | j
	o = c
	p = 0
	goto c
e:
	if h == 536936448 {
		goto p
	}
	if h != 536870912 {
		goto q
	}
	G = *(*int32)(unsafe.Add(F, uint32(a&65535*12)+uint32(_consts[26])))
	E = G
	goto d
f:
	f = d | 48
	goto a
g:
	t = 36
	goto h
i:
	g = b | 48
	goto b
j:
	g = b + 87
	goto b
k:
	g = b + 29
	goto b
l:
	u = 36
	goto m
n:
	z = 255
	if o != 0 {
		goto r
	}
	A = n
s:
	B = A
	q = (e&z | k&z<<16) * -1640531527
	goto o
r:
	A = e
	goto s
}
func Fn3350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, c, o, ar, as, at, e, au, F, d, G, av, H, I, J int32
	var aw, k, p, q, K, u, ax, i, L, N, v, ay, O, az, w, P int32
	var aA, Q, x, aB, R, S, T, U, y, aC, V, aD, W, X, Y, g int32
	var aE, Z, r, aF, aG, aH, z, aI, l, s, t, aa, A, aJ, j, ab int32
	var ac, B, aK, ad, aL, C, ae, aM, af, D, aN, ag, ah, ai, aj, E int32
	var aO, ak, aP, al, am, an, h, aQ, ao, aR, ap, aS, aT, n int32
	aq = m.G0
	f = aq - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1&64512 != 55296 {
		e = l1
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(ar) <= uint32(o) {
		e = l1
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if as&64512 != 56320 {
		e = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = o + 2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	e = at + l1<<10 - 56613888
d:
	if e&-2 == 8232 {
		goto k
	}
	d = c + 8
	G = e - 1114112
	if uint32(G) <= 4293918719 {
		goto l
	}
	av = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(av)
	H = e&1023 | -9216
	I = f + 12
m:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(H)
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if J == aw {
		goto n
	}
	Z = J
o:
	r = 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	*(*uint16)(unsafe.Add(a, uint32(aF+Z<<(uint(r)%32)))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = aH + r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	if uint32(G) < 4293918720 {
		n = r
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aI == z {
		goto p
	}
	ao = z
q:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = 1
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	*(*uint16)(unsafe.Add(a, uint32(aR+ao<<(uint(ap)%32)))) = uint16(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aT + ap
	n = r
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
k:
	au = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = au - 2
	F = 0
	m.StepsLeft = b - 1
	Fn11114(m, c, 303, F, 1)
	a = m.M
	b = m.StepsLeft
	n = F
	goto c
l:
	H = e
	I = f + 14
	goto m
n:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == c+24 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto s
	}
	if 536870911 < uint32(p) {
		goto t
	}
	q = 1
	K = p << 2
	i = p<<(uint(q)%32) | base.B2i32(uint32(q) < uint32(q<<(uint(0-base.I32_clz(K-q))%32)-K))
e:
	if c+24 == k {
		goto u
	}
	S = 1
	T = i << (uint(S) % 32)
	m.StepsLeft = b - 1
	U = Fn1064(m, k, T)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		X = U
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&1 == 0 {
		goto v
	}
	V = y & -2
	aD = *(*int32)(unsafe.Add(a, uint32(V)+112))
	m.StepsLeft = b - 1
	W = Fn5610(m, aD, 2, T, k, V)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		X = W
		goto f
	}
	g = 0
a:
	if g == 0 {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = aE
	goto o
t:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u&1 != 0 {
		goto x
	}
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+74)) = uint8(ax)
	g = 0
	goto a
r:
	i = 64
	goto e
s:
	i = 1
	goto e
x:
	m.StepsLeft = b - 1
	Fn6732(m, u&-2)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto a
g:
	g = Y
	goto a
u:
	L = i << 1
	m.StepsLeft = b - 1
	N = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto y
	}
	Q = k
	x = N
z:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = aB << 1
	if R != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	g = 1
	goto a
y:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v&1 == 0 {
		goto C
	}
	O = v & -2
	az = *(*int32)(unsafe.Add(a, uint32(O)+112))
	w = 0
	m.StepsLeft = b - 1
	P = Fn5610(m, az, w, L, w, O)
	a = m.M
	b = m.StepsLeft
	if P == w {
		Y = 0
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = aA
	x = P
	goto z
C:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+73)) = uint8(ay)
	g = 0
	goto a
A:
	base.MemoryCopy(m, x, Q, R)
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	Y = S
	goto g
v:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+73)) = uint8(aC)
	g = 0
	goto a
w:
	n = 0
	goto c
p:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == c+24 {
		goto D
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto E
	}
	if 536870911 < uint32(s) {
		goto F
	}
	t = 1
	aa = s << 2
	j = s<<(uint(t)%32) | base.B2i32(uint32(t) < uint32(t<<(uint(0-base.I32_clz(aa-t))%32)-aa))
h:
	if c+24 == l {
		goto G
	}
	ah = 1
	ai = j << (uint(ah) % 32)
	m.StepsLeft = b - 1
	aj = Fn1064(m, l, ai)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		am = aj
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E&1 == 0 {
		goto H
	}
	ak = E & -2
	aP = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	m.StepsLeft = b - 1
	al = Fn5610(m, aP, 2, ai, l, ak)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		am = al
		goto i
	}
	h = 0
b:
	if h == 0 {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = aQ
	goto q
F:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A&1 != 0 {
		goto J
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+74)) = uint8(aJ)
	h = 0
	goto b
D:
	j = 64
	goto h
E:
	j = 1
	goto h
J:
	m.StepsLeft = b - 1
	Fn6732(m, A&-2)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto b
j:
	h = an
	goto b
G:
	ab = j << 1
	m.StepsLeft = b - 1
	ac = Fn1061(m, ab)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto K
	}
	af = l
	D = ac
L:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = aN << 1
	if ag != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	h = 1
	goto b
K:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&1 == 0 {
		goto O
	}
	ad = B & -2
	aL = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	C = 0
	m.StepsLeft = b - 1
	ae = Fn5610(m, aL, C, ab, C, ad)
	a = m.M
	b = m.StepsLeft
	if ae == C {
		an = 0
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = aM
	D = ae
	goto L
O:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+73)) = uint8(aK)
	h = 0
	goto b
M:
	base.MemoryCopy(m, D, af, ag)
	goto N
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	an = ah
	goto j
H:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+73)) = uint8(aO)
	h = 0
	goto b
I:
	n = 0
	goto c
}
func Fn3448(m *base.Module, l0 int32, l1 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, f, g, v, h, w, x, y, z, A, B, C, D, E, F, b int32
	var o, G, H, I, i, p, q, J, K, L, N, O, P, r, Q, R int32
	var d, s, S, T, U, V, W, j, t, X, Y, Z, k, aa, ab, ac int32
	var e, l, ad int32
	var u int64
	_, _ = R, aa
	n = l0 + 16
	u = *(*int64)(unsafe.Add(a, uint32(n)))
	if uint64(u) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(u)
	g = f & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+32))
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if w == 0 {
		goto b
	}
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(x)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if y == 1 {
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[1])))
	m.StepsLeft = c - 1
	Fn3508(m, D, f, F)
	a = m.M
	c = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(n))) = l1
	if uint64(l1) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l1)&-1048576)))
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if o != l0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch G {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if J != 1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if K != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	N = *(*int32)(unsafe.Add(a, uint32(b)+172))
	O = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(N) < uint32(O) {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if P == 0 {
		goto k
	}
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	s = *(*int32)(unsafe.Add(a, uint32(d)+144))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+968))
	if T == 3 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if U != 99 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = W - 1
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(t) <= uint32(j) {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(X+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = Y - -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	k = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	aa = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(k)+1260)), base.Ui32(int32(1))))
	ab = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+1276)), uint32(ab))
	m.StepsLeft = c - 1
	Fn7353(m, k)
	a = m.M
	c = m.StepsLeft
a:
	m.StepsLeft = c
	return
d:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+68))
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if A != C {
		goto b
	}
	goto e
n:
	ac = m.G0
	e = ac - 1056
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
	ad = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = c - 1
	Fn973(m, ad, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	p = 1
	if uint32(i) <= uint32(p) {
		goto o
	}
	q = i
p:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	m.StepsLeft = c
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+196))
	i = I
	goto c
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+196))
	i = H + 1
	goto c
o:
	q = p
	goto p
i:
	m.StepsLeft = c - 1
	L = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if L == 0 {
		goto n
	}
	goto j
k:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(r)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+252))
	R = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Q)+2284)), base.Ui32(r)))
	goto l
m:
	m.StepsLeft = c - 1
	Fn10874(m, j, t)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3449(m *base.Module, l0 int32, l1 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, f, g, y, i, z, A, B, C, D, E, F, G, H, I, b int32
	var p, h, J, K, q, j, r, s, t, L, N, O, P, Q, R, u int32
	var S, T, d, v, U, V, W, X, Y, k, w, Z, aa, ab, l, ac int32
	var ad, ae, e, n, af int32
	var x int64
	_, _ = T, ac
	o = l0 + 24
	x = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(x) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(x)
	g = f & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+32))
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if z == 0 {
		goto b
	}
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(A)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if B == 1 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[1])))
	m.StepsLeft = c - 1
	Fn3508(m, G, f, I)
	a = m.M
	c = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(o))) = l1
	if uint64(l1) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l1)&-1048576)))
	if b == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if p != l0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if 2 <= uint32(h) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+196))
	q = K + h
	if q == 0 {
		goto c
	}
	j = q
h:
	r = base.B2i32(h != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = r
	s = 2
	if uint32(j) <= uint32(s) {
		goto i
	}
	t = j
j:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = t - r
	m.StepsLeft = c
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+68))
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if D != F {
		goto b
	}
	goto f
k:
	ae = m.G0
	e = ae - 1056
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
	af = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = c - 1
	Fn973(m, af, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if L != 1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if N != 0 {
		goto a
	}
	if p != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	P = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(P) < uint32(Q) {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if R == 0 {
		goto n
	}
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	v = *(*int32)(unsafe.Add(a, uint32(d)+144))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+968))
	if V == 3 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if W != 99 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = Y - 1
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(w) <= uint32(k) {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+k<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = aa - -1048576
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	l = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ac = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(l)+1260)), base.Ui32(int32(1))))
	ad = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+1276)), uint32(ad))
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+196))
	j = J + 2
	goto h
i:
	t = s
	goto j
l:
	m.StepsLeft = c - 1
	O = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if O == 0 {
		goto k
	}
	goto m
n:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(u)
	S = *(*int32)(unsafe.Add(a, uint32(b)+252))
	T = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(S)+2284)), base.Ui32(u)))
	goto o
p:
	m.StepsLeft = c - 1
	Fn10874(m, k, w)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3489(m *base.Module, l0 int32) {
	var n uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, at, c, K, L, N, au, d, o, f, O, av, P, Q, g, aw int32
	var R, S, T, U, p, q, r, s, t, ax, u, h, ay, v, w, az int32
	var x, V, aA, aB, aC, aD, W, aE, aF, X, aG, aH, i, e, j, Y int32
	var aI, Z, aa, k, aJ, ab, ac, ad, ae, y, z, A, B, C, aK, D int32
	var l, aL, E, F, aM, af, G, ag, aN, aO, aP, aQ, ah, aR, ai, aS int32
	var aT, aj, aU, ak, al, aV, aW, am, aX, aY, an, aZ, a0, a1, a2, H int32
	var a3, a4, ao, a5, ap, a6, a7, aq, a8, a9, ar, ba, bb, bc, bd, I int32
	var be, bf, as, bg int32
	_, _, _, _, _, _ = ay, aL, a3, a5, be, bg
	J = 0
	at = m.G0
	c = at - 32
	m.G0 = c
	K = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	L = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	m.StepsLeft = b - 1
	N = Fn1044(m, K)
	a = m.M
	b = m.StepsLeft
	if N == J {
		goto h
	}
	aj = N
i:
	aU = m.G1
	ak = 40
	*(*int32)(unsafe.Add(a, uint32(aU+ak))) = aj
	al = 8530256
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV+ak)))
	m.StepsLeft = b - 1
	am = Fn927(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, _consts[28]))
	if aX < 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aY = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	an = aY
k:
	aZ = *(*int32)(unsafe.Add(a, _consts[29]))
	a0 = *(*int32)(unsafe.Add(a, _consts[30]))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if a1 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	a2 = Fn1018(m, al)
	a = m.M
	b = m.StepsLeft
	H = 25925896
	m.StepsLeft = b - 1
	a3 = Fn985(m, al, a2, 1, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, H)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b - 1
	a4 = Fn1018(m, am)
	a = m.M
	b = m.StepsLeft
	ao = 25925896
	m.StepsLeft = b - 1
	a5 = Fn985(m, am, a4, 1, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = a0
	*(*int32)(unsafe.Add(a, _consts[29])) = aZ
	if base.B2i32(an == 0) == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = 8530192
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+40)))
	m.StepsLeft = b - 1
	aq = Fn927(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, _consts[28]))
	if a8 < 0 {
		goto o
	}
	m.StepsLeft = b - 1
	a9 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ar = a9
p:
	ba = *(*int32)(unsafe.Add(a, _consts[29]))
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bc == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	bd = Fn1018(m, ap)
	a = m.M
	b = m.StepsLeft
	I = 25925896
	m.StepsLeft = b - 1
	be = Fn985(m, ap, bd, 1, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, I)
	a = m.M
	b = m.StepsLeft
q:
	m.StepsLeft = b - 1
	bf = Fn1018(m, aq)
	a = m.M
	b = m.StepsLeft
	as = 25925896
	m.StepsLeft = b - 1
	bg = Fn985(m, aq, bf, 1, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, as)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = bb
	*(*int32)(unsafe.Add(a, _consts[29])) = ba
	if base.B2i32(ar == 0) == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(aT+40))) = F
	goto e
u:
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(aS+40))) = w
	goto e
h:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if au != 0 {
		goto v
	}
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = b - 1
	Fn3491(m, l0, aH+840, c+12)
	a = m.M
	b = m.StepsLeft
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = j & 128
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = j & 15
	if Z == i {
		z = i
		A = i
		goto a
	}
	aa = m.G1
	k = aa + 52
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aJ != ab&1073741823 {
		E = 63
		goto b
	}
	if j&3 != 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ac == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac - 1
	F = 0
x:
	if F != 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aM != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != ai {
		goto A
	}
B:
	m.G0 = c + 32
	m.StepsLeft = b
	return
v:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	O = f & 128
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = f & 15
	if P == o {
		q = o
		r = o
		goto c
	}
	Q = m.G1
	g = Q + 52
	aw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw != R&1073741823 {
		v = 63
		goto d
	}
	if f&3 != 1 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if S == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S - 1
	w = 0
C:
	if w != 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if az != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	X = Fn1044(m, aF)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		aj = X
		goto i
	}
	goto w
d:
	w = v
	goto C
c:
	s = d + 4
F:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(t), base.Ui32(q)))
	if t != ax {
		goto F
	}
	u = 0
	if base.B2i32(P == u)|base.B2i32(O == u) == u {
		goto G
	}
H:
	h = 0
	if base.B2i32(av == h)&base.B2i32(h <= t) != 0 {
		v = h
		goto d
	}
	ay = base.AtomicNotify(m, s, int32(0), int32(1))
	v = h
	goto d
g:
	if O != 0 {
		goto I
	}
J:
	T = R << 1 & (f << 29) >> 31 & 2147483647
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	if p == Q+124 {
		q = T
		r = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p-4))) = U
	q = T
	r = g
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = d + 16
	goto J
G:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = 0
	goto H
D:
	x = 0
	V = J
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+x)))
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+324))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, aB)
	a = m.M
	b = m.StepsLeft
	W = V + 1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(W) < uint32(aE) {
		x = x + 4
		V = W
		goto K
	}
	goto E
b:
	F = E
	goto x
a:
	B = e + 4
L:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	aK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(C), base.Ui32(z)))
	if C != aK {
		goto L
	}
	D = 0
	if base.B2i32(Z == D)|base.B2i32(Y == D) == D {
		goto M
	}
N:
	l = 0
	if base.B2i32(aI == l)&base.B2i32(l <= C) != 0 {
		E = l
		goto b
	}
	aL = base.AtomicNotify(m, B, int32(0), int32(1))
	E = l
	goto b
f:
	if Y != 0 {
		goto O
	}
P:
	ad = ab << 1 & (j << 29) >> 31 & 2147483647
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	if y == aa+124 {
		z = ad
		A = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y-4))) = ae
	z = ad
	A = k
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = e + 16
	goto P
M:
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = 0
	goto N
y:
	af = 0
	G = af
	ag = af
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+G)))
	aP = *(*int32)(unsafe.Add(a, _consts[33]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+324))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, aO)
	a = m.M
	b = m.StepsLeft
	ah = ag + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(ah) < uint32(aR) {
		G = G + 4
		ag = ah
		goto Q
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto B
j:
	an = 0
	goto k
m:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	ar = 0
	goto p
r:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn3496(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, l, n, f, o, c, P, p, q, r, Q, g, s, t, u, v int32
	var w, h, x, d, y, z, A, R, i, B, C, D, E, F, j, G int32
	var e, H, I, J, S, k, K, L, N int32
	O = *(*int32)(unsafe.Add(a, uint32(l0)+840))
	if O != 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if n != 0 {
			f = l
			o = n << 2
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				c = *(*int32)(unsafe.Add(a, uint32(f)))
				if c != 0 {
					P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
					if P == 0 {
					} else {
						p = *(*int32)(unsafe.Add(a, uint32(c)+8))
						if p == 0 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, p)
							a = m.M
							b = m.StepsLeft
						}
					}
					m.StepsLeft = b - 1
					Fn1062(m, c)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				q = 4
				r = o - q
				if r != 0 {
					f = f + q
					o = r
					continue
				}
				break
				break
			}
			Q = *(*int32)(unsafe.Add(a, uint32(l0)))
			g = Q
		} else {
			g = l
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
		s = l0 + 12
		if s != g {
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 32
			*(*int32)(unsafe.Add(a, uint32(l0))) = s
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		u = l0 + 152
		if t != u {
			m.StepsLeft = b - 1
			Fn1062(m, t)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 32
			*(*int32)(unsafe.Add(a, uint32(l0)+140)) = u
		} else {
		}
		v = *(*int32)(unsafe.Add(a, uint32(l0)+280))
		w = *(*int32)(unsafe.Add(a, uint32(l0)+284))
		if w != 0 {
			h = v
			x = w << 2
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				d = *(*int32)(unsafe.Add(a, uint32(h)))
				if d != 0 {
					y = *(*int32)(unsafe.Add(a, uint32(d)))
					if y != d+12 {
						m.StepsLeft = b - 1
						Fn1062(m, y)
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
				z = 4
				A = x - z
				if A != 0 {
					h = h + z
					x = A
					continue
				}
				break
				break
			}
			R = *(*int32)(unsafe.Add(a, uint32(l0)+280))
			i = R
		} else {
			i = v
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+284)) = 0
		B = l0 + 292
		if B != i {
			m.StepsLeft = b - 1
			Fn1062(m, i)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 32
			*(*int32)(unsafe.Add(a, uint32(l0)+280)) = B
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+424)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(l0)+420))
		D = l0 + 432
		if C != D {
			m.StepsLeft = b - 1
			Fn1062(m, C)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 32
			*(*int32)(unsafe.Add(a, uint32(l0)+420)) = D
		} else {
		}
		E = *(*int32)(unsafe.Add(a, uint32(l0)+560))
		F = *(*int32)(unsafe.Add(a, uint32(l0)+564))
		if F != 0 {
			j = E
			G = F << 2
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				e = *(*int32)(unsafe.Add(a, uint32(j)))
				if e != 0 {
					H = *(*int32)(unsafe.Add(a, uint32(e)))
					if H != e+12 {
						m.StepsLeft = b - 1
						Fn1062(m, H)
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
				I = 4
				J = G - I
				if J != 0 {
					j = j + I
					G = J
					continue
				}
				break
				break
			}
			S = *(*int32)(unsafe.Add(a, uint32(l0)+560))
			k = S
		} else {
			k = E
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+564)) = 0
		K = l0 + 572
		if K != k {
			m.StepsLeft = b - 1
			Fn1062(m, k)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0)+568)) = 32
			*(*int32)(unsafe.Add(a, uint32(l0)+560)) = K
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 0
		L = *(*int32)(unsafe.Add(a, uint32(l0)+700))
		N = l0 + 712
		if L == N {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, L)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0)+708)) = 32
			*(*int32)(unsafe.Add(a, uint32(l0)+700)) = N
		}
	}
	m.StepsLeft = b
	return
}
func Fn3592(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ay, x, y, g, n, h, az, z, o, aA, aB, c, aC, aD, A int32
	var B, C, aE, D, E, F, aF, aG, e, G, aH, aI, H, I, J, K int32
	var aJ, aK, L, N, O, aL, P, aM, aN, p, Q, aO, aP, R, aQ, S int32
	var aR, f, T, aS, aT, U, V, W, X, aU, aV, Y, Z, aa, aW, ab int32
	var aX, aY, q, ac, aZ, a0, ad, a1, ae, a2, a3, af, ag, a4, a5, a6 int32
	var d, ah, a7, ai, i, j, r, aj, ak, s, t, a8, al, am, an, ao int32
	var u, ap, aq, ar, as, v, l, a9, at, au, av, aw, k, ba, ax, bb int32
	var bc, bd, be int32
	_, _, _, _, _, _ = aF, aK, aM, aV, aX, a6
	w = l1 & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(w)+32))
	x = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if x == 1 {
		goto f
	}
	y = int32(uint32(l1) >> 3)
	g = int32(1) << (uint(y) % 32)
	n = w - -64
	h = n + int32(uint32(l1)>>6)&16380 - 256
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if g&az != 0 {
		goto f
	}
	z = y & 131071
	if int32(1)<<(uint(x)%32)&12 != 0 {
		goto j
	}
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if a3&g != 0 {
		goto a
	}
	af = 1
	ag = z + af
	a4 = 0
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(ag)>>3)&32764-256)))))
	if int32(uint32(a5)>>(uint(ag)%32))&af == a4 {
		goto a
	}
	a6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah == a7 {
		goto k
	}
	ax = ah
l:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bb+ax<<2))) = l1 | 7
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bc + 1
a:
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(be)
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
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if aD&g != 0 {
		goto b
	}
	if aC != 2 {
		goto m
	}
	E = g
	F = h
n:
	aF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(E)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if e != 0 {
		goto o
	}
p:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) < 2 {
		goto b
	}
	T = f & -1048576
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if aS != 0 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	U = int32(uint32(f) >> 3)
	V = int32(1) << (uint(U) % 32)
	W = T - -64
	X = W + int32(uint32(f)>>6)&16380 - 256
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	if V&aU != 0 {
		goto c
	}
	if aT == 2 {
		goto q
	}
	Y = 1
	Z = U&131071 + Y
	aa = W + int32(uint32(Z)>>3)&32764 - 256
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	ab = Y << (uint(Z) % 32)
	if aW&ab != 0 {
		goto c
	}
	aX = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aa))), base.Ui32(ab)))
r:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aY) < uint32(q+1) {
		goto s
	}
	ad = q
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(a1+ad<<2))) = f | ae
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a2 + ae
b:
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = aA
	goto a
m:
	A = 1
	B = z + A
	C = n + int32(uint32(B)>>3)&32764 - 256
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	D = A << (uint(B) % 32)
	if aE&D != 0 {
		goto b
	}
	E = D
	F = C
	goto n
o:
	G = e & -1048576
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if aH != 0 {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	H = int32(uint32(e) >> 3)
	I = int32(1) << (uint(H) % 32)
	J = G - -64
	K = J + int32(uint32(e)>>6)&16380 - 256
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if I&aJ != 0 {
		goto d
	}
	if aI == 2 {
		goto u
	}
	L = 1
	N = H&131071 + L
	O = J + int32(uint32(N)>>3)&32764 - 256
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	P = L << (uint(N) % 32)
	if aL&P != 0 {
		goto d
	}
	aM = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(P)))
v:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aN) < uint32(p+1) {
		goto w
	}
	R = p
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(aQ+R<<2))) = e | S
	aR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aR + S
y:
	goto p
d:
	goto y
u:
	aK = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(K))), base.Ui32(I)))
	goto v
z:
	m.StepsLeft = b - 1
	Fn3529(m, c, e)
	a = m.M
	b = m.StepsLeft
	goto d
w:
	Q = 0
	m.StepsLeft = b - 1
	aO = Fn3528(m, c+36, int32(1)<<(uint(Q-base.I32_clz(p))%32))
	a = m.M
	b = m.StepsLeft
	if aO == Q {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	R = aP
	goto x
c:
	goto b
q:
	aV = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(X))), base.Ui32(V)))
	goto r
A:
	m.StepsLeft = b - 1
	Fn3529(m, c, f)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	ac = 0
	m.StepsLeft = b - 1
	aZ = Fn3528(m, c+36, int32(1)<<(uint(ac-base.I32_clz(q))%32))
	a = m.M
	b = m.StepsLeft
	if aZ == ac {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ad = a0
	goto t
B:
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bd)
	goto a
k:
	ai = 0
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 4 {
		goto C
	}
	m.StepsLeft = b - 1
	r = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aj != 0 {
		goto E
	}
g:
	an = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	k = an
e:
	if k == 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = ba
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
	u = 1
	ap = 0
	aq = 3
	ar = j << (uint(aq) % 32)
	as = j<<(uint(u)%32) | base.B2i32(uint32(aq) < uint32(u<<(uint(ap-base.I32_clz(ar-u))%32)-ar))
	m.StepsLeft = b - 1
	v = Fn1061(m, as<<2)
	a = m.M
	b = m.StepsLeft
	if v == ap {
		aw = ai
		goto h
	}
	l = ai
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i+l)))
	*(*int32)(unsafe.Add(a, uint32(l+v))) = a9
	at = l + 4
	if uint32(i+at) < uint32(i+j<<2) {
		l = at
		goto G
	}
	au = v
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
	s = r
	t = ak
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	al = 4
	am = t + al
	if uint32(am) < uint32(aj<<2+ak) {
		s = s + al
		t = am
		goto I
	}
	goto g
	goto g
}
func Fn3677(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, K, L, N, O, P, j, Q, R, o, S, T, U, g, V int32
	var W, z, A, p, k, B, X, Y, C, D, q, E, r, c, l, Z int32
	var f, s, F, aa, ab, t, G, h, ac, ad, u, H, v, w, ae, af int32
	var ag, ah, ai, aj, ak, x, i, al, am, I, an int32
	var e, n, J int64
	_, _, _, _ = N, P, W, an
	y = m.G0
	d = y + -64
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if K == 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1012))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	m.StepsLeft = b - 1
	N = Fn3480(m, L, y+-48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	m.StepsLeft = b - 1
	P = Fn3480(m, O, d)
	a = m.M
	b = m.StepsLeft
	j = 0
	m.StepsLeft = b - 1
	Fn3678(m, l0, l0, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3678(m, l0, l0+72, j)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	m.StepsLeft = b - 1
	Fn3489(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if R == 1 {
		goto h
	}
i:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[34]))))
	if S == 1 {
		goto j
	}
	g = o
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3184)))
	if V != 1 {
		goto c
	}
	W = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+3188)), base.Ui32(int32(1))))
	z = *(*int32)(unsafe.Add(a, uint32(g)+112))
	A = z << 2
	p = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if z == 0 {
		q = p
		goto d
	}
	k = p
	B = A
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if Y != 1 {
		q = k
		goto d
	}
	C = 4
	D = B - C
	if D != 0 {
		k = k + C
		B = D
		goto l
	}
a:
	an = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+3188)), base.Ui32(int32(1))))
c:
	m.G0 = d - -64
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto i
j:
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[35]))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	g = U
	goto k
d:
	E = A + p
	if q == E {
		goto a
	}
	r = q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	l = 0
	Z = m.G0
	f = Z - 16
	m.G0 = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if s == l {
		t = l
		goto e
	}
	F = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+193)))
	if aa&1 == F {
		t = F
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1305)))
	t = ab ^ 1
e:
	G = 0
	h = base.B2i32(s != G)
	if s == G {
		u = l
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+194)))
	if ac&1 == 0 {
		u = l
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1306)))
	u = ad ^ 1
f:
	H = 1
	v = t & H
	w = u & H
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1307)))
	if ae != h {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1308)))
	if af != v {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1309)))
	if ag != w {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1310)))
	if ah == h {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ai)
	m.StepsLeft = b - 1
	Fn6653(m, f)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+1314)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+1313)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+1312)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+1311)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+1310)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+1309)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+1308)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+1307)) = uint8(h)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(x)
	m.StepsLeft = b - 1
	Fn3841(m, c, ak+840, f+12)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(c)+2308))
	if i == x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = 0
	J = 0
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = J
	*(*int64)(unsafe.Add(a, uint32(i)+124)) = J
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1308)))
	am = al ^ 1
	*(*uint8)(unsafe.Add(a, uint32(i)+162)) = uint8(am)
g:
	m.G0 = f + 16
	I = r + 4
	if I != E {
		r = I
		goto m
	}
	goto a
	goto a
}
func Fn3704(m *base.Module, l0 int32) {
	var g uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, z, A, B, C, D, f, E, n, F, G, e, h, H, i int32
	var j, I, o, p, J, q, r, s, K, k, d, L, t, u, v, w int32
	var x, N, O, l, P, Q int32
	var R, S int64
	_, _ = D, J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25401252
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if uint32(z) < 5 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+52))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(f)
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+25)) = uint16(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25400680
	n = l0 + 128
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F == f {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if G == 0 {
		goto a
	}
	e = l0 + 140
f:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(h), base.Ui32(h|-2147483648)))
	if h != H {
		goto f
	}
	i = l0 + 136
g:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	I = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(j), base.Ui32(j+1)))
	if j != I {
		goto g
	}
	o = 2147483647
	p = 0
	J = base.AtomicNotify(m, i, p, o)
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q&o == p {
		goto a
	}
	r = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, e, 0, r)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s&2147483647 != 0 {
		r = s
		goto h
	}
a:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if 3 <= uint32(K) {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if k == L {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(k)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+48))
	v = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if u|v != 0 {
		goto i
	}
	if k != 2 {
		goto b
	}
	w = 0
	if t&1 == w {
		goto b
	}
	x = w
j:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	R = *(*int64)(unsafe.Add(a, uint32(d)+36))
	S = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = R
	N = x & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(N)
b:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if O != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == l0+4 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
c:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
i:
	x = t ^ 1
	goto j
}
func Fn3747(m *base.Module, l0 int32) {
	var i uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, s, f int64
	var D, d, E, F, t, u, j, g, G, c, k, v, l, w, H, x int32
	var n, o, y, p, I, J, K, L, z, A, B, q, C, N, O, h int32
	var P int32
	_, _, _, _ = E, F, L, N
	e = 0
	D = m.G0
	d = D - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	m.StepsLeft = b - 1
	E = Fn3480(m, l0+4800, d)
	a = m.M
	b = m.StepsLeft
	F = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t != 0 {
		goto b
	}
c:
	N = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	O = m.G0
	h = O - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	m.StepsLeft = b - 1
	P = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = P
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = u
e:
	i++
	if i&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G == 5 {
		goto f
	}
g:
	C = j + 4
	if C != u+t<<2 {
		j = C
		goto e
	}
	goto c
f:
	c = 0
h:
	i++
	if i&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = c & 255
	if 45 <= uint32(k) {
		goto d
	}
	v = 2
	l = k << (uint(v) % 32)
	w = g + 212 + l
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if H != v {
		goto a
	}
	x = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(x))
	n = l + (g + 752)
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == x {
		goto a
	}
	y = l + (g + 572)
	p = *(*int32)(unsafe.Add(a, uint32(y)))
	if p == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
a:
	r = base.I64_extend_i32_u(c)
	L = base.B2i32(63 < uint32(c))
	if 63 < uint32(c) {
		goto k
	}
	s = 63
l:
	if 63 < uint32(c) {
		goto m
	}
	z = 63
n:
	A = c
	f = r
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == s {
		goto p
	}
	B = A + 1
	if int64(2)<<(uint(f)%64)&34634276256694 == 0 {
		A = B
		f = f + 1
		goto o
	}
	q = B
q:
	if q != 64 {
		c = q
		goto h
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	goto j
k:
	s = r
	goto l
m:
	z = c
	goto n
p:
	q = z + 1
	goto q
}
func Fn3848(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, r, l, s, n, e, f, o, t, c, g, u, j, v, w, x int32
	var y, z, A, B, C, D, d, h, E, k, F, G, H, I, J, K int32
	var L, N, O, p, q, P, Q, R int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i != 0 {
		goto c
	}
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(q)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	r = m.G1
	l = r + 172
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	n = int32(1) << (uint(32-s) % 32)
	e = i
	f = i + n<<2
	o = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(t) < 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if c == 0 {
		goto b
	}
	g = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+32))
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if v == 0 {
		goto b
	}
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(w)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if x == 1 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, B, c, D)
	a = m.M
	b = m.StepsLeft
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto a
	}
	h = d & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+32))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if F == 0 {
		goto a
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(G)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if H == 1 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, L, d, O)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	p = o - 1
	if p != 0 {
		e = e + 4
		f = f + 8
		o = p
		goto g
	}
	goto d
h:
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+68))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != A {
		goto b
	}
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+68))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if J != K {
		goto a
	}
	goto k
e:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(R)
	goto f
}
func Fn4002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, h, f, n, o, p, q, c, r, i, e, j, s, t, u int32
	var v, w, x, y, z, d, A, B, C, k, D, E, F, G, H, I int32
	var J, K, L, N, O int32
	_, _, _ = p, q, O
	l = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if l == 1 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch r {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613643
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	n = Fn3887(m, f, 8628560, 13)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn3887(m, n, 8519407, 7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn3887(m, o, 8629114, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4071(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3986(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
g:
	m.StepsLeft = b - 1
	q = Fn3887(m, f, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4072(m, h, l2)
	a = m.M
	b = m.StepsLeft
	goto h
e:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if C != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(k&3 != 2)|k&4 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if G == 0 {
		goto i
	}
b:
	m.StepsLeft = b - 1
	H = Fn3985(m, l2, l1, l0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return H
f:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i != 0 {
		d = i
		goto a
	}
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(j&3 != 2)|j&4 != 0 {
		d = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s != 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if t != 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if u != 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if v != 0 {
		d = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w&1 != 0 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, c, l0+8)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d = z
a:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+188))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if I&1 == 0 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+244))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, c, l0+8)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn4088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, C, k, aQ, o, aR, aS, p, D, E, F, aT, aU, G, af, aV int32
	var q, aW, aX, r, H, I, J, aY, aZ, K, ag, l, ah, d, ai, aj int32
	var f, ak, al, am, L, s, i, a0, a1, an, a2, ao, a3, a4, ap, a5 int32
	var a6, a7, N, aq, a8, ar, a9, as, ba, at, bb, bc, bd, be, au, t int32
	var bf, O, av, u, bg, P, h, Q, bh, aw, v, bi, bj, w, R, S int32
	var T, bk, bl, U, c, ax, ay, az, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, x, bw, bx, y, V, W, X, by, bz, Y, aA, bA, z, bB int32
	var bC, A, Z, aa, ab, bD, bE, ac, aB, n, aC, e, aD, aE, g, aF int32
	var aG, aH, ad, B, j, bF, bG, aI, bH, aJ, bI, bJ, aK, bK, bL, bM int32
	var ae, aL, bN, aM, bO, aN, bP, aO, bQ, bR, bS, bT, bU int32
	_, _, _, _, _ = ba, bc, bq, bP, bR
	aP = m.G0
	C = aP - 32
	m.G0 = C
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1084))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if uint32(aR) <= 15 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = (0-D)&7 + D
	F = E + 16
	aT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(uint32(aT) < uint32(F))|base.B2i32(uint32(F) < uint32(D)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	if E != 0 {
		af = E
		goto q
	}
c:
	m.StepsLeft = b - 1
	aU = Fn2611(m, o, 16)
	a = m.M
	b = m.StepsLeft
	G = aU
r:
	if G == 0 {
		goto s
	}
	af = G
q:
	m.StepsLeft = b - 1
	aV = Fn4155(m, af, k, l2, 0)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aW) <= 51 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = (0-H)&7 + H
	J = I + 52
	aY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aY) < uint32(J))|base.B2i32(uint32(J) < uint32(H)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = J
	if I != 0 {
		ag = I
		goto u
	}
d:
	m.StepsLeft = b - 1
	aZ = Fn2611(m, q, 52)
	a = m.M
	b = m.StepsLeft
	K = aZ
v:
	if K == 0 {
		goto w
	}
	ag = K
u:
	m.StepsLeft = b - 1
	l = Fn4035(m, ag, aV, l4, l3, aQ)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	if ah == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	if d == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai == 0 {
		goto x
	}
	f = ai
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(l) < uint32(ak) {
		goto y
	}
	if uint32(l) <= uint32(ak) {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am != 0 {
		f = am
		goto e
	}
	L = f
	s = f + 4
g:
	m.StepsLeft = b - 1
	i = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	aS = Fn2612(m, o, 16)
	a = m.M
	b = m.StepsLeft
	G = aS
	goto r
t:
	m.StepsLeft = b - 1
	aX = Fn2612(m, q, 52)
	a = m.M
	b = m.StepsLeft
	K = aX
	goto v
a:
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if a6 == 1 {
		goto A
	}
B:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au == -1 {
		goto C
	}
	O = au
D:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if av == -1 {
		goto E
	}
	P = av
F:
	h = C + 12
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Q)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+36))
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if uint32(bi) <= 59 {
		goto G
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(w)+4))
	S = (0-R)&7 + R
	T = S + 60
	bk = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if base.B2i32(uint32(bk) < uint32(T))|base.B2i32(uint32(T) < uint32(R)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = T
	if S != 0 {
		c = S
		goto H
	}
h:
	m.StepsLeft = b - 1
	bl = Fn2611(m, v, 60)
	a = m.M
	b = m.StepsLeft
	U = bl
I:
	if U == 0 {
		goto J
	}
	c = U
H:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407728
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	if ay == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4053(m, az, c)
	a = m.M
	b = m.StepsLeft
i:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if bm == 1 {
		goto K
	}
L:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(bw) <= 15 {
		goto M
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)+4))
	W = (0-V)&7 + V
	X = W + 16
	by = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(by) < uint32(X))|base.B2i32(uint32(X) < uint32(V)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = X
	if W != 0 {
		aA = W
		goto N
	}
j:
	m.StepsLeft = b - 1
	bz = Fn2611(m, x, 16)
	a = m.M
	b = m.StepsLeft
	Y = bz
O:
	if Y == 0 {
		goto P
	}
	aA = Y
N:
	m.StepsLeft = b - 1
	bA = Fn4155(m, aA, k, l1, 0)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if uint32(bB) <= 51 {
		goto Q
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aa = (0-Z)&7 + Z
	ab = aa + 52
	bD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if base.B2i32(uint32(bD) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ab
	if aa != 0 {
		aB = aa
		goto R
	}
k:
	m.StepsLeft = b - 1
	bE = Fn2611(m, z, 52)
	a = m.M
	b = m.StepsLeft
	ac = bE
S:
	if ac == 0 {
		goto T
	}
	aB = ac
R:
	m.StepsLeft = b - 1
	n = Fn4035(m, aB, bA, l4^1, bu, bv)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	if aC == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	if e == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD == 0 {
		goto U
	}
	g = aD
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(n) < uint32(aF) {
		goto V
	}
	if uint32(n) <= uint32(aF) {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH != 0 {
		g = aH
		goto l
	}
	ad = g
	B = g + 4
n:
	m.StepsLeft = b - 1
	j = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto a
x:
	aj = d + 4
	L = aj
	s = aj
	goto g
y:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al != 0 {
		f = al
		goto e
	}
	L = f
	s = f
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(a1)))
	if an != 0 {
		goto X
	}
	ao = i
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn3977(m, a3, ao)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a4 + ap
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5 + ap
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = a2
	goto Y
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	N = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	aq = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aq < a9 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	bc = Fn3887(m, ar, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	m.StepsLeft = b - 1
	Fn4070(m, be, l)
	a = m.M
	b = m.StepsLeft
	goto B
Z:
	as = aq
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ba = Fn3887(m, ar, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	at = as + 1
	bb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if at < bb {
		as = at
		goto ab
	}
	goto aa
C:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 65535 <= t {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	O = t
	goto D
ac:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bf)
	goto ad
E:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 65535 <= u {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 1
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	P = u
	goto F
ae:
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bg)
	goto af
J:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	bj = Fn2612(m, v, 60)
	a = m.M
	b = m.StepsLeft
	U = bj
	goto I
K:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	m.StepsLeft = b - 1
	bp = Fn4127(m, bo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bq = Fn3887(m, bp, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn4070(m, bs, bt)
	a = m.M
	b = m.StepsLeft
	goto L
T:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	bx = Fn2612(m, x, 16)
	a = m.M
	b = m.StepsLeft
	Y = bx
	goto O
Q:
	m.StepsLeft = b - 1
	bC = Fn2612(m, z, 52)
	a = m.M
	b = m.StepsLeft
	ac = bC
	goto S
b:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if bL == 1 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	bU = Fn4100(m, h, l0, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + 32
	m.StepsLeft = b
	return bU
m:
	goto b
U:
	aE = e + 4
	ad = aE
	B = aE
	goto n
V:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG != 0 {
		g = aG
		goto l
	}
	ad = g
	B = g
	goto n
W:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(bG)))
	if aI != 0 {
		goto ai
	}
	aJ = j
aj:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bI, aJ)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bJ + aK
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bK + aK
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	aJ = bH
	goto aj
ag:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	ae = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	aL = 0
	bN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aL < bO {
		goto ak
	}
o:
	m.StepsLeft = b - 1
	bR = Fn3887(m, aM, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	m.StepsLeft = b - 1
	Fn4070(m, bT, n)
	a = m.M
	b = m.StepsLeft
	goto ah
ak:
	aN = aL
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bP = Fn3887(m, aM, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	aO = aN + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aO < bQ {
		aN = aO
		goto al
	}
	goto o
	goto o
}
func Fn4089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, C, af, o, aQ, D, k, ag, p, aR, E, h, F, aS, ah, q int32
	var aT, aU, r, G, H, I, aV, aW, J, c, ai, aj, ak, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, s, a7, a8, t, K, L, N, a9, ba int32
	var O, al, bb, u, bc, bd, v, P, Q, R, be, bf, S, am, l, an int32
	var d, ao, ap, f, aq, ar, as, T, w, i, bg, bh, at, bi, au, bj int32
	var bk, av, bl, bm, bn, U, aw, bo, ax, bp, ay, bq, az, br, bs, bt int32
	var bu, bv, bw, x, bx, by, y, V, W, X, bz, bA, Y, aA, bB, z int32
	var bC, bD, A, Z, aa, ab, bE, bF, ac, aB, n, aC, e, aD, aE, g int32
	var aF, aG, aH, ad, B, j, bG, bH, aI, bI, aJ, bJ, bK, aK, bL, bM int32
	var bN, ae, aL, bO, aM, bP, aN, bQ, aO, bR, bS, bT, bU int32
	_, _, _, _, _ = a1, bq, bs, bQ, bS
	aP = m.G0
	C = aP - 32
	m.G0 = C
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if af == -1 {
		goto p
	}
	D = af
q:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1084))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag == -1 {
		goto r
	}
	E = ag
s:
	h = C + 12
	F = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aT) <= 59 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = (0-G)&7 + G
	I = H + 60
	aV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aV) < uint32(I))|base.B2i32(uint32(I) < uint32(G)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	if H != 0 {
		c = H
		goto u
	}
c:
	m.StepsLeft = b - 1
	aW = Fn2611(m, q, 60)
	a = m.M
	b = m.StepsLeft
	J = aW
v:
	if J == 0 {
		goto w
	}
	c = J
u:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407728
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	if aj == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4053(m, ak, c)
	a = m.M
	b = m.StepsLeft
d:
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if aX == 1 {
		goto x
	}
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if uint32(a7) <= 15 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	L = (0-K)&7 + K
	N = L + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(a9) < uint32(N))|base.B2i32(uint32(N) < uint32(K)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = N
	if L != 0 {
		al = L
		goto A
	}
e:
	m.StepsLeft = b - 1
	ba = Fn2611(m, s, 16)
	a = m.M
	b = m.StepsLeft
	O = ba
B:
	if O == 0 {
		goto C
	}
	al = O
A:
	m.StepsLeft = b - 1
	bb = Fn4155(m, al, k, l2, 0)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if uint32(bc) <= 51 {
		goto D
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Q = (0-P)&7 + P
	R = Q + 52
	be = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(be) < uint32(R))|base.B2i32(uint32(R) < uint32(P)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = R
	if Q != 0 {
		am = Q
		goto E
	}
f:
	m.StepsLeft = b - 1
	bf = Fn2611(m, u, 52)
	a = m.M
	b = m.StepsLeft
	S = bf
F:
	if S == 0 {
		goto G
	}
	am = S
E:
	m.StepsLeft = b - 1
	l = Fn4035(m, am, bb, l4, a5, a6)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	if an == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	if d == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao == 0 {
		goto H
	}
	f = ao
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(l) < uint32(aq) {
		goto I
	}
	if uint32(l) <= uint32(aq) {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if as != 0 {
		f = as
		goto g
	}
	T = f
	w = f + 4
i:
	m.StepsLeft = b - 1
	i = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 65535 <= o {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + 1
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	D = o
	goto q
K:
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aQ)
	goto L
r:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 65535 <= p {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	E = p
	goto s
M:
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aR)
	goto N
w:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	aU = Fn2612(m, q, 60)
	a = m.M
	b = m.StepsLeft
	J = aU
	goto v
x:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	m.StepsLeft = b - 1
	a0 = Fn4127(m, aZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a1 = Fn3887(m, a0, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn4070(m, a3, a4)
	a = m.M
	b = m.StepsLeft
	goto y
G:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	a8 = Fn2612(m, s, 16)
	a = m.M
	b = m.StepsLeft
	O = a8
	goto B
D:
	m.StepsLeft = b - 1
	bd = Fn2612(m, u, 52)
	a = m.M
	b = m.StepsLeft
	S = bd
	goto F
a:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if bm == 1 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	bv = Fn4100(m, h, l0, l)
	a = m.M
	b = m.StepsLeft
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	bx = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(bx) <= 15 {
		goto Q
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)+4))
	W = (0-V)&7 + V
	X = W + 16
	bz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(bz) < uint32(X))|base.B2i32(uint32(X) < uint32(V)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = X
	if W != 0 {
		aA = W
		goto R
	}
j:
	m.StepsLeft = b - 1
	bA = Fn2611(m, x, 16)
	a = m.M
	b = m.StepsLeft
	Y = bA
S:
	if Y == 0 {
		goto T
	}
	aA = Y
R:
	m.StepsLeft = b - 1
	bB = Fn4155(m, aA, k, l1, 0)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	bC = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if uint32(bC) <= 51 {
		goto U
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aa = (0-Z)&7 + Z
	ab = aa + 52
	bE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if base.B2i32(uint32(bE) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ab
	if aa != 0 {
		aB = aa
		goto V
	}
k:
	m.StepsLeft = b - 1
	bF = Fn2611(m, z, 52)
	a = m.M
	b = m.StepsLeft
	ac = bF
W:
	if ac == 0 {
		goto X
	}
	aB = ac
V:
	m.StepsLeft = b - 1
	n = Fn4035(m, aB, bB, l4, bv, bw)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	if aC == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	if e == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD == 0 {
		goto Y
	}
	g = aD
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(n) < uint32(aF) {
		goto Z
	}
	if uint32(n) <= uint32(aF) {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH != 0 {
		g = aH
		goto l
	}
	ad = g
	B = g + 4
n:
	m.StepsLeft = b - 1
	j = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto a
H:
	ap = d + 4
	T = ap
	w = ap
	goto i
I:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar != 0 {
		f = ar
		goto g
	}
	T = f
	w = f
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(bh)))
	if at != 0 {
		goto ab
	}
	au = i
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bj, au)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + av
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl + av
	goto h
ab:
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	au = bi
	goto ac
O:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	U = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	aw = 0
	bo = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aw < bp {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	bs = Fn3887(m, ax, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	m.StepsLeft = b - 1
	Fn4070(m, bu, l)
	a = m.M
	b = m.StepsLeft
	goto P
ad:
	ay = aw
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bq = Fn3887(m, ax, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	az = ay + 1
	br = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if az < br {
		ay = az
		goto af
	}
	goto ae
X:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	by = Fn2612(m, x, 16)
	a = m.M
	b = m.StepsLeft
	Y = by
	goto S
U:
	m.StepsLeft = b - 1
	bD = Fn2612(m, z, 52)
	a = m.M
	b = m.StepsLeft
	ac = bD
	goto W
b:
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if bM == 1 {
		goto ag
	}
ah:
	m.G0 = C + 32
	m.StepsLeft = b
	return n
m:
	goto b
Y:
	aE = e + 4
	ad = aE
	B = aE
	goto n
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG != 0 {
		g = aG
		goto l
	}
	ad = g
	B = g
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if aI != 0 {
		goto ai
	}
	aJ = j
aj:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bJ, aJ)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bK + aK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bL + aK
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	aJ = bI
	goto aj
ag:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	ae = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	aL = 0
	bO = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aL < bP {
		goto ak
	}
o:
	m.StepsLeft = b - 1
	bS = Fn3887(m, aM, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	m.StepsLeft = b - 1
	Fn4070(m, bU, n)
	a = m.M
	b = m.StepsLeft
	goto ah
ak:
	aN = aL
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bQ = Fn3887(m, aM, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	aO = aN + 1
	bR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aO < bR {
		aN = aO
		goto al
	}
	goto o
	goto o
}
func Fn4101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, S, T, j, U, V, k, p, q, r, W, X, s, c, Y, B int32
	var Z, C, l, aa, ab, n, t, u, v, ac, ad, w, d, D, i, E int32
	var e, F, G, f, H, I, J, x, o, h, ae, af, K, ag, L, ah int32
	var ai, N, aj, ak, al, y, O, am, P, an, Q, ao, R, ap, aq, ar int32
	var as, at, au, g, z, av int32
	_, _ = ao, aq
	A = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
	if A != 0 {
		goto i
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(aa) <= 59 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u = (0-t)&7 + t
	v = u + 60
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(ac) < uint32(v))|base.B2i32(uint32(v) < uint32(t)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	if u != 0 {
		d = u
		goto k
	}
b:
	m.StepsLeft = b - 1
	ad = Fn2611(m, l, 60)
	a = m.M
	b = m.StepsLeft
	w = ad
l:
	if w == 0 {
		goto m
	}
	d = w
k:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l7
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(d))) = 25407728
	i = d
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l3)+1076))
	if E == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F == 0 {
		goto o
	}
	f = F
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(i) < uint32(H) {
		goto p
	}
	if uint32(i) <= uint32(H) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J != 0 {
		f = J
		goto c
	}
	x = f
	o = f + 4
e:
	m.StepsLeft = b - 1
	h = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	au = m.G0
	g = au - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8402548
	z = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, z, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	av = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn973(m, av, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = z
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(U) <= 67 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = (0-p)&7 + p
	r = q + 68
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(W) < uint32(r))|base.B2i32(uint32(r) < uint32(p)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	if q != 0 {
		c = q
		goto g
	}
f:
	m.StepsLeft = b - 1
	X = Fn2611(m, j, 68)
	a = m.M
	b = m.StepsLeft
	s = X
s:
	if s != 0 {
		c = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = c
	goto n
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l7
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l4
	goto t
r:
	m.StepsLeft = b - 1
	V = Fn2612(m, j, 68)
	a = m.M
	b = m.StepsLeft
	s = V
	goto s
j:
	m.StepsLeft = b - 1
	ab = Fn2612(m, l, 60)
	a = m.M
	b = m.StepsLeft
	w = ab
	goto l
a:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ak == 1 {
		goto u
	}
v:
	m.StepsLeft = b
	return l0
d:
	goto a
o:
	G = e + 4
	x = G
	o = G
	goto e
p:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I != 0 {
		f = I
		goto c
	}
	x = f
	o = f
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(af)))
	if K != 0 {
		goto w
	}
	L = h
x:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, ah, L)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai + N
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj + N
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	L = ag
	goto x
u:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+1076))
	y = *(*int32)(unsafe.Add(a, uint32(al)+16))
	O = 0
	am = *(*int32)(unsafe.Add(a, uint32(y)+8))
	P = *(*int32)(unsafe.Add(a, uint32(am)+20))
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if O < an {
		goto y
	}
h:
	m.StepsLeft = b - 1
	aq = Fn3887(m, P, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+1076))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn4070(m, as, at)
	a = m.M
	b = m.StepsLeft
	goto v
y:
	Q = O
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ao = Fn3887(m, P, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	R = Q + 1
	ap = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if R < ap {
		Q = R
		goto z
	}
	goto h
	goto h
}
func Fn4108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, e, at, n, J, au, K, L, av, o, aw, ax, p, u, v, w int32
	var ay, az, x, d, N, aA, O, aB, aC, y, P, f, Q, R, h, S int32
	var T, U, z, q, j, aD, aE, V, aF, W, aG, aH, X, aI, aJ, aK int32
	var A, Y, aL, Z, aM, aa, aN, ab, aO, aP, aQ, aR, l, aS, aT, aU int32
	var aV, ac, aW, r, aX, aY, s, B, C, D, aZ, a0, E, c, ad, a1 int32
	var ae, a2, a3, F, af, g, ag, ah, i, ai, aj, ak, G, t, k, a4 int32
	var a5, al, a6, am, a7, a8, an, a9, ba, bb, H, ao, bc, ap, bd, aq int32
	var be, ar, bf, bg, bh, bi, I int32
	_, _, _, _ = aN, aP, be, bg
	as = m.G0
	e = as - 16
	m.G0 = e
	if l3 != 0 {
		goto o
	}
	n = 0
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(au)
	K = n | 1
	if J != 0 {
		goto q
	}
	L = K
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	av = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if uint32(aw) <= 67 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+4))
	v = (0-u)&7 + u
	w = v + 68
	ay = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(uint32(ay) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	if v != 0 {
		d = v
		goto e
	}
d:
	m.StepsLeft = b - 1
	az = Fn2611(m, o, 68)
	a = m.M
	b = m.StepsLeft
	x = az
t:
	if x != 0 {
		d = x
		goto e
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = at << 1
	goto p
q:
	L = n
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l3
	P = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if P == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	if f == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Q == 0 {
		goto v
	}
	h = Q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(d) < uint32(S) {
		goto w
	}
	if uint32(d) <= uint32(S) {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U != 0 {
		h = U
		goto f
	}
	z = h
	q = h + 4
h:
	m.StepsLeft = b - 1
	j = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(O)+36))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(d))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = N
	goto u
s:
	m.StepsLeft = b - 1
	ax = Fn2612(m, o, 68)
	a = m.M
	b = m.StepsLeft
	x = ax
	goto t
a:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if aJ == 1 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	l = Fn4075(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		I = l
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aV)
	if J != 0 {
		goto A
	}
	ac = n
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	aW = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	r = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(aX) <= 67 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+4))
	C = (0-B)&7 + B
	D = C + 68
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(aZ) < uint32(D))|base.B2i32(uint32(D) < uint32(B)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = D
	if C != 0 {
		c = C
		goto j
	}
i:
	m.StepsLeft = b - 1
	a0 = Fn2611(m, r, 68)
	a = m.M
	b = m.StepsLeft
	E = a0
D:
	if E != 0 {
		c = E
		goto j
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto a
v:
	R = f + 4
	z = R
	q = R
	goto h
w:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T != 0 {
		h = T
		goto f
	}
	z = h
	q = h
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(aE)))
	if V != 0 {
		goto E
	}
	W = j
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aG, W)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aH + X
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aI + X
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	W = aF
	goto F
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	A = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	Y = 0
	aL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if Y < aM {
		goto G
	}
H:
	m.StepsLeft = b - 1
	aP = Fn3887(m, Z, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	m.StepsLeft = b - 1
	Fn4070(m, aR, d)
	a = m.M
	b = m.StepsLeft
	goto z
G:
	aa = Y
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aN = Fn3887(m, Z, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	ab = aa + 1
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if ab < aO {
		aa = ab
		goto I
	}
	goto H
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return I
A:
	ac = K
	goto B
J:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	af = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if af == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	if g == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag == 0 {
		goto K
	}
	i = ag
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(c) < uint32(ai) {
		goto L
	}
	if uint32(c) <= uint32(ai) {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ak != 0 {
		i = ak
		goto k
	}
	G = i
	t = i + 4
m:
	m.StepsLeft = b - 1
	k = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ad
	goto J
C:
	m.StepsLeft = b - 1
	aY = Fn2612(m, r, 68)
	a = m.M
	b = m.StepsLeft
	E = aY
	goto D
c:
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ba != 1 {
		I = c
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	H = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	ao = 0
	bc = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ao < bd {
		goto N
	}
n:
	m.StepsLeft = b - 1
	bg = Fn3887(m, ap, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	m.StepsLeft = b - 1
	Fn4070(m, bi, c)
	a = m.M
	b = m.StepsLeft
	I = c
	goto b
l:
	goto c
K:
	ah = g + 4
	G = ah
	t = ah
	goto m
L:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj != 0 {
		i = aj
		goto k
	}
	G = i
	t = i
	goto m
M:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(a5)))
	if al != 0 {
		goto O
	}
	am = k
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn3977(m, a7, am)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a8 + an
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a9 + an
	goto l
O:
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	am = a6
	goto P
N:
	aq = ao
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	be = Fn3887(m, ap, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	ar = aq + 1
	bf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ar < bf {
		aq = ar
		goto Q
	}
	goto n
	goto n
}
func Fn4388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, J, o, K, L, f, p, x, y, z, A, q, B, r int32
	var N, s, O, t, P, C, D, Q, g, E, R, d, h, l, S, u int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, v, ad, i, ae, af, ag int32
	var n, ah, F, ai, aj int32
	var j, ak, k, G, e, w int64
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(I) < uint32(J) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	m.G0 = c + 32
	m.StepsLeft = b
	return F
g:
	ag = m.G0
	n = ag - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	m.StepsLeft = b - 1
	ah = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = ah
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = 0
	goto c
f:
	o = c + 16
	m.StepsLeft = b - 1
	Fn4698(m, o, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4943(m, l2, o, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + 52
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	if j&-4294967296 == -541165879296 {
		r = base.I32_wrap_i64(j)
		goto d
	}
	if 18446743528248705024 <= uint64(j) {
		goto i
	}
	k = j
j:
	f = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if base.B2i32(uint32(f) < 1023)|base.B2i32(1106 < uint32(f)) != 0 {
		r = 0
		goto d
	}
	p = (f - 1023) & 65535
	x = 52
	if 1076 <= uint32(f) {
		goto k
	}
	G = int64(uint64(k) >> (uint(base.I64_extend_i32_u(x-p)) % 64))
l:
	y = base.I32_wrap_i64(G)
	z = 1
	A = z << (uint(p) % 32)
	if uint32(f) < 1055 {
		goto m
	}
	q = y
n:
	if k < 0 {
		goto o
	}
	B = q
p:
	r = B
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if N != 0 {
		goto q
	}
	s = 24
r:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(r<<(uint(s)%32)>>(uint(s)%32)) | -541165879296
	O = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	t = O - 1
	P = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	C = *(*int32)(unsafe.Add(a, uint32(P)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(D) <= uint32(t) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	g = Q + t<<3
	E = 16
	R = m.G0
	d = R - E
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(e)
	l = h & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if T == 0 {
		goto b
	}
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(U)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if V == 1 {
		goto s
	}
t:
	aa = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, aa, h, ac)
	a = m.M
	b = m.StepsLeft
b:
	w = *(*int64)(unsafe.Add(a, uint32(c+E)))
	*(*int64)(unsafe.Add(a, uint32(g))) = w
	if uint64(w) < 18446743571198377984 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if v == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(e) {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, v, v, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	F = 1
	goto c
i:
	m.StepsLeft = b - 1
	L = Fn1672(m, l1, c+8, o)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(c)+16))
	k = ak
	goto j
k:
	G = k << (uint(base.I64_extend_i32_u(p-x)) % 64)
	goto l
m:
	q = int32(int64(y&(A-z)) + int64(A))
	goto n
o:
	B = 0 - q
	goto p
q:
	s = 16
	goto r
s:
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+68))
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if X != Z {
		goto b
	}
	goto t
e:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if ae != 1 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == af {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	ad = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if ad != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, ac, ad, i, G, ae, af, ag, ah, p, q, r, ai, H, s int32
	var t, aj, ak, e, I, J, al, am, w, K, an, x, L, y, N, z int32
	var O, P, Q, R, ao, j, ap, A, k, aq, B, S, T, ar, U, V int32
	var as, at, au, d, W, av, f, aw, C, ax, X, Y, ay, l, az, g int32
	var n, u, aA, D, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, E, aL int32
	var o, aM, aN, aO, aP, aQ, aR, aS, v, aT int32
	var Z, aa, h, F int64
	_ = am
	ab = m.G0
	c = ab - 32
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(ac) < uint32(ad) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G0
	v = aS - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	m.StepsLeft = b - 1
	aT = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = aT
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, i, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn4943(m, l2, i, 0)
	a = m.M
	b = m.StepsLeft
	if Z&-4294967296 != -493921239040 {
		goto k
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(Z)
	G = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(ag) <= uint32(af) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4698(m, i, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aa = Fn4943(m, l2, i, 0)
	a = m.M
	b = m.StepsLeft
	if aa&-4294967296 != -493921239040 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(aa)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	p = c + 16
	q = c + 28
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	H = 8
	s = ai & H
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if int32(uint32(s^aj&H)>>3) == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if e != I {
		goto m
	}
	J = e<<2 - 4
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	am = base.B2i32(uint32(e) < 3)
	if uint32(e) < 3 {
		goto n
	}
	w = al
o:
	if w != 0 {
		goto p
	}
	K = 4
q:
	an = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(e) < 3 {
		goto r
	}
	x = an
s:
	if x != 0 {
		goto t
	}
	L = 4
u:
	y = J + K
	N = e + 1
	z = L + J
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = N - 1
	if O == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = 4
	if P == Q {
		y = y - R
		N = O
		z = z - R
		goto v
	}
	if uint32(P) < uint32(Q) {
		goto e
	}
x:
	m.StepsLeft = b - 1
	ao = Fn5356(m, l1, q, p, base.B2i32(s == 0))
	a = m.M
	b = m.StepsLeft
	f = ao
c:
	if f != 0 {
		goto y
	}
z:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(f != 0)
l:
	m.StepsLeft = b - 1
	ak = Fn5354(m, l1, p, q, base.B2i32(s != 0))
	a = m.M
	b = m.StepsLeft
	f = ak
	goto c
e:
	m.StepsLeft = b - 1
	av = Fn5356(m, l1, p, q, base.B2i32(s != 0))
	a = m.M
	b = m.StepsLeft
	f = av
	goto c
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1313)))
	if ap != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	au = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = au
d:
	if d == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	W = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(W))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	f = d
	goto c
m:
	if e-I < 0 {
		goto x
	}
	goto e
n:
	w = r + 8
	goto o
p:
	K = w
	goto q
r:
	x = t + 8
	goto s
t:
	L = x
	goto u
A:
	A = j + 1424
	k = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	S = B + 24
	if !(uint32(S) <= uint32(aq)) {
		m.StepsLeft = b - 1
		at = Fn3395(m, l1, 1, 42, 16, A)
		a = m.M
		b = m.StepsLeft
		d = at
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	T = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = A | T
	ar = *(*int32)(unsafe.Add(a, uint32(j)+1440))
	U = ar + T
	*(*int32)(unsafe.Add(a, uint32(j)+1440)) = U
	V = B + 8
	if U != 200 {
		d = V
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1432)) = as
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = A
	d = V
	goto d
B:
	f = 0
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(f) | -493921239040
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	C = aw - 1
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	X = *(*int32)(unsafe.Add(a, uint32(ax)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if uint32(Y) <= uint32(C) {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	l = ay + C<<3
	az = m.G0
	g = az - 16
	m.G0 = g
	h = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(h) < 18446743571198377984 {
		goto b
	}
	n = base.I32_wrap_i64(h)
	u = n & -1048576
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if aA != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if aB == 0 {
		goto b
	}
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(aC)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if aD == 1 {
		goto C
	}
D:
	aI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, aI, n, aK)
	a = m.M
	b = m.StepsLeft
b:
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = F
	if uint64(F) < 18446743571198377984 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F)&-1048576)))
	if E == 0 {
		goto f
	}
	if 18446743571198377984 <= uint64(h) {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	m.StepsLeft = b - 1
	Fn1422(m, E, E, g+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g + 16
	goto z
C:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG+172)))
	if aF != aH {
		goto b
	}
	goto D
f:
	if uint64(h) < 18446743571198377984 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if aM != 1 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if l == aN {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1413(m, o, g+12)
	a = m.M
	b = m.StepsLeft
	goto a
E:
	aL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if aL != 0 {
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	goto a
}
func Fn4396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, ad, ae, i, G, af, ag, ah, ai, p, q, r, aj, H, s int32
	var I, t, ak, al, e, J, K, am, an, w, L, ao, x, N, y, O int32
	var z, P, Q, R, S, ap, j, aq, A, k, ar, B, T, U, as, V int32
	var W, at, au, av, d, X, aw, f, ax, C, ay, Y, Z, az, l, aA int32
	var g, n, u, aB, D, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, E int32
	var aM, o, aN, aO, aP, aQ, aR, aS, aT, v, aU int32
	var aa, ab, h, F int64
	_ = an
	ac = m.G0
	c = ac - 32
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(ad) < uint32(ae) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aT = m.G0
	v = aT - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	m.StepsLeft = b - 1
	aU = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = aU
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, i, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aa = Fn4943(m, l2, i, 0)
	a = m.M
	b = m.StepsLeft
	if aa&-4294967296 != -493921239040 {
		goto k
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(aa)
	G = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(ah) <= uint32(ag) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4698(m, i, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ab = Fn4943(m, l2, i, 0)
	a = m.M
	b = m.StepsLeft
	if ab&-4294967296 != -493921239040 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(ab)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	p = c + 16
	q = c + 28
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	H = 8
	s = aj & H
	I = 3
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if int32(uint32(s)>>(uint(I)%32)) != int32(uint32(ak&H)>>(uint(I)%32)) {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(r)+4))
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if e != J {
		goto m
	}
	K = e<<2 - 4
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = base.B2i32(uint32(e) < 3)
	if uint32(e) < 3 {
		goto n
	}
	w = am
o:
	if w != 0 {
		goto p
	}
	L = 4
q:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(e) < 3 {
		goto r
	}
	x = ao
s:
	if x != 0 {
		goto t
	}
	N = 4
u:
	y = K + L
	O = e + 1
	z = N + K
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O - 1
	if P == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	S = 4
	if Q == R {
		y = y - S
		O = P
		z = z - S
		goto v
	}
	if uint32(Q) < uint32(R) {
		goto e
	}
x:
	m.StepsLeft = b - 1
	ap = Fn5356(m, l1, q, p, base.B2i32(s == 0))
	a = m.M
	b = m.StepsLeft
	f = ap
c:
	if f != 0 {
		goto y
	}
z:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(f != 0)
l:
	m.StepsLeft = b - 1
	al = Fn5354(m, l1, p, q, base.B2i32(s != 0))
	a = m.M
	b = m.StepsLeft
	f = al
	goto c
e:
	m.StepsLeft = b - 1
	aw = Fn5356(m, l1, p, q, base.B2i32(s != 0))
	a = m.M
	b = m.StepsLeft
	f = aw
	goto c
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1313)))
	if aq != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	av = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = av
d:
	if d == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	X = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(X))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	f = d
	goto c
m:
	if e-J < 0 {
		goto x
	}
	goto e
n:
	w = r + 8
	goto o
p:
	L = w
	goto q
r:
	x = t + 8
	goto s
t:
	N = x
	goto u
A:
	A = j + 1424
	k = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	T = B + 24
	if !(uint32(T) <= uint32(ar)) {
		m.StepsLeft = b - 1
		au = Fn3395(m, l1, 1, 42, 16, A)
		a = m.M
		b = m.StepsLeft
		d = au
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	U = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = A | U
	as = *(*int32)(unsafe.Add(a, uint32(j)+1440))
	V = as + U
	*(*int32)(unsafe.Add(a, uint32(j)+1440)) = V
	W = B + 8
	if V != 200 {
		d = W
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1432)) = at
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = A
	d = W
	goto d
B:
	f = 0
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(f) | -493921239040
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	C = ax - 1
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(ay)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if uint32(Z) <= uint32(C) {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = az + C<<3
	aA = m.G0
	g = aA - 16
	m.G0 = g
	h = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(h) < 18446743571198377984 {
		goto b
	}
	n = base.I32_wrap_i64(h)
	u = n & -1048576
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if aC == 0 {
		goto b
	}
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(aD)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if aE == 1 {
		goto C
	}
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, aJ, n, aL)
	a = m.M
	b = m.StepsLeft
b:
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = F
	if uint64(F) < 18446743571198377984 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F)&-1048576)))
	if E == 0 {
		goto f
	}
	if 18446743571198377984 <= uint64(h) {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	m.StepsLeft = b - 1
	Fn1422(m, E, E, g+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g + 16
	goto z
C:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH+172)))
	if aG != aI {
		goto b
	}
	goto D
f:
	if uint64(h) < 18446743571198377984 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if aN != 1 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if l == aO {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1413(m, o, g+12)
	a = m.M
	b = m.StepsLeft
	goto a
E:
	aM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if aM != 0 {
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	goto a
}
func Fn4397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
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
	*(*int32)(unsafe.Add(a, _consts[3])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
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
	if u&-4294967296 != -493921239040 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(u)
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 8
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
	if v&-4294967296 != -493921239040 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(v)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	l = Fn5370(m, l1, c+16, c+28)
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
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l) | -493921239040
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
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[1])))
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
func Fn4398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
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
	*(*int32)(unsafe.Add(a, _consts[3])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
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
	if u&-4294967296 != -493921239040 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(u)
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 8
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
	if v&-4294967296 != -493921239040 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(v)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	l = Fn5371(m, l1, c+16, c+28)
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
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l) | -493921239040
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
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[1])))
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
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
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
	*(*int32)(unsafe.Add(a, _consts[3])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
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
	if u&-4294967296 != -493921239040 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(u)
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 8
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
	if v&-4294967296 != -493921239040 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(v)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	l = Fn5372(m, l1, c+16, c+28)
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
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l) | -493921239040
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
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[1])))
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
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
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
	*(*int32)(unsafe.Add(a, _consts[3])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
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
	if u&-4294967296 != -493921239040 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(u)
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 8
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
	if v&-4294967296 != -493921239040 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(v)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	l = Fn5373(m, l1, c+16, c+28)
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
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l) | -493921239040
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
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[1])))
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
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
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
	*(*int32)(unsafe.Add(a, _consts[3])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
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
	if u&-4294967296 != -493921239040 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(u)
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 8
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
	if v&-4294967296 != -493921239040 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(v)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	l = Fn5376(m, l1, c+16, c+28)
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
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l) | -493921239040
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
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[1])))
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
func Fn4402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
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
	*(*int32)(unsafe.Add(a, _consts[3])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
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
	if u&-4294967296 != -493921239040 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(u)
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 8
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
	if v&-4294967296 != -493921239040 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(v)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	l = Fn5378(m, l1, c+16, c+28)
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
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l) | -493921239040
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
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[1])))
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
func Fn4403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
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
	*(*int32)(unsafe.Add(a, _consts[3])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615993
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
	if u&-4294967296 != -493921239040 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(u)
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 8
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
	if v&-4294967296 != -493921239040 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(v)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	l = Fn5377(m, l1, c+16, c+28)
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
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l) | -493921239040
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
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[1])))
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
func Fn4438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, d, B, C, j, D, p, E, u, v, F, g, G, e, h, k int32
	var H, q, I, J, K, L, N, O, P, Q, R, S, r, T, i, U int32
	var V, W, l, X int32
	var n, w, x, f, s int64
	var o, y, c, z, t float64
	A = m.G0
	d = A - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(B) < uint32(C) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	D = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	p = D - 1
	E = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	u = *(*int32)(unsafe.Add(a, uint32(E)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(p) < uint32(v) {
		goto g
	}
	W = m.G0
	l = W - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	m.StepsLeft = b - 1
	X = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = X
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = base.I64_reinterpret_f64(t)
	goto d
h:
	t = math.Float64frombits(uint64(0x7ff0000000000000))
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(n) {
		goto i
	}
	if uint64(n) < 18446743528248705024 {
		goto j
	}
	o = base.F64_convert_i32_s(base.I32_wrap_i64(n))
k:
	y = base.F64_sqrt(o)
	w = base.I64_reinterpret_f64(o) & 9223372036854775807
	if base.B2i32(uint64(w-1) < 4503599627370495)|base.B2i32(uint64(w-4503599627370496) < 9214364837600034816) == 0 {
		goto l
	}
	c = y
m:
	z = math.Float64frombits(uint64(0x7ff0000000000000))
	j = 0
	if base.B2i32(base.F64_lt(c, z)|base.F64_gt(c, z) == j)|base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == j)|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == j)|base.F64_ne(c, base.F64_trunc(c))) == j {
		x = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c)) | -541165879296
		goto d
	}
	if base.F64_eq(c, c) != 0 {
		t = c
		goto c
	}
	t = math.Float64frombits(uint64(0x7ff8000000000000))
	goto c
j:
	o = base.F64_reinterpret_i64(n)
	goto k
l:
	if base.F64_eq(o, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto h
	}
	c = base.F64_abs(y)
	goto m
g:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	g = F + p<<3
	G = m.G0
	e = G - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	k = h & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+32))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if I == 0 {
		goto b
	}
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(J)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if K == 1 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, Q, h, S)
	a = m.M
	b = m.StepsLeft
b:
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = s
	if uint64(s) < 18446743571198377984 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)&-1048576)))
	if r == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(f) {
		goto p
	}
q:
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
n:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if N != P {
		goto b
	}
	goto o
e:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if U != 1 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == V {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if T != 0 {
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, I, o, J, K, f, p, w, x, y, z, q, A, r int32
	var L, s, N, B, C, O, g, D, P, d, h, l, Q, t, R, S int32
	var T, U, V, W, X, Y, Z, aa, u, ab, i, ac, ad, ae, n, af int32
	var E, ag, ah int32
	var j, ai, k, F, e, v int64
	G = m.G0
	c = G - 32
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(H) < uint32(I) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	m.G0 = c + 32
	m.StepsLeft = b
	return E
g:
	ae = m.G0
	n = ae - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	m.StepsLeft = b - 1
	af = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = af
	base.Wasm_trap_unreachable()
	for {
	}
h:
	E = 0
	goto c
f:
	o = c + 16
	m.StepsLeft = b - 1
	Fn4698(m, o, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4943(m, l2, o, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + 52
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	if j&-4294967296 == -541165879296 {
		r = base.I32_wrap_i64(j)
		goto d
	}
	if 18446743528248705024 <= uint64(j) {
		goto i
	}
	k = j
j:
	f = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if base.B2i32(uint32(f) < 1023)|base.B2i32(1106 < uint32(f)) != 0 {
		r = 0
		goto d
	}
	p = (f - 1023) & 65535
	w = 52
	if 1076 <= uint32(f) {
		goto k
	}
	F = int64(uint64(k) >> (uint(base.I64_extend_i32_u(w-p)) % 64))
l:
	x = base.I32_wrap_i64(F)
	y = 1
	z = y << (uint(p) % 32)
	if uint32(f) < 1055 {
		goto m
	}
	q = x
n:
	if k < 0 {
		goto o
	}
	A = q
p:
	r = A
d:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(r) | -541165879296
	L = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	s = L - 1
	N = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	B = *(*int32)(unsafe.Add(a, uint32(N)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(C) <= uint32(s) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	g = O + s<<3
	D = 16
	P = m.G0
	d = P - D
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(e)
	l = h & -1048576
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+32))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if R == 0 {
		goto b
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(S)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if T == 1 {
		goto q
	}
r:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, Y, h, aa)
	a = m.M
	b = m.StepsLeft
b:
	v = *(*int64)(unsafe.Add(a, uint32(c+D)))
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	if uint64(v) < 18446743571198377984 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if u == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(e) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, u, u, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	E = 1
	goto c
i:
	m.StepsLeft = b - 1
	K = Fn1672(m, l1, c+8, o)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto h
	}
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	k = ai
	goto j
k:
	F = k << (uint(base.I64_extend_i32_u(p-w)) % 64)
	goto l
m:
	q = int32(int64(x&(z-y)) + int64(z))
	goto n
o:
	A = 0 - q
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+68))
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	if V != X {
		goto b
	}
	goto r
e:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if ac != 1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if g == ad {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	ab = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if ab != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
}
func Fn4461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, o, u, G, v, k, H, f, w, I, J, K, x int32
	var y, p, L, z, N, g, O, q, P, A, B, Q, h, R, d, i int32
	var l, S, r, T, U, V, W, X, Y, Z, aa, ab, ac, s, ad, j int32
	var ae, af, ag, ah, ai, n, aj int32
	var C, e, t int64
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(E) < uint32(F) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G0
	n = ai - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	m.StepsLeft = b - 1
	aj = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = aj
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, o, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C = Fn4943(m, l2, o, 0)
	a = m.M
	b = m.StepsLeft
	if C&-4294967296 != -498216206336 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if k == f {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+792))
	*(*int32)(unsafe.Add(a, uint32(f)+792)) = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = K
	x = 0
	m.StepsLeft = b - 1
	y = Fn1181(m, l1, v, x, x)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = k
	if k != 0 {
		goto i
	}
	z = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = z
	if p == 0 {
		g = y
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+792))
	*(*int32)(unsafe.Add(a, uint32(p)+792)) = N - 1
	g = y
c:
	if g != 0 {
		goto k
	}
l:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(g != 0)
h:
	w = 0
	m.StepsLeft = b - 1
	I = Fn1181(m, l1, v, w, w)
	a = m.M
	b = m.StepsLeft
	g = I
	goto c
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = L
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(g) | -498216206336
	O = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	q = O - 1
	P = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	A = *(*int32)(unsafe.Add(a, uint32(P)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(B) <= uint32(q) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	h = Q + q<<3
	R = m.G0
	d = R - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(e)
	l = i & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+32))
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if T == 0 {
		goto b
	}
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(U)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if V == 1 {
		goto m
	}
n:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, aa, i, ac)
	a = m.M
	b = m.StepsLeft
b:
	t = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(h))) = t
	if uint64(t) < 18446743571198377984 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&-1048576)))
	if s == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(e) {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	m.StepsLeft = b - 1
	Fn1422(m, s, s, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+68))
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if X != Z {
		goto b
	}
	goto n
d:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if ae != 1 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if h == af {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, j, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	ad = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if ad != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn4463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, d, C, p, D, u, v, E, h, F, e, i int32
	var l, G, q, H, I, J, K, L, N, O, P, Q, R, r, S, j int32
	var T, U, V, n, W int32
	var s, f, g, t int64
	var o, w, k, x float64
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(z) < uint32(A) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G0
	n = V - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	m.StepsLeft = b - 1
	W = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = W
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if uint64(s) < 18446743528248705024 {
		goto g
	}
	o = base.F64_convert_i32_s(base.I32_wrap_i64(s))
h:
	if base.F64_le(base.F64_abs(o), float64(8.64e+15)) == 0 {
		k = math.Float64frombits(uint64(0xffffffffffffffff))
		goto c
	}
	w = float64(0)
	if base.F64_eq(o, w) != 0 {
		k = w
		goto c
	}
	k = base.F64_add(base.F64_trunc(o), float64(0))
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	d = Fn6851(m, l1, 25361976, 8637760, c)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto i
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return base.B2i32(d != 0)
g:
	o = base.F64_reinterpret_i64(s)
	goto h
i:
	f = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d+72))) = f
	*(*int64)(unsafe.Add(a, uint32(d - -64))) = f
	*(*int64)(unsafe.Add(a, uint32(d+56))) = f
	*(*int64)(unsafe.Add(a, uint32(d+48))) = f
	*(*int64)(unsafe.Add(a, uint32(d+40))) = f
	*(*int64)(unsafe.Add(a, uint32(d+32))) = f
	if base.F64_ne(k, k) != 0 {
		goto k
	}
	x = k
l:
	*(*float64)(unsafe.Add(a, uint32(d+16))) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(d) | -498216206336
	C = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	p = C - 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(v) <= uint32(p) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	h = E + p<<3
	F = m.G0
	e = F - 16
	m.G0 = e
	g = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(g)
	l = i & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if H == 0 {
		goto b
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if J == 1 {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, P, i, R)
	a = m.M
	b = m.StepsLeft
b:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(h))) = t
	if uint64(t) < 18446743571198377984 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&-1048576)))
	if r == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(g) {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	m.StepsLeft = b - 1
	Fn1422(m, r, r, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	goto j
k:
	x = math.Float64frombits(uint64(0x7ff8000000000000))
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if L != O {
		goto b
	}
	goto n
d:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if h == U {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, j, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	S = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if S != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn4476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e, C, D, s, t, E, o, F, u, v, G, h, H, f, i int32
	var k, I, p, J, K, L, N, O, P, Q, R, S, T, q, U, j int32
	var V, W, X, l, Y int32
	var n, w, x, y, z, g, r int64
	var d, A, c float64
	B = m.G0
	e = B - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(C) < uint32(D) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = m.G0
	l = X - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Y = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = Y
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn4698(m, e, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn4943(m, l2, e, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(n) {
		goto g
	}
	if uint64(n) < 18446743528248705024 {
		goto h
	}
	d = base.F64_convert_i32_s(base.I32_wrap_i64(n))
i:
	if base.F64_eq(d, float64(0)) != 0 {
		c = float64(0)
		goto c
	}
	if base.F64_eq(d, d) != 0 {
		goto j
	}
	A = float64(0)
k:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		c = A
		goto c
	}
	c = base.F64_add(base.F64_trunc(d), float64(0))
c:
	s = 0
	if base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == s)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(c)&9223372036854775807))|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == s)|base.F64_ne(c, base.F64_trunc(c))) != 0 {
		goto l
	}
	w = -515396075520
	t = base.I32_trunc_sat_f64_s(c)
	if t&15 != 0 {
		goto m
	}
	x = w
n:
	if base.I32_popcnt(t) != 1 {
		goto o
	}
	y = x
p:
	z = y
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	E = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	o = E - 1
	F = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	u = *(*int32)(unsafe.Add(a, uint32(F)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(v) <= uint32(o) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	h = G + o<<3
	H = m.G0
	f = H - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(g)
	k = i & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if I != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+32))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if J == 0 {
		goto b
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(K)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if L == 1 {
		goto r
	}
s:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, R, i, T)
	a = m.M
	b = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(h))) = r
	if uint64(r) < 18446743571198377984 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if q == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(g) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	m.StepsLeft = b - 1
	Fn1422(m, q, q, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	m.G0 = e + 16
	m.StepsLeft = b
	return 1
h:
	d = base.F64_reinterpret_i64(n)
	goto i
j:
	A = d
	goto k
l:
	z = -515396075520
	goto q
m:
	x = -515396075519
	goto n
o:
	y = w
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+68))
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if O != Q {
		goto b
	}
	goto s
d:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if V != 1 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if h == W {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1413(m, j, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	U = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if U != 0 {
		goto a
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn4720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, d, b, h, e, s, o, t, p, q, f, u, v, w, x, i int32
	var r, y, z, g, A, B, C, D, E, F, G, j, k, l, H, I int32
	var J, K int64
	n = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	e = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = d + -56
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 8
	J = *(*int64)(unsafe.Add(a, uint32(h+32)))
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(J)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = d + -32
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	K = *(*int64)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(K)
	q = d + -44
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	m.StepsLeft = c - 1
	f = Fn6491(m, l0, d+-24, d+-36, n, n)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if f != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
		r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+832)))
		if y&1 == 0 {
			j = i
			k = e
			l = f
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(r)+656))
			if z == 0 {
				j = i
				k = e
				l = f
			} else {
				m.StepsLeft = c - 1
				g = Fn6497(m, p, l0, l1|1, l2)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn6512(m, l0, g)
				a = m.M
				c = m.StepsLeft
				A = *(*int32)(unsafe.Add(a, uint32(g)+16))
				B = *(*int32)(unsafe.Add(a, uint32(g)+20))
				*(*int32)(unsafe.Add(a, uint32(A))) = B
				C = *(*int32)(unsafe.Add(a, uint32(g)+4))
				D = *(*int32)(unsafe.Add(a, uint32(g)+8))
				*(*int32)(unsafe.Add(a, uint32(C))) = D
				E = *(*int32)(unsafe.Add(a, uint32(b)+20))
				F = *(*int32)(unsafe.Add(a, uint32(b)+24))
				G = *(*int32)(unsafe.Add(a, uint32(b)+28))
				j = F
				k = E
				l = G
			}
		}
		*(*int32)(unsafe.Add(a, uint32(k))) = j
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l
	} else {
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	m.G0 = b - -64
	m.StepsLeft = c
	return base.B2i32(f != 0)
}
func Fn4754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, u, n, d, o, v, g, w, x, h, p, y, z, A, i, B int32
	var q, e, r, C, j, D, E, k, s, F, G, H, I, J, f, t int32
	var K, l, L, N int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto d
	}
	if l2 != 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I&4 == 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	if l2 != 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u&4 != 0 {
		m.StepsLeft = b
		return 0
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if v != 0 {
		m.StepsLeft = b
		return 0
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g != 0 {
		goto g
	}
h:
	if base.B2i32(uint32(d) < 25494656)&base.B2i32(25493792 <= uint32(d)) != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if h == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if y&16 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z-12)))
	if A != 0 {
		goto a
	}
	i = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if B&4 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r != 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if j != 0 {
		goto m
	}
n:
	if base.B2i32(uint32(e) < 25494656)&base.B2i32(25493792 <= uint32(e)) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if k == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if F&16 == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G-12)))
	if H == 0 {
		i = s
		goto j
	}
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b
	return 1
k:
	C = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if C != 0 {
		goto a
	}
	goto l
m:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return 1
b:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if K != 0 {
		m.StepsLeft = b
		return 0
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if l != 0 {
		goto q
	}
c:
	m.StepsLeft = b
	return base.B2i32(uint32(f) < 25493792) | base.B2i32(25494656 <= uint32(f))
q:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, p, h, q, r, i, s, t, u, j, v, w, e, x int32
	var y, z, k, A, B, C, D, E, F, G, l, H, I, J, n, K int32
	var L, f, N, O, P, o, Q, R, S, T, U int32
	c = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if h != 0 {
		goto a
	}
	if g == d {
		goto b
	}
	l = d
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = 24
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = J + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	f = n
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N == f {
		goto e
	}
	o = f
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(o+Q))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + 1
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = U + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
a:
	if g == d {
		goto h
	}
	i = d
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 23
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	e = j
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == e {
		goto k
	}
	k = e
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(k+A))) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C + 1
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = E + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(h), 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
n:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = w
	goto j
h:
	m.StepsLeft = b - 1
	q = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = r
	goto i
o:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	goto m
k:
	m.StepsLeft = b - 1
	y = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = z
	goto l
p:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = L
	goto d
b:
	m.StepsLeft = b - 1
	F = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = G
	goto c
q:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(T)
	goto g
e:
	m.StepsLeft = b - 1
	O = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = P
	goto f
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, n, b, g, o, i, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, h, c, d, F, j, G, O, P, Q, H int32
	var R, S, T, I, U, V, k, W, X, Y, J, Z, aa, ab, ac, ad int32
	var K, l, L, ae, af, ag, N, ah, ai, aj int32
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch n & 255 {
	case 0, 3, 4, 5, 6:
		goto c
	default:
		b = 1
	case 2:
		goto d
	}
e:
	g = int32(uint32(n) >> 8)
	o = 0
	i = base.B2i32(b == o)
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		c = o
		d = f
		goto a
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8604088
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = 0
	goto e
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = c + d
	if 256 <= F {
		goto p
	}
	j = l0 + 16
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G == O {
		goto q
	}
	H = G
r:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = 107
	*(*uint8)(unsafe.Add(a, uint32(H+R))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = T + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	k = I
s:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W == k {
		goto t
	}
	J = k
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(J+Z))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ab + 1
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ad + K
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l + K
	m.StepsLeft = e - 1
	Fn4706(m, l0, l)
	a = m.M
	e = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L == ae {
		goto w
	}
	N = L
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(N+ah))) = uint8(F)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai + 1
y:
	m.StepsLeft = e
	return l
b:
	c = h
	d = l2
	goto a
o:
	E = g + i | -8
	if b == 0 {
		c = E
		d = f
		goto a
	}
	h = E
	goto b
n:
	if b != 0 {
		goto z
	}
	C = -6
A:
	D = g&255 + C
	if b != 0 {
		h = D
		goto b
	}
	c = D
	d = f
	goto a
m:
	if b != 0 {
		goto B
	}
	A = -5
C:
	B = g&255 + A
	if b != 0 {
		h = B
		goto b
	}
	c = B
	d = f
	goto a
l:
	if b != 0 {
		goto D
	}
	y = -4
E:
	z = g&255 + y
	if b != 0 {
		h = z
		goto b
	}
	c = z
	d = f
	goto a
k:
	x = g + i | -4
	if b != 0 {
		h = x
		goto b
	}
	c = x
	d = f
	goto a
j:
	if b != 0 {
		goto F
	}
	v = -2
G:
	w = g&255 + v
	if b != 0 {
		h = w
		goto b
	}
	c = w
	d = f
	goto a
i:
	if b != 0 {
		goto H
	}
	t = -1
I:
	u = g&255 + t
	if b != 0 {
		h = u
		goto b
	}
	c = u
	d = f
	goto a
h:
	s = g&255 - b
	if b != 0 {
		h = s
		goto b
	}
	c = s
	d = f
	goto a
g:
	r = g&255 + i
	if b != 0 {
		h = r
		goto b
	}
	c = r
	d = f
	goto a
f:
	if b != 0 {
		goto J
	}
	p = 2
K:
	q = g&255 + p
	if b != 0 {
		h = q
		goto b
	}
	c = q
	d = f
	goto a
J:
	p = 1
	goto K
H:
	t = -2
	goto I
F:
	v = -3
	goto G
D:
	y = -5
	goto E
B:
	A = -6
	goto C
z:
	C = -7
	goto A
p:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
L:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = V
	goto s
q:
	m.StepsLeft = e - 1
	P = Fn1773(m, j, 1)
	a = m.M
	e = m.StepsLeft
	if P == 0 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = Q
	goto r
M:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	goto v
t:
	m.StepsLeft = e - 1
	X = Fn1773(m, j, 1)
	a = m.M
	e = m.StepsLeft
	if X == 0 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = Y
	goto u
N:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	goto y
w:
	m.StepsLeft = e - 1
	af = Fn1773(m, j, 1)
	a = m.M
	e = m.StepsLeft
	if af == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = ag
	goto x
}
func Fn4873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, A, b, j, B, C, D, k, E, F, G, l, H, I, f, J int32
	var K, L, n, N, O, P, Q, R, e, o, S, T, U, p, V, W int32
	var X, Y, q, Z, aa, ab, r, ac, ad, s, ae, af, g, ag, ah, ai int32
	var t, aj, ak, al, u, am, an, h, ao, ap, aq, v, ar, as, at, w int32
	var au, av, i, aw, ax, ay, x, az, aA, aB, aC, y, aD, aE, aF, z int32
	var aG, aH, aI int32
	d = l3
	A = l4
	b = l0 + 16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == B {
		goto a
	}
	k = j
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = 252
	*(*uint8)(unsafe.Add(a, uint32(k+E))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = G + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	f = l
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == f {
		goto d
	}
	n = f
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(n+N))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P + 1
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = R + 1
	m.StepsLeft = c - 1
	Fn4706(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, l0, 0)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == S {
		goto g
	}
	p = o
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = int32(uint32(e)>>17)&32640 | (int32(uint32(e)>>10)&4194240 | (int32(uint32(e)>>3)&536870880 | e))
	*(*uint8)(unsafe.Add(a, uint32(p+V))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + 1
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == Z {
		goto j
	}
	r = q
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(r+ac))) = uint8(d)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = ad + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	g = s
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag == g {
		goto m
	}
	t = g
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(t+aj))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	h = u
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao == h {
		goto p
	}
	v = h
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	as = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(v+ar))) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = at + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	i = w
r:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == i {
		goto s
	}
	x = i
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(x+az))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB + 1
u:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == aD {
		goto v
	}
	z = y
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(z+aG))) = uint8(A)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + 1
	m.StepsLeft = c
	return
x:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = I
	goto c
a:
	m.StepsLeft = c - 1
	C = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if C == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = D
	goto b
y:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Q)
	goto f
d:
	m.StepsLeft = c - 1
	K = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if K == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = L
	goto e
z:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	goto i
g:
	m.StepsLeft = c - 1
	T = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if T == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = U
	goto h
A:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = af
	goto l
j:
	m.StepsLeft = c - 1
	aa = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if aa == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = ab
	goto k
B:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = an
	goto o
m:
	m.StepsLeft = c - 1
	ah = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ah == 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = ai
	goto n
C:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = av
	goto r
p:
	m.StepsLeft = c - 1
	ap = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ap == 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = aq
	goto q
D:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aC)
	goto u
s:
	m.StepsLeft = c - 1
	ax = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto D
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = ay
	goto t
E:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	m.StepsLeft = c
	return
v:
	m.StepsLeft = c - 1
	aE = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aE == 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = aF
	goto w
}
func Fn4901(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, o, p, h, q, r, s, i, t, u, e, v, w, x int32
	var j, y, z, A, B, C, D, E, k, F, G, H, l, I, J, f int32
	var K, L, N, n, O, P, Q, R, S, T int32
	c = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l2&-4294967296 == -541165879296 {
		goto a
	}
	if d == g {
		goto b
	}
	k = d
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = 7
	*(*uint8)(unsafe.Add(a, uint32(k+F))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = H + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	f = l
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K == f {
		goto e
	}
	n = f
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(n+O))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q + 1
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = S + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	T = Fn11177(m, l0, l1, 0, 66)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
a:
	if d == g {
		goto h
	}
	h = d
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 11
	*(*uint8)(unsafe.Add(a, uint32(h+q))) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	e = i
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == e {
		goto k
	}
	j = e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(j+y))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + 1
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l1
n:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = u
	goto j
h:
	m.StepsLeft = b - 1
	o = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = p
	goto i
o:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	goto m
k:
	m.StepsLeft = b - 1
	w = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = x
	goto l
p:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = J
	goto d
b:
	m.StepsLeft = b - 1
	D = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = E
	goto c
q:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(R)
	goto g
e:
	m.StepsLeft = b - 1
	L = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = N
	goto f
}
func Fn5063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, i, u, j, v, k, l, w, n, x, e, y, f, z int32
	var o, p, q, A, d, B, C, D, E, g, F, G, H, I, J, K int32
	var L, h, N, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = base.B2i32(uint32(u) <= uint32(i))
	if j == 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if k != 0 {
		goto i
	}
j:
	e = 1
c:
	if j == 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1304)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1304)) = uint8(o)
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
	*(*uint8)(unsafe.Add(a, uint32(f)+1304)) = uint8(z)
	h = p
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = N - r
	m.G0 = c + 16
	m.StepsLeft = b
	return h & r
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25436380
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	g = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, d, l0, l1, 25513652, 8, 1, c+13)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(g)
	if g != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if F&1 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < G {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if H != 0 {
		goto b
	}
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	h = I
	goto d
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(v) < uint32(c) {
		goto e
	}
	goto h
i:
	l = 2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	n = *(*int32)(unsafe.Add(a, uint32(w)+568))
	if n == 0 {
		e = l
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+296))
	if x != n {
		e = l
		goto c
	}
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0+92+e<<2)))
	if uint32(y) < uint32(c) {
		goto e
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto n
b:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+88))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	h = L
	goto d
o:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(C)
	goto b
a:
	if g != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn5151(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var n, c, e, f, b, o, p, h, i, q, r, s, t, u, v, j int32
	var w, x, k, l, g, y, z, A, B, C, D, E int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = n
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b != 25511608 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o&2 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+32)))
	g = p
c:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(g) | -498216206336
	m.StepsLeft = d
	return
d:
	if base.B2i32(b == 25511560)|base.B2i32(b == 25511672)|base.B2i32(b == 25511648)|(h|i) != 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&48 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != 25500332 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+24)))
	c = B
	goto a
b:
	h = base.B2i32(b == 25511584) | base.B2i32(b == 25511464) | base.B2i32(b == 25511488) | base.B2i32(b == 25511512) | base.B2i32(b == 25511536)
	i = base.B2i32(b == 25511608)
	if h|(i|base.B2i32(b == 25511560)|(base.B2i32(b == 25511672)|base.B2i32(b == 25511648))) != 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if r&48 == 0 {
		goto h
	}
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if t&2 != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+72))
	j = v
k:
	if j != 0 {
		goto d
	}
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if w&2 == 0 {
		g = c
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+56)))
	k = *(*int32)(unsafe.Add(a, uint32(x)+840))
	if k != 0 {
		goto l
	}
	l = c
m:
	g = l
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	j = q
	goto k
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 25500332 {
		goto d
	}
	goto i
l:
	l = k
	goto m
f:
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	c = y
	goto a
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if C&2 != 0 {
		c = 0
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+72))
	c = E
	goto a
}
func Fn5162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, g, n, w, h, o, x, p, y, z, q, A, B, C, r int32
	var D, i, j, k, l, s, t, d int32
	var e, E, f, u int64
	v = m.G0
	c = v - 32
	m.G0 = c
	e = *(*int64)(unsafe.Add(a, uint32(l1)))
	if e&-4294967296 != -498216206336 {
		f = e
		goto b
	}
	g = base.I32_wrap_i64(e)
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(h != 25515568)&base.B2i32(h != 25515592) == 0 {
		goto c
	}
	if h == 25455664 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if z&48 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r == 0 {
		f = e
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if D == 0 {
		f = e
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
b:
	u = f & -4294967296
	if u == -532575944704 {
		goto f
	}
	if u == -498216206336 {
		goto g
	}
	k = 0
	m.StepsLeft = b - 1
	l = Fn6416(m, l0, -1, l1, 25355324)
	a = m.M
	b = m.StepsLeft
	if l == k {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8479870
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn11038(m, l0, 82, c, 3)
	a = m.M
	b = m.StepsLeft
	s = l
	t = k
h:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	d = t
	goto a
c:
	o = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g+17))))
	if x&o == 0 {
		f = e
		goto b
	}
	d = o
	goto a
d:
	p = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g+24))))
	if y&p == 0 {
		f = e
		goto b
	}
	d = p
	goto a
i:
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = E
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+136))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, q, g)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto i
	}
	d = 1
	goto a
f:
	d = 1
	goto a
g:
	i = 0
	m.StepsLeft = b - 1
	j = Fn6416(m, l0, -1, l1, 25355324)
	a = m.M
	b = m.StepsLeft
	if j == i {
		d = i
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	m.StepsLeft = b - 1
	Fn11038(m, l0, 14, c+16, 3)
	a = m.M
	b = m.StepsLeft
	s = j
	t = i
	goto h
}
func Fn5189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e, i, C, D, E, f, p, F, q, G, H, I, J, K, L int32
	var c, j, N, r, O, s, t, P, Q, u, v, R, S, g, d, T int32
	var U, V, w, h, W, k, X, l, x, Y, y, n, Z, o, z, aa int32
	var ab int32
	var A, ac int64
	B = m.G0
	e = B - 16
	m.G0 = e
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	if A&-4294967296 != -498216206336 {
		goto d
	}
	i = base.I32_wrap_i64(A)
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 25488168 {
		h = i
		goto c
	}
	f = i
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if F&48 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if G != 25437567 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+672))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if I == K {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if L != 0 {
		g = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if c == 0 {
		g = c
		goto a
	}
	j = c & -1048576
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N != 0 {
		g = c
		goto a
	}
	r = j - -64
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(c)>>6)&16380-256)))))
	s = int32(uint32(c) >> 3)
	if int32(uint32(O)>>(uint(s)%32))&1 != 0 {
		g = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+32))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if P != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Q == 1 {
		g = c
		goto a
	}
	u = 1
	v = s&131071 + u
	R = 0
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(v)>>3)&32764-256)))))
	if int32(uint32(S)>>(uint(v)%32))&u == R {
		g = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
a:
	d = g
b:
	if d != 0 {
		goto j
	}
k:
	if d == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 25488168 {
		goto m
	}
	w = 0
n:
	h = w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 12
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	k = l0 + 1104
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if k == X {
		goto o
	}
	y = h
p:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = ac
	n = l0 + 1128
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == Z {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = y
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
s:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6748(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	goto s
f:
	d = f
	goto b
g:
	d = f
	goto b
h:
	d = f
	goto b
i:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto b
j:
	if f != d {
		f = d
		goto e
	}
	goto k
l:
	h = 0
	goto c
m:
	w = d
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = l + 3936
	x = *(*int32)(unsafe.Add(a, uint32(l)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = x
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+3940)) = k
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = Y
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = o + 3816
	z = *(*int32)(unsafe.Add(a, uint32(o)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+3820)) = n
	goto r
}
func Fn5250(m *base.Module, l0 int32) {
	var x uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, n, g, o, z, j, f, p, h, d, q, r, i, s, e, A int32
	var c, k, B, C, t, D, E, F, G, H, I, J, K, L, N, O int32
	var u, P, v int32
	var w, l, Q int64
	_, _, _, _, _, _, _ = D, F, H, J, K, N, P
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+8))))
	n = y + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto a
	}
	j = 102
b:
	if uint32(j) < uint32(n) {
		goto c
	}
	f = j
d:
	w = base.I64_extend_i32_u(f) * 40
	if base.I32_wrap_i64(int64(uint64(w)>>32)) != 0 {
		goto e
	}
	p = base.I32_wrap_i64(w)
f:
	m.StepsLeft = b - 1
	h = Fn909(m, p)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto g
	}
h:
	if g != 0 {
		goto i
	}
j:
	P = 4
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+4)), uint32(h))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if v != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
a:
	o = 1
	z = base.I32_div_u_s(o<<(uint(0-base.I32_clz(g*80-o))%32), int32(40))
	j = z
	goto b
c:
	f = n
	goto d
e:
	p = -1
	goto f
g:
	d = h
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	*(*int64)(unsafe.Add(a, uint32(d+16))) = l
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = q
	*(*int64)(unsafe.Add(a, uint32(d+24))) = l
	*(*int32)(unsafe.Add(a, uint32(d+32))) = q
	r = d + 40
	if r != h+f*40 {
		d = r
		goto m
	}
	goto h
i:
	i = 0
	s = g
n:
	x++
	if x&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = i + h
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+4))))
	c = A + i
	k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+32))))
	if k&256 != 0 {
		goto o
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	t = C
p:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(t))
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(E))
	F = 8
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+8))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(G))
	H = 28
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+28))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+28)), uint32(I))
	J = 16
	Q = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint32(c)+16))))
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint32(e)+16)), uint64(Q))
	K = 24
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+24))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(L))
	N = 32
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+32))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(O))
	u = s - 1
	if u != 0 {
		i = i + 40
		s = u
		goto n
	}
	goto j
q:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613916
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if 4784128 <= uint32(k) {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>16)*12)+uint32(_consts[38])))
	t = B
	goto p
k:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto l
}
func Fn5265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, o, p, G, q, r, s, d, b, e, t, u, H, I int32
	var v, w, J, K, f, g, L, x, N, O, P, y, z, A, B, j int32
	var k, Q, R, C, S, l int32
	var D, E, T, U, F, n int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h&1 != 0 {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if base.I32_wrap_i64(F)&1 != 0 {
		goto a
	}
	n = int64(uint64(F)>>5)&134217727 | -541165879296
b:
	*(*int64)(unsafe.Add(a, uint32(l2))) = n
a:
	return 1
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = int32(uint32(h) >> 1)
	D = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if uint32(int32(uint32(base.I32_wrap_i64(D))>>5)) <= uint32(i) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+24)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		goto i
	}
j:
	q = o + i<<3
	r = q + 16
	E = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if E&-4294967296 != -506806140928 {
		l = r
		goto c
	}
	s = base.I32_wrap_i64(E)
	if uint32(s) < 15 {
		l = r
		goto c
	}
	if D&16 == 0 {
		goto h
	}
	d = s - 14
	b = *(*int32)(unsafe.Add(a, uint32(c+32)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = 48
	if t&u == u {
		goto k
	}
	v = 1023
	w = int32(uint32(t)>>11) & v
	if w != v {
		k = w
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(K+5))))
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g == 0 {
		j = f
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = L&15 - 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if N&8 != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(g+x<<2)+44))
	y = P
m:
	z = int32(uint32(y) >> 8)
	if z == 16777215 {
		j = f
		goto e
	}
	A = z + 1
	if uint32(f) < uint32(A) {
		goto n
	}
	B = f
o:
	j = B
e:
	k = j
d:
	if uint32(k) <= uint32(d) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	C = int32(uint32(R)>>6) & 31
	if uint32(d) < uint32(C) {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = S + (d-C)<<3
c:
	U = *(*int64)(unsafe.Add(a, uint32(l)))
	n = U
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(h)>>4)&268435452)))
	if int32(uint32(G)>>(uint(i)%32))&1 != 0 {
		goto a
	}
	goto j
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H-12)))
	k = I
	goto d
l:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g+x<<1)+36)))
	y = O
	goto m
n:
	B = A
	goto o
p:
	T = *(*int64)(unsafe.Add(a, uint32(b+d<<3+16)))
	n = T
	goto b
}
func Fn5301(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, t, k, u, l, v, d, n, w, o, x, y, z int32
	var p, q, e, A, f, r, B, s, C, D, E, F, G, H int32
	var g, I int64
	_, _, _, _, _ = y, z, D, E, I
	c = l0 + 16
	g = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	h = base.I32_wrap_i64(g)&7 - 1
	switch h {
	case 0, 6:
		goto d
	default:
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619288
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, F, G)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p-8)))
	e = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(e^-1) < uint32(q) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, p-e)
	a = m.M
	b = m.StepsLeft
	A = 0
	I = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[40])), base.Ui64(base.I64_extend_i32_u(e+q))))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == A {
		goto a
	}
	r = l0 & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if B != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+32))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if C == 5 {
		goto i
	}
j:
	E = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(f)))
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8607998
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	switch h {
	case 0, 6:
		goto k
	default:
	}
	if g&7 == 5 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8604311
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if i == 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	n = l0 & -1048576
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x == 5 {
		goto m
	}
n:
	z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(d)))
c:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
k:
	if g&16 == 0 {
		goto o
	}
	l = 32
p:
	v = *(*int32)(unsafe.Add(a, uint32(c+l)))
	d = v
	goto b
l:
	j = *(*int32)(unsafe.Add(a, _consts[39]))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = j + t - 1
	u = base.I32_rem_u_s(k, j)
	d = k - u
	goto b
o:
	l = 8
	goto p
m:
	y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+56)), base.Ui32(d)))
	goto n
i:
	D = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+56)), base.Ui32(f)))
	goto j
}
func Fn5341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, n, B, aB, aC, aD, o, aa, p, x, aE, C, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, d, ab, i, ac, aP, aQ, ad, D, E int32
	var F, ae, aR, aS, aT, aU, aV, aW, aX, aY, h, aZ, q, r, af, G int32
	var ag, s, y, a0, H, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, e int32
	var ah, j, ai, bb, bc, aj, I, J, K, ak, bd, be, bf, bg, bh, t int32
	var al, u, z, bi, L, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, f int32
	var am, k, an, bt, bu, ao, N, O, P, ap, bv, bw, bx, by, bz, v int32
	var aq, w, A, bA, Q, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, g int32
	var ar, l, as, bL, bM, at, R, S, T, au, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, av int32
	var U, aw, V, bV, W, bW, bX, ax, X, ay, Y, az, Z int64
	aA = m.G0
	c = aA - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int64)(unsafe.Add(a, uint32(n - -64)))
	if U&-4294967296 != -532575944704 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -532575944704
	o = 6
	aa = n + 64
	aw = *(*int64)(unsafe.Add(a, uint32(aa)))
	if uint64(aw) < 18446743571198377984 {
		goto e
	}
	p = base.I32_wrap_i64(aw)
	x = p & -1048576
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if aE != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(x)+32))
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if aF == 0 {
		goto e
	}
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(aG)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if aH == 1 {
		goto p
	}
q:
	aM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, aM, p, aO)
	a = m.M
	b = m.StepsLeft
e:
	V = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = V
	if uint64(V) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(V)&-1048576)))
	if d == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ab != n {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(o) < uint32(i) {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ad = aQ + i
	if uint32(ad) < uint32(o) {
		goto i
	}
	D = 7
	E = ad
s:
	if uint32(o) < uint32(i) {
		goto t
	}
	F = i
u:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = F
	if uint32(D) < uint32(E) {
		goto v
	}
	ae = D
w:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ae - F
x:
	W = U
y:
	h = base.I32_wrap_i64(W)
	if h == 0 {
		goto z
	}
	bW = *(*int64)(unsafe.Add(a, uint32(h+32)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(bW)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(q+76))))
	if bX<<32 != -498216206336 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	bS = Fn1950(m, l0, c+16, l2, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	av = bS
C:
	m.G0 = c + 32
	m.StepsLeft = b
	return av
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	m.StepsLeft = b - 1
	bV = Fn5406(m, B, l0)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	W = bV
	goto y
n:
	B = base.I32_wrap_i64(U)
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 25454256 {
		goto D
	}
	goto o
p:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK+172)))
	if aJ != aL {
		goto e
	}
	goto q
E:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto x
i:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aR != 1 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if aS != 0 {
		goto a
	}
	if ab != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = n
	aU = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aU) < uint32(aV) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	ac = 7
	if uint32(ac) < uint32(i) {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+196))
	D = ac
	E = aP + i
	goto s
t:
	F = o
	goto u
v:
	ae = E
	goto w
F:
	m.StepsLeft = b - 1
	aT = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto E
	}
	goto G
z:
	av = 0
	goto C
A:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -532575944704
	r = 1
	af = 24
	G = c + af
	ag = h + af
	ax = *(*int64)(unsafe.Add(a, uint32(ag)))
	if uint64(ax) < 18446743571198377984 {
		goto f
	}
	s = base.I32_wrap_i64(ax)
	y = s & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a0 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(y)+32))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if a1 == 0 {
		goto f
	}
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(a2)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if a3 == 1 {
		goto H
	}
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, a8, s, ba)
	a = m.M
	b = m.StepsLeft
f:
	X = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = X
	if uint64(X) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(X)&-1048576)))
	if e == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if ah != h {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(r) < uint32(j) {
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aj = bc + j
	if uint32(aj) < uint32(r) {
		goto j
	}
	I = 2
	J = aj
K:
	if uint32(r) < uint32(j) {
		goto L
	}
	K = j
M:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = K
	if uint32(I) < uint32(J) {
		goto N
	}
	ak = I
O:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ak - K
P:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -532575944704
	t = 2
	al = h + 32
	ay = *(*int64)(unsafe.Add(a, uint32(al)))
	if uint64(ay) < 18446743571198377984 {
		goto g
	}
	u = base.I32_wrap_i64(ay)
	z = u & -1048576
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if bi != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if bj == 0 {
		goto g
	}
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(bk)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if bl == 1 {
		goto Q
	}
R:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, bq, u, bs)
	a = m.M
	b = m.StepsLeft
g:
	Y = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(al))) = Y
	if uint64(Y) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y)&-1048576)))
	if f == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if am != h {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(t) < uint32(k) {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ao = bu + k
	if uint32(ao) < uint32(t) {
		goto k
	}
	N = 3
	O = ao
T:
	if uint32(t) < uint32(k) {
		goto U
	}
	P = k
V:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = P
	if uint32(N) < uint32(O) {
		goto W
	}
	ap = N
X:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ap - P
Y:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W&4294967295 | -498216206336
	v = 7
	aq = q + 72
	az = *(*int64)(unsafe.Add(a, uint32(aq)))
	if uint64(az) < 18446743571198377984 {
		goto h
	}
	w = base.I32_wrap_i64(az)
	A = w & -1048576
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	if bA != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A)+32))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if bB == 0 {
		goto h
	}
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(bC)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto h
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if bD == 1 {
		goto Z
	}
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, bI, w, bK)
	a = m.M
	b = m.StepsLeft
h:
	Z = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = Z
	if uint64(Z) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Z)&-1048576)))
	if g == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if ar != q {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(v) < uint32(l) {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+196))
	at = bM + l
	if uint32(at) < uint32(v) {
		goto l
	}
	R = 8
	S = at
ac:
	if uint32(v) < uint32(l) {
		goto ad
	}
	T = l
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = T
	if uint32(R) < uint32(S) {
		goto af
	}
	au = R
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = au - T
ah:
	goto B
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if a5 != a7 {
		goto f
	}
	goto I
ai:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto P
j:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bd != 1 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if be != 0 {
		goto b
	}
	if ah != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = h
	bg = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bg) < uint32(bh) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
J:
	ai = 2
	if uint32(ai) < uint32(j) {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+196))
	I = ai
	J = bb + j
	goto K
L:
	K = r
	goto M
N:
	ak = J
	goto O
aj:
	m.StepsLeft = b - 1
	bf = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto ai
	}
	goto ak
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+68))
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo+172)))
	if bn != bp {
		goto g
	}
	goto R
al:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto Y
k:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bv != 1 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if bw != 0 {
		goto c
	}
	if am != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = h
	by = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(by) < uint32(bz) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto c
S:
	an = 3
	if uint32(an) < uint32(k) {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+196))
	N = an
	O = bt + k
	goto T
U:
	P = t
	goto V
W:
	ap = O
	goto X
am:
	m.StepsLeft = b - 1
	bx = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto al
	}
	goto an
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+68))
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG+172)))
	if bF != bH {
		goto h
	}
	goto aa
ao:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto ah
l:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if bN != 1 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if bO != 0 {
		goto d
	}
	if ar != 0 {
		goto ap
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = q
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(bQ) < uint32(bR) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto d
ab:
	as = 8
	if uint32(as) < uint32(l) {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+196))
	R = as
	S = bL + l
	goto ac
ad:
	T = v
	goto ae
af:
	au = S
	goto ag
ap:
	m.StepsLeft = b - 1
	bP = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto ao
	}
	goto m
	goto m
}
func Fn5421(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, d, p, q, r, c, s, t, u, v, w, e, x, f, k int32
	var g, y, h, l, i, z, n, A, B, C, D int32
	_ = D
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if o != 0 {
		m.StepsLeft = b - 1
		Fn5417(m, l0, j+88)
		a = m.M
		b = m.StepsLeft
		if l2 != 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			c = *(*int32)(unsafe.Add(a, uint32(r)+4))
			s = *(*int32)(unsafe.Add(a, uint32(c)+792))
			*(*int32)(unsafe.Add(a, uint32(c)+792)) = s + 1
			*(*int32)(unsafe.Add(a, uint32(l1)+88)) = c
			t = *(*int32)(unsafe.Add(a, uint32(c)+4))
			*(*int32)(unsafe.Add(a, uint32(l1)+84)) = t
			u = *(*int32)(unsafe.Add(a, uint32(l0)))
			v = *(*int32)(unsafe.Add(a, uint32(u)+16))
			m.StepsLeft = b - 1
			w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l0+24)
			a = m.M
			b = m.StepsLeft
			if w == 0 {
				*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
				e = l1 + 1104
				x = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
				if e == x {
					*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
					f = *(*int32)(unsafe.Add(a, uint32(l1)+112))
					*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = f + 3936
					k = *(*int32)(unsafe.Add(a, uint32(f)+3940))
					*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = k
					*(*int32)(unsafe.Add(a, uint32(k))) = e
					*(*int32)(unsafe.Add(a, uint32(f)+3940)) = e
				} else {
				}
				*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
				g = l1 + 1128
				y = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
				if g == y {
					*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
					h = *(*int32)(unsafe.Add(a, uint32(l1)+112))
					*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = h + 3816
					l = *(*int32)(unsafe.Add(a, uint32(h)+3820))
					*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = l
					*(*int32)(unsafe.Add(a, uint32(l))) = g
					*(*int32)(unsafe.Add(a, uint32(h)+3820)) = g
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			*(*int32)(unsafe.Add(a, uint32(l1)+88)) = d
			if d != 0 {
				z = *(*int32)(unsafe.Add(a, uint32(d)+4))
				n = z
			} else {
				n = 0
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+84)) = n
			if i == 0 {
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(i)+792))
				*(*int32)(unsafe.Add(a, uint32(i)+792)) = A - 1
			}
		}
		B = *(*int32)(unsafe.Add(a, uint32(l0)))
		C = *(*int32)(unsafe.Add(a, uint32(B)))
		m.StepsLeft = b - 1
		D = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5423(m *base.Module, l0 int32) {
	var X uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, w, x, y, e, z, Z, aa, f, ab, ac, ad, ae, af, ag int32
	var A, ah, d, j, g, B, ai, C, D, h, aj, E, F, G, H, k int32
	var l, n, o, p, ak, q, i, al, r, s, am, I, t, J, an, ao int32
	var ap, aq, K, ar, L, as, N, O, at, au, P, av, aw, Q, ax, ay int32
	var az, aA, u, aB, aC, R, aD, aE, S, T, aF, aG, U, aH, aI, V int32
	var aJ, aK, aL, aM, v, aN, aO, W, aP int32
	_, _, _, _, _, _ = ad, al, aB, aD, aN, aP
	Y = m.G0
	c = Y - 32
	m.G0 = c
	w = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	x = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	m.StepsLeft = b - 1
	y = Fn1044(m, w)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto e
	}
	as = m.G1
	N = 40
	*(*int32)(unsafe.Add(a, uint32(as+N))) = y
	O = 8530256
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at+N)))
	m.StepsLeft = b - 1
	P = Fn927(m, au)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, _consts[28]))
	if av < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aw = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	Q = aw
g:
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
	ay = *(*int32)(unsafe.Add(a, _consts[30]))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if az == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aA = Fn1018(m, O)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	aB = Fn985(m, O, aA, 1, u)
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
h:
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
	*(*int32)(unsafe.Add(a, _consts[30])) = ay
	*(*int32)(unsafe.Add(a, _consts[29])) = ax
	if base.B2i32(Q == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aE = m.G1
	S = 40
	*(*int32)(unsafe.Add(a, uint32(aE+S))) = s
	T = 8530192
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+S)))
	m.StepsLeft = b - 1
	U = Fn927(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, _consts[28]))
	if aH < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	V = aI
m:
	aJ = *(*int32)(unsafe.Add(a, _consts[29]))
	aK = *(*int32)(unsafe.Add(a, _consts[30]))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if aL == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aM = Fn1018(m, T)
	a = m.M
	b = m.StepsLeft
	v = 25925896
	m.StepsLeft = b - 1
	aN = Fn985(m, T, aM, 1, v)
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
n:
	m.StepsLeft = b - 1
	aO = Fn1018(m, U)
	a = m.M
	b = m.StepsLeft
	W = 25925896
	m.StepsLeft = b - 1
	aP = Fn985(m, U, aO, 1, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = aK
	*(*int32)(unsafe.Add(a, _consts[29])) = aJ
	if base.B2i32(V == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if z == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	Z = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	aa = m.T0[z].(func(*base.Module, int32, int32) int32)(m, Z, c+28)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if f != 0 {
		goto s
	}
t:
	if aa != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+108))
	af = *(*int32)(unsafe.Add(a, uint32(e)+160))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if ae != af+ag {
		goto c
	}
	A = 1
	m.StepsLeft = b - 1
	ah = Fn11036(m, e+168, A, A)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto q
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	B = g & 128
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = g & 15
	if C == j {
		l = j
		n = j
		goto a
	}
	D = m.G1
	h = D + 52
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aj != E&1073741823 {
		r = 63
		goto b
	}
	if g&3 != 1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F - 1
	s = 0
u:
	if s != 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x != L {
		goto x
	}
y:
	m.G0 = c + 32
	m.StepsLeft = b
	return
s:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto t
b:
	s = r
	goto u
a:
	o = d + 4
z:
	X++
	if X&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(p), base.Ui32(l)))
	if p != ak {
		goto z
	}
	q = 0
	if base.B2i32(C == q)|base.B2i32(B == q) == q {
		goto A
	}
B:
	i = 0
	if base.B2i32(ai == i)&base.B2i32(i <= p) != 0 {
		r = i
		goto b
	}
	al = base.AtomicNotify(m, o, int32(0), int32(1))
	r = i
	goto b
d:
	if B != 0 {
		goto C
	}
D:
	G = E << 1 & (g << 29) >> 31 & 2147483647
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	if k == D+124 {
		l = G
		n = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k-4))) = H
	l = G
	n = h
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = d + 16
	goto D
A:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = 0
	goto B
v:
	I = 0
	t = I
	J = I
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an+t)))
	ap = *(*int32)(unsafe.Add(a, _consts[33]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+324))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, ao)
	a = m.M
	b = m.StepsLeft
	K = J + 1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(K) < uint32(ar) {
		t = t + 4
		J = K
		goto E
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto y
f:
	Q = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	V = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn5432(m *base.Module, l0 int32) int64 {
	var ah uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, B, C, ai, D, aj, ak, E, F, e int64
	var al, c, k, G, H, I, am, l, an, f, ao, J, ap, aq, ar, d int32
	var n, g, K, as, L, N, h, at, O, P, Q, R, o, p, q, r int32
	var s, au, t, i, av, u, v, aw, S, w, T, ax, ay, az, aA, U int32
	var aB, V, aC, W, X, aD, aE, Y, aF, aG, Z, aH, aI, aJ, aK, x int32
	var aL, aM, aa, aN, ab, aO, j, aP, aQ, ac, ad, aR, aS, ae, aT, aU int32
	var af, aV, aW, aX, aY, y, aZ, a0, ag, a1 int32
	_, _, _, _, _ = av, aL, aN, aZ, a1
	z = 0
	al = m.G0
	c = al - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	G = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	H = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	m.StepsLeft = b - 1
	I = Fn1044(m, G)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto e
	}
	aC = m.G1
	W = 40
	*(*int32)(unsafe.Add(a, uint32(aC+W))) = I
	X = 8530256
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD+W)))
	m.StepsLeft = b - 1
	Y = Fn927(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, _consts[28]))
	if aF < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aG = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	Z = aG
g:
	aH = *(*int32)(unsafe.Add(a, _consts[29]))
	aI = *(*int32)(unsafe.Add(a, _consts[30]))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if aJ == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aK = Fn1018(m, X)
	a = m.M
	b = m.StepsLeft
	x = 25925896
	m.StepsLeft = b - 1
	aL = Fn985(m, X, aK, 1, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, x)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	aM = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = 25925896
	m.StepsLeft = b - 1
	aN = Fn985(m, Y, aM, 1, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = aI
	*(*int32)(unsafe.Add(a, _consts[29])) = aH
	if base.B2i32(Z == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = m.G1
	ac = 40
	*(*int32)(unsafe.Add(a, uint32(aQ+ac))) = v
	ad = 8530192
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR+ac)))
	m.StepsLeft = b - 1
	ae = Fn927(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, _consts[28]))
	if aT < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aU = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	af = aU
m:
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
	aW = *(*int32)(unsafe.Add(a, _consts[30]))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if aX == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aY = Fn1018(m, ad)
	a = m.M
	b = m.StepsLeft
	y = 25925896
	m.StepsLeft = b - 1
	aZ = Fn985(m, ad, aY, 1, y)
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
n:
	m.StepsLeft = b - 1
	a0 = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	ag = 25925896
	m.StepsLeft = b - 1
	a1 = Fn985(m, ae, a0, 1, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = aW
	*(*int32)(unsafe.Add(a, _consts[29])) = aV
	if base.B2i32(af == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ab = 0
	aO = m.G0
	j = aO - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	m.StepsLeft = b - 1
	aP = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = aP
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(k)+296))
	if am == 0 {
		goto r
	}
	l = c + 32
	an = m.G0
	f = an - 16
	m.G0 = f
	ao = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	J = Fn918(m, ao, 1, f+8)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	A = *(*int64)(unsafe.Add(a, uint32(f)+8))
	B = 1000000000
	C = base.I64_div_u_s(A, B)
	*(*int64)(unsafe.Add(a, uint32(l))) = C
	ai = A - C*B
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(ai)
t:
	m.G0 = f + 16
	aq = *(*int32)(unsafe.Add(a, uint32(k)+296))
	if aq == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)+292))
	D = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	aj = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	E = aj + ak*1000000000
	if uint64(D) <= uint64(E) {
		e = z
		goto a
	}
	F = D - E
	if 9223372036854775806 < uint64(F) {
		e = z
		goto a
	}
	e = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i64_u(F), float64(1e+09)), float64(1000))) + 1
a:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	K = g & 128
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = g & 15
	if L == n {
		p = n
		q = n
		goto b
	}
	N = m.G1
	h = N + 52
	at = *(*int32)(unsafe.Add(a, uint32(h)+20))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at != O&1073741823 {
		u = 63
		goto c
	}
	if g&3 != 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if P == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P - 1
	v = 0
u:
	if v != 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aw != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H != V {
		goto x
	}
y:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
r:
	e = -1
	goto a
s:
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap+40))) = J
	goto t
c:
	v = u
	goto u
b:
	r = d + 4
z:
	ah++
	if ah&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	au = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(s), base.Ui32(p)))
	if s != au {
		goto z
	}
	t = 0
	if base.B2i32(L == t)|base.B2i32(K == t) == t {
		goto A
	}
B:
	i = 0
	if base.B2i32(as == i)&base.B2i32(i <= s) != 0 {
		u = i
		goto c
	}
	av = base.AtomicNotify(m, r, int32(0), int32(1))
	u = i
	goto c
d:
	if K != 0 {
		goto C
	}
D:
	Q = O << 1 & (g << 29) >> 31 & 2147483647
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	if o == N+124 {
		p = Q
		q = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o-4))) = R
	p = Q
	q = h
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = d + 16
	goto D
A:
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = 0
	goto B
v:
	S = 0
	w = S
	T = S
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+w)))
	az = *(*int32)(unsafe.Add(a, _consts[33]))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+324))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	U = T + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(U) < uint32(aB) {
		w = w + 4
		T = U
		goto E
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto y
f:
	Z = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
l:
	af = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn5455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, p, c, q, r, s, b, t, i, u, v, w, k, x, y, l int32
	var n, o, z, A, B, C int32
	var j, f, g, e int64
	h = l3
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p|base.B2i32(63743 < uint32(h)) == 0 {
		m.StepsLeft = d - 1
		c = Fn3396(m, l0, 32)
		a = m.M
		d = m.StepsLeft
		if c == 0 {
			m.StepsLeft = d
			return 0
		}
		q = 0
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(q))
		j = 0
		*(*int64)(unsafe.Add(a, uint32(c)+36)) = j
		f = 8589934594
		*(*int64)(unsafe.Add(a, uint32(c)+28)) = f
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = f
		*(*int64)(unsafe.Add(a, uint32(c)+12)) = f
		*(*int64)(unsafe.Add(a, uint32(c)+4)) = f
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+52)) = j
		r = 8
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(r))
		s = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(h)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
		m.StepsLeft = d
		return c
	}
	m.StepsLeft = d - 1
	b = Fn3396(m, l0, 33)
	a = m.M
	d = m.StepsLeft
	if b == 0 {
		m.StepsLeft = d
		return 0
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b))), uint32(i))
	g = 8589934594
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == i {
	} else {
		w = 16
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b))), uint32(w))
		k = 126
		x = *(*int32)(unsafe.Add(a, uint32(l1)))
		y = *(*int32)(unsafe.Add(a, uint32(x)))
		l = int32(uint32(y)>>9) & 127
		if uint32(k) <= uint32(l) {
			n = k
		} else {
			n = l
		}
		o = n<<9 + 528
		z = 0
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b))), uint32(o))
		A = *(*int32)(unsafe.Add(a, uint32(l1)))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
		if B&16 == z {
		} else {
			C = o | 64
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b))), uint32(C))
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	m.StepsLeft = d
	return b
}
func Fn5495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, d, R, e, g, S, f, i, T, s, t, n, U, u, v, V int32
	var w, x, o, W, y, z, p, j, A, q, B, X, C, Y, b, h int32
	var Z, aa, D, ab, ac, ad, k, E, F, l, ae, G, r, af, H, ag int32
	var ah, ai, aj, I, J, ak, al, am, an, K, L, N, ao, ap, O int32
	var P int64
	Q = m.G0
	d = Q - 16
	m.G0 = d
	m.StepsLeft = c - 1
	R = Fn1018(m, l2)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = c - 1
	e = Fn6707(m, l0, l2, R, d)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g&512 == 0 {
		q = e
		goto b
	}
	if g&2048 != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g&64 != 0 {
		goto f
	}
	f = S
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g&1024 != 0 {
		goto h
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	w = (V + 208) & 255
	if uint32(i) < 2 {
		j = w
		goto a
	}
	x = w
	o = f + 2
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	y = x*10 + (W+208)&255
	z = o + 2
	if uint32(z) < uint32(f+i<<1) {
		x = y
		o = z
		goto i
	}
	p = y
j:
	if p < 0 {
		q = e
		goto b
	}
	j = p
a:
	A = 1
	q = j<<(uint(A)%32) | A
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	B = 48
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + B
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	C = d + 8
	Y = m.G0
	b = Y - B
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	switch h & 7 {
	case 0:
		k = h
		goto c
	default:
	case 4:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	D = 1
	if h&D != 0 {
		goto l
	}
	P = -523986010112
m:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	m.StepsLeft = c - 1
	ab = Fn6726(m, l0, b+40)
	a = m.M
	c = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	k = ab
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	E = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if k == 0 {
		goto n
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	G = 8637760
	m.StepsLeft = c - 1
	r = Fn6769(m, l0, l3, l4, l, G, b+28, G, l, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if r != 0 {
		goto o
	}
	J = l
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = J
	L = an
	N = am
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	m.G0 = b + 48
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	O = K
r:
	m.G0 = d + 16
	m.StepsLeft = c
	return O
d:
	O = 0
	goto r
e:
	j = int32(uint32(g) >> 16)
	goto a
f:
	f = e + 8
	goto g
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	s = (T - 48) & 255
	if uint32(i) < 2 {
		j = s
		goto a
	}
	t = s
	n = f + 1
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	u = t*10 + (U-48)&255
	v = n + 1
	if uint32(v) < uint32(f+i) {
		t = u
		n = v
		goto s
	}
	p = u
	goto j
k:
	m.StepsLeft = c - 1
	Z = Fn6772(m, l0, h&-8, 0)
	a = m.M
	c = m.StepsLeft
	k = Z
	goto c
l:
	P = base.I64_extend_i32_u(int32(uint32(h)>>(uint(D)%32))) | -541165879296
	goto m
n:
	K = 0
	L = F
	N = E
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(r) | -498216206336
	H = 0
	m.StepsLeft = c - 1
	ag = Fn6838(m, l0, l1, C, b+40, H)
	a = m.M
	c = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if ag != 0 {
		goto t
	}
	I = H
u:
	J = I
	goto p
t:
	I = ah
	goto u
}
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, c, D, E, F, l, f, g, G, H, I, J, n, i, K, L int32
	var o, N, p, e, O, P, Q, R, q, j, r, S, s, T, t, U int32
	var h, V, u, v, W, X, Y, w, x, y, z, k, b int32
	var Z, A, B int64
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = *(*int32)(unsafe.Add(a, uint32(D)+72))
	F = *(*int32)(unsafe.Add(a, uint32(E+56)))
	l = F + l1<<3
	f = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	I = *(*int32)(unsafe.Add(a, uint32(H)+236))
	m.StepsLeft = d - 1
	Fn6986(m, c+8, f, I)
	a = m.M
	d = m.StepsLeft
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if J == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n&24 != 0 {
		goto b
	}
	i = int32(uint32(n) >> 8)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = int32(uint32(L)>>6) & 31
	if uint32(o) <= uint32(i) {
		goto e
	}
	p = f + i<<3 + 16
f:
	e = 0
	Z = *(*int64)(unsafe.Add(a, uint32(p)))
	if Z != base.I64_extend_i32_u(g)|-498216206336 {
		b = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.StepsLeft = d - 1
	Fn6986(m, c+8, g, Q|4)
	a = m.M
	d = m.StepsLeft
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if R == 0 {
		b = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&8 == 0 {
		b = e
		goto a
	}
	j = int32(uint32(q) >> 8)
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = int32(uint32(S)>>6) & 31
	if uint32(j) < uint32(s) {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = T + (j-s)<<3
h:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	if h == 0 {
		b = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 25515568)&base.B2i32(v != 25515592) != 0 {
		b = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if X != Y {
		b = e
		goto a
	}
	w = 0
	A = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if A&8 == 0 {
		k = w
		goto c
	}
	x = base.I32_wrap_i64(A)
	y = 0
	if base.B2i32(x&16 == y)|base.B2i32(x&96 == y) != 0 {
		k = w
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(h+48)))
	if B&-4294967296 == -489626271744 {
		goto i
	}
	z = 0
j:
	k = base.B2i32(z == l2)
c:
	b = k
a:
	m.G0 = c + 16
	m.StepsLeft = d
	return b
d:
	b = 1
	goto a
e:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = N + (i-o)<<3
	goto f
b:
	b = 0
	goto a
g:
	t = g + j<<3 + 16
	goto h
i:
	z = base.I32_wrap_i64(B)
	goto j
}
func Fn5546(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, f, g, y, i, z, A, B, C, D, E, F, G, H, I, b int32
	var p, h, J, K, q, j, r, s, t, L, N, O, P, Q, R, u int32
	var S, T, d, v, U, V, W, X, Y, k, w, Z, aa, ab, l, ac int32
	var ad, ae, e, n, af int32
	var x int64
	_, _ = T, ac
	o = l0 + 24
	x = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(x) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(x)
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
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[1])))
	m.StepsLeft = c - 1
	Fn3508(m, G, f, I)
	a = m.M
	c = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(l1) | -489626271744
	b = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if b == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if p != l0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if 2 <= uint32(h) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+196))
	q = K + h
	if q == 0 {
		goto c
	}
	j = q
h:
	r = base.B2i32(h != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = r
	s = 2
	if uint32(j) <= uint32(s) {
		goto i
	}
	t = j
j:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = t - r
	m.StepsLeft = c
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+68))
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if D != F {
		goto a
	}
	goto f
k:
	ae = m.G0
	e = ae - 1056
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
	af = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = c - 1
	Fn973(m, af, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = c
	return
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if L != 1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if N != 0 {
		goto b
	}
	if p != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	P = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(P) < uint32(Q) {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if R == 0 {
		goto n
	}
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	v = *(*int32)(unsafe.Add(a, uint32(d)+144))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+968))
	if V == 3 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if W != 99 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = Y - 1
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(w) <= uint32(k) {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+k<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = aa - -1048576
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	l = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ac = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(l)+1260)), base.Ui32(int32(1))))
	ad = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+1276)), uint32(ad))
	m.StepsLeft = c - 1
	Fn7353(m, l)
	a = m.M
	c = m.StepsLeft
d:
	goto b
g:
	if h != 2 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+196))
	j = J + 2
	goto h
i:
	t = s
	goto j
l:
	m.StepsLeft = c - 1
	O = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if O == 0 {
		goto k
	}
	goto m
n:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(u)
	S = *(*int32)(unsafe.Add(a, uint32(b)+252))
	T = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(S)+2284)), base.Ui32(u)))
	goto o
p:
	m.StepsLeft = c - 1
	Fn10874(m, k, w)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5620(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, l, n, f, o, e, C, D, p, q, g, r, h, i int32
	var s, t, u, j, v, d, E, F, G, H, w, k, I, J, K, L int32
	var N, x, y, O int32
	var z int64
	_, _ = B, O
	A = m.G0
	c = A - 16
	m.G0 = c
	B = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+4020)), base.Ui32(int32(1))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	n = l << 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if l == 0 {
		g = f
		goto a
	}
	o = n
	e = f
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if D != 1 {
		g = e
		goto a
	}
	p = 4
	q = o - p
	if q != 0 {
		o = q
		e = e + p
		goto c
	}
b:
	O = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+4020)), base.Ui32(int32(1))))
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	r = n + f
	if g == r {
		goto b
	}
	h = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+2328))
	*(*int32)(unsafe.Add(a, uint32(i)+2328)) = 0
	if s != 0 {
		goto e
	}
f:
	y = h + 4
	if r != y {
		h = y
		goto d
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612960
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto g
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)+2324))
	if t != 0 {
		goto i
	}
	u = 4
j:
	j = u
	v = s
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 == 0 {
		goto l
	}
	w = d + 16
m:
	z = *(*int64)(unsafe.Add(a, uint32(w)))
	if base.B2i32(z&-4294967296 == -523986010112)|base.B2i32(z&4294967295 == 0) == 0 {
		goto n
	}
o:
	x = v - 1
	if x != 0 {
		j = j + 4
		v = x
		goto k
	}
	goto f
i:
	u = t
	goto j
l:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 25437567 {
		goto h
	}
	w = d + 24
	goto m
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, J, c+12)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto o
}
func Fn5673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ad, ae, f, c, o, x, C, p, g, D, h, i, af, E, F int32
	var G, j, k, ag, H, I, q, ah, J, y, K, ai, r, aj, ak, al int32
	var am, an, d, z, ao, L, N, O, P, Q, ap, R, aq, e, s, t int32
	var A, S, T, l, U, B, ar, V, W, u, as, X, at, au, Y, Z int32
	var aa, ab, av, v, aw int32
	var ax, ay, az, aA, ac, w int64
	_ = ao
	n = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	if 268435456 <= uint32(n) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if n == ae {
		goto g
	}
	J = n
h:
	y = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+156)) = y
	if y != 0 {
		goto i
	}
	K = 0
	ai = m.G0
	r = ai - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	m.StepsLeft = b - 1
	aj = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = aj
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+74)) = uint8(ad)
	m.StepsLeft = b
	return 0
i:
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	w = *(*int64)(unsafe.Add(a, uint32(l7)))
	al = *(*int32)(unsafe.Add(a, uint32(l6)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	d = an + y*20
	z = 0
	*(*uint16)(unsafe.Add(a, uint32(d-2))) = uint16(z)
	*(*uint8)(unsafe.Add(a, uint32(d-4))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = z
	*(*int32)(unsafe.Add(a, uint32(d-16))) = al
	ao = base.B2i32(w&1095216660480 == 0)
	if w&1095216660480 == 0 {
		goto j
	}
	L = base.I32_wrap_i64(w)
k:
	*(*int32)(unsafe.Add(a, uint32(d-12))) = L
	N = base.I32_wrap_i64(int64(uint64(ac)>>32)) & 255
	if N != 0 {
		goto l
	}
	O = 0
m:
	*(*int32)(unsafe.Add(a, uint32(d-20))) = O
	P = 0
	if w&1095216660480 == 0 {
		goto n
	}
	Q = 2
o:
	ap = base.B2i32(N != P) | Q
	*(*uint8)(unsafe.Add(a, uint32(d-3))) = uint8(ap)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if R == aq {
		goto p
	}
	X = R
q:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	*(*int32)(unsafe.Add(a, uint32(at+X<<2))) = l2
	au = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+188)) = au + Y
	m.StepsLeft = b
	return Y
r:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(ak)
	m.StepsLeft = b
	return 0
g:
	f = l1 + 152
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == l1+164 {
		p = 3
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o == 0 {
		p = 1
		goto c
	}
	if 53687091 < uint32(o) {
		goto s
	}
	x = 1
	C = o * 40
	p = o<<(uint(x)%32) | base.B2i32(19 < uint32(x<<(uint(0-base.I32_clz(C-x))%32)-C))
c:
	m.StepsLeft = b - 1
	g = Fn1061(m, p*20)
	a = m.M
	b = m.StepsLeft
	if l1+164 == c {
		goto t
	}
	if g == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	q = 1
a:
	if q == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	J = ah
	goto h
s:
	q = 0
	goto a
t:
	if g == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D == 0 {
		goto d
	}
	h = g
	i = c
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = af
	ax = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ay
	E = 20
	F = i + E
	if uint32(F) < uint32(c+D*20) {
		h = h + E
		i = F
		goto y
	}
	goto d
x:
	q = 0
	goto a
u:
	q = 0
	goto a
v:
	j = c
	k = g
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ag
	az = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aA
	H = 20
	I = j + H
	if uint32(I) < uint32(c+G*20) {
		j = I
		k = k + H
		goto z
	}
	goto w
j:
	L = z
	goto k
l:
	O = base.I32_wrap_i64(ac)
	goto m
n:
	Q = P
	goto o
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if Z != 0 {
		goto B
	}
	ab = 0
	av = m.G0
	v = av - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(v))) = ab
	m.StepsLeft = b - 1
	aw = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = aw
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e = l1 + 184
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == l1+196 {
		l = 2
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == 0 {
		l = 1
		goto e
	}
	if 268435455 < uint32(t) {
		goto C
	}
	A = 1
	S = 3
	T = t << (uint(S) % 32)
	l = t<<(uint(A)%32) | base.B2i32(uint32(S) < uint32(A<<(uint(0-base.I32_clz(T-A))%32)-T))
e:
	U = l << 2
	if l1+196 == s {
		goto D
	}
	m.StepsLeft = b - 1
	W = Fn1064(m, s, U)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = W
F:
	u = 1
b:
	if u == 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	X = as
	goto q
C:
	u = 0
	goto b
D:
	m.StepsLeft = b - 1
	B = Fn1061(m, U)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = ar << 2
	if V != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	goto F
G:
	u = 0
	goto b
H:
	base.MemoryCopy(m, B, s, V)
	goto I
E:
	u = 0
	goto b
B:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+156)) = Z - aa
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(aa)
	m.StepsLeft = b
	return 0
}
func Fn5896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, B, b, C, n, D, E, F, G, H, I, o, p, f, g, q int32
	var r, J, d, K, L, N, s, i, t, u, k, O, P, v, Q, R int32
	var S, T, w, x, y, e, h, U, V, z, W, X, Y, A, Z, aa int32
	var ab, ac, ad, ae, af, ag, l, ah, ai int32
	j = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 44
	E = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I & 15
	o = b + 24
	p = b + 28
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g&1 == j {
		goto f
	}
g:
	d = f | 4
a:
	if l4&28 != 4 {
		goto h
	}
	i = d
i:
	if l4&1 != 0 {
		k = i
		goto c
	}
	t = i | 8192
	if l4&4 != 0 {
		goto j
	}
	u = t
k:
	if l4&8 == 0 {
		k = u
		goto c
	}
	k = t
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = k | l4<<3&16
	m.StepsLeft = c - 1
	O = Fn5461(m, l0, o, b+12, l2, l4&255|l3<<8)
	a = m.M
	c = m.StepsLeft
	if O == 0 {
		l = j
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	R = *(*int32)(unsafe.Add(a, uint32(v)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = 0
	m.StepsLeft = c - 1
	x = Fn5880(m, l0, Q, int32(uint32(R)>>6)&31, o, S, T, w)
	a = m.M
	c = m.StepsLeft
	if x == w {
		l = j
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	if e == 0 {
		goto b
	}
	h = e & -1048576
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if U == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(e-8)))
	z = V & -4
m:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	if X == 0 {
		goto b
	}
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(Y)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+32))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if Z == 1 {
		goto n
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(A)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[1])))
	m.StepsLeft = c - 1
	Fn3508(m, ae, e, ag)
	a = m.M
	c = m.StepsLeft
b:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(x))
	l = 1
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	m.G0 = b + 32
	m.StepsLeft = c
	return l
f:
	q = g & 6
	if q != 0 {
		goto o
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if J&2 == 0 {
		d = f
		goto a
	}
	goto g
o:
	if q != 4 {
		d = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g&-8)+4))
	if base.B2i32(9 < uint32(r))|base.B2i32(int32(1)<<(uint(r)%32)&769 == 0) != 0 {
		d = f
		goto a
	}
	d = f | 8
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+1476))
	if g == N {
		goto p
	}
	s = d | 512
q:
	i = s
	goto i
p:
	s = d
	goto q
j:
	u = i
	goto k
l:
	z = h + 32
	goto m
n:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if ab != ad {
		goto b
	}
	goto e
	goto e
}
func Fn5995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, d, p, Q, R, aB, S, aC, aD, c, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, T, aM, U, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, e, i, E, V, F, aZ, j, G, W, X, a0, H, a1, Y, t int32
	var a2, k, Z, u, I, J, aa, a3, ab, ac, v, ad, ae, w, a4, af int32
	var a5, a6, x, ag, ah, a7, ai, a8, K, a9, aj, y, ba, l, bb, q int32
	var z, ak, g, n, r, al, L, am, an, ao, ap, N, aq, ar, A, s int32
	var as, B, at, au, C, bc, av, bd, be, D, aw, ax, bf, ay, az, bg int32
	var O, bh, bi int32
	var o, P, bj, f, h int64
	aA = m.G0
	d = aA - 32
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = p & 7
	if Q == 0 {
		goto h
	}
	R = 1
	if p&R != 0 {
		o = base.I64_extend_i32_u(int32(uint32(p)>>(uint(R)%32))) | -541165879296
		goto b
	}
	if Q != 4 {
		o = -523986010112
		goto b
	}
	o = base.I64_extend_i32_u(p&-8) | -485331304448
b:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	S = d + 8
	if l2 != 0 {
		goto i
	}
	if o&-4294967296 == -489626271744 {
		i = base.I32_wrap_i64(o)
		goto d
	}
	aD = m.G0
	c = aD - 16
	m.G0 = c
	P = *(*int64)(unsafe.Add(a, uint32(S)))
	if P&-4294967296 == -498216206336 {
		goto j
	}
	f = P
k:
	h = f & -4294967296
	if h != -541165879296 {
		goto l
	}
	m.StepsLeft = b - 1
	aI = Fn1778(m, l0, base.I32_wrap_i64(f), 0)
	a = m.M
	b = m.StepsLeft
	e = aI
a:
	m.G0 = c + 16
	i = e
d:
	E = 0
	if i == E {
		O = E
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if V&16 == 0 {
		goto m
	}
	j = i
	G = V
n:
	W = j + 8
	X = G & 64
	if G&1024 != 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if X != 0 {
		goto p
	}
	K = a8
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K + a9<<1
	aj = d + 28
	y = d + 20
	ba = m.G0
	l = ba - 16
	m.G0 = l
	bb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	q = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bb - q
	if 2 <= uint32(z) {
		goto r
	}
	B = 0
s:
	at = B + 1
	m.StepsLeft = b - 1
	au = Fn1061(m, at)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto t
	}
	D = au
	aw = z
u:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = int32(uint32(aw) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	if q != 0 {
		goto v
	}
	ax = 2
w:
	m.StepsLeft = b - 1
	Fn324(m, ax, l+12, D, l+8)
	a = m.M
	b = m.StepsLeft
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(D+B))) = uint8(bf)
	ay = D
x:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ay
	m.G0 = l + 16
	az = aj
y:
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	O = bg
e:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	m.G0 = d + 32
	m.StepsLeft = b
	return O
h:
	o = base.I64_extend_i32_u(p) | -489626271744
	goto b
i:
	m.StepsLeft = b - 1
	aC = Fn6046(m, l0, S)
	a = m.M
	b = m.StepsLeft
	i = aC
	goto d
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+1300))
	e = aY
	goto a
A:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	e = 0
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE
	m.StepsLeft = b - 1
	aF = Fn6869(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto A
	}
	bj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	f = bj
	goto k
B:
	if uint64(f) <= 18446743528248705023 {
		goto C
	}
	if h <= -493921239041 {
		goto D
	}
	if h != -493921239040 {
		goto E
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	m.StepsLeft = b - 1
	aO = Fn5390(m, l0, c+8, 10)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	e = aO
	goto a
l:
	if h != -489626271744 {
		goto B
	}
	e = base.I32_wrap_i64(f)
	goto a
C:
	m.StepsLeft = b - 1
	aJ = Fn1790(m, l0, base.F64_reinterpret_i64(f), 10)
	a = m.M
	b = m.StepsLeft
	e = aJ
	goto a
f:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2])))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+2112))
	e = aT
	goto a
D:
	if h == -532575944704 {
		goto z
	}
	if h != -515396075520 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[2])))
	if base.I32_wrap_i64(f) != 0 {
		goto F
	}
	T = 544
G:
	aM = *(*int32)(unsafe.Add(a, uint32(aL+T)))
	e = aM
	goto a
F:
	T = 1876
	goto G
E:
	if h != -485331304448 {
		goto f
	}
	U = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, U)
	a = m.M
	b = m.StepsLeft
	e = U
	goto a
m:
	m.StepsLeft = b - 1
	F = Fn5955(m, i, l0)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		O = E
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	j = F
	G = aZ
	goto n
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if X != 0 {
		goto H
	}
	H = a0
I:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H + a1
	Y = d + 28
	t = d + 20
	a2 = m.G0
	k = a2 - 16
	m.G0 = k
	Z = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	I = Z - u
	if I != 0 {
		goto J
	}
	v = 0
K:
	ad = v + 1
	m.StepsLeft = b - 1
	ae = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto L
	}
	x = ae
	ag = I
M:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	if u != 0 {
		goto N
	}
	ah = 1
O:
	m.StepsLeft = b - 1
	Fn317(m, ah, k+12, x, k+8)
	a = m.M
	b = m.StepsLeft
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(x+v))) = uint8(a7)
	ai = x
P:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ai
	m.G0 = k + 16
	az = Y
	goto y
H:
	H = W
	goto I
J:
	J = u
	aa = I
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ab = aa + int32(uint32(a3)>>7)
	ac = J + 1
	if uint32(ac) < uint32(Z) {
		J = ac
		aa = ab
		goto Q
	}
	v = ab
	goto K
L:
	w = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	af = Fn5610(m, a4, w, ad, w, l0)
	a = m.M
	b = m.StepsLeft
	if af == w {
		ai = w
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	x = af
	ag = a5 - a6
	goto M
N:
	ah = u
	goto O
p:
	K = W
	goto q
r:
	ak = q + z&-2
	g = q
	n = int32(uint32(z) >> 1)
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(r) < 128 {
		A = g
		s = n
		goto c
	}
	if r&63488 != 55296 {
		goto S
	}
	al = 56320
	if r&al != al {
		goto T
	}
U:
	A = g
	s = n + 2
c:
	as = A + 2
	if uint32(as) < uint32(ak) {
		g = as
		n = s
		goto R
	}
	B = s
	goto s
V:
	A = g
	s = n + 2
	goto c
g:
	N = int32(uint32(ao) >> 11)
	aq = an
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq + 1
	if N != 0 {
		N = int32(uint32(N) >> 5)
		aq = ar
		goto W
	}
	A = ap
	s = ar
	goto c
S:
	an = n
	ao = r
	ap = g
	goto g
X:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if am&64512 != 56320 {
		goto V
	}
	an = n - 1
	ao = r<<10 + am - 56613888
	ap = L
	goto g
T:
	L = g + 2
	if L != ak {
		goto X
	}
	goto U
t:
	C = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	av = Fn5610(m, bc, C, at, C, l0)
	a = m.M
	b = m.StepsLeft
	if av == C {
		ay = C
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	D = av
	aw = bd - be
	goto u
v:
	ax = q
	goto w
}
func Fn6456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, g, b, i, l, t, j, n, o, u, v, w, p, x, y, z int32
	var A, d, B, k, f, C, D, q, E, F, G, r, s, H, e int32
	h = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = l0 + (h-i)&3 + i
	if l1 != 0 {
		goto c
	}
	j = 4
d:
	n = *(*int32)(unsafe.Add(a, uint32(l+l1<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 3626
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3627
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n - j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + j
	o = g + -56
	m.StepsLeft = c - 1
	u = Fn10857(m, o, -15)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 0 {
		e = h
		goto a
	}
	if n == i {
		goto e
	}
	m.StepsLeft = c - 1
	y = Fn10858(m, g+-56, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == -4 {
		d = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A != 0 {
		goto f
	}
	d = 1
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if B == 0 {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k == 0 {
		e = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f == 0 {
		e = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C != g+-56 {
		e = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 31 < uint32(D-16180) {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if q != 0 {
		goto g
	}
	r = f
	s = k
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	m.T0[s].(func(*base.Module, int32, int32))(m, H, r)
	a = m.M
	c = m.StepsLeft
	e = d
a:
	m.G0 = b - -64
	m.StepsLeft = c
	return e
c:
	t = *(*int32)(unsafe.Add(a, uint32(l+l1<<2-4)))
	j = t
	goto d
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8609842
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = c - 1
	w = Fn10858(m, o, 4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	p = 1
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x == p {
		d = p
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8609079
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, E, q)
	a = m.M
	c = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = G
	s = F
	goto h
}
func Fn6480(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var P, au, Q, c, R, av, S, T, U, V, W, X, Y, Z, x, aa int32
	var d, ab, y, f, o, z, ac, A, ad, ae, g, B, p, h, aw, q int32
	var r, ax, ay, C, az, aA, af, s, D, E, F, i, G, j, aB, t int32
	var u, aC, aD, ag, aE, H, I, v, J, aF, aG, ah, aH, ai, K, aj int32
	var aI, ak, aJ, k, l, aK, aL, L, aM, aN, al, am, aO, aP, e, n int32
	var an, ao, ap, w, N, aQ, aR, aq, ar, O, aS, as, aT, aU, aV, at int32
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if P == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c = Q
	R = Q + 33
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	S = av + c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	U = 2
	V = int32(uint32(T)>>(uint(U)%32)) & 3
	if V != 0 {
		goto k
	}
	W = c
l:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = T & 3
	if Y != 0 {
		goto m
	}
	Z = c
n:
	x = *(*int32)(unsafe.Add(a, uint32(Z)))
	if X == x {
		goto o
	}
	aa = 4
	d = (X - x) >> (uint(aa) % 32)
	ab = c + x
	if ab != 0 {
		goto p
	}
	y = aa
q:
	if y != 0 {
		goto r
	}
	f = 4
s:
	o = l1 - R
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if z != 0 {
		goto t
	}
	i = 0
	G = d
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(uint32(G-i)>>1) + i
	if uint32(d) <= uint32(j) {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+j<<4)+4))
	if uint32(o) < uint32(aB) {
		goto v
	}
	t = j
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) < uint32(i) {
		goto c
	}
	if uint32(d) <= uint32(t) {
		goto a
	}
	u = f + t<<4
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(aC+aD) <= uint32(o) {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE != -1 {
		goto a
	}
c:
	H = j + 1
	I = G
y:
	if uint32(H) < uint32(I) {
		i = H
		G = I
		goto u
	}
	v = 0
d:
	if v == 0 {
		goto z
	}
	ak = v
A:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1)))
	k = ak
	l = aJ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	switch aK - 9 {
	case 0, 3:
		goto C
	default:
	case 4:
		L = l
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aL == 0 {
		L = l
		goto e
	}
C:
	if l == 0 {
		goto D
	}
	L = l - 1
e:
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	k = aM
	l = L
	goto B
f:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as&7 != 0 {
		goto E
	}
	at = as
F:
	m.StepsLeft = b
	return at
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	au = *(*int32)(unsafe.Add(a, 8))
	c = au
	R = 0
	goto j
k:
	W = S - V<<(uint(U)%32)
	goto l
m:
	Z = S - Y<<2
	goto n
o:
	v = 0
	goto d
p:
	y = ab
	goto q
r:
	f = y
	goto s
a:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ac = z + 8
	if ac != 0 {
		goto G
	}
	A = 4
H:
	if A != 0 {
		goto I
	}
	ad = 4
J:
	ae = 0
	g = ae
	B = d
	p = ae
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(uint32(B-g)>>1) + g
	if uint32(d) <= uint32(h) {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+h<<4)+4))
	if uint32(o) < uint32(aw) {
		goto L
	}
	q = h
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) < uint32(g) {
		s = p
		goto b
	}
	if uint32(d) <= uint32(q) {
		goto a
	}
	r = f + q<<4
	ax = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(o) < uint32(ax+ay) {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if af != -1 {
		q = af
		goto M
	}
	s = p
b:
	D = h + 1
	E = B
	F = s
O:
	if uint32(D) < uint32(E) {
		g = D
		B = E
		p = F
		goto K
	}
	v = F
	goto d
G:
	A = ac
	goto H
I:
	ad = A
	goto J
L:
	D = g
	E = h
	F = p
	goto O
N:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if C == -1 {
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(az) <= uint32(C) {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ad+C<<2)))
	s = aA & -8
	goto b
P:
	s = 0
	goto b
v:
	H = i
	I = j
	goto y
x:
	ag = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ag != -1 {
		t = ag
		goto w
	}
	goto c
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if J == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(aH) <= uint32(ah) {
		goto g
	}
	ai = J + 8
	if ai != 0 {
		goto Q
	}
	K = 4
R:
	if K != 0 {
		goto S
	}
	aj = 4
T:
	aI = *(*int32)(unsafe.Add(a, uint32(ah<<2+aj)))
	ak = aI & -8
	goto A
Q:
	K = ai
	goto R
S:
	aj = K
	goto T
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+2))
	al = int32(uint32(aN) >> 8)
	am = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(am)+16))
	e = aP
	n = aO & 15
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = n + an
	w = e + n<<2
	N = e + n<<(uint(an)%32) + 34
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao&8 == 0 {
		goto V
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if al == aR {
		goto f
	}
W:
	aq = 1
	ar = ap - aq
	if uint32(aq) < uint32(ar) {
		ap = ar
		w = w - 4
		N = N - 2
		goto U
	}
	O = 0
	if ao&16 == O {
		e = O
		n = O
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	e = aS
	n = 8
	goto h
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(w+40)))
	if int32(uint32(aQ)>>8) != al {
		goto W
	}
	goto f
E:
	aT = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[2])))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+448))
	at = aV
	goto F
}
func Fn6499(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, u, b, v, j, c, w, x, k, y, l, d, n, z, o, A int32
	var e, f, B, C, p, D, q, g, r, E, F, G, s, H, I, J int32
	var K, L, N, h, O int32
	var t int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	if b == 25511584 {
		goto d
	}
	if b == 25511488 {
		goto e
	}
	if b == 25511608 {
		goto f
	}
	if base.B2i32(b == 25511464)|base.B2i32(b == 25511512) != 0 {
		goto g
	}
	if b != 25511536 {
		goto h
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	return O
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	j = *(*int32)(unsafe.Add(a, uint32(v+32)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+52))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	k = *(*int32)(unsafe.Add(a, uint32(x)+20))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(y) <= uint32(k) {
		goto c
	}
	l = c + 8
	if l != 0 {
		goto i
	}
	d = 4
j:
	if d != 0 {
		goto k
	}
	n = 4
l:
	z = *(*int32)(unsafe.Add(a, uint32(k<<2+n)))
	return z & -8
i:
	d = l
	goto j
k:
	n = d
	goto l
a:
	return h
e:
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	t = *(*int64)(unsafe.Add(a, uint32(A+16)))
	if t&-4294967296 == -523986010112 {
		h = o
		goto a
	}
	e = base.I32_wrap_i64(t)
	if e == 0 {
		h = o
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+52))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	p = *(*int32)(unsafe.Add(a, uint32(C)+20))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(D) <= uint32(p) {
		goto b
	}
	q = f + 8
	if q != 0 {
		goto m
	}
	g = 4
n:
	if g != 0 {
		goto o
	}
	r = 4
p:
	E = *(*int32)(unsafe.Add(a, uint32(p<<2+r)))
	return E & -8
m:
	g = q
	goto n
o:
	r = g
	goto p
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+6)))
	if K&2 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(s+56)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+832))
	h = N
	goto a
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if F&2 == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	return G
h:
	return 0
r:
	return 0
}
func Fn6550(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, b, o, i, p, q, c, r, e, j, s, t, u, v, f, w int32
	var g, k, x, h, l int32
	var y int64
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	m.StepsLeft = d - 1
	i = Fn6741(m, l0, b+8)
	a = m.M
	d = m.StepsLeft
	if i == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(p))) = q
	} else {
		c = l0 + 1128
		r = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
		if c == r {
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
			e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = e + 3816
			j = *(*int32)(unsafe.Add(a, uint32(e)+3820))
			*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = j
			*(*int32)(unsafe.Add(a, uint32(j))) = c
			*(*int32)(unsafe.Add(a, uint32(e)+3820)) = c
		} else {
		}
		s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = t
		y = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(u))) = v
		*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
		f = l0 + 1104
		w = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
		if f == w {
			*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
			g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = g + 3936
			k = *(*int32)(unsafe.Add(a, uint32(g)+3940))
			*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = k
			*(*int32)(unsafe.Add(a, uint32(k))) = f
			*(*int32)(unsafe.Add(a, uint32(g)+3940)) = f
		} else {
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
		x = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
		if c == x {
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
			h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = h + 3816
			l = *(*int32)(unsafe.Add(a, uint32(h)+3820))
			*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = l
			*(*int32)(unsafe.Add(a, uint32(l))) = c
			*(*int32)(unsafe.Add(a, uint32(h)+3820)) = c
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	}
	m.G0 = b + 16
	m.StepsLeft = d
	return i
}
func Fn6589(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, b, J, K, L, N, q, h, d, O, i, P, j, n, r, s int32
	var t, u, Q, f, R, S, T, v, U, V, w, W, X, e, Y, k int32
	var Z, l, o, x, y, z, A, aa, g, ab, ac, ad, B, ae, af, ag int32
	var ah, C, ai, p, aj, D, ak, E, al, am, an, F, G, ao, ap, H int32
	var aq int32
	_ = al
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	switch I - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	switch ag - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
b:
	m.StepsLeft = c
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y&15 == 1 {
		goto p
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ab == 0 {
		goto f
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ac)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = ad & 15
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	switch B - 3 {
	case 0, 5:
		goto q
	default:
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
q:
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	m.StepsLeft = c - 1
	Fn7121(m, l0+4, X)
	a = m.M
	c = m.StepsLeft
	goto a
l:
	b = l0 + 4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J != 1 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch K {
	case 0, 1:
		q = b
	default:
		goto e
	case 7:
		goto r
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O&15 == 1 {
		goto t
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if R == 0 {
		goto g
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(S)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = T & 15
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	switch v - 3 {
	case 0, 5:
		goto u
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
u:
	if h == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if W == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(h-4))) = 9
	goto a
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = *(*int32)(unsafe.Add(a, uint32(L)+120))
	q = N + 20
	goto s
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 7 < uint32(i) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	j = P - d
	if int32(1)<<(uint(i)%32)&147 != 0 {
		goto i
	}
	if i == 2 {
		goto v
	}
	if i != 6 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(d-4)))
	switch n - 7 {
	case 0, 3, 4:
		goto w
	default:
	case 2:
		goto i
	}
	r = j - 12
	if uint32(n) < 13 {
		f = r
		goto c
	}
	s = -1
	t = n << 5
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[43]))))
	Q = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	f = r - (base.I32_popcnt(int32(int64(s<<(uint(u<<1)%32))^int64(s))&Q&357913941)+u)<<2
c:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = base.I64_extend_i32_u(f) | 4294967296
	goto g
v:
	f = j - 12
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8600828
	base.Wasm_trap_unreachable()
	for {
	}
w:
	f = j - 16
	goto c
i:
	f = j - 16
	goto c
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 7 < uint32(k) {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	l = Z - e
	if int32(1)<<(uint(k)%32)&147 != 0 {
		goto k
	}
	if k == 2 {
		goto x
	}
	if k != 6 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(e-4)))
	switch o - 7 {
	case 0, 3, 4:
		goto y
	default:
	case 2:
		goto k
	}
	x = l - 12
	if uint32(o) < 13 {
		g = x
		goto d
	}
	y = -1
	z = o << 5
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[43]))))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	g = x - (base.I32_popcnt(int32(int64(y<<(uint(A<<1)%32))^int64(y))&aa&357913941)+A)<<2
d:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = base.I64_extend_i32_u(g) | 4294967296
	goto f
x:
	g = l - 12
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8600828
	base.Wasm_trap_unreachable()
	for {
	}
y:
	g = l - 16
	goto d
k:
	g = l - 16
	goto d
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if am != 0 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if an&1 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 1 {
		goto z
	}
	H = F
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 1
	goto b
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ah != 8 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 1 {
		goto B
	}
	E = C
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 2
	m.StepsLeft = c - 1
	al = Fn7120(m, l0+4, E, p)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
B:
	if p != 0 {
		goto D
	}
	D = 0
E:
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = D
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = ak
	goto C
D:
	D = p | 1
	goto E
z:
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = G
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ap
	goto A
}
func Fn6684(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, b, q, i, r, s, t, e, j, u, v, c, w, x, y, f int32
	var z, k, g, A, h, l, B, C, D int32
	var E, n, F, o int64
	_ = s
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q)+312)), uint32(i))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = r + i
	s = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(l0)+1260)), base.Ui32(int32(32))))
	t = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1276)), uint32(t))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	if j != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
		m.StepsLeft = d - 1
		m.T0[j].(func(*base.Module, int32, int32))(m, l0, u)
		a = m.M
		d = m.StepsLeft
		v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		c = v
	} else {
		c = e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if w != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
		E = int64(*(*uint32)(unsafe.Add(a, uint32(x)+1404)))
		*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 2
		*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
		y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
		n = E | -489626271744
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
		f = l0 + 1104
		z = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
		if f == z {
			*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
			*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = c + 3936
			k = *(*int32)(unsafe.Add(a, uint32(c)+3940))
			*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = k
			*(*int32)(unsafe.Add(a, uint32(k))) = f
			*(*int32)(unsafe.Add(a, uint32(c)+3940)) = f
			F = *(*int64)(unsafe.Add(a, uint32(b)+8))
			o = F
		} else {
			o = n
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = o
		g = l0 + 1128
		A = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
		if g == A {
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
			h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = h + 3816
			l = *(*int32)(unsafe.Add(a, uint32(h)+3820))
			*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = l
			*(*int32)(unsafe.Add(a, uint32(l))) = g
			*(*int32)(unsafe.Add(a, uint32(h)+3820)) = g
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
		B = *(*int32)(unsafe.Add(a, uint32(b)))
		C = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(B))) = C
	} else {
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = D - 1
	m.G0 = b + 16
	m.StepsLeft = d
	return
}
func Fn6756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, j, k, r, s, e, t, f, l, u, v, g, n, o, w int32
	var x, h, d, y, z int32
	var i, p int64
	q = m.G0
	b = q - 48
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = i & -4294967296
	if p == -498216206336 {
		goto b
	}
	if i&-17179869184 == -532575944704 {
		goto c
	}
	m.StepsLeft = c - 1
	s = Fn6871(m, l0, l2+8)
	a = m.M
	c = m.StepsLeft
	e = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 12
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	f = 0
	if e == f {
		d = f
		goto a
	}
	l = b + 44
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(g == 25515568)|base.B2i32(g == 25515592) == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	x = Fn6755(m, l0, l, 0)
	a = m.M
	c = m.StepsLeft
	h = x
f:
	if h == 0 {
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h) | -489626271744
	d = 1
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	m.G0 = b + 48
	m.StepsLeft = c
	return d
b:
	e = base.I32_wrap_i64(i)
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8428180
	if p == -532575944704 {
		goto g
	}
	j = 8529440
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = 16
	m.StepsLeft = c - 1
	Fn11038(m, l0, k, b+k, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 12
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	d = 0
	goto a
g:
	j = 8480040
	goto h
e:
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if o != 0 {
		m.StepsLeft = c - 1
		w = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 0)
		a = m.M
		c = m.StepsLeft
		h = w
		goto f
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b))) = 8471581
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 1)
	a = m.M
	c = m.StepsLeft
	d = f
	goto a
}
func Fn6886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, u, v, w, x, y, o, c, p, z, e, d, f, q int32
	var g, h, A, B, r, s, C, D, i, j, E, F, t int32
	var G, H, I, J int64
	k = 1
	if l1 != k {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o == 16 {
		r = k
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto f
	}
	if 67108863 < uint32(c) {
		goto g
	}
	p = 1
	z = c << 5
	e = c
	d = o
	f = c<<(uint(p)%32) | base.B2i32(15 < uint32(p<<(uint(0-base.I32_clz(z-p))%32)-z))
b:
	m.StepsLeft = a - 1
	q = Fn1061(m, f<<4)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto h
	}
	if e != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
k:
	t = 1
c:
	m.StepsLeft = a
	return t
a:
	m.StepsLeft = a - 1
	s = Fn1061(m, r<<4)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if C != 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	goto k
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = l1 + l
	if base.B2i32(uint32(n) < uint32(l))|base.B2i32(67108863 < uint32(n)) != 0 {
		t = 0
		goto c
	}
	u = 0
	v = 4
	w = (u - base.I32_clz(n<<(uint(v)%32)-1)) & 31
	if uint32(w) < uint32(v) {
		t = u
		goto c
	}
	x = int32(uint32(int32(1)<<(uint(w)%32)) >> 4)
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if y != 16 {
		e = l
		d = y
		f = x
		goto b
	}
	r = x
	goto a
f:
	e = 0
	d = o
	f = k
	goto b
g:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
i:
	g = d
	h = q
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int64)(unsafe.Add(b, uint32(g)+8))
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = G
	H = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(h))) = H
	A = 16
	B = g + A
	if uint32(B) < uint32(d+e<<4) {
		g = B
		h = h + A
		goto n
	}
	goto j
l:
	m.StepsLeft = a
	return 0
m:
	D = 16
	i = D
	j = s
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int64)(unsafe.Add(b, uint32(i)+8))
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = I
	J = *(*int64)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(j))) = J
	E = 16
	F = i + E
	if uint32(F) < uint32(C<<4+D) {
		i = F
		j = j + E
		goto o
	}
	goto d
	goto d
}
func Fn6892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, x, k, y, z, A, g, l, n, B, C, o, D, p int32
	var e, f, E, h, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var q, r, i, S, d, T, U, s, j, t, V int32
	var u int64
	_ = U
	v = m.G0
	b = v - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = *(*int32)(unsafe.Add(a, uint32(w)+968))
	if x&-2 == 2 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	if g == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l == 0 {
		r = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if g != n {
		r = n
		goto c
	}
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if B == 0 {
		goto d
	}
	q = 1
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return q
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	S = m.G0
	d = S - 32
	m.G0 = d
	T = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[47])), base.Ui32(i), base.Ui32(int32(1))))
	if T == i {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 24
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	m.StepsLeft = c - 1
	o = Fn6893(m, l0, l1, b+28)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto g
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	q = o
	goto e
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = D + 40
	u = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(u) < 18446743571198377984 {
		goto a
	}
	e = base.I32_wrap_i64(u)
	f = e & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+32))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if F == 0 {
		goto a
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(G)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if H == 1 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[1])))
	m.StepsLeft = c - 1
	Fn3508(m, N, e, P)
	a = m.M
	c = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(p))) = -523986010112
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+68))
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if J != L {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, _consts[3])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1024
	m.StepsLeft = c - 1
	U = Fn10906(m, d+16, 8532912, b)
	a = m.M
	c = m.StepsLeft
	s = 1023
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(s) <= uint32(j) {
		goto m
	}
	t = j
n:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[48]))) = uint8(V)
	if 1024 <= uint32(j) {
		goto l
	}
	m.G0 = d + 32
	goto k
m:
	t = s
	goto n
}
func Fn7081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, o, p, f, q, r, s, t, u, l, v, w, x, y int32
	var z, n, A, B, C, D, E, F, G, H, I, J, K, g, h, i int32
	var j, k, L, N, d int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == b {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	f = o & 127
	q = base.I32_extend8_s(o)
	if 0 <= q {
		goto d
	}
	if p == e {
		d = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	s = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	t = 7
	u = r & 127
	l = u<<(uint(t)%32) | f
	v = base.I32_extend8_s(r)
	if 0 <= v {
		goto e
	}
	if s == e {
		d = c
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	x = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	y = 14
	z = w & 127
	n = z<<(uint(y)%32) | l
	A = base.I32_extend8_s(w)
	if 0 <= A {
		goto f
	}
	if x == e {
		d = c
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	C = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	D = 21
	E = B & 127
	F = E<<(uint(D)%32) | n
	G = base.I32_extend8_s(B)
	if 0 <= G {
		goto g
	}
	if C == e {
		d = c
		goto a
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 5
	if H < 0 {
		d = c
		goto a
	}
	I = H & 255
	J = 112
	K = I << 28
	if I&J != K>>31&J {
		d = c
		goto a
	}
	N = K | F
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	d = 1
a:
	return d
c:
	return 0
b:
	if uint32(g) < 64 {
		goto i
	}
	L = int32(int64((i|-128)<<(uint(k)%32)) | int64(j))
j:
	N = L
	goto h
d:
	g = q
	h = f
	i = f
	j = c
	k = c
	goto b
e:
	g = v
	h = l
	i = u
	j = f
	k = t
	goto b
f:
	g = A
	h = n
	i = z
	j = l
	k = y
	goto b
g:
	g = G
	h = F
	i = E
	j = n
	k = D
	goto b
i:
	L = h
	goto j
}
func Fn7105(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, k, r, s, e, l, f, g, t, u, v, n, h, w int32
	var x, i, y, z int32
	var o, A, B, p, j float64
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606228
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if (d|k)&1 == 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if k&d == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if s == 1 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if z == 1 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto e
g:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	l = *(*int32)(unsafe.Add(a, _consts[33]))
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 1 {
		i = e
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(g)+320))
	u = *(*int32)(unsafe.Add(a, uint32(g)+316))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+324)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(n) < uint32(f) {
		goto h
	}
	h = f
i:
	o = base.F64_convert_i32_u(h)
	if uint32(h) <= 3 {
		goto j
	}
	m.StepsLeft = b - 1
	B = Fn1579(m, o, float64(0.75))
	a = m.M
	b = m.StepsLeft
	p = B
k:
	if v != 0 {
		goto l
	}
	j = float64(0)
m:
	if base.F64_lt(base.F64_div(j, p), float64(15000)) != 0 {
		i = e
		goto c
	}
	w = 0
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[49]))))
	i = base.B2i32(base.F64_gt(base.F64_add(base.F64_mul(j, float64(7.4418750000000005)), base.F64_sub(float64(1.4680064e+08), base.F64_convert_i32_u((146800640-x<<16)&-1048576))), float64(1.32120576e+08)) == w) | e
c:
	if i&1 == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if y&1 == 0 {
		goto a
	}
	goto b
h:
	h = n
	goto i
j:
	m.StepsLeft = b - 1
	A = Fn1579(m, o, float64(0.9))
	a = m.M
	b = m.StepsLeft
	p = A
	goto k
l:
	j = base.F64_convert_i32_u(t - u)
	goto m
}
func Fn7136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, A, B, e, C, k, c, l, D, E, n, F, o, G int32
	var p, H, q, d, r, s, I, f, t, J, u, v, w, K, g, x int32
	var L, y, z int32
	_ = D
	h = -1048576
	i = *(*int32)(unsafe.Add(a, uint32(l1&h)))
	j = l0 & h
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if i|A == 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if C != 2 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if k == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+80))
	m.StepsLeft = b - 1
	D = Fn3700(m, l0+k, l0, l)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
	if F != 2 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if o == -1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	if H != 2 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q == -1 {
		goto c
	}
	if uint32(l) <= 3 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	if d == r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if s != 0 {
		goto h
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if w == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	g = K
	x = w << 2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(d-L) <= 1048575 {
		goto e
	}
	y = 4
	z = x - y
	if z != 0 {
		g = g + y
		x = z
		goto i
	}
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8586601
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612717
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8583145
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	f = I
	t = s << 2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(d-J) <= 1048575 {
		goto e
	}
	u = 4
	v = t - u
	if v != 0 {
		f = f + u
		t = v
		goto j
	}
	goto d
	goto d
}
func Fn7151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, I, ax, h, J, w, x, ay, i, az, f, j, K, aA, y, aB int64
	var z int64
	var L, aC, N, aD, O, P, Q, R, aE, aF, S, A, aG, B, aH, aI int32
	var aJ, aK, T, U, V, W, X, Y, C, l, aL, aM, n, Z, aN, aO int32
	var o, aP, aa, aQ, aR, aS, D, ab, p, c, q, ac, k, r, d, aT int32
	var ad, aU, ae, af, ag, E, ah, e, s, aV, F, ai, aj, aW, ak, aX int32
	var aY, aZ, al, a0, am, G, an, ao, ap, t, aq, H, a1, ar, a2, a3 int32
	var as, at, au, a4, u, a5, v, av, a6, a7, a8, aw, a9 int32
	g = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if L != 0 {
		goto k
	}
	au = 0
	a4 = m.G0
	u = a4 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	m.StepsLeft = b - 1
	a5 = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = a5
	base.Wasm_trap_unreachable()
	for {
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if av != 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = a6 + a7 - a8
n:
	m.StepsLeft = b - 1
	a9 = Fn7050(m, v, aw, 8507506)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return a9
k:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if N != 0 {
		goto o
	}
	T = 0
	m.StepsLeft = b - 1
	Fn10874(m, T, T)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if U != 0 {
		goto p
	}
	at = 0
q:
	m.StepsLeft = b
	return at
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	O = aD + N<<4
	I = *(*int64)(unsafe.Add(a, uint32(O-16)))
	P = base.I32_wrap_i64(I)
	switch P&3 - 1 {
	case 0:
		goto r
	case 1, 2:
		goto s
	default:
	}
t:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = J
	B = 0
	w = J
g:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(O-8)))
	if uint32(B) < uint32(aH-aI) {
		goto u
	}
	m.StepsLeft = b - 1
	aK = Fn7123(m, l0, w, 1)
	a = m.M
	b = m.StepsLeft
	U = aK
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = h
	S = base.I32_wrap_i64(h)
	A = S & 3
	if uint32(A) < 2 {
		B = A
		w = h
		goto g
	}
	if A != 3 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h = I&-4 | 1
	goto d
s:
	Q = P & -4
	R = Q + 144
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+148))
	switch aE {
	case 0:
		goto t
	case 1:
		goto w
	default:
	}
	h = base.I64_extend_i32_u(R | 2)
	goto d
w:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	ax = *(*int64)(unsafe.Add(a, uint32(aF)))
	h = ax<<2 | 1
	goto d
v:
	aG = *(*int32)(unsafe.Add(a, uint32(S&-4)+4))
	B = aG
	w = h
	goto g
u:
	m.StepsLeft = b - 1
	aJ = Fn7124(m, l0, 8484937)
	a = m.M
	b = m.StepsLeft
	U = aJ
	goto f
p:
	V = aC + L<<4
	W = 3
	X = V - W
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y == W {
		goto x
	}
	as = Y
y:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(as)
	at = 1
	goto q
x:
	x = *(*int64)(unsafe.Add(a, uint32(V-16)))
	C = base.I32_wrap_i64(x)
	switch C&3 - 1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
		f = g
		j = g
	}
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aa != 0 {
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	D = aQ + aR - aS
D:
	ab = 0
	p = m.G0
	c = p + -64
	m.G0 = c
	q = base.I32_wrap_i64(j)
	ac = 3
	k = q & ac
	r = base.I32_wrap_i64(f)
	d = r & ac
	if 2 <= uint32(d) {
		goto E
	}
	ad = d
F:
	if 2 <= uint32(k) {
		goto G
	}
	ae = k
H:
	if ad == ae {
		goto I
	}
	if k == 2 {
		goto J
	}
	al = k
K:
	if d == 2 {
		goto L
	}
	am = d
M:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = al
	m.StepsLeft = b - 1
	G = Fn5132(m, 8444198, p+-32)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		t = ab
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	m.StepsLeft = b - 1
	an = Fn5132(m, 8452102, p+-48)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	if ap == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	t = ab
e:
	m.G0 = c - -64
	if t == 0 {
		goto l
	}
	aq = base.I32_wrap_i64(f)
	H = aq & 3
	if 2 <= uint32(H) {
		goto N
	}
	ar = H
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = a2 - ar
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	as = a3
	goto y
b:
	Z = n + 144
	aN = *(*int32)(unsafe.Add(a, uint32(n)+148))
	switch aN {
	case 0:
		f = i
		j = g
		goto a
	case 1:
		goto P
	default:
	}
	f = i
	j = base.I64_extend_i32_u(Z | 2)
	goto a
B:
	n = C & -4
	i = g
	goto b
z:
	f = g
	j = x&-4 | 1
	goto a
A:
	l = C & -4
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch aL {
	case 0:
		n = l
		i = g
		goto b
	case 1:
		goto Q
	default:
	}
	n = l
	i = x & 4294967295
	goto b
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = *(*int64)(unsafe.Add(a, uint32(aM)))
	n = l
	i = ay<<2 | 1
	goto b
P:
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	az = *(*int64)(unsafe.Add(a, uint32(aO)))
	f = i
	j = az<<2 | 1
	goto a
C:
	D = aa
	goto D
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if d == 3 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r&-4)+4))
	ad = aT
	goto F
G:
	if k == 3 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q&-4)+4))
	ae = aU
	goto H
I:
	K = 2
	af = -4
	ag = q & af
	E = r & af
	ah = 0
	e = ah
	s = ah
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 2 {
		goto S
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = aV
T:
	ai = base.B2i32(uint32(F) <= uint32(e))
	if uint32(F) <= uint32(e) {
		t = ai
		goto e
	}
	switch d - 1 {
	case 0:
		y = int64(uint64(f) >> (uint(K) % 64))
		goto i
	case 1:
		goto U
	default:
		goto c
	}
V:
	goto c
W:
	m.StepsLeft = b - 1
	Fn10874(m, e, ak)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn10874(m, e, aj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	F = d
	goto T
i:
	switch k - 1 {
	case 0:
		z = int64(uint64(j) >> (uint(K) % 64))
		goto j
	case 1:
		goto Y
	default:
		goto V
	}
U:
	aj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(aj) <= uint32(e) {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	aA = *(*int64)(unsafe.Add(a, uint32(aW+s)))
	y = aA
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	m.StepsLeft = b - 1
	aY = Fn7388(m, o, aP, D, p+-56, c)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		t = ai
		goto e
	}
	e = e + 1
	s = s + 8
	goto R
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if uint32(ak) <= uint32(e) {
		goto W
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	aB = *(*int64)(unsafe.Add(a, uint32(aX+s)))
	z = aB
	goto j
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(q&-4)+4))
	al = aZ
	goto K
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(r&-4)+4))
	am = a0
	goto M
N:
	if H != 3 {
		a1 = *(*int32)(unsafe.Add(a, uint32(aq&-4)+4))
		ar = a1
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aw = av
	goto n
}
func Fn7207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, g, c, l, ad, w, x, h, y, ae, n, z, e, af, ag, d int32
	var ah, f, A, o, B, i, C, D, E, F, p, G, H, I, ai, J int32
	var K, L, N, O, q, r, s, P, aj, Q, R, S, t, u, T, ak int32
	var al, U, V, am, an, j, ao, W, X, Y, ap, aq, ar, as, at, au int32
	var k, v, av, aw, Z, ax, aa, ay, az, aA, aB int32
	var ab int64
	_, _, _, _, _ = ao, as, at, aA, aB
	ac = m.G0
	g = ac - 16
	m.G0 = g
	ab = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	if ab&-4294967296 == -523986010112 {
		goto b
	}
	c = base.I32_wrap_i64(ab)
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l != 0 {
		goto e
	}
f:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if au != 0 {
		goto c
	}
	k = c + 4
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v == k {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = v
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
c:
	Z = l1 & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ax == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	w = 32 - ad
	x = int32(1) << (uint(w) % 32)
	h = l
	y = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ae) < 2 {
		goto a
	}
	n = h + x<<2
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if af != 1 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if ag == n {
		goto j
	}
	d = e + 128
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = -2
	o = *(*int32)(unsafe.Add(a, uint32(g+12)))
	B = o * -480352335
	if uint32(B) <= 1 {
		goto k
	}
	i = B & A
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	D = int32(uint32(i) >> (uint(C) % 32))
	E = D << 2
	F = f + E
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if p == 0 {
		goto a
	}
	G = 32 - C
	if f != 0 {
		goto m
	}
	H = 0
n:
	I = f + H<<2
	if i == p&-2 {
		goto o
	}
p:
	J = -1
	K = int32(int64(J<<(uint(G)%32)) ^ int64(J))
	L = K & (D + 1)
	N = f + L<<2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto a
	}
	q = 2
	r = O
	s = L
	P = N
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == r&-2 {
		goto r
	}
s:
	Q = (q + s) & K
	R = f + Q<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		q = q + 1
		r = S
		s = Q
		P = R
		goto q
	}
a:
	W = y - 1
	if W != 0 {
		h = h + 4
		y = W
		goto i
	}
	X = int32(8) << (uint(w) % 32)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap+160)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if ar == 5 {
		goto t
	}
u:
	at = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Y)+48)), base.Ui32(X)))
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 0
	goto a
k:
	i = A
	goto l
m:
	H = int32(1) << (uint(G) % 32)
	goto n
d:
	if uint32(t) < 2 {
		goto a
	}
	if t&1 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
w:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = 1
	V = al - U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an != 0 {
		goto x
	}
	j = 0
y:
	if base.B2i32(uint32(j) < 5)|base.B2i32(uint32(int32(uint32(j)>>2)) < uint32(V)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn1135(m, d, int32(uint32(j)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
o:
	ai = *(*int32)(unsafe.Add(a, uint32(E+I)))
	if ai == o {
		t = p
		u = F
		goto d
	}
	goto p
r:
	aj = *(*int32)(unsafe.Add(a, uint32(I+s<<2)))
	if aj == o {
		t = r
		u = P
		goto d
	}
	goto s
v:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak + T
	goto w
x:
	j = U << (uint(32-am) % 32)
	goto y
t:
	as = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Y)+56)), base.Ui32(X)))
	goto u
g:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == 5 {
		goto z
	}
A:
	aB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa)+48)), base.Ui32(int32(56))))
	goto h
z:
	az = 56
	aA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa)+56)), base.Ui32(az)))
	goto A
}
func Fn7235(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, z, ag, ah, A, ai, f, B, C, p, D, q, aj, E int32
	var F, G, ak, e, al, g, H, r, s, t, am, an, ao, h, k, ap int32
	var aq, ar, as, I, at, J, K, au, d, i, av, u, v, L, N, O int32
	var aw, ax, w, l, P, Q, ay, R, S, az, aA, aB, aC, aD, x, aE int32
	var aF int32
	var n, T, U, aG, y, V, W, X, aH, Y, aI, Z, aa, ab int64
	var ac, aJ, o, ad, j float64
	ae = m.G0
	c = ae - 48
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(af-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ah == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 16
	q = *(*int32)(unsafe.Add(a, uint32(z+D)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+80)))
	E = 25518652
	F = 8434413
	G = c + D
	ak = m.G0
	e = ak - 48
	m.G0 = e
	switch aj {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599583
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	m.G0 = c + 48
	m.StepsLeft = b
	return x
k:
	A = 0
	ai = m.G0
	f = ai - 144
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 1
	B = f + 96
	m.StepsLeft = b - 1
	Fn1068(m, B, f+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	C = f + 48
	m.StepsLeft = b - 1
	Fn1068(m, C, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(f))) = 8424187
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, f)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 144
	x = A
	goto b
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aq) <= 1 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	Z = aI
p:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 52
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+44))
	J = 1
	K = 0
	au = m.G0
	d = au - 48
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(at+I)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25517672
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = av
	aa = *(*int64)(unsafe.Add(a, uint32(i)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa
	m.StepsLeft = b - 1
	u = Fn7436(m, l0, d+8, c+24, d+40)
	a = m.M
	b = m.StepsLeft
	if u == K {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(i)+88))
	v = int32(uint32(base.I32_wrap_i64(ab))>>1)&255 - 100
	if 16 < uint32(v) {
		goto d
	}
	L = int32(1) << (uint(v) % 32)
	if L&94176 != 0 {
		goto e
	}
	if L&36864 != 0 {
		goto f
	}
	if v != 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ab)>>9)))+15)))
	O = 2
	if uint32(N-O) < uint32(O) {
		goto e
	}
	switch N {
	case 0:
		goto q
	case 1:
		goto f
	default:
	}
d:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if h != 0 {
		goto s
	}
t:
	x = 0
	goto b
a:
	m.G0 = e + 48
	goto r
u:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_trunc_sat_f64_u(j) & 4294967295
	h = 1
	goto a
m:
	m.StepsLeft = b - 1
	g = Fn5385(m, l0, p)
	a = m.M
	b = m.StepsLeft
	H = 32
	r = l0 + H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e + H
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	if g == 0 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 2 < uint32(t) {
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if am&8 != 0 {
		goto g
	}
	if t == 0 {
		y = 0
		goto h
	}
	U = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	if t != 2 {
		y = U
		goto h
	}
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	y = aG<<32 | U
h:
	*(*int64)(unsafe.Add(a, uint32(G))) = y
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	h = 1
	goto a
l:
	n = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(n) <= 18446743536838639615 {
		goto w
	}
	m.StepsLeft = b - 1
	al = Fn1672(m, l0, p, e+32)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto x
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+32))
	o = aJ
y:
	T = base.I64_reinterpret_f64(o)
	if T == int64(-9223372036854775807-1) {
		j = float64(0)
		goto i
	}
	if 9218868437227405311 < uint64(T&9223372036854775807) {
		goto j
	}
	ad = float64(0)
	if base.F64_eq(o, ad) != 0 {
		j = ad
		goto i
	}
	j = base.F64_add(base.F64_trunc(o), float64(0))
i:
	if base.F64_lt(j, float64(0)) != 0 {
		goto j
	}
	if base.F64_gt(j, float64(4.294967295e+09)) == 0 {
		goto u
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	m.StepsLeft = b - 1
	Fn1071(m, l0, 382, e)
	a = m.M
	b = m.StepsLeft
x:
	h = 0
	goto a
w:
	if uint64(n) < 18446743528248705024 {
		goto z
	}
	ac = base.F64_convert_i32_s(base.I32_wrap_i64(n))
A:
	o = ac
	goto y
z:
	ac = base.F64_reinterpret_i64(n)
	goto A
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	h = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	m.StepsLeft = b - 1
	Fn1071(m, l0, 382, e+16)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	h = 0
	goto a
s:
	V = 4294967295
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(V) <= uint64(W) {
		goto B
	}
	X = W
C:
	k = base.I32_wrap_i64(X)
	ap = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if uint32(k) < uint32(ap) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8434413
	*(*int32)(unsafe.Add(a, uint32(c))) = 25518652
	m.StepsLeft = b - 1
	Fn11038(m, l0, 378, c, 1)
	a = m.M
	b = m.StepsLeft
	goto t
B:
	X = V
	goto C
o:
	aH = *(*int64)(unsafe.Add(a, uint32(q)+88))
	if aH&510 == 222 {
		goto D
	}
	Y = -532575944704
E:
	Z = Y
	goto p
D:
	Y = -523986010112
	goto E
F:
	if u != 0 {
		goto G
	}
H:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	x = u
	goto b
I:
	m.StepsLeft = b - 1
	Fn10874(m, l, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	m.G0 = d + 48
	goto F
e:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ax
	w = k << 2
	l = k
	P = J
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if uint32(Q) <= uint32(l) {
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+68))
	m.StepsLeft = b - 1
	Fn7178(m, ay+w, d+44)
	a = m.M
	b = m.StepsLeft
	R = 1
	S = P - R
	if S != 0 {
		w = w + 4
		l = l + R
		P = S
		goto J
	}
	goto c
f:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	Fn7370(m, i, k, J, aw, l0)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aB-16))) = -523986010112
	goto H
}
func Fn7243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ap, c, D, aq, o, ar, f, t, E, F, as, d, G, i, j int32
	var H, I, J, at, au, K, u, av, aw, ax, L, N, O, P, ay, Q int32
	var az, aA, aB, p, aC, aD, aE, R, S, q, aF, l, T, U, aG, g int32
	var aH, aI, aJ, aK, V, W, aL, X, Y, v, h, aM, aN, w, aO, aP int32
	var aQ, Z, aa, aR, x, aS, aT, aU, ab, r, aV, ac, y, ad, z, ae int32
	var A, af, aW, ag, ah, ai, aj, e, aX, k, aY, aZ, a0, a1, a2, a3 int32
	var a4, ak, a5, a6, a7, a8, a9, B, ba, bb, C, bc, bd, al, be, am int32
	var bf, bg, bh, s, bi, bj int32
	var an, ao int64
	_, _, _, _, _, _, _ = aH, aI, aJ, aV, a5, ba, bg
	n = 0
	ap = m.G0
	c = ap - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	D = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	aq = 25520536
	o = c + 4
	ar = m.G0
	f = ar - 16
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, uint32(o)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if E == D {
		goto j
	}
	d = E
k:
	switch d {
	case 0, 9, 10, 11:
		goto l
	case 1:
		goto m
	case 2, 3, 4:
		i = 0
		j = d
		goto a
	case 5, 6, 7:
		goto n
	default:
	case 13, 14, 15:
		goto o
	case 17, 18, 19:
		goto p
	case 21, 22, 23:
		goto q
	case 25, 26, 27:
		G = d
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF
	if q == 0 {
		s = n
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto s
	}
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l))) = 510
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(q+16))) = base.I64_extend_i32_u(l2) | -515396075520
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	U = T & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if aG != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(U)+32))
	aH = 48
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(int32(24))))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	V = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(aK) < uint32(V) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(W)+968))
	if aL != 0 {
		goto b
	}
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if Y == -1 {
		goto t
	}
	v = Y
u:
	if uint32(X) < uint32(v) {
		goto b
	}
	h = W + 832
	aM = 5
	aN = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aN+172)))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+112))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+968))
	if aP != 0 {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(Z)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(X) | base.I64_extend_i32_u(v)<<32
	if aQ == aa {
		goto v
	}
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(a7)
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if a8 != 99 {
		goto b
	}
w:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(aM))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(a9)+68))
	ba = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(B)+1260)), base.Ui32(int32(2))))
	bb = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+1276)), uint32(bb))
	m.StepsLeft = b - 1
	Fn7353(m, B)
	a = m.M
	b = m.StepsLeft
b:
	C = 24
	*(*int64)(unsafe.Add(a, uint32(T+C))) = base.I64_extend_i32_u(l)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+C)))
	m.StepsLeft = b - 1
	Fn7174(m, bd, l1)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = *(*int32)(unsafe.Add(a, uint32(al+C)))
	ao = *(*int64)(unsafe.Add(a, uint32(be)))
	if ao&510 != 200 {
		s = al
		goto c
	}
	am = base.I32_wrap_i64(int64(uint64(ao) >> 9))
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	bg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(am-bf))), base.Ui32(int32(1))))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	s = bh
c:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	m.G0 = c + 32
	m.StepsLeft = b
	return s
a:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	if I == H {
		u = H
		goto f
	}
	J = 0
	at = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if at == J {
		u = J
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if au&128 != 0 {
		goto x
	}
	K = 1
y:
	u = K
f:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	L = Fn5881(m, l0, aq, av, aw, i, ax)
	a = m.M
	b = m.StepsLeft
	N = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	if L != 0 {
		goto z
	}
	R = O
	S = N
	q = n
A:
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	m.G0 = f + 16
	goto r
n:
	i = 2
	j = d
	goto a
e:
	i = 16
	j = G
	goto a
j:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if 16 < uint32(F) {
		G = 25
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[58]))))
	d = as
	goto k
q:
	i = 12
	j = d
	goto a
p:
	i = 8
	j = d
	goto a
m:
	i = 7
	j = d
	goto a
o:
	i = 6
	j = d
	goto a
l:
	i = 4
	j = d
	goto a
x:
	K = 2
	goto y
z:
	P = 1
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay != 0 {
		p = P
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
	if Q == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if az == 0 {
		goto g
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if aA&16 == 0 {
		p = P
		goto d
	}
g:
	if t == 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	p = aB & 1
d:
	m.StepsLeft = b - 1
	aC = Fn1633(m, l0, (j+u)&255, p, f+12, t)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = aE
	S = aD
	q = aC
	goto A
B:
	p = 0
	goto d
s:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	s = n
	goto c
t:
	v = V
	goto u
v:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	if x != w {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+968))
	if aT&-2 == 2 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)+112))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aU)+3668)) = uint8(ab)
	r = *(*int32)(unsafe.Add(a, uint32(x)+112))
	aV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(r)+4020)), base.Ui32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+944))
	if ac == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+940))
	ad = ac << 2
	z = ad - 4
	ae = 28
	if z&ae != ae {
		goto C
	}
	aj = y
D:
	if uint32(z) < 28 {
		goto i
	}
	e = aj
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+2316)) = uint8(k)
	aY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(aY)+2316)) = uint8(k)
	aZ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(aZ)+2316)) = uint8(k)
	a0 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(a0)+2316)) = uint8(k)
	a1 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(a1)+2316)) = uint8(k)
	a2 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(a2)+2316)) = uint8(k)
	a3 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(a3)+2316)) = uint8(k)
	a4 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(a4)+2316)) = uint8(k)
	ak = e + 32
	if ak != y+ad {
		e = ak
		goto E
	}
i:
	a5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+4020)), base.Ui32(int32(1))))
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if a6 == 99 {
		goto w
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
C:
	A = y
	af = 0 - (int32(uint32(z)>>2)+1)&7
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(aW)+2316)) = uint8(ag)
	ah = A + 4
	ai = af + ag
	if ai != 0 {
		A = ah
		af = ai
		goto F
	}
	aj = ah
	goto D
}
func Fn7262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, p, g, G, H, I, h, J, q, K, d, r, s, i, L int32
	var N, O, t, u, P, j, Q, R, S, T, U, v, V, e, W, w int32
	var x, X, Y, y, k, z, Z, A, aa, ab, ac, ad, f, B, C, l int32
	var n, D, E, o int64
	F = m.G0
	c = F - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	p = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(n == -506806140923))
	if n&-4294967296 != -498216206336 {
		goto c
	}
	g = base.I32_wrap_i64(n)
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 25520440 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if T&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	U = Fn5044(m, l0, 3865, 3867, c+12)
	a = m.M
	b = m.StepsLeft
	l = U
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return l
c:
	v = c + 12
	V = m.G0
	e = V - 32
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	w = W - 16
	E = *(*int64)(unsafe.Add(a, uint32(w)))
	if E&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	k = Fn6416(m, l0, 1, w, 25355324)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = e + 32
	l = 0
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	if l1 == 0 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(p)))
	if D&-4294967296 == -498216206336 {
		goto j
	}
k:
	t = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 405, t, 3)
	a = m.M
	b = m.StepsLeft
	j = t
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	l = j
	goto d
i:
	q = 0
	K = m.G0
	d = K - 144
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	r = d + 96
	m.StepsLeft = b - 1
	Fn1068(m, r, d+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	s = d + 48
	m.StepsLeft = b - 1
	Fn1068(m, s, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d))) = 8443332
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 144
	j = q
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 24
	u = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	P = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(i == P)) | -515396075520
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	j = 1
	goto e
j:
	i = base.I32_wrap_i64(D)
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25520368 {
		goto l
	}
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	z = Fn5683(m, l0, x, e+28)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto n
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)+28))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	if B == C {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	x = base.I32_wrap_i64(E)
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(y == 25515568)|base.B2i32(y == 25515592) != 0 {
		goto m
	}
	goto h
n:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	o = *(*int64)(unsafe.Add(a, uint32(Z-8)))
	if 18446743528248705024 <= uint64(o) {
		goto p
	}
	A = 0
q:
	switch A {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto o
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	aa = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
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
	A = base.I32_wrap_i64(int64(uint64(o)>>32)) & 15
	goto q
}
func Fn7308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, af, e, o, F, p, i, G, ag, ah, H, q, I, ai, r, J int32
	var aj, K, ak, al, L, s, N, am, O, an, ao, j, ap, d, t, aq int32
	var ar, as, at, au, av, aw, ax, ay, P, az, aA, Q, aB, aC, R, aD int32
	var aE, aF, aG, S, T, U, aH, aI, aJ, V, aK, aL, W, aM, aN, u int32
	var v, aO, f, aP, aQ, h, aR, w, X, aS, x, aT, y, Y, aU, z int32
	var Z, aa, aV, aW, A, aX, aY, aZ, c, B, C, a0, ab, ac, a1, a2 int32
	var ad, a3, a4, a5, a6, a7, a8, a9, k, ae, ba, bb, bc, bd, g, be int32
	var l, bf int32
	var n, bg, D, bh int64
	E = 0
	af = m.G0
	e = af - 48
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if o == E {
		goto c
	}
	F = 3
	if uint32(F) <= uint32(o) {
		goto e
	}
	p = o
f:
	i = E
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(G) <= uint32(i) {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	H = 0
	q = 16
	I = e + q
	ai = m.G0
	r = ai - q
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = I
	J = 1
	m.StepsLeft = b - 1
	aj = Fn6547(m, l1, J, 344, J, I)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + q
	if aj == 0 {
		g = H
		goto a
	}
	K = i + 1
	if K != p {
		i = K
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(ak) <= uint32(p) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8527788
	al = m.G0
	L = 16
	s = al - L
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e
	N = 1
	m.StepsLeft = b - 1
	am = Fn6547(m, l1, N, 344, N, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + L
	if am == 0 {
		g = H
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if O != 0 {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if aJ != 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	bd = Fn7292(m, l1, bc, l2, l0+340)
	a = m.M
	b = m.StepsLeft
	g = bd
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
h:
	be = m.G0
	l = be - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l))) = i
	m.StepsLeft = b - 1
	bf = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = bf
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = F
	goto f
i:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if an == 1 {
		goto k
	}
	j = 0
	ap = m.G0
	d = ap - 48
	m.G0 = d
	t = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	at = *(*int32)(unsafe.Add(a, uint32(as+56)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+556))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = j
	av = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	m.StepsLeft = b - 1
	aw = Fn6850(m, l1, 25520392, d+24, d+32)
	a = m.M
	b = m.StepsLeft
	if aw == j {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	ao = Fn7284(m, l1, O, l0+136, 0, l2)
	a = m.M
	b = m.StepsLeft
	g = ao
	goto a
m:
	g = T
	goto a
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+796))
	if ay != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	az = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if 2 <= az {
		goto p
	}
	S = P
	T = j
	U = t
q:
	*(*int32)(unsafe.Add(a, uint32(U))) = S
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	m.G0 = d + 48
	goto m
n:
	m.StepsLeft = b - 1
	Fn5496(m, d+28)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1 + 52
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aA
	Q = d + 40
	m.StepsLeft = b - 1
	aB = Fn5187(m, l1, Q)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto r
	}
	R = j
s:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aF
	T = R
	U = aG
	goto q
r:
	m.StepsLeft = b - 1
	aC = Fn1981(m, l1, l2, Q)
	a = m.M
	b = m.StepsLeft
	R = aC
	goto s
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if V == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+308))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32))(m, l1, V)
	a = m.M
	b = m.StepsLeft
	W = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if aM < 2 {
		g = W
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l1 + 52
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aN
	u = e + 40
	v = 0
	aO = m.G0
	f = aO - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1 + 12
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	m.StepsLeft = b - 1
	aQ = Fn6741(m, l1, u)
	a = m.M
	b = m.StepsLeft
	if aQ == v {
		A = v
		goto d
	}
	h = l1 + 1128
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if h == aR {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+1140))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aS
	x = l1 + 1104
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if x == aT {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if h == aU {
		goto y
	}
z:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = aa
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+1260))))
	if aV == aa {
		A = 1
		goto d
	}
	m.StepsLeft = b - 1
	aW = Fn5615(m, l1)
	a = m.M
	b = m.StepsLeft
	A = aW
d:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	m.G0 = f + 16
	if A != 0 {
		goto A
	}
	ae = W
B:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	g = ae
	goto a
t:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = w + 3816
	X = *(*int32)(unsafe.Add(a, uint32(w)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = X
	*(*int32)(unsafe.Add(a, uint32(X))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+3820)) = h
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	y = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = y + 3936
	Y = *(*int32)(unsafe.Add(a, uint32(y)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+3940)) = x
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = z + 3816
	Z = *(*int32)(unsafe.Add(a, uint32(z)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = Z
	*(*int32)(unsafe.Add(a, uint32(Z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+3820)) = h
	goto z
A:
	aZ = m.G0
	c = aZ - 96
	m.G0 = c
	B = 1
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(C+16)))
	if base.I32_wrap_i64(n)&B != 0 {
		k = B
		goto b
	}
	if base.B2i32(n&8 == 0) == 0 {
		goto C
	}
	ab = 32
	bg = *(*int64)(unsafe.Add(a, uint32(C+ab)))
	ac = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bg
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	D = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 60
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1 + 56
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a2
	bh = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bh
	m.StepsLeft = b - 1
	a3 = Fn5157(m, l1, c+ab, 8637704, c+40, c+16, ad)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	k = a3
b:
	m.G0 = c + 96
	ae = k
	goto B
C:
	if n&16 != 0 {
		k = B
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(C+16))) = n&4294967278 | -541165879280
	m.StepsLeft = b - 1
	a0 = Fn1950(m, l1, l2, u, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	k = a0
	goto b
}
func Fn7314(m *base.Module, l0 int32, l1 int32) {
	var d uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, au, bk, w, g, av, bl, aw, ax, h, bm, ay, az, aA, aB, x int32
	var y, z, A, B, bn, C, i, bo, D, E, aC, F, j, aD, bp, aE int32
	var aF, k, bq, aG, aH, aI, aJ, G, H, I, J, K, br, L, l, bs int32
	var N, O, bt, e, aK, aL, bu, P, n, aM, bv, aN, aO, o, bw, aP int32
	var aQ, aR, aS, Q, R, S, T, U, bx, V, p, by, W, X, f, aT int32
	var aU, bz, Y, q, aV, bA, aW, aX, r, bB, aY, aZ, a0, a1, Z, aa int32
	var ab, ac, ad, bC, ae, s, bD, af, ag, a2, a3, bE, ah, t, a4, bF int32
	var a5, a6, u, bG, a7, a8, a9, ba, ai, aj, ak, al, am, bH, an, v int32
	var bI, ao, ap, bJ, bK, aq, bL, bb, bM, bN, bc, bO, bP, bd, bQ, bR int32
	var bS, bT, ar, bU, bV, be, bW, as, bX, bf, bY, bg, bZ, b0, bh, b1 int32
	var b2, bi, b3, b4, b5, b6, at, b7, b8, bj, b9 int32
	_, _, _, _, _, _, _, _, _ = bo, bs, by, bD, bI, bU, bW, b7, b9
	c = l0 + 40
	m.StepsLeft = b - 1
	au = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto v
	}
	as = au
o:
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(bX+40))) = as
w:
	bg = 8530256
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+40)))
	m.StepsLeft = b - 1
	bh = Fn927(m, b0)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b1 < 0 {
		goto x
	}
	m.StepsLeft = b - 1
	b2 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bi = b2
y:
	b3 = *(*int32)(unsafe.Add(a, _consts[29]))
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if b5 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	b6 = Fn1018(m, bg)
	a = m.M
	b = m.StepsLeft
	at = 25925896
	m.StepsLeft = b - 1
	b7 = Fn985(m, bg, b6, 1, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, at)
	a = m.M
	b = m.StepsLeft
z:
	m.StepsLeft = b - 1
	b8 = Fn1018(m, bh)
	a = m.M
	b = m.StepsLeft
	bj = 25925896
	m.StepsLeft = b - 1
	b9 = Fn985(m, bh, b8, 1, bj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = b4
	*(*int32)(unsafe.Add(a, _consts[29])) = b3
	if base.B2i32(bi == 0) == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(bY+40))) = bf
	goto w
b:
	bb = 8530192
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM+40)))
	m.StepsLeft = b - 1
	bc = Fn927(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, _consts[28]))
	if bO < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	bP = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bd = bP
D:
	bQ = *(*int32)(unsafe.Add(a, _consts[29]))
	bR = *(*int32)(unsafe.Add(a, _consts[30]))
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bS == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	bT = Fn1018(m, bb)
	a = m.M
	b = m.StepsLeft
	ar = 25925896
	m.StepsLeft = b - 1
	bU = Fn985(m, bb, bT, 1, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ar)
	a = m.M
	b = m.StepsLeft
E:
	m.StepsLeft = b - 1
	bV = Fn1018(m, bc)
	a = m.M
	b = m.StepsLeft
	be = 25925896
	m.StepsLeft = b - 1
	bW = Fn985(m, bc, bV, 1, be)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, be)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = bR
	*(*int32)(unsafe.Add(a, _consts[29])) = bQ
	if base.B2i32(bd == 0) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(bL+40))) = aq
	goto b
d:
	m.StepsLeft = b
	return
H:
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bK+40))) = E
	goto b
v:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	av = g & 128
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = g & 15
	if aw == w {
		y = w
		z = w
		goto e
	}
	ax = m.G1
	h = ax + 52
	bm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bm != ay&1073741823 {
		D = 63
		goto f
	}
	if g&3 != 1 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if az == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az - 1
	E = 0
I:
	if E != 0 {
		goto H
	}
	switch bk {
	case 0:
		goto J
	case 1, 2:
		goto K
	case 3:
		goto L
	default:
		goto d
	}
f:
	E = D
	goto I
e:
	A = l0 + 44
M:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	bn = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(A))), base.Ui32(B), base.Ui32(y)))
	if B != bn {
		goto M
	}
	C = 0
	if base.B2i32(aw == C)|base.B2i32(av == C) == C {
		goto N
	}
O:
	i = 0
	if base.B2i32(bl == i)&base.B2i32(i <= B) != 0 {
		D = i
		goto f
	}
	bo = base.AtomicNotify(m, A, int32(0), int32(1))
	D = i
	goto f
q:
	if av != 0 {
		goto P
	}
Q:
	aA = ay << 1 & (g << 29) >> 31 & 2147483647
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aB))) = x
	if x == ax+124 {
		y = aA
		z = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x-4))) = aB
	y = aA
	z = h
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = l0 + 56
	goto Q
N:
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = 0
	goto O
L:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598418
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+332)) = base.I64_extend_i32_u(l1) | 4294967296
	bt = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+356)), uint32(bt))
	e = l0 + 164
	m.StepsLeft = b - 1
	aK = Fn1044(m, e)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		as = aK
		goto o
	}
	aL = 1
	m.StepsLeft = b - 1
	bu = Fn11036(m, l0+192, aL, aL)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		goto a
	}
	P = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = n & 128
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = n & 15
	if aN == P {
		R = P
		S = P
		goto g
	}
	aO = m.G1
	o = aO + 52
	bw = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bw != aP&1073741823 {
		W = 63
		goto h
	}
	if n&3 != 1 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aQ == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aQ - 1
	X = 0
R:
	if X != 0 {
		aq = X
		goto c
	}
	f = l0 + 244
	m.StepsLeft = b - 1
	aT = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		as = aT
		goto o
	}
	aU = 1
	m.StepsLeft = b - 1
	bz = Fn11036(m, l0+280, aU, aU)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto a
	}
	Y = 0
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = q & 128
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = q & 15
	if aW == Y {
		aa = Y
		ab = Y
		goto i
	}
	aX = m.G1
	r = aX + 52
	bB = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bB != aY&1073741823 {
		af = 63
		goto j
	}
	if q&3 != 1 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aZ == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aZ - 1
	ag = 0
S:
	if ag != 0 {
		aq = ag
		goto c
	}
	m.StepsLeft = b - 1
	a2 = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		bf = a2
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	a3 = 1
	m.StepsLeft = b - 1
	bE = Fn11036(m, l0+68, a3, a3)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto a
	}
	ah = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = t & 128
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = t & 15
	if a5 == ah {
		aj = ah
		ak = ah
		goto k
	}
	a6 = m.G1
	u = a6 + 52
	bG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bG != a7&1073741823 {
		ao = 63
		goto l
	}
	if t&3 != 1 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a8 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8 - 1
	ap = 0
T:
	if ap == 0 {
		goto d
	}
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bJ+40))) = ap
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+332)) = base.I64_extend_i32_u(l1) | 4294967296
	m.StepsLeft = b - 1
	aC = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		bf = aC
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	F = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = j & 128
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = j & 15
	if aE == F {
		H = F
		I = F
		goto m
	}
	aF = m.G1
	k = aF + 52
	bq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bq != aG&1073741823 {
		N = 63
		goto n
	}
	if j&3 != 1 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aH == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH - 1
	O = 0
U:
	if O != 0 {
		aq = O
		goto c
	}
	m.StepsLeft = b - 1
	Fn5423(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
n:
	O = N
	goto U
m:
	J = l0 + 44
V:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	br = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(J))), base.Ui32(K), base.Ui32(H)))
	if K != br {
		goto V
	}
	L = 0
	if base.B2i32(aE == L)|base.B2i32(aD == L) == L {
		goto W
	}
X:
	l = 0
	if base.B2i32(bp == l)&base.B2i32(l <= K) != 0 {
		N = l
		goto n
	}
	bs = base.AtomicNotify(m, J, int32(0), int32(1))
	N = l
	goto n
u:
	if aD != 0 {
		goto Y
	}
Z:
	aI = aG << 1 & (j << 29) >> 31 & 2147483647
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = G
	if G == aF+124 {
		H = aI
		I = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G-4))) = aJ
	H = aI
	I = k
	goto m
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = l0 + 56
	goto Z
W:
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = 0
	goto X
h:
	X = W
	goto R
g:
	T = l0 + 168
aa:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	bx = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(T))), base.Ui32(U), base.Ui32(R)))
	if U != bx {
		goto aa
	}
	V = 0
	if base.B2i32(aN == V)|base.B2i32(aM == V) == V {
		goto ab
	}
ac:
	p = 0
	if base.B2i32(bv == p)&base.B2i32(p <= U) != 0 {
		W = p
		goto h
	}
	by = base.AtomicNotify(m, T, int32(0), int32(1))
	W = p
	goto h
r:
	if aM != 0 {
		goto ad
	}
ae:
	aR = aP << 1 & (n << 29) >> 31 & 2147483647
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aS))) = Q
	if Q == aO+124 {
		R = aR
		S = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Q-4))) = aS
	R = aR
	S = o
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = l0 + 180
	goto ae
ab:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = 0
	goto ac
j:
	ag = af
	goto S
i:
	ac = l0 + 248
af:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	bC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ac))), base.Ui32(ad), base.Ui32(aa)))
	if ad != bC {
		goto af
	}
	ae = 0
	if base.B2i32(aW == ae)|base.B2i32(aV == ae) == ae {
		goto ag
	}
ah:
	s = 0
	if base.B2i32(bA == s)&base.B2i32(s <= ad) != 0 {
		af = s
		goto j
	}
	bD = base.AtomicNotify(m, ac, int32(0), int32(1))
	af = s
	goto j
s:
	if aV != 0 {
		goto ai
	}
aj:
	a0 = aY << 1 & (q << 29) >> 31 & 2147483647
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z
	if Z == aX+124 {
		aa = a0
		ab = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Z-4))) = a1
	aa = a0
	ab = r
	goto i
ai:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = l0 + 260
	goto aj
ag:
	*(*int32)(unsafe.Add(a, uint32(ab)+80)) = 0
	goto ah
l:
	ap = ao
	goto T
k:
	al = l0 + 44
ak:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	bH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(al))), base.Ui32(am), base.Ui32(aj)))
	if am != bH {
		goto ak
	}
	an = 0
	if base.B2i32(a5 == an)|base.B2i32(a4 == an) == an {
		goto al
	}
am:
	v = 0
	if base.B2i32(bF == v)&base.B2i32(v <= am) != 0 {
		ao = v
		goto l
	}
	bI = base.AtomicNotify(m, al, int32(0), int32(1))
	ao = v
	goto l
t:
	if a4 != 0 {
		goto an
	}
ao:
	a9 = a7 << 1 & (t << 29) >> 31 & 2147483647
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ai
	if ai == a6+124 {
		aj = a9
		ak = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ai-4))) = ba
	aj = a9
	ak = u
	goto k
an:
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = l0 + 56
	goto ao
al:
	*(*int32)(unsafe.Add(a, uint32(ak)+80)) = 0
	goto am
C:
	bd = 0
	goto D
F:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto G
x:
	bi = 0
	goto y
A:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn7470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, h, i, r, j, e, f, k, l, s, t, u, v, n, w int32
	var o, x, y, g, z, A, p, B, C, q int32
	var D, E int64
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	h = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = base.B2i32(D == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(i)
	if i == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = d + -24
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	k = d + -16
	l = *(*int32)(unsafe.Add(a, uint32(h+l1<<3)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l != s {
		goto d
	}
a:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	w = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	m.StepsLeft = c - 1
	o = Fn6851(m, l0, 25524992, k, d+-52)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -36
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	if o == n {
		g = e
		goto b
	}
	m.StepsLeft = c - 1
	y = Fn7471(m, l0, d+-28, d+-12)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		g = e
		goto b
	}
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = E | -498216206336
	g = 1
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	p = g
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	q = p
f:
	m.G0 = b - -64
	m.StepsLeft = c
	return q
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8430212
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b, 1)
	a = m.M
	c = m.StepsLeft
	q = 0
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	m.StepsLeft = c - 1
	t = Fn6852(m, l0, d+-44, 52, k)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if t == 0 {
		p = e
		goto e
	}
	goto a
	goto a
}
func Fn7498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, u, c, K, L, n, N, d, O, P, Q, R, S, T, U, V int32
	var v, W, w, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, f int32
	var o, x, l, y, p, aj, e, ak, al, am, an, ao, ap, aq, ar, z int32
	var as, A, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, g, aF int32
	var q, r, aG, aH, aI, B, C, D, aJ, aK, E, F, G, aL, aM int32
	var aN, H, s, aO, h, j, I, t, aP, i, k int64
	J = m.G0
	u = 48
	c = J - u
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(K+u)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(aN)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	if l1 != 0 {
		goto e
	}
	n = 8637704
f:
	H = *(*int64)(unsafe.Add(a, uint32(n)))
	if H&-4294967296 == -489626271744 {
		goto g
	}
	N = m.G0
	d = N - 16
	m.G0 = d
	s = *(*int64)(unsafe.Add(a, uint32(n)))
	if s&-4294967296 == -498216206336 {
		goto h
	}
	h = s
i:
	j = h & -4294967296
	if j != -541165879296 {
		goto j
	}
	m.StepsLeft = b - 1
	S = Fn1778(m, l0, base.I32_wrap_i64(h), 0)
	a = m.M
	b = m.StepsLeft
	f = S
a:
	m.G0 = d + 16
	o = f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	x = 24
	l = l0 + x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	if o == 0 {
		goto l
	}
	if uint32(l1) <= 1 {
		goto m
	}
	p = l2 + 24
n:
	I = *(*int64)(unsafe.Add(a, uint32(p)))
	if I&-4294967296 == -489626271744 {
		goto o
	}
	aj = m.G0
	e = aj - 16
	m.G0 = e
	t = *(*int64)(unsafe.Add(a, uint32(p)))
	if t&-4294967296 == -498216206336 {
		goto p
	}
	i = t
q:
	k = i & -4294967296
	if k != -541165879296 {
		goto r
	}
	m.StepsLeft = b - 1
	ao = Fn1778(m, l0, base.I32_wrap_i64(i), 0)
	a = m.M
	b = m.StepsLeft
	g = ao
b:
	m.G0 = e + 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = g
	r = aF
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l))) = c + 12
	if q == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aG = Fn7444(m, l0, c+44, c+32, c+20, l2)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = aG
	C = aH
	D = aI
u:
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = B
	F = aJ
	G = aK
v:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	m.G0 = c + 48
	m.StepsLeft = b
	return E
e:
	n = l2 + 16
	goto f
g:
	o = base.I32_wrap_i64(H)
	goto k
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+1300))
	f = ai
	goto a
x:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	f = 0
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	m.StepsLeft = b - 1
	P = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto x
	}
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	h = aO
	goto i
y:
	if uint64(h) <= 18446743528248705023 {
		goto z
	}
	if j <= -493921239041 {
		goto A
	}
	if j != -493921239040 {
		goto B
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	m.StepsLeft = b - 1
	Y = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	f = Y
	goto a
j:
	if j != -489626271744 {
		goto y
	}
	f = base.I32_wrap_i64(h)
	goto a
z:
	m.StepsLeft = b - 1
	T = Fn1790(m, l0, base.F64_reinterpret_i64(h), 10)
	a = m.M
	b = m.StepsLeft
	f = T
	goto a
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+2112))
	f = ad
	goto a
A:
	if j == -532575944704 {
		goto w
	}
	if j != -515396075520 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	if base.I32_wrap_i64(h) != 0 {
		goto C
	}
	v = 544
D:
	W = *(*int32)(unsafe.Add(a, uint32(V+v)))
	f = W
	goto a
C:
	v = 1876
	goto D
B:
	if j != -485331304448 {
		goto c
	}
	w = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, w)
	a = m.M
	b = m.StepsLeft
	f = w
	goto a
l:
	E = 0
	F = l
	G = y
	goto v
m:
	p = 8637704
	goto n
o:
	q = base.I32_wrap_i64(I)
	r = c + 24
	goto s
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[2])))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+1300))
	g = aE
	goto b
F:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	g = 0
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ak
	m.StepsLeft = b - 1
	al = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto F
	}
	aP = *(*int64)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	i = aP
	goto q
G:
	if uint64(i) <= 18446743528248705023 {
		goto H
	}
	if k <= -493921239041 {
		goto I
	}
	if k != -493921239040 {
		goto J
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	m.StepsLeft = b - 1
	au = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	g = au
	goto b
r:
	if k != -489626271744 {
		goto G
	}
	g = base.I32_wrap_i64(i)
	goto b
H:
	m.StepsLeft = b - 1
	ap = Fn1790(m, l0, base.F64_reinterpret_i64(i), 10)
	a = m.M
	b = m.StepsLeft
	g = ap
	goto b
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+2112))
	g = az
	goto b
I:
	if k == -532575944704 {
		goto E
	}
	if k != -515396075520 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	if base.I32_wrap_i64(i) != 0 {
		goto K
	}
	z = 544
L:
	as = *(*int32)(unsafe.Add(a, uint32(ar+z)))
	g = as
	goto b
K:
	z = 1876
	goto L
J:
	if k != -485331304448 {
		goto d
	}
	A = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, A)
	a = m.M
	b = m.StepsLeft
	g = A
	goto b
t:
	B = 0
	C = l
	D = r
	goto u
}
func Fn7573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, V, W, z, o, f, X, Y, Z, A, B, aa, ab, ac, ad, i int32
	var d, p, C, ae, D, af, q, e, g, c, r, s, ag, E, F, j int32
	var k, G, H, I, J, K, L, t, N, O, h, u, l, ah, P, ai int32
	var Q, aj, ak, v, w, R, x, y, S, al, T, U int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if V&4 != 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if W == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return 1
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 103079215104
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 | z
	o = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	f = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if f != 0 {
		goto f
	}
	i = o
	d = n
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p&1024 != 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p&64 != 0 {
		goto i
	}
	q = af
j:
	if q != 0 {
		goto k
	}
	e = 2
l:
	if i != 0 {
		goto m
	}
	g = 1
n:
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(c) <= 15 {
		goto o
	}
	if uint32(c) <= uint32(c) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 25 <= uint32(f) {
		goto q
	}
	A = o
	B = 0
r:
	if f != 0 {
		goto s
	}
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa + f
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if ab == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = ad
	d = ac
	goto g
q:
	m.StepsLeft = b - 1
	X = Fn11124(m, l0+8, f, 32)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		A = Z
		B = Y
		goto r
	}
	m.StepsLeft = b
	return 0
s:
	base.MemoryFill(m, A+B, int32(0), f)
	goto t
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C != 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return 1
u:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p&64 != 0 {
		goto w
	}
	D = ae
x:
	base.MemoryCopy(m, i, D, C)
	goto v
w:
	D = d + 8
	goto x
i:
	q = d + 8
	goto j
k:
	e = q
	goto l
m:
	g = i
	goto n
a:
	m.StepsLeft = b
	return 1
o:
	if c == 0 {
		goto a
	}
	r = e
	s = g
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ag)
	E = r + 2
	if uint32(E) < uint32(e+c<<1) {
		r = E
		s = s + 1
		goto y
	}
	goto a
p:
	F = int32(uint32(c) >> 5)
	if F != 0 {
		goto z
	}
A:
	if c&16 != 0 {
		goto B
	}
C:
	L = c & 15
	if L == 0 {
		goto b
	}
	t = c & 1073741808
	N = c & 3
	O = 0
	if 4 <= uint32(L) {
		goto D
	}
	w = O
E:
	R = 1
	x = e + (c<<(uint(R)%32)&2147483616 + w<<(uint(R)%32))
	y = g + (w + t)
	S = N
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(al)
	T = 1
	U = S - T
	if U != 0 {
		x = x + 2
		y = y + T
		S = U
		goto F
	}
b:
	goto a
z:
	j = e
	k = g
	G = F
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, j, k)
	a = m.M
	b = m.StepsLeft
	H = 32
	m.StepsLeft = b - 1
	Fn321(m, j+H, k+16)
	a = m.M
	b = m.StepsLeft
	I = G - 1
	if I != 0 {
		j = j - -64
		k = k + H
		G = I
		goto G
	}
	goto A
B:
	J = 4
	K = int32(uint32(c)>>(uint(J)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, e+K<<5, g+K<<(uint(J)%32))
	a = m.M
	b = m.StepsLeft
	goto C
D:
	h = e + t<<1
	u = O
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = u + (g + t)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ah)
	P = 2
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+P))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(ai)
	Q = 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h+Q))))
	*(*uint8)(unsafe.Add(a, uint32(l+P))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(ak)
	v = u + Q
	if c&12 != v {
		h = h + 8
		u = v
		goto H
	}
	if N == 0 {
		goto b
	}
	w = v
	goto E
}
func Fn7597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, J, d, K, w, x, h, L, l, y, N, g, i, O, n, P int32
	var Q, R, S, T, U, V, W, X, z, Y, A, Z, o, p, q, r int32
	var B, aa, ab, C, c, j, e, D, s, f, E, ac, ad, F, t, u int32
	var v, G, ae, af, ag, ah, ai, H, aj int32
	var I int64
	k = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	d = Fn1181(m, l0, J, k, k)
	a = m.M
	b = m.StepsLeft
	if d == k {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = K - 16
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) < uint32(x) {
		goto f
	}
	A = w
g:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto d
	}
	o = 0
	p = o
	q = o
	r = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(B-16)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ab+p)))
	*(*int64)(unsafe.Add(a, uint32(B+q))) = base.I64_extend_i32_u(C) | -489626271744
	c = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if c != 0 {
		goto i
	}
j:
	H = r + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(H) < uint32(aj) {
		p = p + 4
		q = q + 8
		r = H
		goto h
	}
d:
	m.StepsLeft = b
	return d
f:
	L = m.G1
	l = h << 3
	y = x - h
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int64)(unsafe.Add(a, uint32(N+l)))
	if uint64(I) < 18446743571198377984 {
		goto a
	}
	g = base.I32_wrap_i64(I)
	i = g & -1048576
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if P == 0 {
		goto a
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(Q)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if R == 1 {
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, V, g, X)
	a = m.M
	b = m.StepsLeft
a:
	z = y - 1
	if z != 0 {
		l = l + 8
		y = z
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = Y - 16
	goto g
l:
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+68))
	U = *(*int32)(unsafe.Add(a, uint32(L+172)))
	if T != U {
		goto a
	}
	goto m
i:
	j = 1
	e = r + int32(uint32(aa)>>21)
	D = *(*int32)(unsafe.Add(a, uint32(c)+188))
	s = d | j
	if D != s {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(f) {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+196))
	F = ad + f
	if uint32(F) < uint32(e) {
		goto b
	}
	t = e + j
	u = F
o:
	if uint32(e) < uint32(f) {
		goto p
	}
	v = f
q:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = v
	if uint32(t) < uint32(u) {
		goto r
	}
	G = t
s:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = G - v
t:
	goto j
b:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ae != 1 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if af != 0 {
		goto c
	}
	if D != 0 {
		goto u
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = s
	ah = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(ah) < uint32(ai) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
c:
	goto t
n:
	E = e + j
	if uint32(E) < uint32(f) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+196))
	t = E
	u = ac + f
	goto o
p:
	v = e
	goto q
r:
	G = u
	goto s
v:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	ag = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto v
	}
	goto e
	goto e
}
func Fn7678(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l int64
	var g, h, n, o, E, p, F, G, H, I, q, J, r, K, L, N int32
	var e, O, c, P, s, t, Q, u, v, R, w, S, x, y, i, T int32
	var U, j, f, V, z, d, W, A, X, Y, Z, B, aa, C, ab, D int32
	var ac, ad int32
	_, _, _, _, _, _, _ = G, H, L, N, X, ac, ad
	k = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	g = base.I32_wrap_i64(k)
	if k&-4294967296 != -523986010112 {
		h = g
	} else {
		h = 0
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	if l&-4294967296 == -523986010112 {
	} else {
		n = base.I32_wrap_i64(l)
		if n == 0 {
		} else {
			o = l1 & -1048576
			E = *(*int32)(unsafe.Add(a, uint32(o)))
			if E == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(o)+32))
				F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if F == 5 {
					G = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+56)), base.Ui32(int32(972))))
				} else {
				}
				H = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+48)), base.Ui32(int32(972))))
			} else {
			}
			m.StepsLeft = b - 1
			I = Fn2210(m, n)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, I)
			a = m.M
			b = m.StepsLeft
		}
	}
	if h != 0 {
		q = l1 & -1048576
		J = *(*int32)(unsafe.Add(a, uint32(q)))
		if J == 0 {
			r = *(*int32)(unsafe.Add(a, uint32(q)+32))
			K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			if K == 5 {
				L = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+56)), base.Ui32(int32(19894))))
			} else {
			}
			N = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+48)), base.Ui32(int32(19894))))
		} else {
		}
		e = *(*int32)(unsafe.Add(a, uint32(g)+4))
		if e == 0 {
		} else {
			O = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if O != 1178881536 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
				c = e + 24
				*(*int32)(unsafe.Add(a, uint32(c)+352)) = 25882208
				*(*int32)(unsafe.Add(a, uint32(c))) = 25887356
				P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+408)))
				if P == 1 {
					s = *(*int32)(unsafe.Add(a, uint32(c)+400))
					if s != 25542640 {
						m.StepsLeft = b - 1
						Fn1062(m, s)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					t = 0
					*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(t)
					*(*int32)(unsafe.Add(a, uint32(c)+400)) = t
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(c)+288)) = 25882208
				Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
				if Q == 1 {
					u = *(*int32)(unsafe.Add(a, uint32(c)+336))
					if u != 25542640 {
						m.StepsLeft = b - 1
						Fn1062(m, u)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					v = 0
					*(*uint8)(unsafe.Add(a, uint32(c)+344)) = uint8(v)
					*(*int32)(unsafe.Add(a, uint32(c)+336)) = v
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(c))) = 25879664
				R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
				if R == 0 {
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(c)+140))
					if w == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, w)
						a = m.M
						b = m.StepsLeft
					}
				}
				S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
				if S != 1 {
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(c)+8))
					if x != 25542640 {
						m.StepsLeft = b - 1
						Fn1062(m, x)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					y = *(*int32)(unsafe.Add(a, uint32(c)+88))
					if y == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, y)
						a = m.M
						b = m.StepsLeft
					}
				}
				*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25887324
				i = *(*int32)(unsafe.Add(a, uint32(e)+16))
				if i != 0 {
					T = *(*int32)(unsafe.Add(a, uint32(i)))
					U = *(*int32)(unsafe.Add(a, uint32(T)+4))
					m.StepsLeft = b - 1
					m.T0[U].(func(*base.Module, int32))(m, i)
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
			V = *(*int32)(unsafe.Add(a, uint32(f)))
			if V != 1314014720 {
			} else {
				z = f + 8
				d = *(*int32)(unsafe.Add(a, uint32(z)+520))
				if d == 0 {
				} else {
					W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1488)))
					if W == 0 {
					} else {
						A = *(*int32)(unsafe.Add(a, uint32(d)+1480))
						if A == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, A)
							a = m.M
							b = m.StepsLeft
						}
					}
					m.StepsLeft = b - 1
					X = Fn9543(m, d+1016)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(d)+952)) = 25837860
					Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+956)))
					if Y&4 == 0 {
					} else {
						Z = *(*int32)(unsafe.Add(a, uint32(d)+968))
						B = Z - 4
						aa = *(*int32)(unsafe.Add(a, uint32(B)))
						C = aa - 1
						*(*int32)(unsafe.Add(a, uint32(B))) = C
						if C != 0 {
						} else {
							ab = *(*int32)(unsafe.Add(a, uint32(d)+968))
							D = ab - 4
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
					ac = Fn9543(m, d+472)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					ad = Fn9543(m, d+8)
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
				Fn9909(m, z)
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
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn7722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bA, e, bB, k, l, ag, bC, ah, n, ai, aj, ak, q, al, am, an int32
	var ao, o, f, bD, bE, ap, h, aq, ar, r, bF, s, t, u, as, at int32
	var au, v, av, aw, ax, ay, az, bG, w, x, y, aA, aB, z, aC, aD int32
	var aE, aF, A, aG, B, C, D, aH, aI, E, aJ, aK, aL, aM, bH, F int32
	var G, H, aN, aO, aP, I, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY int32
	var J, K, L, aZ, p, g, bI, bJ, a0, i, a1, a2, N, bK, O, P int32
	var Q, a3, a4, a5, R, a6, a7, a8, a9, ba, bL, S, T, U, bb, bc int32
	var V, bd, be, bf, bg, W, bh, X, Y, Z, bi, bj, aa, bk, bl, bm int32
	var bn, bM, ab, ac, ad, bo, bp, bq, ae, br, bs, bt, bu, bv, d, bw int32
	var bx, by, bz, bN, bO, af, bP, bQ, bR, bS, j int32
	bA = m.G0
	e = bA - 16
	m.G0 = e
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bB == 0 {
		goto e
	}
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = -2
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ah = bC * -1640531527
	if uint32(ah) <= uint32(k) {
		goto f
	}
	n = ah & ag
g:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aj = int32(uint32(n) >> (uint(ai) % 32))
	ak = aj << 2
	q = *(*int32)(unsafe.Add(a, uint32(l+ak)))
	if q == 0 {
		j = k
		goto c
	}
	al = 32 - ai
	if l != 0 {
		goto h
	}
	am = 0
i:
	an = l + am<<2
	if n == q&-2 {
		goto j
	}
k:
	aV = -1
	aW = int32(int64(aV<<(uint(al)%32)) ^ int64(aV))
	aX = aW & (aj + 1)
	aY = *(*int32)(unsafe.Add(a, uint32(l+aX<<2)))
	if aY == 0 {
		j = k
		goto c
	}
	J = aY
	K = aX
	L = 2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == J&-2 {
		goto m
	}
n:
	bw = (K + L) & aW
	bx = *(*int32)(unsafe.Add(a, uint32(l+bw<<2)))
	if bx != 0 {
		J = bx
		K = bw
		L = L + 1
		goto l
	}
	j = k
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
e:
	j = 1
	goto c
f:
	n = ag
	goto g
h:
	am = int32(1) << (uint(al) % 32)
	goto i
d:
	if uint32(by) < 2 {
		j = k
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bO
	m.StepsLeft = b - 1
	af = Fn7721(m, l0, l1, e+12)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto o
	}
p:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	j = base.B2i32(af != 0)
	goto c
j:
	ao = ak + an
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	f = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != bD {
		c = 0
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if ap&64 != 0 {
		goto q
	}
	h = bE
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ap&1024 != 0 {
		goto s
	}
	A = 1
	if aq&A != 0 {
		goto t
	}
	if f == 0 {
		c = A
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = h
	G = bH
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32((H-97)&65535) < 26 {
		goto v
	}
	aN = H
w:
	aO = 65535
	aP = aN & aO
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if uint32((I-97)&aO) < 26 {
		goto x
	}
	aQ = I
y:
	aR = aQ & 65535
	aS = base.B2i32(aP == aR)
	if aR != aP {
		c = aS
		goto a
	}
	aT = 2
	aU = F + aT
	if uint32(aU) < uint32(h+f<<1) {
		F = aU
		G = G + aT
		goto u
	}
	c = aS
a:
	if c != 0 {
		by = q
		bz = ao
		goto d
	}
	goto k
q:
	h = o + 8
	goto r
s:
	ar = h + f
	r = 1
	if aq&r != 0 {
		goto z
	}
	if f == 0 {
		c = r
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = h
	x = bG
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32((y-97)&65535) < 26 {
		goto B
	}
	aA = y
C:
	aB = aA & 65535
	z = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32((z-97)&255) < 26 {
		goto D
	}
	aC = z
E:
	aD = aC & 255
	aE = base.B2i32(aB == aD)
	if aD != aB {
		c = aE
		goto a
	}
	aF = w + 1
	if uint32(aF) < uint32(ar) {
		w = aF
		x = x + 2
		goto A
	}
	c = aE
	goto a
z:
	if f == 0 {
		c = r
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = h
	t = bF
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32((u-97)&255) < 26 {
		goto G
	}
	as = u
H:
	at = 255
	au = as & at
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((v-97)&at) < 26 {
		goto I
	}
	av = v
J:
	aw = av & 255
	ax = base.B2i32(au == aw)
	if aw != au {
		c = ax
		goto a
	}
	ay = 1
	az = s + ay
	if uint32(az) < uint32(ar) {
		s = az
		t = t + ay
		goto F
	}
	c = ax
	goto a
G:
	as = u - 32
	goto H
I:
	av = v - 32
	goto J
B:
	aA = y - 32
	goto C
D:
	aC = z - 32
	goto E
t:
	if f == 0 {
		c = A
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = h
	C = aG
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if uint32((D-97)&65535) < 26 {
		goto L
	}
	aH = D
M:
	aI = aH & 65535
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32((E-97)&255) < 26 {
		goto N
	}
	aJ = E
O:
	aK = aJ & 255
	aL = base.B2i32(aI == aK)
	if aK != aI {
		c = aL
		goto a
	}
	aM = C + 1
	if uint32(aM) < uint32(aG+f) {
		B = B + 2
		C = aM
		goto K
	}
	c = aL
	goto a
L:
	aH = D - 32
	goto M
N:
	aJ = E - 32
	goto O
v:
	aN = H - 32
	goto w
x:
	aQ = I - 32
	goto y
m:
	aZ = an + K<<2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g != bI {
		d = 0
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a0&64 != 0 {
		goto P
	}
	i = bJ
Q:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if a0&1024 != 0 {
		goto R
	}
	W = 1
	if a1&W != 0 {
		goto S
	}
	if g == 0 {
		d = W
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = i
	ac = bM
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32((ad-97)&65535) < 26 {
		goto U
	}
	bo = ad
V:
	bp = 65535
	bq = bo & bp
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if uint32((ae-97)&bp) < 26 {
		goto W
	}
	br = ae
X:
	bs = br & 65535
	bt = base.B2i32(bq == bs)
	if bs != bq {
		d = bt
		goto b
	}
	bu = 2
	bv = ab + bu
	if uint32(bv) < uint32(i+g<<1) {
		ab = bv
		ac = ac + bu
		goto T
	}
	d = bt
b:
	if d != 0 {
		by = J
		bz = aZ
		goto d
	}
	goto n
P:
	i = p + 8
	goto Q
R:
	a2 = i + g
	N = 1
	if a1&N != 0 {
		goto Y
	}
	if g == 0 {
		d = N
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = i
	T = bL
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if uint32((U-97)&65535) < 26 {
		goto aa
	}
	bb = U
ab:
	bc = bb & 65535
	V = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32((V-97)&255) < 26 {
		goto ac
	}
	bd = V
ad:
	be = bd & 255
	bf = base.B2i32(bc == be)
	if be != bc {
		d = bf
		goto b
	}
	bg = S + 1
	if uint32(bg) < uint32(a2) {
		S = bg
		T = T + 2
		goto Z
	}
	d = bf
	goto b
Y:
	if g == 0 {
		d = N
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = i
	P = bK
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((Q-97)&255) < 26 {
		goto af
	}
	a3 = Q
ag:
	a4 = 255
	a5 = a3 & a4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32((R-97)&a4) < 26 {
		goto ah
	}
	a6 = R
ai:
	a7 = a6 & 255
	a8 = base.B2i32(a5 == a7)
	if a7 != a5 {
		d = a8
		goto b
	}
	a9 = 1
	ba = O + a9
	if uint32(ba) < uint32(a2) {
		O = ba
		P = P + a9
		goto ae
	}
	d = a8
	goto b
af:
	a3 = Q - 32
	goto ag
ah:
	a6 = R - 32
	goto ai
aa:
	bb = U - 32
	goto ab
ac:
	bd = V - 32
	goto ad
S:
	if g == 0 {
		d = W
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = i
	Y = bh
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if uint32((Z-97)&65535) < 26 {
		goto ak
	}
	bi = Z
al:
	bj = bi & 65535
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if uint32((aa-97)&255) < 26 {
		goto am
	}
	bk = aa
an:
	bl = bk & 255
	bm = base.B2i32(bj == bl)
	if bl != bj {
		d = bm
		goto b
	}
	bn = Y + 1
	if uint32(bn) < uint32(bh+g) {
		X = X + 2
		Y = bn
		goto aj
	}
	d = bm
	goto b
ak:
	bi = Z - 32
	goto al
am:
	bk = aa - 32
	goto an
U:
	bo = ad - 32
	goto V
W:
	br = ae - 32
	goto X
o:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn3402(m, l1, bP)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bQ
	*(*int32)(unsafe.Add(a, uint32(l4))) = af
	goto p
}
func Fn7889(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var A, b, B, c, e, C int32
	var f, g, h, i, j, k, l, n, o, p int64
	var q, r, s, t, u, v, w, x, y, z float64
	A = m.G0
	b = A - 80
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(B-8)))
	f = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if uint64(f) < 18446743528248705024 {
		q = base.F64_reinterpret_i64(f)
	} else {
		q = base.F64_convert_i32_s(base.I32_wrap_i64(f))
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = q
	g = *(*int64)(unsafe.Add(a, uint32(c+24)))
	if uint64(g) < 18446743528248705024 {
		r = base.F64_reinterpret_i64(g)
	} else {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(g))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = r
	h = *(*int64)(unsafe.Add(a, uint32(c+32)))
	if uint64(h) < 18446743528248705024 {
		s = base.F64_reinterpret_i64(h)
	} else {
		s = base.F64_convert_i32_s(base.I32_wrap_i64(h))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = s
	i = *(*int64)(unsafe.Add(a, uint32(c+40)))
	if uint64(i) < 18446743528248705024 {
		t = base.F64_reinterpret_i64(i)
	} else {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(i))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = t
	j = *(*int64)(unsafe.Add(a, uint32(c+48)))
	if uint64(j) < 18446743528248705024 {
		u = base.F64_reinterpret_i64(j)
	} else {
		u = base.F64_convert_i32_s(base.I32_wrap_i64(j))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = u
	k = *(*int64)(unsafe.Add(a, uint32(c+56)))
	if uint64(k) < 18446743528248705024 {
		v = base.F64_reinterpret_i64(k)
	} else {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(k))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = v
	l = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	if uint64(l) < 18446743528248705024 {
		w = base.F64_reinterpret_i64(l)
	} else {
		w = base.F64_convert_i32_s(base.I32_wrap_i64(l))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = w
	n = *(*int64)(unsafe.Add(a, uint32(c+72)))
	if uint64(n) < 18446743528248705024 {
		x = base.F64_reinterpret_i64(n)
	} else {
		x = base.F64_convert_i32_s(base.I32_wrap_i64(n))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = x
	o = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if uint64(o) < 18446743528248705024 {
		y = base.F64_reinterpret_i64(o)
	} else {
		y = base.F64_convert_i32_s(base.I32_wrap_i64(o))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = y
	p = *(*int64)(unsafe.Add(a, uint32(c+88)))
	if uint64(p) < 18446743528248705024 {
		z = base.F64_reinterpret_i64(p)
	} else {
		z = base.F64_convert_i32_s(base.I32_wrap_i64(p))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = z
	m.StepsLeft = d - 1
	e = Fn7893(m, l0, b, 255)
	a = m.M
	d = m.StepsLeft
	if e != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(C-16))) = base.I64_extend_i32_u(e) | -489626271744
	} else {
	}
	m.G0 = b + 80
	m.StepsLeft = d
	return base.B2i32(e != 0)
}
func Fn7947(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, g, b, x, o, y, p, z, A, q, B, C, D, r, e, h int32
	var c, s, f, t, E, F, u, i, j, k, v, G, H, I, J, K int32
	var L, N, O, P, w, Q, R int32
	var S, T, l int64
	var U float64
	n = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(x-8)))
	S = int64(*(*uint32)(unsafe.Add(a, uint32(o+24))))
	U = *(*float64)(unsafe.Add(a, uint32(o+16)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + -28
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25536236
	p = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A != 0 {
		goto d
	}
	q = 8637704
e:
	m.StepsLeft = d - 1
	B = Fn8288(m, l0, q, g+-20)
	a = m.M
	d = m.StepsLeft
	if B != 0 {
		goto f
	}
	w = n
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	m.G0 = b - -64
	m.StepsLeft = d
	return w
d:
	q = z
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + -56 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	D = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	r = g + -16
	m.StepsLeft = d - 1
	e = Fn6851(m, l0, 25542440, 8637760, r)
	a = m.M
	d = m.StepsLeft
	if e != 0 {
		goto h
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	w = base.B2i32(e != 0)
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(e+24))) = S | -541165879296
	*(*float64)(unsafe.Add(a, uint32(e+16))) = base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(U))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T | -498216206336
	h = 2
	l = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = l
	if uint64(l) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l)&-1048576)))
	if c == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if s != e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(h) < uint32(f) {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+196))
	u = F + f
	if uint32(u) < uint32(h) {
		goto b
	}
	i = 3
	j = u
k:
	if uint32(h) < uint32(f) {
		goto l
	}
	k = f
m:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = k
	if uint32(i) < uint32(j) {
		goto n
	}
	v = i
o:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = v - k
p:
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+24)))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = base.I64_extend_i32_u(L) | -539018395648
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(N-16))) = base.I64_extend_i32_u(e) | -498216206336
	goto i
q:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto p
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if G != 1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if H != 0 {
		goto a
	}
	if s != 0 {
		goto r
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	J = *(*int32)(unsafe.Add(a, uint32(c)+172))
	K = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(J) < uint32(K) {
		goto a
	}
	m.StepsLeft = d - 1
	Fn3388(m, c, 21)
	a = m.M
	d = m.StepsLeft
	goto a
j:
	t = 3
	if uint32(t) < uint32(f) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+196))
	i = t
	j = E + f
	goto k
l:
	k = h
	goto m
n:
	v = j
	goto o
r:
	m.StepsLeft = d - 1
	I = Fn1126(m, c+160, c+188)
	a = m.M
	d = m.StepsLeft
	if I == 0 {
		goto q
	}
	goto c
	goto c
}
func Fn7954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, e, f, x, y, g, h, i, j, k, l, n, o, z int32
	var A, p, B, C int32
	var q, r, s, t, u, d int64
	v = m.G0
	b = v - 80
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | 4
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	e = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	if l1 != 0 {
		f = l2 + 16
	} else {
		f = 8637704
	}
	m.StepsLeft = c - 1
	x = Fn7953(m, l0, f, 8637704, b+56)
	a = m.M
	c = m.StepsLeft
	if x != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | 4
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
		*(*int32)(unsafe.Add(a, uint32(b))) = 25536256
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
		if uint32(l1) <= 1 {
			g = 8637704
		} else {
			g = l2 + 24
		}
		m.StepsLeft = c - 1
		h = Fn7953(m, l0, g, 8637704, b+16)
		a = m.M
		c = m.StepsLeft
		if h != 0 {
			i = *(*int32)(unsafe.Add(a, uint32(b)+56))
			j = *(*int32)(unsafe.Add(a, uint32(b)+16))
			if i != j {
				if i < j {
					s = 4294967295
				} else {
					s = 1
				}
				d = s
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(b)+60))
				l = *(*int32)(unsafe.Add(a, uint32(b)+20))
				if k != l {
					if k < l {
						t = 4294967295
					} else {
						t = 1
					}
					d = t
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(b)+64))
					o = *(*int32)(unsafe.Add(a, uint32(b)+24))
					if n == o {
						d = 0
					} else {
						if n < o {
							u = 4294967295
						} else {
							u = 1
						}
						d = u
					}
				}
			}
			*(*int64)(unsafe.Add(a, uint32(l2))) = d | -541165879296
		} else {
		}
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(z))) = A
		p = h
	} else {
		p = 0
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	m.G0 = b + 80
	m.StepsLeft = c
	return p
}
func Fn7981(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, J, b, K, f, L, N, o, O, p, P, q, r, Q, R, S int32
	var s, T, j, k, t, U, c, V, l, u, v, n, w, x, W, X int32
	var y, z, Y, Z, aa, ab, g, ac, A, B, ad, C, ae, af, ag, e int32
	var ah, D, E, F, ai, G, i, aj, ak int32
	var al, H, I, am int64
	h = 0
	J = m.G0
	b = J - 48
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(K-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(al)
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if N == h {
		j = h
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(o)))
	I = H & -4294967296
	if I == -523986010112 {
		j = h
		goto d
	}
	if I != -498216206336 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 16
	q = base.I32_wrap_i64(H)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	r = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if q == 0 {
		goto h
	}
	m.StepsLeft = d - 1
	Q = Fn8052(m, l0, b+24, b+28)
	a = m.M
	d = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	s = 0
	if Q == s {
		i = s
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = T
d:
	k = 0
	t = b + 40
	U = m.G0
	c = U - 144
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	l = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l & 255
	u = 12
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l >> (uint(u) % 32)
	v = 8
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = int32(uint32(l)>>(uint(v)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25954168
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(v)
	n = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 55834574849
	w = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | w
	x = c + u
	m.StepsLeft = d - 1
	Fn8295(m, x, c+132)
	a = m.M
	d = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int64)(unsafe.Add(a, uint32(W+24)))
	m.StepsLeft = d - 1
	X = Fn8299(m, x, am, j)
	a = m.M
	d = m.StepsLeft
	if X == k {
		e = k
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if y == z {
		goto i
	}
	if 1073741823 <= uint32(y-z) {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ae == 1 {
		goto k
	}
	m.StepsLeft = d - 1
	ag = Fn5138(m, c+12, C, 0)
	a = m.M
	d = m.StepsLeft
	e = ag
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+116))
	switch ah - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
b:
	m.G0 = c + 144
	if e == 0 {
		i = k
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ai-16))) = base.I64_extend_i32_u(e) | -489626271744
	i = 1
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	m.G0 = b + 48
	m.StepsLeft = d
	return i
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	i = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	m.StepsLeft = d - 1
	O = Fn6542(m, l0, o, b+44)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = d - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	d = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if p != 0 {
		goto n
	}
o:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	G = P
	goto e
n:
	m.StepsLeft = d - 1
	Fn1062(m, p)
	a = m.M
	d = m.StepsLeft
	goto o
h:
	G = r
	goto e
i:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+448))
	e = ab
	goto a
j:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+160))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = ac + A
	B = 0
	m.StepsLeft = d - 1
	Fn1069(m, g, 129, B)
	a = m.M
	d = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = ad - A
	e = B
	goto a
k:
	m.StepsLeft = d - 1
	af = Fn5137(m, c+12, C, 0)
	a = m.M
	d = m.StepsLeft
	e = af
	goto a
f:
	m.StepsLeft = d - 1
	Fn1062(m, F)
	a = m.M
	d = m.StepsLeft
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if E == n {
		goto b
	}
	F = E
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D != n {
		F = D
		goto f
	}
	goto b
	goto b
}
func Fn8037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b, i, f, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, g, I, e int32
	var J, K int32
	d = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 39
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	m.StepsLeft = c - 1
	l = Fn8165(m, b, k+788, 8452592, l2)
	a = m.M
	c = m.StepsLeft
	if l == d {
		e = d
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+40))
		o = *(*int32)(unsafe.Add(a, uint32(n)+112))
		p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
		m.StepsLeft = c - 1
		q = Fn8165(m, b, p+1100, 8522480, l2+32)
		a = m.M
		c = m.StepsLeft
		if q == 0 {
			e = d
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(b)+40))
			s = *(*int32)(unsafe.Add(a, uint32(r)+112))
			t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
			m.StepsLeft = c - 1
			u = Fn8165(m, b, t+1112, 8522593, l2+24)
			a = m.M
			c = m.StepsLeft
			if u == 0 {
				e = d
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(b)+40))
				w = *(*int32)(unsafe.Add(a, uint32(v)+112))
				x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
				m.StepsLeft = c - 1
				y = Fn8165(m, b, x+1160, 8502130, l2+8)
				a = m.M
				c = m.StepsLeft
				if y == 0 {
					e = d
				} else {
					z = *(*int32)(unsafe.Add(a, uint32(b)+40))
					A = *(*int32)(unsafe.Add(a, uint32(z)+112))
					B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
					m.StepsLeft = c - 1
					C = Fn8165(m, b, B+1224, 8522538, l2+40)
					a = m.M
					c = m.StepsLeft
					if C == 0 {
						e = d
					} else {
						D = *(*int32)(unsafe.Add(a, uint32(b)+40))
						E = *(*int32)(unsafe.Add(a, uint32(D)+112))
						F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
						m.StepsLeft = c - 1
						G = Fn8165(m, b, F+1616, 8522771, l2+16)
						a = m.M
						c = m.StepsLeft
						if G == 0 {
							e = d
						} else {
							H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
							if H != 0 {
								e = 1
							} else {
								g = 0
								I = *(*int32)(unsafe.Add(a, uint32(b)+40))
								m.StepsLeft = c - 1
								Fn11038(m, I, 758, g, 1)
								a = m.M
								c = m.StepsLeft
								e = g
							}
						}
					}
				}
			}
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	m.G0 = b + 48
	m.StepsLeft = c
	return e
}
func Fn8046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var w, l, b, x, n, y, z, o, p, i, A, B, C, D, q, r int32
	var E, F, G, H, I, J, K, L, N, O, P, c, Q, R, S, T int32
	var U, V, W, X, s, Y, t, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, e, j, h, al, am int32
	var an, u, v, k, ao, f, g int64
	w = m.G0
	l = 48
	b = w - l
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	n = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	o = b + 44
	p = b + 24
	i = b + 8
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	q = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if q != 0 {
		goto e
	}
f:
	m.StepsLeft = d - 1
	E = Fn6978(m, l0, l1, p, o, i)
	a = m.M
	d = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if E != 0 {
		goto c
	}
	h = 0
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	m.G0 = b + 48
	m.StepsLeft = d
	return h
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = u & -4294967296
	if v == -523986010112 {
		h = 1
		goto b
	}
	if v == -489626271744 {
		goto g
	}
	P = m.G0
	c = P - 16
	m.G0 = c
	k = *(*int64)(unsafe.Add(a, uint32(i)))
	if k&-4294967296 == -498216206336 {
		goto h
	}
	f = k
i:
	g = f & -4294967296
	if g != -541165879296 {
		goto j
	}
	m.StepsLeft = d - 1
	U = Fn1778(m, l0, base.I32_wrap_i64(f), 0)
	a = m.M
	d = m.StepsLeft
	e = U
a:
	m.G0 = c + 16
	j = e
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	h = base.B2i32(j != 0)
	goto b
l:
	m.StepsLeft = d - 1
	J = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, p, o, i)
	a = m.M
	d = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if J != 0 {
		goto c
	}
	h = 0
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r != 0 {
		goto l
	}
	goto f
g:
	j = base.I32_wrap_i64(u)
	goto k
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+1300))
	e = ak
	goto a
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	e = 0
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	m.StepsLeft = d - 1
	R = Fn6869(m, l0, 3, c+8)
	a = m.M
	d = m.StepsLeft
	if R == 0 {
		goto n
	}
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	f = ao
	goto i
o:
	if uint64(f) <= 18446743528248705023 {
		goto p
	}
	if g <= -493921239041 {
		goto q
	}
	if g != -493921239040 {
		goto r
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	m.StepsLeft = d - 1
	aa = Fn5390(m, l0, c+8, 10)
	a = m.M
	d = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	e = aa
	goto a
j:
	if g != -489626271744 {
		goto o
	}
	e = base.I32_wrap_i64(f)
	goto a
p:
	m.StepsLeft = d - 1
	V = Fn1790(m, l0, base.F64_reinterpret_i64(f), 10)
	a = m.M
	d = m.StepsLeft
	e = V
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+2112))
	e = af
	goto a
q:
	if g == -532575944704 {
		goto m
	}
	if g != -515396075520 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	if base.I32_wrap_i64(f) != 0 {
		goto s
	}
	s = 544
t:
	Y = *(*int32)(unsafe.Add(a, uint32(X+s)))
	e = Y
	goto a
s:
	s = 1876
	goto t
r:
	if g != -485331304448 {
		goto d
	}
	t = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 634, t)
	a = m.M
	d = m.StepsLeft
	e = t
	goto a
}
func Fn8154(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, s, b, t, d, u, v, h, w, i, x, j, k, y, z, A int32
	var l, B, g, n, o, C, p, f, D, E int32
	var F, q, r int64
	e = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int64)(unsafe.Add(a, uint32(t-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(F)
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == e {
		g = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(h)))
	r = q & -4294967296
	if r == -523986010112 {
		g = e
		goto b
	}
	if r != -498216206336 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 16
	j = base.I32_wrap_i64(q)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if j == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	y = Fn8052(m, l0, b+24, b+28)
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	l = 0
	if y == l {
		f = l
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = B
b:
	n = 0
	m.StepsLeft = c - 1
	o = Fn8303(m, l0, b+40, g)
	a = m.M
	c = m.StepsLeft
	if o == n {
		f = n
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(C-16))) = base.I64_extend_i32_u(o) | -489626271744
	f = 1
a:
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	m.G0 = b + 48
	m.StepsLeft = c
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	f = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	m.StepsLeft = c - 1
	w = Fn6542(m, l0, h, b+44)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if i != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	p = x
	goto c
f:
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
	goto g
e:
	p = k
	goto c
}
func Fn8206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, e, f, x, y, g, h, i, j, k, l, n, o, z int32
	var A, p, B, C int32
	var q, r, s, t, u, d int64
	v = m.G0
	b = v - 80
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | 4
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25536156
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	e = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	if l1 != 0 {
		f = l2 + 16
	} else {
		f = 8637704
	}
	m.StepsLeft = c - 1
	x = Fn8205(m, l0, f, 8637704, b+56)
	a = m.M
	c = m.StepsLeft
	if x != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | 4
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
		*(*int32)(unsafe.Add(a, uint32(b))) = 25536156
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
		if uint32(l1) <= 1 {
			g = 8637704
		} else {
			g = l2 + 24
		}
		m.StepsLeft = c - 1
		h = Fn8205(m, l0, g, 8637704, b+16)
		a = m.M
		c = m.StepsLeft
		if h != 0 {
			i = *(*int32)(unsafe.Add(a, uint32(b)+56))
			j = *(*int32)(unsafe.Add(a, uint32(b)+16))
			if i != j {
				if i < j {
					s = 4294967295
				} else {
					s = 1
				}
				d = s
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(b)+60))
				l = *(*int32)(unsafe.Add(a, uint32(b)+20))
				if k != l {
					if k < l {
						t = 4294967295
					} else {
						t = 1
					}
					d = t
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(b)+64))
					o = *(*int32)(unsafe.Add(a, uint32(b)+24))
					if n == o {
						d = 0
					} else {
						if n < o {
							u = 4294967295
						} else {
							u = 1
						}
						d = u
					}
				}
			}
			*(*int64)(unsafe.Add(a, uint32(l2))) = d | -541165879296
		} else {
		}
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(z))) = A
		p = h
	} else {
		p = 0
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	m.G0 = b + 80
	m.StepsLeft = c
	return p
}
func Fn8223(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, s, b, t, d, u, v, h, w, i, x, j, k, y, z, A int32
	var l, B, g, n, o, C, p, f, D, E int32
	var F, q, r int64
	e = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int64)(unsafe.Add(a, uint32(t-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(F)
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == e {
		g = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(h)))
	r = q & -4294967296
	if r == -523986010112 {
		g = e
		goto b
	}
	if r != -498216206336 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 16
	j = base.I32_wrap_i64(q)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if j == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	y = Fn8052(m, l0, b+24, b+28)
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	l = 0
	if y == l {
		f = l
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = B
b:
	n = 0
	m.StepsLeft = c - 1
	o = Fn8304(m, l0, b+40, g)
	a = m.M
	c = m.StepsLeft
	if o == n {
		f = n
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(C-16))) = base.I64_extend_i32_u(o) | -489626271744
	f = 1
a:
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	m.G0 = b + 48
	m.StepsLeft = c
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	f = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	m.StepsLeft = c - 1
	w = Fn6542(m, l0, h, b+44)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if i != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	p = x
	goto c
f:
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
	goto g
e:
	p = k
	goto c
}
func Fn8252(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var n, g int64
	var o, h, t, c, p, q, d, r, u, s, e, i, j, v, w, x int32
	var y, z, k, f, B, A, l int32
	n = 0
	o = 782
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = h + 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(c) < uint32(t) {
		l = o
		g = n
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = h
	d = t
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(q) {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p+q<<1))))
	if base.B2i32(base.B2i32(uint32((r&65503-65)&65535) < 26)|base.B2i32(r == 95) == 0)&base.B2i32(r != 46) != 0 {
		l = o
		g = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	u = d + 1
	if uint32(u) <= uint32(c) {
		goto f
	}
	y = u
	z = d
g:
	k = y
	f = z
h:
	if uint32(c) < uint32(k) {
		goto d
	}
	if uint32(c) <= uint32(f) {
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(p+f<<1))))
	if B != 47 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	A = f + 2
	if uint32(A) <= uint32(c) {
		q = k
		d = A
		goto e
	}
	l = o
	g = n
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = 0
	g = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(f-h)<<32
	goto a
f:
	s = p + d<<1
	e = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(c) {
		goto k
	}
	goto b
l:
	y = e + 2
	z = i
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	x = 2
	if uint32(e+x) <= uint32(c) {
		s = s + x
		e = i
		goto j
	}
	goto l
m:
	if j == 95 {
		goto c
	}
	k = i
	f = e
	goto h
k:
	i = e + 1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	v = 65535
	if base.B2i32(uint32((j-48)&v) < 10)|base.B2i32(uint32((j&65503-65)&v) < 26) != 0 {
		goto c
	}
	w = j - 43
	if base.B2i32(3 < uint32(w))|base.B2i32(w == 1) != 0 {
		goto m
	}
	goto c
d:
	goto i
}
func Fn8329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, b, u, k, v, l, n, o, d, f, w, x, p, g, y, z int32
	var A, e, B, C, h, i, j, q int32
	var r, s int64
	t = m.G0
	b = t - 48
	m.G0 = b
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = r & -4294967296
	if s == -523986010112 {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l2))) = 12884901888
		q = 1
	} else {
		if s != -498216206336 {
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
			m.StepsLeft = c - 1
			u = Fn6542(m, l0, l1, b+36)
			a = m.M
			c = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8477868
			*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
			m.StepsLeft = c - 1
			Fn11038(m, l0, 56, b, 2)
			a = m.M
			c = m.StepsLeft
			k = *(*int32)(unsafe.Add(a, uint32(b)+36))
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
			if k != 0 {
				m.StepsLeft = c - 1
				Fn1062(m, k)
				a = m.M
				c = m.StepsLeft
			} else {
			}
			v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
			h = v
			i = 0
			j = l0 + 12
		} else {
			l = l0 + 12
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
			n = base.I32_wrap_i64(r)
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
			o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
			if n == 0 {
				h = o
				i = 0
				j = l
			} else {
				d = 0
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
				f = b + 44
				m.StepsLeft = c - 1
				w = Fn8055(m, l0, f, b+32)
				a = m.M
				c = m.StepsLeft
				if w == d {
					e = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = 3
					m.StepsLeft = c - 1
					x = Fn8056(m, l0, f, b+28)
					a = m.M
					c = m.StepsLeft
					if x == 0 {
						e = d
					} else {
						p = 0
						*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
						m.StepsLeft = c - 1
						g = Fn8036(m, l0, f, b+24)
						a = m.M
						c = m.StepsLeft
						if g == p {
							e = g
						} else {
							y = *(*int32)(unsafe.Add(a, uint32(b)+24))
							*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
							z = *(*int32)(unsafe.Add(a, uint32(b)+28))
							*(*int32)(unsafe.Add(a, uint32(l2)+4)) = z
							A = *(*int32)(unsafe.Add(a, uint32(b)+32))
							*(*int32)(unsafe.Add(a, uint32(l2))) = A
							e = g
						}
					}
				}
				B = *(*int32)(unsafe.Add(a, uint32(b)+36))
				C = *(*int32)(unsafe.Add(a, uint32(b)+40))
				h = C
				i = e
				j = B
			}
		}
		*(*int32)(unsafe.Add(a, uint32(j))) = h
		q = i
	}
	m.G0 = b + 48
	m.StepsLeft = c
	return q
}
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, f, x, y, z, l, g, n, A, B, C, D, E, F, G int32
	var H, I, J, K, d, L, o, p, N, O, q, h, r, P, s, Q int32
	var R, S, T, e, t, u, i int32
	var j, U, V, W, v, k int64
	var X float64
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 25542440 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if I&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	J = Fn5044(m, l0, 4600, 4612, b)
	a = m.M
	c = m.StepsLeft
	i = J
d:
	m.G0 = b + 80
	m.StepsLeft = c
	return i
c:
	K = m.G0
	d = K - 32
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	o = L - 16
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	if v&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	h = Fn6416(m, l0, 1, o, 25355324)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	U = int64(*(*int8)(unsafe.Add(a, uint32(f+40))))
	l = 16
	X = *(*float64)(unsafe.Add(a, uint32(f+l)))
	g = 24
	V = *(*int64)(unsafe.Add(a, uint32(f+g)))
	n = *(*int32)(unsafe.Add(a, uint32(f+32)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + g | 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(V)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_trunc_sat_f64_s(X)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U&4294967295 | -541165879296
	W = *(*int64)(unsafe.Add(a, uint32(n+l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + g
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(W)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	m.StepsLeft = c - 1
	C = Fn7462(m, l0, b, 0, b+20)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	i = C
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	r = Fn5683(m, l0, p, d+28)
	a = m.M
	c = m.StepsLeft
	if r != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(d)+28))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	if t == u {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
	goto b
f:
	p = base.I32_wrap_i64(v)
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	if base.B2i32(q == 25515568)|base.B2i32(q == 25515592) != 0 {
		goto h
	}
	goto g
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(P-8)))
	if 18446743528248705024 <= uint64(k) {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto j
o:
	e = 8477382
	goto a
p:
	e = 8534366
	goto a
q:
	Q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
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
	s = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto l
}
func Fn8388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var as, b, g, at, au, av, y, z, aw, A, e, B, C, l, D, k int32
	var n, ax, o, E, p, F, G, H, I, J, K, L, N, q, ay, az int32
	var O, P, aA, aB, aC, aD, aE, aF, Q, aG, d, aH, R, S, aI, aJ int32
	var T, r, U, aK, V, aL, aM, aN, aO, f, W, X, s int32
	var t, aP, aQ, aR, Y, aS, Z, aa, ab, u, ac, ad, j, v, ae, af int64
	var ag, w, h, ah, i, ai, aj, ak, al, am, an, ao, ap, aT, aq, aU int64
	var ar, x int64
	var aV float64
	as = m.G0
	b = as - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto c
	}
	g = base.I32_wrap_i64(t)
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 25542440 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if aE&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aF = Fn5044(m, l0, 4600, 4628, b+12)
	a = m.M
	c = m.StepsLeft
	s = aF
d:
	m.G0 = b + 144
	m.StepsLeft = c
	return s
c:
	Q = b + 12
	aG = m.G0
	d = aG - 32
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aH - 16
	ar = *(*int64)(unsafe.Add(a, uint32(R)))
	if ar&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	r = Fn6416(m, l0, 1, R, 25355324)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	s = 0
	goto d
f:
	y = 40
	aP = int64(*(*int8)(unsafe.Add(a, uint32(g+y))))
	aV = *(*float64)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int64)(unsafe.Add(a, uint32(g+32)))
	z = 24
	aR = *(*int64)(unsafe.Add(a, uint32(g+z)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + z | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	Y = base.I64_trunc_sat_f64_s(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP&4294967295 | -541165879296
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	m.StepsLeft = c - 1
	A = Fn8290(m, l0, b+y, b+120)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	s = A
	goto d
i:
	e = b + 84
	B = b + 128
	Z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aa = 1000000000
	ab = base.I64_div_s(Z, aa)
	u = Z - ab*aa
	C = base.I32_wrap_i64(u)
	if u < 0 {
		goto k
	}
	l = C
l:
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	k = D + l
	if base.B2i32(l < 0) == base.B2i32(k < D) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+96)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aU | -541165879296
	goto j
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = C + 1000000000
	goto l
m:
	ac = u>>63 + ab
	ad = *(*int64)(unsafe.Add(a, uint32(B)))
	j = ad + ac
	n = base.B2i32(ac < 0) ^ base.B2i32(j < ad)
	if 1000000000 <= k {
		goto o
	}
	if n != 0 {
		goto e
	}
	ag = j
	o = k
p:
	E = 1000000
	p = base.I32_div_s(o, E)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	F = o - p*E
	G = 1000
	H = base.I32_div_s(F, G)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F - H*G
	w = 1000
	h = base.I64_extend_i32_s(p) + ag*w
	ah = base.I64_div_s(h, w)
	i = 63
	ai = 60
	aj = base.I64_rem_s((h-ah*w)>>(uint(i)%64)+ah, ai)
	I = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(aj>>(uint(i)%64))&I + base.I32_wrap_i64(aj)
	ak = 60000
	al = base.I64_div_s(h, ak)
	am = base.I64_rem_s((h-al*ak)>>(uint(i)%64)+al, ai)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(am>>(uint(i)%64))&I + base.I32_wrap_i64(am)
	an = 3600000
	ao = base.I64_div_s(h, an)
	ap = base.I64_rem_s((h-ao*an)>>(uint(i)%64)+ao, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(ap>>(uint(i)%64))&24 + base.I32_wrap_i64(ap)
	aT = base.I64_div_u_s(h+46387767571200000, int64(86400000))
	J = 3
	K = base.I32_wrap_i64(aT)<<2 | J
	L = 146097
	N = base.I32_div_u_s(K, L)
	aq = base.I64_extend_i32_u(K-N*L|J) * 2939745
	q = base.I32_wrap_i64(aq)
	ay = base.B2i32(3598247879 < uint32(q))
	*(*int32)(unsafe.Add(a, uint32(e))) = N*100 + base.I32_wrap_i64(int64(uint64(aq)>>32)) + ay - 1468000
	az = base.I32_div_u_s(q, int32(11758980))
	O = az*2141 + 132377
	if 3598247879 < uint32(q) {
		goto q
	}
	P = 1
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(O)>>16) + P
	aA = base.I32_div_u_s(O&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA + 1
	goto n
o:
	v = j + 1
	ax = base.B2i32(v < j)
	if n|ax != 0 {
		goto e
	}
	if v < j {
		goto s
	}
	ae = v
t:
	if n != 0 {
		goto u
	}
	af = ae
v:
	ag = af
	o = k - 1000000000
	goto p
s:
	ae = 0
	goto t
u:
	af = 1
	goto v
q:
	P = -11
	goto r
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	U = Fn5683(m, l0, S, d+28)
	a = m.M
	c = m.StepsLeft
	if U != 0 {
		goto x
	}
y:
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	if W == X {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	S = base.I32_wrap_i64(ar)
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(T == 25515568)|base.B2i32(T == 25515592) != 0 {
		goto w
	}
	goto h
x:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = *(*int64)(unsafe.Add(a, uint32(aK-8)))
	if 18446743528248705024 <= uint64(x) {
		goto z
	}
	V = 0
A:
	switch V {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto y
D:
	f = 8477382
	goto a
E:
	f = 8534366
	goto a
F:
	aL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = aO
	goto a
G:
	f = 8411591
	goto a
I:
	f = 8479425
	goto a
H:
	f = 8493787
	goto a
B:
	f = 8480040
	goto a
C:
	f = 8529440
	goto a
z:
	V = base.I32_wrap_i64(int64(uint64(x)>>32)) & 15
	goto A
}
func Fn8390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var as, b, g, at, au, av, y, z, aw, A, e, B, C, l, D, k int32
	var n, ax, o, E, p, F, G, H, I, J, K, L, N, q, ay, az int32
	var O, P, aA, aB, aC, aD, aE, aF, Q, aG, d, aH, R, S, aI, aJ int32
	var T, r, U, aK, V, aL, aM, aN, aO, f, W, X, s int32
	var t, aP, aQ, aR, Y, aS, Z, aa, ab, u, ac, ad, j, v, ae, af int64
	var ag, w, h, ah, i, ai, aj, ak, al, am, an, ao, ap, aT, aq, aU int64
	var ar, x int64
	var aV float64
	as = m.G0
	b = as - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto c
	}
	g = base.I32_wrap_i64(t)
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 25542440 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if aE&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aF = Fn5044(m, l0, 4600, 4629, b+12)
	a = m.M
	c = m.StepsLeft
	s = aF
d:
	m.G0 = b + 144
	m.StepsLeft = c
	return s
c:
	Q = b + 12
	aG = m.G0
	d = aG - 32
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aH - 16
	ar = *(*int64)(unsafe.Add(a, uint32(R)))
	if ar&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	r = Fn6416(m, l0, 1, R, 25355324)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	s = 0
	goto d
f:
	y = 40
	aP = int64(*(*int8)(unsafe.Add(a, uint32(g+y))))
	aV = *(*float64)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int64)(unsafe.Add(a, uint32(g+32)))
	z = 24
	aR = *(*int64)(unsafe.Add(a, uint32(g+z)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + z | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	Y = base.I64_trunc_sat_f64_s(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP&4294967295 | -541165879296
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	m.StepsLeft = c - 1
	A = Fn8290(m, l0, b+y, b+120)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	s = A
	goto d
i:
	e = b + 84
	B = b + 128
	Z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aa = 1000000000
	ab = base.I64_div_s(Z, aa)
	u = Z - ab*aa
	C = base.I32_wrap_i64(u)
	if u < 0 {
		goto k
	}
	l = C
l:
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	k = D + l
	if base.B2i32(l < 0) == base.B2i32(k < D) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+100)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aU | -541165879296
	goto j
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = C + 1000000000
	goto l
m:
	ac = u>>63 + ab
	ad = *(*int64)(unsafe.Add(a, uint32(B)))
	j = ad + ac
	n = base.B2i32(ac < 0) ^ base.B2i32(j < ad)
	if 1000000000 <= k {
		goto o
	}
	if n != 0 {
		goto e
	}
	ag = j
	o = k
p:
	E = 1000000
	p = base.I32_div_s(o, E)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	F = o - p*E
	G = 1000
	H = base.I32_div_s(F, G)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F - H*G
	w = 1000
	h = base.I64_extend_i32_s(p) + ag*w
	ah = base.I64_div_s(h, w)
	i = 63
	ai = 60
	aj = base.I64_rem_s((h-ah*w)>>(uint(i)%64)+ah, ai)
	I = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(aj>>(uint(i)%64))&I + base.I32_wrap_i64(aj)
	ak = 60000
	al = base.I64_div_s(h, ak)
	am = base.I64_rem_s((h-al*ak)>>(uint(i)%64)+al, ai)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(am>>(uint(i)%64))&I + base.I32_wrap_i64(am)
	an = 3600000
	ao = base.I64_div_s(h, an)
	ap = base.I64_rem_s((h-ao*an)>>(uint(i)%64)+ao, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(ap>>(uint(i)%64))&24 + base.I32_wrap_i64(ap)
	aT = base.I64_div_u_s(h+46387767571200000, int64(86400000))
	J = 3
	K = base.I32_wrap_i64(aT)<<2 | J
	L = 146097
	N = base.I32_div_u_s(K, L)
	aq = base.I64_extend_i32_u(K-N*L|J) * 2939745
	q = base.I32_wrap_i64(aq)
	ay = base.B2i32(3598247879 < uint32(q))
	*(*int32)(unsafe.Add(a, uint32(e))) = N*100 + base.I32_wrap_i64(int64(uint64(aq)>>32)) + ay - 1468000
	az = base.I32_div_u_s(q, int32(11758980))
	O = az*2141 + 132377
	if 3598247879 < uint32(q) {
		goto q
	}
	P = 1
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(O)>>16) + P
	aA = base.I32_div_u_s(O&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA + 1
	goto n
o:
	v = j + 1
	ax = base.B2i32(v < j)
	if n|ax != 0 {
		goto e
	}
	if v < j {
		goto s
	}
	ae = v
t:
	if n != 0 {
		goto u
	}
	af = ae
v:
	ag = af
	o = k - 1000000000
	goto p
s:
	ae = 0
	goto t
u:
	af = 1
	goto v
q:
	P = -11
	goto r
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	U = Fn5683(m, l0, S, d+28)
	a = m.M
	c = m.StepsLeft
	if U != 0 {
		goto x
	}
y:
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	if W == X {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	S = base.I32_wrap_i64(ar)
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(T == 25515568)|base.B2i32(T == 25515592) != 0 {
		goto w
	}
	goto h
x:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = *(*int64)(unsafe.Add(a, uint32(aK-8)))
	if 18446743528248705024 <= uint64(x) {
		goto z
	}
	V = 0
A:
	switch V {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto y
D:
	f = 8477382
	goto a
E:
	f = 8534366
	goto a
F:
	aL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = aO
	goto a
G:
	f = 8411591
	goto a
I:
	f = 8479425
	goto a
H:
	f = 8493787
	goto a
B:
	f = 8480040
	goto a
C:
	f = 8529440
	goto a
z:
	V = base.I32_wrap_i64(int64(uint64(x)>>32)) & 15
	goto A
}
func Fn8392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var as, b, g, at, au, av, y, z, aw, A, e, B, C, l, D, k int32
	var n, ax, o, E, p, F, G, H, I, J, K, L, N, q, ay, az int32
	var O, P, aA, aB, aC, aD, aE, aF, Q, aG, d, aH, R, S, aI, aJ int32
	var T, r, U, aK, V, aL, aM, aN, aO, f, W, X, s int32
	var t, aP, aQ, aR, Y, aS, Z, aa, ab, u, ac, ad, j, v, ae, af int64
	var ag, w, h, ah, i, ai, aj, ak, al, am, an, ao, ap, aT, aq, aU int64
	var ar, x int64
	var aV float64
	as = m.G0
	b = as - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto c
	}
	g = base.I32_wrap_i64(t)
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 25542440 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if aE&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aF = Fn5044(m, l0, 4600, 4630, b+12)
	a = m.M
	c = m.StepsLeft
	s = aF
d:
	m.G0 = b + 144
	m.StepsLeft = c
	return s
c:
	Q = b + 12
	aG = m.G0
	d = aG - 32
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aH - 16
	ar = *(*int64)(unsafe.Add(a, uint32(R)))
	if ar&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	r = Fn6416(m, l0, 1, R, 25355324)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	s = 0
	goto d
f:
	y = 40
	aP = int64(*(*int8)(unsafe.Add(a, uint32(g+y))))
	aV = *(*float64)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int64)(unsafe.Add(a, uint32(g+32)))
	z = 24
	aR = *(*int64)(unsafe.Add(a, uint32(g+z)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + z | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	Y = base.I64_trunc_sat_f64_s(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP&4294967295 | -541165879296
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	m.StepsLeft = c - 1
	A = Fn8290(m, l0, b+y, b+120)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	s = A
	goto d
i:
	e = b + 84
	B = b + 128
	Z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aa = 1000000000
	ab = base.I64_div_s(Z, aa)
	u = Z - ab*aa
	C = base.I32_wrap_i64(u)
	if u < 0 {
		goto k
	}
	l = C
l:
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	k = D + l
	if base.B2i32(l < 0) == base.B2i32(k < D) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+104)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aU | -541165879296
	goto j
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = C + 1000000000
	goto l
m:
	ac = u>>63 + ab
	ad = *(*int64)(unsafe.Add(a, uint32(B)))
	j = ad + ac
	n = base.B2i32(ac < 0) ^ base.B2i32(j < ad)
	if 1000000000 <= k {
		goto o
	}
	if n != 0 {
		goto e
	}
	ag = j
	o = k
p:
	E = 1000000
	p = base.I32_div_s(o, E)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	F = o - p*E
	G = 1000
	H = base.I32_div_s(F, G)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F - H*G
	w = 1000
	h = base.I64_extend_i32_s(p) + ag*w
	ah = base.I64_div_s(h, w)
	i = 63
	ai = 60
	aj = base.I64_rem_s((h-ah*w)>>(uint(i)%64)+ah, ai)
	I = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(aj>>(uint(i)%64))&I + base.I32_wrap_i64(aj)
	ak = 60000
	al = base.I64_div_s(h, ak)
	am = base.I64_rem_s((h-al*ak)>>(uint(i)%64)+al, ai)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(am>>(uint(i)%64))&I + base.I32_wrap_i64(am)
	an = 3600000
	ao = base.I64_div_s(h, an)
	ap = base.I64_rem_s((h-ao*an)>>(uint(i)%64)+ao, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(ap>>(uint(i)%64))&24 + base.I32_wrap_i64(ap)
	aT = base.I64_div_u_s(h+46387767571200000, int64(86400000))
	J = 3
	K = base.I32_wrap_i64(aT)<<2 | J
	L = 146097
	N = base.I32_div_u_s(K, L)
	aq = base.I64_extend_i32_u(K-N*L|J) * 2939745
	q = base.I32_wrap_i64(aq)
	ay = base.B2i32(3598247879 < uint32(q))
	*(*int32)(unsafe.Add(a, uint32(e))) = N*100 + base.I32_wrap_i64(int64(uint64(aq)>>32)) + ay - 1468000
	az = base.I32_div_u_s(q, int32(11758980))
	O = az*2141 + 132377
	if 3598247879 < uint32(q) {
		goto q
	}
	P = 1
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(O)>>16) + P
	aA = base.I32_div_u_s(O&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA + 1
	goto n
o:
	v = j + 1
	ax = base.B2i32(v < j)
	if n|ax != 0 {
		goto e
	}
	if v < j {
		goto s
	}
	ae = v
t:
	if n != 0 {
		goto u
	}
	af = ae
v:
	ag = af
	o = k - 1000000000
	goto p
s:
	ae = 0
	goto t
u:
	af = 1
	goto v
q:
	P = -11
	goto r
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	U = Fn5683(m, l0, S, d+28)
	a = m.M
	c = m.StepsLeft
	if U != 0 {
		goto x
	}
y:
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	if W == X {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	S = base.I32_wrap_i64(ar)
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(T == 25515568)|base.B2i32(T == 25515592) != 0 {
		goto w
	}
	goto h
x:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = *(*int64)(unsafe.Add(a, uint32(aK-8)))
	if 18446743528248705024 <= uint64(x) {
		goto z
	}
	V = 0
A:
	switch V {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto y
D:
	f = 8477382
	goto a
E:
	f = 8534366
	goto a
F:
	aL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = aO
	goto a
G:
	f = 8411591
	goto a
I:
	f = 8479425
	goto a
H:
	f = 8493787
	goto a
B:
	f = 8480040
	goto a
C:
	f = 8529440
	goto a
z:
	V = base.I32_wrap_i64(int64(uint64(x)>>32)) & 15
	goto A
}
func Fn8394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var as, b, g, at, au, av, y, z, aw, A, e, B, C, l, D, k int32
	var n, ax, o, E, p, F, G, H, I, J, K, L, N, q, ay, az int32
	var O, P, aA, aB, aC, aD, aE, aF, Q, aG, d, aH, R, S, aI, aJ int32
	var T, r, U, aK, V, aL, aM, aN, aO, f, W, X, s int32
	var t, aP, aQ, aR, Y, aS, Z, aa, ab, u, ac, ad, j, v, ae, af int64
	var ag, w, h, ah, i, ai, aj, ak, al, am, an, ao, ap, aT, aq, aU int64
	var ar, x int64
	var aV float64
	as = m.G0
	b = as - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto c
	}
	g = base.I32_wrap_i64(t)
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 25542440 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if aE&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aF = Fn5044(m, l0, 4600, 4631, b+12)
	a = m.M
	c = m.StepsLeft
	s = aF
d:
	m.G0 = b + 144
	m.StepsLeft = c
	return s
c:
	Q = b + 12
	aG = m.G0
	d = aG - 32
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aH - 16
	ar = *(*int64)(unsafe.Add(a, uint32(R)))
	if ar&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	r = Fn6416(m, l0, 1, R, 25355324)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	s = 0
	goto d
f:
	y = 40
	aP = int64(*(*int8)(unsafe.Add(a, uint32(g+y))))
	aV = *(*float64)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int64)(unsafe.Add(a, uint32(g+32)))
	z = 24
	aR = *(*int64)(unsafe.Add(a, uint32(g+z)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + z | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	Y = base.I64_trunc_sat_f64_s(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP&4294967295 | -541165879296
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	m.StepsLeft = c - 1
	A = Fn8290(m, l0, b+y, b+120)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	s = A
	goto d
i:
	e = b + 84
	B = b + 128
	Z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aa = 1000000000
	ab = base.I64_div_s(Z, aa)
	u = Z - ab*aa
	C = base.I32_wrap_i64(u)
	if u < 0 {
		goto k
	}
	l = C
l:
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	k = D + l
	if base.B2i32(l < 0) == base.B2i32(k < D) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+108)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aU | -541165879296
	goto j
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = C + 1000000000
	goto l
m:
	ac = u>>63 + ab
	ad = *(*int64)(unsafe.Add(a, uint32(B)))
	j = ad + ac
	n = base.B2i32(ac < 0) ^ base.B2i32(j < ad)
	if 1000000000 <= k {
		goto o
	}
	if n != 0 {
		goto e
	}
	ag = j
	o = k
p:
	E = 1000000
	p = base.I32_div_s(o, E)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	F = o - p*E
	G = 1000
	H = base.I32_div_s(F, G)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F - H*G
	w = 1000
	h = base.I64_extend_i32_s(p) + ag*w
	ah = base.I64_div_s(h, w)
	i = 63
	ai = 60
	aj = base.I64_rem_s((h-ah*w)>>(uint(i)%64)+ah, ai)
	I = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(aj>>(uint(i)%64))&I + base.I32_wrap_i64(aj)
	ak = 60000
	al = base.I64_div_s(h, ak)
	am = base.I64_rem_s((h-al*ak)>>(uint(i)%64)+al, ai)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(am>>(uint(i)%64))&I + base.I32_wrap_i64(am)
	an = 3600000
	ao = base.I64_div_s(h, an)
	ap = base.I64_rem_s((h-ao*an)>>(uint(i)%64)+ao, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(ap>>(uint(i)%64))&24 + base.I32_wrap_i64(ap)
	aT = base.I64_div_u_s(h+46387767571200000, int64(86400000))
	J = 3
	K = base.I32_wrap_i64(aT)<<2 | J
	L = 146097
	N = base.I32_div_u_s(K, L)
	aq = base.I64_extend_i32_u(K-N*L|J) * 2939745
	q = base.I32_wrap_i64(aq)
	ay = base.B2i32(3598247879 < uint32(q))
	*(*int32)(unsafe.Add(a, uint32(e))) = N*100 + base.I32_wrap_i64(int64(uint64(aq)>>32)) + ay - 1468000
	az = base.I32_div_u_s(q, int32(11758980))
	O = az*2141 + 132377
	if 3598247879 < uint32(q) {
		goto q
	}
	P = 1
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(O)>>16) + P
	aA = base.I32_div_u_s(O&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA + 1
	goto n
o:
	v = j + 1
	ax = base.B2i32(v < j)
	if n|ax != 0 {
		goto e
	}
	if v < j {
		goto s
	}
	ae = v
t:
	if n != 0 {
		goto u
	}
	af = ae
v:
	ag = af
	o = k - 1000000000
	goto p
s:
	ae = 0
	goto t
u:
	af = 1
	goto v
q:
	P = -11
	goto r
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	U = Fn5683(m, l0, S, d+28)
	a = m.M
	c = m.StepsLeft
	if U != 0 {
		goto x
	}
y:
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	if W == X {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	S = base.I32_wrap_i64(ar)
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(T == 25515568)|base.B2i32(T == 25515592) != 0 {
		goto w
	}
	goto h
x:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = *(*int64)(unsafe.Add(a, uint32(aK-8)))
	if 18446743528248705024 <= uint64(x) {
		goto z
	}
	V = 0
A:
	switch V {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto y
D:
	f = 8477382
	goto a
E:
	f = 8534366
	goto a
F:
	aL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = aO
	goto a
G:
	f = 8411591
	goto a
I:
	f = 8479425
	goto a
H:
	f = 8493787
	goto a
B:
	f = 8480040
	goto a
C:
	f = 8529440
	goto a
z:
	V = base.I32_wrap_i64(int64(uint64(x)>>32)) & 15
	goto A
}
func Fn8396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var as, b, g, at, au, av, y, z, aw, A, e, B, C, l, D, k int32
	var n, ax, o, E, p, F, G, H, I, J, K, L, N, q, ay, az int32
	var O, P, aA, aB, aC, aD, aE, aF, Q, aG, d, aH, R, S, aI, aJ int32
	var T, r, U, aK, V, aL, aM, aN, aO, f, W, X, s int32
	var t, aP, aQ, aR, Y, aS, Z, aa, ab, u, ac, ad, j, v, ae, af int64
	var ag, w, h, ah, i, ai, aj, ak, al, am, an, ao, ap, aT, aq, aU int64
	var ar, x int64
	var aV float64
	as = m.G0
	b = as - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto c
	}
	g = base.I32_wrap_i64(t)
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 25542440 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if aE&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aF = Fn5044(m, l0, 4600, 4632, b+12)
	a = m.M
	c = m.StepsLeft
	s = aF
d:
	m.G0 = b + 144
	m.StepsLeft = c
	return s
c:
	Q = b + 12
	aG = m.G0
	d = aG - 32
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aH - 16
	ar = *(*int64)(unsafe.Add(a, uint32(R)))
	if ar&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	r = Fn6416(m, l0, 1, R, 25355324)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	s = 0
	goto d
f:
	y = 40
	aP = int64(*(*int8)(unsafe.Add(a, uint32(g+y))))
	aV = *(*float64)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int64)(unsafe.Add(a, uint32(g+32)))
	z = 24
	aR = *(*int64)(unsafe.Add(a, uint32(g+z)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + z | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	Y = base.I64_trunc_sat_f64_s(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP&4294967295 | -541165879296
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	m.StepsLeft = c - 1
	A = Fn8290(m, l0, b+y, b+120)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	s = A
	goto d
i:
	e = b + 84
	B = b + 128
	Z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aa = 1000000000
	ab = base.I64_div_s(Z, aa)
	u = Z - ab*aa
	C = base.I32_wrap_i64(u)
	if u < 0 {
		goto k
	}
	l = C
l:
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	k = D + l
	if base.B2i32(l < 0) == base.B2i32(k < D) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+112)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aU | -541165879296
	goto j
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = C + 1000000000
	goto l
m:
	ac = u>>63 + ab
	ad = *(*int64)(unsafe.Add(a, uint32(B)))
	j = ad + ac
	n = base.B2i32(ac < 0) ^ base.B2i32(j < ad)
	if 1000000000 <= k {
		goto o
	}
	if n != 0 {
		goto e
	}
	ag = j
	o = k
p:
	E = 1000000
	p = base.I32_div_s(o, E)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	F = o - p*E
	G = 1000
	H = base.I32_div_s(F, G)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F - H*G
	w = 1000
	h = base.I64_extend_i32_s(p) + ag*w
	ah = base.I64_div_s(h, w)
	i = 63
	ai = 60
	aj = base.I64_rem_s((h-ah*w)>>(uint(i)%64)+ah, ai)
	I = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(aj>>(uint(i)%64))&I + base.I32_wrap_i64(aj)
	ak = 60000
	al = base.I64_div_s(h, ak)
	am = base.I64_rem_s((h-al*ak)>>(uint(i)%64)+al, ai)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(am>>(uint(i)%64))&I + base.I32_wrap_i64(am)
	an = 3600000
	ao = base.I64_div_s(h, an)
	ap = base.I64_rem_s((h-ao*an)>>(uint(i)%64)+ao, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(ap>>(uint(i)%64))&24 + base.I32_wrap_i64(ap)
	aT = base.I64_div_u_s(h+46387767571200000, int64(86400000))
	J = 3
	K = base.I32_wrap_i64(aT)<<2 | J
	L = 146097
	N = base.I32_div_u_s(K, L)
	aq = base.I64_extend_i32_u(K-N*L|J) * 2939745
	q = base.I32_wrap_i64(aq)
	ay = base.B2i32(3598247879 < uint32(q))
	*(*int32)(unsafe.Add(a, uint32(e))) = N*100 + base.I32_wrap_i64(int64(uint64(aq)>>32)) + ay - 1468000
	az = base.I32_div_u_s(q, int32(11758980))
	O = az*2141 + 132377
	if 3598247879 < uint32(q) {
		goto q
	}
	P = 1
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(O)>>16) + P
	aA = base.I32_div_u_s(O&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA + 1
	goto n
o:
	v = j + 1
	ax = base.B2i32(v < j)
	if n|ax != 0 {
		goto e
	}
	if v < j {
		goto s
	}
	ae = v
t:
	if n != 0 {
		goto u
	}
	af = ae
v:
	ag = af
	o = k - 1000000000
	goto p
s:
	ae = 0
	goto t
u:
	af = 1
	goto v
q:
	P = -11
	goto r
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	U = Fn5683(m, l0, S, d+28)
	a = m.M
	c = m.StepsLeft
	if U != 0 {
		goto x
	}
y:
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	if W == X {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	S = base.I32_wrap_i64(ar)
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(T == 25515568)|base.B2i32(T == 25515592) != 0 {
		goto w
	}
	goto h
x:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = *(*int64)(unsafe.Add(a, uint32(aK-8)))
	if 18446743528248705024 <= uint64(x) {
		goto z
	}
	V = 0
A:
	switch V {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto y
D:
	f = 8477382
	goto a
E:
	f = 8534366
	goto a
F:
	aL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = aO
	goto a
G:
	f = 8411591
	goto a
I:
	f = 8479425
	goto a
H:
	f = 8493787
	goto a
B:
	f = 8480040
	goto a
C:
	f = 8529440
	goto a
z:
	V = base.I32_wrap_i64(int64(uint64(x)>>32)) & 15
	goto A
}
func Fn8398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var as, b, g, at, au, av, y, z, aw, A, e, B, C, l, D, k int32
	var n, ax, o, E, p, F, G, H, I, J, K, L, N, q, ay, az int32
	var O, P, aA, aB, aC, aD, aE, aF, Q, aG, d, aH, R, S, aI, aJ int32
	var T, r, U, aK, V, aL, aM, aN, aO, f, W, X, s int32
	var t, aP, aQ, aR, Y, aS, Z, aa, ab, u, ac, ad, j, v, ae, af int64
	var ag, w, h, ah, i, ai, aj, ak, al, am, an, ao, ap, aT, aq, aU int64
	var ar, x int64
	var aV float64
	as = m.G0
	b = as - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto c
	}
	g = base.I32_wrap_i64(t)
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 25542440 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if aE&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aF = Fn5044(m, l0, 4600, 4633, b+12)
	a = m.M
	c = m.StepsLeft
	s = aF
d:
	m.G0 = b + 144
	m.StepsLeft = c
	return s
c:
	Q = b + 12
	aG = m.G0
	d = aG - 32
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aH - 16
	ar = *(*int64)(unsafe.Add(a, uint32(R)))
	if ar&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	r = Fn6416(m, l0, 1, R, 25355324)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	s = 0
	goto d
f:
	y = 40
	aP = int64(*(*int8)(unsafe.Add(a, uint32(g+y))))
	aV = *(*float64)(unsafe.Add(a, uint32(g+16)))
	aQ = *(*int64)(unsafe.Add(a, uint32(g+32)))
	z = 24
	aR = *(*int64)(unsafe.Add(a, uint32(g+z)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + z | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	Y = base.I64_trunc_sat_f64_s(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP&4294967295 | -541165879296
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	m.StepsLeft = c - 1
	A = Fn8290(m, l0, b+y, b+120)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	s = A
	goto d
i:
	e = b + 84
	B = b + 128
	Z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aa = 1000000000
	ab = base.I64_div_s(Z, aa)
	u = Z - ab*aa
	C = base.I32_wrap_i64(u)
	if u < 0 {
		goto k
	}
	l = C
l:
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	k = D + l
	if base.B2i32(l < 0) == base.B2i32(k < D) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+116)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aU | -541165879296
	goto j
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = C + 1000000000
	goto l
m:
	ac = u>>63 + ab
	ad = *(*int64)(unsafe.Add(a, uint32(B)))
	j = ad + ac
	n = base.B2i32(ac < 0) ^ base.B2i32(j < ad)
	if 1000000000 <= k {
		goto o
	}
	if n != 0 {
		goto e
	}
	ag = j
	o = k
p:
	E = 1000000
	p = base.I32_div_s(o, E)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	F = o - p*E
	G = 1000
	H = base.I32_div_s(F, G)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F - H*G
	w = 1000
	h = base.I64_extend_i32_s(p) + ag*w
	ah = base.I64_div_s(h, w)
	i = 63
	ai = 60
	aj = base.I64_rem_s((h-ah*w)>>(uint(i)%64)+ah, ai)
	I = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(aj>>(uint(i)%64))&I + base.I32_wrap_i64(aj)
	ak = 60000
	al = base.I64_div_s(h, ak)
	am = base.I64_rem_s((h-al*ak)>>(uint(i)%64)+al, ai)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(am>>(uint(i)%64))&I + base.I32_wrap_i64(am)
	an = 3600000
	ao = base.I64_div_s(h, an)
	ap = base.I64_rem_s((h-ao*an)>>(uint(i)%64)+ao, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(ap>>(uint(i)%64))&24 + base.I32_wrap_i64(ap)
	aT = base.I64_div_u_s(h+46387767571200000, int64(86400000))
	J = 3
	K = base.I32_wrap_i64(aT)<<2 | J
	L = 146097
	N = base.I32_div_u_s(K, L)
	aq = base.I64_extend_i32_u(K-N*L|J) * 2939745
	q = base.I32_wrap_i64(aq)
	ay = base.B2i32(3598247879 < uint32(q))
	*(*int32)(unsafe.Add(a, uint32(e))) = N*100 + base.I32_wrap_i64(int64(uint64(aq)>>32)) + ay - 1468000
	az = base.I32_div_u_s(q, int32(11758980))
	O = az*2141 + 132377
	if 3598247879 < uint32(q) {
		goto q
	}
	P = 1
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(O)>>16) + P
	aA = base.I32_div_u_s(O&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA + 1
	goto n
o:
	v = j + 1
	ax = base.B2i32(v < j)
	if n|ax != 0 {
		goto e
	}
	if v < j {
		goto s
	}
	ae = v
t:
	if n != 0 {
		goto u
	}
	af = ae
v:
	ag = af
	o = k - 1000000000
	goto p
s:
	ae = 0
	goto t
u:
	af = 1
	goto v
q:
	P = -11
	goto r
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	U = Fn5683(m, l0, S, d+28)
	a = m.M
	c = m.StepsLeft
	if U != 0 {
		goto x
	}
y:
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	if W == X {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	S = base.I32_wrap_i64(ar)
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(T == 25515568)|base.B2i32(T == 25515592) != 0 {
		goto w
	}
	goto h
x:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = *(*int64)(unsafe.Add(a, uint32(aK-8)))
	if 18446743528248705024 <= uint64(x) {
		goto z
	}
	V = 0
A:
	switch V {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto y
D:
	f = 8477382
	goto a
E:
	f = 8534366
	goto a
F:
	aL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = aO
	goto a
G:
	f = 8411591
	goto a
I:
	f = 8479425
	goto a
H:
	f = 8493787
	goto a
B:
	f = 8480040
	goto a
C:
	f = 8529440
	goto a
z:
	V = base.I32_wrap_i64(int64(uint64(x)>>32)) & 15
	goto A
}
func Fn8412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ap, b, g, aq, ar, as, at, y, e, z, A, l, B, k, n, au int32
	var o, C, p, D, E, F, G, H, I, J, K, q, av, aw, L, N int32
	var ax, ay, az, aA, aB, aC, aD, d, aE, O, P, aF, aG, Q, r, R int32
	var aH, S, aI, aJ, aK, aL, f, T, U, s int32
	var t, aM, aN, aO, V, aP, W, X, Y, u, Z, aa, j, v, ab, ac int64
	var ad, w, h, ae, i, af, ag, ah, ai, aj, ak, al, am, aQ, an, ao int64
	var x int64
	var aR float64
	ap = m.G0
	b = ap - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 16
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(t == -506806140923))
	if t&-4294967296 != -498216206336 {
		goto c
	}
	g = base.I32_wrap_i64(t)
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 25542440 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if aB&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aC = Fn5044(m, l0, 4600, 4641, b)
	a = m.M
	c = m.StepsLeft
	s = aC
d:
	m.G0 = b + 128
	m.StepsLeft = c
	return s
c:
	aD = m.G0
	d = aD - 32
	m.G0 = d
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	O = aE - 16
	ao = *(*int64)(unsafe.Add(a, uint32(O)))
	if ao&-4294967296 == -498216206336 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	r = Fn6416(m, l0, 1, O, 25355324)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	s = 0
	goto d
f:
	aM = int64(*(*int8)(unsafe.Add(a, uint32(g+40))))
	aR = *(*float64)(unsafe.Add(a, uint32(g+16)))
	aN = *(*int64)(unsafe.Add(a, uint32(g+32)))
	aO = *(*int64)(unsafe.Add(a, uint32(g+24)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	V = base.I64_trunc_sat_f64_s(aR)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM&4294967295 | -541165879296
	aP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	m.StepsLeft = c - 1
	y = Fn8290(m, l0, b - -64, b+104)
	a = m.M
	c = m.StepsLeft
	if y != 0 {
		goto i
	}
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	s = y
	goto d
i:
	e = b + 12
	z = b + 112
	W = *(*int64)(unsafe.Add(a, uint32(b)+104))
	X = 1000000000
	Y = base.I64_div_s(W, X)
	u = W - Y*X
	A = base.I32_wrap_i64(u)
	if u < 0 {
		goto k
	}
	l = A
l:
	B = *(*int32)(unsafe.Add(a, uint32(z)+8))
	k = B + l
	if base.B2i32(l < 0) == base.B2i32(k < B) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879289
	goto j
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = A + 1000000000
	goto l
m:
	Z = u>>63 + Y
	aa = *(*int64)(unsafe.Add(a, uint32(z)))
	j = aa + Z
	n = base.B2i32(Z < 0) ^ base.B2i32(j < aa)
	if 1000000000 <= k {
		goto o
	}
	if n != 0 {
		goto e
	}
	ad = j
	o = k
p:
	C = 1000000
	p = base.I32_div_s(o, C)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	D = o - p*C
	E = 1000
	F = base.I32_div_s(D, E)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D - F*E
	w = 1000
	h = base.I64_extend_i32_s(p) + ad*w
	ae = base.I64_div_s(h, w)
	i = 63
	af = 60
	ag = base.I64_rem_s((h-ae*w)>>(uint(i)%64)+ae, af)
	G = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(ag>>(uint(i)%64))&G + base.I32_wrap_i64(ag)
	ah = 60000
	ai = base.I64_div_s(h, ah)
	aj = base.I64_rem_s((h-ai*ah)>>(uint(i)%64)+ai, af)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(aj>>(uint(i)%64))&G + base.I32_wrap_i64(aj)
	ak = 3600000
	al = base.I64_div_s(h, ak)
	am = base.I64_rem_s((h-al*ak)>>(uint(i)%64)+al, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(am>>(uint(i)%64))&24 + base.I32_wrap_i64(am)
	aQ = base.I64_div_u_s(h+46387767571200000, int64(86400000))
	H = 3
	I = base.I32_wrap_i64(aQ)<<2 | H
	J = 146097
	K = base.I32_div_u_s(I, J)
	an = base.I64_extend_i32_u(I-K*J|H) * 2939745
	q = base.I32_wrap_i64(an)
	av = base.B2i32(3598247879 < uint32(q))
	*(*int32)(unsafe.Add(a, uint32(e))) = K*100 + base.I32_wrap_i64(int64(uint64(an)>>32)) + av - 1468000
	aw = base.I32_div_u_s(q, int32(11758980))
	L = aw*2141 + 132377
	if 3598247879 < uint32(q) {
		goto q
	}
	N = 1
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(L)>>16) + N
	ax = base.I32_div_u_s(L&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax + 1
	goto n
o:
	v = j + 1
	au = base.B2i32(v < j)
	if n|au != 0 {
		goto e
	}
	if v < j {
		goto s
	}
	ab = v
t:
	if n != 0 {
		goto u
	}
	ac = ab
v:
	ad = ac
	o = k - 1000000000
	goto p
s:
	ab = 0
	goto t
u:
	ac = 1
	goto v
q:
	N = -11
	goto r
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	R = Fn5683(m, l0, P, d+28)
	a = m.M
	c = m.StepsLeft
	if R != 0 {
		goto x
	}
y:
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = U
	if T == U {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, T)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	P = base.I32_wrap_i64(ao)
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	Q = *(*int32)(unsafe.Add(a, uint32(aG)))
	if base.B2i32(Q == 25515568)|base.B2i32(Q == 25515592) != 0 {
		goto w
	}
	goto h
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int64)(unsafe.Add(a, uint32(aH-8)))
	if 18446743528248705024 <= uint64(x) {
		goto z
	}
	S = 0
A:
	switch S {
	case 0, 2:
		f = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	c = m.StepsLeft
	goto y
D:
	f = 8477382
	goto a
E:
	f = 8534366
	goto a
F:
	aI = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	f = aL
	goto a
G:
	f = 8411591
	goto a
I:
	f = 8479425
	goto a
H:
	f = 8493787
	goto a
B:
	f = 8480040
	goto a
C:
	f = 8529440
	goto a
z:
	S = base.I32_wrap_i64(int64(uint64(x)>>32)) & 15
	goto A
}
func Fn8422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, f, B, C, D, l, n, o, E, p, F, G, H, I, J int32
	var q, K, d, L, r, s, N, O, t, g, u, P, v, Q, R, S int32
	var T, e, w, x, h int32
	var i, U, V, W, j, y, z, k int64
	var X float64
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2 + 16
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(i)
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 25542440 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if I&48 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	J = Fn5044(m, l0, 4600, 4646, b+4)
	a = m.M
	c = m.StepsLeft
	h = J
d:
	m.G0 = b + 80
	m.StepsLeft = c
	return h
c:
	q = b + 4
	K = m.G0
	d = K - 32
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	r = L - 16
	z = *(*int64)(unsafe.Add(a, uint32(r)))
	if z&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	g = Fn6416(m, l0, 1, r, 25355324)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, g)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 32
	h = 0
	goto d
e:
	l = 40
	U = int64(*(*int8)(unsafe.Add(a, uint32(f+l))))
	n = 16
	X = *(*float64)(unsafe.Add(a, uint32(f+n)))
	o = 24
	V = *(*int64)(unsafe.Add(a, uint32(f+o)))
	W = *(*int64)(unsafe.Add(a, uint32(f+32)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + o | 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(W)
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(V)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_trunc_sat_f64_s(X)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U&4294967295 | -541165879296
	m.StepsLeft = c - 1
	p = Fn8290(m, l0, b+l, b+n)
	a = m.M
	c = m.StepsLeft
	if p != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	h = p
	goto d
h:
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(j+2147483648) < 4294967296 {
		goto j
	}
	y = base.I64_reinterpret_f64(base.F64_convert_i64_s(j))
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = y
	goto i
j:
	y = j&4294967295 | -541165879296
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	u = Fn5683(m, l0, s, d+28)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	if w == x {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
	goto b
f:
	s = base.I32_wrap_i64(z)
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = *(*int32)(unsafe.Add(a, uint32(O)))
	if base.B2i32(t == 25515568)|base.B2i32(t == 25515592) != 0 {
		goto l
	}
	goto g
m:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	k = *(*int64)(unsafe.Add(a, uint32(P-8)))
	if 18446743528248705024 <= uint64(k) {
		goto o
	}
	v = 0
p:
	switch v {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = u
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
	Q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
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
	v = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto p
}
func Fn8441(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, V, aA, f, q, l, g, r, s, t, aB, aC, W, X, u int32
	var v, w, aD, aE, Y, Z, x, y, aa, aF, aG, aH, aI, aJ, aK, z int32
	var aL, d, ab, aM, h, A, n, i, B, C, D, aN, aO, ac, ad, E int32
	var F, G, aP, aQ, ae, af, H, I, ag, aR, ah, ai, aS, aT, aU, aV int32
	var aW, aX, e, aj, aY, j, J, o, k, K, L, N, aZ, a0, ak, al int32
	var O, P, Q, a1, a2, am, an, R, S, ao, a3, a4, a5, a6, a7, ap int32
	var aq, ar, T, U, as, at, a8, au, a9, av, aw, ax int32
	var p, ay int64
	if l1 < 0 {
		goto z
	}
	if l1 == 0 {
		goto A
	}
B:
	p = l1
	z = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto D
	}
	ay = base.I64_div_s(p, int64(10))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = aL + 2
	ab = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab < aM {
		H = ab
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= h {
		H = 1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = A + 1
	i = d + h
	if base.B2i32(i <= d)|base.B2i32(i <= 0) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	B = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto e
	}
	if A < 0 {
		goto f
	}
	if n < h {
		goto E
	}
	C = h
F:
	if C < i {
		goto G
	}
	D = i
H:
	if D == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, B, aN, D)
f:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aO == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
g:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	I = ad
h:
	if I != 0 {
		goto I
	}
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aW <= 0 {
		p = ay
		z = z - 1
		goto C
	}
a:
	m.StepsLeft = b
	return l0
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aq = z + ap
	ar = ap - 1
	if ar <= aq {
		goto a
	}
	T = aq
	U = ar
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = as + T
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = as + U
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(a8)
	av = 1
	aw = T + av
	ax = U - av
	if aw < ax {
		T = aw
		U = ax
		goto K
	}
	goto a
A:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = aX + 2
	aj = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj < aY {
		R = aj
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e <= j {
		R = 1
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = J + 1
	k = e + j
	if base.B2i32(k <= e)|base.B2i32(k <= 0) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	K = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto i
	}
	if J < 0 {
		goto j
	}
	if o < j {
		goto L
	}
	L = j
M:
	if L < k {
		goto N
	}
	N = k
O:
	if N == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, K, aZ, N)
j:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a0 == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
k:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	S = al
l:
	if S == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ao + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = 48
	*(*uint8)(unsafe.Add(a, uint32(ao+a3))) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a5+a6))) = uint8(a7)
	m.StepsLeft = b
	return l0
z:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = az + 2
	V = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V < aA {
		x = V
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= f {
		x = 1
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = q + 1
	g = c + f
	if base.B2i32(g <= c)|base.B2i32(g <= 0) != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	r = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto m
	}
	if q < 0 {
		goto n
	}
	if l < f {
		goto P
	}
	s = f
Q:
	if s < g {
		goto R
	}
	t = g
S:
	if t == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, r, aB, t)
n:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aC == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
o:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	y = X
p:
	if y != 0 {
		goto T
	}
U:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK <= 0 {
		goto B
	}
	goto a
d:
	y = x
	goto p
m:
	if c <= 0 {
		goto q
	}
	m.StepsLeft = b - 1
	u = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto q
	}
	if q < 0 {
		goto r
	}
	if l < f {
		goto V
	}
	v = f
W:
	if v < c {
		goto X
	}
	w = c
Y:
	if w == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, u, aD, w)
r:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aE == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
s:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	y = Z
	goto p
P:
	s = l
	goto Q
R:
	t = s
	goto S
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	x = 0
	goto d
V:
	v = l
	goto W
X:
	w = v
	goto Y
T:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aa + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = 45
	*(*uint8)(unsafe.Add(a, uint32(aa+aF))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+aI))) = uint8(aJ)
	goto U
b:
	I = H
	goto h
e:
	if d <= 0 {
		goto t
	}
	m.StepsLeft = b - 1
	E = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto t
	}
	if A < 0 {
		goto u
	}
	if n < h {
		goto Z
	}
	F = h
aa:
	if F < d {
		goto ab
	}
	G = d
ac:
	if G == 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, E, aP, G)
u:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aQ == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
v:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	I = af
	goto h
E:
	C = n
	goto F
G:
	D = C
	goto H
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	H = 0
	goto b
Z:
	F = n
	goto aa
ab:
	G = F
	goto ac
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ag + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = base.I32_wrap_i64(p - ay*10)
	ai = ah >> 31
	aS = ah ^ ai - ai + 48
	*(*uint8)(unsafe.Add(a, uint32(ag+aR))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+aU))) = uint8(aV)
	goto J
c:
	S = R
	goto l
i:
	if e <= 0 {
		goto w
	}
	m.StepsLeft = b - 1
	O = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto w
	}
	if J < 0 {
		goto x
	}
	if o < j {
		goto ad
	}
	P = j
ae:
	if P < e {
		goto af
	}
	Q = e
ag:
	if Q == 0 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, O, a1, Q)
x:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a2 == 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
y:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	S = an
	goto l
L:
	L = o
	goto M
N:
	N = L
	goto O
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	R = 0
	goto c
ad:
	P = o
	goto ae
af:
	Q = P
	goto ag
}
func Fn8611(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, e, q, r, s, f, d, t, u, g, v, w, h, x, y, i int32
	var z, A, j, B, C, k, D, E, l, F, G, n, H, I, o, J int32
	var K, b int32
	var L, N, O int64
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p <= 0 {
		goto c
	}
d:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	e = Fn1061(m, 28)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = L
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	N = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(r)
	s = 25955488
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if f == 0 {
		b = s
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d == t {
		goto a
	}
	u = 25955492
	g = *(*int32)(unsafe.Add(a, _consts[61]))
	if g == 0 {
		b = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if v == d {
		goto a
	}
	w = 25955496
	h = *(*int32)(unsafe.Add(a, _consts[62]))
	if h == 0 {
		b = w
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x == d {
		goto a
	}
	y = 25955500
	i = *(*int32)(unsafe.Add(a, _consts[63]))
	if i == 0 {
		b = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z == d {
		goto a
	}
	A = 25955504
	j = *(*int32)(unsafe.Add(a, _consts[64]))
	if j == 0 {
		b = A
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if B == d {
		goto a
	}
	C = 25955508
	k = *(*int32)(unsafe.Add(a, _consts[65]))
	if k == 0 {
		b = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if D == d {
		goto a
	}
	E = 25955512
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	if l == 0 {
		b = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if F == d {
		goto a
	}
	G = 25955516
	n = *(*int32)(unsafe.Add(a, _consts[67]))
	if n == 0 {
		b = G
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if H == d {
		goto a
	}
	I = 25955520
	o = *(*int32)(unsafe.Add(a, _consts[68]))
	if o == 0 {
		b = I
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if J == d {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[69]))
	if K != 0 {
		goto a
	}
	b = 25955524
b:
	*(*int32)(unsafe.Add(a, _consts[60])) = 4788
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c - 1
	Fn1062(m, e)
	a = m.M
	c = m.StepsLeft
	goto d
}
func Fn8650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, f, K, s, e, L, t, u, g, v, c, h, w, i, j int32
	var x, k, l, y, z, N, n, o, A, B, C, p, D, E, d, q int32
	var O, P, F, r, Q, G, R, H int32
	var S, T int64
	m.StepsLeft = b - 1
	I = Fn8646(m)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	f = Fn8593(m, J, l1)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	s = Fn8593(m, K, l2)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if e == 0 {
		goto a
	}
	if e&1 != 0 {
		goto f
	}
g:
	if e&2 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if z == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = N
	o = 0
	A = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B != 45 {
		goto i
	}
	if 5 < uint32(o-3) {
		goto b
	}
	p = 0
j:
	D = 1
	E = A - D
	if E != 0 {
		n = n + D
		o = p
		A = E
		goto h
	}
	if uint32(p-3) < 6 {
		goto c
	}
b:
	if e&4 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(d == 1)|base.B2i32(uint32((O&223-91)&255) < 230) != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if uint32((P&223-91)&255) < 230 {
		goto a
	}
	F = 2
	if d == F {
		goto a
	}
	r = F
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r+q))))
	if Q&223 != 90 {
		goto a
	}
	G = r + 1
	if d != G {
		r = G
		goto k
	}
	if d != 6 {
		goto a
	}
c:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
l:
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	m.StepsLeft = b
	return
a:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(H)
	m.StepsLeft = b
	return
e:
	S = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto l
f:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = 0
	if t == u {
		goto m
	}
	g = L
	v = t
	c = u
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h != 45 {
		goto o
	}
	w = 0
	if 2 < uint32(c-4) {
		k = w
		l = c
		goto d
	}
	i = w
p:
	j = 1
	x = v - j
	if x != 0 {
		g = g + j
		v = x
		c = i
		goto n
	}
	k = j
	l = i
d:
	y = k & base.B2i32(uint32(l-4) < 3)
q:
	if y != 0 {
		goto c
	}
	goto g
m:
	y = 0
	goto q
o:
	if uint32((h-48)&255) < 10 {
		goto r
	}
	switch h - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		k = 0
		l = c
		goto d
	}
r:
	i = c + 1
	goto p
i:
	C = base.B2i32(uint32((B&223-65)&255) < 26)
	if C == 0 {
		goto b
	}
	p = o + C
	goto j
}
func Fn8652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, f, K, s, e, L, t, u, g, v, c, h, w, i, j int32
	var x, k, l, y, z, N, n, o, A, B, C, p, D, E, d, q int32
	var O, P, F, r, Q, G, R, H int32
	var S, T int64
	m.StepsLeft = b - 1
	I = Fn8646(m)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	f = Fn8593(m, J, l1)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	s = Fn8593(m, K, l2)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if e == 0 {
		goto a
	}
	if e&1 != 0 {
		goto f
	}
g:
	if e&2 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if z == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = N
	o = 0
	A = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B != 45 {
		goto i
	}
	if 5 < uint32(o-3) {
		goto b
	}
	p = 0
j:
	D = 1
	E = A - D
	if E != 0 {
		n = n + D
		o = p
		A = E
		goto h
	}
	if uint32(p-3) < 6 {
		goto c
	}
b:
	if e&4 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(d == 1)|base.B2i32(uint32((O&223-91)&255) < 230) != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if uint32((P&223-91)&255) < 230 {
		goto a
	}
	F = 2
	if d == F {
		goto a
	}
	r = F
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r+q))))
	if Q&223 != 90 {
		goto a
	}
	G = r + 1
	if d != G {
		r = G
		goto k
	}
	if d != 6 {
		goto a
	}
c:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
l:
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	m.StepsLeft = b
	return
a:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(H)
	m.StepsLeft = b
	return
e:
	S = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto l
f:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = 0
	if t == u {
		goto m
	}
	g = L
	v = t
	c = u
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h != 45 {
		goto o
	}
	w = 0
	if 2 < uint32(c-4) {
		k = w
		l = c
		goto d
	}
	i = w
p:
	j = 1
	x = v - j
	if x != 0 {
		g = g + j
		v = x
		c = i
		goto n
	}
	k = j
	l = i
d:
	y = k & base.B2i32(uint32(l-4) < 3)
q:
	if y != 0 {
		goto c
	}
	goto g
m:
	y = 0
	goto q
o:
	if uint32((h-48)&255) < 10 {
		goto r
	}
	switch h - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		k = 0
		l = c
		goto d
	}
r:
	i = c + 1
	goto p
i:
	C = base.B2i32(uint32((B&223-65)&255) < 26)
	if C == 0 {
		goto b
	}
	p = o + C
	goto j
}
func Fn8653(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, r, h, s, E, t, c, i, j, u, v, k, l, F, n, d int32
	var w, x, e, y, f, G, z, o, p, A, g, H, B, q, C, I int32
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < D {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(r) <= 31 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = base.I32_extend16_s(r)
	if t < 0 {
		goto d
	}
	c = t >> 5
e:
	i = c + 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 0
	if base.B2i32(j == u)|base.B2i32(j == 25542640) == u {
		goto f
	}
g:
	if i == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if k == 0 {
		goto i
	}
	if c < -1 {
		goto a
	}
	l = k
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < 0 {
		goto k
	}
	d = n >> 5
l:
	w = d & (d >> 31)
	x = d - w
	if c < x {
		goto m
	}
	e = x
n:
	y = 0
	if y <= c {
		goto o
	}
	f = y
p:
	if i < f {
		goto a
	}
	if 0 < f {
		goto q
	}
r:
	if c|f < 0 {
		goto a
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l+e))) = uint8(I)
a:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 0
	if base.B2i32(h == s)|base.B2i32(h == 25542640) == s {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto t
d:
	c = E
	goto e
f:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	v = 25542640
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	l = v
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return
k:
	d = F
	goto l
m:
	e = c
	goto n
o:
	f = e
	goto p
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto u
	}
	z = G
v:
	o = w<<1 + z
	p = l
	A = e + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(g) <= 127 {
		goto x
	}
b:
	B = 0
y:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(B)
	q = 1
	C = A - q
	if q < C {
		o = o + 2
		p = p + q
		A = C
		goto w
	}
	goto r
u:
	z = l0 + 6
	goto v
x:
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[71])))
	if int32(uint32(H)>>(uint(g)%32))&1 != 0 {
		B = g
		goto y
	}
	goto b
	goto b
}
func Fn8693(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, z, e, k, A, f, l, n, d, g, B, h int32
	var o, C, p, D, E, q, F, G, r, i, H, s, j, I, t, J int32
	var u, K int32
	_ = K
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if w|x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if y&1 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if e < 0 {
		goto e
	}
	k = e >> 5
f:
	switch k - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if B != 0 {
		goto i
	}
	if g <= 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = g
	i = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 == H {
		goto a
	}
	s = r - 1
	if s != 0 {
		r = s
		i = i + 4
		goto j
	}
b:
	m.StepsLeft = b - 1
	Fn8687(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j == 0 {
		goto a
	}
	if j != 25542640 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	K = Fn8669(m, l0, u)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto m
	}
	t = I
n:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	u = J
	goto d
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto o
	}
	f = A
p:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if l&64512 != 55296 {
		goto c
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if n&64512 != 56320 {
		goto c
	}
	u = l<<10 + n - 56613888
	goto d
e:
	k = z
	goto f
o:
	f = l1 + 6
	goto p
i:
	if g <= 0 {
		goto b
	}
	h = 0
	o = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(C+h)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto a
	}
	q = o + 1
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q < F {
		h = h + 4
		o = q
		goto q
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	t = l1 + 6
	goto n
}
func Fn8731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aj, ak, al, am, s, c, an, C, t, D, E, ao, F, ap, aq int32
	var u, G, ar, H, I, as, v, w, at, J, K, L, d, i, au, N int32
	var x, O, av, g, k, e, P, y, l, Q, n, o, aw, R, S, ax int32
	var ay, az, aA, T, aB, U, aC, V, W, aD, X, Y, aE, aF, Z, aG int32
	var z, aH, p, aa, j, ab, ac, aI, h, q, f, ad, ae, r, aJ, af int32
	var ag, aK, aL, aM, aN, ah, aO, aP, aQ, ai, aR, A, aS, aT, aU int32
	_, _ = aH, aS
	B = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B < aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ak|al == 0 {
		goto k
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	I = 2
	as = base.I32_div_s(H, I)
	if H < I {
		goto g
	}
	v = -1
	w = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = at + w<<3
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if K < L {
		goto n
	}
	j = v
o:
	ab = w + 1
	if ab != as {
		v = j
		w = ab
		goto m
	}
	if j < 0 {
		goto g
	}
	ac = 0
	aI = m.G0
	h = aI - 16
	m.G0 = h
	if ac < j {
		goto p
	}
	q = ac
q:
	if 1114111 <= q {
		goto r
	}
	f = q
s:
	ad = 1114111
	if uint32(q) < uint32(ad) {
		goto t
	}
	if f != ad {
		goto b
	}
	m.StepsLeft = b - 1
	aS = Fn8669(m, l0, f)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = h + 16
g:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if aT&1 == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aU {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
f:
	m.StepsLeft = b
	return
k:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if s != 0 {
		goto u
	}
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c != 0 {
		goto w
	}
x:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ar)
	goto l
u:
	if s != 25542640 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto v
y:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto z
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if an == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C <= 0 {
		goto h
	}
	t = 0
	D = C
	E = B
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(ao+t)))
	if F != 0 {
		goto B
	}
	u = D
C:
	G = E + 1
	if G < u {
		t = t + 4
		D = u
		E = G
		goto A
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto x
B:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = aq
	goto C
n:
	d = v
	i = K
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	au = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto E
	}
	if d < 0 {
		p = d
		goto i
	}
	x = i - 1
	O = 0
	av = m.G0
	g = av - 16
	m.G0 = g
	if O < d {
		goto F
	}
	k = O
G:
	if 1114111 <= k {
		goto H
	}
	e = k
I:
	P = 0
	if P < x {
		goto J
	}
	y = P
K:
	if 1114111 <= y {
		goto L
	}
	l = y
M:
	if uint32(k) < uint32(l) {
		goto N
	}
	if e != l {
		goto c
	}
	m.StepsLeft = b - 1
	aH = Fn8669(m, l0, e)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = g + 16
	p = -1
i:
	aa = i + 1
	if L != aa {
		d = p
		i = aa
		goto D
	}
	j = p
	goto o
E:
	if d < 0 {
		goto O
	}
	N = d
P:
	p = N
	goto i
O:
	N = i
	goto P
F:
	k = d
	goto G
H:
	e = 1114111
	goto I
J:
	y = x
	goto K
L:
	l = 1114111
	goto M
N:
	Q = 1
	n = l + Q
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&Q == 0 {
		goto d
	}
	if o != 1 {
		goto Q
	}
	S = -2
R:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ax|ay != 0 {
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if az&1 != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = aA + o<<2
	if e == S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T-4))) = e
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x <= 1114110 {
		goto T
	}
	m.StepsLeft = b - 1
	aF = Fn8667(m, l0, U+1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Z + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aG+Z<<2))) = 1114112
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z == 0 {
		goto c
	}
	if z != 25542640 {
		goto U
	}
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	m.StepsLeft = b - 1
	Fn8668(m, l0, g+4, 2)
	a = m.M
	b = m.StepsLeft
	goto c
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(aw+o<<2-8)))
	if e < R {
		goto d
	}
	S = R
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(T-8))) = n
	if n != 1114112 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aB - 1
	goto a
T:
	m.StepsLeft = b - 1
	aC = Fn8667(m, l0, U+2)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V + W
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = 2
	*(*int32)(unsafe.Add(a, uint32(aD+V<<(uint(X)%32)))) = n
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y + W
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aE+Y<<(uint(X)%32)))) = 1114112
	goto a
U:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto V
p:
	q = j
	goto q
r:
	f = 1114111
	goto s
t:
	ae = 1114112
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r&1 == 0 {
		goto e
	}
	if r != 1 {
		goto W
	}
	ag = -2
X:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aK|aL != 0 {
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if aM&1 != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = aN + r<<2
	if f == ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ah-4))) = f
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aQ = Fn8667(m, l0, aP+1)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aR+ai<<2))) = 1114112
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A == 0 {
		goto b
	}
	if A != 25542640 {
		goto Z
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	m.StepsLeft = b - 1
	Fn8668(m, l0, h+4, 2)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(aJ+r<<2-8)))
	if f < af {
		goto e
	}
	ag = af
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(ah-8))) = ae
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO - 1
	goto j
Z:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto aa
}
func Fn8757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, v, g, w, h, x, i, y, j, k, l, z, A, n, B int32
	var o, C, p, D, E, q, F, r, G, s, f, t, H, c, u int32
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if d&16 == 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return l0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == 0 {
		goto g
	}
	j = -1
	k = base.B2i32(l3 == j)
	l = 0
	if k&base.B2i32(l1 == l)|base.B2i32(l3 < j) == l {
		goto h
	}
i:
	if d&4 == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = A - 4
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	o = B - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = C - 4
	if p == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
a:
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return l0
g:
	if d&4 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = v - 4
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = x - 4
	if i == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
b:
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	m.StepsLeft = b
	return l0
d:
	if d&4 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = E - 4
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	r = F - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = G - 4
	if s == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
c:
	if l3 == -1 {
		goto j
	}
	c = l3
k:
	if c <= 1023 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	u = 65512
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + base.B2i32(l1 != 0)
	goto f
h:
	if k|base.B2i32(l1 == 0) != 0 {
		goto d
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e+l3<<1))))
	if z == 0 {
		goto d
	}
	goto i
j:
	f = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = f + 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e+f))))
	if H != 0 {
		f = t
		goto n
	}
	c = (t - 2) >> 1
	goto k
l:
	u = c<<5 | 8
	goto m
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, u, d, v, w, x, b, y, z, A, B, C, e, D, k, E int32
	var l, n, h, o, p, F, i, q, r, G, s, H, t, I, f, J int32
	var j int32
	g = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	m.StepsLeft = c - 1
	v = Fn8722(m, d+12)
	a = m.M
	c = m.StepsLeft
	if uint32(l2-72) < 4294967281 {
		j = g
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if int32(1)<<(uint(l2-57)%32)&15968|base.B2i32(0 < w) != 0 {
			j = g
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[72]))))
			b = *(*int32)(unsafe.Add(a, uint32(v)+4))
			y = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if uint32(l1) <= 65535 {
				z = *(*int32)(unsafe.Add(a, uint32(b)))
				A = int32(*(*uint16)(unsafe.Add(a, uint32(z+int32(uint32(l1)>>5)&134217726))))
				f = A + l1&63
			} else {
				if uint32(l1) <= 1114111 {
					B = *(*int32)(unsafe.Add(a, uint32(b)+16))
					if B <= l1 {
						C = *(*int32)(unsafe.Add(a, uint32(b)+12))
						f = C - 2
					} else {
						e = *(*int32)(unsafe.Add(a, uint32(b)))
						D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
						if D != 0 {
							k = 128
						} else {
							k = 2040
						}
						E = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>13)&524286+k))))
						l = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>8)&62+E<<1))))
						n = l & 65535
						h = int32(uint32(l1) >> 4)
						o = h & 31
						if 0 <= l {
							p = 1
							F = int32(*(*uint16)(unsafe.Add(a, uint32(e+o<<(uint(p)%32)+n<<(uint(p)%32)))))
							t = F
						} else {
							i = 1
							q = 2
							r = e + n&32767<<(uint(i)%32) + h&24<<(uint(i)%32) + int32(uint32(o)>>(uint(q)%32))&6
							G = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
							s = h & 7 << (uint(i) % 32)
							H = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+2)))
							t = G<<(uint(s+q)%32)&196608 | H
						}
						f = t + l1&15
					}
				} else {
					I = *(*int32)(unsafe.Add(a, uint32(b)+12))
					f = I - 1
				}
			}
			J = int32(*(*uint8)(unsafe.Add(a, uint32(f+y))))
			j = int32(uint32(J)>>(uint(x)%32)) & 1
		}
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return j
}
func Fn8851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ah, z, c, ai, H, I, aj, d, A, j, J, ak, K, al, am int32
	var B, an, ao, ap, aq, ar, L, N, as, at, au, av, O, aw, ax, ay int32
	var h, P, o, k, p, az, Q, q, aA, R, S, i, r, l, s, T int32
	var t, U, aB, V, W, u, C, v, D, X, Y, aC, w, e, x, E int32
	var f, aD, Z, aa, aE, g, F, n, ab, aF, ac, aG, aH, G, aI, aJ int32
	var aK, aL, aM, ad, ae, aN, aO, aP, aQ, af, aR, aS, aT, ag, aU int32
	_, _, _, _ = an, aq, aI, aL
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = y
	ah = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(y)
	if y < l3 {
		goto k
	}
	if l4 != 0 {
		e = l4
		goto c
	}
l:
	aT = m.G0
	ag = aT + -64
	m.G0 = ag
	aU = *(*int32)(unsafe.Add(a, uint32(l6)))
	if !(0 < aU) {
	}
	m.G0 = ag - -64
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	x = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.G0
	f = E + -64
	m.G0 = f
	aD = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aD {
		goto a
	}
	Z = 0
	if e|base.B2i32(x == Z) != 0 {
		goto m
	}
	aa = Z
n:
	if aa == 0 {
		goto o
	}
	if x < 0 {
		goto p
	}
	g = x
q:
	if g <= 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l5)))
	n = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	ab = F + n
	if ab == e {
		goto r
	}
	if base.B2i32(uint32(e) < uint32(F))|base.B2i32(uint32(ab) <= uint32(e)) != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if g < aH-n {
		goto f
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E + -47
	m.StepsLeft = b - 1
	aI = Fn8440(m, E+-56, e, g, l6)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	aL = Fn8440(m, l5, aJ, aK, l6)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aM == G {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ad == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f - -64
	m.StepsLeft = b
	return
d:
	if w != 0 {
		e = w
		goto c
	}
	goto l
e:
	if uint32(h) <= uint32(r) {
		w = l4
		goto d
	}
	l = r
	s = l4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if T == 0 {
		e = s
		goto c
	}
	if uint32(h) <= uint32(l) {
		u = l
		goto g
	}
	t = l
	U = h - l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aB == 47 {
		goto u
	}
	V = 1
	W = U - V
	if W != 0 {
		t = t + V
		U = W
		goto t
	}
	u = h
g:
	C = T
	v = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = C & 255
	X = 0
	if base.B2i32(D == X)|base.B2i32(D == 47) == X {
		goto w
	}
	if uint32(u) < uint32(h) {
		l = u
		s = v + base.B2i32(D == 47)
		goto s
	}
	w = v + base.B2i32(C&255 == 47)
	goto d
k:
	z = m.G0
	c = z + -64
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ai {
		goto b
	}
	H = 0
	if l2|base.B2i32(l3 == H) != 0 {
		goto x
	}
	I = H
y:
	if I == 0 {
		goto z
	}
	if l3 < 0 {
		goto A
	}
	d = l3
B:
	if d <= 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	j = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	J = A + j
	if J == l2 {
		goto C
	}
	if base.B2i32(uint32(l2) < uint32(A))|base.B2i32(uint32(J) <= uint32(l2)) != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if d < am-j {
		goto h
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z + -47
	m.StepsLeft = b - 1
	an = Fn8440(m, z+-56, l2, d, l6)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	aq = Fn8440(m, l5, ao, ap, l6)
	a = m.M
	b = m.StepsLeft
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ar == B {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c - -64
	ay = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ay {
		w = l4
		goto d
	}
	h = l2 + l3
	if l1 <= 0 {
		r = l2
		goto e
	}
	P = l0 + l1
	o = l0
	k = l2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = o + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if az != 47 {
		goto D
	}
E:
	if uint32(h) <= uint32(k) {
		i = k
		goto j
	}
	Q = h - k
	q = k
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aA == 47 {
		goto G
	}
	R = 1
	S = Q - R
	if S != 0 {
		Q = S
		q = q + R
		goto F
	}
	i = h
j:
	if uint32(P) <= uint32(p) {
		r = i
		goto e
	}
	if uint32(i) < uint32(h) {
		o = p
		k = i
		goto i
	}
	r = i
	goto e
x:
	I = base.B2i32(-1 <= l3)
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto b
A:
	m.StepsLeft = b - 1
	aj = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	d = aj
	goto B
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if !(ak-j <= d) {
		K = d + j
		*(*int32)(unsafe.Add(a, uint32(l5)+52)) = K
		al = 0
		*(*uint8)(unsafe.Add(a, uint32(K+A))) = uint8(al)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 5
	goto b
h:
	N = 0
	m.StepsLeft = b - 1
	as = Fn8438(m, l5, d+j+1, N, l6)
	a = m.M
	b = m.StepsLeft
	if as == N {
		goto b
	}
	if d != 0 {
		goto H
	}
I:
	av = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	O = av + d
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = O
	aw = *(*int32)(unsafe.Add(a, uint32(l5)))
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+O))) = uint8(ax)
	goto b
H:
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	au = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	base.MemoryCopy(m, at+au, l2, d)
	goto I
D:
	if uint32(p) < uint32(P) {
		o = p
		goto i
	}
	goto E
G:
	i = q + 1
	goto j
u:
	u = t + 1
	goto g
w:
	Y = v + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	C = aC
	v = Y
	goto v
m:
	aa = base.B2i32(-1 <= x)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
p:
	m.StepsLeft = b - 1
	aE = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	g = aE
	goto q
r:
	aF = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if !(aF-n <= g) {
		ac = g + n
		*(*int32)(unsafe.Add(a, uint32(l5)+52)) = ac
		aG = 0
		*(*uint8)(unsafe.Add(a, uint32(ac+F))) = uint8(aG)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 5
	goto a
f:
	ae = 0
	m.StepsLeft = b - 1
	aN = Fn8438(m, l5, g+n+1, ae, l6)
	a = m.M
	b = m.StepsLeft
	if aN == ae {
		goto a
	}
	if g != 0 {
		goto J
	}
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	af = aQ + g
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = af
	aR = *(*int32)(unsafe.Add(a, uint32(l5)))
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+af))) = uint8(aS)
	goto a
J:
	aO = *(*int32)(unsafe.Add(a, uint32(l5)))
	aP = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	base.MemoryCopy(m, aO+aP, e, g)
	goto K
}
func Fn8942(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, i, f, s, g, t, d, u, j, k, A, B, l, n, C, c int32
	var o, p, v, D, w, q, e, x, E, h, F, y, G, H, z int32
	if l1 < 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 <= r {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < l1 {
		goto d
	}
	c = r
e:
	if l1 <= c {
		goto b
	}
	o = (l1 - c) & 3
	if o != 0 {
		goto f
	}
	q = c
g:
	if 4294967292 < uint32(c-l1) {
		goto b
	}
	e = q << 2
	x = l1 - q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(E+e))) = h
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(F+e+y))) = h
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(G+e+8))) = h
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(H+e+12))) = h
	z = x - y
	if z != 0 {
		e = e + 16
		x = z
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
a:
	m.StepsLeft = b
	return
d:
	if 1073741823 < i {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(0 < f)&base.B2i32(f < l1) != 0 {
		goto a
	}
	s = i << 1
	if l1 < s {
		goto i
	}
	g = l1
j:
	if g < f {
		goto k
	}
	t = f
l:
	if 0 < f {
		goto m
	}
	d = g
n:
	if 536870911 < d {
		goto a
	}
	u = d << 2
	j = 25542640
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == j {
		goto o
	}
	if d == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	B = Fn1064(m, k, u)
	a = m.M
	b = m.StepsLeft
	l = B
q:
	if l == 0 {
		goto a
	}
	n = l
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = C
	goto e
i:
	g = s
	goto j
k:
	t = g
	goto l
m:
	d = t
	goto n
o:
	if d == 0 {
		n = j
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	l = A
	goto q
p:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	n = j
	goto c
f:
	p = c << 2
	v = o
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(D+p))) = 0
	w = v - 1
	if w != 0 {
		p = p + 4
		v = w
		goto r
	}
	q = c + o
	goto g
}
func Fn9121(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, B, d, q, C, e, r, D, E, c, j, k, s, l, n, f int32
	var t, o, F, G, g, H, u, v, I, J, K, w, x, L, p, h int32
	var N, y, z int32
	var A int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < i {
		h = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	if B == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	if p <= 0 {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	h = p
a:
	N = *(*int32)(unsafe.Add(a, _consts[75]))
	y = 0
	if h <= y {
		goto g
	}
	z = y
h:
	m.StepsLeft = b
	return z
f:
	*(*int32)(unsafe.Add(a, _consts[74])) = 5104
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	m.StepsLeft = b - 1
	d = Fn1061(m, 48)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto i
	}
	u = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	w = u
j:
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	x = w
k:
	*(*int32)(unsafe.Add(a, _consts[76])) = x
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = L
	goto a
b:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = K
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 5107
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[75])) = d
	if v <= 0 {
		x = v
		goto k
	}
	goto b
i:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = q
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 429496730600
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(d))) = 25863944
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q < C {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 25862460
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967297
	r = 0
	D = 4
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E <= r {
		goto n
	}
o:
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H <= 0 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, _consts[75])) = d
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	goto c
n:
	m.StepsLeft = b - 1
	c = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5106
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5105
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	j = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	k = j * 12
	if k == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		goto r
	}
	n = l
s:
	f = n
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	t = f + 12
	if uint32(t) < uint32(k+n) {
		f = t
		goto t
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(j), float32(0.5)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o < G {
		goto e
	}
	g = c
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	g = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto e
q:
	s = 25542640
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	n = s
	goto s
g:
	z = N
	goto h
}
func Fn9159(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var A, B, r, C int64
	var s, D, h, k, E, F, p, l, q, i, n, G int32
	var e, a, t, b, H, I, Q, R, J, K, u, v, S, f, g, c float64
	var w, d, L, N, T, U, O, P, x, y, o, V, z float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		goto h
	}
	A = base.I64_reinterpret_f64(l1)
	s = base.I32_wrap_i64(int64(uint64(A) >> 32))
	D = base.I32_wrap_i64(A)
	if s-1072693248|D == 0 {
		goto i
	}
	F = int32(uint32(s)>>30) & 2
	r = base.I64_reinterpret_f64(l0)
	p = F | base.I32_wrap_i64(int64(uint64(r)>>63))
	l = base.I32_wrap_i64(int64(uint64(r)>>32)) & 2147483647
	if l|base.I32_wrap_i64(r) == 0 {
		goto j
	}
	q = s & 2147483647
	if q|D == 0 {
		goto k
	}
	if q == 2146435072 {
		goto l
	}
	if base.B2i32(l != 2146435072)&base.B2i32(uint32(l) <= uint32(q+67108864)) == 0 {
		goto m
	}
	if F != 0 {
		goto n
	}
o:
	f = base.F64_abs(base.F64_div(l0, l1))
	C = base.I64_reinterpret_f64(f)
	i = base.I32_wrap_i64(int64(uint64(C)>>32)) & 2147483647
	if 1141899264 <= uint32(i) {
		goto p
	}
	if uint32(i) <= 1071382527 {
		goto q
	}
	g = base.F64_abs(f)
	if uint32(i) <= 1072889855 {
		goto r
	}
	if uint32(i) <= 1073971199 {
		goto s
	}
	c = base.F64_div(float64(-1), g)
	n = 3
a:
	w = base.F64_mul(c, c)
	d = base.F64_mul(w, w)
	L = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	N = base.F64_mul(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(i) <= 1071382527 {
		goto t
	}
	G = n << 3
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[78])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[79])))
	O = base.F64_sub(T, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(L, N)), U), c))
	if C < 0 {
		goto u
	}
	P = O
v:
	x = P
c:
	y = x
d:
	o = y
w:
	switch p - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
		z = o
	}
e:
	return z
h:
	return base.F64_add(l0, l1)
i:
	B = base.I64_reinterpret_f64(l0)
	h = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1141899264 <= uint32(h) {
		goto A
	}
	if uint32(h) <= 1071382527 {
		goto B
	}
	e = base.F64_abs(l0)
	if uint32(h) <= 1072889855 {
		goto C
	}
	if uint32(h) <= 1073971199 {
		goto D
	}
	a = base.F64_div(float64(-1), e)
	k = 3
b:
	t = base.F64_mul(a, a)
	b = base.F64_mul(t, t)
	H = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	I = base.F64_mul(t, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(h) <= 1071382527 {
		goto E
	}
	E = k << 3
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[78])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[79])))
	J = base.F64_sub(Q, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(H, I)), R), a))
	if B < 0 {
		goto F
	}
	K = J
G:
	u = K
f:
	v = u
g:
	return v
A:
	if base.F64_ne(l0, l0) != 0 {
		u = l0
		goto f
	}
	v = base.F64_copysign(float64(1.5707963267948966), l0)
	goto g
B:
	if 1044381696 <= uint32(h) {
		a = l0
		k = -1
		goto b
	}
	u = l0
	goto f
C:
	if !(uint32(h) <= 1072037887) {
		a = base.F64_div(base.F64_add(e, float64(-1)), base.F64_add(e, float64(1)))
		k = 1
		goto b
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), float64(-1)), base.F64_add(e, float64(2)))
	k = 0
	goto b
D:
	a = base.F64_div(base.F64_add(e, float64(-1.5)), base.F64_add(base.F64_mul(e, float64(1.5)), float64(1)))
	k = 2
	goto b
E:
	v = base.F64_sub(a, base.F64_mul(a, base.F64_add(H, I)))
	goto g
F:
	K = base.F64_neg(J)
	goto G
j:
	switch p - 2 {
	case 0:
		goto H
	case 1:
	default:
		z = l0
		goto e
	}
	return float64(-3.141592653589793)
H:
	return float64(3.141592653589793)
k:
	return base.F64_copysign(float64(1.5707963267948966), l0)
I:
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[80])))
	z = V
	goto e
l:
	if l != 2146435072 {
		goto I
	}
	S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[81])))
	return S
m:
	return base.F64_copysign(float64(1.5707963267948966), l0)
n:
	if uint32(l+67108864) < uint32(q) {
		o = float64(0)
		goto w
	}
	goto o
p:
	if base.F64_ne(f, f) != 0 {
		x = f
		goto c
	}
	y = base.F64_copysign(float64(1.5707963267948966), f)
	goto d
q:
	if 1044381696 <= uint32(i) {
		c = f
		n = -1
		goto a
	}
	x = f
	goto c
r:
	if !(uint32(i) <= 1072037887) {
		c = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
		n = 1
		goto a
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	n = 0
	goto a
s:
	c = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	n = 2
	goto a
t:
	y = base.F64_sub(c, base.F64_mul(c, base.F64_add(L, N)))
	goto d
u:
	P = base.F64_neg(O)
	goto v
z:
	return base.F64_add(base.F64_add(o, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
y:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(o, float64(-1.2246467991473532e-16)))
x:
	return base.F64_neg(o)
}
func Fn9287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, b, f, h, i, j, d, e, k, l, E, n int32
	var F, G, H, I, J, K, L, N int64
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+116)))
	if o != 0 {
		b = g
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+117)))
	if p != 0 {
		b = 1
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+118)))
	if q != 0 {
		b = 2
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+119)))
	if r != 0 {
		b = 3
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+120)))
	if s != 0 {
		b = 4
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+121)))
	if t != 0 {
		b = 5
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+122)))
	if u != 0 {
		b = 6
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+123)))
	if v != 0 {
		b = 7
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	if w != 0 {
		b = 8
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+125)))
	if x != 0 {
		b = 9
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+126)))
	if y != 0 {
		b = 10
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+127)))
	if z != 0 {
		b = 11
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+128)))
	if A != 0 {
		b = 12
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+129)))
	if B != 0 {
		b = 13
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+130)))
	if C != 0 {
		b = 14
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+131)))
	if D == 0 {
		goto d
	}
	b = 15
a:
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1+100+b))))
	if uint32(f-65) < 26 {
		h = -65
		goto b
	}
	if uint32(f-97) <= 25 {
		h = -71
		goto b
	}
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c
	return 0
b:
	i = 2
	j = *(*int32)(unsafe.Add(a, uint32(l0+h<<(uint(i)%32)+f&65535<<(uint(i)%32)+4)))
	if j != 0 {
		goto e
	}
f:
	m.StepsLeft = c
	return 0
e:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+68))
	d = j
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+68))
	G = *(*int64)(unsafe.Add(a, uint32(e)+68))
	k = 76
	H = *(*int64)(unsafe.Add(a, uint32(e+k)))
	I = *(*int64)(unsafe.Add(a, uint32(l1+k)))
	if G^F|(H^I) != 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(e)+84))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+84))
	l = 92
	L = *(*int64)(unsafe.Add(a, uint32(e+l)))
	N = *(*int64)(unsafe.Add(a, uint32(l1+l)))
	if J^K|(L^N) != 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+136)))
	if E != 0 {
		goto h
	}
i:
	m.StepsLeft = c
	return d + 72
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if n != 0 {
		d = n
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto i
}
func Fn9364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, H, k, d, l, n, o, p, g, q, h, r, s, t, u, v int32
	var I, w, x, y, c, J, z, K, L, A, N, B, O, C, D, e int32
	var b, i, j, f, E, P, F int32
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G <= 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+240))
		if l1 < H {
			k = l1 - 1721424
			d = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i32_s(k), float64(4)), float64(1464)), float64(1461))))
			l = d - 1
			n = 2
			o = 0
			if o < d {
				p = int32(uint32(l) >> (uint(n) % 32))
			} else {
				p = int32(uint32(o-d)>>(uint(n)%32)) ^ -1
			}
			g = k - p + l*-365
			q = g + 1
			h = d & 3
			if h != 0 {
				r = 25873472
			} else {
				r = 25873440
			}
			if h != 0 {
				s = 2
			} else {
				s = 1
			}
			if h != 0 {
				t = 59
			} else {
				t = 60
			}
			if t <= g {
				u = s
			} else {
				u = 0
			}
			v = base.I32_div_s((u+g)*12+6, int32(367))
			I = int32(*(*int16)(unsafe.Add(a, uint32(r+v<<1))))
			e = v
			b = d
			i = q - I
			j = q
		} else {
			w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+158)))
			x = int32(*(*int8)(unsafe.Add(a, uint32(l0)+157)))
			y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+156)))
			c = *(*int32)(unsafe.Add(a, uint32(l0)+152))
			J = *(*int32)(unsafe.Add(a, uint32(l0)+244))
			if c != J {
				e = y
				b = c
				i = x
				j = w
			} else {
				if 0 < c {
					z = c - 1
					K = base.I32_div_u_s(z, int32(100))
					L = base.I32_div_u_s(z, int32(400))
					C = K
					D = L
				} else {
					A = 0 - c
					N = base.I32_div_u_s(A, int32(100))
					B = -1
					O = base.I32_div_u_s(A, int32(400))
					C = N ^ B
					D = O ^ B
				}
				e = y
				b = c
				i = x
				j = D + w - C + 2
			}
		}
		f = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
		E = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(E)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
		*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
		*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(E)
		P = base.B2i32(0 < b)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
		if 0 < b {
			F = b
		} else {
			F = f - b
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	} else {
	}
	return
}
func Fn9487(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, o, p, e, q, r, s, i, t, j, u, f, k, g, v int32
	var w, l int32
	var d int64
	var c float64
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n <= h {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	if l0 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 1313231360 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 1178881536 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+348)) = 0
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+156)) = e
	*(*uint8)(unsafe.Add(a, uint32(l2)+328)) = uint8(e)
	q = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	r = base.I32_div_s(q, int32(2))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if s != 0 {
		goto h
	}
	i = 20
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+152)) = i
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+368)))
	if t == 1 {
		goto j
	}
k:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+328)) = uint16(f)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+336)) = d
	*(*int32)(unsafe.Add(a, uint32(l2)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(l2)+364)) = f
	if base.I64_reinterpret_f64(l1) < d {
		goto l
	}
	c = l1
	g = h
m:
	if base.F64_ne(c, c) != 0 {
		goto n
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto o
	}
	if base.F64_eq(c, float64(0)) != 0 {
		goto a
	}
	l = l2 + 312
	m.StepsLeft = b - 1
	Fn9530(m, l, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, l)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	Fn9548(m, l0+8, l2+24, l3)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	m.StepsLeft = b
	return
h:
	i = r
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+360))
	if j != 25542640 {
		goto p
	}
q:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+368)) = uint8(u)
	goto k
p:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto q
l:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+328)) = uint8(k)
	c = base.F64_neg(l1)
	g = k
	goto m
n:
	v = g | 4
	*(*uint8)(unsafe.Add(a, uint32(l2)+328)) = uint8(v)
	goto a
o:
	w = g | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+328)) = uint8(w)
	goto a
}
func Fn9532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, D, ag, d, g, s, e, i, ah, ai, aj, ak, l, n int32
	var al, am, E, an, t, u, F, G, ao, H, ap, p, I, aq, ar, as int32
	var v, at, au, av, aw, ax, ay, h, f, j, w, az, aA, o, J, x int32
	var y, K, L, aB, aC, q, aD, aE, N, aF, aG, aH, aI, O int32
	var z, P, Q, aJ, r, R, S, k, T, U, aK, aL, V, aM, aN, A int64
	var W, X, Y, B, C, Z, aa, aO, ab, ac, ad int64
	_ = ah
	ae = m.G0
	c = ae - 112
	m.G0 = c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 1 {
		goto g
	}
h:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 34
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 36
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 3
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	g = c + 24
	s = m.G0
	e = s + -64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s + -47
	Q = *(*int64)(unsafe.Add(a, uint32(c+8)))
	i = base.I32_wrap_i64(int64(uint64(Q) >> 32))
	m.StepsLeft = b - 1
	ah = Fn8440(m, s+-56, base.I32_wrap_i64(Q), i, l2)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < ai {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i <= 34 {
		goto i
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, i+12)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = al
	aJ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aJ
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	E = 0
	if base.B2i32(am == E)|base.B2i32(n == 25542640) == E {
		goto k
	}
l:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	t = i
	u = l
d:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = t
	m.StepsLeft = b - 1
	Fn9895(m, u, aj, c+84)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if F&1 != 0 {
		goto m
	}
	if F == 0 {
		goto c
	}
	G = 16
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
c:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ao == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = e - -64
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ap {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = int32(*(*int8)(unsafe.Add(a, uint32(p)+8)))
	if I < 0 {
		goto o
	}
	v = I
p:
	if v&48 != 0 {
		goto q
	}
	if v&64 != 0 {
		goto r
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ax == 0 {
		goto s
	}
t:
	r = 0
	h = *(*int32)(unsafe.Add(a, uint32(c+24)))
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f <= 16 {
		goto u
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 0 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f <= o {
		goto w
	}
	J = f << 1
	m.StepsLeft = b - 1
	x = Fn1061(m, J)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o != 0 {
		goto x
	}
y:
	K = f - o
	if K != 0 {
		goto z
	}
A:
	if y != 25542640 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x
	L = J
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = L
w:
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC <= 0 {
		goto b
	}
	q = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q+h+9))))
	*(*uint8)(unsafe.Add(a, uint32(aD+q))) = uint8(aE)
	N = q + 1
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if N < aF {
		q = N
		goto E
	}
b:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aH
	m.StepsLeft = b - 1
	Fn9517(m, l0)
	a = m.M
	b = m.StepsLeft
a:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if aI == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c + 112
	m.StepsLeft = b
	return l0
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if D != 25542640 {
		goto F
	}
G:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(ag)
	goto h
F:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto G
i:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	t = 34
	u = ak
	goto d
j:
	t = i
	u = n
	goto d
k:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	G = 65808
	goto n
o:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	ar = aq | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	v = as
	goto p
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	au = at | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(au)
	goto a
r:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	aw = av | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aw)
	goto a
s:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if ay == 1 {
		goto a
	}
	goto t
u:
	if f <= 0 {
		goto H
	}
	R = base.I64_extend_i32_u(f)
	S = R & 3
	if 4 <= uint32(f) {
		goto I
	}
	Y = r
	B = r
J:
	w = base.I32_wrap_i64(B) + h + 9
	C = B << 2
	Z = Y
	aa = S
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
	ab = aO<<(uint(C)%64) | Z
	ac = aa - 1
	if ac != 0 {
		w = w + 1
		C = C + 4
		Z = ab
		aa = ac
		goto K
	}
	ad = ab
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ad
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto b
I:
	j = h + 12
	k = 0
	T = r
	U = r
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(j-3))))
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(j-2))))
	V = 4
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	A = aK<<(uint(k)%64) | T | aL<<(uint(k+V)%64) | aM<<(uint(k+8)%64) | aN<<(uint(k+12)%64)
	W = U + V
	X = k + 16
	if R<<2&8589934576 != X {
		j = j + 4
		k = X
		T = A
		U = W
		goto M
	}
	if S == 0 {
		ad = A
		goto L
	}
	Y = A
	B = W
	goto J
v:
	m.StepsLeft = b - 1
	aA = Fn1063(m, 1, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aA
	L = f
	goto D
x:
	base.MemoryCopy(m, x, y, o)
	goto y
z:
	base.MemoryFill(m, o+x, int32(0), K)
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto C
}
func Fn9621(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, o, C, g, p, e, h, D, E, F, q, r int32
	var d, s, G, H, I, J, K, L, N, O, P, t, u, f, i, v int32
	var w, x, Q, R, y, z, S, T, U, V, W, X, A, B int32
	_, _ = J, U
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = j<<2 + l0
	l = 12
	c = *(*int32)(unsafe.Add(a, uint32(k+l)))
	n = l0 + l
	if c != 0 {
		goto b
	}
	o = n
c:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	g = k + 8
	p = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 <= h {
		goto a
	}
	if C <= h {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	b = m.StepsLeft
a:
	q = 1
	r = p - q
	if q < r {
		g = g - 4
		p = r
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = d - 1
	if c == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	b = m.StepsLeft
h:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0+s<<1+60))))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+60))
	m.StepsLeft = b - 1
	t = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l1, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	if 2 <= d {
		goto i
	}
j:
	m.StepsLeft = b
	return
b:
	o = c + 8
	goto c
e:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if h <= D {
		goto a
	}
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0+s<<2+40)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+68))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l1, G, 1)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	u = 1
	f = d<<2 + l0 + 32
	i = d<<(uint(u)%32) + l0 + 56
	v = t
	w = d - u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(f-24)))
	if x == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = v - R
	z = 0
m:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+68))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l1, y, z)
	a = m.M
	b = m.StepsLeft
	V = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+60))
	m.StepsLeft = b - 1
	A = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l1, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	B = w - 1
	if 0 < B {
		f = f - 4
		i = i - 2
		v = A
		w = B
		goto k
	}
	goto j
l:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	y = Q
	z = 1
	goto m
}
func Fn9741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, u, j, v, w, c, x, g, k, y, d, z, A, l, B int32
	var h, n, C, o, p, i, q, f, r, D, s, E int32
	var F int64
	_ = v
	t = l2
	e = 0
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25886640
	j = 4
	m.StepsLeft = b - 1
	v = Fn8750(m, l0+j, l1+j, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = -4294967296
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(t)
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = F
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = w
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if c&17 != 0 {
		g = e
		goto a
	}
	if c&2 != 0 {
		g = l0 + 10
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = x
a:
	k = 65279
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < 0 {
		goto d
	}
	d = c >> 5
e:
	if d == 0 {
		h = k
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if z != 0 {
		goto f
	}
	if d == 1 {
		h = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&2 != 0 {
		goto g
	}
	l = A
h:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	h = B - 256
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	m.StepsLeft = b
	return l0
f:
	if d == 1 {
		i = 65535
		goto c
	}
	n = 2
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&n != 0 {
		goto i
	}
	o = C
j:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if p != 0 {
		i = p
		goto c
	}
	f = n
	r = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if d <= r {
		goto l
	}
	if uint32(d) <= uint32(f) {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&2 != 0 {
		goto n
	}
	s = D
o:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1+s))))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = E - 256
	m.StepsLeft = b
	return l0
d:
	d = y
	goto e
g:
	l = l0 + 10
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i - 256
	q = i - 253
	f = q
	r = q
	goto k
i:
	o = l0 + 10
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	m.StepsLeft = b
	return l0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 65279
	m.StepsLeft = b
	return l0
n:
	s = l0 + 10
	goto o
}
func Fn9789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, V, e, W, X, g, i, Y, v, Z, aa, ab, o, j, w, ac int32
	var k, ad, ae, h, l, af, x, ag, ah, ai, y, d, p, aj, z, A int32
	var ak, al, am, an, B, c, ao, ap, C, aq, ar, as, at, D, au, av int32
	var E, aw, F, G, n, q, ax, ay, H, I, az, r, J, aA, aB, K int32
	var L, aC, N, aD, aE, O, aF, P, aG, Q, f, R, s, S, T, aH int32
	var U, t, aI int32
	_, _ = av, aI
	u = 0
	V = m.G0
	e = V + -64
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch X {
	case 0, 3:
		goto i
	case 1, 4:
		goto j
	case 2:
		v = u
		goto g
	case 5, 6:
		goto k
	case 7, 8:
		goto l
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
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	o = 0
	j = l0 + 264
	m.StepsLeft = b - 1
	Fn9831(m, W, 1, v, Z, aa, ab, o, j)
	a = m.M
	b = m.StepsLeft
	w = l0 + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	m.StepsLeft = b - 1
	k = Fn9732(m, j, l1, l2, w, ac, l4)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch ae {
	case 0, 3:
		goto n
	case 1, 4:
		goto o
	case 2:
		x = o
		goto h
	case 5, 6:
		goto p
	case 7, 8:
		goto q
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
g:
	goto m
c:
	Y = *(*int32)(unsafe.Add(a, uint32(i+g<<2)))
	v = Y
	goto g
l:
	if 4 <= uint32(g) {
		goto a
	}
	i = 25888364
	goto c
k:
	if 4 <= uint32(g) {
		goto a
	}
	i = 25888348
	goto c
j:
	if 4 <= uint32(g) {
		goto a
	}
	i = 25888332
	goto c
i:
	if 4 <= uint32(g) {
		goto a
	}
	i = 25888316
	goto c
r:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	y = 0
	m.StepsLeft = b - 1
	Fn9831(m, ad, o, x, ag, ah, ai, y, j)
	a = m.M
	b = m.StepsLeft
	d = l2 + k
	p = l3 + k
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	m.StepsLeft = b - 1
	z = Fn9732(m, j, l1, p, w, aj, l4)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		f = y
		goto d
	}
	an = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	B = 0
	c = B + (d - p)
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B < ao {
		goto e
	}
	if 0 < c {
		goto s
	}
	E = 0 - c
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	F = aw + d
	G = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	n = d - c
	q = (G - n) << 1
	if q != 0 {
		goto t
	}
	r = G
u:
	if n != r {
		goto v
	}
	N = n
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = N + c
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aD&4 == 0 {
		f = c
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = aE - 4
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aF - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		f = c
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = aG - 4
	if Q == 25542640 {
		f = c
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	f = c
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = 0
	S = f + p
	T = S - d
	if base.B2i32(k <= s)|base.B2i32(T <= s) == s {
		goto x
	}
	U = u
y:
	t = 0
	if base.B2i32(z <= t)|base.B2i32(T <= t) == t {
		goto z
	}
A:
	m.G0 = e - -64
	m.StepsLeft = b
	return z + k + f
h:
	goto r
f:
	af = *(*int32)(unsafe.Add(a, uint32(l+h<<2)))
	x = af
	goto h
q:
	if 4 <= uint32(h) {
		goto b
	}
	l = 25888364
	goto f
p:
	if 4 <= uint32(h) {
		goto b
	}
	l = 25888348
	goto f
o:
	if 4 <= uint32(h) {
		goto b
	}
	l = 25888332
	goto f
n:
	if 4 <= uint32(h) {
		goto b
	}
	l = 25888316
	goto f
s:
	if d != 0 {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	C = ap - c
	if !(C < 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+124)) = C
		aq = *(*int32)(unsafe.Add(a, uint32(l1)+128))
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = aq + c
		goto e
	}
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if d != ar {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if at != 0 {
		goto D
	}
	D = 40
E:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if !(D-(au+d) < c) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = d + c
		goto e
	}
C:
	m.StepsLeft = b - 1
	av = Fn9499(m, l1, d, c, l4)
	a = m.M
	b = m.StepsLeft
	goto e
D:
	D = as
	goto E
t:
	if q != 0 {
		goto F
	}
G:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	r = az
	goto u
F:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ay != 0 {
		goto H
	}
	H = l1 + 4
I:
	I = F<<1 + H
	base.MemoryCopy(m, I, I+E<<1, q)
	goto G
H:
	H = ax
	goto I
v:
	J = r - n
	if J != 0 {
		goto J
	}
K:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	N = aC
	goto w
J:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aB != 0 {
		goto L
	}
	K = l1 + 84
M:
	L = K + F
	base.MemoryCopy(m, L, L+E, J)
	goto K
L:
	K = aA
	goto M
x:
	m.StepsLeft = b - 1
	aH = Fn9760(m, l1, d, 0, R, l4)
	a = m.M
	b = m.StepsLeft
	U = aH
	goto y
z:
	m.StepsLeft = b - 1
	aI = Fn9760(m, l1, S+U, 1, R, l4)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn9980(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var H, f, r, I, h, b, J, s, d, K, L, N, O, P, t, Q int32
	var i, u, R, v, j, w, x, y, e, z, S, k, A, T, B, l int32
	var n, o, C, D, E, p, F, q, G, g int32
	H = m.G0
	f = H - 16
	m.G0 = f
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if r&1 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = base.I32_extend16_s(r)
	if h < 0 {
		goto f
	}
	b = h >> 5
g:
	if b <= 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h&2 != 0 {
		goto h
	}
	s = J
i:
	d = b>>31&b<<1 + s
	if d == 25893106 {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if K != 111 {
		goto b
	}
	if uint32(b) < 2 {
		goto a
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if L != 116 {
		goto b
	}
	if b == 2 {
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if N != 104 {
		goto b
	}
	if uint32(b) < 4 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if O != 101 {
		goto b
	}
	if b == 4 {
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if P == 114 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 25893106
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t != 0 {
		goto k
	}
l:
	g = 0
d:
	m.G0 = f + 16
	m.StepsLeft = c
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25893106
	if b == 5 {
		g = 1
		goto d
	}
	goto j
f:
	b = I
	goto g
h:
	s = l1 + 6
	goto i
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if i&2 != 0 {
		goto m
	}
	u = Q
n:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = base.I32_extend16_s(i)
	if v < 0 {
		goto o
	}
	j = v >> 5
p:
	w = 1
	x = j << (uint(w) % 32)
	y = i & w
	e = t
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if z&1 != 0 {
		goto r
	}
	if y != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = base.I32_extend16_s(z)
	if k < 0 {
		goto s
	}
	A = k >> 5
t:
	if A != j {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if k&2 != 0 {
		goto u
	}
	B = T
v:
	l = 0
	if x == l {
		q = l
		goto e
	}
	n = B
	o = u
	C = x
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if D == E {
		goto x
	}
	q = D - E
e:
	if q != 0 {
		goto c
	}
	g = 1
	goto d
m:
	u = l1 + 6
	goto n
o:
	j = R
	goto p
c:
	G = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if G != 0 {
		e = G
		goto q
	}
	goto l
r:
	if y == 0 {
		goto c
	}
	g = 1
	goto d
s:
	A = S
	goto t
u:
	B = e + 10
	goto v
x:
	p = 1
	F = C - p
	if F != 0 {
		n = n + p
		o = o + p
		C = F
		goto w
	}
	q = l
	goto e
}
func Fn9981(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, af, c, ag, F, ah, e, ai, aj, ak, G, H, al, f, am, an int32
	var ao, w, ap, aq, ar, as, at, au, av, aw, ax, ay, g, az, q, I int32
	var aA, x, h, aB, J, k, aC, aD, aE, aF, aG, K, aH, y, L, aI int32
	var N, z, O, P, l, Q, aJ, A, R, aK, S, aL, T, r, aM, aN int32
	var aO, aP, i, aQ, s, U, aR, B, j, aS, V, n, aT, aU, aV, aW int32
	var aX, W, aY, C, X, aZ, Y, D, Z, aa, o, ab, a0, E, ac, a1 int32
	var ad, a2, ae, t, a3, u, a4, a5, v, a6, a7, p int32
	d = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if l0 == l1 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < ag {
		p = d
		goto e
	}
	m.StepsLeft = b - 1
	F = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		p = d
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	e = Fn9979(m, F, ah, c+12)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < ai {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < G {
		goto n
	}
	m.StepsLeft = b - 1
	H = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	f = Fn9979(m, H, al, c+12)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < am {
		goto p
	}
	w = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, w)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, w)
	a = m.M
	b = m.StepsLeft
	if ar != au {
		u = d
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+32))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32, int32))(m, e, w)
	a = m.M
	b = m.StepsLeft
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	m.StepsLeft = b - 1
	g = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32, int32))(m, f, c+12)
	a = m.M
	b = m.StepsLeft
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	m.StepsLeft = b - 1
	i = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, c+12)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = base.B2i32(a3 <= 0)
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	v = u
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	p = v
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
l:
	p = 1
	goto e
m:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	p = d
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	v = d
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	v = d
	goto i
p:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	v = d
	goto i
r:
	az = m.G0
	q = az - 16
	m.G0 = q
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if I&1 != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = base.I32_extend16_s(I)
	if x < 0 {
		goto u
	}
	h = x >> 5
v:
	if h <= 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if x&2 != 0 {
		goto w
	}
	J = aB
x:
	k = h>>31&h<<1 + J
	if k == 25893106 {
		goto a
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aC != 111 {
		goto c
	}
	if uint32(h) < 2 {
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if aD != 116 {
		goto c
	}
	if h == 2 {
		goto a
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if aE != 104 {
		goto c
	}
	if uint32(h) < 4 {
		goto a
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if aF != 101 {
		goto c
	}
	if h == 4 {
		goto a
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	if aG == 114 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 25893106
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K != 0 {
		goto z
	}
A:
	r = 0
j:
	m.G0 = q + 16
	if r != 0 {
		goto q
	}
	u = d
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 25893106
	if h == 5 {
		r = 1
		goto j
	}
	goto y
u:
	h = aA
	goto v
w:
	J = g + 6
	goto x
z:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if y&2 != 0 {
		goto B
	}
	L = aH
C:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = base.I32_extend16_s(y)
	if N < 0 {
		goto D
	}
	z = N >> 5
E:
	O = 1
	P = y & O
	l = K
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	if Q&1 != 0 {
		goto G
	}
	if P != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = base.I32_extend16_s(Q)
	if A < 0 {
		goto H
	}
	R = A >> 5
I:
	if R != z {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A&2 != 0 {
		goto J
	}
	S = aK
K:
	m.StepsLeft = b - 1
	aL = Fn1011(m, S, L, z<<(uint(O)%32))
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto f
	}
	r = 1
	goto j
B:
	L = g + 6
	goto C
D:
	z = aI
	goto E
f:
	T = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if T != 0 {
		l = T
		goto F
	}
	goto A
G:
	if P == 0 {
		goto f
	}
	r = 1
	goto j
H:
	R = aJ
	goto I
J:
	S = l + 10
	goto K
t:
	aQ = m.G0
	s = aQ - 16
	m.G0 = s
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if U&1 != 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	B = base.I32_extend16_s(U)
	if B < 0 {
		goto L
	}
	j = B >> 5
M:
	if j <= 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if B&2 != 0 {
		goto N
	}
	V = aS
O:
	n = j>>31&j<<1 + V
	if n == 25893106 {
		goto b
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if aT != 111 {
		goto d
	}
	if uint32(j) < 2 {
		goto b
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if aU != 116 {
		goto d
	}
	if j == 2 {
		goto b
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if aV != 104 {
		goto d
	}
	if uint32(j) < 4 {
		goto b
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if aW != 101 {
		goto d
	}
	if j == 4 {
		goto b
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(n)+8)))
	if aX == 114 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 25893106
P:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W != 0 {
		goto Q
	}
R:
	t = 0
k:
	m.G0 = s + 16
	if t != 0 {
		goto s
	}
	u = d
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 25893106
	if j == 5 {
		t = 1
		goto k
	}
	goto P
L:
	j = aR
	goto M
N:
	V = i + 6
	goto O
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if C&2 != 0 {
		goto S
	}
	X = aY
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = base.I32_extend16_s(C)
	if Y < 0 {
		goto U
	}
	D = Y >> 5
V:
	Z = 1
	aa = C & Z
	o = W
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	if ab&1 != 0 {
		goto X
	}
	if aa != 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	E = base.I32_extend16_s(ab)
	if E < 0 {
		goto Y
	}
	ac = E >> 5
Z:
	if ac != D {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if E&2 != 0 {
		goto aa
	}
	ad = a1
ab:
	m.StepsLeft = b - 1
	a2 = Fn1011(m, ad, X, D<<(uint(Z)%32))
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto g
	}
	t = 1
	goto k
S:
	X = i + 6
	goto T
U:
	D = aZ
	goto V
g:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if ae != 0 {
		o = ae
		goto W
	}
	goto R
X:
	if aa == 0 {
		goto g
	}
	t = 1
	goto k
Y:
	ac = a0
	goto Z
aa:
	ad = o + 10
	goto ab
}
func Fn10032(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, e, r, s, f, t, u, g, v, w, h, x, y, i int32
	var z, A, j, B, C, l, n, o, k, D, E, c int32
	d = *(*int32)(unsafe.Add(a, _consts[82]))
	if d != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		m.StepsLeft = b - 1
		m.T0[q].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[82])) = 0
	} else {
	}
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	if e != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		s = *(*int32)(unsafe.Add(a, uint32(r)+4))
		m.StepsLeft = b - 1
		m.T0[s].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[83])) = 0
	} else {
	}
	f = *(*int32)(unsafe.Add(a, _consts[84]))
	if f != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(f)))
		u = *(*int32)(unsafe.Add(a, uint32(t)+4))
		m.StepsLeft = b - 1
		m.T0[u].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[84])) = 0
	} else {
	}
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	if g != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(g)))
		w = *(*int32)(unsafe.Add(a, uint32(v)+4))
		m.StepsLeft = b - 1
		m.T0[w].(func(*base.Module, int32))(m, g)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[85])) = 0
	} else {
	}
	h = *(*int32)(unsafe.Add(a, _consts[86]))
	if h != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(h)))
		y = *(*int32)(unsafe.Add(a, uint32(x)+4))
		m.StepsLeft = b - 1
		m.T0[y].(func(*base.Module, int32))(m, h)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[86])) = 0
	} else {
	}
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	if i != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(i)))
		A = *(*int32)(unsafe.Add(a, uint32(z)+4))
		m.StepsLeft = b - 1
		m.T0[A].(func(*base.Module, int32))(m, i)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[87])) = 0
	} else {
	}
	j = *(*int32)(unsafe.Add(a, _consts[88]))
	if j != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(j)))
		C = *(*int32)(unsafe.Add(a, uint32(B)+4))
		m.StepsLeft = b - 1
		m.T0[C].(func(*base.Module, int32))(m, j)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[88])) = 0
	} else {
	}
	l = *(*int32)(unsafe.Add(a, _consts[89]))
	if l != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, l)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	n = *(*int32)(unsafe.Add(a, _consts[90]))
	if n != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	if o != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, o)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(a, _consts[92]))
	if k != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(k)))
		E = *(*int32)(unsafe.Add(a, uint32(D)+4))
		m.StepsLeft = b - 1
		m.T0[E].(func(*base.Module, int32))(m, k)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[92])) = 0
	} else {
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = c
	*(*int32)(unsafe.Add(a, _consts[91])) = c
	*(*int32)(unsafe.Add(a, _consts[89])) = c
	*(*int32)(unsafe.Add(a, _consts[93])) = c
	m.StepsLeft = b
	return 1
}
func Fn10210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, k, y, l, f, h, i, n, z, j, A, e, o, p, B int32
	var C, D, E, q, d, F, g, r, G, s, H, t, I, J, u, K int32
	var v, L, w int32
	x = m.G0
	c = x + -64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if k == y {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	e = A
a:
	if e != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = 0
e:
	p = l0 + l1<<2 + 80
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = l2
h:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	l = k + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l
	f = l << 2
	h = 25542640
	i = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if i == h {
		goto i
	}
	if f == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	z = Fn1064(m, i, f)
	a = m.M
	b = m.StepsLeft
	j = z
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = j
	e = j
	goto a
i:
	if f == 0 {
		j = h
		goto k
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = n
	e = n
	goto a
j:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 25542640
	e = h
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = o + 1
	*(*int32)(unsafe.Add(a, uint32(e+o<<2))) = l2
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	D = *(*int32)(unsafe.Add(a, uint32(C)+168))
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	q = 0
	m.StepsLeft = b - 1
	d = Fn8750(m, c, D+4, q)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if g < q {
		goto l
	}
	r = g >> 5
m:
	if r != 0 {
		goto n
	}
	t = 65535
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	if g&4 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = J - 4
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	v = K - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = L - 4
	if w == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
b:
	if t != I {
		goto h
	}
	goto g
l:
	r = F
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g&2 != 0 {
		goto p
	}
	s = G
q:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	t = H
	goto o
p:
	s = d + 6
	goto q
}
func Fn10211(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, V, h, aN, k, y, aO, W, aP, X, Y, z, n, Z, aQ, A int32
	var aa, e, o, ab, aR, aS, ac, ad, B, aT, ae, af, ag, C, D, E int32
	var ah, aU, F, f, c, G, aV, aW, aX, H, aY, aZ, a0, I, J, ai int32
	var aj, a1, a2, p, g int32
	var ak, q, al, l, am, an float64
	var ao, i, r, ap, s, K, aq, L, ar, as, at, t, N, au, O, av int64
	var aw, d, ax, u, P, ay, az, a3, aA, v, aB, aC, aD, Q, a4, R int64
	var aE, w, aF, aG, a5, j, x, aH, S, aI, T, aJ, aK, aL, U, a6 int64
	var a7, a8 int64
	_, _ = aP, aU
	if 64 <= l4 {
		goto i
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aM != 0 {
		goto j
	}
	if l1 < 0 {
		goto k
	}
	j = l1
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 0 < af {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	p = a2
c:
	if p == 0 {
		goto b
	}
	g = p
a:
	m.StepsLeft = b - 1
	Fn10223(m, g, l1, l2, l3, l4+1, l5)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 27
	m.StepsLeft = b
	return
j:
	ak = base.F64_convert_i64_s(l1)
	V = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int64)(unsafe.Add(a, uint32(aN)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 2 <= uint32(k) {
		goto n
	}
	v = ao
o:
	q = base.F64_add(base.F64_mul(ak, base.F64_convert_i64_s(v)), float64(0.5))
	if uint64(base.I64_reinterpret_f64(q)&9223372036854775807) <= 9218868437227405312 {
		goto p
	}
	aD = 0
q:
	if k == 0 {
		e = V
		goto d
	}
	z = h
	Q = 18014398509481984
	n = 0
	Z = V
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	a4 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	R = base.I64_rem_s(a4*aD, v)
	aE = v - R
	if aE < R {
		goto s
	}
	w = R
t:
	if Q <= w {
		aF = Q
		A = Z
		goto e
	}
	if base.B2i32(w == 0) == 0 {
		aF = w
		A = n
		goto e
	}
	e = n
d:
	o = e + 1
	if uint32(k) <= uint32(o) {
		B = e
		goto f
	}
	ab = 2
	aR = *(*int32)(unsafe.Add(a, uint32(h+o<<(uint(ab)%32))))
	aG = *(*int64)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(h+e<<(uint(ab)%32))))
	a5 = *(*int64)(unsafe.Add(a, uint32(aS)))
	if aG != a5 {
		B = e
		goto f
	}
	an = base.F64_mul(ak, base.F64_convert_i64_s(aG))
	if base.F64_ge(an, float64(2)) != 0 {
		goto u
	}
	ac = e
v:
	if base.F64_lt(an, float64(0.5)) != 0 {
		goto w
	}
	ad = ac
x:
	B = ad
f:
	aT = *(*int32)(unsafe.Add(a, uint32(h+B<<2)))
	p = aT
	goto c
n:
	i = ao
	y = 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+y<<2)))
	r = *(*int64)(unsafe.Add(a, uint32(aO)))
	if base.I32_wrap_i64(r|i)&1 != 0 {
		goto z
	}
	s = i
	K = r
	aq = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	ar = aq + L
	as = K >> (uint(L) % 64)
	at = s >> (uint(L) % 64)
	if (K|s)&2 == 0 {
		s = at
		K = as
		aq = ar
		goto A
	}
	t = at
	N = as
	au = ar
	W = base.B2i32(s&2 == 0)
B:
	if W != 0 {
		goto C
	}
	O = 0 - N
D:
	if base.B2i32(O == 0) == 0 {
		goto E
	}
	az = t
F:
	a3 = base.I64_div_s(i, az<<(uint(au)%64))
	aA = a3 * r
	X = y + 1
	if X != k {
		i = aA
		y = X
		goto y
	}
	v = aA
	goto o
z:
	ap = 0
	t = i
	N = r
	au = ap
	W = base.B2i32(i&1 == ap)
	goto B
C:
	O = t
	goto D
E:
	av = t
	aw = N
	d = O
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	if d&ax == 0 {
		d = d >> (uint(ax) % 64)
		goto g
	}
	aP = base.B2i32(0 < d)
	if 0 < d {
		goto G
	}
	u = av
H:
	if 0 < d {
		goto I
	}
	P = 0 - d
J:
	ay = u - P
	if ay != 0 {
		av = u
		aw = P
		d = ay
		goto g
	}
	az = u
	goto F
G:
	u = d
	goto H
I:
	P = aw
	goto J
p:
	al = float64(-1.8014398509481984e+16)
	if base.F64_lt(q, al) != 0 {
		l = al
		goto h
	}
	if base.F64_gt(q, float64(1.8014398509481984e+16)) == 0 {
		l = q
		goto h
	}
	l = float64(1.8014398509481984e+16)
h:
	Y = base.F64_lt(l, float64(0))
	if Y != 0 {
		goto K
	}
	am = l
L:
	aB = base.I64_trunc_sat_f64_s(base.F64_floor(am))
	if Y != 0 {
		goto M
	}
	aC = aB
N:
	aD = aC
	goto q
K:
	am = base.F64_neg(l)
	goto L
M:
	aC = 0 - aB
	goto N
O:
	e = A
	goto d
e:
	aa = n + 1
	if k != aa {
		z = z + 4
		Q = aF
		n = aa
		Z = A
		goto r
	}
	goto O
s:
	w = aE
	goto t
u:
	ac = o
	goto v
w:
	ad = o
	goto x
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ae != 0 {
		g = ae
		goto a
	}
	j = 0 - l1
	goto l
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	C = 0
	D = af
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(uint32(C+D) >> 1)
	ah = *(*int32)(unsafe.Add(a, uint32(ag+E<<2)))
	x = *(*int64)(unsafe.Add(a, uint32(ah)))
	if x == j {
		g = ah
		goto a
	}
	aU = base.B2i32(j < x)
	if j < x {
		goto Q
	}
	F = E + 1
R:
	if j < x {
		goto S
	}
	f = D
T:
	if F < f {
		C = F
		D = f
		goto P
	}
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(ag+f<<2-4)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if G != 0 {
		goto U
	}
V:
	H = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if H == 0 {
		g = c
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+56))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		g = c
		goto a
	}
W:
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if I&1 != 0 {
		goto X
	}
	S = 1
Y:
	if 2 <= uint32(I) {
		goto Z
	}
	U = S
aa:
	a6 = base.I64_rem_s(j, U)
	if a6 != 0 {
		g = c
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(c)))
	a8 = base.I64_rem_s(a7, U)
	if a8 == 0 {
		g = c
		goto a
	}
	if f == 1 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aj == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aj+f<<2-8)))
	p = a1
	goto c
Q:
	F = C
	goto R
S:
	f = E
	goto T
U:
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+56))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		goto W
	}
	goto V
X:
	S = aH
	goto Y
Z:
	J = I
	aI = S
	T = aH
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = T * T
	if J&2 != 0 {
		goto ac
	}
	aK = 1
ad:
	aL = aK * aI
	ai = J & 65535
	if 3 < uint32(ai) {
		J = int32(uint32(ai) >> 1)
		aI = aL
		T = aJ
		goto ab
	}
	U = aL
	goto aa
ac:
	aK = aJ
	goto ad
}
func Fn10437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, c, X, Y, x, h, i, j, y, z, e, A, p, Z, aa int32
	var k, ab, q, ac, ad, f, l, B, r, C, ae, D, af, ag, E, s int32
	var n, t, F, G, H, ah, I, J, K, L, N, u, O, P, Q, R int32
	var ai, S, v, o, T, aj, w, ak, U, al, am, an, ao, ap, aq, ar int32
	var as, g, V int32
	d = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+44))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32, int32))(m, c+8, l2, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d < x {
		goto d
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	h = d
	i = d
	j = x
	y = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(ab+i)))
	if 0 <= q {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = k
	l = ad + q&2147483647
a:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af+i)))
	E = ag
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = E
	s = l
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = s + 1
	t = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	F = t & 255
	if base.B2i32(F == 32)|base.B2i32(4294967290 < uint32(t-14)) != 0 {
		s = n
		goto k
	}
	G = 1
	switch F - 43 {
	case 0:
		H = G
		goto c
	default:
	case 2:
		goto l
	}
	I = n - 1
	J = t
	K = G
m:
	L = 0
	N = J - 48
	if uint32(N) <= 9 {
		goto n
	}
	v = L
o:
	if K != 0 {
		goto p
	}
	o = v
q:
	if o < -2 {
		g = j
		goto b
	}
	T = o + 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj <= T {
		g = j
		goto b
	}
	w = T * 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = w + ak
	al = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if al != 0 {
		g = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = o
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+4, l4)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ap+w)+8)) = ao
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aq+w)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = as
b:
	V = y + 1
	if V < g {
		h = h + 2
		i = i + 4
		j = g
		y = V
		goto f
	}
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(z+h))))
	if !(p < A) {
		aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = e
		l = aa + p - A
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = e
	l = Z + p
	goto a
h:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = k
	l = ac + q
	goto a
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(B+h))))
	C = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if C <= r {
		goto r
	}
	D = r
s:
	E = D | 1610612736
	goto j
r:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+28))
	D = ae + (r - C)
	goto s
c:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	I = n
	J = ah
	K = H
	goto m
l:
	H = 0
	goto c
n:
	u = I + 1
	O = N
	P = L
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 10
	R = P*Q - O
	ai = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	S = ai - 48
	if uint32(S) < uint32(Q) {
		u = u + 1
		O = S
		P = R
		goto t
	}
	v = R
	goto o
p:
	o = 0 - v
	goto q
}
func Fn10566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, F, o, p, G, q, d, r, H, x, c, y, f, s, z int32
	var t, I, J, K, u, L, g, h, A, N, i, B, C, v, O, j int32
	var k, D, l, w, E int32
	_ = O
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if o < 0 {
		goto d
	}
	p = o >> 5
e:
	if uint32(p) <= uint32(n) {
		c = 65535
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if o&2 != 0 {
		goto f
	}
	q = G
g:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(q+n<<1))))
	if d&64512 == 55296 {
		goto h
	}
i:
	if d&63488 != 55296 {
		c = d
		goto a
	}
	E = 0
j:
	m.StepsLeft = b
	return E
a:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y == 0 {
		goto k
	}
	t = y
l:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, t, c)
	a = m.M
	b = m.StepsLeft
	w = K
c:
	E = base.B2i32(w != 0)
	goto j
d:
	p = F
	goto e
m:
	if r == p {
		c = d
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(q+r<<1))))
	if x&64512 != 56320 {
		c = d
		goto a
	}
	c = d<<10 + x - 56613888
	goto a
f:
	q = e + 6
	goto g
h:
	r = n + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r < H {
		goto m
	}
	goto i
n:
	if 1114111 < c {
		w = 0
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if c < L {
		l = 0
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = g - 1
	A = 2
	if base.B2i32(g == A)|base.B2i32(g < A) != 0 {
		l = h
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+g<<2-8)))
	if N <= c {
		l = h
		goto b
	}
	i = int32(uint32(h) >> 1)
	B = 0
	C = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u+i<<2)))
	O = base.B2i32(c < v)
	if c < v {
		goto p
	}
	j = i
q:
	if c < v {
		goto r
	}
	k = C
s:
	D = int32(uint32(j+k) >> 1)
	if j != D {
		i = D
		B = j
		C = k
		goto o
	}
	l = k
b:
	w = l & 1
	goto c
k:
	f = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if s == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if z == 0 {
		f = s + 4
		goto t
	}
	t = z
	goto l
p:
	j = B
	goto q
r:
	k = i
	goto s
}
func Fn10641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, n, x, o, p, h, i, j, y, z, A, B, g, C, D int32
	var q, c, r, E, k, F, s, t, d, l, G, H, u, v, e int32
	f = 0
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < w {
		e = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if x == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o <= 0 {
		e = 1
		goto a
	}
	p = o
e:
	h = f
	i = f
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if y != 0 {
		goto g
	}
	g = j
h:
	if g == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if C&D == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto j
	}
	t = q
k:
	m.StepsLeft = b - 1
	d = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto l
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = b - 1
	Fn8933(m, t, d, l3)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l < G {
		e = l
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 <= H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
b:
	u = 1
	v = h + u
	if p != v {
		h = v
		i = i + 4
		goto f
	}
	e = u
a:
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b
	return 1
d:
	p = 1
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(z <= h) {
		A = *(*int32)(unsafe.Add(a, uint32(j)+12))
		B = *(*int32)(unsafe.Add(a, uint32(A+i)))
		g = B
		goto h
	}
	m.StepsLeft = b
	return 1
i:
	m.StepsLeft = b
	return 1
j:
	m.StepsLeft = b - 1
	c = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto m
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 6414
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857440
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if F <= k {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn8930(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
m:
	r = 0
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r < E {
		e = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	t = c
	goto k
n:
	m.StepsLeft = b - 1
	s = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if s != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return 0
}
func Fn10877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var P, Q, i, l, f, n, B, o, C, p, g, e, h, D, q, E int32
	var j, F, d, R, G, H, r, k, I, c, s, t, u, J, S, v int32
	var T, w, U, K, x, y, L, z, N, O, A int32
	P = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	Q = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	l = l0
	n = l1
	o = P
	p = Q
	i = l
	f = n
	B = o
	C = p
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = base.I32_extend16_s(B)
	e = int32(*(*int16)(unsafe.Add(b, uint32(f)+2)))
	h = base.I32_extend16_s(C) + g
	D = int32(*(*int16)(unsafe.Add(b, uint32(f))))
	q = D + e
	if h < q {
		l = f
		n = i
		o = e
		p = D
		i = l
		f = n
		B = o
		C = p
		goto d
	}
	E = 1
	j = int32(*(*int16)(unsafe.Add(b, uint32(l2)+2)))
	F = int32(*(*int16)(unsafe.Add(b, uint32(l2))))
	d = j + F
	if h+E < d {
		goto e
	}
	if d < h {
		A = E
		goto a
	}
	if q <= g {
		goto f
	}
g:
	R = int32(*(*uint16)(unsafe.Add(b, uint32(i)+2)))
	if e < g {
		goto h
	}
	G = R
i:
	H = base.I32_extend16_s(G)
	if j < H {
		goto j
	}
	r = H
k:
	if d <= r {
		goto l
	}
	k = 2
	I = d << (uint(k) % 32)
	c = d
	s = i + I - g<<(uint(k)%32)
	t = l2 + F<<(uint(k)%32)
	u = f + I - e<<(uint(k)%32)
	J = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c <= g {
		v = 0
		goto b
	}
	if h < c {
		v = 0
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(s)))
	v = S
b:
	if c <= e {
		w = 0
		goto c
	}
	if q < c {
		w = 0
		goto c
	}
	T = *(*int32)(unsafe.Add(b, uint32(u)))
	w = T
c:
	if base.B2i32(c <= j)|base.B2i32(d < c) != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(b, uint32(t)))
	K = U
o:
	x = K + J
	y = v + w
	if uint32(x) < uint32(y) {
		goto p
	}
	L = x - y
	if 1 < uint32(L) {
		goto q
	}
	z = 4
	N = c - 1
	if r < N {
		c = N
		s = s - z
		t = t - z
		u = u - z
		J = L << 28
		goto m
	}
	if x != y {
		goto r
	}
	O = 0
s:
	A = O
a:
	m.StepsLeft = a
	return A
e:
	m.StepsLeft = a
	return -1
f:
	if h < d {
		A = -1
		goto a
	}
	goto g
h:
	G = e
	goto i
j:
	r = j
	goto k
l:
	m.StepsLeft = a
	return 0
n:
	K = 0
	goto o
p:
	m.StepsLeft = a
	return 1
q:
	m.StepsLeft = a
	return -1
r:
	O = -1
	goto s
}
func Fn10909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, l, f, F, e, G, n, H, o, p, q, g, h, I int32
	var r int32
	var i, s, t, J, u, v, w, K, x, y, d, j, z, A, B int64
	var C, k float64
	D = m.G0
	c = D - 32
	m.G0 = c
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	if i == 9223372036854775807 {
		goto c
	}
	s = 0
	if s < i {
		goto d
	}
	t = s
e:
	C = base.F64_div(base.F64_convert_i64_u(t), float64(1e+09))
	k = float64(1000)
	J = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(C, k), k), k)), int64(1000000000))
	l = 16
	f = c + l
	F = m.G0
	e = F - l
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	n = Fn918(m, G, 1, e+8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto f
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	u = *(*int64)(unsafe.Add(a, uint32(e)+8))
	v = 1000000000
	w = base.I64_div_u_s(u, v)
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	K = u - w*v
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(K)
	p = o
g:
	m.G0 = e + 16
	if p != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 1000000000 <= q {
		goto i
	}
	g = q + base.I32_wrap_i64(J)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	x = base.I64_trunc_sat_f64_s(C)
	y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	d = y + x
	h = base.B2i32(x < 0) ^ base.B2i32(d < y)
	if 1000000000 <= g {
		goto j
	}
	if h != 0 {
		goto a
	}
	B = d
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	r = Fn1039(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto b
	}
	if r != 73 {
		goto l
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	E = Fn1039(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = i
	goto e
f:
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(H+40))) = n
	p = -1
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g - 1000000000
	j = d + 1
	I = base.B2i32(j < d)
	if h|I != 0 {
		goto a
	}
	if j < d {
		goto m
	}
	z = j
n:
	if h != 0 {
		goto o
	}
	A = z
p:
	B = A
	goto k
m:
	z = 0
	goto n
o:
	A = 1
	goto p
}
func Fn11024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, A, B, C, l, D, o, d, n, E, F, p, q, r int32
	var s, G, x, H, I, i, j, J, t, u, f, K, k, v, y, w int32
	var z, g int32
	e = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < A {
		g = e
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn9121(m, l1)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < C {
		g = e
		goto a
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	m.StepsLeft = b - 1
	Fn8478(m, h+-40, l0+4)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < D {
		f = e
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	m.StepsLeft = b - 1
	Fn9128(m, B, h+-56, h+-8, h+-4)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	n = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if n <= o {
		goto e
	}
	if d == 0 {
		t = n
		u = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = F - 1
	q = 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	if p != 0 {
		i = n
		j = q
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != 0 {
		goto g
	}
	s = d
h:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if r != 0 {
		goto i
	}
	x = 4
j:
	H = *(*int32)(unsafe.Add(a, uint32(G+x)))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	i = I
	j = q
d:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		t = i
		u = j
		goto c
	}
	if i <= 0 {
		f = j
		goto b
	}
	t = i
	u = j
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	f = u
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if K != 2 {
		g = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if k == 0 {
		g = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = 0
	if base.B2i32(v == y)|base.B2i32(v == 25542640) == y {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = 0
	if base.B2i32(w == z)|base.B2i32(w == 25542640) == z {
		goto m
	}
n:
	if k == 25542640 {
		g = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	g = f
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return g
e:
	if d == 0 {
		i = n
		j = e
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = E
	q = d
	goto f
g:
	s = r
	goto h
i:
	x = 12
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn11124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, i, y, H, f, j, k, l, n, e, I, z, J, K, c int32
	var d, A, o, L, p, N, B, O, P, Q, R, S, T, U, g, q int32
	var V, r, C, D, E, s, W, t, X, Y, Z, aa, ab, ac, ad, ae int32
	var h, u, F, G, v int32
	w = 0
	if l1 != 1 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == l0+16 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto l
	}
	if 1073741823 < uint32(j) {
		goto f
	}
	k = 1
	l = j << (uint(k) % 32)
	c = l | base.B2i32(l != k<<(uint(0-base.I32_clz(l-k))%32))
	d = f
a:
	if l0+16 == d {
		goto m
	}
	m.StepsLeft = b - 1
	E = Fn1064(m, d, c)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto n
	}
	F = E
o:
	G = F
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	v = 1
g:
	m.StepsLeft = b
	return v
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&1 != 0 {
		goto q
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+74)) = uint8(K)
	m.StepsLeft = b
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = x + l1
	if base.B2i32(uint32(i) < uint32(x))|base.B2i32(1073741823 < uint32(i)) != 0 {
		goto f
	}
	y = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = y << (uint(0-base.I32_clz(i-y)) % 32)
	d = H
	goto a
k:
	c = l2
	d = f
	goto a
l:
	c = 1
	d = f
	goto a
q:
	e = n & -2
	if e != 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return 0
r:
	I = *(*int32)(unsafe.Add(a, uint32(e)+160))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = I + z
	m.StepsLeft = b - 1
	Fn1069(m, e, 129, 0)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(e)+160))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = J - z
	goto s
m:
	m.StepsLeft = b - 1
	A = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto t
	}
	r = A
	C = d
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D != 0 {
		goto v
	}
w:
	G = r
	goto p
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&1 == 0 {
		goto x
	}
	p = o & -2
	N = *(*int32)(unsafe.Add(a, uint32(p)+112))
	B = 0
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+112))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+968))
	if R != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, N+832)
	a = m.M
	b = m.StepsLeft
	switch B {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
x:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+73)) = uint8(L)
	m.StepsLeft = b
	return 0
B:
	if q == 0 {
		v = w
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = q
	C = V
	goto u
h:
	goto B
b:
	q = 0
	goto h
c:
	if g != 0 {
		q = g
		goto h
	}
	if p == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, p)
	a = m.M
	b = m.StepsLeft
	goto b
y:
	m.StepsLeft = b - 1
	U = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	g = U
	goto c
A:
	m.StepsLeft = b - 1
	T = Fn1064(m, B, c)
	a = m.M
	b = m.StepsLeft
	g = T
	goto c
z:
	m.StepsLeft = b - 1
	S = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	g = S
	goto c
v:
	base.MemoryCopy(m, r, C, D)
	goto w
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s&1 == 0 {
		goto C
	}
	t = s & -2
	X = *(*int32)(unsafe.Add(a, uint32(t)+112))
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+112))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+968))
	if ab != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, X+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
C:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+73)) = uint8(W)
	m.StepsLeft = b
	return 0
G:
	if u == 0 {
		v = w
		goto g
	}
	F = u
	goto o
i:
	goto G
d:
	u = 0
	goto i
e:
	if h != 0 {
		u = h
		goto i
	}
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, t)
	a = m.M
	b = m.StepsLeft
	goto d
D:
	m.StepsLeft = b - 1
	ae = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	h = ae
	goto e
F:
	m.StepsLeft = b - 1
	ad = Fn1064(m, d, c)
	a = m.M
	b = m.StepsLeft
	h = ad
	goto e
E:
	m.StepsLeft = b - 1
	ac = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	h = ac
	goto e
}
func Fn11151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, g, z, t, c, j, k, l, u, A, v, B, n, h, C, w int32
	var d, o, p, q, x, y, D, E, e, r, F, G, f, s, H int32
	if 0 <= l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8609774
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = m.G0
	f = G - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8474120
	s = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, s, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn973(m, H, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = m.G0
	e = E - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l2
	r = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, r, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	F = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn973(m, F, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	m.StepsLeft = b - 1
	i = Fn1061(m, l1+4)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z&1 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t == 60 {
		goto b
	}
	k = g
	l = t
g:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l + 1
	u = 2
	*(*int32)(unsafe.Add(a, uint32(k+l<<(uint(u)%32))+16)) = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = A + 12
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	n = *(*int32)(unsafe.Add(a, uint32(v+B<<(uint(u)%32))))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if C&1 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if w == 30 {
		goto c
	}
	p = w
	q = h
h:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p + 1
	x = 3
	*(*int64)(unsafe.Add(a, uint32(q+p<<(uint(x)%32))+16)) = base.I64_extend_i32_u(n)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b
	return y + D<<(uint(x)%32) + 8
b:
	m.StepsLeft = b - 1
	c = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	k = c
	l = j
	goto g
c:
	m.StepsLeft = b - 1
	d = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto e
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	p = o
	q = d
	goto h
}
